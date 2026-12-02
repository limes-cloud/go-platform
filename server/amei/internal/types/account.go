// Package types 定义跨层 DTO 和基础分类结构。
package types

// 平台账号状态。
const (
	AccountStatusInvalid  int32 = -1 // 失效
	AccountStatusDisabled int32 = 0  // 未启用
	AccountStatusActive   int32 = 1  // 启用
)

// 账号渠道状态。
const (
	AccountChannelStatusNormal      int32 = 0 // 正常
	AccountChannelStatusInvalid     int32 = 1 // 登录失效
	AccountChannelStatusFrozen      int32 = 2 // 冻结
	AccountChannelStatusDisabled    int32 = 3 // 手动停用
	AccountChannelStatusRateLimited int32 = 4 // 限流
	AccountChannelStatusForbidden   int32 = 5 // 无权限
	AccountChannelStatusBlocked     int32 = 6 // 封禁
)

// ListAccountRequest 账号列表查询条件。
type ListAccountRequest struct {
	App      string
	Page     uint32
	PageSize uint32
	Platform *string
	UserID   *string
	Name     *string
	Status   *int32
	GroupID  *uint64
}

// CreateAccountRequest 创建外部账号请求。
type CreateAccountRequest struct {
	Platform string
	UserID   string
	Name     string
	Token    string
	QRTicket string
	Ext      string
	GroupIDs []uint64
}

// UpdateAccountRequest 更新外部账号请求。
type UpdateAccountRequest struct {
	ID             uint64
	Name           *string
	Token          *string
	QRTicket       *string
	Status         *int32
	Reason         *string
	Ext            *string
	GroupIDs       []uint64
	GroupsProvided bool
}

// ListAccountGroupRequest 账号分组列表查询条件。
type ListAccountGroupRequest struct {
	App      string
	Page     uint32
	PageSize uint32
	Name     *string
}

// CreateAccountGroupRequest 创建账号分组请求。
type CreateAccountGroupRequest struct {
	Name string
}

// UpdateAccountGroupRequest 更新账号分组请求。
type UpdateAccountGroupRequest struct {
	ID   uint64
	Name *string
}

// CreateAccountChannelRequest 创建账号渠道请求。
type CreateAccountChannelRequest struct {
	AccountID   uint64
	ChannelCode string
	Priority    int32
	Quota       int64
	Ext         string
}

// UpdateAccountChannelRequest 更新账号渠道请求。
type UpdateAccountChannelRequest struct {
	ID       uint64
	Status   *int32
	Priority *int32
	Quota    *int64
	Reason   *string
	Ext      *string
}

// AccountChannelProbeCandidate 渠道探测候选及其账号凭证。
type AccountChannelProbeCandidate struct {
	ID          uint64 // 渠道 ID
	AccountID   uint64 // 账号 ID
	ChannelCode string // 渠道代码
	Credential  string // 账号登录凭证
	Status      int32  // 当前渠道状态
	Reason      string // 当前状态原因
}

// AccountProbeResult 账号登录态探测结果。
type AccountProbeResult struct {
	Valid     bool
	Status    int32
	Reason    string
	CheckedAt int64
	UserID    string
	Name      string
}

// QRCode 二维码登录创建结果。
type QRCode struct {
	Sign      string
	Image     []byte
	SeedToken string
	ExpiresAt int64
}

// QRStatus 二维码登录状态。
type QRStatus struct {
	State       string
	Credential  string
	AccountName string
}

// QRSession 二维码登录短期会话。
type QRSession struct {
	ID          string `json:"id"`
	App         string `json:"app"`
	Platform    string `json:"platform"`
	Sign        string `json:"sign"`
	SeedToken   string `json:"seedToken"`
	State       string `json:"state"`
	Ticket      string `json:"ticket,omitempty"`
	AccountName string `json:"accountName,omitempty"`
	ExpiresAt   int64  `json:"expiresAt"`
}

// QRTicket 二维码登录一次性凭证。
type QRTicket struct {
	App       string `json:"app"`
	Platform  string `json:"platform"`
	Token     string `json:"token"`
	UserID    string `json:"userId"`
	Name      string `json:"name"`
	ExpiresAt int64  `json:"expiresAt"`
	SessionID string `json:"sessionId,omitempty"`
}
