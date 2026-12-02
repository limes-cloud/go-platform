# 服务启动反射并全量注册 API 快照技术方案

> 状态：推荐方案，待确认版本冲突与回滚策略  
> 生成日期：2026-11-30  
> 核心思路：每个服务启动时反射自身真实注册的 API，生成完整快照并全量注册到 Manager

## 1. 结论

这个方案可行，也是当前最合适的平衡点。

服务最清楚自己注册了哪些 gRPC service 和 HTTP API。服务启动时可以在本进程内完成以下动作。

1. 枚举实际注册到 gRPC Server 的 service。
2. 通过 protobuf registry 找到对应 descriptor。
3. 从 `google.api.http` 读取 HTTP method 和 path。
4. 从输入、输出 message descriptor 生成请求和响应 schema。
5. 从 `validate.rules` 补充必填、长度、范围和数组数量。
6. 将完整快照一次性注册到 Manager。

这样不需要手写接口清单，不需要 Manager 内嵌所有业务 descriptor，也不需要 Manager 查询时访问业务服务。

该方案仍然属于启动时动态注册，但每次提交的是模块完整快照。Manager 用事务全量替换，因此天然处理接口新增、修改和删除。

## 2. 调研更正与边界

前一次判断提到当前服务没有 gRPC Server Reflection，这个判断不准确。

Kratos `transport/grpc.NewServer()` 默认会调用 `reflection.Register`，除非显式使用 `DisableReflection()`。当前 `kratosx` 使用 Kratos 的 gRPC Server，因此通常已经具备服务端 reflection。

本方案不需要 Manager 通过网络调用业务服务的 gRPC Reflection。服务直接在进程内使用以下能力。

```go
serviceInfo := gs.GetServiceInfo()
descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(name)
```

这里使用运行中的 gRPC Service Registry 和 protobuf Global Registry，范围准确，且没有网络依赖。

## 3. 方案比较

| 方案 | 优点 | 缺点 | 结论 |
|---|---|---|---|
| 手写接口注册 | 简单直接 | 易漏、易过期，接口变更需要人工维护 | 不采用 |
| Manager 内嵌所有 descriptor | 查询稳定，无服务间注册 | Manager 与全部 API module 发布耦合 | 可用但偏重 |
| Manager 通过 gRPC Reflection 主动拉取 | Manager 不需内嵌 | 依赖所有业务服务在线和地址配置 | 作为备选 |
| 服务启动反射自身并全量注册 | 无手写清单，无 Manager 全量依赖，删除接口可自动同步 | 需要注册重试和版本保护 | 采用 |

## 4. 总体架构

```mermaid
flowchart LR
    A[业务服务启动] --> B[注册gRPC/HTTP Handler]
    B --> C[GetServiceInfo]
    C --> D[protoregistry查找Descriptor]
    D --> E[读取google.api.http]
    D --> F[读取request/response]
    D --> G[读取validate.rules]
    E --> H[完整Snapshot]
    F --> H
    G --> H
    H -->|全量注册| I[Manager]
    I --> J[(api_document)]
    I --> K[(api_operation)]
    L[查询用户] --> M[authorize + app.modules + menu]
    M --> I
    I --> N[App API文档]
```

## 5. 服务侧反射实现

### 5.1 捕获 gRPC Server

当前服务入口使用以下形式。

```go
srv := core.InitApp(
    kratosx.WithRegistrarServer(app.Register),
)
```

可以改为以下形式。

```go
srv := core.InitApp(
    kratosx.WithRegistrarServer(func(hs *khttp.Server, gs *kgrpc.Server) {
        app.Register(hs, gs)
        initapidoc.Capture(gs)
    }),
)
```

`Capture` 需要发生在 `app.Register` 之后。此时业务 service 已注册到 gRPC Server，`GetServiceInfo()` 能够枚举到。

### 5.2 枚举真实 service

```go
info := gs.GetServiceInfo()
```

返回结果会包含以下内容。

- 业务 gRPC service。
- `grpc.health.v1.Health`。
- `grpc.reflection.v1.ServerReflection`。
- Kratos metadata service。
- 其他基础服务。

