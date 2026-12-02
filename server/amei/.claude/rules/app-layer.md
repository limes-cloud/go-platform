# App 层规则

app 层只负责协议转换和 service 调用。

## Handler

- 每个 handler 嵌入 proto 生成的 `UnimplementedXxxServer`。
- handler 字段保持私有。
- 一个文件对应一个 proto service。
- 通过 `init() + register()` 注册 HTTP 和 gRPC。

## 请求流程

1. 使用 `core.MustContext(c)`。
2. 从 `ctx.AppKey()` 获取租户。
3. proto 请求转换为 types/entity。
4. 调用 service。
5. entity/types 转换为 proto 响应。

## 请求转换

- optional 字段保持指针语义。
- 枚举和敏感字段必须显式映射。
- Token、Cookie、seed token 和 ticket 不进入响应。
- 空列表使用 `make([]*api.Item, 0, len(list))`。

## 错误

- service 返回的 PB 错误原样透传。
- app 层不把原始数据库、Redis 或平台错误直接返回。
- 协议转换失败返回 PB 错误。
- 日志不得打印完整请求体、Token、Cookie、二维码 ticket 或 seed token。

## 禁止事项

1. handler 内不查库。
2. handler 内不访问 Redis。
3. handler 内不调用外部平台。
4. handler 内不写状态机和幂等逻辑。
5. 不手改 proto 生成代码。
