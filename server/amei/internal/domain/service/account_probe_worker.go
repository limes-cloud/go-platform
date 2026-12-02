package service

import (
	"fmt"
	"sync"
	"time"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
)

// AccountProbeStats 账号探测统计。
type AccountProbeStats struct {
	Scanned       int
	Valid         int
	Invalid       int
	Failed        int
	PersistFailed int
}

// AccountProbeWorker 周期探测账号登录态。
type AccountProbeWorker struct {
	repo        repository.Account
	probe       repository.AccountProbe
	interval    time.Duration
	batch       int
	concurrency int
}

// NewAccountProbeWorker 创建账号探测任务。
func NewAccountProbeWorker(
	repo repository.Account,
	probe repository.AccountProbe,
	interval time.Duration,
	batch, concurrency int,
) *AccountProbeWorker {
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	if batch <= 0 {
		batch = 100
	}
	if concurrency <= 0 {
		concurrency = 4
	}
	return &AccountProbeWorker{
		repo: repo, probe: probe, interval: interval, batch: batch, concurrency: concurrency,
	}
}

// RunOnce 执行一轮账号探测。
func (w *AccountProbeWorker) RunOnce(ctx core.Context, now time.Time) (AccountProbeStats, error) {
	var stats AccountProbeStats
	app := ctx.AppKey()
	if app == "" {
		return stats, fmt.Errorf("application context is required")
	}
	afterID := uint64(0)
	before := now.Add(-w.interval).Unix()
	for {
		list, err := w.repo.ListProbeCandidates(ctx, app, before, afterID, w.batch)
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
					item := list[i]
					result, probeErr := w.probe.Probe(ctx, item.Platform, item.Token)
					status := item.Status
					reason := ""
					if probeErr != nil {
						reason = "probe failed"
						statsMu.Lock()
						stats.Failed++
						statsMu.Unlock()
					} else if result == nil {
						reason = "probe returned empty result"
						statsMu.Lock()
						stats.Failed++
						statsMu.Unlock()
					} else if result.Valid {
						status = 1
						statsMu.Lock()
						stats.Valid++
						statsMu.Unlock()
					} else {
						status = -1
						reason = result.Reason
						statsMu.Lock()
						stats.Invalid++
						statsMu.Unlock()
					}
					if updateErr := w.repo.UpdateProbe(
						ctx,
						app,
						item.ID,
						status,
						reason,
						now.Unix(),
					); updateErr != nil {
						statsMu.Lock()
						stats.PersistFailed++
						if batchErr == nil {
							batchErr = fmt.Errorf("update account %d probe: %w", item.ID, updateErr)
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
