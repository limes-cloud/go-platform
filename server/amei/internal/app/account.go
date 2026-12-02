// Package app 实现 HTTP 和 gRPC handler。
package app

import (
	"context"
	"encoding/base64"
	stdhttp "net/http"
	"strings"

	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"

	api "github.com/limes-cloud/amei/api/account"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/types"
)

// Account 账号 HTTP/gRPC handler。
type Account struct {
	api.UnimplementedAccountServer
	srv *service.Account
	qr  *service.AccountQR
}

// NewAccount 创建账号 handler。
func NewAccount() *Account {
	return &Account{srv: accountService(), qr: accountQRService()}
}

func init() {
	register(func(hs *http.Server, gs *grpc.Server) {
		srv := NewAccount()
		api.RegisterAccountHTTPServer(hs, srv)
		api.RegisterAccountServer(gs, srv)
	})
}

// GetAccount 查询账号。
func (h *Account) GetAccount(
	c context.Context,
	req *api.GetAccountRequest,
) (*api.GetAccountResponse, error) {
	ctx := core.MustContext(c)
	item, err := h.srv.Get(ctx, ctx.AppKey(), req.AccountId)
	if err != nil {
		return nil, err
	}
	return &api.GetAccountResponse{Account: accountItem(item)}, nil
}

// ListAccount 分页查询账号。
func (h *Account) ListAccount(
	c context.Context,
	req *api.ListAccountRequest,
) (*api.ListAccountResponse, error) {
	ctx := core.MustContext(c)
	list, total, err := h.srv.List(ctx, &types.ListAccountRequest{
		App: ctx.AppKey(), Page: req.Page, PageSize: req.PageSize,
		Platform: req.Platform, UserID: req.UserId, Name: req.Name, Status: req.Status,
		GroupID: req.GroupId,
	})
	if err != nil {
		return nil, err
	}
	response := &api.ListAccountResponse{Total: uint32(total), List: make([]*api.AccountItem, 0, len(list))}
	for _, item := range list {
		response.List = append(response.List, accountItem(item))
	}
	return response, nil
}

// CreateAccount 创建账号。
func (h *Account) CreateAccount(
	c context.Context,
	req *api.CreateAccountRequest,
) (*api.CreateAccountResponse, error) {
	ctx := core.MustContext(c)
	userID := ""
	if req.UserId != nil {
		userID = *req.UserId
	}
	id, err := h.srv.Create(ctx, ctx.AppKey(), &types.CreateAccountRequest{
		Platform: req.Platform, UserID: userID, Name: req.Name,
		Token: req.Token, QRTicket: req.QrTicket, Ext: req.Ext, GroupIDs: req.GroupIds,
	})
	if err != nil {
		return nil, err
	}
	return &api.CreateAccountResponse{Id: id}, nil
}

// UpdateAccount 更新账号。
func (h *Account) UpdateAccount(
	c context.Context,
	req *api.UpdateAccountRequest,
) (*api.UpdateAccountResponse, error) {
	ctx := core.MustContext(c)
	groupsProvided := false
	if req.GroupsProvided != nil {
		groupsProvided = *req.GroupsProvided
	}
	if err := h.srv.Update(ctx, ctx.AppKey(), &types.UpdateAccountRequest{
		ID: req.Id, Name: req.Name, Token: req.Token, QRTicket: req.QrTicket,
		Status: req.Status, Reason: req.Reason, Ext: req.Ext,
		GroupIDs: req.GroupIds, GroupsProvided: groupsProvided,
	}); err != nil {
		return nil, err
	}
	return &api.UpdateAccountResponse{}, nil
}

// DeleteAccount 删除账号。
func (h *Account) DeleteAccount(
	c context.Context,
	req *api.DeleteAccountRequest,
) (*api.DeleteAccountResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.Delete(ctx, ctx.AppKey(), req.AccountId); err != nil {
		return nil, err
	}
	return &api.DeleteAccountResponse{}, nil
}

