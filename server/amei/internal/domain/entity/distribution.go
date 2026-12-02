package entity

// DistributionAttempt 分发发布幂等记录。
type DistributionAttempt struct {
	ID              uint64 `gorm:"primaryKey;autoIncrement"`   // 主键
	App             string `gorm:"column:app"`                 // 应用标识
	PlatformCode    string `gorm:"column:platform_code"`       // 鉴权平台标识
	ChannelCode     string `gorm:"column:channel_code"`        // 发布渠道标识
	IdempotencyKey  string `gorm:"column:idempotency_key"`     // 调用方幂等键
	RequestHash     string `gorm:"column:request_hash"`        // 请求内容哈希
	Status          string `gorm:"column:status"`              // 发布状态
	Result          string `gorm:"column:result"`              // 成功结果 JSON
	ErrorCode       string `gorm:"column:error_code"`          // 错误分类
	PlatformErrCode string `gorm:"column:platform_error_code"` // 平台原始错误码
	ErrorMessage    string `gorm:"column:error_message"`       // 内部错误信息
	RetryAfterMS    int64  `gorm:"column:retry_after_ms"`      // 建议重试间隔毫秒
	Action          string `gorm:"column:action"`              // 人工动作 JSON
	CreatedAt       int64  `gorm:"column:created_at"`          // 创建时间
	UpdatedAt       int64  `gorm:"column:updated_at"`          // 更新时间
}

// TableName 返回分发幂等记录表名。
func (DistributionAttempt) TableName() string {
	return "distribution_attempt"
}
