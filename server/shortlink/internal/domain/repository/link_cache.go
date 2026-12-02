package repository

import (
	"time"

	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
)

// LinkCache 公共短链解析缓存接口。
type LinkCache interface {
	// GetLinkCache 获取缓存记录，hit=false 表示未命中。
	GetLinkCache(ctx core.Context, code string) (link *entity.Link, hit bool, err error)
	// SetLinkCache 覆盖写入缓存。
	SetLinkCache(ctx core.Context, link *entity.Link, ttl time.Duration) error
	// SetLinkCacheIfAbsent 仅在缓存不存在时写入。
	SetLinkCacheIfAbsent(ctx core.Context, link *entity.Link, ttl time.Duration) error
	// DeleteLinkCache 删除缓存。
	DeleteLinkCache(ctx core.Context, code string) error
}
