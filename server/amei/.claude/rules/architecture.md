# 架构分层规则

AMEI 是多渠道内容分发服务，采用 DDD 分层和 kratosx 封装的 GORM。

## 分层职责

### `api/`

- 独立 Go module，模块路径为 `github.com/limes-cloud/amei/api`。
- 每个领域一个目录，例如 `api/account/`、`api/content/`、`api/platform/`、`api/errors/`。
- `proto/` 保存协议源文件，生成代码与 proto 放在同一模块。
- 生成代码不手改。

### `internal/app/`

- 实现 proto 生成的 HTTP/gRPC server。
- 负责上下文获取、proto 与 types/entity 的转换、service 调用。
- 不查库、不访问 Redis、不直接调用外部平台。

### `internal/core/`

- 启动、配置、上下文和公共运行能力。
- `MustContext()` 是 app 层进入业务上下文的统一入口。

### `internal/types/`

- 跨层请求 DTO、结果结构、枚举和已分类基础设施错误。
- 不依赖 entity，不使用 GORM tag。
- 不写业务编排和跨层转换方法。

### `internal/domain/entity/`

- 数据库实体和值对象。
- 只包含字段和无 I/O 的简单方法。
- 所有字段必须有行尾中文注释。

### `internal/domain/repository/`

- 仓储接口和外部能力接口。
- 当前按用户明确要求保留 `Descriptor` 能力声明结构。
- 其他纯命令和 DTO 放 `internal/types/`。

### `internal/domain/service/`

- 业务编排、状态判断、幂等控制、外部错误到 PB 错误的转换。
- 接收 `core.Context` 作为第一个参数。
- 不直接使用 GORM、Redis 或 HTTP Client。

### `internal/infra/`

- `dbs/` 实现仓储接口。
- `descriptor/platforms/` 保存代码内置的平台名称、Logo 和授权方式。
- `descriptor/<channel>/` 保存渠道完整实现，包括能力描述、协议、HTTP Client 和 Adapter。
- `distribution/` 保存渠道注册表等通用运行时组装。
- `cache/` 实现短期状态。
- `probe/` 实现账号登录态探测。

## 依赖方向

```text
app -> domain/service -> domain/repository
                           ^
infra ---------------------┘
```

严格约束：

1. `domain` 不 import `infra` 或 `app`。
2. `infra` 可以 import `domain/entity`、`domain/repository`、`core` 和 `types`。
3. `types` 不依赖 `entity`。
4. repository 接口定义在 `domain/repository/`，infra 只提供实现。
5. PB 错误构造由 service 或 app 对外返回，infra 只返回原生错误或已分类基础错误。

## 渠道模型

- 平台表示鉴权体系，例如 `baidu`。
- 渠道表示平台下的发布入口，例如 `tieba`。
- 一个平台可以聚合多个渠道，例如百度贴吧、百度知道。
- 渠道代码位于 `internal/infra/descriptor/<channel>/`。
- 每个渠道同时声明所属平台、能力和发布流程。
- `repository.Descriptor` 是渠道能力契约。
- 平台元数据来自代码内置 `repository.PlatformCatalog`，不使用数据库平台表。
- 当前百度支持扫码授权和 Cookie，微信公众号支持 AppID + AppSecret。
- 当前 Tieba 支持文字和图片帖子，不支持视频。

## 多租户

- 业务数据按 `app` 隔离。
- `app` 只从 `ctx.AppKey()` 获取。
- 数据查询、更新和删除必须带 `app` 条件。
- Redis key 使用 `amei:{app}:` 前缀。

## 目录

```text
amei/
├── api/
├── conf/
├── deploy/migrations/
├── internal/
│   ├── app/
│   ├── core/
│   ├── domain/
│   │   ├── entity/
│   │   ├── repository/
│   │   └── service/
│   ├── infra/
│   │   ├── cache/
│   │   ├── dbs/
│   │   ├── descriptor/
│   │   ├── distribution/
│   │   └── probe/
│   ├── middleware/
│   └── types/
├── tools/
├── go.mod
└── main.go
```
