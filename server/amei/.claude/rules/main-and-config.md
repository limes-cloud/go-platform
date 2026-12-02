# 启动与配置规则

## 启动

- `main.go` 使用 `core.InitApp()`。
- 通过 `app.Register` 注册 HTTP/gRPC。
- proto validate 错误日志使用 `ctx.Logger()`，对外返回 PB 参数错误。
- 后台任务在 `ctx.AfterStart` 注册，并在 `BeforeStop` 取消。

## 配置

- 本地配置位于 `conf/conf.yaml`。
- 数据库默认实例名为 `system`。
- Redis 默认实例名为 `cache`。
- 业务配置通过 `core.Context.Config()` 获取。
- 配置字段必须有行尾中文注释。
- 后台任务没有请求头，启动时必须从 `business.account.appKey` 写入上下文。
- 后台 worker 继续通过 `ctx.AppKey()` 获取租户，不使用空租户扫描全库。

## 数据库

- 不启用 AutoMigrate。
- 表结构通过 `deploy/migrations/` 下的有序 migration 管理。
- 生产执行 migration 前必须确认数据库和租户范围。
- 分布式幂等记录使用 `distribution_attempt`。

## 后台任务

- 使用跨实例 leader lock，避免多节点重复执行。
- 单条账号探测失败不能覆盖原有效状态。
- 持久化失败必须计入统计并返回错误。
- 日志包含稳定字段 `msg`、`err`、`scanned`、`valid`、`invalid`、`failed`、`persistFailed`。
