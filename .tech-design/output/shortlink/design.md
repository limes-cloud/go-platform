# shortlink 短链服务技术方案

> 状态：待确认，尚未进入业务开发
> 生成日期：2026-11-29
> 需求来源：本次会话
> 现状来源：`go-platform` 同级服务、规则和旧短链实现

## 1. 结论

在 `server/shortlink` 新建一个独立 Kratos 服务，交付后台 CRUD API 和公共访问入口。公共解析使用 Redis read-through 缓存，MySQL 作为事实源。后台维护两类记录。

1. `redirect` 类型保存目标 URL，公共访问返回 `302`。
2. `html` 类型保存 HTML 文档或片段，公共访问返回 `text/html`。

建议首版保持后端 API 形态，管理页面后续在 `web/admin-web` 接入同一组接口。

## 2. 现状核对

### 2.1 旧短链

旧实现位于 `/Users/fangweiye/software/psou/server/shortlink`。

| 能力 | 现状 |
|---|---|
| 数据源 | `links.json` 的 `code -> targetURL` 映射 |
| 热更新 | 按文件 mtime/size 重载 |
| 公共入口 | `https://dzurl.com/{code}` |
| 跳转 | `302 Found` |
| 校验 | code 匹配 `[A-Za-z0-9_-]{1,128}`，目标仅允许 HTTP/HTTPS |
| 管理能力 | 无 |
| HTML 能力 | 无 |
| 当前数据量 | 约 100 条映射 |
| 线上形态 | systemd 服务，监听 `127.0.0.1:8091` |

旧实现的核心语义集中在 `store.go` 的校验与热加载，以及 `main.go` 的 302、`no-store`、`Referrer-Policy` 处理。新服务可以保留这些对外语义，替换文件存储和进程内映射。

### 2.2 同级服务规则

方案采用 `psou` 当前较新的在线服务结构，并复用 `configure` 的 proto-first 和 Manager 接入方式。

| 维度 | 采用规则 | 参考 |
|---|---|---|
| 服务形态 | `api` 独立 module，根模块通过 `replace` 引用 | `server/psou/.claude/rules/proto-and-api.md` |
| 分层 | `app -> domain/service -> domain/repository`，`infra/dbs` 实现接口 | `server/psou/.claude/rules/architecture.md` |
| API | proto-first，HTTP 固定路由，RPC 使用 Request/Reply | `server/psou/.claude/rules/proto-and-api.md` |
| 租户 | 后台 app 来自 `ctx.AppKey()` | `server/psou/.claude/rules/app-layer.md` |
| 数据 | `deploy/schema.sql` 为 DDL 唯一来源，关闭 `AutoMigrate` | `server/psou/.claude/rules/build-and-deploy.md` |
| 鉴权 | 复用 Manager JWT 解析和菜单权限 | `server/configure/main.go` |
| 构建 | Go 1.25、Kratos 2.9.2、kratosx 1.3.5、Docker 多阶段 | `server/psou` |
| 部署 | `deploy/platform/docker-compose.yaml` 的 host network 服务 | 平台部署配置 |

## 3. 方案权衡

| 方案 | 优势 | 劣势 |
|---|---|---|
| 新建独立 `shortlink` 服务 | 公共跳转、HTML、后台 CRUD 边界清楚，可独立扩缩容和故障隔离 | 新增一个平台服务和一组部署配置 |
| 放进 Manager 的 SEO 页面模块 | 可复用现有 HTML 存储和渲染 | Manager 已经承担用户、权限、SEO、应用管理等职责，短链公共流量会扩大核心服务故障面 |
| 仅使用 Gateway 的 redirect action | 无需新业务库 | 只能做配置式跳转，HTML 托管、后台 CRUD、目标类型管理都缺少统一领域模型 |
| 在旧服务继续扩展 | 迁移量最小 | 文件存储、无权限管理、无数据库事务，持续扩展成本高 |

