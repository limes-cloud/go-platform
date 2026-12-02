package repository

import (
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
)

// DistributionAttemptStore 保存平台发布前的幂等声明和发布结果。
type DistributionAttemptStore interface {
	// GetByIdempotency 查询幂等记录。
	GetByIdempotency(
		ctx core.Context,
		app, platformCode, channelCode, idempotencyKey string,
	) (*entity.DistributionAttempt, bool, error)
	// Create 创建幂等声明。
	Create(ctx core.Context, item *entity.DistributionAttempt) error
	// Update 更新幂等结果或错误。
	Update(ctx core.Context, item *entity.DistributionAttempt) error
}
