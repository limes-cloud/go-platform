package service

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

// AccountChannelProbeStats 账号渠道探测统计。
type AccountChannelProbeStats struct {
	Scanned       int // 扫描数
	Valid         int // 正常数
	Invalid       int // 失效数
	Blocked       int // 封禁数
	Failed        int // 临时失败数
	PersistFailed int // 持久化失败数
}

// AccountChannelProbeWorker 周期探测账号渠道有效性。
type AccountChannelProbeWorker struct {
	repo        repository.Account
	channels    repository.ChannelResolver
	interval    time.Duration
	batch       int
	concurrency int
}

// NewAccountChannelProbeWorker 创建账号渠道探测任务。
func NewAccountChannelProbeWorker(
	repo repository.Account,
	channels repository.ChannelResolver,
	interval time.Duration,
	batch, concurrency int,
) *AccountChannelProbeWorker {
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	if batch <= 0 {
		batch = 100
	}
	if concurrency <= 0 {
		concurrency = 4
	}
	return &AccountChannelProbeWorker{
		repo: repo, channels: channels, interval: interval, batch: batch, concurrency: concurrency,
	}
}

// RunOnce 执行一轮账号渠道有效性探测。
func (w *AccountChannelProbeWorker) RunOnce(
	ctx core.Context,
	now time.Time,
) (AccountChannelProbeStats, error) {
	var stats AccountChannelProbeStats
	app := ctx.AppKey()
	if app == "" {
		return stats, fmt.Errorf("application context is required")
	}
	afterID := uint64(0)
	before := now.Add(-w.interval).Unix()
	for {
		list, err := w.repo.ListChannelProbeCandidates(ctx, app, before, afterID, w.batch)
		if err != nil {
			return stats, err
		}
		if len(list) == 0 {
			break
		}
		stats.Scanned += len(list)
		jobs := make(chan int)
		var wg sync.WaitGroup
		var statsMu sync.Mutex
		var batchErr error
		for index := 0; index < w.concurrency; index++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					candidate := list[i]
					status, reason, outcome := w.probe(ctx, candidate)
					switch outcome {
					case accountChannelProbeValid:
						statsMu.Lock()
						stats.Valid++
						statsMu.Unlock()
					case accountChannelProbeBlocked:
						statsMu.Lock()
						stats.Blocked++
						statsMu.Unlock()
					case accountChannelProbeInvalid:
						statsMu.Lock()
						stats.Invalid++
						statsMu.Unlock()
					default:
						statsMu.Lock()
						stats.Failed++
						statsMu.Unlock()
					}
					if updateErr := w.repo.UpdateChannelProbe(
						ctx,
						app,
						candidate.ID,
						status,
						reason,
						now.Unix(),
					); updateErr != nil {
						statsMu.Lock()
						stats.PersistFailed++
						if batchErr == nil {
							batchErr = fmt.Errorf(
								"update account channel %d probe: %w",
								candidate.ID,
								updateErr,
							)
						}
						statsMu.Unlock()
					}
				}
			}()
		}
		for index := range list {
			jobs <- index
		}
		close(jobs)
		wg.Wait()
		if batchErr != nil {
			return stats, batchErr
		}
		afterID = list[len(list)-1].ID
		if len(list) < w.batch {
			break
		}
	}
	return stats, nil
}

type accountChannelProbeOutcome int

const (
	accountChannelProbeFailed accountChannelProbeOutcome = iota
	accountChannelProbeValid
	accountChannelProbeInvalid
	accountChannelProbeBlocked
)

func (w *AccountChannelProbeWorker) probe(
	ctx core.Context,
	candidate *types.AccountChannelProbeCandidate,
) (int32, string, accountChannelProbeOutcome) {
	channel, ok := w.channels.Resolve(ctx, types.ChannelCode(candidate.ChannelCode))
	if !ok {
		return candidate.Status, candidate.Reason, accountChannelProbeFailed
	}
	checker, ok := channel.(repository.SessionChecker)
	if !ok {
		return candidate.Status, candidate.Reason, accountChannelProbeFailed
	}
	descriptor := channel.Descriptor()
	authType := ""
	if len(descriptor.AuthTypes) > 0 {
		authType = descriptor.AuthTypes[0]
	}
	session, err := checker.CheckAccount(ctx, types.Account{
		Ref:        strconv.FormatUint(candidate.AccountID, 10),
		Credential: candidate.Credential,
		AuthType:   authType,
	})
	if err != nil {
		var channelErr *types.ChannelError
		if errors.As(err, &channelErr) {
			switch channelErr.Code {
			case types.ErrorAuthRequired:
				return types.AccountChannelStatusInvalid, "贴吧登录已失效", accountChannelProbeInvalid
			case types.ErrorAccountRestricted:
				return types.AccountChannelStatusBlocked, "贴吧账号受限", accountChannelProbeBlocked
			case types.ErrorRateLimited:
				return types.AccountChannelStatusRateLimited, "贴吧账号触发了平台限流", accountChannelProbeInvalid
			case types.ErrorPlatformRejected:
				return types.AccountChannelStatusForbidden, "贴吧拒绝了账号请求", accountChannelProbeInvalid
			}
		}
		return candidate.Status, candidate.Reason, accountChannelProbeFailed
	}
	if session == nil {
		return candidate.Status, candidate.Reason, accountChannelProbeFailed
	}
	switch session.Status {
	case types.SessionStatusActive:
		return types.AccountChannelStatusNormal, "", accountChannelProbeValid
	case types.SessionStatusExpired:
		return types.AccountChannelStatusInvalid, "贴吧登录已失效", accountChannelProbeInvalid
	case types.SessionStatusBlocked:
		reason := session.Reason
		if reason == "" {
			reason = "贴吧账号已被封禁"
		}
		return types.AccountChannelStatusBlocked, reason, accountChannelProbeBlocked
	case types.SessionStatusNeedsAction:
		reason := session.Reason
		if reason == "" {
			reason = "贴吧账号需要人工处理"
		}
		return types.AccountChannelStatusFrozen, reason, accountChannelProbeInvalid
	case types.SessionStatusDisabled:
		reason := session.Reason
		if reason == "" {
			reason = "贴吧渠道已停用"
		}
		return types.AccountChannelStatusDisabled, reason, accountChannelProbeInvalid
	default:
		return candidate.Status, candidate.Reason, accountChannelProbeFailed
	}
}
