# Types DTO 规则

## 基本约束

- `internal/types` 只放跨层数据和错误分类。
- 不使用 GORM tag。
- 不依赖 entity。
- 不写业务编排。
- optional 字段使用指针。
- 需要 JSON 输出时使用小驼峰 tag。
- 所有公开 DTO 类型必须有中文注释。

## 账号 DTO

- 请求中可携带 Token 和 QRTicket。
- 响应只返回 `hasToken`，不返回 Token。
- 扫码会话和 ticket 属于内部短期结构。
- seed token 和完整 Cookie 不进入公开响应。

## 分发 DTO

- `Credential` 使用 `json:"-"`。
- `PlatformCode` 表示鉴权平台，`ChannelCode` 表示具体发布渠道。
- 内容类型、媒体角色、发布状态和审核状态使用明确枚举。
- `PublishRequest` 的 `IdempotencyKey` 在 service 中执行。
- 幂等请求必须提供稳定的 `Account.Ref`。
- `PublishResult` 保存平台作品 ID、URL、审核状态和人工动作。

## 错误分类

- `ChannelError` 属于基础设施分类错误。
- `ChannelError.Error()` 不输出平台原始错误码。
- PB 错误只在 service/app 对外边界构造。
- 可重试间隔和人工动作通过 PB metadata 传递。

## 转换

- app 层负责 proto 与 types/entity 转换。
- 不写 `ToProto()` 或 `FromEntity()` 跨层方法。
- 敏感字段必须显式过滤。
