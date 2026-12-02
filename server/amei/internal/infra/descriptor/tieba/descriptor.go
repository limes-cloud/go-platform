package tieba

import (
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Tieba 渠道能力限制。
const (
	AdapterVersion = "1.0.0"
	MaxTitleLength = 30
	MaxBodyLength  = 15_000
	MaxImages      = 10
	MaxImageBytes  = 5 * 1024 * 1024
	ImageMIMEJPEG  = "image/jpeg"
	ImageMIMEPNG   = "image/png"
	ImageMIMEGIF   = "image/gif"
)

// Default 返回 Tieba 默认渠道能力声明。
func Default() repository.Descriptor {
	imageMIMEs := []string{ImageMIMEJPEG, ImageMIMEPNG, ImageMIMEGIF}
	return repository.Descriptor{
		PlatformCode:   types.PlatformBaidu,
		PlatformName:   "百度",
		ChannelCode:    types.ChannelTieba,
		ChannelName:    "百度贴吧",
		AdapterVersion: AdapterVersion,
		APIMode:        "community",
		ContentTypes: map[types.ContentType]repository.ContentCapability{
			types.ContentTypeArticle: {
				Supported:      true,
				MaxTitleLength: MaxTitleLength,
				MaxBodyLength:  MaxBodyLength,
				MaxImages:      MaxImages,
				MaxImageBytes:  MaxImageBytes,
				ImageMIMEs:     append([]string(nil), imageMIMEs...),
			},
			types.ContentTypeImageText: {
				Supported:      true,
				MaxTitleLength: MaxTitleLength,
				MaxBodyLength:  MaxBodyLength,
				MaxImages:      MaxImages,
				MaxImageBytes:  MaxImageBytes,
				ImageMIMEs:     append([]string(nil), imageMIMEs...),
			},
			types.ContentTypeVideo: {
				Supported: false,
			},
		},
		AuthTypes:    []string{"cookie"},
		PublishModes: []string{"now"},
	}
}
