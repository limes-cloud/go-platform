# VSCode 开发环境配置

## 必装扩展

| 扩展 | 用途 |
|---|---|
| `bufbuild.vscode-buf` | Proto 格式化与 import 检查 |
| `golang.go` | Go 语言支持 |
| `emeraldwalk.RunOnSave` | 保存时自动生成 Proto 代码 |

## 保存时自动化

### Proto

`.proto` 保存时：

1. 由 `bufbuild.vscode-buf` 格式化。
2. 由 `emeraldwalk.RunOnSave` 执行 `kratosx proto client`。

语言 ID 是 `proto`。

### Go

- 使用 `goimports`。
- 保存时自动整理 import。
- `gopls.formatting.local` 设置为 `github.com/limes-cloud/amei`。

```json
{
  "[proto]": {
    "editor.formatOnSave": true,
    "editor.defaultFormatter": "bufbuild.vscode-buf"
  },
  "[go]": {
    "editor.formatOnSave": true,
    "editor.defaultFormatter": "golang.go",
    "editor.codeActionsOnSave": { "source.organizeImports": "always" }
  },
  "gopls": { "formatting.local": "github.com/limes-cloud/amei" },
  "go.formatTool": "goimports",
  "emeraldwalk.runonsave": {
    "commands": [
      {
        "match": "\\.proto$",
        "isAsync": true,
        "cmd": "cd ${workspaceRoot} && kratosx proto client $(echo ${file} | sed 's|^${workspaceRoot}/||')"
      }
    ]
  }
}
```

## Proto 生成

```bash
# 单文件生成；消息文件和服务文件分别执行
kratosx proto client api/account/proto/account.proto
kratosx proto client api/account/proto/account_service.proto
kratosx proto client api/errors/proto/errors.proto

# 全量生成
make proto
```

当前对外 proto 只有 `account` 与 `errors` 两组；新增领域时再增加对应目录。

## 第三方 Proto

`buf.yaml` 使用两个模块搜索根：

```yaml
version: v2
modules:
  - path: .
    excludes:
      - third_party
  - path: third_party
```

本地通过软链接指向 kratosx 模块中的第三方 proto：

```text
third_party/
├── errorsx -> <kratosx>/third_party/errorsx
├── google -> <kratosx>/third_party/google
└── validate -> <kratosx>/third_party/validate
```

初始化：

```bash
KRATOSX_VERSION=$(grep "github.com/limes-cloud/kratosx" go.mod | awk '{print $2}')
KRATOSX_PATH="$(go env GOPATH)/pkg/mod/github.com/limes-cloud/kratosx@${KRATOSX_VERSION}/third_party"

go mod download github.com/limes-cloud/kratosx
rm -rf third_party/google third_party/validate third_party/errorsx
ln -s "${KRATOSX_PATH}/google" third_party/google
ln -s "${KRATOSX_PATH}/validate" third_party/validate
ln -s "${KRATOSX_PATH}/errorsx" third_party/errorsx
```

注意：

- kratosx 升级后重新创建软链接。
- CI/Docker 不依赖软链接。
- 软链接不提交；`buf.yaml` 需要提交。

## 工作区

- VSCode 直接打开 `server/amei/`，不要打开仓库根目录。
- 否则 `${workspaceRoot}` 指向错误位置，保存自动生成会失败。
- Go 与 Proto 生成的本地 module 前缀不同：Go 为 `github.com/limes-cloud/amei`，Proto `go_package` 为 `amei/api/...`。
