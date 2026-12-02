package types

// PlatformCode 平台标识。
type PlatformCode string

// 支持的平台。
const (
	PlatformBaidu    PlatformCode = "baidu"     // 百度
	PlatformWechatMP PlatformCode = "wechat_mp" // 微信公众号
)

// ChannelCode 平台下的具体发布渠道。
type ChannelCode string

// 支持的渠道。
const (
	ChannelTieba ChannelCode = "tieba" // 百度贴吧
)

// ContentType 通用内容类型。
type ContentType string

// 支持的内容类型。
const (
	ContentTypeArticle   ContentType = "article"    // 文章
	ContentTypeImageText ContentType = "image_text" // 图文
	ContentTypeVideo     ContentType = "video"      // 视频
)

// MediaRole 媒体在内容中的用途。
type MediaRole string

// 支持的媒体角色。
const (
	MediaRolePrimaryVideo MediaRole = "primary_video" // 主视频
	MediaRoleCover        MediaRole = "cover"         // 封面
	MediaRoleInline       MediaRole = "inline"        // 正文内嵌
	MediaRoleGallery      MediaRole = "gallery"       // 图集
	MediaRoleSubtitle     MediaRole = "subtitle"      // 字幕
)

// PublishMode 发布时间策略。
type PublishMode string

// 支持的发布模式。
const (
	PublishModeNow      PublishMode = "now"      // 立即发布
	PublishModeSchedule PublishMode = "schedule" // 定时发布
)

// PublishStatus 发布任务状态。
type PublishStatus string

// 发布任务状态。
const (
	PublishStatusQueued         PublishStatus = "queued"          // 已入队
	PublishStatusValidating     PublishStatus = "validating"      // 校验中
	PublishStatusUploadingMedia PublishStatus = "uploading_media" // 上传媒体
	PublishStatusPublishing     PublishStatus = "publishing"      // 发布中
	PublishStatusPendingReview  PublishStatus = "pending_review"  // 待平台审核
	PublishStatusNeedsAction    PublishStatus = "needs_action"    // 需要人工处理
	PublishStatusPublished      PublishStatus = "published"       // 已发布
	PublishStatusFailed         PublishStatus = "failed"          // 发布失败
	PublishStatusCanceled       PublishStatus = "canceled"        // 已取消
)

// ReviewStatus 平台审核状态。
type ReviewStatus string

// 平台审核状态。
const (
	ReviewStatusUnknown  ReviewStatus = "unknown"  // 未知
	ReviewStatusPending  ReviewStatus = "pending"  // 审核中
	ReviewStatusApproved ReviewStatus = "approved" // 审核通过
	ReviewStatusRejected ReviewStatus = "rejected" // 审核拒绝
)

// SessionStatus 账号会话状态。
type SessionStatus string

// 账号会话状态。
const (
	SessionStatusActive      SessionStatus = "active"       // 可用
	SessionStatusExpired     SessionStatus = "expired"      // 已过期
	SessionStatusNeedsAction SessionStatus = "needs_action" // 需要人工处理
	SessionStatusDisabled    SessionStatus = "disabled"     // 已禁用
	SessionStatusBlocked     SessionStatus = "blocked"      // 已封禁
	SessionStatusError       SessionStatus = "error"        // 检查失败
)

// Account 分发渠道账号凭证。
type Account struct {
	Ref        string `json:"ref"`
	Credential string `json:"-"`
	AuthType   string `json:"authType"`
}

// Target 平台发布目标。
type Target struct {
	Kind string `json:"kind"`
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Media 内容关联媒体。
type Media struct {
	AssetID     string    `json:"assetId"`
	Role        MediaRole `json:"role"`
	MIME        string    `json:"mime,omitempty"`
	Bytes       int64     `json:"bytes,omitempty"`
	Width       int       `json:"width,omitempty"`
	Height      int       `json:"height,omitempty"`
	DurationMS  int64     `json:"durationMs,omitempty"`
	SHA256      string    `json:"sha256,omitempty"`
	DownloadURL string    `json:"downloadUrl,omitempty"`
	ExpiresAt   int64     `json:"expiresAt,omitempty"`
	SortOrder   int       `json:"sortOrder,omitempty"`
}

// Body 内容正文。
type Body struct {
	Format string `json:"format"`
	Value  string `json:"value"`
}

// Content 待发布内容。
type Content struct {
	VersionID    string      `json:"versionId,omitempty"`
	Type         ContentType `json:"type"`
	Title        string      `json:"title"`
	Summary      string      `json:"summary,omitempty"`
	Body         Body        `json:"body"`
	CanonicalURL string      `json:"canonicalUrl,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	Media        []Media     `json:"media,omitempty"`
}

// PublishOptions 发布策略。
type PublishOptions struct {
	Mode        PublishMode `json:"mode"`
	ScheduledAt int64       `json:"scheduledAt,omitempty"`
	Visibility  string      `json:"visibility,omitempty"`
}

// PublishRequest 通用分发请求。
type PublishRequest struct {
	ChannelCode     ChannelCode       `json:"channelCode"`
	IdempotencyKey  string            `json:"idempotencyKey,omitempty"`
	Account         Account           `json:"account"`
	Target          Target            `json:"target"`
	Content         Content           `json:"content"`
	Publish         PublishOptions    `json:"publish"`
	PlatformOptions map[string]string `json:"platformOptions,omitempty"`
}

// PublishResult 通用分发结果。
type PublishResult struct {
	Status                PublishStatus `json:"status"`
	PlatformPostID        string        `json:"platformPostId,omitempty"`
	PlatformURL           string        `json:"platformUrl,omitempty"`
	ReviewStatus          ReviewStatus  `json:"reviewStatus"`
	PlatformStatusCode    string        `json:"platformStatusCode,omitempty"`
	PlatformStatusMessage string        `json:"platformStatusMessage,omitempty"`
	PublishedAt           int64         `json:"publishedAt,omitempty"`
	RetryAfterMS          int64         `json:"retryAfterMs,omitempty"`
	Action                *ManualAction `json:"action,omitempty"`
}

// ManualAction 平台要求的人工操作。
type ManualAction struct {
	Type      string `json:"type"`
	ActionURL string `json:"actionUrl"`
	Message   string `json:"message"`
	ExpiresAt int64  `json:"expiresAt,omitempty"`
}

// Session 渠道账号会话检查结果。
type Session struct {
	Status        SessionStatus `json:"status"`              // 会话状态
	AccountRef    string        `json:"accountRef"`          // 账号引用
	AuthType      string        `json:"authType"`            // 授权方式
	Reason        string        `json:"reason,omitempty"`    // 状态原因
	ExpiresAt     int64         `json:"expiresAt,omitempty"` // 过期时间
	LastCheckedAt int64         `json:"lastCheckedAt"`       // 最近检查时间
	Action        *ManualAction `json:"action,omitempty"`    // 需要的人工操作
}
