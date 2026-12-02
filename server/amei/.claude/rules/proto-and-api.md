# Proto 与 API 规则

## Module

- 根模块为 `github.com/limes-cloud/amei`。
- API 模块为 `github.com/limes-cloud/amei/api`。
- 根模块通过 `replace` 引用本地 `./api`。

## Package

- proto package 使用 `amei.api.<service>`。
- 错误 proto package 使用 `amei.api.error`。
- Go package 路径使用 `github.com/limes-cloud/amei/api/...`。

## 路由

- 当前 HTTP 前缀统一为 `/amei/api/v1/*`。
- 资源 ID 通过 Query 或 Body 传递。
- 不新增非 proto 临时路由。

## 错误

- 错误码在 `api/errors/proto/errors.proto` 声明。
- 所有对外错误使用 PB 生成的 `ErrorXxx` 函数。
- 动态消息使用格式参数传递，例如 `ErrorInvalidArgument("%s", message)`。
- 不手工修改 `*.pb.go`。
- 重新生成 errors 时使用独立的源路径，避免与其他服务的 protobuf 文件注册名冲突。

## 校验

- proto validate 校验在入口执行。
- service 仍需执行依赖数据库或外部状态的关键业务校验。
- app 层不依赖 proto 校验代替授权或状态检查。
