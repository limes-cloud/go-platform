package app

import (
	"context"
	"encoding/json"

	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"

	api "github.com/limes-cloud/amei/api/platform"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/types"
)

// Platform 已实现渠道能力目录 HTTP/gRPC handler。
type Platform struct {
	api.UnimplementedPlatformServer
	srv *service.Platform
}

// NewPlatform 创建渠道能力目录 handler。
func NewPlatform() *Platform {
	return &Platform{srv: platformService()}
}

func init() {
	register(func(hs *http.Server, gs *grpc.Server) {
		srv := NewPlatform()
		api.RegisterPlatformHTTPServer(hs, srv)
		api.RegisterPlatformServer(gs, srv)
	})
}

// ListPlatform 返回代码中已实现的渠道能力。
func (h *Platform) ListPlatform(
	c context.Context,
	req *api.ListPlatformRequest,
) (*api.ListPlatformResponse, error) {
	ctx := core.MustContext(c)
	list, total, err := h.srv.List(ctx, &types.ListPlatformRequest{
		Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	response := &api.ListPlatformResponse{
		Total: uint32(total),
		List:  make([]*api.PlatformItem, 0, len(list)),
	}
	for _, descriptor := range list {
		response.List = append(response.List, platformItem(descriptor))
	}
	return response, nil
}

func platformItem(descriptor repository.PlatformDescriptor) *api.PlatformItem {
	ext, _ := json.Marshal(descriptor)
	item := &api.PlatformItem{
		Name:        descriptor.PlatformName,
		Keyword:     string(descriptor.PlatformCode),
		Status:      1,
		Ext:         string(ext),
		Channels:    make([]*api.ChannelItem, 0, len(descriptor.Channels)),
		Logo:        descriptor.Logo,
		AuthMethods: make([]*api.PlatformAuthMethod, 0, len(descriptor.AuthMethods)),
	}
	for _, channel := range descriptor.Channels {
		item.Channels = append(item.Channels, &api.ChannelItem{
			Keyword: string(channel.ChannelCode),
			Name:    channel.ChannelName,
		})
	}
	for _, method := range descriptor.AuthMethods {
		item.AuthMethods = append(item.AuthMethods, &api.PlatformAuthMethod{
			Keyword: method.Code,
			Name:    method.Name,
			Type:    method.Type,
			Fields:  platformAuthFields(method.Fields),
		})
	}
	return item
}

func platformAuthFields(fields []repository.PlatformAuthField) []*api.PlatformAuthField {
	list := make([]*api.PlatformAuthField, 0, len(fields))
	for _, field := range fields {
		list = append(list, &api.PlatformAuthField{
			Key:         field.Key,
			Label:       field.Label,
			InputType:   field.InputType,
			Required:    field.Required,
			Secret:      field.Secret,
			Placeholder: field.Placeholder,
		})
	}
	return list
}
