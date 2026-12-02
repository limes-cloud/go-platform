package repository

import (
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/types"
)

// Content 内容和内容分类仓储。
type Content interface {
	GetCategory(ctx core.Context, app string, id uint64) (*entity.ContentCategory, error)
	GetCategoryByName(ctx core.Context, app, name string) (*entity.ContentCategory, error)
	ListCategories(
		ctx core.Context,
		req *types.ListContentCategoryRequest,
	) ([]*entity.ContentCategory, uint64, error)
	CreateCategory(ctx core.Context, item *entity.ContentCategory) (uint64, error)
	UpdateCategory(ctx core.Context, item *entity.ContentCategory) error
	DeleteCategory(ctx core.Context, app string, id uint64) error
	CountContentsByCategory(ctx core.Context, app string, categoryID uint64) (int64, error)

	Get(ctx core.Context, app string, id uint64) (*entity.Content, error)
	List(ctx core.Context, req *types.ListContentRequest) ([]*entity.Content, uint64, error)
	Create(ctx core.Context, item *entity.Content) (uint64, error)
	Update(ctx core.Context, item *entity.Content) error
	Delete(ctx core.Context, app string, id uint64) error
}
