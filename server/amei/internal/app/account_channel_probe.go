package app

import (
	"strings"
	"time"

	"github.com/limes-cloud/kratosx/library/lock"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/infra/dbs"
)

// RegisterAccountChannelProbe 注册账号渠道有效性探测后台任务。
func RegisterAccountChannelProbe(ctx core.Context) {
	conf := ctx.Config().Account.ChannelProbe
	if !conf.Enabled {
		return
	}
	if strings.TrimSpace(ctx.Config().Account.AppKey) == "" {
		ctx.Logger().Errorw("msg", "amei account channel probe app key is empty")
		return
	}
	workerCtx := newBackgroundWorkerContext(ctx, "amei account channel probe")
	workerCtx.SetAppKey(ctx.Config().Account.AppKey)
	worker := service.NewAccountChannelProbeWorker(
		dbs.NewAccount(),
		channelRegistry(),
		conf.Interval,
		conf.Batch,
		conf.Concurrency,
	)
	ctx.AfterStart("amei account channel probe", func() {
		go func() {
			run := func() {
				runCtx := workerCtx.Clone()
				lk := runCtx.Lock(
					"amei:"+runCtx.AppKey()+":account:channel:probe:leader",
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
						"msg", "amei account channel probe failed",
						"err", err.Error(),
						"scanned", stats.Scanned,
						"valid", stats.Valid,
						"invalid", stats.Invalid,
						"blocked", stats.Blocked,
						"failed", stats.Failed,
						"persistFailed", stats.PersistFailed,
					)
					return
				}
				runCtx.Logger().Infow(
					"msg", "amei account channel probe finished",
					"scanned", stats.Scanned,
					"valid", stats.Valid,
					"invalid", stats.Invalid,
					"blocked", stats.Blocked,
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
