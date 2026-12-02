package menu

import (
	"github.com/limes-cloud/kratosx/pkg/value"
	managerMenu "github.com/limes-cloud/manager/api/menu"
)

const (
	appKeyword   = "shortlink"
	menuTypeAPI  = "A"
	menuTypePage = "M"
)

var menus = []*managerMenu.RegisterMenuNode{
	{
		Key:       value.Pointer("ShortlinkLink"),
		Title:     "短链管理",
		Type:      menuTypePage,
		Icon:      value.Pointer("iconsys-lianjie"),
		Path:      value.Pointer("/shortlink/link"),
		Component: value.Pointer("/shortlink/link"),
		IsCache:   value.Pointer(true),
		Weight:    value.Pointer[int32](10),
		Children: []*managerMenu.RegisterMenuNode{
			api("查询短链", "/shortlink/admin/links", "GET", "shortlink:link:query"),
			api("获取短链", "/shortlink/admin/link", "GET", "shortlink:link:query"),
			api("创建短链", "/shortlink/admin/link", "POST", "shortlink:link:add"),
			api("更新短链", "/shortlink/admin/link", "PUT", "shortlink:link:update"),
			api("删除短链", "/shortlink/admin/link", "DELETE", "shortlink:link:delete"),
		},
	},
	{
		Key:       value.Pointer("ShortlinkAnalytics"),
		Title:     "数据统计",
		Type:      menuTypePage,
		Icon:      value.Pointer("iconsys-tongji"),
		Path:      value.Pointer("/shortlink/analytics"),
		Component: value.Pointer("/shortlink/analytics"),
		IsCache:   value.Pointer(true),
		Weight:    value.Pointer[int32](20),
		Children: []*managerMenu.RegisterMenuNode{
			api("查询全局统计", "/shortlink/admin/analytics/overview", "GET", "shortlink:analytics:query"),
			api("查询短链统计", "/shortlink/admin/analytics/link", "GET", "shortlink:analytics:query"),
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
