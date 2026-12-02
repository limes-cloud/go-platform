package dbs

import (
	"sync"

	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/domain/repository"
	"github.com/limes-cloud/shortlink/internal/types"
)

// Analytics 短链访问记录 MySQL 仓储实现。
type Analytics struct{}

var (
	analyticsIns  *Analytics
	analyticsOnce sync.Once
)

// NewAnalytics 初始化访问统计仓储。
func NewAnalytics() *Analytics {
	analyticsOnce.Do(func() {
		analyticsIns = &Analytics{}
	})
	return analyticsIns
}

// CreateVisits 批量写入访问记录。
func (r *Analytics) CreateVisits(ctx core.Context, list []*entity.LinkVisit) error {
	if len(list) == 0 {
		return nil
	}
	return ctx.DB().CreateInBatches(list, 200).Error
}

// Overview 查询指定应用、时间范围内的全局统计。
func (r *Analytics) Overview(
	ctx core.Context, app string, since, todaySince int64,
) (*types.AnalyticsOverview, error) {
	result := &types.AnalyticsOverview{
		Trend:    make([]types.DailyVisitItem, 0),
		TopLinks: make([]types.AnalyticsLinkItem, 0),
	}
	var totals struct {
		TotalVisits uint64 `gorm:"column:total_visits"`
		TodayVisits uint64 `gorm:"column:today_visits"`
		UniqueIPs   uint64 `gorm:"column:unique_ips"`
		ActiveLinks uint64 `gorm:"column:active_links"`
	}
	if err := ctx.DB().Model(&entity.LinkVisit{}).
		Where("app = ? AND visited_at >= ?", app, since).
		Select(
			"COUNT(*) AS total_visits, "+
				"SUM(CASE WHEN visited_at >= ? THEN 1 ELSE 0 END) AS today_visits, "+
				"COUNT(DISTINCT ip) AS unique_ips, "+
				"COUNT(DISTINCT link_id) AS active_links",
			todaySince,
		).
		Scan(&totals).Error; err != nil {
		return nil, err
	}
	result.TotalVisits = totals.TotalVisits
	result.TodayVisits = totals.TodayVisits
	result.UniqueIPs = totals.UniqueIPs
	result.ActiveLinks = totals.ActiveLinks
	if err := ctx.DB().Model(&entity.LinkVisit{}).
		Where("app = ? AND visited_at >= ?", app, since).
		Select("FROM_UNIXTIME(visited_at, '%Y-%m-%d') AS date, COUNT(*) AS count").
		Group("date").
		Order("date ASC").
		Scan(&result.Trend).Error; err != nil {
		return nil, err
	}
	if err := ctx.DB().Table("linkvisit AS a").
		Select("a.link_id, MAX(a.code) AS code, COALESCE(MAX(s.title), MAX(a.code)) AS title, COUNT(*) AS count").
		Joins("LEFT JOIN shortlink AS s ON s.id = a.link_id AND s.app = a.app").
		Where("a.app = ? AND a.visited_at >= ?", app, since).
		Group("a.link_id").
		Order("count DESC, a.link_id ASC").
		Limit(10).
		Scan(&result.TopLinks).Error; err != nil {
		return nil, err
	}
	var err error
	if result.DeviceStats, err = r.dimensionStats(ctx, app, "device_type", since, 0); err != nil {
		return nil, err
	}
	if result.BrowserStats, err = r.dimensionStats(ctx, app, "browser", since, 0); err != nil {
		return nil, err
	}
	if result.OSStats, err = r.dimensionStats(ctx, app, "os", since, 0); err != nil {
		return nil, err
	}
	return result, nil
}

// LinkStats 查询指定短链的统计数据。
func (r *Analytics) LinkStats(
	ctx core.Context, app string, linkID uint32, since int64,
) (*types.LinkAnalytics, error) {
	result := &types.LinkAnalytics{
		LinkID: linkID,
		Trend:  make([]types.DailyVisitItem, 0),
	}
	var totals struct {
		TotalVisits  uint64 `gorm:"column:total_visits"`
		UniqueIPs    uint64 `gorm:"column:unique_ips"`
		FirstVisitAt int64  `gorm:"column:first_visit_at"`
		LastVisitAt  int64  `gorm:"column:last_visit_at"`
	}
	if err := ctx.DB().Model(&entity.LinkVisit{}).
		Where("app = ? AND link_id = ? AND visited_at >= ?", app, linkID, since).
		Select(
			"COALESCE(COUNT(*), 0) AS total_visits, " +
				"COALESCE(COUNT(DISTINCT ip), 0) AS unique_ips, " +
				"COALESCE(MIN(visited_at), 0) AS first_visit_at, " +
				"COALESCE(MAX(visited_at), 0) AS last_visit_at",
		).
		Scan(&totals).Error; err != nil {
		return nil, err
	}
	result.TotalVisits = totals.TotalVisits
	result.UniqueIPs = totals.UniqueIPs
	result.FirstVisitAt = totals.FirstVisitAt
	result.LastVisitAt = totals.LastVisitAt
	if err := ctx.DB().Model(&entity.LinkVisit{}).
		Where("app = ? AND link_id = ? AND visited_at >= ?", app, linkID, since).
		Select("FROM_UNIXTIME(visited_at, '%Y-%m-%d') AS date, COUNT(*) AS count").
		Group("date").
		Order("date ASC").
		Scan(&result.Trend).Error; err != nil {
		return nil, err
	}
	var err error
	if result.DeviceStats, err = r.dimensionStats(ctx, app, "device_type", since, linkID); err != nil {
		return nil, err
	}
	if result.BrowserStats, err = r.dimensionStats(ctx, app, "browser", since, linkID); err != nil {
		return nil, err
	}
	if result.OSStats, err = r.dimensionStats(ctx, app, "os", since, linkID); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Analytics) dimensionStats(
	ctx core.Context, app, column string, since int64, linkID uint32,
) ([]types.AnalyticsDimensionItem, error) {
	list := make([]types.AnalyticsDimensionItem, 0)
	db := ctx.DB().Model(&entity.LinkVisit{}).
		Where("app = ? AND visited_at >= ?", app, since)
	if linkID > 0 {
		db = db.Where("link_id = ?", linkID)
	}
	err := db.
		Select("COALESCE(NULLIF(" + column + ", ''), 'unknown') AS name, COUNT(*) AS count").
		Group(column).
		Order("count DESC").
		Limit(10).
		Scan(&list).Error
	return list, err
}

var _ repository.Analytics = (*Analytics)(nil)