// GetAccountGroup 查询账号分组。
func (h *Account) GetAccountGroup(
	c context.Context,
	req *api.GetAccountGroupRequest,
) (*api.GetAccountGroupResponse, error) {
	ctx := core.MustContext(c)
	item, err := h.srv.GetGroup(ctx, ctx.AppKey(), req.AccountGroupId)
	if err != nil {
		return nil, err
	}
	return &api.GetAccountGroupResponse{AccountGroup: accountGroupItem(item)}, nil
}

// ListAccountGroup 分页查询账号分组。
func (h *Account) ListAccountGroup(
	c context.Context,
	req *api.ListAccountGroupRequest,
) (*api.ListAccountGroupResponse, error) {
	ctx := core.MustContext(c)
	list, total, err := h.srv.ListGroups(ctx, &types.ListAccountGroupRequest{
		App: ctx.AppKey(), Page: req.Page, PageSize: req.PageSize, Name: req.Name,
	})
	if err != nil {
		return nil, err
	}
	response := &api.ListAccountGroupResponse{
		Total: uint32(total),
		List:  make([]*api.AccountGroupItem, 0, len(list)),
	}
	for _, item := range list {
		response.List = append(response.List, accountGroupItem(item))
	}
	return response, nil
}

// CreateAccountGroup 创建账号分组。
func (h *Account) CreateAccountGroup(
	c context.Context,
	req *api.CreateAccountGroupRequest,
) (*api.CreateAccountGroupResponse, error) {
	ctx := core.MustContext(c)
	id, err := h.srv.CreateGroup(ctx, ctx.AppKey(), &types.CreateAccountGroupRequest{
		Name: req.Name,
	})
	if err != nil {
		return nil, err
	}
	return &api.CreateAccountGroupResponse{Id: id}, nil
}

// UpdateAccountGroup 更新账号分组。
func (h *Account) UpdateAccountGroup(
	c context.Context,
	req *api.UpdateAccountGroupRequest,
) (*api.UpdateAccountGroupResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.UpdateGroup(ctx, ctx.AppKey(), &types.UpdateAccountGroupRequest{
		ID: req.Id, Name: req.Name,
	}); err != nil {
		return nil, err
	}
	return &api.UpdateAccountGroupResponse{}, nil
}

// DeleteAccountGroup 删除账号分组。
func (h *Account) DeleteAccountGroup(
	c context.Context,
	req *api.DeleteAccountGroupRequest,
) (*api.DeleteAccountGroupResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.DeleteGroup(ctx, ctx.AppKey(), req.AccountGroupId); err != nil {
		return nil, err
	}
	return &api.DeleteAccountGroupResponse{}, nil
}

// CheckAccount 探测账号登录态。
func (h *Account) CheckAccount(
	c context.Context,
	req *api.CheckAccountRequest,
) (*api.CheckAccountResponse, error) {
	ctx := core.MustContext(c)
	result, err := h.srv.Check(ctx, ctx.AppKey(), req.AccountId)
	if err != nil {
		return nil, err
	}
	return &api.CheckAccountResponse{
		Valid: result.Valid, Status: result.Status, Reason: result.Reason, CheckedAt: result.CheckedAt,
	}, nil
}

// CreateAccountQRSession 创建二维码登录会话。
func (h *Account) CreateAccountQRSession(
	c context.Context,
	req *api.CreateAccountQRSessionRequest,
) (*api.CreateAccountQRSessionResponse, error) {
	ctx := core.MustContext(c)
	code, sessionID, err := h.qr.Create(ctx, ctx.AppKey(), req.Platform)
	if err != nil {
		return nil, err
	}
	contentType := stdhttp.DetectContentType(code.Image)
	if !strings.HasPrefix(contentType, "image/") {
		contentType = "image/png"
	}
	return &api.CreateAccountQRSessionResponse{
		SessionId: sessionID,
		Image:     "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(code.Image),
		ExpiresAt: code.ExpiresAt,
	}, nil
}

// GetAccountQRSession 查询二维码登录状态。
func (h *Account) GetAccountQRSession(
	c context.Context,
	req *api.GetAccountQRSessionRequest,
) (*api.GetAccountQRSessionResponse, error) {
	ctx := core.MustContext(c)
	status, err := h.qr.Status(ctx, ctx.AppKey(), req.SessionId)
	if err != nil {
		return nil, err
	}
	return &api.GetAccountQRSessionResponse{
		State: status.State, QrTicket: status.Credential, AccountName: status.AccountName,
	}, nil
}