不能直接按 service name 前缀猜测业务接口。应先查 descriptor，再检查 method options 中是否存在 `google.api.http`。

```go
for serviceName := range info {
    desc, err := protoregistry.GlobalFiles.FindDescriptorByName(
        protoreflect.FullName(serviceName),
    )
    if err != nil {
        continue
    }

    service, ok := desc.(protoreflect.ServiceDescriptor)
    if !ok {
        continue
    }

    for i := 0; i < service.Methods().Len(); i++ {
        method := service.Methods().Get(i)
        buildIfHTTP(method)
    }
}
```

### 5.3 读取 HTTP annotation

```go
ext := proto.GetExtension(method.Options(), annotations.E_Http)
rule, ok := ext.(*annotations.HttpRule)
```

根据 `GetGet`、`GetPost`、`GetPut`、`GetDelete`、`GetPatch` 得到 method 和 path。

`body` 规则决定请求字段的归属。

| `body` | 处理 |
|---|---|
| `"*"` | 输入 message 整体作为 requestBody |
| `"field"` | 指定字段作为 requestBody，其余非 path 输入字段作为 query |
| 空 | 非 path 输入字段作为 query |

### 5.4 生成请求和响应 schema

```go
input := method.Input()
output := method.Output()
```

每个 operation 至少包含以下内容。

```json
{
  "operationId": "Resource_GetResource",
  "rpcFullMethod": "/psou.api.resource.Resource/GetResource",
  "method": "GET",
  "path": "/psou/admin/resource",
  "pathParameters": [],
  "queryParameters": [],
  "requestBody": null,
  "responses": {},
  "inputSchemaRef": "psou.api.resource.GetResourceRequest",
  "outputSchemaRef": "psou.api.resource.GetResourceReply"
}
```

### 5.5 读取 validate.rules

```go
ext := proto.GetExtension(field.Options(), validate.E_Rules)
rules, ok := ext.(*validate.FieldRules)
```

映射规则如下。

| validate.rules | Schema |
|---|---|
| `string.min_len` | `minLength` |
| `string.max_len` | `maxLength` |
| `string.pattern` | `pattern` |
| `numeric.gt` | `exclusiveMinimum` |
| `numeric.gte` | `minimum` |
| `numeric.lt` | `exclusiveMaximum` |
| `numeric.lte` | `maximum` |
| `repeated.min_items` | `minItems` |
| `repeated.max_items` | `maxItems` |
| `required` | required 字段 |
| `ignore_empty` | 不单独作为 required |

需要为 string、numeric、bytes、enum、repeated、map 和 message 分别增加规则测试。

### 5.6 SourceInfo 限制

当前 Go 生成代码中的全局 descriptor 实测 `SourceCodeInfo` 为 0。也就是说，RPC 和字段的中文注释通常无法从 `protoregistry.GlobalFiles` 直接取得。

不影响以下核心能力。

- HTTP method 和 path。
- 请求参数名称、类型、必填和约束。
- 请求体 schema。
- 响应 schema。
- message 和 enum 结构。

如果产品要求完整中文说明，可以增加构建期 source metadata。服务启动仍通过 reflection 生成结构，并在注册前把 source metadata 按 `rpcFullMethod` 或 `message.field` 合并进去。

## 6. 完整快照

### 6.1 Snapshot 结构

```json
{
  "version": 1,
  "moduleKeyword": "psou",
  "buildVersion": "2026.11.30-abc1234",
  "buildTime": 1790000000,
  "instanceId": "psou-7d9c-2",
  "operations": [],
  "schemas": {}
}
```

### 6.2 Snapshot 校验

服务发送前执行以下校验。

- 至少有一个 HTTP operation。
- method/path 不重复。
- operationId 在模块内不重复。
- 每个 operation 的输入和输出 schema 可解析。
- schema 引用都能在 `schemas` 中解析。
- canonical JSON 可由相同 descriptor 稳定复现。

### 6.3 全量替换

服务每次提交完整 operation 集合。Manager 在一个事务中执行以下步骤。

1. 校验 module。
2. 校验 checksum。
3. 校验 buildTime。
4. upsert `api_document`。
5. 删除该 module 的旧 `api_operation`。
6. 批量插入新 operations。
7. 清理缓存。

