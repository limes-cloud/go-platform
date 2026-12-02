// Package cache 提供 Redis 短期状态实现。
package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// AccountQR 二维码登录 Redis 状态仓储。
type AccountQR struct{}

// NewAccountQR 创建二维码状态仓储。
func NewAccountQR() *AccountQR {
	return &AccountQR{}
}

// SaveSession 保存二维码会话。
func (c *AccountQR) SaveSession(
	ctx core.Context,
	session *types.QRSession,
	ttlSeconds int64,
) error {
	raw, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return ctx.Redis().Set(ctx.Ctx(), sessionKey(session.App, session.ID), raw, time.Duration(ttlSeconds)*time.Second).Err()
}

// GetSession 读取二维码会话。
func (c *AccountQR) GetSession(
	ctx core.Context,
	app, sessionID string,
) (*types.QRSession, bool, error) {
	raw, err := ctx.Redis().Get(ctx.Ctx(), sessionKey(app, sessionID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var session types.QRSession
	if err := json.Unmarshal(raw, &session); err != nil {
		return nil, false, err
	}
	return &session, true, nil
}

// SaveTicket 保存二维码登录 ticket。
func (c *AccountQR) SaveTicket(
	ctx core.Context,
	ticket string,
	data *types.QRTicket,
	ttlSeconds int64,
) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return ctx.Redis().Set(ctx.Ctx(), ticketKey(data.App, ticket), raw, time.Duration(ttlSeconds)*time.Second).Err()
}

// ConsumeTicket 原子消费二维码登录 ticket。
func (c *AccountQR) ConsumeTicket(
	ctx core.Context,
	app, ticket string,
) (*types.QRTicket, bool, error) {
	raw, err := ctx.Redis().GetDel(ctx.Ctx(), ticketKey(app, ticket)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var data types.QRTicket
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, false, err
	}
	return &data, true, nil
}

func sessionKey(app, id string) string {
	return fmt.Sprintf("amei:%s:account:qr:session:%s", app, id)
}

func ticketKey(app, ticket string) string {
	return fmt.Sprintf("amei:%s:account:qr:ticket:%s", app, ticket)
}

var _ repository.AccountQRStore = (*AccountQR)(nil)
