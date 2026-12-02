package service

import (
	"testing"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

type platformResolverStub struct {
	descriptors []repository.Descriptor
}

type platformCatalogStub struct {
	platforms []repository.PlatformDescriptor
}

func (s platformCatalogStub) ListPlatforms(_ core.Context) []repository.PlatformDescriptor {
	return s.platforms
}

func (s platformCatalogStub) ResolvePlatform(
	_ core.Context,
	code types.PlatformCode,
) (repository.PlatformDescriptor, bool) {
	for _, platform := range s.platforms {
		if platform.PlatformCode == code {
			return platform, true
		}
	}
	return repository.PlatformDescriptor{}, false
}

func (s platformResolverStub) Resolve(
	_ core.Context,
	code types.ChannelCode,
) (repository.Channel, bool) {
	for _, descriptor := range s.descriptors {
		if descriptor.ChannelCode == code {
			return platformChannelStub{descriptor: descriptor}, true
		}
	}
	return nil, false
}

func (s platformResolverStub) List(_ core.Context) []repository.Channel {
	list := make([]repository.Channel, 0, len(s.descriptors))
	for _, descriptor := range s.descriptors {
		list = append(list, platformChannelStub{descriptor: descriptor})
	}
	return list
}

type platformChannelStub struct {
	descriptor repository.Descriptor
}

func (s platformChannelStub) Descriptor() repository.Descriptor {
	return s.descriptor.Clone()
}

func TestPlatformListReturnsImplementedDescriptors(t *testing.T) {
	catalog := platformCatalogStub{platforms: []repository.PlatformDescriptor{
		{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
		{PlatformCode: types.PlatformWechatMP, PlatformName: "微信公众号"},
	}}
	srv := NewPlatform(catalog, platformResolverStub{descriptors: []repository.Descriptor{
		{
			PlatformCode: types.PlatformBaidu,
			PlatformName: "百度",
			ChannelCode:  types.ChannelTieba,
			ChannelName:  "百度贴吧",
		},
	}})
	list, total, err := srv.List(core.Context{}, &types.ListPlatformRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("unexpected platform list: total=%d list=%+v", total, list)
	}
	if list[0].PlatformCode != types.PlatformBaidu ||
		len(list[0].Channels) != 1 ||
		list[0].Channels[0].ChannelCode != types.ChannelTieba {
		t.Fatalf("unexpected baidu platform: %+v", list[0])
	}
	if list[1].PlatformCode != types.PlatformWechatMP || len(list[1].Channels) != 0 {
		t.Fatalf("unexpected wechat platform: %+v", list[1])
	}
}

func TestPlatformListFiltersAndPaginates(t *testing.T) {
	catalog := platformCatalogStub{platforms: []repository.PlatformDescriptor{
		{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
		{PlatformCode: types.PlatformWechatMP, PlatformName: "微信公众号"},
	}}
	srv := NewPlatform(catalog, platformResolverStub{})
	active := int32(1)
	keyword := "微信"
	list, total, err := srv.List(core.Context{}, &types.ListPlatformRequest{
		Page: 1, PageSize: 1, Keyword: &keyword, Status: &active,
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].PlatformCode != types.PlatformWechatMP {
		t.Fatalf("unexpected filtered platforms: total=%d list=%+v", total, list)
	}

	inactive := int32(0)
	list, total, err = srv.List(core.Context{}, &types.ListPlatformRequest{
		Page: 1, PageSize: 10, Status: &inactive,
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(list) != 0 {
		t.Fatalf("inactive platforms = %+v, total=%d; want empty", list, total)
	}
}

func TestAccountCreateChannelUsesAccountPlatform(t *testing.T) {
	repo := newAccountRepoStub()
	repo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", UserID: "baidu-user-1",
	}
	srv := NewAccount(repo, platformCatalogStub{platforms: []repository.PlatformDescriptor{
		{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
	}}, platformResolverStub{descriptors: []repository.Descriptor{
		{
			PlatformCode: types.PlatformBaidu,
			PlatformName: "百度",
			ChannelCode:  types.ChannelTieba,
			ChannelName:  "百度贴吧",
		},
	}}, nil, nil)
	id, err := srv.CreateChannel(core.Context{}, "amei", &types.CreateAccountChannelRequest{
		AccountID: 1, ChannelCode: "tieba", Quota: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.channels[id].ChannelCode != "tieba" {
		t.Fatalf("channel code = %q, want tieba", repo.channels[id].ChannelCode)
	}
	if repo.channels[id].ChannelUserID != "baidu-user-1" {
		t.Fatalf("channel user ID = %q, want baidu-user-1", repo.channels[id].ChannelUserID)
	}
	if repo.channels[id].Quota != -1 {
		t.Fatalf("quota = %d, want -1", repo.channels[id].Quota)
	}
}

func TestAccountCreateChannelRejectsInvalidQuota(t *testing.T) {
	repo := newAccountRepoStub()
	repo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", UserID: "baidu-user-1",
	}
	srv := NewAccount(repo, platformCatalogStub{}, platformResolverStub{descriptors: []repository.Descriptor{
		{
			PlatformCode: types.PlatformBaidu,
			PlatformName: "百度",
			ChannelCode:  types.ChannelTieba,
			ChannelName:  "百度贴吧",
		},
	}}, nil, nil)
	if _, err := srv.CreateChannel(core.Context{}, "amei", &types.CreateAccountChannelRequest{
		AccountID: 1, ChannelCode: "tieba", Quota: -2,
	}); err == nil {
		t.Fatal("CreateChannel() error = nil, want invalid quota error")
	}
	if len(repo.channels) != 0 {
		t.Fatalf("channels = %d, want 0", len(repo.channels))
	}
}
