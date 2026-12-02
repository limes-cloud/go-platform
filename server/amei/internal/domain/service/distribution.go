package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

const (
	distributionAttemptPublishing = "publishing"
	distributionAttemptPublished  = "published"
	distributionAttemptFailed     = "failed"
)

// Distribution 通用分发业务编排。
type Distribution struct {
	channels repository.ChannelResolver
	attempts repository.DistributionAttemptStore
}

// NewDistribution 创建分发服务。
func NewDistribution(
	channels repository.ChannelResolver,
	attempts repository.DistributionAttemptStore,
) *Distribution {
	return &Distribution{channels: channels, attempts: attempts}
}

// Capabilities 返回指定平台的能力声明。
func (s *Distribution) Capabilities(
	ctx core.Context,
	code types.ChannelCode,
) (*repository.Descriptor, error) {
	channel, err := s.resolve(ctx, code)
	if err != nil {
		return nil, err
	}
	descriptor := channel.Descriptor()
	return &descriptor, nil
}

// CheckAccount 检查指定平台账号的会话状态。
func (s *Distribution) CheckAccount(
	ctx core.Context,
	code types.ChannelCode,
	account types.Account,
) (*types.Session, error) {
	channel, err := s.resolve(ctx, code)
	if err != nil {
		return nil, err
	}
	checker, ok := channel.(repository.SessionChecker)
	if !ok {
		return nil, apierrors.ErrorInvalidArgument("channel does not support account session checks")
	}
	session, err := checker.CheckAccount(ctx, account)
	if err != nil {
		return nil, mapDistributionError(err)
	}
	if session == nil {
		return nil, apierrors.ErrorServiceUnavailable("channel returned an empty account session")
	}
	return session, nil
}

// Publish 向指定平台发布内容。
func (s *Distribution) Publish(
	ctx core.Context,
	request *types.PublishRequest,
) (*types.PublishResult, error) {
	if request == nil {
		return nil, apierrors.ErrorInvalidArgument("publish request is required")
	}
	if utf8.RuneCountInString(request.IdempotencyKey) > 128 {
		return nil, apierrors.ErrorInvalidArgument("idempotency key is too long")
	}
	channel, err := s.resolve(ctx, request.ChannelCode)
	if err != nil {
		return nil, err
	}
	if !channel.Descriptor().Supports(request.Content.Type) {
		return nil, apierrors.ErrorInvalidArgument("channel does not support this content type")
	}
	publisher, ok := channel.(repository.Publisher)
	if !ok {
		return nil, apierrors.ErrorInvalidArgument("channel does not support publishing")
	}
	if request.IdempotencyKey == "" {
		result, err := s.publishRaw(ctx, publisher, channel.Descriptor(), request)
		if err != nil {
			return nil, mapDistributionError(err)
		}
		return result, nil
	}
	if strings.TrimSpace(request.Account.Ref) == "" {
		return nil, apierrors.ErrorInvalidArgument("account reference is required for idempotent publishing")
	}
	if s.attempts == nil {
		return nil, apierrors.ErrorInternalError("distribution idempotency store is unavailable")
	}

	attempt, cached, err := s.beginAttempt(ctx, request, channel.Descriptor())
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return cached, nil
	}
	result, publishErr := s.publishRaw(ctx, publisher, channel.Descriptor(), request)
	if publishErr != nil {
		s.recordAttemptFailure(ctx, attempt, publishErr)
		return nil, mapDistributionError(publishErr)
	}
	s.recordAttemptSuccess(ctx, attempt, result)
	return result, nil
}

func (s *Distribution) publishRaw(
	ctx core.Context,
	publisher repository.Publisher,
	descriptor repository.Descriptor,
	request *types.PublishRequest,
) (*types.PublishResult, error) {
	result, err := publisher.Publish(ctx, *request)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, &types.ChannelError{
			Code:         types.ErrorTransient,
			PlatformCode: descriptor.PlatformCode,
			ChannelCode:  descriptor.ChannelCode,
			Message:      "publisher returned an empty result",
		}
	}
	return result, nil
}

