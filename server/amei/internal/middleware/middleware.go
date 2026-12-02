// Package middleware 提供 AMEI 全局中间件。
package middleware

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
	midmetadata "github.com/go-kratos/kratos/v2/middleware/metadata"
	kratosxmiddleware "github.com/limes-cloud/kratosx/middleware"
	"github.com/limes-cloud/manager/api/authorize"

	apierrors "github.com/limes-cloud/amei/api/errors"
)

// Middleware 返回全局中间件链。
func Middleware() []middleware.Middleware {
	return []middleware.Middleware{
		kratosxmiddleware.AppKey(),
		midmetadata.Server(),
		kratosxmiddleware.Validator(nil),
		ManagerAuth(),
	}
}

// ManagerAuth 校验 manager 管理端身份。
func ManagerAuth() middleware.Middleware {
	parseToken := authorize.AuthMiddleware()
	return func(handler middleware.Handler) middleware.Handler {
		checked := func(ctx context.Context, req any) (any, error) {
			if authorize.Get(ctx) == nil {
				return nil, apierrors.ErrorUnauthorized("unauthorized")
			}
			return handler(ctx, req)
		}
		return parseToken(checked)
	}
}