采用独立服务。公共读取和后台管理处于同一代码库，部署时通过不同路由暴露。

## 4. 总体架构

```mermaid
flowchart LR
    Browser[浏览器] -->|GET /code| Nginx[Nginx 或平台 Gateway]
    Admin[admin-web] -->|/shortlink/admin/*| Gateway[平台 Gateway]
    Nginx -->|内部重写 /shortlink/open/code| Shortlink[shortlink 7208]
    Gateway -->|Manager auth| Shortlink
    Shortlink -->|优先读取 / 写入失效| Redis[(Redis cache)]
    Shortlink -->|缓存未命中或 Redis 故障| MySQL[(shortlink DB)]
    Shortlink -->|登录态解析与菜单注册| Manager[Manager 8202]
```

### 4.1 公共链接语义

规范地址保持旧习惯。

```text
https://{publicBaseURL}/{code}
```

服务内部注册：

```text
GET|HEAD /shortlink/open/{code}
GET      /healthz
```

公共域名层把单段路径 `/{code}` 重写到 `/shortlink/open/{code}`。这样服务内部仍有明确路由，公共 URL 仍然简短。

`kind` 决定响应方式。

```text
redirect -> 302 Found + Location
html     -> 200 OK + text/html; charset=utf-8
缺失/禁用 -> 404 Not Found
```

### 4.2 后台接口语义

```text
GET    /shortlink/admin/links
GET    /shortlink/admin/link
POST   /shortlink/admin/link
PUT    /shortlink/admin/link
DELETE /shortlink/admin/link
```

管理请求使用 Manager 登录态，app 从 `X-App-Key` 经 `ctx.AppKey()` 取得。列表、详情、更新和删除固定带 app 条件。

### 4.3 服务端口

| 服务 | HTTP | gRPC | 数据库 |
|---|---:|---:|---|
| shortlink | `7208` | `8208` | `shortlink` |

## 5. 目录与代码结构

```text
server/shortlink/
├── api/
│   ├── go.mod
│   ├── shortlink/
│   │   ├── proto/
│   │   │   ├── shortlink.proto
│   │   │   └── shortlink_service.proto
│   │   └── generated files
│   └── errors/
│       └── proto/errors.proto
├── conf/
│   └── conf.yaml
├── deploy/
│   ├── schema.sql
│   └── import_links_json.go
├── internal/
│   ├── app/
│   │   ├── link.go
│   │   ├── public.go
│   │   └── register.go
│   ├── core/
│   │   ├── app.go
│   │   ├── conf.go
│   │   └── context.go
│   ├── domain/
│   │   ├── entity/link.go
│   │   ├── repository/link.go
│   │   └── service/link.go
│   ├── infra/
│   │   ├── cache/link.go
│   │   └── dbs/link.go
│   ├── initiator/
│   │   └── menu/
│   ├── middleware/
│   │   └── auth.go
│   └── types/
│       └── link.go
├── Dockerfile
├── Makefile
├── README.md
├── go.mod
└── main.go
```

依赖方向固定为：

```text
app -> domain/service -> domain/repository
                           ^
infra/dbs -----------------+
```

## 6. 数据模型

所有短链共用 `shortlink` 表。目标 URL 和 HTML 统一保存在 `content` 字段，`kind` 决定如何解释和返回内容。

