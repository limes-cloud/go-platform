package repository

import (
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/types"
)

// Analytics 短链访问记录与统计仓储接口。
type Analytics interface {
	// CreateVisits 批量写入访问记录。
	CreateVisits(ctx core.Context, list []*entity.LinkVisit) error
	// Overview 查询指定应用、天数内及今日的全局统计。
	Overview(
		ctx core.Context, app string, since, todaySince int64,
	) (*types.AnalyticsOverview, error)
	// LinkStats 查询指定应用、短链在时间范围内的统计。
	LinkStats(
		ctx core.Context, app string, linkID uint32, since int64,
	) (*types.LinkAnalytics, error)
}