func (s *Distribution) resolve(
	ctx core.Context,
	code types.ChannelCode,
) (repository.Channel, error) {
	if s.channels == nil {
		return nil, apierrors.ErrorInternalError("distribution service is unavailable")
	}
	channel, ok := s.channels.Resolve(ctx, code)
	if !ok {
		return nil, apierrors.ErrorInvalidArgument("distribution channel is not registered")
	}
	return channel, nil
}

func (s *Distribution) beginAttempt(
	ctx core.Context,
	request *types.PublishRequest,
	descriptor repository.Descriptor,
) (*entity.DistributionAttempt, *types.PublishResult, error) {
	requestHash, err := hashPublishRequest(request)
	if err != nil {
		return nil, nil, apierrors.ErrorInternalError("hash publish request failed")
	}
	app := strings.TrimSpace(ctx.AppKey())
	if app == "" {
		return nil, nil, apierrors.ErrorInvalidArgument("application context is required for idempotent publishing")
	}
	key := request.IdempotencyKey
	attempt, found, err := s.attempts.GetByIdempotency(
		ctx,
		app,
		string(descriptor.PlatformCode),
		string(request.ChannelCode),
		key,
	)
	if err != nil {
		return nil, nil, apierrors.ErrorInternalError("load idempotency record failed")
	}
	if found {
		result, err := s.resumeAttempt(attempt, requestHash)
		return attempt, result, err
	}

	attempt = &entity.DistributionAttempt{
		App:            app,
		PlatformCode:   string(descriptor.PlatformCode),
		ChannelCode:    string(request.ChannelCode),
		IdempotencyKey: key,
		RequestHash:    requestHash,
		Status:         distributionAttemptPublishing,
	}
	if err := s.attempts.Create(ctx, attempt); err != nil {
		existing, found, getErr := s.attempts.GetByIdempotency(
			ctx,
			app,
			string(descriptor.PlatformCode),
			string(request.ChannelCode),
			key,
		)
		if getErr != nil || !found {
			return nil, nil, apierrors.ErrorInternalError("create idempotency record failed")
		}
		result, resumeErr := s.resumeAttempt(existing, requestHash)
		return existing, result, resumeErr
	}
	return attempt, nil, nil
}

func (s *Distribution) resumeAttempt(
	attempt *entity.DistributionAttempt,
	requestHash string,
) (*types.PublishResult, error) {
	if attempt.RequestHash != requestHash {
		return nil, apierrors.ErrorConflict("idempotency key was reused with different publish content")
	}
	switch attempt.Status {
	case distributionAttemptPublished:
		var result types.PublishResult
		if err := json.Unmarshal([]byte(attempt.Result), &result); err != nil {
			return nil, apierrors.ErrorInternalError("stored publish result is invalid")
		}
		return &result, nil
	case distributionAttemptFailed:
		return nil, distributionErrorFromAttempt(attempt)
	default:
		return nil, apierrors.ErrorConflict("publish with this idempotency key is already in progress")
	}
}

func (s *Distribution) recordAttemptSuccess(
	ctx core.Context,
	attempt *entity.DistributionAttempt,
	result *types.PublishResult,
) {
	data, err := json.Marshal(result)
	if err != nil {
		ctx.Logger().Warnw("msg", "encode distribution result failed", "err", err.Error())
		return
	}
	attempt.Status = distributionAttemptPublished
	attempt.Result = string(data)
	attempt.ErrorCode = ""
	attempt.PlatformErrCode = ""
	attempt.ErrorMessage = ""
	attempt.RetryAfterMS = 0
	attempt.Action = ""
	if err := s.attempts.Update(ctx, attempt); err != nil {
		ctx.Logger().Warnw("msg", "save distribution result failed", "err", err.Error())
	}
}

