package entity

import (
	"strings"

	"github.com/limes-cloud/kratosx/model"
)

// 短链类型。
const (
	LinkKindRedirect = "redirect" // HTTP 302 跳转
	LinkKindHTML     = "html"     // HTML 响应
)

// 短链状态。
const (
	LinkStatusDisabled uint8 = 0 // 禁用
	LinkStatusEnabled  uint8 = 1 // 启用
)

// Link 短链与 HTML 托管记录。
type Link struct {
	App             string `json:"app"     gorm:"column:app"`                     // 后台归属应用
	Code            string `json:"code"    gorm:"column:code"`                    // 全局唯一短码
	Kind            string `json:"kind"    gorm:"column:kind"`                    // redirect 或 html
	Title           string `json:"title"   gorm:"column:title"`                   // 后台列表标题
	Remark          string `json:"remark"  gorm:"column:remark"`                  // 备注
	Content         string `json:"content" gorm:"column:content;type:mediumtext"` // 跳转 URL 或 HTML 内容
	Status          uint8  `json:"status"  gorm:"column:status"`                  // 0 禁用，1 启用
	model.BaseModel        // Id(uint32 自增主键) + CreatedAt/UpdatedAt(int64 Unix 秒)
}

// TableName 指定短链表名。
func (Link) TableName() string {
	return "shortlink"
}

// IsEnabled 判断短链是否启用。
func (l *Link) IsEnabled() bool {
	return l != nil && l.Status == LinkStatusEnabled
}

// IsFullHTMLDocument 判断内容是否已经包含完整 HTML 文档外壳。
func IsFullHTMLDocument(raw string) bool {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "\ufeff")
	for strings.HasPrefix(value, "<!--") {
		end := strings.Index(value, "-->")
		if end < 0 {
			return false
		}
		value = strings.TrimSpace(value[end+3:])
	}
	lower := strings.ToLower(value)
	return strings.HasPrefix(lower, "<!doctype") || strings.HasPrefix(lower, "<html")
}

// LinkVisit 单次短链访问记录，持久化到 linkvisit 表。
type LinkVisit struct {
	LinkID         uint32 `json:"linkId"`         // 短链ID
	App            string `json:"app"`            // 短链所属应用
	Code           string `json:"code"`           // 访问短码
	Kind           string `json:"kind"`           // 短链类型
	IP             string `json:"ip"`             // 客户端IP
	Browser        string `json:"browser"`        // 浏览器名称
	BrowserVersion string `json:"browserVersion"` // 浏览器版本
	OS             string `json:"os"`             // 操作系统
	OSVersion      string `json:"osVersion"`      // 操作系统版本
	DeviceType     string `json:"deviceType"`     // 设备类型
	DeviceModel    string `json:"deviceModel"`    // 设备型号
	Referer        string `json:"referer"`        // 来源页面
	VisitedAt      int64  `json:"visitedAt"`      // 访问时间，Unix秒
}

// TableName 指定短链访问记录表名。
func (LinkVisit) TableName() string {
	return "linkvisit"
}
