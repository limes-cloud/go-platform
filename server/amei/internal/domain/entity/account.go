// Package entity 定义数据库实体。
package entity

// Account 外部身份账号。
type Account struct {
	ID        uint64   `json:"id" gorm:"primaryKey;autoIncrement"`           // 主键
	App       string   `json:"app" gorm:"column:app"`                        // 应用标识
	Platform  string   `json:"platform" gorm:"column:platform"`              // 所属平台
	UserID    string   `json:"userId" gorm:"column:user_id"`                 // 身份提供方用户 ID
	Name      string   `json:"name" gorm:"column:name"`                      // 账号名称
	Token     string   `json:"-" gorm:"column:token"`                        // 登录凭证
	Status    int32    `json:"status" gorm:"column:status"`                  // 状态
	Reason    string   `json:"reason" gorm:"column:reason"`                  // 状态原因
	Ext       string   `json:"ext" gorm:"column:ext"`                        // 扩展 JSON
	GroupIDs  []uint64 `json:"groupIds" gorm:"-"`                            // 账号所属分组 ID，非持久化字段
	CheckedAt *int64   `json:"checkedAt,omitempty" gorm:"column:checked_at"` // 最近探测时间
	CreatedAt int64    `json:"createdAt" gorm:"column:created_at"`           // 创建时间
	UpdatedAt int64    `json:"updatedAt" gorm:"column:updated_at"`           // 更新时间
}

// TableName 返回账号表名。
func (Account) TableName() string {
	return "account"
}

// AccountGroup 租户内的账号分组。
type AccountGroup struct {
	ID           uint64 `json:"id" gorm:"primaryKey;autoIncrement"` // 主键
	App          string `json:"app" gorm:"column:app"`              // 应用标识
	Name         string `json:"name" gorm:"column:name"`            // 分组名称
	AccountCount uint64 `json:"accountCount" gorm:"-"`              // 分组内账号数量，非持久化字段
	CreatedAt    int64  `json:"createdAt" gorm:"column:created_at"` // 创建时间
	UpdatedAt    int64  `json:"updatedAt" gorm:"column:updated_at"` // 更新时间
}

// TableName 返回账号分组表名。
func (AccountGroup) TableName() string {
	return "account_group"
}

// AccountGroupBinding 账号与分组的绑定关系。
type AccountGroupBinding struct {
	ID        uint64 `json:"id" gorm:"primaryKey;autoIncrement"` // 主键
	App       string `json:"app" gorm:"column:app"`              // 应用标识
	AccountID uint64 `json:"accountId" gorm:"column:account_id"` // 账号 ID
	GroupID   uint64 `json:"groupId" gorm:"column:group_id"`     // 分组 ID
	CreatedAt int64  `json:"createdAt" gorm:"column:created_at"` // 创建时间
}

// TableName 返回账号分组绑定表名。
func (AccountGroupBinding) TableName() string {
	return "account_group_binding"
}

// AccountChannel 外部平台账号接入的发布渠道。
type AccountChannel struct {
	ID            uint64 `json:"id" gorm:"primaryKey;autoIncrement"`           // 主键
	App           string `json:"app" gorm:"column:app"`                        // 应用标识
	AccountID     uint64 `json:"accountId" gorm:"column:account_id"`           // 外部账号 ID
	ChannelCode   string `json:"channelCode" gorm:"column:channel_code"`       // 发布渠道
	ChannelUserID string `json:"channelUserId" gorm:"column:channel_uid"`      // 渠道用户 ID
	Status        int32  `json:"status" gorm:"column:status"`                  // 状态
	Priority      int32  `json:"priority" gorm:"column:priority"`              // 调度优先级
	Quota         int64  `json:"quota" gorm:"column:quota"`                    // 内部额度，-1 不限，0 无额度
	UsedQuota     uint64 `json:"usedQuota" gorm:"column:used_quota"`           // 已使用额度
	Reason        string `json:"reason" gorm:"column:reason"`                  // 状态原因
	Ext           string `json:"ext" gorm:"column:ext"`                        // 扩展 JSON
	CheckedAt     *int64 `json:"checkedAt,omitempty" gorm:"column:checked_at"` // 最近探测时间
	CreatedAt     int64  `json:"createdAt" gorm:"column:created_at"`           // 创建时间
	UpdatedAt     int64  `json:"updatedAt" gorm:"column:updated_at"`           // 更新时间
}

// TableName 返回账号渠道表名。
func (AccountChannel) TableName() string {
	return "account_channel"
}
