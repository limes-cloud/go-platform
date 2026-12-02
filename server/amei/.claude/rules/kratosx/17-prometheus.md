# Prometheus 监控 (library/prometheus)

> 包路径：`github.com/limes-cloud/kratosx/library/prometheus`

## 概述

Prometheus 指标管理，支持 Counter、Gauge、Histogram、Summary 四种指标类型，配置驱动。

## 配置

```yaml
metrics: true    # 启用 /metrics 端点

prometheus:
  - name: account_probe_total
    type: counter
    namespace: amei
    subsystem: account
    help: "账号登录态探测总数"
    labels: ["platform", "status"]

  - name: account_probe_duration
    type: histogram
    namespace: amei
    subsystem: account
    help: "账号登录态探测耗时"
    labels: ["platform"]
    buckets: [0.01, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0]

  - name: qr_sessions
    type: gauge
    namespace: amei
    subsystem: account
    help: "活跃扫码会话数"
    labels: ["platform"]

  - name: platform_request_duration
    type: summary
    namespace: amei
    subsystem: apis
    help: "外部平台请求耗时"
    labels: ["platform", "operation"]
    objectives:
      0.5: 0.05
      0.9: 0.01
      0.99: 0.001
```

## Prometheus 接口

```go
type Prometheus interface {
    CounterVec(name string) *prometheus.CounterVec
    GaugeVec(name string) *prometheus.GaugeVec
    HistogramVec(name string) *prometheus.HistogramVec
    SummaryVec(name string) *prometheus.SummaryVec
}
```

## 使用方式

```go
prom := prometheus.Instance()

// Counter — 计数
prom.CounterVec("account_probe_total").
    WithLabelValues("baidu", "success").Inc()

// Histogram — 延迟
prom.HistogramVec("account_probe_duration").
    WithLabelValues("baidu").Observe(0.123)

// Gauge — 当前值
prom.GaugeVec("qr_sessions").
    WithLabelValues("quark").Set(42)

// Summary — 分位数
prom.SummaryVec("platform_request_duration").
    WithLabelValues("quark", "probe").Observe(0.5)
```

## 辅助类型

框架提供了更简洁的封装类型：

```go
// Counter
c := prometheus.NewCounter(prom.CounterVec("account_probe_total"))
c.With("baidu", "success").Inc()
c.With("baidu", "failed").Add(3)

// Gauge
g := prometheus.NewGauge(prom.GaugeVec("qr_sessions"))
g.With("quark").Set(42)
g.With("quark").Add(1)
g.With("quark").Sub(1)

// Histogram / Summary (统一 Observer 接口)
h := prometheus.NewHistogram(prom.HistogramVec("account_probe_duration"))
h.With("baidu").Observe(0.123)
```

## /metrics 端点

启用 `metrics: true` 后，HTTP Server 自动注册 `/metrics` 路由，暴露 Prometheus 指标。
