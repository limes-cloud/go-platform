# Agent 开发规则

本文件与 `AGENTS.md`、`CLAUDE.md` 同步生效。

## 开始工作

1. 阅读 `CLAUDE.md`。
2. 阅读 `.claude/rules/` 下与任务相关的规则。
3. 检查当前代码，不假设历史规则示例仍适用于 AMEI。

## 必须遵守

- app 只做协议转换和 service 调用。
- domain 不 import infra。
- repository 可以返回原生错误。
- service 和 app 对外返回 PB 错误。
- 渠道能力契约放 `domain/repository`。
- 平台名称、Logo 和授权方式放代码内置平台目录。
- Tieba 完整实现放 `internal/infra/descriptor/tieba`。
- 多租户数据必须带 `app`。
- 表结构通过 `deploy/migrations/` 管理。
- 不启用 AutoMigrate。
- 不恢复可编辑的平台表。
- 不手改 PB 生成代码。

## 账号

- `account.platform` 表示所属鉴权平台。
- 最终凭证统一保存到 `account.token`。
- 百度可保存 Cookie 字符串，微信公众号保存包含 `appId` 和 `appSecret` 的 JSON。
- 定时探测必须覆盖平台目录中已暴露的平台。

## 注释

- 所有公开类型和公开方法必须有中文注释。
- entity 和配置结构体字段必须有行尾中文注释。
- 注释描述行为和约束。
- 不添加无意义 TODO。

## 错误

- 使用 `api/errors` 的 `ErrorXxx`。
- 使用 `IsXxx` 判断错误。
- 动态消息使用格式参数。
- 不向客户端泄露平台原始 errno、Cookie、Token 和完整响应。

## 发布安全

- 幂等声明先于外部平台调用。
- 同账号复用 Client。
- 同账号发布串行。
- 媒体 URL 限制公网 HTTPS。
- 校验重定向。
- 每一片上传响应都检查错误。

## 验证

```bash
go test ./...
go test -race ./...
go vet ./...
cd api && go test ./...
```
