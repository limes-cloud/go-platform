# 模型与分页 (model)

> 包路径：`github.com/limes-cloud/kratosx/model`

## 概述

提供通用的数据模型基础结构和分页查询工具。

---

## model/page — 分页查询

### Search 分页参数

```go
type Search struct {
    Page     uint32  // 页码（从 1 开始）
    PageSize uint32  // 每页数量
    Order    *string // asc / desc
    OrderBy  *string // 排序列名
}
```

### 使用方式

```go
import "github.com/limes-cloud/kratosx/model/page"

// 复制请求中的 Search，避免 SearchScopes 归一化时修改外部请求。
search := req.Search
orderBy := "priority"
if search.OrderBy != nil {
    switch *search.OrderBy {
    case "storageUsed":
        orderBy = "storage_used"
    case "createdAt":
        orderBy = "created_at"
    case "priority":
        orderBy = "priority"
    }
}
if search.Order == nil {
    order := "desc"
    search.Order = &order
}
search.OrderBy = &orderBy

// SearchScopes 追加 Offset、Limit 和首个 OrderBy。
db = ctx.DB().Model(&entity.Account{}).Where("app = ?", app)
db = page.SearchScopes(db, &search)
if orderBy != "priority" {
    db = db.Order("priority DESC")
}
db = db.Order("id ASC")
err := db.Find(&list).Error
```

- `SearchScopes` 会修改传入的 `Search`：把页码、每页数量归一化，并把 `Offset`、`Limit`、首个 `Order` 追加到 GORM 查询。
- 页码小于 1 时按 1 处理，每页小于 1 时按 10 处理。
- `OrderBy` 为空时默认 `id ASC`；业务有默认排序时，必须在调用前显式设置。
- `Order` 为空时 `SearchScopes` 按升序处理；需要降序时必须在调用前显式设置。
- `OrderBy` 只接受字母、数字和下划线；业务字段仍需先做白名单到物理列的映射。
- 业务列表默认使用 `priority DESC, id ASC`；选择其他排序时追加 `priority DESC, id ASC` 作为稳定兜底。
- 分页列表先 `Count`，再调用 `SearchScopes`；不要把分页参数加到总数查询。
- 调用方后续还要使用原请求时，传入 `search := req.Search` 副本，不直接传 `&req.Search`。

---

## model/hook — 模型钩子

提供 GORM 模型的全局钩子机制，用于自动填充字段（如 created_by、updated_by）。

### 使用方式

```go
import "github.com/limes-cloud/kratosx/model/hook"

// 注册全局钩子
hook.Register(func(ctx context.Context, model any, operation string) {
    // operation: "create" / "update" / "delete"
    // 可以从 ctx 中获取当前用户信息并填充到 model
})
```

### 跳过钩子

```go
// 某些场景需要跳过钩子（如数据迁移）
ctx := kratosx.MustContext(c, kratosx.WithSkipDBHook())
ctx.DB().Create(&entity)  // 不触发钩子
```
