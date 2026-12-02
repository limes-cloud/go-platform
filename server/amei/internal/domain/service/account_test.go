package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/entity"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

type accountRepoStub struct {
	repository.Account
	mu             sync.Mutex
	accounts       map[uint64]*entity.Account
	groups         map[uint64]*entity.AccountGroup
	groupBindings  map[uint64][]uint64
	channels       map[uint64]*entity.AccountChannel
	updateProbeErr error
}

func newAccountRepoStub() *accountRepoStub {
	return &accountRepoStub{
		accounts:      map[uint64]*entity.Account{},
		groups:        map[uint64]*entity.AccountGroup{},
		groupBindings: map[uint64][]uint64{},
		channels:      map[uint64]*entity.AccountChannel{},
	}
}

func (s *accountRepoStub) Get(
	_ core.Context,
	app string,
	id uint64,
) (*entity.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.accounts[id]
	if !ok || item.App != app {
		return nil, gorm.ErrRecordNotFound
	}
	copyItem := *item
	copyItem.GroupIDs = append([]uint64(nil), s.groupBindings[id]...)
	return &copyItem, nil
}

func (s *accountRepoStub) GetByUser(
	_ core.Context,
	app, platform, userID string,
) (*entity.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.accounts {
		if item.App == app && item.Platform == platform && item.UserID == userID {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *accountRepoStub) List(
	_ core.Context,
	_ *types.ListAccountRequest,
) ([]*entity.Account, uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*entity.Account, 0, len(s.accounts))
	for _, item := range s.accounts {
		list = append(list, item)
	}
	return list, uint64(len(list)), nil
}

func (s *accountRepoStub) Create(_ core.Context, item *entity.Account) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item.ID = uint64(len(s.accounts) + 1)
	s.accounts[item.ID] = item
	s.groupBindings[item.ID] = append([]uint64(nil), item.GroupIDs...)
	return item.ID, nil
}

func (s *accountRepoStub) Update(_ core.Context, item *entity.Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accounts[item.ID] = item
	if item.GroupIDs != nil {
		s.groupBindings[item.ID] = append([]uint64(nil), item.GroupIDs...)
	}
	return nil
}

func (s *accountRepoStub) Delete(_ core.Context, _ string, id uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.accounts, id)
	delete(s.groupBindings, id)
	return nil
}

func (s *accountRepoStub) CountChannels(_ core.Context, _ string, accountID uint64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int64
	for _, item := range s.channels {
		if item.AccountID == accountID {
			count++
		}
	}
	return count, nil
}

func (s *accountRepoStub) ListProbeCandidates(
	_ core.Context,
	app string,
	before int64,
	afterID uint64,
	limit int,
) ([]*entity.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*entity.Account, 0, len(s.accounts))
	for _, item := range s.accounts {
		if item.App != app || item.ID <= afterID || item.Status != 1 {
			continue
		}
		if item.CheckedAt != nil && *item.CheckedAt > before {
			continue
		}
		list = append(list, item)
	}
	if len(list) > limit {
		list = list[:limit]
	}
	return list, nil
}

func (s *accountRepoStub) UpdateProbe(
	_ core.Context,
	app string,
	accountID uint64,
	status int32,
	reason string,
	checkedAt int64,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item := s.accounts[accountID]
	if item == nil || item.App != app {
		return gorm.ErrRecordNotFound
	}
	item.Status = status
	item.Reason = reason
	item.CheckedAt = &checkedAt
	return s.updateProbeErr
}

func (s *accountRepoStub) GetAccountGroup(
	_ core.Context,
	app string,
	id uint64,
) (*entity.AccountGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.groups[id]
	if !ok || item.App != app {
		return nil, gorm.ErrRecordNotFound
	}
	return item, nil
}

