package main

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/limes-cloud/kratosx"
	_ "go.uber.org/automaxprocs"

	"github.com/limes-cloud/shortlink/internal/app"
	"github.com/limes-cloud/shortlink/internal/core"
	initmenu "github.com/limes-cloud/shortlink/internal/initiator/menu"
	"github.com/limes-cloud/shortlink/internal/middleware"
)

func main() {
	srv := core.InitApp(
		kratosx.WithRegistrarServer(app.Register),
		kratosx.WithMiddlewareFirst(middleware.ManagerAuth(), middleware.AdminAuth()),
		kratosx.WithMiddleware(middleware.Middleware()...),
	)

	initmenu.Register(core.MustContext(context.Background()))

	if err := srv.App().Run(); err != nil {
		log.Fatal(err)
	}
}
