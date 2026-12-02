package dbs

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
)

// DistributionAttempt 分发幂等记录仓储。
type DistributionAttempt struct{}

// NewDistributionAttempt 创建分发幂等仓储。
func NewDistributionAttempt() *DistributionAttempt {
	return &DistributionAttempt{}
}

// GetByIdempotency 查询幂等记录。
func (r *DistributionAttempt) GetByIdempotency(
	ctx core.Context,
	app, platformCode, channelCode, idempotencyKey string,
) (*entity.DistributionAttempt, bool, error) {
	var item entity.DistributionAttempt
	err := ctx.DB().
		Where(
			"app = ? AND platform_code = ? AND channel_code = ? AND idempotency_key = ?",
			app,
			platformCode,
			channelCode,
			idempotencyKey,
		).
		First(&item).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &item, true, nil
}

// Create 创建幂等声明。
func (r *DistributionAttempt) Create(
	ctx core.Context,
	item *entity.DistributionAttempt,
) error {
	now := time.Now().Unix()
	item.CreatedAt = now
	item.UpdatedAt = now
	return ctx.DB().Create(item).Error
}

// Update 更新幂等结果或错误。
func (r *DistributionAttempt) Update(
	ctx core.Context,
	item *entity.DistributionAttempt,
) error {
	item.UpdatedAt = time.Now().Unix()
	return ctx.DB().Save(item).Error
}

var _ repository.DistributionAttemptStore = (*DistributionAttempt)(nil)
