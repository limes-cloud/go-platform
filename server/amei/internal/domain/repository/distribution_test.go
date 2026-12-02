package repository

import (
	"testing"

	"github.com/limes-cloud/amei/internal/types"
)

func TestDescriptorSupports(t *testing.T) {
	descriptor := Descriptor{
		ContentTypes: map[types.ContentType]ContentCapability{
			types.ContentTypeArticle: {Supported: true},
			types.ContentTypeVideo:   {Supported: false},
		},
	}
	if !descriptor.Supports(types.ContentTypeArticle) {
		t.Fatal("article should be supported")
	}
	if descriptor.Supports(types.ContentTypeVideo) {
		t.Fatal("video should not be supported")
	}
}
