// Package dbs 提供 GORM 仓储实现。
package dbs

import (
	"time"

	"gorm.io/gorm"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// Account 平台账号及渠道绑定仓储。
type Account struct{}

// NewAccount 创建账号仓储。
func NewAccount() *Account {
	return &Account{}
}

// Get 查询单个账号。
func (r *Account) Get(ctx core.Context, app string, id uint64) (*entity.Account, error) {
	var item entity.Account
	if err := ctx.DB().Where("app = ? AND id = ?", app, id).First(&item).Error; err != nil {
		return &item, err
	}
	groupIDs, err := listAccountGroupIDs(ctx.DB(), app, []uint64{id})
	if err != nil {
		return &item, err
	}
	item.GroupIDs = groupIDs[id]
	return &item, nil
}

// GetByUser 按所属平台和用户 ID 查询账号。
func (r *Account) GetByUser(
	ctx core.Context,
	app, platform, userID string,
) (*entity.Account, error) {
	var item entity.Account
	return &item, ctx.DB().
		Where("app = ? AND platform = ? AND user_id = ?", app, platform, userID).
		First(&item).Error
}

// List 分页查询账号。
func (r *Account) List(
	ctx core.Context,
	req *types.ListAccountRequest,
) ([]*entity.Account, uint64, error) {
	query := ctx.DB().Model(&entity.Account{}).Where("app = ?", req.App)
	if req.Platform != nil && *req.Platform != "" {
		query = query.Where("platform = ?", *req.Platform)
	}
	if req.UserID != nil && *req.UserID != "" {
		query = query.Where("user_id = ?", *req.UserID)
	}
	if req.Name != nil && *req.Name != "" {
		query = query.Where("name LIKE ?", "%"+*req.Name+"%")
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}
	if req.GroupID != nil {
		query = query.Where(
			"id IN (?)",
			ctx.DB().Model(&entity.AccountGroupBinding{}).
				Select("account_id").
				Where("app = ? AND group_id = ?", req.App, *req.GroupID),
		)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*entity.Account
	if err := query.Order("id DESC").Offset(offset(req.Page, req.PageSize)).Limit(int(req.PageSize)).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	accountIDs := make([]uint64, 0, len(list))
	for _, item := range list {
		accountIDs = append(accountIDs, item.ID)
	}
	groupIDs, err := listAccountGroupIDs(ctx.DB(), req.App, accountIDs)
	if err != nil {
		return nil, 0, err
	}
	for _, item := range list {
		item.GroupIDs = groupIDs[item.ID]
	}
	return list, uint64(total), nil
}

// Create 创建账号。
func (r *Account) Create(ctx core.Context, item *entity.Account) (uint64, error) {
	setCreateTimes(&item.CreatedAt, &item.UpdatedAt)
	err := ctx.Transaction(func(tx core.Context) error {
		if err := tx.DB().Create(item).Error; err != nil {
			return err
		}
		return replaceAccountGroupBindings(tx.DB(), item.App, item.ID, item.GroupIDs)
	}, "create_account")
	return item.ID, err
}

// Update 更新账号。
func (r *Account) Update(ctx core.Context, item *entity.Account) error {
	item.UpdatedAt = time.Now().Unix()
	return ctx.Transaction(func(tx core.Context) error {
		if err := tx.DB().Model(&entity.Account{}).
			Where("app = ? AND id = ?", item.App, item.ID).
			Updates(map[string]any{
				"platform":   item.Platform,
				"user_id":    item.UserID,
				"name":       item.Name,
				"token":      item.Token,
				"status":     item.Status,
				"reason":     item.Reason,
				"ext":        item.Ext,
				"checked_at": item.CheckedAt,
				"updated_at": item.UpdatedAt,
			}).Error; err != nil {
			return err
		}
		if item.GroupIDs == nil {
			return nil
		}
		return replaceAccountGroupBindings(tx.DB(), item.App, item.ID, item.GroupIDs)
	}, "update_account")
}

// Delete 删除账号。
func (r *Account) Delete(ctx core.Context, app string, id uint64) error {
	return ctx.Transaction(func(tx core.Context) error {
		if err := tx.DB().
			Where("app = ? AND account_id = ?", app, id).
			Delete(&entity.AccountGroupBinding{}).Error; err != nil {
			return err
		}
		return tx.DB().Where("app = ? AND id = ?", app, id).Delete(&entity.Account{}).Error
	}, "delete_account")
}

// CountChannels 统计账号接入的渠道数量。
func (r *Account) CountChannels(ctx core.Context, app string, accountID uint64) (int64, error) {
	var count int64
	err := ctx.DB().Model(&entity.AccountChannel{}).
		Where("app = ? AND account_id = ?", app, accountID).
		Count(&count).Error
	return count, err
}

// ListProbeCandidates 分页查询待探测账号。
func (r *Account) ListProbeCandidates(
	ctx core.Context,
	app string,
	before int64,
	afterID uint64,
	limit int,
) ([]*entity.Account, error) {
	var list []*entity.Account
	err := ctx.DB().
		Where(
			"app = ? AND status = 1 AND (checked_at IS NULL OR checked_at <= ?) AND id > ?",
			app,
			before,
			afterID,
		).
		Order("id ASC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

// UpdateProbe 更新账号探测结果。
func (r *Account) UpdateProbe(
	ctx core.Context,
	app string,
	accountID uint64,
	status int32,
	reason string,
	checkedAt int64,
) error {
	return ctx.DB().Model(&entity.Account{}).Where("app = ? AND id = ?", app, accountID).Updates(map[string]any{
		"status":     status,
		"reason":     reason,
		"checked_at": checkedAt,
		"updated_at": time.Now().Unix(),
	}).Error
}

// GetAccountGroup 查询账号分组。
func (r *Account) GetAccountGroup(
	ctx core.Context,
	app string,
	id uint64,
) (*entity.AccountGroup, error) {
	var item entity.AccountGroup
	return &item, ctx.DB().
		Where("app = ? AND id = ?", app, id).
		First(&item).Error
}

// GetAccountGroupByName 按名称查询账号分组。
func (r *Account) GetAccountGroupByName(
	ctx core.Context,
	app, name string,
) (*entity.AccountGroup, error) {
	var item entity.AccountGroup
	return &item, ctx.DB().
		Where("app = ? AND name = ?", app, name).
		First(&item).Error
}

// ListAccountGroups 分页查询账号分组。
func (r *Account) ListAccountGroups(
	ctx core.Context,
	req *types.ListAccountGroupRequest,
) ([]*entity.AccountGroup, uint64, error) {
	query := ctx.DB().Model(&entity.AccountGroup{}).Where("app = ?", req.App)
	if req.Name != nil && *req.Name != "" {
		query = query.Where("name LIKE ?", "%"+*req.Name+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*entity.AccountGroup
	err := query.
		Order("id ASC").
		Offset(offset(req.Page, req.PageSize)).
		Limit(int(req.PageSize)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	groupIDs := make([]uint64, 0, len(list))
	for _, item := range list {
		groupIDs = append(groupIDs, item.ID)
	}
	counts, err := countAccountGroups(ctx.DB(), req.App, groupIDs)
	if err != nil {
		return nil, 0, err
	}
	for _, item := range list {
		item.AccountCount = counts[item.ID]
	}
	return list, uint64(total), nil
}

// ListAccountGroupsByIDs 查询租户内指定 ID 的账号分组。
func (r *Account) ListAccountGroupsByIDs(
	ctx core.Context,
	app string,
	ids []uint64,
) ([]*entity.AccountGroup, error) {
	if len(ids) == 0 {
		return []*entity.AccountGroup{}, nil
	}
	var list []*entity.AccountGroup
	err := ctx.DB().
		Where("app = ? AND id IN ?", app, ids).
		Order("id ASC").
		Find(&list).Error
	return list, err
}

// CreateAccountGroup 创建账号分组。
func (r *Account) CreateAccountGroup(
	ctx core.Context,
	item *entity.AccountGroup,
) (uint64, error) {
	setCreateTimes(&item.CreatedAt, &item.UpdatedAt)
	return item.ID, ctx.DB().Create(item).Error
}

// UpdateAccountGroup 更新账号分组。
func (r *Account) UpdateAccountGroup(ctx core.Context, item *entity.AccountGroup) error {
	item.UpdatedAt = time.Now().Unix()
	return ctx.DB().Model(&entity.AccountGroup{}).
		Where("app = ? AND id = ?", item.App, item.ID).
		Updates(map[string]any{
			"name":       item.Name,
			"updated_at": item.UpdatedAt,
		}).Error
}

// DeleteAccountGroup 删除账号分组。
func (r *Account) DeleteAccountGroup(ctx core.Context, app string, id uint64) error {
	return ctx.DB().
		Where("app = ? AND id = ?", app, id).
		Delete(&entity.AccountGroup{}).Error
}

// CountAccountGroupBindings 统计分组下的账号数量。
func (r *Account) CountAccountGroupBindings(
	ctx core.Context,
	app string,
	groupID uint64,
) (int64, error) {
	var count int64
	err := ctx.DB().Model(&entity.AccountGroupBinding{}).
		Where("app = ? AND group_id = ?", app, groupID).
		Count(&count).Error
	return count, err
}

// GetChannel 查询账号渠道。
func (r *Account) GetChannel(
	ctx core.Context,
	app string,
	id uint64,
) (*entity.AccountChannel, error) {
	var item entity.AccountChannel
	return &item, ctx.DB().Where("app = ? AND id = ?", app, id).First(&item).Error
}

// GetChannelByAccount 按账号和渠道查询绑定。
func (r *Account) GetChannelByAccount(
	ctx core.Context,
	app string,
	accountID uint64,
	channelCode string,
) (*entity.AccountChannel, error) {
	var item entity.AccountChannel
	return &item, ctx.DB().
		Where("app = ? AND account_id = ? AND channel_code = ?", app, accountID, channelCode).
		First(&item).Error
}

// ListChannels 查询账号接入的全部渠道。
func (r *Account) ListChannels(
	ctx core.Context,
	app string,
	accountID uint64,
) ([]*entity.AccountChannel, error) {
	var list []*entity.AccountChannel
	err := ctx.DB().
		Where("app = ? AND account_id = ?", app, accountID).
		Order("priority DESC, id ASC").
		Find(&list).Error
	return list, err
}

// CreateChannel 创建账号渠道。
func (r *Account) CreateChannel(
	ctx core.Context,
	item *entity.AccountChannel,
) (uint64, error) {
	setCreateTimes(&item.CreatedAt, &item.UpdatedAt)
	return item.ID, ctx.DB().Create(item).Error
}

// UpdateChannel 更新账号渠道。
func (r *Account) UpdateChannel(ctx core.Context, item *entity.AccountChannel) error {
	item.UpdatedAt = time.Now().Unix()
	return ctx.DB().Model(&entity.AccountChannel{}).
		Where("app = ? AND id = ?", item.App, item.ID).
		Updates(map[string]any{
			"channel_uid": item.ChannelUserID,
			"status":      item.Status,
			"priority":    item.Priority,
			"quota":       item.Quota,
			"reason":      item.Reason,
			"ext":         item.Ext,
			"checked_at":  item.CheckedAt,
			"updated_at":  item.UpdatedAt,
		}).Error
}

// ListChannelProbeCandidates 分页查询待探测的账号渠道。
func (r *Account) ListChannelProbeCandidates(
	ctx core.Context,
	app string,
	before int64,
	afterID uint64,
	limit int,
) ([]*types.AccountChannelProbeCandidate, error) {
	var list []*types.AccountChannelProbeCandidate
	err := ctx.DB().
		Table("account_channel AS channel").
		Select(
			"channel.id, channel.account_id, channel.channel_code, "+
				"channel.status, channel.reason, account.token AS credential",
		).
		Joins(
			"JOIN account ON account.app = channel.app AND account.id = channel.account_id",
		).
		Where(
			"channel.app = ? AND account.status = ? AND channel.status <> ?",
			app,
			types.AccountStatusActive,
			types.AccountChannelStatusDisabled,
		).
		Where(
			"(channel.checked_at IS NULL OR channel.checked_at <= ?) AND channel.id > ?",
			before,
			afterID,
		).
		Order("channel.id ASC").
		Limit(limit).
		Scan(&list).Error
	return list, err
}

// UpdateChannelProbe 更新账号渠道探测结果。
func (r *Account) UpdateChannelProbe(
	ctx core.Context,
	app string,
	channelID uint64,
	status int32,
	reason string,
	checkedAt int64,
) error {
	return ctx.DB().Model(&entity.AccountChannel{}).
		Where("app = ? AND id = ?", app, channelID).
		Updates(map[string]any{
			"status":     status,
			"reason":     reason,
			"checked_at": checkedAt,
			"updated_at": time.Now().Unix(),
		}).Error
}

// DeleteChannel 删除账号渠道。
func (r *Account) DeleteChannel(ctx core.Context, app string, id uint64) error {
	return ctx.DB().Where("app = ? AND id = ?", app, id).Delete(&entity.AccountChannel{}).Error
}

func listAccountGroupIDs(
	db *gorm.DB,
	app string,
	accountIDs []uint64,
) (map[uint64][]uint64, error) {
	result := make(map[uint64][]uint64, len(accountIDs))
	if len(accountIDs) == 0 {
		return result, nil
	}
	var bindings []*entity.AccountGroupBinding
	if err := db.
		Where("app = ? AND account_id IN ?", app, accountIDs).
		Order("account_id ASC, group_id ASC").
		Find(&bindings).Error; err != nil {
		return nil, err
	}
	for _, binding := range bindings {
		result[binding.AccountID] = append(result[binding.AccountID], binding.GroupID)
	}
	return result, nil
}

func replaceAccountGroupBindings(
	db *gorm.DB,
	app string,
	accountID uint64,
	groupIDs []uint64,
) error {
	if err := db.
		Where("app = ? AND account_id = ?", app, accountID).
		Delete(&entity.AccountGroupBinding{}).Error; err != nil {
		return err
	}
	if len(groupIDs) == 0 {
		return nil
	}
	now := time.Now().Unix()
	bindings := make([]*entity.AccountGroupBinding, 0, len(groupIDs))
	for _, groupID := range groupIDs {
		bindings = append(bindings, &entity.AccountGroupBinding{
			App:       app,
			AccountID: accountID,
			GroupID:   groupID,
			CreatedAt: now,
		})
	}
	return db.Create(&bindings).Error
}

func countAccountGroups(
	db *gorm.DB,
	app string,
	groupIDs []uint64,
) (map[uint64]uint64, error) {
	result := make(map[uint64]uint64, len(groupIDs))
	if len(groupIDs) == 0 {
		return result, nil
	}
	type row struct {
		GroupID uint64
		Count   uint64
	}
	var rows []row
	if err := db.Model(&entity.AccountGroupBinding{}).
		Select("group_id, COUNT(*) AS count").
		Where("app = ? AND group_id IN ?", app, groupIDs).
		Group("group_id").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.GroupID] = item.Count
	}
	return result, nil
}

var _ repository.Account = (*Account)(nil)
