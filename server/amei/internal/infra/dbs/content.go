package dbs

import (
	"time"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Content 内容和内容分类仓储。
type Content struct{}

// NewContent 创建内容仓储。
func NewContent() *Content {
	return &Content{}
}

// GetCategory 查询内容分类。
func (r *Content) GetCategory(
	ctx core.Context,
	app string,
	id uint64,
) (*entity.ContentCategory, error) {
	var item entity.ContentCategory
	return &item, ctx.DB().Where("app = ? AND id = ?", app, id).First(&item).Error
}

// GetCategoryByName 按名称查询内容分类。
func (r *Content) GetCategoryByName(
	ctx core.Context,
	app, name string,
) (*entity.ContentCategory, error) {
	var item entity.ContentCategory
	return &item, ctx.DB().Where("app = ? AND name = ?", app, name).First(&item).Error
}

// ListCategories 分页查询内容分类。
func (r *Content) ListCategories(
	ctx core.Context,
	req *types.ListContentCategoryRequest,
) ([]*entity.ContentCategory, uint64, error) {
	query := ctx.DB().Model(&entity.ContentCategory{}).Where("app = ?", req.App)
	if req.Name != nil && *req.Name != "" {
		query = query.Where("name LIKE ?", "%"+*req.Name+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*entity.ContentCategory
	err := query.Order("id ASC").Offset(offset(req.Page, req.PageSize)).Limit(int(req.PageSize)).Find(&list).Error
	return list, uint64(total), err
}

// CreateCategory 创建内容分类。
func (r *Content) CreateCategory(
	ctx core.Context,
	item *entity.ContentCategory,
) (uint64, error) {
	setCreateTimes(&item.CreatedAt, &item.UpdatedAt)
	return item.ID, ctx.DB().Create(item).Error
}

// UpdateCategory 更新内容分类。
func (r *Content) UpdateCategory(ctx core.Context, item *entity.ContentCategory) error {
	item.UpdatedAt = time.Now().Unix()
	return ctx.DB().Save(item).Error
}

// DeleteCategory 删除内容分类。
func (r *Content) DeleteCategory(ctx core.Context, app string, id uint64) error {
	return ctx.DB().Where("app = ? AND id = ?", app, id).Delete(&entity.ContentCategory{}).Error
}

// CountContentsByCategory 统计分类下的内容数量。
func (r *Content) CountContentsByCategory(
	ctx core.Context,
	app string,
	categoryID uint64,
) (int64, error) {
	var count int64
	err := ctx.DB().Model(&entity.Content{}).
		Where("app = ? AND category_id = ?", app, categoryID).
		Count(&count).Error
	return count, err
}

// Get 查询内容。
func (r *Content) Get(ctx core.Context, app string, id uint64) (*entity.Content, error) {
	var item entity.Content
	return &item, ctx.DB().Where("app = ? AND id = ?", app, id).First(&item).Error
}

// List 分页查询内容。
func (r *Content) List(
	ctx core.Context,
	req *types.ListContentRequest,
) ([]*entity.Content, uint64, error) {
	query := ctx.DB().Model(&entity.Content{}).Where("app = ?", req.App)
	if req.CategoryID != nil {
		query = query.Where("category_id = ?", *req.CategoryID)
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}
	if req.Keyword != nil && *req.Keyword != "" {
		keyword := "%" + *req.Keyword + "%"
		query = query.Where("(title LIKE ? OR text LIKE ?)", keyword, keyword)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*entity.Content
	err := query.Order("id DESC").Offset(offset(req.Page, req.PageSize)).Limit(int(req.PageSize)).Find(&list).Error
	return list, uint64(total), err
}

// Create 创建内容。
func (r *Content) Create(ctx core.Context, item *entity.Content) (uint64, error) {
	setCreateTimes(&item.CreatedAt, &item.UpdatedAt)
	return item.ID, ctx.DB().Create(item).Error
}

// Update 更新内容。
func (r *Content) Update(ctx core.Context, item *entity.Content) error {
	item.UpdatedAt = time.Now().Unix()
	return ctx.DB().Save(item).Error
}

// Delete 软删除内容。
func (r *Content) Delete(ctx core.Context, app string, id uint64) error {
	return ctx.DB().Model(&entity.Content{}).Where("app = ? AND id = ?", app, id).
		Updates(map[string]any{"status": 3, "updated_at": time.Now().Unix()}).Error
}

var _ repository.Content = (*Content)(nil)
