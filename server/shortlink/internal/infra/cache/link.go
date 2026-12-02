package cache

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/limes-cloud/kratosx/model"
	"github.com/redis/go-redis/v9"

	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/domain/repository"
)

const (
	cacheKeyPrefix = "shortlink:open:"
	cacheVersion   = 2
)

// Link Redis 公共短链缓存实现。
type Link struct{}

// NewLink 初始化 Redis 短链缓存。
func NewLink() *Link {
	return &Link{}
}

type linkPayload struct {
	SchemaVersion int    `json:"schemaVersion"` // 缓存结构版本
	ID            uint32 `json:"id"`            // 记录 ID，便于诊断
	App           string `json:"app"`           // 短链所属应用
	Code          string `json:"code"`          // 短码
	Kind          string `json:"kind"`          // redirect 或 html
	Content       string `json:"content"`       // 跳转 URL 或 HTML
	UpdatedAt     int64  `json:"updatedAt"`     // 数据库更新时间
}

// GetLinkCache 获取缓存记录。
func (c *Link) GetLinkCache(ctx core.Context, code string) (*entity.Link, bool, error) {
	raw, err := ctx.Redis().Get(ctx.Ctx(), linkKey(code)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var payload linkPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		_ = ctx.Redis().Del(ctx.Ctx(), linkKey(code)).Err()
		return nil, false, err
	}
	if payload.SchemaVersion != cacheVersion || payload.Code == "" ||
		(payload.Kind != entity.LinkKindRedirect && payload.Kind != entity.LinkKindHTML) {
		_ = ctx.Redis().Del(ctx.Ctx(), linkKey(code)).Err()
		return nil, false, nil
	}
	return &entity.Link{
		App:     payload.App,
		Code:    payload.Code,
		Kind:    payload.Kind,
		Content: payload.Content,
		Status:  entity.LinkStatusEnabled,
		BaseModel: model.BaseModel{
			Id:        payload.ID,
			UpdatedAt: payload.UpdatedAt,
		},
	}, true, nil
}

// SetLinkCache 覆盖写入缓存。
func (c *Link) SetLinkCache(ctx core.Context, link *entity.Link, ttl time.Duration) error {
	return c.set(ctx, link, ttl, false)
}

// SetLinkCacheIfAbsent 仅在缓存不存在时写入。
func (c *Link) SetLinkCacheIfAbsent(ctx core.Context, link *entity.Link, ttl time.Duration) error {
	return c.set(ctx, link, ttl, true)
}

func (c *Link) set(ctx core.Context, link *entity.Link, ttl time.Duration, absentOnly bool) error {
	if link == nil || ttl <= 0 {
		return nil
	}
	raw, err := json.Marshal(linkPayload{
		SchemaVersion: cacheVersion,
		ID:            link.Id,
		App:           link.App,
		Code:          link.Code,
		Kind:          link.Kind,
		Content:       link.Content,
		UpdatedAt:     link.UpdatedAt,
	})
	if err != nil {
		return err
	}
	key := linkKey(link.Code)
	if absentOnly {
		return ctx.Redis().SetNX(ctx.Ctx(), key, raw, ttl).Err()
	}
	return ctx.Redis().Set(ctx.Ctx(), key, raw, ttl).Err()
}

// DeleteLinkCache 删除缓存。
func (c *Link) DeleteLinkCache(ctx core.Context, code string) error {
	if code == "" {
		return nil
	}
	return ctx.Redis().Del(ctx.Ctx(), linkKey(code)).Err()
}

func linkKey(code string) string {
	return cacheKeyPrefix + code
}

var _ repository.LinkCache = (*Link)(nil)
