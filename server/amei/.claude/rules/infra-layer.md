# Infra 层规则

## `dbs/`

- 使用 `ctx.DB()`。
- 所有租户数据查询必须包含 `app = ?`。
- 方法签名与 `domain/repository/` 一致。
- 文件末尾添加接口断言。
- 记录不存在返回 `gorm.ErrRecordNotFound`。
- 不启用 `AutoMigrate`。
- 表结构只通过 `deploy/migrations/` 变更。

## `descriptor/<platform>/`

平台 descriptor 是完整渠道实现，包含：

- 渠道能力声明；
- HTTP Client；
- 协议签名；
- 媒体上传；
- 发布流程；
- Adapter；
- 平台错误分类；
- 安全限制和测试。

规则：

- 不记录 Cookie、Token、seed token 和完整请求体。
- 外部请求必须设置超时。
- 用户提供的媒体 URL 必须阻止私网、回环、链路本地和保留地址。
- 重定向目标必须重新校验。
- 同一账号复用 Client。
- 同一账号的发布必须串行，并配置最小发布间隔。
- 分片上传必须逐片检查平台错误。
- 平台成功响应不代表内容已经通过审核。

## `distribution/`

- 只放注册表或运行时组装。
- 对外接口定义在 domain/repository。
- 注册、解析必须并发安全。

## `cache/`

- Redis key 必须带 `amei:{app}:` 前缀。
- 保存短期会话、ticket 和轮询锁。
- 不缓存敏感响应正文。

## 错误

- infra 返回原生错误或已分类 ChannelError。
- infra 不构造 PB 错误。
- service 统一把 infra 错误转换为 PB 错误。

## 禁止事项

1. dbs 不 import app 或 service。
2. infra 不定义对外业务接口。
3. 不使用 AutoMigrate。
4. 不把状态机和额度策略下沉到 SQL。
5. 不用 Raw 拼接用户输入。
