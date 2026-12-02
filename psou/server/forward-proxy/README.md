# forward-proxy 百度网盘转发代理

## 当前部署

- 主机：`47.108.186.217`
- 源码：`go-platform/psou/server/forward-proxy`
- 安装目录：`/www/software/psou/proxy`
- 监听：`0.0.0.0:8090`
- systemd：`psou-forward-proxy.service`
- 配置：`/www/software/psou/proxy/proxy.env`
- 出口缓存：`/www/software/psou/proxy/cache/.db`

历史 106 实例已停用，原部署脚本仅作背景与回退参考。

## 认证

- 启动时从环境变量 `PROXY_TOKEN` 读取令牌；未配置时仅提示日志、不做拦截（本地调试用，生产必须配置）。
- 三种传令牌方式（任一命中即放行）：
  1. **Go 客户端推荐**：`HTTPS_PROXY=http://<user>:<token>@47.108.186.217:8090`
     —— Go `http.Transport` 自动发送 `Proxy-Authorization: Basic base64(user:token)`，密码即 token
  2. `X-Proxy-Token: <token>` 请求头（仅普通 HTTP 转发生效，CONNECT 隧道不会透传自定义头）
  3. `Proxy-Authorization: Bearer <token>`
- 令牌比较使用 `crypto/subtle.ConstantTimeCompare`，抗时序攻击。

## 本地构建

```bash
cd psou/server/forward-proxy
GO111MODULE=off GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w" -o forward_proxy .
```

## 部署

```bash
# 1. 将 Linux 构建产物上传到 47.108.186.217 后执行
bash deploy-systemd.sh

# 2. 检查服务和端口
systemctl is-active psou-forward-proxy.service
ss -lntp | grep ':8090'
```

## 客户端

```bash
# crontab 中 share 任务加 HTTPS_PROXY 前缀即可，产品代码零改动：
HTTPS_PROXY=http://proxy:<token>@47.108.186.217:8090 \
  ./psou-cli production share --batch-size 100000 >> /www/software/psou/tmp/share.log 2>&1
```

## 参数

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `PROXY_ADDR` | `:8090` | 监听地址 |
| `PROXY_TOKEN` | 空（不拦截） | 访问令牌，生产必须设置 |
| `DPS_TTL_SECONDS` | `600` | DPS 出口缓存时长 |
| `DPS_FETCH_NUM` | `2` | 单次提取出口数 |
| `DPS_FETCH_WINDOW` | `600` | 提取限流窗口秒数 |
| `DPS_FETCH_LIMIT` | `5` | 窗口内最大提取次数 |

## DPS 出口策略

- `pan.baidu.com` 请求进入 DPS 动态出口池，其他站点默认使用代理本机出口。
- 每次提取 2 个出口，每 10 分钟最多提取 5 次。
- 每 10 分钟最多获得 10 个出口，实际缓存 TTL 为 10 分钟。
- 出口返回 `460` 或 `516` 时立即淘汰，其他连接失败先调用快代理验活。
- DPS 池为空、被限流或建连失败时，回退到 `47.108.186.217` 本机出口。
