package types

import "github.com/limes-cloud/kratosx/model/page"

// ListLinkRequest 后台短链列表查询。
type ListLinkRequest struct {
	page.Search `json:"-"` // 分页与排序
	Kind        *string    `json:"kind"`    // redirect 或 html
	Status      *uint8     `json:"status"`  // 0 或 1
	Keyword     string     `json:"keyword"` // code、title 或 remark 关键字
	App         string     `json:"app"`     // 应用标识，由接口鉴权上下文解析
}

// CreateLinkRequest 后台创建短链请求。
type CreateLinkRequest struct {
	Code    string `json:"code"`    // 可空，空时自动生成
	Kind    string `json:"kind"`    // redirect 或 html
	Title   string `json:"title"`   // 列表标题
	Remark  string `json:"remark"`  // 备注
	Content string `json:"content"` // URL 或 HTML
	Status  *uint8 `json:"status"`  // 可空，默认启用
	App     string `json:"app"`     // 目标应用，由接口鉴权上下文解析
}

// UpdateLinkRequest 后台更新短链请求。
type UpdateLinkRequest struct {
	ID      uint32 `json:"id"`      // 主键
	Title   string `json:"title"`   // 列表标题
	Remark  string `json:"remark"`  // 备注
	Content string `json:"content"` // URL 或 HTML
	Status  *uint8 `json:"status"`  // 可空，保持原状态
	App     string `json:"app"`     // 目标应用，由接口鉴权上下文解析
}
