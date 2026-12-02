// Package service 实现领域业务编排。
package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Account 账号业务服务。
type Account struct {
	repo      repository.Account
	platforms repository.PlatformCatalog
	channels  repository.ChannelResolver
	qr        *AccountQR
	probe     repository.AccountProbe
}

// NewAccount 创建账号业务服务。
func NewAccount(
	repo repository.Account,
	platforms repository.PlatformCatalog,
	channels repository.ChannelResolver,
	qr *AccountQR,
	probe repository.AccountProbe,
) *Account {
	return &Account{repo: repo, platforms: platforms, channels: channels, qr: qr, probe: probe}
}

// Get 查询账号。
func (s *Account) Get(ctx core.Context, app string, id uint64) (*entity.Account, error) {
	item, err := s.repo.Get(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ErrorNotFound("account")
	}
	return item, dbError(err)
}

// List 分页查询账号。
func (s *Account) List(
	ctx core.Context,
	req *types.ListAccountRequest,
) ([]*entity.Account, uint64, error) {
	items, total, err := s.repo.List(ctx, req)
	return items, total, dbError(err)
}

// Create 创建账号并验证登录态。
func (s *Account) Create(
	ctx core.Context,
	app string,
	req *types.CreateAccountRequest,
) (uint64, error) {
	platform := strings.TrimSpace(req.Platform)
	if platform == "" {
		return 0, apierrors.ErrorInvalidArgument("platform is required")
	}
	if _, ok := s.platforms.ResolvePlatform(ctx, types.PlatformCode(platform)); !ok {
		return 0, apierrors.ErrorInvalidArgument("platform is not implemented")
	}
	groupIDs, err := s.validateAccountGroupIDs(ctx, app, req.GroupIDs)
	if err != nil {
		return 0, err
	}
	token, userID, name, err := s.resolveCredential(ctx, app, platform, req.Token, req.QRTicket)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(userID) == "" {
		userID = strings.TrimSpace(req.UserID)
	}
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSpace(req.Name)
	}
	probe, err := s.probe.Probe(ctx, platform, token)
	if err != nil || probe == nil {
		return 0, apierrors.ErrorInternalError("account probe failed")
	}
	if !probe.Valid {
		return 0, apierrors.ErrorInvalidArgument("account token is invalid")
	}
	if strings.TrimSpace(probe.UserID) != "" {
		userID = probe.UserID
	}
	if userID == "" {
		return 0, apierrors.ErrorInvalidArgument("userId is required")
	}
	if name == "" {
		name = probe.Name
	}
	if _, err := s.repo.GetByUser(ctx, app, platform, userID); err == nil {
		return 0, apierrors.ErrorConflict("account already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, dbError(err)
	}
	ext, err := normalizeExt(req.Ext)
	if err != nil {
		return 0, err
	}
	now := time.Now().Unix()
	item := &entity.Account{
		App:       app,
		Platform:  platform,
		UserID:    userID,
		Name:      name,
		Token:     token,
		Status:    1,
		Ext:       ext,
		GroupIDs:  groupIDs,
		CheckedAt: &now,
	}
	id, err := s.repo.Create(ctx, item)
	return id, dbError(err)
}

