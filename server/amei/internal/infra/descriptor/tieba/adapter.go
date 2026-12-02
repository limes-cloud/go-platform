// Package tieba 实现百度贴吧渠道能力和发布协议。
package tieba

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Adapter 实现 Tieba 账号检查和内容发布。
type Adapter struct {
	options    []Option
	descriptor repository.Descriptor

	mu      sync.Mutex
	clients map[string]*clientEntry
}

type clientEntry struct {
	fingerprint string
	client      *Client

	mu          sync.Mutex
	lastPublish time.Time
}

var (
	_ repository.Channel        = (*Adapter)(nil)
	_ repository.SessionChecker = (*Adapter)(nil)
	_ repository.Publisher      = (*Adapter)(nil)
)

// NewAdapter 创建 Tieba 渠道适配器。
func NewAdapter(options ...Option) *Adapter {
	return &Adapter{
		options:    options,
		descriptor: Default(),
		clients:    make(map[string]*clientEntry),
	}
}

// Descriptor 返回 Tieba 渠道能力声明。
func (a *Adapter) Descriptor() repository.Descriptor {
	return a.descriptor.Clone()
}

// CheckAccount 检查 Tieba 账号会话。
func (a *Adapter) CheckAccount(
	ctx core.Context,
	account types.Account,
) (*types.Session, error) {
	entry, err := a.clientFor(account)
	if err != nil {
		return nil, &types.ChannelError{
			Code:         types.ErrorAuthRequired,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      "invalid tieba credential",
		}
	}
	status, err := entry.client.accountStatus(ctx)
	if err != nil {
		return nil, mapSessionError(err)
	}
	if status.Blocked {
		return &types.Session{
			Status:        types.SessionStatusBlocked,
			AccountRef:    account.Ref,
			AuthType:      account.AuthType,
			Reason:        "贴吧账号已被永久封禁或屏蔽",
			ExpiresAt:     0,
			LastCheckedAt: time.Now().UnixMilli(),
		}, nil
	}
	return &types.Session{
		Status:        types.SessionStatusActive,
		AccountRef:    account.Ref,
		AuthType:      account.AuthType,
		ExpiresAt:     0,
		LastCheckedAt: time.Now().UnixMilli(),
	}, nil
}

