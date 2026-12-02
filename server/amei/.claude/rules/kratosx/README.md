# Kratosx 框架使用手册

> 源码路径：`GolandProjects/go-platform/framework/kratosx`
> 模块：`github.com/limes-cloud/kratosx`
> amei 使用版本：kratosx `v1.3.5`、kratos `v2.9.2`、Go `1.24.6`

## 框架简介

kratosx 是基于 go-kratos/kratos 的增强框架，提供：

- 应用初始化与配置热更新
- Context 封装（DB、Redis、Logger、Pool、Transaction 等）
- 中间件链（AppKey、Validator、Recovery、Timeout、Tracing 等）
- GORM 多实例与事务传播
- proto-first 代码生成与 errorsx 错误函数
- 服务注册、HTTP 客户端、分布式锁、Prometheus 等基础能力

---

## 文档索引

### 核心模块

| 文档 | 说明 |
|---|---|
| [01-core.md](01-core.md) | App 初始化、Context 接口、Option |
| [02-config.md](02-config.md) | 配置加载、热更新、配置结构 |
| [03-middleware.md](03-middleware.md) | 中间件链与执行顺序 |

### 数据层

| 文档 | 说明 |
|---|---|
| [04-database.md](04-database.md) | GORM 封装、多实例、事务传播 |
| [05-redis.md](05-redis.md) | Redis 多实例管理 |

### 基础服务

| 文档 | 说明 |
|---|---|
| [06-logger.md](06-logger.md) | zap 结构化日志 |
| [07-jwt.md](07-jwt.md) | JWT 认证 |
| [08-pool.md](08-pool.md) | 协程池与 WaitRunner |
| [09-request.md](09-request.md) | HTTP 客户端 |
| [10-client.md](10-client.md) | gRPC 客户端 |
| [11-email.md](11-email.md) | 邮件服务 |
| [12-captcha.md](12-captcha.md) | 验证码 |
| [13-signature.md](13-signature.md) | API 签名 |
| [14-lock.md](14-lock.md) | 分布式锁 |
| [15-env.md](15-env.md) | 环境变量 |
| [16-loader.md](16-loader.md) | 文件加载器 |
| [17-prometheus.md](17-prometheus.md) | Prometheus 指标 |
| [18-tasker.md](18-tasker.md) | 生命周期回调 |
| [19-registry.md](19-registry.md) | 服务注册与发现 |

### 工具包

| 文档 | 说明 |
|---|---|
| [20-pkg.md](20-pkg.md) | value/Transform、crypto、tree |
| [21-model.md](21-model.md) | 分页与模型钩子 |
| [22-server.md](22-server.md) | CORS、响应格式化、静态文件 |
| [23-cmd.md](23-cmd.md) | kratosx CLI 与 Proto 插件 |
| [24-pprof.md](24-pprof.md) | Pprof |
| [25-ip.md](25-ip.md) | 客户端真实 IP |

---

## amei 快速上手

### main.go

```go
func main() {
    srv := core.InitApp(
        kratosx.WithRegistrarServer(app.Register),
        kratosx.WithMiddleware(middleware.Middleware()...),
    )
    if err := srv.App().Run(); err != nil {
        log.Fatal(err)
    }
}
```

### Handler

```go
type Account struct {
    account.UnimplementedAccountServer
    srv *service.Account
    qr  *service.AccountQR
}

func NewAccount() *Account {
    baidu := probe.NewBaidu()
    qr := service.NewAccountQR(baidu, cache.NewAccountQR(), baidu)
    return &Account{
        srv: service.NewAccount(dbs.NewAccount(), dbs.NewPlatform(), qr, baidu),
        qr:  qr,
    }
}

func init() {
    register(func(hs *http.Server, gs *grpc.Server) {
        srv := NewAccount()
        account.RegisterAccountHTTPServer(hs, srv)
        account.RegisterAccountServer(gs, srv)
    })
}

func (h *Account) GetAccount(c context.Context, req *account.GetAccountRequest) (*account.GetAccountReply, error) {
    ctx := core.MustContext(c)
    data, err := h.srv.GetAccount(ctx, ctx.AppKey(), req.AccountId)
    if err != nil {
        return nil, err
    }
    return &account.GetAccountReply{Account: accountItem(data)}, nil
}
```

### 上下文约定

- `core.MustContext(c)` 将 kratos 请求上下文转为业务上下文。
- `ctx.AppKey()` 是唯一租户来源。
- `ctx.DB()` 获取默认 MySQL 实例。
- `ctx.Redis()` 获取默认 Redis 实例。
- `ctx.Logger()` 输出结构化日志。
- `ctx.Transaction()` 执行带事务传播的业务闭包。
- `ctx.Lock()` 获取带自动续期能力的分布式锁。

---

## 与本项目的适配说明

amei 使用 kratosx 默认数据层，数据库为 MySQL：

| kratosx 能力 | amei 使用方式 |
|---|---|
| `ctx.DB()` | 直接使用 GORM，`database.drive=mysql` |
| `model.BaseModel` | entity 嵌入主键与时间字段 |
| `model/page` | 列表 DTO 嵌入 `page.Search` |
| `AppKey()` | 从 `X-App-Key` 获取租户并写入上下文 |
| `Validator(nil)` | 执行 proto validate 规则 |
| `ctx.DB().Transaction` | 通过 `core.Context.Transaction()` 包装 |

当前实际使用：

- Context：DB、Redis、Logger、Transaction、Config、Clone、Lock
- 中间件：`AppKey()`、`Validator(nil)`
- Config：远程配置中心或本地 `conf/`，`business` 热更新
- Proto：`kratosx proto client`
- Redis：扫码会话、ticket、实体锁与轮询锁

当前不使用：

- JWT：管理端由网关鉴权，服务内不接 JWT
- gRPC 下游客户端：当前没有内部 RPC 依赖
- `Tasker`：本仓库没有离线任务或周期调度
- `AutoMigrate`：表结构由 `deploy/migrations/` 管理

框架文档描述的是通用能力；是否启用以 `main.go`、`conf/conf.yaml` 和当前代码为准。
