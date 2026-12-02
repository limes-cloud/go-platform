// Package repository 定义仓储和外部能力接口。
package repository

import (
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/types"
)

// Account 平台账号及其渠道绑定仓储。
type Account interface {
	Get(ctx core.Context, app string, id uint64) (*entity.Account, error)
	GetByUser(ctx core.Context, app, platform, userID string) (*entity.Account, error)
	List(ctx core.Context, req *types.ListAccountRequest) ([]*entity.Account, uint64, error)
	Create(ctx core.Context, item *entity.Account) (uint64, error)
	Update(ctx core.Context, item *entity.Account) error
	Delete(ctx core.Context, app string, id uint64) error
	CountChannels(ctx core.Context, app string, accountID uint64) (int64, error)
	ListProbeCandidates(
		ctx core.Context,
		app string,
		before int64,
		afterID uint64,
		limit int,
	) ([]*entity.Account, error)
	UpdateProbe(
		ctx core.Context,
		app string,
		accountID uint64,
		status int32,
		reason string,
		checkedAt int64,
	) error

	GetAccountGroup(ctx core.Context, app string, id uint64) (*entity.AccountGroup, error)
	GetAccountGroupByName(ctx core.Context, app, name string) (*entity.AccountGroup, error)
	ListAccountGroups(
		ctx core.Context,
		req *types.ListAccountGroupRequest,
	) ([]*entity.AccountGroup, uint64, error)
	ListAccountGroupsByIDs(
		ctx core.Context,
		app string,
		ids []uint64,
	) ([]*entity.AccountGroup, error)
	CreateAccountGroup(ctx core.Context, item *entity.AccountGroup) (uint64, error)
	UpdateAccountGroup(ctx core.Context, item *entity.AccountGroup) error
	DeleteAccountGroup(ctx core.Context, app string, id uint64) error
	CountAccountGroupBindings(ctx core.Context, app string, groupID uint64) (int64, error)

	GetChannel(ctx core.Context, app string, id uint64) (*entity.AccountChannel, error)
	GetChannelByAccount(
		ctx core.Context,
		app string,
		accountID uint64,
		channelCode string,
	) (*entity.AccountChannel, error)
	ListChannels(ctx core.Context, app string, accountID uint64) ([]*entity.AccountChannel, error)
	CreateChannel(ctx core.Context, item *entity.AccountChannel) (uint64, error)
	UpdateChannel(ctx core.Context, item *entity.AccountChannel) error
	DeleteChannel(ctx core.Context, app string, id uint64) error
	ListChannelProbeCandidates(
		ctx core.Context,
		app string,
		before int64,
		afterID uint64,
		limit int,
	) ([]*types.AccountChannelProbeCandidate, error)
	UpdateChannelProbe(
		ctx core.Context,
		app string,
		channelID uint64,
		status int32,
		reason string,
		checkedAt int64,
	) error
}

// AccountQRStore 保存二维码登录短期状态。
type AccountQRStore interface {
	SaveSession(ctx core.Context, session *types.QRSession, ttlSeconds int64) error
	GetSession(ctx core.Context, app, sessionID string) (*types.QRSession, bool, error)
	SaveTicket(ctx core.Context, ticket string, data *types.QRTicket, ttlSeconds int64) error
	ConsumeTicket(ctx core.Context, app, ticket string) (*types.QRTicket, bool, error)
}

// AccountQRClient 调用外部二维码登录平台。
type AccountQRClient interface {
	Create(ctx core.Context, platform string) (*types.QRCode, error)
	Poll(ctx core.Context, platform, sign, seedToken string) (*types.QRStatus, error)
	Complete(ctx core.Context, platform, seedToken, credential string) (string, error)
}

// AccountProbe 检查外部账号登录态。
type AccountProbe interface {
	Probe(ctx core.Context, platform, token string) (*types.AccountProbeResult, error)
}
