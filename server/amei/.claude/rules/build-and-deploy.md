# 构建与验证规则

## 基础命令

```bash
go test ./...
go test -race ./...
go vet ./...
```

API 子模块单独验证：

```bash
cd api
go test ./...
```

## 数据库

- 执行 `deploy/migrations/` 下尚未应用的 SQL。
- 当前新增 `distribution_attempt` migration。
- 不启用 AutoMigrate。

## 发布前检查

1. 根模块测试通过。
2. race 测试通过。
3. go vet 通过。
4. API 子模块测试通过。
5. migration 已执行。
6. 敏感 Token、Cookie、ticket 和 seed token 不出现在日志和响应。
7. 渠道能力、幂等配置和账号探测配置已注入。

## 当前不维护

- 当前仓库没有 Makefile 和 Dockerfile。
- 新增部署文件时应单独评审，不为满足示例规则创建空壳文件。
