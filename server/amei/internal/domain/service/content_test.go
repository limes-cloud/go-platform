package service

import (
	"testing"

	"gorm.io/gorm"

	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/types"
)

type contentRepoStub struct {
	categories map[uint64]*entity.ContentCategory
	contents   map[uint64]*entity.Content
}

func (s *contentRepoStub) GetCategory(
	_ core.Context,
	_ string,
	id uint64,
) (*entity.ContentCategory, error) {
	if item, ok := s.categories[id]; ok {
		return item, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *contentRepoStub) GetCategoryByName(
	_ core.Context,
	_ string,
	name string,
) (*entity.ContentCategory, error) {
	for _, item := range s.categories {
		if item.Name == name {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *contentRepoStub) ListCategories(
	_ core.Context,
	_ *types.ListContentCategoryRequest,
) ([]*entity.ContentCategory, uint64, error) {
	list := make([]*entity.ContentCategory, 0, len(s.categories))
	for _, item := range s.categories {
		list = append(list, item)
	}
	return list, uint64(len(list)), nil
}

func (s *contentRepoStub) CreateCategory(_ core.Context, item *entity.ContentCategory) (uint64, error) {
	item.ID = uint64(len(s.categories) + 1)
	s.categories[item.ID] = item
	return item.ID, nil
}

func (s *contentRepoStub) UpdateCategory(_ core.Context, item *entity.ContentCategory) error {
	s.categories[item.ID] = item
	return nil
}

func (s *contentRepoStub) DeleteCategory(_ core.Context, _ string, id uint64) error {
	delete(s.categories, id)
	return nil
}

func (s *contentRepoStub) CountContentsByCategory(_ core.Context, _ string, categoryID uint64) (int64, error) {
	var count int64
	for _, item := range s.contents {
		if item.CategoryID == categoryID {
			count++
		}
	}
	return count, nil
}

func (s *contentRepoStub) Get(_ core.Context, _ string, id uint64) (*entity.Content, error) {
	if item, ok := s.contents[id]; ok {
		return item, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *contentRepoStub) List(
	_ core.Context,
	_ *types.ListContentRequest,
) ([]*entity.Content, uint64, error) {
	list := make([]*entity.Content, 0, len(s.contents))
	for _, item := range s.contents {
		list = append(list, item)
	}
	return list, uint64(len(list)), nil
}

func (s *contentRepoStub) Create(_ core.Context, item *entity.Content) (uint64, error) {
	item.ID = uint64(len(s.contents) + 1)
	s.contents[item.ID] = item
	return item.ID, nil
}

func (s *contentRepoStub) Update(_ core.Context, item *entity.Content) error {
	s.contents[item.ID] = item
	return nil
}

func (s *contentRepoStub) Delete(_ core.Context, _ string, id uint64) error {
	delete(s.contents, id)
	return nil
}

func TestContentRequiresExistingCategory(t *testing.T) {
	srv := NewContent(&contentRepoStub{
		categories: map[uint64]*entity.ContentCategory{},
		contents:   map[uint64]*entity.Content{},
	})
	_, err := srv.Create(core.Context{}, &entity.Content{
		App: "amei", CategoryID: 1, Title: "标题", Text: "正文", Cover: "https://example.com/cover.jpg",
	})
	if err == nil || !apierrors.IsNotFound(err) {
		t.Fatalf("expected category not found, got %v", err)
	}
}

func TestContentRequiresCover(t *testing.T) {
	srv := NewContent(&contentRepoStub{
		categories: map[uint64]*entity.ContentCategory{
			1: {ID: 1, App: "amei", Name: "书评"},
		},
		contents: map[uint64]*entity.Content{},
	})
	_, err := srv.Create(core.Context{}, &entity.Content{
		App: "amei", CategoryID: 1, Title: "标题", Text: "正文",
	})
	if err == nil || !apierrors.IsInvalidArgument(err) {
		t.Fatalf("expected invalid argument, got %v", err)
	}
}

func TestContentCategoryCannotDeleteWhenReferenced(t *testing.T) {
	repo := &contentRepoStub{
		categories: map[uint64]*entity.ContentCategory{
			1: {ID: 1, App: "amei", Name: "书评"},
		},
		contents: map[uint64]*entity.Content{
			1: {ID: 1, App: "amei", CategoryID: 1},
		},
	}
	srv := NewContent(repo)
	err := srv.DeleteCategory(core.Context{}, "amei", 1)
	if err == nil || !apierrors.IsConflict(err) {
		t.Fatalf("expected conflict, got %v", err)
	}
}