接口删除后，新快照中不会出现该 operation。全量替换会同步删除旧索引。

## 7. Manager 数据模型

### 7.1 `api_document`

```sql
CREATE TABLE IF NOT EXISTS `api_document` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `module_keyword` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '模块标识',
  `format` varchar(16) NOT NULL DEFAULT 'protoreflect-v1' COMMENT '快照格式',
  `build_version` varchar(128) NOT NULL DEFAULT '' COMMENT '服务构建版本',
  `build_time` bigint NOT NULL DEFAULT 0 COMMENT '构建时间，用于版本顺序',
  `instance_id` varchar(128) NOT NULL DEFAULT '' COMMENT '最近注册实例',
  `checksum` char(64) NOT NULL COMMENT '标准化快照 SHA-256',
  `content` mediumtext NOT NULL COMMENT '标准化快照 JSON',
  `registered_at` bigint NOT NULL DEFAULT 0 COMMENT '注册时间',
  `created_at` bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
  `updated_at` bigint unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_api_document_module` (`module_keyword`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='服务API文档快照';
```

### 7.2 `api_operation`

```sql
CREATE TABLE IF NOT EXISTS `api_operation` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `document_id` bigint unsigned NOT NULL COMMENT '文档快照ID',
  `module_keyword` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT '模块标识',
  `operation_id` varchar(160) NOT NULL DEFAULT '' COMMENT 'operationId',
  `rpc_full_method` varchar(255) NOT NULL DEFAULT '' COMMENT 'gRPC full method',
  `method` varchar(12) NOT NULL COMMENT 'HTTP方法',
  `path` varchar(255) NOT NULL COMMENT 'HTTP路径',
  `summary` varchar(255) NOT NULL DEFAULT '' COMMENT '接口摘要',
  `description` text COMMENT '接口说明',
  `path_parameters_json` json DEFAULT NULL COMMENT 'path参数',
  `query_parameters_json` json DEFAULT NULL COMMENT 'query参数',
  `request_body_json` json DEFAULT NULL COMMENT '请求体schema',
  `responses_json` json DEFAULT NULL COMMENT '响应schema',
  `schemas_json` mediumtext COMMENT '引用schema闭包',
  `created_at` bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
  `updated_at` bigint unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_api_operation_method_path` (`module_keyword`,`method`,`path`),
  KEY `idx_api_operation_document` (`document_id`),
  KEY `idx_api_operation_id` (`operation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='API操作索引';
```

## 8. 注册协议

新增 `manager/api/apidoc`。

```protobuf
message RegisterAPIDocumentRequest {
  string moduleKeyword = 1;
  string format = 2;
  string buildVersion = 3;
  int64 buildTime = 4;
  string instanceId = 5;
  string checksum = 6;
  string content = 7;
  bool force = 8;
}

message RegisterAPIDocumentReply {
  uint32 operationCount = 1;
  uint32 created = 2;
  uint32 updated = 3;
  uint32 deleted = 4;
  bool unchanged = 5;
  bool rejectedForVersion = 6;
}
```

HTTP 路由如下。

```http
POST /manager/api/api-document/register
```

该接口只允许服务签名调用。`force` 只允许 Manager 管理身份使用，普通服务注册固定为 false。

## 9. 启动注册时序

```mermaid
sequenceDiagram
    participant Service
    participant gRPCRegistry as gRPC Registry
    participant ProtoRegistry as Proto Registry
    participant Manager

    Service->>gRPCRegistry: Register business handlers
    Service->>gRPCRegistry: GetServiceInfo()
    Service->>ProtoRegistry: FindDescriptorByName()
    Service->>Service: Build full snapshot
    Service->>Manager: RegisterAPIDocument(full snapshot)
    Manager->>Manager: Verify checksum and buildTime
    Manager->>Manager: Transactional replace
```

### 9.1 启动顺序

推荐执行顺序如下。

1. 注册菜单。
2. 构建 API 快照。
3. 注册 API 快照。
4. 启动 HTTP/gRPC 服务。

菜单先注册，可以让 Manager 在快照到达时立即完成菜单关联检查。

### 9.2 失败处理

- 注册失败不阻断业务服务启动。
- 启动阶段重试 5 次，间隔 1、2、4、8、16 秒。
- `AfterStart` 后低频重试，默认最多 5 分钟。
- 日志记录 module、buildVersion、checksum、instanceId 和错误摘要。
- Manager 中保留上一版快照。
- 增加 `apidoc_register_failed_total` 和 `apidoc_stale_seconds` 指标。

## 10. 版本与滚动发布

每个服务需要注入稳定的 `buildVersion` 和 `buildTime`。

### 10.1 正常滚动发布

新旧实例同时存在时，新实例注册新 buildTime。旧实例稍后重启时，Manager 拒绝更低 buildTime，避免文档回退。

### 10.2 相同版本多实例

同一部署版本的所有实例生成相同 checksum。Manager 遇到相同 checksum 直接返回 `unchanged=true`。

### 10.3 回滚

业务服务回滚后需要重新注册旧版本快照。Manager 默认会拒绝更低 buildTime，因此需要以下一种回滚策略。

1. 运维调用 Manager 管理接口并传 `force=true`。
2. 引入 deploymentId，显式激活目标部署版本。
3. 把 buildTime 改为部署序列号，回滚时生成新的序列号。

首版建议使用显式 force 回滚，并在操作日志中记录操作人、module、版本和目标 checksum。

## 11. 用户查询

### 11.1 列表接口

```http
GET /manager/api/user/api-documents
```

| 参数 | 类型 | 必填 | 说明 |
|---|---|---:|---|
| `userId` | uint32 | 是 | 目标用户 |
| `app` | string | 否 | App keyword |
| `module` | string | 否 | 模块 keyword |
| `keyword` | string | 否 | 搜索标题、path、operationId |
| `accessMode` | string | 否 | `effective` 或 `all` |
| `page` | uint32 | 否 | 默认 1 |
| `pageSize` | uint32 | 否 | 默认 20，最大 100 |

响应示例。

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user": {
      "id": 18,
      "username": "alice"
    },
    "applications": [
      {
        "keyword": "psou_us",
        "name": "PSou",
        "modules": ["psou_us", "psou", "resource"]
      }
    ],
    "operations": [
      {
        "module": "psou",
        "operationId": "Resource_GetResource",
        "method": "GET",
        "path": "/psou/admin/resource",
        "permission": "psou:resource:query",
        "request": {
          "pathParameters": [],
          "queryParameters": [
            {
              "name": "id",
              "required": true,
              "schema": {
                "type": "integer",
                "format": "uint32",
                "minimum": 1
              }
            }
          ],
          "body": null
        },
        "response": {
          "statusCode": 200,
          "schemaRef": "psou.api.resource.GetResourceReply"
        }
      }
    ],
    "page": 1,
    "pageSize": 20,
    "total": 1
  }
}
```

### 11.2 详情接口

```http
GET /manager/api/user/api-document
```

支持 `operationId` 或 `method + path` 定位 operation，并返回所需 schema 闭包。

### 11.3 权限链路

```text
userId
  -> authorize
  -> App
  -> App.ScopeModules
  -> menu
  -> role_menu
  -> api_operation
```

- `authorize` 决定用户能否进入 App。
- `App.ScopeModules` 决定 App 可触达模块。
- `BA` 对已授权 App 用户可见。
- `A` 需要目标用户角色的显式授权或 `menu_id=0` 全量授权。
- Manager 跨用户查询要求管理权限。
- 普通 App 强制当前用户和当前 App。

## 12. 缓存

Manager 的 `api_document.content` 是事实源。

建议使用两层缓存。

### 12.1 进程内缓存

```text
key = module + ":" + checksum
```

缓存解析后的 Snapshot 和 operation 索引。

### 12.2 Redis 可选缓存

```text
key = apidoc:snapshot:{module}:{checksum}
```

TTL 建议 30 分钟。注册新版本后清理旧版本键。

Redis 故障时回源 MySQL。

## 13. 安全

- 注册接口只允许服务签名调用。
- App 模块和 App 存在性由 Manager 校验。
- `force` 仅允许 Manager 管理身份。
- 快照大小设置上限，建议 5 MiB。
- 校验 checksum、版本、格式和 operation 唯一性。
- 普通用户查询按照原有鉴权和权限链路。
- 不保存真实请求值。

## 14. 失败预判

| 场景 | 影响 | 处理 |
|---|---|---|
| Manager 启动晚于业务服务 | 首次注册失败 | 启动重试和启动后低频重试 |
| 旧实例晚注册 | 文档回退 | buildTime 单调校验 |
| 业务回滚 | 旧版本文档被拒绝 | 管理端 force 重新注册 |
| SourceInfo 缺失 | 注释不完整 | 结构完整返回，构建期补充元数据 |
| Schema 递归 | 内存或响应膨胀 | full name 去重，引用闭包 |
| 菜单缺少 API | 查询不到该接口 | 记录 orphan operation |
| 文档缺少 API | 菜单无法生成文档 | 记录 orphan menu |
| 业务服务离线 | 注册不更新 | Manager 继续提供上一版快照 |
| Redis 故障 | 查询延迟上升 | 回源 MySQL |

## 15. 发布与迁移

### 15.1 发布顺序

1. 执行 `api_document` 和 `api_operation` 加表迁移。
2. 发布 Manager，加入注册协议、查询接口和管理菜单。
3. Manager 在本地直接注册自身快照。
4. 逐服务发布 `ai-agent`、`configure`、`cron`、`resource`、`shortlink`、`psou`。
5. 先向 Manager 管理员开放查询。
6. 验证 `psou_us`。
7. 再向普通 App 开放 self 查询。

### 15.2 回滚

| 步骤 | 回滚动作 |
|---|---|
| 加表 | 可保留，旧 Manager 不读取 |
| Manager | 回滚镜像，新接口下线 |
| 业务服务 | 回滚版本，并由管理操作 force 注册旧快照 |
| 查询菜单 | 隐藏或撤销权限 |

## 16. 实施拆分

### 阶段 1：服务侧反射

- 新增 `service-reflection` 公共实现或按服务复用代码。
- 捕获 gRPC Server。
- 通过 `GetServiceInfo` 和 `protoregistry` 获取 descriptor。
- 过滤 `google.api.http`。
- 构建 Snapshot。

### 阶段 2：Manager 注册

- 新增 `manager/api/apidoc`。
- 新增两张表和 repository。
- 实现注册事务、checksum 和 buildTime 保护。
- 增加签名白名单。

### 阶段 3：用户查询

- 抽取用户 App 授权查询。
- 增加目标用户角色解析。
- 结合菜单过滤 operation。
- 实现列表、详情和 schema 闭包。

### 阶段 4：服务接入

- 七个服务接入启动反射和注册。
- 增加重试和指标。
- Manager 本地直接注册自身快照。

### 阶段 5：验证

- 单元测试 reflection schema。
- 测试 validate 规则映射。
- 测试全量替换删除旧接口。
- 测试旧实例版本拒绝和 force 回滚。
- 做 psou_us E2E。

## 17. 验收标准

- [ ] 每个服务启动时通过本进程 reflection 获得自身真实业务 service。
- [ ] health、reflection、metadata 等内置服务不会进入 API 文档。
- [ ] 不维护手写 API 清单。
- [ ] 每次注册提交完整 Snapshot。
- [ ] Manager 在同一事务中替换 document 和 operations。
- [ ] 相同 checksum 幂等。
- [ ] 旧 buildTime 默认不能覆盖新文档。
- [ ] 回滚时可显式 force 注册。
- [ ] 查询不访问业务服务。
- [ ] 用户结果受 App、模块和菜单权限约束。
- [ ] 详情接口返回请求参数、请求体、响应和 schema 闭包。
- [ ] 接口删除后 Manager 中旧 operation 被删除。

## 18. 待确认

1. 是否接受 buildTime 作为版本顺序，回滚使用显式 force。
2. 是否需要 source metadata 补齐中文注释。
3. `accessMode` 默认是 effective 还是 all。
4. Gateway alias 是否需要在 API 路径中返回。
5. 是否把反射和 schema 构建封装成可复用的独立 Go 包，供所有服务统一升级。
