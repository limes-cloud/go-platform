package app

import (
	"strings"
	"time"

	"github.com/limes-cloud/kratosx/library/lock"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/infra/dbs"
)

// RegisterAccountProbe 注册账号登录态探测后台任务。
func RegisterAccountProbe(ctx core.Context) {
	conf := ctx.Config().Account.Probe
	if !conf.Enabled {
		return
	}
	if strings.TrimSpace(ctx.Config().Account.AppKey) == "" {
		ctx.Logger().Errorw("msg", "amei account probe app key is empty")
		return
	}
	workerCtx := newBackgroundWorkerContext(ctx, "amei account probe")
	workerCtx.SetAppKey(ctx.Config().Account.AppKey)
	worker := service.NewAccountProbeWorker(
		dbs.NewAccount(),
		accountProbe(),
		conf.Interval,
		conf.Batch,
		conf.Concurrency,
	)
	ctx.AfterStart("amei account probe", func() {
		go func() {
			run := func() {
				runCtx := workerCtx.Clone()
				lk := runCtx.Lock(
					"amei:"+runCtx.AppKey()+":account:probe:leader",
					lock.WithLockTimeout(2*time.Minute),
					lock.WithLockAutoRenewal(),
				)
				ok, err := lk.TryAcquire()
				if err != nil || !ok {
					return
				}
				defer func() { _ = lk.Release() }()
				stats, err := worker.RunOnce(runCtx, time.Now())
				if err != nil {
					runCtx.Logger().Warnw(
						"msg", "amei account probe failed",
						"err", err.Error(),
						"scanned", stats.Scanned,
						"valid", stats.Valid,
						"invalid", stats.Invalid,
						"failed", stats.Failed,
						"persistFailed", stats.PersistFailed,
					)
					return
				}
				runCtx.Logger().Infow(
					"msg", "amei account probe finished",
					"scanned", stats.Scanned,
					"valid", stats.Valid,
					"invalid", stats.Invalid,
					"failed", stats.Failed,
					"persistFailed", stats.PersistFailed,
				)
			}
			run()
			ticker := time.NewTicker(conf.Interval)
			defer ticker.Stop()
			for {
				select {
				case <-workerCtx.Done():
					return
				case <-ticker.C:
					run()
				}
			}
		}()
	})
}
