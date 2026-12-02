# PSou 指定分类轮播管理技术方案

> 生成时间：2026-12-02
> PRD 来源：用户本轮需求描述。仓库中没有对应的 `.prd-gen/output` PRD，本文按当前系统事实形成可实施方案。
> Analysis 来源：PSou resource/banner 代码、分类模型、首页聚合接口和 admin-web 资源页现状扫描。

## 问题校验

当前问题来自数据模型本身，而不是查询条件遗漏。资源表用全局布尔值 `is_banner` 标识轮播，公共首页接口会先找到一个一级频道下的全部二级分类，再用资源分类交集和 `is_banner=1` 聚合轮播。因此：

- 同一资源挂在多个二级分类时，只要它们属于同一个一级频道，该频道首页就会生效。
- 同一资源挂在多个一级频道时，每个一级频道首页都会生效。
- 资源封面和构图焦点也保存在资源上，无法让不同频道使用不同轮播图。

当前前台只在首页和各一级频道聚合页渲染轮播，二级分类详情页没有轮播位。本方案将“指定分类”定义为一级频道，与现有消费位置一致。

## 方案权衡

| 方案 | 优势 | 劣势 |
| --- | --- | --- |
| 在 `resource` 增加频道位图或多个 booleans | 改动小 | 频道增加要改字段，无法保存每频道不同图片，不能表达未来类别扩展 |
| `resource_banner` 单表保存 categoryId、resourceId、image | 查询直接 | 同一图片复用多个频道时产生重复行，编辑一致性差 |
| `resource_banner` + `resource_banner_category` | 图片与目标频道解耦，同资源可按不同频道配置不同图片，首页只需按 categoryId 查询 | 多一张关系表，需要事务与缓存失效 |

采用第三方案。它直接移除“资源所属分类全部生效”的隐式规则，同时保留资源详情点击、资源上架状态、封面焦点和现有公共响应结构。

## 目标交互

资源列表行操作由“设为轮播/取消轮播”统一改为“轮播管理”。点击后打开一个弹窗：

1. 一级频道多选：展示可见的一级分类，默认勾选该资源当前所属二级分类对应的一级频道。
2. 轮播图选择：可从资源封面、历史轮播图等已有图片中选择，也可上传新图。
3. 构图焦点：拖动已选图片确认 16:9 左右的显示区域，焦点保存到当前轮播项。
4. 已配置列表：展示该资源已有的频道、图片和更新时间，可编辑或删除。
5. 保存：一次提交 `resourceId + image + focusX + focusY + categoryIds[]`。

“框选之前的”按“历史轮播图候选”处理。候选接口返回资源封面、该资源历史轮播图，以及可识别的资源图片预览；不扫描整个对象存储。

## 数据模型

### `resource_banner`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | bigint unsigned | 主键 |
| `app` | varchar(32) | 应用隔离 |
| `resource_id` | bigint unsigned | 点击后进入的资源 |
| `image` | varchar(512) | 对象 key 或 HTTP(S) 图片地址 |
| `focus_x` / `focus_y` | double | 0~1 归一化焦点 |
| `created_at` / `updated_at` | bigint | 时间戳 |

