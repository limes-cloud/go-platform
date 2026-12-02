package entity

// ContentCategory 内容分类。
type ContentCategory struct {
	ID        uint64 `json:"id" gorm:"primaryKey;autoIncrement"` // 主键
	App       string `json:"app" gorm:"column:app"`              // 应用标识
	Name      string `json:"name" gorm:"column:name"`            // 分类名称
	CreatedAt int64  `json:"createdAt" gorm:"column:created_at"` // 创建时间
	UpdatedAt int64  `json:"updatedAt" gorm:"column:updated_at"` // 更新时间
}

// TableName 返回内容分类表名。
func (ContentCategory) TableName() string {
	return "content_category"
}

// Content 内容帖子。
type Content struct {
	ID         uint64 `json:"id" gorm:"primaryKey;autoIncrement"`   // 主键
	App        string `json:"app" gorm:"column:app"`                // 应用标识
	CategoryID uint64 `json:"categoryId" gorm:"column:category_id"` // 内容分类 ID
	Title      string `json:"title" gorm:"column:title"`            // 标题
	Cover      string `json:"cover" gorm:"column:cover"`            // 封面地址
	Text       string `json:"text" gorm:"column:text"`              // 正文
	Video      string `json:"video" gorm:"column:video"`            // 视频地址
	Status     int32  `json:"status" gorm:"column:status"`          // 内容状态
	CreatedAt  int64  `json:"createdAt" gorm:"column:created_at"`   // 创建时间
	UpdatedAt  int64  `json:"updatedAt" gorm:"column:updated_at"`   // 更新时间
}

// TableName 返回内容表名。
func (Content) TableName() string {
	return "content"
}