// Update 更新账号或更换登录凭证。
func (s *Account) Update(
	ctx core.Context,
	app string,
	req *types.UpdateAccountRequest,
) error {
	current, err := s.Get(ctx, app, req.ID)
	if err != nil {
		return err
	}
	updated := *current
	updated.GroupIDs = nil
	if req.GroupsProvided {
		groupIDs, err := s.validateAccountGroupIDs(ctx, app, req.GroupIDs)
		if err != nil {
			return err
		}
		updated.GroupIDs = groupIDs
	}
	if req.Name != nil {
		updated.Name = strings.TrimSpace(*req.Name)
	}
	if req.Status != nil {
		if *req.Status != -1 && *req.Status != 0 && *req.Status != 1 {
			return apierrors.ErrorInvalidArgument("status must be -1, 0 or 1")
		}
		updated.Status = *req.Status
		if *req.Status == 0 {
			if req.Reason == nil || strings.TrimSpace(*req.Reason) == "" {
				return apierrors.ErrorInvalidArgument("disable reason is required")
			}
			updated.Reason = strings.TrimSpace(*req.Reason)
		}
		if *req.Status == 1 {
			updated.Reason = ""
		}
	}
	if req.Status == nil && req.Reason != nil {
		updated.Reason = strings.TrimSpace(*req.Reason)
	}
	if req.Ext != nil {
		ext, err := normalizeExt(*req.Ext)
		if err != nil {
			return err
		}
		updated.Ext = ext
	}
	token := ""
	if req.Token != nil {
		token = strings.TrimSpace(*req.Token)
	}
	ticket := ""
	if req.QRTicket != nil {
		ticket = strings.TrimSpace(*req.QRTicket)
	}
	if token != "" && ticket != "" {
		return apierrors.ErrorInvalidArgument("token and qrTicket are mutually exclusive")
	}
	if token != "" || ticket != "" {
		resolved, resolvedUserID, resolvedName, err := s.resolveCredential(
			ctx,
			app,
			current.Platform,
			token,
			ticket,
		)
		if err != nil {
			return err
		}
		probe, err := s.probe.Probe(ctx, current.Platform, resolved)
		if err != nil || probe == nil {
			return apierrors.ErrorInternalError("account probe failed")
		}
		if !probe.Valid {
			return apierrors.ErrorInvalidArgument("account token is invalid")
		}
		if probe.UserID != "" {
			if current.UserID != "" && probe.UserID != current.UserID {
				return apierrors.ErrorConflict("credential belongs to another account")
			}
			updated.UserID = probe.UserID
		} else if resolvedUserID != "" {
			if current.UserID != "" && resolvedUserID != current.UserID {
				return apierrors.ErrorConflict("credential belongs to another account")
			}
			updated.UserID = resolvedUserID
		}
		if req.Name == nil {
			if probe.Name != "" {
				updated.Name = probe.Name
			} else if resolvedName != "" {
				updated.Name = resolvedName
			}
		}
		now := time.Now().Unix()
		updated.Token = resolved
		updated.Status = 1
		updated.Reason = ""
		updated.CheckedAt = &now
	}
	return dbError(s.repo.Update(ctx, &updated))
}

// Delete 删除未绑定发布渠道的账号。
func (s *Account) Delete(ctx core.Context, app string, id uint64) error {
	if _, err := s.Get(ctx, app, id); err != nil {
		return err
	}
	count, err := s.repo.CountChannels(ctx, app, id)
	if err != nil {
		return dbError(err)
	}
	if count > 0 {
		return apierrors.ErrorConflict("account has channel bindings")
	}
	return dbError(s.repo.Delete(ctx, app, id))
}

// GetGroup 查询账号分组。
func (s *Account) GetGroup(
	ctx core.Context,
	app string,
	id uint64,
) (*entity.AccountGroup, error) {
	item, err := s.repo.GetAccountGroup(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ErrorNotFound("account group")
	}
	if err != nil {
		return nil, dbError(err)
	}
	count, err := s.repo.CountAccountGroupBindings(ctx, app, id)
	if err != nil {
		return nil, dbError(err)
	}
	item.AccountCount = uint64(count)
	return item, nil
}

// ListGroups 分页查询账号分组。
func (s *Account) ListGroups(
	ctx core.Context,
	req *types.ListAccountGroupRequest,
) ([]*entity.AccountGroup, uint64, error) {
	items, total, err := s.repo.ListAccountGroups(ctx, req)
	return items, total, dbError(err)
}

// CreateGroup 创建账号分组。
func (s *Account) CreateGroup(
	ctx core.Context,
	app string,
	req *types.CreateAccountGroupRequest,
) (uint64, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return 0, apierrors.ErrorInvalidArgument("group name is required")
	}
	if _, err := s.repo.GetAccountGroupByName(ctx, app, name); err == nil {
		return 0, apierrors.ErrorConflict("account group already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, dbError(err)
	}
	id, err := s.repo.CreateAccountGroup(ctx, &entity.AccountGroup{
		App:  app,
		Name: name,
	})
	return id, dbError(err)
}

