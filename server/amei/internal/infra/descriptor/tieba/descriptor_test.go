package tieba

import (
	"testing"

	"github.com/limes-cloud/amei/internal/types"
)

func TestDefaultDescriptor(t *testing.T) {
	descriptor := Default()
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
}