func (s *accountRepoStub) GetAccountGroupByName(
	_ core.Context,
	app, name string,
) (*entity.AccountGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.groups {
		if item.App == app && item.Name == name {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *accountRepoStub) ListAccountGroups(
	_ core.Context,
	req *types.ListAccountGroupRequest,
) ([]*entity.AccountGroup, uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*entity.AccountGroup, 0, len(s.groups))
	for _, item := range s.groups {
		if item.App == req.App {
			list = append(list, item)
		}
	}
	return list, uint64(len(list)), nil
}

func (s *accountRepoStub) ListAccountGroupsByIDs(
	_ core.Context,
	app string,
	ids []uint64,
) ([]*entity.AccountGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*entity.AccountGroup, 0, len(ids))
	for _, id := range ids {
		if item, ok := s.groups[id]; ok && item.App == app {
			list = append(list, item)
		}
	}
	return list, nil
}

func (s *accountRepoStub) CreateAccountGroup(
	_ core.Context,
	item *entity.AccountGroup,
) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item.ID = uint64(len(s.groups) + 1)
	s.groups[item.ID] = item
	return item.ID, nil
}

func (s *accountRepoStub) UpdateAccountGroup(_ core.Context, item *entity.AccountGroup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups[item.ID] = item
	return nil
}

func (s *accountRepoStub) DeleteAccountGroup(_ core.Context, _ string, id uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.groups, id)
	return nil
}

func (s *accountRepoStub) CountAccountGroupBindings(
	_ core.Context,
	_ string,
	groupID uint64,
) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int64
	for _, ids := range s.groupBindings {
		for _, id := range ids {
			if id == groupID {
				count++
			}
		}
	}
	return count, nil
}

func (s *accountRepoStub) GetChannel(
	_ core.Context,
	_ string,
	id uint64,
) (*entity.AccountChannel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if item, ok := s.channels[id]; ok {
		return item, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *accountRepoStub) GetChannelByAccount(
	_ core.Context,
	_ string,
	accountID uint64,
	channelCode string,
) (*entity.AccountChannel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.channels {
		if item.AccountID == accountID && item.ChannelCode == channelCode {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *accountRepoStub) ListChannels(
	_ core.Context,
	_ string,
	accountID uint64,
) ([]*entity.AccountChannel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*entity.AccountChannel, 0)
	for _, item := range s.channels {
		if item.AccountID == accountID {
			list = append(list, item)
		}
	}
	return list, nil
}

func (s *accountRepoStub) CreateChannel(
	_ core.Context,
	item *entity.AccountChannel,
) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item.ID = uint64(len(s.channels) + 1)
	s.channels[item.ID] = item
	return item.ID, nil
}

func (s *accountRepoStub) UpdateChannel(_ core.Context, item *entity.AccountChannel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.channels[item.ID] = item
	return nil
}

func (s *accountRepoStub) DeleteChannel(_ core.Context, _ string, id uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.channels, id)
	return nil
}

func (s *accountRepoStub) ListChannelProbeCandidates(
	_ core.Context,
	app string,
	before int64,
	afterID uint64,
	limit int,
) ([]*types.AccountChannelProbeCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*types.AccountChannelProbeCandidate, 0)
	for _, item := range s.channels {
		if item.App != app || item.ID <= afterID || item.Status == types.AccountChannelStatusDisabled {
			continue
		}
		if item.CheckedAt != nil && *item.CheckedAt > before {
			continue
		}
		account := s.accounts[item.AccountID]
		if account == nil || account.Status != types.AccountStatusActive {
			continue
		}
		list = append(list, &types.AccountChannelProbeCandidate{
			ID: item.ID, AccountID: item.AccountID, ChannelCode: item.ChannelCode,
			Credential: account.Token, Status: item.Status, Reason: item.Reason,
		})
	}
	if len(list) > limit {
		list = list[:limit]
	}
	return list, nil
}

func (s *accountRepoStub) UpdateChannelProbe(
	_ core.Context,
	app string,
	channelID uint64,
	status int32,
	reason string,
	checkedAt int64,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item := s.channels[channelID]
	if item == nil || item.App != app {
		return gorm.ErrRecordNotFound
	}
	item.Status = status
	item.Reason = reason
	item.CheckedAt = &checkedAt
	return nil
}

