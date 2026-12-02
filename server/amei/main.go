// Package main 启动 AMEI 服务。
package main

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/app"
	"github.com/limes-cloud/amei/internal/core"
	initmenu "github.com/limes-cloud/amei/internal/initiator/menu"
	"github.com/limes-cloud/amei/internal/middleware"
	"github.com/limes-cloud/kratosx"
)

func main() {
	srv := core.InitApp(
		kratosx.WithRegistrarServer(app.Register),
		kratosx.WithValidateErrHook(func(ctx context.Context, err error) error {
			core.MustContext(ctx).Logger().Warnw("msg", "params validate error", "err", err)
			return errors.ErrorInvalidArgument("invalid argument")
		}),
		kratosx.WithMiddleware(middleware.Middleware()...),
	)

	app.RegisterAccountProbe(core.MustContext(context.Background()))
	app.RegisterAccountChannelProbe(core.MustContext(context.Background()))
	initmenu.Register(core.MustContext(context.Background()))
	if err := srv.App().Run(); err != nil {
		log.Fatal(err)
	}
}
