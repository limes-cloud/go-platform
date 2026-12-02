package repository

import (
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/types"
)

// Link 短链持久化仓储接口。
type Link interface {
	// GetLink 按应用和 ID 获取短链。
	GetLink(ctx core.Context, app string, id uint32) (*entity.Link, error)
	// GetLinkByCode 按全局短码获取短链。
	GetLinkByCode(ctx core.Context, code string) (*entity.Link, error)
	// ListLink 分页查询应用下的短链。
	ListLink(ctx core.Context, app string, req *types.ListLinkRequest) ([]*entity.Link, uint32, error)
	// CreateLink 创建短链。
	CreateLink(ctx core.Context, app string, link *entity.Link) (uint32, error)
	// UpdateLink 更新短链内容字段。
	UpdateLink(ctx core.Context, app string, link *entity.Link) error
	// DeleteLink 删除应用下的短链。
	DeleteLink(ctx core.Context, app string, id uint32) error
}