type accountProbeStub struct{}

func (*accountProbeStub) Probe(
	_ core.Context,
	_ string,
	token string,
) (*types.AccountProbeResult, error) {
	if token == "valid" {
		return &types.AccountProbeResult{Valid: true, Status: 1, UserID: "1", Name: "用户"}, nil
	}
	return &types.AccountProbeResult{Valid: false, Status: -1, Reason: "失效"}, nil
}

func TestAccountProbeWorkerUpdatesStatus(t *testing.T) {
	repo := newAccountRepoStub()
	repo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", Token: "valid", Status: 1,
	}
	repo.accounts[2] = &entity.Account{
		ID: 2, App: "amei", Platform: "baidu", Token: "invalid", Status: 1,
	}
	worker := NewAccountProbeWorker(repo, &accountProbeStub{}, time.Minute, 10, 2)
	ctx := core.MustContext(context.Background())
	ctx.SetAppKey("amei")
	stats, err := worker.RunOnce(ctx, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Scanned != 2 || stats.Valid != 1 || stats.Invalid != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if repo.accounts[2].Status != -1 || repo.accounts[2].CheckedAt == nil {
		t.Fatalf("invalid account was not updated: %+v", repo.accounts[2])
	}
}

func TestAccountCreateInfersUserFromProbe(t *testing.T) {
	accountRepo := newAccountRepoStub()
	srv := NewAccount(
		accountRepo,
		platformCatalogStub{platforms: []repository.PlatformDescriptor{
			{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
		}},
		platformResolverStub{},
		nil,
		&accountProbeStub{},
	)
	id, err := srv.Create(core.Context{}, "amei", &types.CreateAccountRequest{
		Platform: "baidu", Token: "valid",
	})
	if err != nil {
		t.Fatal(err)
	}
	if id == 0 || accountRepo.accounts[id].UserID != "1" {
		t.Fatalf("account user id was not inferred: %+v", accountRepo.accounts[id])
	}
}

func TestAccountCreateBindsMultipleGroups(t *testing.T) {
	accountRepo := newAccountRepoStub()
	accountRepo.groups[10] = &entity.AccountGroup{ID: 10, App: "amei", Name: "分组一"}
	accountRepo.groups[20] = &entity.AccountGroup{ID: 20, App: "amei", Name: "分组二"}
	srv := NewAccount(
		accountRepo,
		platformCatalogStub{platforms: []repository.PlatformDescriptor{
			{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
		}},
		platformResolverStub{},
		nil,
		&accountProbeStub{},
	)
	id, err := srv.Create(core.Context{}, "amei", &types.CreateAccountRequest{
		Platform: "baidu", Token: "valid", GroupIDs: []uint64{10, 20, 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := accountRepo.groupBindings[id]
	if len(got) != 2 || got[0] != 10 || got[1] != 20 {
		t.Fatalf("account groups = %v, want [10 20]", got)
	}
}

func TestAccountUpdateGroupsPreservesOrReplacesExplicitly(t *testing.T) {
	accountRepo := newAccountRepoStub()
	accountRepo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", UserID: "1", Name: "账号", Status: 1,
	}
	accountRepo.groupBindings[1] = []uint64{10}
	accountRepo.groups[10] = &entity.AccountGroup{ID: 10, App: "amei", Name: "分组一"}
	accountRepo.groups[20] = &entity.AccountGroup{ID: 20, App: "amei", Name: "分组二"}
	srv := NewAccount(accountRepo, platformCatalogStub{}, platformResolverStub{}, nil, nil)

	name := "新名称"
	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, Name: &name,
	}); err != nil {
		t.Fatal(err)
	}
	if got := accountRepo.groupBindings[1]; len(got) != 1 || got[0] != 10 {
		t.Fatalf("groups changed without explicit update: %v", got)
	}

	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, GroupIDs: []uint64{20}, GroupsProvided: true,
	}); err != nil {
		t.Fatal(err)
	}
	if got := accountRepo.groupBindings[1]; len(got) != 1 || got[0] != 20 {
		t.Fatalf("groups were not replaced: %v", got)
	}

	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, GroupIDs: []uint64{}, GroupsProvided: true,
	}); err != nil {
		t.Fatal(err)
	}
	if got := accountRepo.groupBindings[1]; len(got) != 0 {
		t.Fatalf("groups were not cleared: %v", got)
	}
}