// Publish 向指定贴吧发布文字或图文主题。
func (a *Adapter) Publish(
	ctx core.Context,
	request types.PublishRequest,
) (*types.PublishResult, error) {
	if !a.Descriptor().Supports(request.Content.Type) {
		return nil, &types.ChannelError{
			Code:         types.ErrorUnsupportedCapability,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      fmt.Sprintf("tieba does not support content type %q", request.Content.Type),
		}
	}
	if request.Publish.Mode != "" && request.Publish.Mode != types.PublishModeNow {
		return nil, &types.ChannelError{
			Code:         types.ErrorUnsupportedCapability,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      fmt.Sprintf("tieba does not support publish mode %q", request.Publish.Mode),
		}
	}
	if request.Publish.ScheduledAt != 0 || request.Publish.Visibility != "" {
		return nil, unsupportedTiebaOption("scheduled publishing and visibility")
	}
	if len(request.PlatformOptions) > 0 {
		return nil, unsupportedTiebaOption("platform options")
	}
	if err := validateTiebaContent(request.Content); err != nil {
		return nil, err
	}
	forum := strings.TrimSuffix(strings.TrimSpace(request.Target.Name), "吧")
	if request.Target.Kind != "" && request.Target.Kind != "forum" {
		return nil, invalidContent("tieba target kind must be forum")
	}
	if forum == "" {
		return nil, invalidContent("tieba target forum name is required")
	}

	entry, err := a.clientFor(request.Account)
	if err != nil {
		return nil, &types.ChannelError{
			Code:         types.ErrorAuthRequired,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      "invalid tieba credential",
		}
	}

	release, err := entry.acquirePublish(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	images, err := a.downloadImages(ctx, entry.client, request.Content)
	if err != nil {
		return nil, err
	}
	uploaded, err := entry.client.UploadImages(ctx, forum, images)
	if err != nil {
		return nil, err
	}
	content := appendImageMarkers(contentBody(request.Content), uploaded)
	if len([]rune(content)) > MaxBodyLength {
		return nil, invalidContent(fmt.Sprintf(
			"body with image markers exceeds %d characters",
			MaxBodyLength,
		))
	}
	result, err := entry.client.PublishThread(ctx, ThreadRequest{
		Forum:   forum,
		Title:   strings.TrimSpace(request.Content.Title),
		Content: content,
	})
	if err != nil {
		return nil, err
	}
	return &types.PublishResult{
		Status:                types.PublishStatusPublished,
		PlatformPostID:        result.TID,
		PlatformURL:           result.URL,
		ReviewStatus:          types.ReviewStatusUnknown,
		PlatformStatusCode:    "0",
		PlatformStatusMessage: "accepted",
		PublishedAt:           time.Now().UnixMilli(),
	}, nil
}

func (a *Adapter) clientFor(account types.Account) (*clientEntry, error) {
	fingerprint := credentialFingerprint(account.Credential)
	key := strings.TrimSpace(account.Ref)
	if key == "" {
		key = fingerprint
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if entry := a.clients[key]; entry != nil && entry.fingerprint == fingerprint {
		return entry, nil
	}
	client, err := NewClient(account.Credential, a.options...)
	if err != nil {
		return nil, err
	}
	entry := &clientEntry{fingerprint: fingerprint, client: client}
	a.clients[key] = entry
	return entry, nil
}

func (e *clientEntry) acquirePublish(ctx core.Context) (func(), error) {
	e.mu.Lock()
	if e.client.config.PublishGap > 0 {
		wait := time.Until(e.lastPublish.Add(e.client.config.PublishGap))
		if wait > 0 {
			timer := time.NewTimer(wait)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				e.mu.Unlock()
				return nil, &types.ChannelError{
					Code:         types.ErrorTransient,
					PlatformCode: types.PlatformBaidu,
					ChannelCode:  types.ChannelTieba,
					Message:      "publish canceled while waiting for account rate limit",
				}
			case <-timer.C:
			}
		}
	}
	e.lastPublish = time.Now()
	return e.mu.Unlock, nil
}

func credentialFingerprint(credential string) string {
	sum := sha256.Sum256([]byte(credential))
	return hex.EncodeToString(sum[:])
}

func validateTiebaContent(content types.Content) error {
	title := strings.TrimSpace(content.Title)
	if title == "" {
		return invalidContent("title is required")
	}
	if len([]rune(title)) > MaxTitleLength {
		return invalidContent(fmt.Sprintf("title exceeds %d characters", MaxTitleLength))
	}
	body := contentBody(content)
	if body == "" {
		return invalidContent("body or summary is required")
	}
	if len([]rune(body)) > MaxBodyLength {
		return invalidContent(fmt.Sprintf("body exceeds %d characters", MaxBodyLength))
	}
	if content.Body.Format != "" &&
		content.Body.Format != "plain_text" {
		return &types.ChannelError{
			Code:         types.ErrorUnsupportedCapability,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      "tieba adapter currently supports plain_text bodies",
		}
	}
	if len(content.Media) > MaxImages {
		return invalidContent(fmt.Sprintf("more than %d media assets", MaxImages))
	}
	for _, media := range content.Media {
		switch media.Role {
		case types.MediaRoleInline, types.MediaRoleGallery:
			if media.DownloadURL == "" {
				return invalidContent("image download URL is required")
			}
		case types.MediaRoleCover:
			return &types.ChannelError{
				Code:         types.ErrorUnsupportedCapability,
				PlatformCode: types.PlatformBaidu,
				ChannelCode:  types.ChannelTieba,
				Message:      "standalone cover assets are not supported",
			}
		default:
			return &types.ChannelError{
				Code:         types.ErrorUnsupportedCapability,
				PlatformCode: types.PlatformBaidu,
				ChannelCode:  types.ChannelTieba,
				Message:      fmt.Sprintf("media role %q is not supported", media.Role),
			}
		}
	}
	return nil
}

func contentBody(content types.Content) string {
	body := strings.TrimSpace(content.Body.Value)
	if body != "" {
		return body
	}
	return strings.TrimSpace(content.Summary)
}

func (a *Adapter) downloadImages(
	ctx core.Context,
	client *Client,
	content types.Content,
) ([]ImageInput, error) {
	images := make([]ImageInput, 0, len(content.Media))
	downloadClient, err := newAssetDownloadClient(client.httpClient)
	if err != nil {
		return nil, &types.ChannelError{
			Code:         types.ErrorTransient,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      "image download is unavailable",
		}
	}
	for _, media := range content.Media {
		target, err := url.Parse(media.DownloadURL)
		if err != nil || validateAssetDownloadURL(ctx, target) != nil {
			return nil, invalidContent("invalid or unsafe image download URL")
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, invalidContent("invalid image download URL")
		}
		response, err := downloadClient.Do(request)
		if err != nil {
			return nil, &types.ChannelError{
				Code:         types.ErrorTransient,
				PlatformCode: types.PlatformBaidu,
				ChannelCode:  types.ChannelTieba,
				Message:      "failed to download image asset",
			}
		}
		if response.StatusCode != http.StatusOK {
			_ = response.Body.Close()
			return nil, &types.ChannelError{
				Code:         types.ErrorTransient,
				PlatformCode: types.PlatformBaidu,
				ChannelCode:  types.ChannelTieba,
				Message:      fmt.Sprintf("image download returned HTTP %d", response.StatusCode),
			}
		}
		data, readErr := io.ReadAll(io.LimitReader(response.Body, client.config.MaxImageSize+1))
		_ = response.Body.Close()
		if readErr != nil {
			return nil, &types.ChannelError{
				Code:         types.ErrorTransient,
				PlatformCode: types.PlatformBaidu,
				ChannelCode:  types.ChannelTieba,
				Message:      "failed to read image asset",
			}
		}
		if int64(len(data)) > client.config.MaxImageSize {
			return nil, invalidContent("image exceeds platform size limit")
		}
		if media.SHA256 != "" {
			sum := sha256.Sum256(data)
			if !strings.EqualFold(hex.EncodeToString(sum[:]), media.SHA256) {
				return nil, invalidContent("image SHA256 does not match")
			}
		}
		image, err := NewImage(data, media.AssetID)
		if err != nil {
			return nil, invalidContent("unsupported image format")
		}
		images = append(images, image)
	}
	return images, nil
}

func invalidContent(message string) error {
	return &types.ChannelError{
		Code:         types.ErrorInvalidContent,
		PlatformCode: types.PlatformBaidu,
		ChannelCode:  types.ChannelTieba,
		Message:      message,
	}
}

func unsupportedTiebaOption(option string) error {
	return &types.ChannelError{
		Code:         types.ErrorUnsupportedCapability,
		PlatformCode: types.PlatformBaidu,
		ChannelCode:  types.ChannelTieba,
		Message:      fmt.Sprintf("tieba does not support %s", option),
	}
}
