package service

import (
	"strings"

	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Platform 代码内置平台目录服务。
type Platform struct {
	catalog  repository.PlatformCatalog
	channels repository.ChannelResolver
}

// NewPlatform 创建平台目录服务。
func NewPlatform(
	catalog repository.PlatformCatalog,
	channels repository.ChannelResolver,
) *Platform {
	return &Platform{catalog: catalog, channels: channels}
}

// List 返回代码中已定义的平台、授权方式和已实现渠道。
func (s *Platform) List(
	ctx core.Context,
	req *types.ListPlatformRequest,
) ([]repository.PlatformDescriptor, uint64, error) {
	if s.catalog == nil || s.channels == nil {
		return nil, 0, apierrors.ErrorInternalError("平台目录不可用")
	}
	platforms := s.catalog.ListPlatforms(ctx)
	channels := s.channels.List(ctx)
	grouped := make(map[types.PlatformCode]*repository.PlatformDescriptor, len(platforms))
	order := make([]types.PlatformCode, 0, len(platforms))
	for index := range platforms {
		platform := &platforms[index]
		grouped[platform.PlatformCode] = platform
		order = append(order, platform.PlatformCode)
	}
	for _, channel := range channels {
		descriptor := channel.Descriptor()
		platform := grouped[descriptor.PlatformCode]
		if platform == nil {
			continue
		}
		platform.Channels = append(platform.Channels, descriptor.Clone())
	}
	list := make([]repository.PlatformDescriptor, 0, len(order))
	for _, code := range order {
		platform := grouped[code]
		if req != nil && req.Status != nil && *req.Status != 1 {
			continue
		}
		if req != nil && req.Keyword != nil {
			keyword := strings.ToLower(strings.TrimSpace(*req.Keyword))
			if keyword != "" &&
				!strings.Contains(strings.ToLower(string(platform.PlatformCode)), keyword) &&
				!strings.Contains(strings.ToLower(platform.PlatformName), keyword) {
				continue
			}
		}
		list = append(list, *platform)
	}
	total := uint64(len(list))
	if req == nil || req.Page == 0 || req.PageSize == 0 {
		return list, total, nil
	}
	start := uint64(req.Page-1) * uint64(req.PageSize)
	if start >= total {
		return []repository.PlatformDescriptor{}, total, nil
	}
	end := start + uint64(req.PageSize)
	if end > total {
		end = total
	}
	return list[start:end], total, nil
}
