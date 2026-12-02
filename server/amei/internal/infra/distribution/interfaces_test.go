package distribution

import (
	"context"
	"testing"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/types"
)

type testChannel struct {
	descriptor repository.Descriptor
}

func (c testChannel) Descriptor() repository.Descriptor {
	return c.descriptor
}

func (c testChannel) CheckAccount(
	core.Context,
	types.Account,
) (*types.Session, error) {
	return &types.Session{Status: types.SessionStatusActive}, nil
}

func (c testChannel) Publish(
	core.Context,
	types.PublishRequest,
) (*types.PublishResult, error) {
	return &types.PublishResult{Status: types.PublishStatusPublished}, nil
}

func TestRegistryRegisterAndResolve(t *testing.T) {
	channel := testChannel{
		descriptor: repository.Descriptor{
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
		},
	}
	registry, err := NewRegistry(channel)
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	resolved, ok := registry.Resolve(core.MustContext(context.Background()), types.ChannelTieba)
	if !ok {
		t.Fatal("expected tieba channel")
	}
	if resolved.Descriptor().ChannelCode != types.ChannelTieba {
		t.Fatalf("unexpected channel code: %q", resolved.Descriptor().ChannelCode)
	}
	if err := registry.Register(channel); err == nil {
		t.Fatal("expected duplicate registration error")
	}
}

func TestPublishThroughRegistry(t *testing.T) {
	channel := testChannel{
		descriptor: repository.Descriptor{
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			ContentTypes: map[types.ContentType]repository.ContentCapability{
				types.ContentTypeArticle: {Supported: true},
			},
		},
	}
	registry, err := NewRegistry(channel)
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	distributionService := service.NewDistribution(registry, nil)
	result, err := distributionService.Publish(core.MustContext(context.Background()), &types.PublishRequest{
		ChannelCode: types.ChannelTieba,
		Content:     types.Content{Type: types.ContentTypeArticle},
	})
	if err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if result.Status != types.PublishStatusPublished {
		t.Fatalf("status = %q", result.Status)
	}
}
