package types

import "fmt"

// ErrorCode 分发渠道错误的稳定分类。
type ErrorCode string

// 分发渠道错误分类。
const (
	ErrorUnsupportedCapability ErrorCode = "UNSUPPORTED_CAPABILITY" // 渠道能力不支持
	ErrorInvalidContent        ErrorCode = "INVALID_CONTENT"        // 内容不符合渠道要求
	ErrorAuthRequired          ErrorCode = "AUTH_REQUIRED"          // 账号凭证无效
	ErrorAccountRestricted     ErrorCode = "ACCOUNT_RESTRICTED"     // 账号被平台限制
	ErrorRateLimited           ErrorCode = "RATE_LIMITED"           // 平台限流
	ErrorPlatformRejected      ErrorCode = "PLATFORM_REJECTED"      // 平台拒绝发布
	ErrorTransient             ErrorCode = "TRANSIENT"              // 临时错误
)

// ChannelError 基础设施层返回的已分类渠道错误。
type ChannelError struct {
	Code              ErrorCode
	PlatformCode      PlatformCode
	ChannelCode       ChannelCode
	PlatformErrorCode string
	Message           string
	RetryAfterMS      int64
	Action            *ManualAction
}

// Error 返回不包含平台原始 errno 的错误文本。
func (e *ChannelError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