func (s *Distribution) recordAttemptFailure(
	ctx core.Context,
	attempt *entity.DistributionAttempt,
	publishErr error,
) {
	attempt.Status = distributionAttemptFailed
	attempt.Result = ""
	var channelErr *types.ChannelError
	if errors.As(publishErr, &channelErr) {
		attempt.ErrorCode = string(channelErr.Code)
		attempt.PlatformErrCode = channelErr.PlatformErrorCode
		attempt.ErrorMessage = truncateRunes(channelErr.Message, 1024)
		attempt.RetryAfterMS = channelErr.RetryAfterMS
		if channelErr.Action != nil {
			if data, err := json.Marshal(channelErr.Action); err == nil {
				attempt.Action = string(data)
			}
		}
	} else {
		attempt.ErrorCode = ""
		attempt.PlatformErrCode = ""
		attempt.ErrorMessage = "distribution operation failed"
		attempt.RetryAfterMS = 0
		attempt.Action = ""
	}
	if err := s.attempts.Update(ctx, attempt); err != nil {
		ctx.Logger().Warnw("msg", "save distribution failure failed", "err", err.Error())
	}
}

func truncateRunes(value string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return string(runes[:limit])
}

func hashPublishRequest(request *types.PublishRequest) (string, error) {
	copyRequest := *request
	copyRequest.Account.Credential = ""
	data, err := json.Marshal(copyRequest)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func distributionErrorFromAttempt(attempt *entity.DistributionAttempt) error {
	var action *types.ManualAction
	if attempt.Action != "" {
		var decoded types.ManualAction
		if err := json.Unmarshal([]byte(attempt.Action), &decoded); err == nil {
			action = &decoded
		}
	}
	return mapDistributionError(&types.ChannelError{
		Code:              types.ErrorCode(attempt.ErrorCode),
		PlatformCode:      types.PlatformCode(attempt.PlatformCode),
		ChannelCode:       types.ChannelCode(attempt.ChannelCode),
		PlatformErrorCode: attempt.PlatformErrCode,
		Message:           attempt.ErrorMessage,
		RetryAfterMS:      attempt.RetryAfterMS,
		Action:            action,
	})
}

func mapDistributionError(err error) error {
	var channelErr *types.ChannelError
	if !errors.As(err, &channelErr) {
		return apierrors.ErrorInternalError("distribution operation failed")
	}
	message := publicDistributionMessage(channelErr)
	var mapped *kerrors.Error
	switch channelErr.Code {
	case types.ErrorUnsupportedCapability, types.ErrorInvalidContent, types.ErrorPlatformRejected:
		mapped = apierrors.ErrorInvalidArgument("%s", message)
	case types.ErrorAuthRequired:
		mapped = apierrors.ErrorUnauthorized("%s", message)
	case types.ErrorAccountRestricted:
		mapped = apierrors.ErrorForbidden("%s", message)
	case types.ErrorRateLimited:
		mapped = apierrors.ErrorTooManyRequests("%s", message)
	case types.ErrorTransient:
		mapped = apierrors.ErrorServiceUnavailable("%s", message)
	default:
		return apierrors.ErrorInternalError("distribution operation failed")
	}
	return withDistributionErrorMetadata(mapped, channelErr)
}

func publicDistributionMessage(channelErr *types.ChannelError) string {
	switch channelErr.Code {
	case types.ErrorUnsupportedCapability:
		return channelErr.Message
	case types.ErrorInvalidContent:
		if channelErr.PlatformErrorCode != "" {
			return "content is invalid for the platform"
		}
		return channelErr.Message
	case types.ErrorPlatformRejected:
		if channelErr.PlatformErrorCode != "" {
			return "platform rejected the content"
		}
		return channelErr.Message
	case types.ErrorAuthRequired:
		return "account authentication is required"
	case types.ErrorAccountRestricted:
		return "account is restricted by the platform"
	case types.ErrorRateLimited:
		return "platform rate limit reached"
	case types.ErrorTransient:
		return channelErr.Message
	default:
		return "distribution operation failed"
	}
}

func withDistributionErrorMetadata(
	mapped *kerrors.Error,
	channelErr *types.ChannelError,
) error {
	metadata := make(map[string]string, 2)
	if channelErr.RetryAfterMS > 0 {
		metadata["retryAfterMs"] = fmt.Sprintf("%d", channelErr.RetryAfterMS)
	}
	if channelErr.Action != nil {
		if data, err := json.Marshal(channelErr.Action); err == nil {
			metadata["manualAction"] = string(data)
		}
	}
	if len(metadata) == 0 {
		return mapped
	}
	return mapped.WithMetadata(metadata)
}