// UpdateGroup 更新账号分组名称。
func (s *Account) UpdateGroup(
	ctx core.Context,
	app string,
	req *types.UpdateAccountGroupRequest,
) error {
	item, err := s.GetGroup(ctx, app, req.ID)
	if err != nil {
		return err
	}
	if req.Name == nil {
		return nil
	}
	name := strings.TrimSpace(*req.Name)
	if name == "" {
		return apierrors.ErrorInvalidArgument("group name is required")
	}
	existing, err := s.repo.GetAccountGroupByName(ctx, app, name)
	if err == nil && existing.ID != item.ID {
		return apierrors.ErrorConflict("account group already exists")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return dbError(err)
	}
	updated := *item
	updated.Name = name
	return dbError(s.repo.UpdateAccountGroup(ctx, &updated))
}

// DeleteGroup 删除未被账号使用的分组。
func (s *Account) DeleteGroup(ctx core.Context, app string, id uint64) error {
	if _, err := s.GetGroup(ctx, app, id); err != nil {
		return err
	}
	count, err := s.repo.CountAccountGroupBindings(ctx, app, id)
	if err != nil {
		return dbError(err)
	}
	if count > 0 {
		return apierrors.ErrorConflict("account group has accounts")
	}
	return dbError(s.repo.DeleteAccountGroup(ctx, app, id))
}

// Check 探测并更新账号登录态。
func (s *Account) Check(
	ctx core.Context,
	app string,
	id uint64,
) (*types.AccountProbeResult, error) {
	item, err := s.Get(ctx, app, id)
	if err != nil {
		return nil, err
	}
	probe, err := s.probe.Probe(ctx, item.Platform, item.Token)
	if err != nil || probe == nil {
		reason := "probe failed"
		now := time.Now().Unix()
		if updateErr := s.repo.UpdateProbe(ctx, app, id, item.Status, reason, now); updateErr != nil {
			return nil, dbError(updateErr)
		}
		return &types.AccountProbeResult{
			Valid: false, Status: item.Status, Reason: reason, CheckedAt: now,
		}, nil
	}
	now := time.Now().Unix()
	status := item.Status
	if probe.Valid {
		status = 1
	} else {
		status = -1
	}
	if err := s.repo.UpdateProbe(ctx, app, id, status, probe.Reason, now); err != nil {
		return nil, dbError(err)
	}
	probe.Status = status
	probe.CheckedAt = now
	return probe, nil
}

