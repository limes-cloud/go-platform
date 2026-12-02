package service

import (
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

// Content 内容和内容分类业务服务。
type Content struct {
	repo repository.Content
}

// NewContent 创建内容业务服务。
func NewContent(repo repository.Content) *Content {
	return &Content{repo: repo}
}

// GetCategory 查询内容分类。
func (s *Content) GetCategory(
	ctx core.Context,
	app string,
	id uint64,
) (*entity.ContentCategory, error) {
	item, err := s.repo.GetCategory(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ErrorNotFound("content category")
	}
	return item, dbError(err)
}

// ListCategories 分页查询内容分类。
func (s *Content) ListCategories(
	ctx core.Context,
	req *types.ListContentCategoryRequest,
) ([]*entity.ContentCategory, uint64, error) {
	items, total, err := s.repo.ListCategories(ctx, req)
	return items, total, dbError(err)
}

// CreateCategory 创建内容分类。
func (s *Content) CreateCategory(
	ctx core.Context,
	item *entity.ContentCategory,
) (uint64, error) {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return 0, apierrors.ErrorInvalidArgument("category name is required")
	}
	if _, err := s.repo.GetCategoryByName(ctx, item.App, item.Name); err == nil {
		return 0, apierrors.ErrorConflict("category name already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, dbError(err)
	}
	item.CreatedAt = time.Now().Unix()
	item.UpdatedAt = item.CreatedAt
	id, err := s.repo.CreateCategory(ctx, item)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return 0, apierrors.ErrorConflict("category name already exists")
		}
		return 0, dbError(err)
	}
	return id, nil
}

// UpdateCategory 更新内容分类。
func (s *Content) UpdateCategory(
	ctx core.Context,
	item *entity.ContentCategory,
) error {
	current, err := s.GetCategory(ctx, item.App, item.ID)
	if err != nil {
		return err
	}
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return apierrors.ErrorInvalidArgument("category name is required")
	}
	if current.Name != item.Name {
		if _, err := s.repo.GetCategoryByName(ctx, item.App, item.Name); err == nil {
			return apierrors.ErrorConflict("category name already exists")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return dbError(err)
		}
	}
	item.CreatedAt = current.CreatedAt
	if err := s.repo.UpdateCategory(ctx, item); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return apierrors.ErrorConflict("category name already exists")
		}
		return dbError(err)
	}
	return nil
}

// DeleteCategory 删除未被内容引用的分类。
func (s *Content) DeleteCategory(ctx core.Context, app string, id uint64) error {
	if _, err := s.GetCategory(ctx, app, id); err != nil {
		return err
	}
	count, err := s.repo.CountContentsByCategory(ctx, app, id)
	if err != nil {
		return dbError(err)
	}
	if count > 0 {
		return apierrors.ErrorConflict("category is referenced by content")
	}
	return dbError(s.repo.DeleteCategory(ctx, app, id))
}

// Get 查询内容。
func (s *Content) Get(ctx core.Context, app string, id uint64) (*entity.Content, error) {
	item, err := s.repo.Get(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ErrorNotFound("content")
	}
	return item, dbError(err)
}

// List 分页查询内容。
func (s *Content) List(
	ctx core.Context,
	req *types.ListContentRequest,
) ([]*entity.Content, uint64, error) {
	items, total, err := s.repo.List(ctx, req)
	return items, total, dbError(err)
}

// Create 创建内容。
func (s *Content) Create(ctx core.Context, item *entity.Content) (uint64, error) {
	if err := s.validate(ctx, item); err != nil {
		return 0, err
	}
	item.CreatedAt = time.Now().Unix()
	item.UpdatedAt = item.CreatedAt
	id, err := s.repo.Create(ctx, item)
	return id, dbError(err)
}

// Update 更新内容。
func (s *Content) Update(ctx core.Context, item *entity.Content) error {
	current, err := s.Get(ctx, item.App, item.ID)
	if err != nil {
		return err
	}
	if err := s.validate(ctx, item); err != nil {
		return err
	}
	item.CreatedAt = current.CreatedAt
	return dbError(s.repo.Update(ctx, item))
}

// Delete 删除内容。
func (s *Content) Delete(ctx core.Context, app string, id uint64) error {
	if _, err := s.Get(ctx, app, id); err != nil {
		return err
	}
	return dbError(s.repo.Delete(ctx, app, id))
}

func (s *Content) validate(ctx core.Context, item *entity.Content) error {
	item.Title = strings.TrimSpace(item.Title)
	item.Cover = strings.TrimSpace(item.Cover)
	item.Text = strings.TrimSpace(item.Text)
	item.Video = strings.TrimSpace(item.Video)
	if item.CategoryID == 0 {
		return apierrors.ErrorInvalidArgument("categoryId is required")
	}
	if item.Title == "" || item.Text == "" {
		return apierrors.ErrorInvalidArgument("title and text are required")
	}
	if item.Cover == "" {
		return apierrors.ErrorInvalidArgument("cover is required")
	}
	if _, err := s.GetCategory(ctx, item.App, item.CategoryID); err != nil {
		return err
	}
	return nil
}
