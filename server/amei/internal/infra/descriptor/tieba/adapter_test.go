package tieba

import (
	"context"
	"errors"
	"testing"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	infradistribution "github.com/limes-cloud/amei/internal/infra/distribution"
	"github.com/limes-cloud/amei/internal/types"
)

func TestAdapterDescriptor(t *testing.T) {
	registry, err := infradistribution.NewRegistry(NewAdapter())
	if err != nil {
		t.Fatalf("infradistribution.NewRegistry() error = %v", err)
	}
	channel, ok := registry.Resolve(core.MustContext(context.Background()), types.ChannelTieba)
	if !ok {
		t.Fatal("tieba adapter was not registered")
	}
	descriptor := channel.Descriptor()
	if descriptor.PlatformCode != types.PlatformBaidu {
		t.Fatalf("platform code = %q", descriptor.PlatformCode)
	}
	if descriptor.ChannelCode != types.ChannelTieba {
		t.Fatalf("channel code = %q", descriptor.ChannelCode)
	}
	if !descriptor.Supports(types.ContentTypeArticle) {
		t.Fatal("article should be supported")
	}
	if !descriptor.Supports(types.ContentTypeImageText) {
		t.Fatal("image_text should be supported")
	}
	if descriptor.Supports(types.ContentTypeVideo) {
		t.Fatal("video should not be supported")
	}
	if len(descriptor.AuthTypes) != 1 || descriptor.AuthTypes[0] != "cookie" {
		t.Fatalf("auth types = %v, want cookie only", descriptor.AuthTypes)
	}
}

func TestValidateTiebaContent(t *testing.T) {
	valid := types.Content{
		Type:  types.ContentTypeArticle,
		Title: "标题",
		Body:  types.Body{Format: "plain_text", Value: "正文"},
	}
	if err := validateTiebaContent(valid); err != nil {
		t.Fatalf("valid content returned error: %v", err)
	}

	invalid := valid
	invalid.Media = []types.Media{{Role: types.MediaRolePrimaryVideo}}
	err := validateTiebaContent(invalid)
	var channelErr *types.ChannelError
	if !errors.As(err, &channelErr) {
		t.Fatalf("error type = %T, want *types.ChannelError", err)
	}
	if channelErr.Code != types.ErrorUnsupportedCapability {
		t.Fatalf("error code = %q", channelErr.Code)
	}
}

func TestAdapterReusesClientAndClonesDescriptor(t *testing.T) {
	adapter := NewAdapter(WithPublishGap(0))
	account := types.Account{Ref: "account-1", Credential: "BDUSS=first"}
	first, err := adapter.clientFor(account)
	if err != nil {
		t.Fatal(err)
	}
	second, err := adapter.clientFor(account)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("client was not reused for the same account and credential")
	}
	account.Credential = "BDUSS=rotated"
	rotated, err := adapter.clientFor(account)
	if err != nil {
		t.Fatal(err)
	}
	if rotated == first {
		t.Fatal("client was not replaced after credential rotation")
	}

	descriptor := adapter.Descriptor()
	descriptor.ContentTypes[types.ContentTypeArticle] = repository.ContentCapability{Supported: false}
	if !adapter.Descriptor().Supports(types.ContentTypeArticle) {
		t.Fatal("descriptor mutation changed adapter capabilities")
	}
}
