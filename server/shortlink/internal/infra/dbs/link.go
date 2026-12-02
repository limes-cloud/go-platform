package dbs

import (
	"sync"

	"github.com/limes-cloud/kratosx/model/page"

	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/domain/repository"
	"github.com/limes-cloud/shortlink/internal/types"
)

// Link 短链 MySQL 仓储实现。
type Link struct{}

var (
	linkIns  *Link
	linkOnce sync.Once
)

// NewLink 初始化短链仓储。
func NewLink() *Link {
	linkOnce.Do(func() {
		linkIns = &Link{}
	})
	return linkIns
}

// GetLink 按应用和 ID 获取短链。
func (r *Link) GetLink(ctx core.Context, app string, id uint32) (*entity.Link, error) {
	var item entity.Link
	return &item, ctx.DB().Where("app = ? AND id = ?", app, id).First(&item).Error
}

// GetLinkByCode 按全局短码获取短链。
func (r *Link) GetLinkByCode(ctx core.Context, code string) (*entity.Link, error) {
	var item entity.Link
	return &item, ctx.DB().Where("code = ?", code).First(&item).Error
}

// ListLink 分页查询应用下的短链。
func (r *Link) ListLink(
	ctx core.Context, app string, req *types.ListLinkRequest,
) ([]*entity.Link, uint32, error) {
	var total int64
	db := ctx.DB().Model(&entity.Link{}).Where("app = ?", app)
	if req.Kind != nil {
		db = db.Where("kind = ?", *req.Kind)
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}
	if req.Keyword != "" {
		like := "%" + req.Keyword + "%"
		db = db.Where("(code LIKE ? OR title LIKE ? OR remark LIKE ?)", like, like, like)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []*entity.Link
	err := page.SearchScopes(db, &req.Search).
		Select("id, app, code, kind, title, remark, status, created_at, updated_at").
		Find(&list).Error
	return list, uint32(total), err
}

// CreateLink 创建短链。
func (r *Link) CreateLink(ctx core.Context, app string, link *entity.Link) (uint32, error) {
	link.App = app
	if err := ctx.DB().Create(link).Error; err != nil {
		return 0, err
	}
	return link.Id, nil
}

// UpdateLink 更新短链内容字段。
func (r *Link) UpdateLink(ctx core.Context, app string, link *entity.Link) error {
	return ctx.DB().Model(&entity.Link{}).
		Where("app = ? AND id = ?", app, link.Id).
		Updates(map[string]any{
			"title":   link.Title,
			"remark":  link.Remark,
			"content": link.Content,
			"status":  link.Status,
		}).Error
}

// DeleteLink 删除应用下的短链。
func (r *Link) DeleteLink(ctx core.Context, app string, id uint32) error {
	return ctx.DB().Where("app = ? AND id = ?", app, id).Delete(&entity.Link{}).Error
}

var _ repository.Link = (*Link)(nil)