func TestAccountRejectsGroupFromAnotherTenant(t *testing.T) {
	accountRepo := newAccountRepoStub()
	accountRepo.groups[10] = &entity.AccountGroup{ID: 10, App: "other", Name: "其他租户分组"}
	srv := NewAccount(
		accountRepo,
		platformCatalogStub{platforms: []repository.PlatformDescriptor{
			{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
		}},
		platformResolverStub{},
		nil,
		&accountProbeStub{},
	)
	_, err := srv.Create(core.Context{}, "amei", &types.CreateAccountRequest{
		Platform: "baidu", Token: "valid", GroupIDs: []uint64{10},
	})
	if !apierrors.IsInvalidArgument(err) {
		t.Fatalf("cross-tenant group error = %v, want invalid argument", err)
	}
}

func TestAccountGroupLifecycleProtectsBoundGroups(t *testing.T) {
	accountRepo := newAccountRepoStub()
	srv := NewAccount(accountRepo, platformCatalogStub{}, platformResolverStub{}, nil, nil)
	id, err := srv.CreateGroup(core.Context{}, "amei", &types.CreateAccountGroupRequest{Name: "重点账号"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.CreateGroup(core.Context{}, "amei", &types.CreateAccountGroupRequest{
		Name: "重点账号",
	}); !apierrors.IsConflict(err) {
		t.Fatalf("duplicate group error = %v, want conflict", err)
	}
	accountRepo.groupBindings[1] = []uint64{id}
	if err := srv.DeleteGroup(core.Context{}, "amei", id); !apierrors.IsConflict(err) {
		t.Fatalf("delete bound group error = %v, want conflict", err)
	}
	delete(accountRepo.groupBindings, 1)
	if err := srv.DeleteGroup(core.Context{}, "amei", id); err != nil {
		t.Fatal(err)
	}
}

func TestAccountUpdateQRRefreshesProbeIdentity(t *testing.T) {
	accountRepo := newAccountRepoStub()
	accountRepo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", UserID: "1", Name: "旧名称", Token: "old",
	}
	qrStore := &accountQRStoreStub{
		sessions: make(map[string]*types.QRSession),
		tickets: map[string]*types.QRTicket{
			"ticket": {
				App:       "amei",
				Platform:  "baidu",
				Token:     "valid",
				UserID:    "1",
				Name:      "扫码用户",
				ExpiresAt: time.Now().Add(time.Minute).Unix(),
			},
		},
	}
	srv := NewAccount(
		accountRepo,
		platformCatalogStub{platforms: []repository.PlatformDescriptor{
			{PlatformCode: types.PlatformBaidu, PlatformName: "百度"},
		}},
		platformResolverStub{},
		NewAccountQR(nil, qrStore, nil),
		&accountProbeStub{},
	)
	ticket := "ticket"
	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, QRTicket: &ticket,
	}); err != nil {
		t.Fatal(err)
	}
	updated := accountRepo.accounts[1]
	if updated.Name != "用户" || updated.UserID != "1" || updated.Token != "valid" {
		t.Fatalf("QR update did not refresh identity: %+v", updated)
	}
}