// CreateChannel 为账号绑定一个已实现发布渠道。
func (s *Account) CreateChannel(
	ctx core.Context,
	app string,
	req *types.CreateAccountChannelRequest,
) (uint64, error) {
	account, err := s.Get(ctx, app, req.AccountID)
	if err != nil {
		return 0, err
	}
	channelCode := types.ChannelCode(strings.TrimSpace(req.ChannelCode))
	channel, ok := s.channels.Resolve(ctx, channelCode)
	if !ok {
		return 0, apierrors.ErrorInvalidArgument("channel is not implemented")
	}
	descriptor := channel.Descriptor()
	if string(descriptor.PlatformCode) != account.Platform {
		return 0, apierrors.ErrorInvalidArgument("channel does not belong to account platform")
	}
	channelUserID := strings.TrimSpace(account.UserID)
	if channelUserID == "" {
		return 0, apierrors.ErrorInvalidArgument("account userId is required to identify channel user")
	}
	if req.Quota < -1 {
		return 0, apierrors.ErrorInvalidArgument("quota must be -1 or greater")
	}
	if _, err := s.repo.GetChannelByAccount(
		ctx,
		app,
		req.AccountID,
		string(descriptor.ChannelCode),
	); err == nil {
		return 0, apierrors.ErrorConflict("account channel already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, dbError(err)
	}
	ext, err := normalizeExt(req.Ext)
	if err != nil {
		return 0, err
	}
	id, err := s.repo.CreateChannel(ctx, &entity.AccountChannel{
		App:           app,
		AccountID:     req.AccountID,
		ChannelCode:   string(descriptor.ChannelCode),
		ChannelUserID: channelUserID,
		Status:        0,
		Priority:      req.Priority,
		Quota:         req.Quota,
		Ext:           ext,
	})
	return id, dbError(err)
}

// GetChannel 查询账号渠道。
func (s *Account) GetChannel(
	ctx core.Context,
	app string,
	id uint64,
) (*entity.AccountChannel, error) {
	item, err := s.repo.GetChannel(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ErrorNotFound("account channel")
	}
	return item, dbError(err)
}

// ListChannels 查询账号接入的全部渠道。
func (s *Account) ListChannels(
	ctx core.Context,
	app string,
	accountID uint64,
) ([]*entity.AccountChannel, error) {
	if _, err := s.Get(ctx, app, accountID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListChannels(ctx, app, accountID)
	return items, dbError(err)
}

// UpdateChannel 更新账号渠道。
func (s *Account) UpdateChannel(
	ctx core.Context,
	app string,
	req *types.UpdateAccountChannelRequest,
) error {
	item, err := s.GetChannel(ctx, app, req.ID)
	if err != nil {
		return err
	}
	updated := *item
	if req.Status != nil {
		updated.Status = *req.Status
	}
	if req.Priority != nil {
		updated.Priority = *req.Priority
	}
	if req.Quota != nil {
		if *req.Quota < -1 {
			return apierrors.ErrorInvalidArgument("quota must be -1 or greater")
		}
		updated.Quota = *req.Quota
	}
	if req.Reason != nil {
		updated.Reason = strings.TrimSpace(*req.Reason)
	}
	if req.Ext != nil {
		ext, err := normalizeExt(*req.Ext)
		if err != nil {
			return err
		}
		updated.Ext = ext
	}
	return dbError(s.repo.UpdateChannel(ctx, &updated))
}

// DeleteChannel 删除账号渠道绑定。
func (s *Account) DeleteChannel(ctx core.Context, app string, id uint64) error {
	if _, err := s.GetChannel(ctx, app, id); err != nil {
		return err
	}
	return dbError(s.repo.DeleteChannel(ctx, app, id))
}

func (s *Account) resolveCredential(
	ctx core.Context,
	app, platform, tokenValue, ticketValue string,
) (token, userID, name string, err error) {
	token = strings.TrimSpace(tokenValue)
	ticket := strings.TrimSpace(ticketValue)
	if token != "" && ticket != "" {
		return "", "", "", apierrors.ErrorInvalidArgument("token and qrTicket are mutually exclusive")
	}
	if ticket != "" {
		data, err := s.qr.Consume(ctx, app, platform, ticket)
		if err != nil {
			return "", "", "", err
		}
		return data.Token, data.UserID, data.Name, nil
	}
	if token == "" {
		return "", "", "", apierrors.ErrorInvalidArgument("token or qrTicket is required")
	}
	return token, "", "", nil
}

func normalizeExt(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "{}", nil
	}
	if !json.Valid([]byte(value)) {
		return "", apierrors.ErrorInvalidArgument("ext must be valid JSON")
	}
	return value, nil
}

func (s *Account) validateAccountGroupIDs(
	ctx core.Context,
	app string,
	values []uint64,
) ([]uint64, error) {
	ids := make([]uint64, 0, len(values))
	seen := make(map[uint64]struct{}, len(values))
	for _, id := range values {
		if id == 0 {
			return nil, apierrors.ErrorInvalidArgument("account group id must be greater than 0")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return []uint64{}, nil
	}
	groups, err := s.repo.ListAccountGroupsByIDs(ctx, app, ids)
	if err != nil {
		return nil, dbError(err)
	}
	if len(groups) != len(ids) {
		return nil, apierrors.ErrorInvalidArgument("account group does not exist")
	}
	return ids, nil
}
