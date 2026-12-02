package app

import (
	"context"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/limes-cloud/shortlink/internal/core"
)

type customRouteHandler func(kctx khttp.Context, ctx core.Context) error

// withMiddleware 让手写 HTTP 路由执行全局鉴权、AppKey 和 Validator 中间件链。
func withMiddleware(handler customRouteHandler) khttp.HandlerFunc {
	return func(kctx khttp.Context) error {
		h := kctx.Middleware(func(c context.Context, _ any) (any, error) {
			return nil, handler(kctx, core.MustContext(c))
		})
		_, err := h(kctx, nil)
		return err
	}
}