// GetAccountChannel 查询账号渠道。
func (h *Account) GetAccountChannel(
	c context.Context,
	req *api.GetAccountChannelRequest,
) (*api.GetAccountChannelResponse, error) {
	ctx := core.MustContext(c)
	item, err := h.srv.GetChannel(ctx, ctx.AppKey(), req.AccountChannelId)
	if err != nil {
		return nil, err
	}
	return &api.GetAccountChannelResponse{AccountChannel: accountChannelItem(item)}, nil
}

// ListAccountChannel 查询账号接入的渠道列表。
func (h *Account) ListAccountChannel(
	c context.Context,
	req *api.ListAccountChannelRequest,
) (*api.ListAccountChannelResponse, error) {
	ctx := core.MustContext(c)
	list, err := h.srv.ListChannels(ctx, ctx.AppKey(), req.AccountId)
	if err != nil {
		return nil, err
	}
	response := &api.ListAccountChannelResponse{
		List: make([]*api.AccountChannelItem, 0, len(list)),
	}
	for _, item := range list {
		response.List = append(response.List, accountChannelItem(item))
	}
	return response, nil
}

// CreateAccountChannel 创建账号渠道。
func (h *Account) CreateAccountChannel(
	c context.Context,
	req *api.CreateAccountChannelRequest,
) (*api.CreateAccountChannelResponse, error) {
	ctx := core.MustContext(c)
	id, err := h.srv.CreateChannel(ctx, ctx.AppKey(), &types.CreateAccountChannelRequest{
		AccountID: req.AccountId, ChannelCode: req.ChannelCode,
		Priority: req.Priority, Quota: req.Quota, Ext: req.Ext,
	})
	if err != nil {
		return nil, err
	}
	return &api.CreateAccountChannelResponse{Id: id}, nil
}

// UpdateAccountChannel 更新账号渠道。
func (h *Account) UpdateAccountChannel(
	c context.Context,
	req *api.UpdateAccountChannelRequest,
) (*api.UpdateAccountChannelResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.UpdateChannel(ctx, ctx.AppKey(), &types.UpdateAccountChannelRequest{
		ID: req.Id, Status: req.Status, Priority: req.Priority,
		Quota: req.Quota, Reason: req.Reason, Ext: req.Ext,
	}); err != nil {
		return nil, err
	}
	return &api.UpdateAccountChannelResponse{}, nil
}

// DeleteAccountChannel 删除账号渠道。
func (h *Account) DeleteAccountChannel(
	c context.Context,
	req *api.DeleteAccountChannelRequest,
) (*api.DeleteAccountChannelResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.DeleteChannel(ctx, ctx.AppKey(), req.AccountChannelId); err != nil {
		return nil, err
	}
	return &api.DeleteAccountChannelResponse{}, nil
}

func accountItem(item *entity.Account) *api.AccountItem {
	var checkedAt int64
	if item.CheckedAt != nil {
		checkedAt = *item.CheckedAt
	}
	return &api.AccountItem{
		Id: item.ID, Platform: item.Platform, UserId: item.UserID, Name: item.Name,
		HasToken: item.Token != "", Status: item.Status, Reason: item.Reason,
		Ext: item.Ext, GroupIds: append([]uint64(nil), item.GroupIDs...),
		CheckedAt: checkedAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func accountGroupItem(item *entity.AccountGroup) *api.AccountGroupItem {
	return &api.AccountGroupItem{
		Id: item.ID, Name: item.Name, AccountCount: item.AccountCount,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func accountChannelItem(item *entity.AccountChannel) *api.AccountChannelItem {
	var checkedAt int64
	if item.CheckedAt != nil {
		checkedAt = *item.CheckedAt
	}
	return &api.AccountChannelItem{
		Id: item.ID, AccountId: item.AccountID, ChannelCode: item.ChannelCode,
		ChannelUserId: item.ChannelUserID, Status: item.Status, Priority: item.Priority,
		Quota: item.Quota, UsedQuota: item.UsedQuota, Reason: item.Reason,
		Ext: item.Ext, CheckedAt: checkedAt, CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}
