package app

import (
	"context"

	"github.com/limes-cloud/amei/internal/core"
)

func newBackgroundWorkerContext(ctx core.Context, name string) core.Context {
	workerCtx, cancel := context.WithCancel(context.WithoutCancel(ctx.Ctx()))
	ctx.BeforeStop(name+":stop", cancel)
	return core.MustContext(workerCtx)
}
