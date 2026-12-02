package middleware

import (
	"github.com/go-kratos/kratos/v2/middleware"
	midmetadata "github.com/go-kratos/kratos/v2/middleware/metadata"
	kratosxmiddleware "github.com/limes-cloud/kratosx/middleware"
)

// Middleware 返回短链服务全局中间件链。
func Middleware() []middleware.Middleware {
	return []middleware.Middleware{
		kratosxmiddleware.AppKey(),
		midmetadata.Server(),
		kratosxmiddleware.Validator(nil),
	}
}
