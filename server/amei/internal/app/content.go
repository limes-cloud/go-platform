package app

import (
	"context"

	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"

	api "github.com/limes-cloud/amei/api/content"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/types"
)

// Content 内容 HTTP/gRPC handler。
type Content struct {
	api.UnimplementedContentServer
	srv *service.Content
}

// NewContent 创建内容 handler。
func NewContent() *Content {
	return &Content{srv: contentService()}
}

func init() {
	register(func(hs *http.Server, gs *grpc.Server) {
		srv := NewContent()
		api.RegisterContentHTTPServer(hs, srv)
		api.RegisterContentServer(gs, srv)
	})
}

// GetContentCategory 查询内容分类。
func (h *Content) GetContentCategory(
	c context.Context,
	req *api.GetContentCategoryRequest,
) (*api.GetContentCategoryResponse, error) {
	ctx := core.MustContext(c)
	item, err := h.srv.GetCategory(ctx, ctx.AppKey(), req.CategoryId)
	if err != nil {
		return nil, err
	}
	return &api.GetContentCategoryResponse{Category: categoryItem(item)}, nil
}

// ListContentCategory 分页查询内容分类。
func (h *Content) ListContentCategory(
	c context.Context,
	req *api.ListContentCategoryRequest,
) (*api.ListContentCategoryResponse, error) {
	ctx := core.MustContext(c)
	list, total, err := h.srv.ListCategories(ctx, &types.ListContentCategoryRequest{
		App: ctx.AppKey(), Page: req.Page, PageSize: req.PageSize, Name: req.Name,
	})
	if err != nil {
		return nil, err
	}
	response := &api.ListContentCategoryResponse{
		Total: uint32(total), List: make([]*api.ContentCategoryItem, 0, len(list)),
	}
	for _, item := range list {
		response.List = append(response.List, categoryItem(item))
	}
	return response, nil
}

// CreateContentCategory 创建内容分类。
func (h *Content) CreateContentCategory(
	c context.Context,
	req *api.CreateContentCategoryRequest,
) (*api.CreateContentCategoryResponse, error) {
	ctx := core.MustContext(c)
	id, err := h.srv.CreateCategory(ctx, &entity.ContentCategory{App: ctx.AppKey(), Name: req.Name})
	if err != nil {
		return nil, err
	}
	return &api.CreateContentCategoryResponse{Id: id}, nil
}

// UpdateContentCategory 更新内容分类。
func (h *Content) UpdateContentCategory(
	c context.Context,
	req *api.UpdateContentCategoryRequest,
) (*api.UpdateContentCategoryResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.UpdateCategory(ctx, &entity.ContentCategory{
		ID: req.Id, App: ctx.AppKey(), Name: req.Name,
	}); err != nil {
		return nil, err
	}
	return &api.UpdateContentCategoryResponse{}, nil
}

// DeleteContentCategory 删除内容分类。
func (h *Content) DeleteContentCategory(
	c context.Context,
	req *api.DeleteContentCategoryRequest,
) (*api.DeleteContentCategoryResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.DeleteCategory(ctx, ctx.AppKey(), req.CategoryId); err != nil {
		return nil, err
	}
	return &api.DeleteContentCategoryResponse{}, nil
}

// GetContent 查询内容。
func (h *Content) GetContent(
	c context.Context,
	req *api.GetContentRequest,
) (*api.GetContentResponse, error) {
	ctx := core.MustContext(c)
	item, err := h.srv.Get(ctx, ctx.AppKey(), req.ContentId)
	if err != nil {
		return nil, err
	}
	return &api.GetContentResponse{Content: contentItem(item)}, nil
}

// ListContent 分页查询内容。
func (h *Content) ListContent(
	c context.Context,
	req *api.ListContentRequest,
) (*api.ListContentResponse, error) {
	ctx := core.MustContext(c)
	list, total, err := h.srv.List(ctx, &types.ListContentRequest{
		App: ctx.AppKey(), Page: req.Page, PageSize: req.PageSize,
		CategoryID: req.CategoryId, Status: req.Status, Keyword: req.Keyword,
	})
	if err != nil {
		return nil, err
	}
	response := &api.ListContentResponse{
		Total: uint32(total), List: make([]*api.ContentItem, 0, len(list)),
	}
	for _, item := range list {
		response.List = append(response.List, contentItem(item))
	}
	return response, nil
}

// CreateContent 创建内容。
func (h *Content) CreateContent(
	c context.Context,
	req *api.CreateContentRequest,
) (*api.CreateContentResponse, error) {
	ctx := core.MustContext(c)
	id, err := h.srv.Create(ctx, &entity.Content{
		App: ctx.AppKey(), CategoryID: req.CategoryId, Title: req.Title,
		Cover: req.Cover, Text: req.Text, Video: req.Video, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	return &api.CreateContentResponse{Id: id}, nil
}

// UpdateContent 更新内容。
func (h *Content) UpdateContent(
	c context.Context,
	req *api.UpdateContentRequest,
) (*api.UpdateContentResponse, error) {
	ctx := core.MustContext(c)
	item, err := h.srv.Get(ctx, ctx.AppKey(), req.Id)
	if err != nil {
		return nil, err
	}
	if req.CategoryId != nil {
		item.CategoryID = *req.CategoryId
	}
	if req.Title != nil {
		item.Title = *req.Title
	}
	if req.Cover != nil {
		item.Cover = *req.Cover
	}
	if req.Text != nil {
		item.Text = *req.Text
	}
	if req.Video != nil {
		item.Video = *req.Video
	}
	if req.Status != nil {
		item.Status = *req.Status
	}
	if err := h.srv.Update(ctx, item); err != nil {
		return nil, err
	}
	return &api.UpdateContentResponse{}, nil
}

// DeleteContent 删除内容。
func (h *Content) DeleteContent(
	c context.Context,
	req *api.DeleteContentRequest,
) (*api.DeleteContentResponse, error) {
	ctx := core.MustContext(c)
	if err := h.srv.Delete(ctx, ctx.AppKey(), req.ContentId); err != nil {
		return nil, err
	}
	return &api.DeleteContentResponse{}, nil
}

func categoryItem(item *entity.ContentCategory) *api.ContentCategoryItem {
	return &api.ContentCategoryItem{
		Id: item.ID, Name: item.Name, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func contentItem(item *entity.Content) *api.ContentItem {
	return &api.ContentItem{
		Id: item.ID, CategoryId: item.CategoryID, Title: item.Title, Cover: item.Cover,
		Text: item.Text, Video: item.Video, Status: item.Status,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}
