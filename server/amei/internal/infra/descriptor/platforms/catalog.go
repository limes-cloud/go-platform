// Package platforms 定义代码内置的平台目录。
package platforms

import (
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Catalog 内置平台目录。
type Catalog struct{}

// NewCatalog 创建内置平台目录。
func NewCatalog() *Catalog {
	return &Catalog{}
}

// ListPlatforms 返回全部内置平台。
func (*Catalog) ListPlatforms(_ core.Context) []repository.PlatformDescriptor {
	list := []repository.PlatformDescriptor{
		{
			PlatformCode: types.PlatformBaidu,
			PlatformName: "百度",
			Logo:         "https://www.baidu.com/favicon.ico",
			AuthMethods: []repository.PlatformAuthMethod{
				{
					Code: "qr",
					Name: "扫码授权",
					Type: "qr",
				},
				{
					Code: "cookie",
					Name: "凭证授权",
					Type: "fields",
					Fields: []repository.PlatformAuthField{
						{
							Key:         "token",
							Label:       "登录凭证",
							InputType:   "password",
							Required:    true,
							Secret:      true,
							Placeholder: "请输入百度 Cookie，至少包含 BDUSS",
						},
					},
				},
			},
		},
		{
			PlatformCode: types.PlatformWechatMP,
			PlatformName: "微信公众号",
			Logo:         "https://mp.weixin.qq.com/favicon.ico",
			AuthMethods: []repository.PlatformAuthMethod{
				{
					Code: "app_secret",
					Name: "密钥授权",
					Type: "fields",
					Fields: []repository.PlatformAuthField{
						{
							Key:         "appId",
							Label:       "应用编号",
							InputType:   "text",
							Required:    true,
							Placeholder: "请输入公众号 AppID",
						},
						{
							Key:         "appSecret",
							Label:       "应用密钥",
							InputType:   "password",
							Required:    true,
							Secret:      true,
							Placeholder: "请输入公众号 AppSecret",
						},
					},
				},
			},
		},
	}
	return clonePlatforms(list)
}

// ResolvePlatform 按平台标识解析平台。
func (c *Catalog) ResolvePlatform(
	ctx core.Context,
	code types.PlatformCode,
) (repository.PlatformDescriptor, bool) {
	for _, platform := range c.ListPlatforms(ctx) {
		if platform.PlatformCode == code {
			return platform, true
		}
	}
	return repository.PlatformDescriptor{}, false
}

func clonePlatforms(list []repository.PlatformDescriptor) []repository.PlatformDescriptor {
	cloned := make([]repository.PlatformDescriptor, 0, len(list))
	for _, platform := range list {
		methods := make([]repository.PlatformAuthMethod, 0, len(platform.AuthMethods))
		for _, method := range platform.AuthMethods {
			method.Fields = append([]repository.PlatformAuthField(nil), method.Fields...)
			methods = append(methods, method)
		}
		platform.AuthMethods = methods
		cloned = append(cloned, platform)
	}
	return cloned
}

var _ repository.PlatformCatalog = (*Catalog)(nil)
