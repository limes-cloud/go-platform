# shortlink 短链服务

`shortlink` 管理两类公共链接。

- `redirect` 将短码以 `302` 跳转到 `content` 中的 HTTP/HTTPS URL。
- `html` 将 `content` 作为 HTML 文档或片段返回。

公共解析使用 Redis read-through 缓存，MySQL 为事实源。

## 本地运行

```bash
cp -R conf conf.local
go run main.go -conf conf.local/
```

本地数据库建表：

```bash
mysql -uroot -p < deploy/schema.sql
```

## 构建与测试

```bash
make proto
make test
make build
```

## 路由

| 方法 | 路由 | 说明 |
|---|---|---|
| GET | `/shortlink/open/{code}` | 公共短链入口 |
| HEAD | `/shortlink/open/{code}` | 公共短链探测 |
| GET | `/healthz` | 健康检查 |
| GET | `/shortlink/admin/links` | 后台分页列表 |
| GET | `/shortlink/admin/link` | 后台详情 |
| POST | `/shortlink/admin/link` | 后台创建 |
| PUT | `/shortlink/admin/link` | 后台更新 |
| DELETE | `/shortlink/admin/link` | 后台删除 |
| GET | `/shortlink/admin/analytics/overview` | 全局访问统计 |
| GET | `/shortlink/admin/analytics/link` | 单链访问统计 |

公共域名由网关把 `/{code}` 重写到 `/shortlink/open/{code}`。

生产 Nginx 使用 `deploy/nginx.dzurl.com.conf`，把 `dzurl.com` 全路径转发到 Gateway `7200`。

## 应用隔离

- 短链和访问记录都保存 `app` 字段。
- 普通应用始终使用请求头 `X-App-Key` 作为数据域，传入其他 `app` 不会越权。
- `manager` 可以通过请求参数 `app` 管理指定应用的短链和访问统计。
- 未传 `app` 时，`manager` 默认查看自己的数据。
- 短码仍全局唯一，公共解析不依赖 `app`。

## Redis 缓存

- 键格式为 `shortlink:open:{code}`。
- 缓存命中时直接返回。
- 未命中时查询 MySQL，并通过 `SET NX EX` 回填。
- 更新或删除时先失效缓存，提交后写回启用记录或再次删除。
- Redis 故障时回源 MySQL，公共访问保持可用。

## 访问统计

- 公共 GET 访问先写入容量 4096 的非阻塞队列。
- 单个后台协程按 200 条或每秒批量写入 MySQL `linkvisit` 表。
- 浏览器、浏览器版本、操作系统、系统版本、设备类型和设备型号独立保存。
- 全局统计包含访问量、独立 IP、活跃短链、每日趋势、热门短链及设备分布。
- 单链统计提供该短链自己的访问汇总、每日趋势和设备分布。

## 导入旧短链

```bash
SHORTLINK_DSN='shortlink:password@tcp(127.0.0.1:3306)/shortlink?parseTime=true&charset=utf8mb4' \
go run ./deploy/import_links_json \
  -file /Users/fangweiye/software/psou/server/shortlink/links.json
```

工具按 `code` 幂等导入。目标 URL 冲突和非法条目会写入 JSON 报告，并以非零状态退出。