func TestAccountUpdateRequiresDisableReasonAndEnableClearsIt(t *testing.T) {
	accountRepo := newAccountRepoStub()
	accountRepo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", UserID: "1", Name: "账号", Status: 1,
	}
	srv := NewAccount(
		accountRepo,
		platformCatalogStub{},
		platformResolverStub{},
		nil,
		nil,
	)

	disabled := int32(0)
	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, Status: &disabled,
	}); !apierrors.IsInvalidArgument(err) {
		t.Fatalf("disable without reason error = %v, want invalid argument", err)
	}

	reason := "违规操作"
	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, Status: &disabled, Reason: &reason,
	}); err != nil {
		t.Fatal(err)
	}
	if accountRepo.accounts[1].Status != 0 || accountRepo.accounts[1].Reason != reason {
		t.Fatalf("disabled account = %+v", accountRepo.accounts[1])
	}

	enabled := int32(1)
	if err := srv.Update(core.Context{}, "amei", &types.UpdateAccountRequest{
		ID: 1, Status: &enabled,
	}); err != nil {
		t.Fatal(err)
	}
	if accountRepo.accounts[1].Status != 1 || accountRepo.accounts[1].Reason != "" {
		t.Fatalf("enabled account = %+v", accountRepo.accounts[1])
	}
}

func TestAccountProbeWorkerReturnsPersistenceError(t *testing.T) {
	repo := newAccountRepoStub()
	repo.updateProbeErr = gorm.ErrInvalidDB
	repo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", Token: "valid", Status: 1,
	}
	worker := NewAccountProbeWorker(repo, &accountProbeStub{}, time.Minute, 10, 1)
	ctx := core.MustContext(context.Background())
	ctx.SetAppKey("amei")
	stats, err := worker.RunOnce(ctx, time.Now())
	if err == nil {
		t.Fatal("expected persistence error")
	}
	if stats.PersistFailed != 1 {
		t.Fatalf("persist failed = %d, want 1", stats.PersistFailed)
	}
}

type accountChannelCheckerStub struct {
	descriptor repository.Descriptor
	session    *types.Session
	err        error
}

func (s *accountChannelCheckerStub) Descriptor() repository.Descriptor {
	return s.descriptor
}

func (s *accountChannelCheckerStub) CheckAccount(
	_ core.Context,
	_ types.Account,
) (*types.Session, error) {
	return s.session, s.err
}

type accountChannelResolverStub struct {
	channel repository.Channel
}

func (s *accountChannelResolverStub) Resolve(
	_ core.Context,
	_ types.ChannelCode,
) (repository.Channel, bool) {
	return s.channel, s.channel != nil
}

func (s *accountChannelResolverStub) List(_ core.Context) []repository.Channel {
	if s.channel == nil {
		return nil
	}
	return []repository.Channel{s.channel}
}

func TestAccountChannelProbeWorkerPersistsBlockedStatus(t *testing.T) {
	repo := newAccountRepoStub()
	repo.accounts[1] = &entity.Account{
		ID: 1, App: "amei", Platform: "baidu", Token: "valid",
		Status: types.AccountStatusActive,
	}
	repo.channels[1] = &entity.AccountChannel{
		ID: 1, App: "amei", AccountID: 1, ChannelCode: "tieba",
		Status: types.AccountChannelStatusNormal,
	}
	resolver := &accountChannelResolverStub{channel: &accountChannelCheckerStub{
		descriptor: repository.Descriptor{
			PlatformCode: types.PlatformBaidu,
			ChannelCode:  types.ChannelTieba,
			AuthTypes:    []string{"cookie"},
		},
		session: &types.Session{
			Status: types.SessionStatusBlocked,
			Reason: "贴吧账号已被永久封禁或屏蔽",
		},
	}}
	worker := NewAccountChannelProbeWorker(repo, resolver, time.Minute, 10, 1)
	ctx := core.MustContext(context.Background())
	ctx.SetAppKey("amei")
	now := time.Now()
	stats, err := worker.RunOnce(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Scanned != 1 || stats.Blocked != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	item := repo.channels[1]
	if item.Status != types.AccountChannelStatusBlocked || item.Reason == "" || item.CheckedAt == nil {
		t.Fatalf("blocked channel was not persisted: %+v", item)
	}
}
