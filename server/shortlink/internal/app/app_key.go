package app

import (
	"strings"

	apierrors "github.com/limes-cloud/shortlink/api/errors"
	"github.com/limes-cloud/shortlink/internal/core"
)

const managerAppKey = "manager"

// resolveApp 解析数据所属应用。
// 普通应用始终使用 X-App-Key；manager 可以通过 app 参数管理指定应用的数据。
func resolveApp(ctx core.Context, requested string) (string, error) {
	loginApp := strings.TrimSpace(ctx.AppKey())
	if loginApp == "" {
		return "", apierrors.ParamsError("缺少应用标识（X-App-Key）")
	}
	if loginApp != managerAppKey {
		return loginApp, nil
	}
	targetApp := strings.TrimSpace(requested)
	if targetApp == "" {
		return loginApp, nil
	}
	if len(targetApp) > 64 {
		return "", apierrors.ParamsError("应用标识不能超过 64 字节")
	}
	return targetApp, nil
}
