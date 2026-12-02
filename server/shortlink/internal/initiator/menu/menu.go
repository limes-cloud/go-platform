package menu

import (
	"context"

	managerMenu "github.com/limes-cloud/manager/api/menu"

	"github.com/limes-cloud/shortlink/internal/core"
)

const registerModeAppend = "append"

// Register 向 Manager 幂等注册短链菜单和权限点。
func Register(ctx core.Context) {
	ctx.BeforeStart("register shortlink menu", func() {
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
			ctx.Logger().Errorw("msg", "register shortlink menu error", "err", err.Error())
			return
		}
		ctx.Logger().Infow(
			"msg", "register shortlink menu success",
			"created", reply.Created,
			"updated", reply.Updated,
			"deleted", reply.Deleted,
		)
	})
}
