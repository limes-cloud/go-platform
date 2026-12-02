package types

// DailyVisitItem 单日访问量。
type DailyVisitItem struct {
	Date  string `json:"date"`  // 日期，格式 YYYY-MM-DD
	Count uint64 `json:"count"` // 访问次数
}

// AnalyticsLinkItem 热门短链统计项。
type AnalyticsLinkItem struct {
	LinkID uint32 `json:"linkId"` // 短链ID
	Code   string `json:"code"`   // 短码
	Title  string `json:"title"`  // 短链标题
	Count  uint64 `json:"count"`  // 访问次数
}

// AnalyticsDimensionItem 维度聚合统计项。
type AnalyticsDimensionItem struct {
	Name  string `json:"name"`  // 维度值
	Count uint64 `json:"count"` // 访问次数
}

// AnalyticsOverview 全局短链统计。
type AnalyticsOverview struct {
	TotalVisits  uint64                   `json:"totalVisits"`  // 访问次数
	TodayVisits  uint64                   `json:"todayVisits"`  // 今日访问次数
	UniqueIPs    uint64                   `json:"uniqueIps"`    // 独立IP数
	ActiveLinks  uint64                   `json:"activeLinks"`  // 有访问的短链数
	Trend        []DailyVisitItem         `json:"trend"`        // 每日趋势
	TopLinks     []AnalyticsLinkItem      `json:"topLinks"`     // 热门短链
	DeviceStats  []AnalyticsDimensionItem `json:"deviceStats"`  // 设备类型分布
	BrowserStats []AnalyticsDimensionItem `json:"browserStats"` // 浏览器分布
	OSStats      []AnalyticsDimensionItem `json:"osStats"`      // 操作系统分布
}

// LinkAnalytics 单条短链统计。
type LinkAnalytics struct {
	LinkID       uint32                   `json:"linkId"`       // 短链ID
	Code         string                   `json:"code"`         // 短码
	Title        string                   `json:"title"`        // 短链标题
	TotalVisits  uint64                   `json:"totalVisits"`  // 访问次数
	UniqueIPs    uint64                   `json:"uniqueIps"`    // 独立IP数
	FirstVisitAt int64                    `json:"firstVisitAt"` // 首次访问时间
	LastVisitAt  int64                    `json:"lastVisitAt"`  // 最近访问时间
	Trend        []DailyVisitItem         `json:"trend"`        // 每日趋势
	DeviceStats  []AnalyticsDimensionItem `json:"deviceStats"`  // 设备类型分布
	BrowserStats []AnalyticsDimensionItem `json:"browserStats"` // 浏览器分布
	OSStats      []AnalyticsDimensionItem `json:"osStats"`      // 操作系统分布
}
