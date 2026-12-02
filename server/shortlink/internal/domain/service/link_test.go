package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	apierrors "github.com/limes-cloud/shortlink/api/errors"
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/types"
)

type fakeLinkRepo struct {
	byID       map[uint32]*entity.Link
	byCode     map[string]*entity.Link
	nextID     uint32
	getByCodeN int
}

func newFakeLinkRepo() *fakeLinkRepo {
	return &fakeLinkRepo{
		byID:   map[uint32]*entity.Link{},
		byCode: map[string]*entity.Link{},
	}
}

func (r *fakeLinkRepo) GetLink(_ core.Context, app string, id uint32) (*entity.Link, error) {
	item := r.byID[id]
	if item == nil || item.App != app {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *item
	return &copy, nil
}

func (r *fakeLinkRepo) GetLinkByCode(_ core.Context, code string) (*entity.Link, error) {
	r.getByCodeN++
	item := r.byCode[code]
	if item == nil {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *item
	return &copy, nil
}

func (r *fakeLinkRepo) ListLink(
	_ core.Context, app string, _ *types.ListLinkRequest,
) ([]*entity.Link, uint32, error) {
	var list []*entity.Link
	for _, item := range r.byID {
		if item.App == app {
			copy := *item
			list = append(list, &copy)
		}
	}
	return list, uint32(len(list)), nil
}

func (r *fakeLinkRepo) CreateLink(
	_ core.Context, app string, item *entity.Link,
) (uint32, error) {
	if _, exists := r.byCode[item.Code]; exists {
		return 0, errors.New("duplicate")
	}
	r.nextID++
	item.Id = r.nextID
	item.App = app
	item.CreatedAt = time.Now().Unix()
	item.UpdatedAt = item.CreatedAt
	copy := *item
	r.byID[item.Id] = &copy
	r.byCode[item.Code] = &copy
	return item.Id, nil
}

func (r *fakeLinkRepo) UpdateLink(_ core.Context, app string, item *entity.Link) error {
	current := r.byID[item.Id]
	if current == nil || current.App != app {
		return gorm.ErrRecordNotFound
	}
	current.Title = item.Title
	current.Remark = item.Remark
	current.Content = item.Content
	current.Status = item.Status
	current.UpdatedAt++
	return nil
}

func (r *fakeLinkRepo) DeleteLink(_ core.Context, app string, id uint32) error {
	current := r.byID[id]
	if current == nil || current.App != app {
		return gorm.ErrRecordNotFound
	}
	delete(r.byID, id)
	delete(r.byCode, current.Code)
	return nil
}

type fakeLinkCache struct {
	items    map[string]*entity.Link
	setCalls int
	nxCalls  int
	delCalls int
}

func newFakeLinkCache() *fakeLinkCache {
	return &fakeLinkCache{items: map[string]*entity.Link{}}
}

func (c *fakeLinkCache) GetLinkCache(
	_ core.Context, code string,
) (*entity.Link, bool, error) {
	item := c.items[code]
	if item == nil {
		return nil, false, nil
	}
	copy := *item
	return &copy, true, nil
}

func (c *fakeLinkCache) SetLinkCache(
	_ core.Context, item *entity.Link, _ time.Duration,
) error {
	c.setCalls++
	copy := *item
	c.items[item.Code] = &copy
	return nil
}

func (c *fakeLinkCache) SetLinkCacheIfAbsent(
	_ core.Context, item *entity.Link, _ time.Duration,
) error {
	c.nxCalls++
	if c.items[item.Code] == nil {
		copy := *item
		c.items[item.Code] = &copy
	}
	return nil
}

func (c *fakeLinkCache) DeleteLinkCache(_ core.Context, code string) error {
	c.delCalls++
	delete(c.items, code)
	return nil
}

func testContext() core.Context {
	return core.MustContext(context.Background())
}

func TestCreateLinkNormalizesAndCaches(t *testing.T) {
	repo := newFakeLinkRepo()
	cache := newFakeLinkCache()
	srv := NewLink(repo, cache, "https://dzurl.com/")

	item, err := srv.CreateLink(testContext(), "psou", &types.CreateLinkRequest{
		Code:    "abc12345",
		Kind:    entity.LinkKindRedirect,
		Title:   "测试链接",
		Content: "https://pan.baidu.com/s/example?pwd=1234",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.Code != "abc12345" || item.Kind != entity.LinkKindRedirect {
		t.Fatalf("unexpected item: %#v", item)
	}
	if got := srv.PublicURL(item.Code); got != "https://dzurl.com/abc12345" {
		t.Fatalf("public url = %q", got)
	}
	if cache.items[item.Code] == nil {
		t.Fatal("created enabled link was not cached")
	}
}

func TestResolveLinkCacheHitSkipsDatabase(t *testing.T) {
	repo := newFakeLinkRepo()
	cache := newFakeLinkCache()
	srv := NewLink(repo, cache, "https://dzurl.com")
	cache.items["cached01"] = &entity.Link{
		Code:    "cached01",
		Kind:    entity.LinkKindHTML,
		Content: "<html><body>cached</body></html>",
		Status:  entity.LinkStatusEnabled,
	}

	item, err := srv.ResolveLink(testContext(), "cached01")
	if err != nil {
		t.Fatal(err)
	}
	if item.Content != "<html><body>cached</body></html>" {
		t.Fatalf("content = %q", item.Content)
	}
	if repo.getByCodeN != 0 {
		t.Fatalf("database queried %d times on cache hit", repo.getByCodeN)
	}
}

func TestResolveLinkMissFillsCache(t *testing.T) {
	repo := newFakeLinkRepo()
	cache := newFakeLinkCache()
	srv := NewLink(repo, cache, "https://dzurl.com")
	repo.byCode["miss0001"] = &entity.Link{
		Code:    "miss0001",
		Kind:    entity.LinkKindRedirect,
		Content: "https://example.com/path",
		Status:  entity.LinkStatusEnabled,
	}

	item, err := srv.ResolveLink(testContext(), "miss0001")
	if err != nil {
		t.Fatal(err)
	}
	if item.Content != "https://example.com/path" {
		t.Fatalf("content = %q", item.Content)
	}
	if repo.getByCodeN != 1 || cache.nxCalls != 1 || cache.items["miss0001"] == nil {
		t.Fatalf("database=%d nx=%d cache=%#v", repo.getByCodeN, cache.nxCalls, cache.items)
	}
}

func TestResolveLinkDisabledReturnsNotFound(t *testing.T) {
	repo := newFakeLinkRepo()
	cache := newFakeLinkCache()
	srv := NewLink(repo, cache, "https://dzurl.com")
	repo.byCode["disabled"] = &entity.Link{
		Code:   "disabled",
		Kind:   entity.LinkKindHTML,
		Status: entity.LinkStatusDisabled,
	}

	_, err := srv.ResolveLink(testContext(), "disabled")
	if !apierrors.IsShortlinkNotFoundError(err) {
		t.Fatalf("err = %v", err)
	}
	if cache.nxCalls != 0 {
		t.Fatal("disabled link was cached")
	}
}

func TestCreateLinkRejectsInvalidRedirect(t *testing.T) {
	srv := NewLink(newFakeLinkRepo(), newFakeLinkCache(), "https://dzurl.com")
	_, err := srv.CreateLink(testContext(), "psou", &types.CreateLinkRequest{
		Code:    "badurl",
		Kind:    entity.LinkKindRedirect,
		Content: "javascript:alert(1)",
	})
	if !apierrors.IsShortlinkUrlInvalidError(err) {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateLinkInvalidatesAndWritesCache(t *testing.T) {
	repo := newFakeLinkRepo()
	cache := newFakeLinkCache()
	srv := NewLink(repo, cache, "https://dzurl.com")
	repo.nextID = 1
	item := &entity.Link{
		App:       "psou",
		Code:      "update01",
		Kind:      entity.LinkKindRedirect,
		Title:     "old",
		Content:   "https://old.example",
		Status:    entity.LinkStatusEnabled,
		BaseModel: modelBase(1),
	}
	repo.byID[1] = item
	repo.byCode[item.Code] = item
	cache.items[item.Code] = item

	updated, err := srv.UpdateLink(testContext(), "psou", &types.UpdateLinkRequest{
		ID:      1,
		Title:   "new",
		Content: "https://new.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Content != "https://new.example" {
		t.Fatalf("content = %q", updated.Content)
	}
	if cache.setCalls == 0 || cache.items[item.Code].Content != "https://new.example" {
		t.Fatalf("updated cache = %#v", cache.items[item.Code])
	}
}

func TestGenerateCode(t *testing.T) {
	for i := 0; i < 100; i++ {
		code, err := generateCode()
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateGeneratedCodeLength(code); err != nil {
			t.Fatal(err)
		}
	}
}
