package service

import (
	"context"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

type distributionResolverStub struct {
	channel repository.Channel
}

func (s distributionResolverStub) Resolve(core.Context, types.ChannelCode) (repository.Channel, bool) {
	return s.channel, s.channel != nil
}

func (s distributionResolverStub) List(core.Context) []repository.Channel {
	if s.channel == nil {
		return nil
	}
	return []repository.Channel{s.channel}
}

type distributionPublisherStub struct {
	calls  int
	result *types.PublishResult
	err    error
}

func (s *distributionPublisherStub) Descriptor() repository.Descriptor {
	return repository.Descriptor{
		PlatformCode: types.PlatformBaidu,
		PlatformName: "百度",
		ChannelCode:  types.ChannelTieba,
		ChannelName:  "百度贴吧",
		ContentTypes: map[types.ContentType]repository.ContentCapability{
			types.ContentTypeArticle: {Supported: true},
		},
	}
}

func (s *distributionPublisherStub) Publish(
	core.Context,
	types.PublishRequest,
) (*types.PublishResult, error) {
	s.calls++
	return s.result, s.err
}

type distributionAttemptStoreStub struct {
	items map[string]*entity.DistributionAttempt
}

func newDistributionAttemptStoreStub() *distributionAttemptStoreStub {
	return &distributionAttemptStoreStub{items: make(map[string]*entity.DistributionAttempt)}
}

func distributionTestContext() core.Context {
	ctx := core.MustContext(context.Background())
	ctx.SetAppKey("test")
	return ctx
}

func (s *distributionAttemptStoreStub) GetByIdempotency(
	_ core.Context,
	app, platformCode, channelCode, idempotencyKey string,
) (*entity.DistributionAttempt, bool, error) {
	item, ok := s.items[app+"|"+platformCode+"|"+channelCode+"|"+idempotencyKey]
	return item, ok, nil
}

func (s *distributionAttemptStoreStub) Create(
	_ core.Context,
	item *entity.DistributionAttempt,
) error {
	key := item.App + "|" + item.PlatformCode + "|" + item.ChannelCode + "|" + item.IdempotencyKey
	if _, exists := s.items[key]; exists {
		return context.Canceled
	}
	s.items[key] = item
	return nil
}

func (s *distributionAttemptStoreStub) Update(
	_ core.Context,
	item *entity.DistributionAttempt,
) error {
	key := item.App + "|" + item.PlatformCode + "|" + item.ChannelCode + "|" + item.IdempotencyKey
	s.items[key] = item
	return nil
}

func TestDistributionPublishIsIdempotent(t *testing.T) {
	publisher := &distributionPublisherStub{
		result: &types.PublishResult{
			Status:         types.PublishStatusPublished,
			PlatformPostID: "123",
		},
	}
	store := newDistributionAttemptStoreStub()
	srv := NewDistribution(distributionResolverStub{channel: publisher}, store)
	request := &types.PublishRequest{
		ChannelCode:    types.ChannelTieba,
		IdempotencyKey: "request-1",
		Account:        types.Account{Ref: "account-1", Credential: "secret"},
		Content:        types.Content{Type: types.ContentTypeArticle, Title: "title"},
	}

	first, err := srv.Publish(distributionTestContext(), request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := srv.Publish(distributionTestContext(), request)
	if err != nil {
		t.Fatal(err)
	}
	if publisher.calls != 1 {
		t.Fatalf("publish calls = %d, want 1", publisher.calls)
	}
	if first.PlatformPostID != second.PlatformPostID {
		t.Fatalf("cached result = %+v", second)
	}

	request.Content.Title = "different title"
	if _, err := srv.Publish(distributionTestContext(), request); !apierrors.IsConflict(err) {
		t.Fatalf("changed payload error = %v, want conflict", err)
	}
}

func TestDistributionPublishPreservesRetryMetadata(t *testing.T) {
	publisher := &distributionPublisherStub{
		err: &types.ChannelError{
			Code:         types.ErrorRateLimited,
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			Message:      "raw platform detail",
			RetryAfterMS: 1500,
			Action:       &types.ManualAction{Type: "verification", Message: "verify"},
		},
	}
	store := newDistributionAttemptStoreStub()
	srv := NewDistribution(distributionResolverStub{channel: publisher}, store)
	request := &types.PublishRequest{
		ChannelCode:    types.ChannelTieba,
		IdempotencyKey: "request-2",
		Account:        types.Account{Ref: "account-1", Credential: "secret"},
		Content:        types.Content{Type: types.ContentTypeArticle, Title: "title"},
	}

	for call := 0; call < 2; call++ {
		_, err := srv.Publish(distributionTestContext(), request)
		if !apierrors.IsTooManyRequests(err) {
			t.Fatalf("call %d error = %v, want too many requests", call, err)
		}
		kerr := kerrors.FromError(err)
		if kerr.Metadata["retryAfterMs"] != "1500" || kerr.Metadata["manualAction"] == "" {
			t.Fatalf("call %d error metadata = %+v, error = %v", call, kerr.Metadata, err)
		}
		if kerr.Message == "raw platform detail" {
			t.Fatalf("raw platform message leaked: %q", kerr.Message)
		}
	}
	if publisher.calls != 1 {
		t.Fatalf("publish calls = %d, want 1", publisher.calls)
	}
}

func TestMapDistributionErrorHidesPlatformMessage(t *testing.T) {
	err := mapDistributionError(&types.ChannelError{
		Code:              types.ErrorInvalidContent,
		PlatformCode:      types.PlatformBaidu,
		ChannelCode:       types.ChannelTieba,
		PlatformErrorCode: "220015",
		Message:           "raw platform response with internal detail",
	})
	if !apierrors.IsInvalidArgument(err) {
		t.Fatalf("mapped error = %v, want invalid argument", err)
	}
	if kerrors.FromError(err).Message == "raw platform response with internal detail" {
		t.Fatal("raw platform message leaked")
	}
}

func TestDistributionCachedErrorHidesPlatformMessage(t *testing.T) {
	publisher := &distributionPublisherStub{
		err: &types.ChannelError{
			Code:              types.ErrorInvalidContent,
			PlatformCode:      types.PlatformBaidu,
			ChannelCode:       types.ChannelTieba,
			PlatformErrorCode: "220015",
			Message:           "raw platform response with internal detail",
		},
	}
	store := newDistributionAttemptStoreStub()
	srv := NewDistribution(distributionResolverStub{channel: publisher}, store)
	request := &types.PublishRequest{
		ChannelCode:    types.ChannelTieba,
		IdempotencyKey: "request-3",
		Account:        types.Account{Ref: "account-1", Credential: "secret"},
		Content:        types.Content{Type: types.ContentTypeArticle, Title: "title"},
	}
	for call := 0; call < 2; call++ {
		_, err := srv.Publish(distributionTestContext(), request)
		if !apierrors.IsInvalidArgument(err) {
			t.Fatalf("call %d error = %v, want invalid argument", call, err)
		}
		if kerrors.FromError(err).Message == "raw platform response with internal detail" {
			t.Fatalf("call %d leaked raw platform message", call)
		}
	}
	if publisher.calls != 1 {
		t.Fatalf("publish calls = %d, want 1", publisher.calls)
	}
}
