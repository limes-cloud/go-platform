# AMEI 开发约定

## 项目简介

AMEI 是多渠道内容分发服务，当前包含平台、账号、内容基础数据层，以及 Tieba 文字和多图片发帖能力。

分发能力的长期目标是复用统一协议适配多个论坛、开发者社区和内容平台。当前 Tieba 不支持视频。

## 技术栈

| 维度 | 选型 |
|---|---|
| 语言 | Go 1.24.6 |
| 微服务 | go-kratos/kratos v2.9.2 |
| 框架封装 | kratosx v1.3.5 |
| 数据库 | MySQL + GORM |
| 缓存 | Redis |
| 协议 | protobuf + PB 生成错误 |

## 规则入口

开发前必须阅读：

- [architecture.md](.claude/rules/architecture.md)
- [app-layer.md](.claude/rules/app-layer.md)
- [domain-layer.md](.claude/rules/domain-layer.md)
- [infra-layer.md](.claude/rules/infra-layer.md)
- [types-dto.md](.claude/rules/types-dto.md)
- [code-style.md](.claude/rules/code-style.md)
- [proto-and-api.md](.claude/rules/proto-and-api.md)
- [main-and-config.md](.claude/rules/main-and-config.md)
- [build-and-deploy.md](.claude/rules/build-and-deploy.md)

## 架构

```text
app -> domain/service -> domain/repository
                           ^
infra ---------------------┘
```

- app 负责 proto 转换和 service 调用。
- domain 不依赖 infra 或 app。
- repository 可以返回原生错误。
- service 对外只返回 PB 错误。
- dbs 使用 GORM 实现仓储。
- `infra/descriptor/platforms` 保存代码内置的平台名称、Logo 和授权方式。
- `infra/descriptor/<channel>` 保存完整的渠道能力与发布实现。

## 渠道目录

Tieba 完整实现位于：

```text
internal/infra/descriptor/tieba/
```

该目录同时包含能力声明、HTTP Client、协议、图片上传、Adapter 和安全限制。

`repository.Descriptor` 是渠道能力契约，按项目约定保留在 `domain/repository/`。

平台表示鉴权体系，例如百度。渠道表示平台下的发布入口，例如百度贴吧、百度知道。

平台列表由代码内置 PlatformCatalog 提供，不支持手工增删平台，也不使用数据库平台表。已注册 descriptor 按 `PlatformCode` 聚合到对应平台下。新增平台时同时声明 Logo、授权方式和平台探测能力；新增渠道时必须实现并注册到 `ChannelResolver`。

当前平台与授权方式：

- 百度：扫码授权或 Cookie 凭证。
- 微信公众号：AppID + AppSecret。

`account.token` 是唯一的凭证载荷。百度 Cookie 以原始字符串保存，微信公众号凭证以 JSON 保存。

## 数据

- 表结构通过 `deploy/migrations/` 管理。
- 不启用 AutoMigrate。
- 数据按 `ctx.AppKey()` 隔离。
- 查询、更新和删除必须带 `app` 条件。
- Redis key 使用 `amei:{app}:` 前缀。
- 分发幂等记录使用 `distribution_attempt`。
- 历史 `platform` 表通过 migration 删除。

## 发布

- 带 `idempotencyKey` 的请求必须在平台调用前创建幂等声明。
- 相同键和相同请求返回已保存结果或错误。
- 相同键但请求内容不同返回冲突。
- 平台原始错误只记录在内部，不直接返回客户端。
- 同一账号复用 Client。
- 同一账号发布串行执行。
- 默认相邻发布间隔为 2 秒。
- 图片 URL 只允许公网 HTTPS 地址。
- 分片上传必须逐片检查平台错误。

## 错误

- `api/errors` 是错误码唯一来源。
- 所有对外错误使用 PB 生成的 `ErrorXxx`。
- 错误判断使用 PB 生成的 `IsXxx`。
- 不新增手工错误兼容层。
- 动态消息必须传格式参数，防止 `%` 被错误解释。
- PB 生成文件不手改。

## 注释

- 所有公开类型和公开方法必须有中文注释。
- 私有方法在职责不直观时添加中文注释。
- entity 和配置结构体的每个字段必须有行尾中文注释。
- 注释说明行为与约束，不复述代码。
- 不添加无意义 TODO。
- 未完成能力要写清边界和后续入口。

## 代码风格

- `ctx` 永远是第一个参数。
- 除 `ctx` 外超过 3 个参数时收敛为结构体。
- optional 字段保持指针。
- 使用 `NewXxx()` 手动依赖注入。
- 不在业务函数中临时创建 DB、Redis 或 HTTP Client。
- 使用 `gofmt`。

## 安全

- 不打印完整请求体、Token、Cookie、二维码 ticket 或 seed token。
- 不在响应中返回 Token。
- 不向非百度域名发送百度 Cookie。
- 媒体下载禁止私网、回环、链路本地和保留地址。
- 重定向必须重新校验目标。

## 验证

```bash
go test ./...
go test -race ./...
go vet ./...
cd api && go test ./...
```

## 当前限制

- Tieba 不支持视频。
- Distribution 批次和审核轮询表尚未实现。
- `distribution_attempt` migration 需要在实际数据库执行。

## 优先级

用户当前明确要求优先于示例代码和历史规则文本。规则与用户要求冲突时，先记录冲突，再按用户当前目标执行。
