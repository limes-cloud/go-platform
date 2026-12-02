# 代码风格规则

## 函数参数

- `ctx` 不计入参数数量，并且永远是第一个参数。
- 除 `ctx` 外超过 3 个参数时收敛为结构体。
- 跨层输入输出放 `internal/types/`。
- entity 只放持久化实体。
- repository 接口放 `domain/repository/`。

## 命名

| 类型 | 规范 |
|---|---|
| 文件名 | 小写下划线，例如 `account_qr.go` |
| 包名 | 与目录名一致 |
| 类型、接口、公开方法 | 大驼峰 |
| 私有方法 | 小驼峰 |
| 常量 | 大驼峰 |
| 错误构造 | PB 生成的 `ErrorXxx` |
| 错误判断 | PB 生成的 `IsXxx` |

手写代码中的缩写使用大写，例如 `ID`、`URL`、`QR`、`HTTP`。proto 生成代码和外部协议字段按生成结果或上游字段名使用。

## 指针与零值

- 区分“未传”“NULL”或合法零值的字段使用指针。
- 必填且永不为零值的字段使用值类型。
- proto optional 字段映射到 types/entity 时保持指针语义。
- 列表过滤条件使用指针。

## 错误

1. repository 返回原生错误或已分类基础错误。
2. service 将底层错误转换为 `api/errors` 中的 PB 错误。
3. app 原样透传 service 返回的 PB 错误。
4. 对外不暴露 SQL、平台 errno、Token、Cookie、ticket、seed token。
5. 动态 PB 错误消息使用格式参数，例如 `ErrorInvalidArgument("%s", message)`。

```go
item, err := s.repo.Get(ctx, app, id)
if errors.Is(err, gorm.ErrRecordNotFound) {
    return nil, apierrors.ErrorNotFound("account")
}
if err != nil {
    return nil, dbError(err)
}
return item, nil
```

## 构造函数

- 使用 `NewXxx()` 手动依赖注入。
- service 注入 repository 接口。
- app 负责组装 service 和 infra 实现。
- 不在业务函数中临时创建 DB、Redis 或 HTTP Client。

```go
func NewAccount(
    repo repository.Account,
    platforms repository.Platform,
    qr *AccountQR,
    probe repository.AccountProbe,
) *Account {
    return &Account{repo: repo, platforms: platforms, qr: qr, probe: probe}
}
```

## 日志

- 使用 `ctx.Logger()`。
- 使用 `Warnw`、`Infow`、`Errorw`。
- 固定键包括 `msg`、`err`、`id`、`platform`、`route`。
- `msg` 使用稳定英文描述。
- 不打印完整请求体、Token、Cookie、二维码 ticket、seed token。
- 循环中的同类错误应聚合。

## 注释

- 所有公开类型、公开方法必须有中文注释。
- 私有方法在职责不直观时补中文注释。
- entity 和配置结构体的每个字段必须有行尾中文注释。
- 注释说明“做什么”和必要约束，不复述代码。
- 不添加无意义 TODO。
- 未实现能力明确写清边界和后续入口。
- 生成文件不手工添加注释。

## 上下文

- app 入口使用 `core.MustContext(c)`。
- service 接收 `core.Context`。
- 异步或脱离请求取消的场景使用 `ctx.Clone()`。
- 事务使用 `ctx.Transaction(func(ctx core.Context) error { ... })`。

## 敏感数据

- `types.Account.Credential` 使用 `json:"-"`。
- proto 不定义 Token、Cookie、seed token 响应字段。
- 创建和更新请求可以接收凭证，日志必须完全脱敏。
- 二维码 ticket 只返回一次。
- 平台原始错误只进入内部记录，不进入公开消息。

## 并发

- 注册表访问必须并发安全。
- 同一账号的发布必须串行。
- 跨实例互斥使用 `ctx.Lock()`。
- 获取锁后重新读取共享状态。
- 一次性凭证使用 Redis `GETDEL`。
- 幂等声明必须在调用外部平台前创建。
- 进程内 Client 缓存必须以账号和凭证指纹区分。

## HTTP 安全

- 外部请求必须设置超时。
- 用户提供的媒体 URL 必须使用 HTTPS。
- 禁止私网、回环、链路本地、保留地址和 NAT64 地址。
- 重定向必须重新校验目标。
- 下载媒体时禁止代理绕过。
- 平台 Cookie 只发送给允许的平台域名。

## 测试

- 修改代码后至少运行：

```bash
go test ./...
go test -race ./...
go vet ./...
```

- API 子模块单独运行 `cd api && go test ./...`。
- 用户明确要求、仓库已有约束，或本次回归需要时增加测试。
- 不顺手重写无关测试。

## 格式

- 提交前运行 `gofmt`。
- import 分组为标准库、第三方、项目内部包。
- 不在生成文件中手工修改。
