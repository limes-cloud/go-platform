// Package menu 在 AMEI 启动时向 Manager 注册菜单和接口权限。
package menu

import (
	"context"

	managerMenu "github.com/limes-cloud/manager/api/menu"

	"github.com/limes-cloud/amei/internal/core"
)

const registerModeAppend = "append"

// Register 在 AMEI 启动前幂等注册菜单和接口权限。
func Register(ctx core.Context) {
	ctx.BeforeStart("register amei menu", func() {
		conn, err := ctx.GrpcConn("Manager")
		if err != nil {
			ctx.Logger().Errorw("msg", "get manager grpc conn error", "err", err.Error())
			return
		}
		reply, err := managerMenu.NewMenuClient(conn).RegisterMenu(
			context.Background(),
			&managerMenu.RegisterMenuRequest{
				AppKeyword: appKeyword,
				Mode:       registerModeAppend,
				Menus:      menus,
			},
		)
		if err != nil {
			ctx.Logger().Errorw("msg", "register amei menu error", "err", err.Error())
			return
		}
		ctx.Logger().Infow(
			"msg", "register amei menu success",
			"created", reply.Created,
			"updated", reply.Updated,
			"deleted", reply.Deleted,
		)
	})
}