```sql
CREATE TABLE IF NOT EXISTS `resource_banner` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `app` varchar(32) NOT NULL COMMENT '应用',
  `resource_id` bigint unsigned NOT NULL COMMENT '资源ID',
  `image` varchar(512) NOT NULL COMMENT '轮播图对象 key 或 HTTP(S) 地址',
  `focus_x` double NOT NULL DEFAULT '0.5' COMMENT '横向焦点 0~1',
  `focus_y` double NOT NULL DEFAULT '0.5' COMMENT '纵向焦点 0~1',
  `created_at` bigint NOT NULL COMMENT '创建时间',
  `updated_at` bigint NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_app_resource` (`app`, `resource_id`),
  KEY `idx_app_updated` (`app`, `updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC COMMENT='PSou轮播项';
```

### `resource_banner_category`

```sql
CREATE TABLE IF NOT EXISTS `resource_banner_category` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键',
  `app` varchar(32) NOT NULL COMMENT '应用',
  `banner_id` bigint unsigned NOT NULL COMMENT '轮播项ID',
  `category_id` bigint unsigned NOT NULL COMMENT '一级频道ID',
  `created_at` bigint NOT NULL COMMENT '创建时间',
  `updated_at` bigint NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_app_banner_category` (`app`, `banner_id`, `category_id`),
  KEY `idx_app_category` (`app`, `category_id`, `banner_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci ROW_FORMAT=DYNAMIC COMMENT 'PSou轮播目标频道';
```

`category_id` 本期只允许 `parent_id=0` 且状态可见的一级分类。关系加唯一键用于防止同一轮播重复挂载同一频道。同一资源在同一频道是否允许出现多条配置，由服务层在应用级分类锁内校验，默认不允许。

## API 设计

### 管理端

| Method | Path | 用途 |
| --- | --- | --- |
| GET | `/psou/admin/banners?resourceId=42` | 查询资源的轮播配置 |
| GET | `/psou/admin/banner-assets?resourceId=42` | 查询可复用图片候选 |
| POST | `/psou/admin/banners` | 新建轮播配置 |
| PUT | `/psou/admin/banners` | 更新图片、焦点和目标频道 |
| DELETE | `/psou/admin/banners?id=123` | 删除轮播配置 |

保存请求：

```json
{
  "id": 0,
  "resourceId": 42,
  "image": "aabbccddeeff00112233445566778899.png",
  "focusX": 0.5,
  "focusY": 0.5,
  "categoryIds": [11, 28]
}
```

返回的配置：

```json
{
  "id": 123,
  "resourceId": 42,
  "image": "aabbccddeeff00112233445566778899.png",
  "focusX": 0.5,
  "focusY": 0.5,
  "categoryIds": [11, 28],
  "categories": [
    { "id": 11, "name": "影视", "parentId": 0 },
    { "id": 28, "name": "游戏", "parentId": 0 }
  ]
}
```

### 公共首页

`GET /psou/api/resource/home?categoryId=11` 的响应结构保持不变：

- `banners` 仍是 `PublicResourceItem[]`。
- `id/title/summary/tags/score` 来自绑定资源。
- `cover` 使用轮播项 `image`，而不是资源封面。
- `bannerFocusX/bannerFocusY` 使用轮播项焦点。
- 前端 `web/psou` 无需修改数组类型和点击路由。

## 后端实现

### 保存流程

1. 获取 `psou:{app}:category:lock`，再按需获取资源锁。
2. 校验资源存在、已上架、有正常网盘副本。
3. 去重 `categoryIds` 并逐个校验是一级、可见分类。
4. 按每个目标频道统计生效轮播，排除当前待更新配置后检查不超过 5 条。
5. 校验图片为合法对象 key 或 HTTP(S) 地址，焦点在 0~1。
6. 事务内写入 `resource_banner`，覆盖写入 `resource_banner_category`。
7. 同步 legacy 字段：有配置则 `resource.is_banner=1`，否则为 0；第一条配置焦点写回 `resource.ext.bannerFocus`，仅供回滚。
8. 对旧、新目标频道集合执行首页缓存失效。

### 查询流程

`GetHome` 不再枚举目标频道下全部二级分类后查 `resource.is_banner`，改为：

1. 校验请求的 `categoryId` 是一级、可见分类。
2. 按 `resource_banner_category.category_id = categoryId` 关联资源。
3. 只保留 `resource.status=1`。
4. 按资源 `weight DESC, score DESC, updated_at DESC, id DESC` 排序，取前 5 条。
5. 将轮播项图片与焦点覆盖到 `PublicResourceItem`。

### 资源状态与删除

- `UpdateStatus` 不再因为资源带轮播而校验旧频道名额。
- 资源下架后轮播配置保留，但公共查询自动过滤。
- `DeleteResource` 在同一事务内删除该资源的 banner 及关系，避免孤立配置。
- `UpdateResource` 不再要求“先取消 Banner 再换分类”。

## 后台实现

资源列表：

- 操作入口改为“轮播管理”，不再直接 toggle。
- `是否横幅` 列改为“轮播频道”，展示一级频道名称或数量。
- 筛选可从 `isBanner` 改为 `bannerCategoryId`；过渡期保留 `isBanner` 表示“至少有一个轮播配置”。

轮播管理弹窗：

- 一级频道使用现有 `useCategoryOptions().channelOptions`。
- 图片候选使用缩略图网格，明确区分“已有图片”和“上传新图”。
- 复用 `uploadFile`，目录使用 `psou/resource/banner`。
- 复用当前资源页已有的焦点拖动逻辑，但焦点对象从 `resource.id` 改为 `banner.id`。
- 保存成功后刷新资源列表和弹窗内的配置列表。

## 缓存与一致性

当前首页响应同时存在服务端内存缓存和 `Cache-Control: public, max-age=1800`。只清理服务端缓存仍会让浏览器继续使用旧图。

本方案要求：

- `resourceHomeCache` 增加 `Invalidate(app, categoryIDs)`。
- 轮播创建、更新、删除时清理旧目标频道和新目标频道。
- 资源标题、摘要、标签、评分、权重、状态、分类变更时，清理该资源在所有目标频道的缓存。
- `/psou/api/resource/home` 改为 `no-cache` 或短时 `max-age`，优先保证后台修改可见。
- 如果 psou 后续部署多实例，不能只依赖进程内失效；使用 Redis 频道版本加入缓存键，或增加 Redis 失效广播。

## 迁移路径

### 回填规则

对每个 `resource.is_banner=1`：

1. 创建一条 `resource_banner`，`image=resource.cover`。
2. 从 `resource.ext.bannerFocus` 读取焦点，缺省为 `(0.5, 0.5)`。
3. 读取该资源全部 `resource_category`，取各二级分类的 `parent_id`，去重后写入 `resource_banner_category`。

这样迁移前资源在哪些一级频道首页生效，迁移后仍在相同频道生效。

### 发布顺序

1. 建表并幂等回填。
2. 发布新后端，公共接口切到新表。
3. 发布新 admin-web，资源行切换为轮播管理。
4. 逐频道核对迁移前后 banner resourceId 集合、图片、焦点和顺序。
5. 稳定一个发布周期后，再单独删除旧接口、菜单权限、`resource.is_banner` 和 `resource.ext.bannerFocus`。

首个版本不直接删除旧字段，便于快速回滚。

## 验收项

- [ ] 资源同时属于影视和游戏时，只选择影视，游戏首页不出现该轮播。
- [ ] 同一资源可在影视和游戏使用两张不同轮播图。
- [ ] 选择历史图片无需重新上传，选择新图时对象 key 正确落库。
- [ ] 单频道最多 5 条，并发保存不能突破。
- [ ] 资源下架后所有频道隐藏，重新上架后按原配置恢复。
- [ ] 删除资源后不残留 banner 或关系行。
- [ ] 保存、更新、删除后下一次公共请求立即看到变化。
- [ ] 迁移前后每个一级频道可见轮播集合一致。
- [ ] 公共 `/psou/api/resource/home` 响应结构兼容现有 web/psou。

## 关键代码落点

- 当前全局字段及旧焦点：[resource.go](/Users/fangweiye/GolandProjects/go-platform/server/psou/internal/domain/entity/resource.go:34)
- 当前 toggle、焦点和频道聚合：[resource.go](/Users/fangweiye/GolandProjects/go-platform/server/psou/internal/domain/service/resource.go:453)
- 当前首页轮播筛选：[resource.go](/Users/fangweiye/GolandProjects/go-platform/server/psou/internal/domain/service/resource.go:745)
- 当前后台直接 toggle：[index.vue](/Users/fangweiye/GolandProjects/go-platform/web/admin-web/src/views/apps/psou/resource/index.vue:1459)
- 当前构图提交：[index.vue](/Users/fangweiye/GolandProjects/go-platform/web/admin-web/src/views/apps/psou/resource/index.vue:2792)
- 当前分类选项：[useCategoryOptions.ts](/Users/fangweiye/GolandProjects/go-platform/web/admin-web/src/views/apps/psou/useCategoryOptions.ts:34)
- 当前上传工具：[upload.ts](/Users/fangweiye/GolandProjects/go-platform/web/admin-web/src/utils/resource/upload.ts:60)
- 当前首页缓存：[resource_home.go](/Users/fangweiye/GolandProjects/go-platform/server/psou/internal/app/resource_home.go:19)
