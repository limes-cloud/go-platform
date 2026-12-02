# Domain 层规则

## `entity/`

- 实体只包含字段和无 I/O 方法。
- 数据库字段使用 `gorm` tag。
- 所有字段必须有行尾中文注释。
- 可空列和合法零值字段使用指针。
- 实体不依赖 repository、service 或 infra。

## `repository/`

- 方法第一个参数使用 `core.Context`。
- 租户隔离方法显式接收 `app string`。
- 仓储记录不存在时返回原生 `gorm.ErrRecordNotFound`。
- repository 可以返回原生错误，由 service 转换 PB 错误。
- 分页列表返回 `([]*entity.Xxx, uint64, error)`。
- 当前 `Descriptor` 结构按项目约定保留在 repository。
- `Descriptor` 返回给调用方前必须深拷贝 map 和 slice。

## `service/`

- 使用 `NewXxx()` 手动注入 repository。
- 不直接构造 GORM、Redis 或 HTTP Client。
- 所有对外错误必须使用 `api/errors` 的 PB 生成函数。
- 不向客户端暴露 SQL、平台 errno、Cookie、Token 和完整上游响应。

### 账号

- 账号状态使用 `-1`、`0`、`1`。
- 临时探测错误保留原状态，只更新原因和检查时间。
- 明确失效才写 `-1`。
- 平台账号和账号渠道读写必须带 `app`。

### 扫码

- 会话状态为 `pending`、`scanned`、`confirmed`、`expired`、`failed`。
- ticket 一次性消费。
- 轮询使用会话级锁。
- 状态写回失败返回 PB 内部错误。
- 清理类写回失败记录日志，不覆盖已经完成的一次性消费结果。

### 分发

- `Publish` 先解析渠道并检查内容类型能力。
- 带 `idempotencyKey` 时必须在调用平台前创建幂等声明。
- 相同键和相同请求返回已存结果或已存错误。
- 相同键但请求哈希不同返回冲突。
- `publishing` 状态不能被自动重发。
- 成功结果、错误码、重试间隔和人工动作都要持久化。
- 平台原始错误文本进入内部记录，不直接返回客户端。

## 错误映射

- `invalid` 和 `unsupported` 映射 PB `InvalidArgument`。
- 认证失效映射 PB `Unauthorized`。
- 账号受限映射 PB `Forbidden`。
- 平台限流映射 PB `TooManyRequests`。
- 临时错误映射 PB `ServiceUnavailable`。
- 未知错误映射 PB `InternalError`。
- 重试间隔和人工动作写入错误 metadata。