```sql
CREATE TABLE IF NOT EXISTS `shortlink` (
  `id`          int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `app`         varchar(64) NOT NULL COMMENT '后台归属应用',
  `code`        varchar(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT '全局唯一短码，大小写敏感',
  `kind`        varchar(16) NOT NULL COMMENT 'redirect 或 html',
  `title`       varchar(255) NOT NULL DEFAULT '' COMMENT '后台列表标题',
  `remark`      varchar(512) NOT NULL DEFAULT '' COMMENT '备注',
  `content`     mediumtext NOT NULL COMMENT 'kind=redirect 时为绝对URL，kind=html 时为HTML文档或片段',
  `status`      tinyint unsigned NOT NULL DEFAULT 1 COMMENT '0=禁用，1=启用',
  `created_at`  bigint NOT NULL DEFAULT 0 COMMENT '创建时间，Unix秒',
  `updated_at`  bigint NOT NULL DEFAULT 0 COMMENT '更新时间，Unix秒',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_shortlink_code` (`code`),
  KEY `idx_shortlink_app_kind_status_updated` (`app`, `kind`, `status`, `updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='短链与HTML托管';
```

### 6.1 字段约束

| kind | content 约束 | 公共行为 |
|---|---|---|
| `redirect` | 非空，`http/https` 绝对 URL，最大 2048 字节 | 302 跳转 |
| `html` | 非空，完整文档或片段，最大 1 MiB | 返回 HTML |

`code` 全局唯一。公共请求没有 app 上下文，全局唯一可避免同一个短码指向多个应用记录。`app` 保留为后台归属、审计和权限隔离字段。

`code` 和 `kind` 创建后不可修改。`content`、标题、备注和状态可以修改。

### 6.2 Content 大小

`redirect` 类型按 URL 长度限制在 2048 字节以内。`html` 类型限制为 `1 MiB`。保存时按原始字节计数，超限拒绝写入。

## 7. 短码与内容校验

### 7.1 短码

- 格式为 `[A-Za-z0-9_-]{1,64}`。
- 用户不填写时生成 8 位 Base62 短码。
- 使用 `crypto/rand`，不使用时间戳或自增 ID 的可预测映射。
- 自动生成发生唯一键冲突时最多重试 5 次。
- 保留值包括 `healthz`、`readyz`、`metrics`、`admin`、`api`、`shortlink`。

### 7.2 目标 URL

- 必须是绝对 `http` 或 `https` URL。
- 长度上限 2048 字节。
- 必须有 host。
- 拒绝 userinfo、控制字符和无法解析的 URL。
- 服务端不访问目标 URL，因此不引入出站 SSRF 面。
- Redirect 沿用旧实现，目标 Location 只使用保存的 `content`。

### 7.3 HTML

- 完整 HTML 文档直接保存到 `content`。
- HTML 片段直接保存到 `content`，公共响应时用最小文档外壳包装。
- 原内容不经过模板引擎计算，避免把 `{{...}}` 当成服务端模板。
- 标题为空时从 `<title>` 提取，无法提取时使用短码。
- HTML 由后台可信管理员维护，发布权限单独授权。
- 独立短链域名可以降低 HTML 脚本与后台站点共享 cookie 的风险。

## 8. 管理 API

### 8.1 列表

```http
GET /shortlink/admin/links?page=1&pageSize=20&kind=redirect&status=1&keyword=psou
```

| 参数 | 类型 | 必填 | 说明 |
|---|---|---:|---|
| `page` | uint32 | 是 | 页码，从 1 开始 |
| `pageSize` | uint32 | 是 | 每页数量，最大 200 |
| `kind` | string | 否 | `redirect` 或 `html` |
| `status` | uint32 | 否 | `0` 或 `1` |
| `keyword` | string | 否 | 匹配 code、title 或 remark |

响应包含 `total` 和 `list`。列表按 `updated_at DESC, id DESC` 排序。

### 8.2 详情

```http
GET /shortlink/admin/link?id=1
```

仅返回当前 app 的记录。

### 8.3 创建

```http
POST /shortlink/admin/link
Content-Type: application/json
```

```json
{
  "code": "psou2026",
  "kind": "redirect",
  "title": "PSou 分享链接",
  "remark": "运营分享",
  "content": "https://pan.baidu.com/s/example",
  "status": 1
}
```

HTML 示例：

```json
{
  "code": "landing2026",
  "kind": "html",
  "title": "活动落地页",
  "content": "<!doctype html><html><body>hello</body></html>",
  "status": 1
}
```

响应：

```json
{
  "id": 1,
  "code": "psou2026",
  "publicUrl": "https://dzurl.com/psou2026"
}
```

### 8.4 更新

```http
PUT /shortlink/admin/link
Content-Type: application/json
```

```json
{
  "id": 1,
  "title": "PSou 分享链接",
  "remark": "更新目标",
  "content": "https://pan.baidu.com/s/new-example",
  "status": 1
}
```

`code` 和 `kind` 从数据库当前记录读取。修改后下一次公共请求立即生效。

### 8.5 删除

```http
DELETE /shortlink/admin/link?id=1
```

后台记录按当前 app 条件删除。公共请求随即返回 404。

## 9. 公共接口

### 9.1 Redirect

请求：

```http
GET /shortlink/open/abc12345
```

响应：

```http
HTTP/1.1 302 Found
Location: https://pan.baidu.com/s/example
Cache-Control: no-store
Referrer-Policy: no-referrer
```

### 9.2 HTML

请求：

```http
GET /shortlink/open/html123
```

响应：

```http
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Cache-Control: no-store
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
```

### 9.3 错误

| 场景 | 状态 |
|---|---:|
| code 不存在 | 404 |
| code 已禁用 | 404 |
| 公共请求使用 GET/HEAD 之外的方法 | 405 |
| 数据库异常 | 500 |

## 10. 鉴权与权限

### 10.1 公共路径

`/shortlink/open/*` 和 `/healthz` 跳过 Manager JWT 解析。

### 10.2 后台路径

`/shortlink/admin/*` 要求有效 Manager 登录态。直接访问服务时，离线脚本可以使用平台现有签名机制。

### 10.3 菜单权限

服务启动时向 Manager 幂等注册菜单。

| 权限码 | 用途 |
|---|---|
| `shortlink:link:query` | 查询列表和详情 |
| `shortlink:link:add` | 新增短链 |
| `shortlink:link:update` | 修改内容和状态 |
| `shortlink:link:delete` | 删除短链 |

## 11. 失败与容量设计

### 11.1 并发创建

自动生成 code 的冲突由数据库唯一索引最终裁决。service 捕获重复键后重新生成，达到重试上限返回业务错误。

### 11.2 公共热路径

- 公共请求先读取 Redis 键 `shortlink:open:{code}`。
- 命中缓存后直接返回，跳过 MySQL。
- 未命中时按 `code` 唯一索引查询 MySQL。
- 启用记录用 `SET NX EX` 回填 Redis，避免慢读结果覆盖新写入。
- 未找到或禁用记录不回填缓存，避免短码扫描制造大量无效键。
- 缓存保存 `kind`、`content` 和 `updated_at`，单条 HTML content 上限 1 MiB。
- 服务不保存进程内业务状态，多实例共享同一份 Redis 缓存。

缓存 TTL 默认 10 分钟，通过 `business.cache.openTTL` 调整。

### 11.3 写入与失效

后台创建、更新和删除按以下顺序处理缓存。

1. 更新或删除前尝试 `DEL shortlink:open:{code}`。
2. 提交数据库事务。
3. 启用记录使用 `SET EX` 写回最新内容。
4. 禁用或删除记录再次 `DEL`。

读回填使用 `SET NX EX`。数据库旧值读取即使发生在更新期间，也无法覆盖写路径写入的新值。TTL 为缓存失联和极端竞态提供最终兜底。

### 11.4 Redis 故障

- Redis GET 失败时记录告警并查询 MySQL。
- Redis SET 失败时返回本次已查到的内容，下一个请求继续回源。
- 数据库写操作不因缓存失效失败而回滚。
- Redis 恢复后，公共读取会自然重新填充缓存。
- 监控记录 cache hit、cache miss、cache error 和回源耗时。

### 11.5 HTTP 缓存

公共响应继续使用 `Cache-Control: no-store`。浏览器和网关不缓存响应，缓存失效统一由服务管理 Redis。

## 12. 平台接入

### 12.1 Docker Compose

新增服务：

```yaml
platform-shortlink:
  image: ${PLATFORM_SHORTLINK_IMAGE:-registry.cn-qingdao.aliyuncs.com/limes-cloud/shortlink:v0.1.0}
  container_name: platform-shortlink
  depends_on:
    platform-manager:
      condition: service_healthy
  environment:
    PLATFORM_SHORTLINK_DB_NAME: ${PLATFORM_SHORTLINK_DB_NAME:-shortlink}
    PLATFORM_SHORTLINK_DB_USER: ${PLATFORM_SHORTLINK_DB_USER:-shortlink}
    PLATFORM_SHORTLINK_DB_PASSWORD: ${PLATFORM_SHORTLINK_DB_PASSWORD}
    PLATFORM_SHORTLINK_PUBLIC_BASE_URL: ${PLATFORM_SHORTLINK_PUBLIC_BASE_URL:-https://dzurl.com}
    PLATFORM_REDIS_ADDR: ${PLATFORM_REDIS_ADDR:-127.0.0.1:6379}
    PLATFORM_REDIS_PASSWORD: ${PLATFORM_REDIS_PASSWORD:-}
  volumes:
    - ./conf/shortlink.yaml:/app/conf/conf.yaml:ro
```

沿用平台现有 `network_mode: host`、日志轮转和健康检查。

Manager 应用种子增加 `keyword=shortlink` 的 `base` 应用。服务启动时按该 app 注册菜单与权限点。

### 12.2 Gateway

新增两类路由。

1. 公共域名 `dzurl.com` 的 GET/HEAD 单段路径，将 `/{code}` 内部重写为 `/shortlink/open/{code}`，上游指向 `127.0.0.1:7208`。
2. `/shortlink/admin/*` 转发至 `127.0.0.1:7208`，启用现有 `auth` 中间件。

公共路由仅匹配单段 code 路径，管理 API 使用独立前缀，两类流量边界清楚。

## 13. 旧数据迁移

旧 `links.json` 可以直接映射成 `redirect` 记录。

| 新字段 | 旧数据 |
|---|---|
| `app` | `shortlink` |
| `code` | JSON key |
| `kind` | `redirect` |
| `content` | JSON value |
| `title` | `code` |
| `status` | `1` |

导入工具按 `code` 幂等处理。相同目标视为成功，目标冲突和非法值写入报告，由人工处理。

## 14. 发布与回滚

### 14.1 发布顺序

1. 执行 `deploy/schema.sql`。
2. 在 Manager 增加 `shortlink` base 应用。
3. 部署 `platform-shortlink`，暂不切公共域名。
4. 导入旧 `links.json`。
5. 联调后台 CRUD。
6. 联调 redirect 和 HTML 公共响应。
7. 将 `dzurl.com` 灰度切到 7208。
8. 稳定观察后停止旧 8091 服务。

### 14.2 回滚

| 阶段 | 回滚动作 |
|---|---|
| 应用种子与建表 | 删除空表并停用 `shortlink` 应用 |
| 新服务部署 | 停止 `platform-shortlink` |
| 数据导入 | 旧 `links.json` 保持不变 |
| 域名切换 | `dzurl.com` 指回 `127.0.0.1:8091` |
| 旧服务停止 | 重新启动 `psou-shortlink.service` |

## 15. 实施步骤

### 步骤 1，协议与错误码

- 创建 `server/shortlink/api` 独立 module。
- 定义 Shortlink proto、管理路由、错误码。
- 生成 HTTP、gRPC、validate 和 OpenAPI。

Review 检查

- [ ] 路由与设计一致
- [ ] 每个请求字段有长度或枚举校验
- [ ] 生成代码无手改

### 步骤 2，数据库与领域基础

- 创建 `deploy/schema.sql`。
- 增加 entity、types、repository 接口和 GORM 实现。
- 增加 Redis LinkCache 接口和 infra 实现。
- 完成 core、conf、Redis、数据库连接和 Manager client 配置。

Review 检查

- [ ] `code` 唯一索引存在
- [ ] 后台查询全部带 app
- [ ] domain 未 import infra
- [ ] 缓存键与 JSON 序列化可稳定往返

### 步骤 3，后台 CRUD

- 完成 Link service。
- 完成 Link handler 和自注册。
- 增加鉴权 middleware、菜单注册和错误映射。
- 写路径接入缓存失效和启用记录写回。

Review 检查

- [ ] redirect 和 html 的类型约束正确
- [ ] 非法 URL、空 HTML、超大 HTML 被拒绝
- [ ] 更新与删除立即影响公共请求
- [ ] 缓存运行正常时，更新后的值写回 Redis

### 步骤 4，公共访问

- 注册 `/shortlink/open/{code}` 和 `/healthz`。
- 实现 Redis 优先、MySQL 回源和 `SET NX EX` 回填。
- 实现 redirect、HTML、HEAD、404、405 和响应头。
- 完成 HTML 片段包装。

Review 检查

- [ ] 302 的 Location 正确
- [ ] HTML Content-Type 正确
- [ ] 禁用和不存在均返回 404
- [ ] 同码重复请求命中 Redis
- [ ] Redis 异常时公共访问回源 MySQL

### 步骤 5，部署与迁移

- 增加 Dockerfile、Compose 服务、Manager 应用种子、Gateway 路由和部署 SQL。
- 增加旧 links.json 导入工具。
- 完成灰度切换和回滚演练。

Review 检查

- [ ] `healthz` 可访问
- [ ] 后台未登录被拒绝
- [ ] 旧短码抽样全部命中
- [ ] 回切 8091 后旧链接恢复

## 16. 验收标准

- [ ] 后台可以创建、查询、修改、删除 redirect 记录。
- [ ] 后台可以创建、查询、修改、删除 HTML 记录。
- [ ] 自动短码为 8 位 Base62，重复冲突自动重试。
- [ ] 自定义短码符合格式和保留字规则。
- [ ] 公共 redirect 返回 302、正确 Location 和 `no-store`。
- [ ] 公共 HTML 返回 200、`text/html` 和原始内容。
- [ ] 同一短码重复访问时命中 Redis，MySQL 查询次数不随重复请求增长。
- [ ] 更新、禁用、删除后缓存立即失效或写回新值。
- [ ] Redis 不可用时自动回源 MySQL。
- [ ] 禁用、删除和不存在的短码都返回 404。
- [ ] HEAD 返回与 GET 相同的状态和头部，不返回 body。
- [ ] 后台数据按 `X-App-Key` 隔离。
- [ ] 未登录访问后台接口被拒绝。
- [ ] 旧 `links.json` 可幂等导入并生成冲突报告。
- [ ] Compose、Gateway、数据库和回滚步骤完成演练。

## 17. 待确认项与推荐默认值

| 项目 | 推荐默认值 |
|---|---|
| 公共域名 | 继续使用 `https://dzurl.com/{code}` |
| 公共命名空间 | 全平台 code 唯一，app 仅用于后台归属 |
| HTML 格式 | 完整文档和片段都支持，单条上限 1 MiB |
| HTML 信任边界 | 仅可信管理员可发布，使用独立短链域名 |
| 公共 URL 内部实现 | Gateway 把 `/{code}` 重写到 `/shortlink/open/{code}` |
| 缓存 | Redis read-through，TTL 10 分钟，写后主动失效 |
| 管理页面 | 首版交付后端 API，管理页面后续接入 |
| 旧数据 | 导入现有 `links.json`，旧 8091 服务保留为回滚通道 |

确认以上默认值后，再进入服务代码和部署实现。
