package menu

import (
	"github.com/limes-cloud/kratosx/pkg/value"
	managerMenu "github.com/limes-cloud/manager/api/menu"
)

const (
	appKeyword       = "amei"
	menuTypePage     = "M"
	menuTypeGroup    = "G"
	menuTypeAPI      = "A"
	menuTypeBasicAPI = "BA"
)

var menus = []*managerMenu.RegisterMenuNode{
	{
		Key:       value.Pointer("AmeiAccount"),
		Title:     "账号管理",
		Type:      menuTypePage,
		Icon:      value.Pointer("iconsys-user"),
		Path:      value.Pointer("/amei/account"),
		Component: value.Pointer("/amei/account"),
		Weight:    value.Pointer[int32](40),
		IsCache:   value.Pointer(true),
		IsAffix:   value.Pointer(true),
		Children: []*managerMenu.RegisterMenuNode{
			basic("查询账号", "/amei/api/v1/account", "GET"),
			basic("查询账号列表", "/amei/api/v1/accounts", "GET"),
			api("新增账号", "/amei/api/v1/account", "POST", "amei:account:add"),
			api("修改账号", "/amei/api/v1/account", "PUT", "amei:account:update"),
			api("删除账号", "/amei/api/v1/account", "DELETE", "amei:account:delete"),
			api("检测账号", "/amei/api/v1/account/check", "POST", "amei:account:check"),
			basic("创建账号扫码会话", "/amei/api/v1/account/qr/session", "POST"),
			basic("查询账号扫码状态", "/amei/api/v1/account/qr/session", "GET"),
			basic("查询已实现平台", "/amei/api/v1/platforms", "GET"),
			basic("查询账号分组", "/amei/api/v1/account/group", "GET"),
			basic("查询账号分组列表", "/amei/api/v1/account/groups", "GET"),
			api("新增账号分组", "/amei/api/v1/account/group", "POST", "amei:account-group:add"),
			api("修改账号分组", "/amei/api/v1/account/group", "PUT", "amei:account-group:update"),
			api("删除账号分组", "/amei/api/v1/account/group", "DELETE", "amei:account-group:delete"),
			basic("查询账号渠道", "/amei/api/v1/account/channel", "GET"),
			basic("查询账号渠道列表", "/amei/api/v1/account/channels", "GET"),
			api("新增账号渠道", "/amei/api/v1/account/channel", "POST", "amei:account-channel:add"),
			api("修改账号渠道", "/amei/api/v1/account/channel", "PUT", "amei:account-channel:update"),
			api("删除账号渠道", "/amei/api/v1/account/channel", "DELETE", "amei:account-channel:delete"),
		},
	},
	{
		Key:      value.Pointer("AmeiContentCategory"),
		Title:    "内容分类权限",
		Type:     menuTypeGroup,
		IsHidden: value.Pointer(true),
		Children: []*managerMenu.RegisterMenuNode{
			basic("查询内容分类", "/amei/api/v1/content-category", "GET"),
			basic("查询内容分类列表", "/amei/api/v1/content-categories", "GET"),
			api("新增内容分类", "/amei/api/v1/content-category", "POST", "amei:content-category:add"),
			api("修改内容分类", "/amei/api/v1/content-category", "PUT", "amei:content-category:update"),
			api("删除内容分类", "/amei/api/v1/content-category", "DELETE", "amei:content-category:delete"),
		},
	},
	{
		Key:       value.Pointer("AmeiContent"),
		Title:     "内容管理",
		Type:      menuTypePage,
		Icon:      value.Pointer("iconsys-shuben"),
		Path:      value.Pointer("/amei/content"),
		Component: value.Pointer("/amei/content"),
		Weight:    value.Pointer[int32](10),
		IsCache:   value.Pointer(true),
		IsAffix:   value.Pointer(true),
		Children: []*managerMenu.RegisterMenuNode{
			basic("查询内容", "/amei/api/v1/content", "GET"),
			basic("查询内容列表", "/amei/api/v1/contents", "GET"),
			api("新增内容", "/amei/api/v1/content", "POST", "amei:content:add"),
			api("修改内容", "/amei/api/v1/content", "PUT", "amei:content:update"),
			api("删除内容", "/amei/api/v1/content", "DELETE", "amei:content:delete"),
		},
	},
}

func api(title, path, method, permission string) *managerMenu.RegisterMenuNode {
	return &managerMenu.RegisterMenuNode{
		Title:      title,
		Type:       menuTypeAPI,
		Api:        value.Pointer(path),
		Method:     value.Pointer(method),
		Permission: value.Pointer(permission),
		Weight:     value.Pointer[int32](0),
	}
}

func basic(title, path, method string) *managerMenu.RegisterMenuNode {
	return &managerMenu.RegisterMenuNode{
		Title:  title,
		Type:   menuTypeBasicAPI,
		Api:    value.Pointer(path),
		Method: value.Pointer(method),
		Weight: value.Pointer[int32](0),
	}
}
