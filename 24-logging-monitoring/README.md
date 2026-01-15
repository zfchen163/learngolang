# 24-logging-monitoring：日志与监控

> **面向 Java 工程师的 Go 日志监控实战**

## 📋 项目概述

这是一个**完整的 Go 日志与监控**示例，展示：
- 标准日志库使用
- 结构化日志实现
- 日志分级管理
- Prometheus 指标收集（概念）
- HTTP 监控中间件
- 性能指标统计

## 🎯 学习目标

1. 掌握 Go 标准日志库
2. 理解结构化日志的优势
3. 学会日志分级
4. 了解 Prometheus 监控
5. 实现 HTTP 监控中间件

## 📁 项目结构

```
24-logging-monitoring/
├── main.go          # 主程序和所有示例
└── README.md        # 本文件
```

## 🚀 快速开始

### 运行示例

```bash
cd 24-logging-monitoring
go run main.go
```

### 预期输出

```
=== 日志与监控 ===

1. 标准日志库
2024/01/15 10:30:45 这是一条普通日志
2024/01/15 10:30:45 用户 Alice 登录成功

2. 结构化日志
[2024-01-15 10:30:45] INFO: 应用启动 [version 1.0.0 port 8080]
[2024-01-15 10:30:45] WARN: 警告信息 [reason 内存使用率高]
[2024-01-15 10:30:45] ERROR: 错误信息 [error 数据库连接失败]

3. 日志分级
[2024-01-15 10:30:45] INFO: 生产日志
[2024-01-15 10:30:45] DEBUG: 调试信息
[2024-01-15 10:30:45] INFO: 开发日志

4. 指标监控
  Requests: 10, Errors: 2, Avg Latency: 32.5ms

5. HTTP 监控示例
  HTTP 服务器示例（未启动）
```

## 💡 核心概念

### 1. 为什么需要结构化日志？

**传统日志**（难以解析）:
```
2024-01-15 10:30:45 User 123 login from 1.2.3.4 failed: invalid password
```

**结构化日志**（易于解析和查询）:
```json
{
  "timestamp": "2024-01-15T10:30:45Z",
  "level": "ERROR",
  "message": "login failed",
  "userID": 123,
  "ip": "1.2.3.4",
  "reason": "invalid password"
}
```

### 2. 日志级别

| 级别 | 用途 | 示例 |
|-----|------|------|
| DEBUG | 调试信息 | 函数调用、变量值 |
| INFO | 重要信息 | 服务启动、请求处理 |
| WARN | 警告信息 | 配置缺失、性能下降 |
| ERROR | 错误信息 | 操作失败、异常情况 |
| FATAL | 致命错误 | 服务崩溃 |

### 3. Prometheus 指标类型

| 类型 | 说明 | 示例 |
|-----|------|------|
| Counter | 只增不减的计数器 | 请求总数、错误总数 |
| Gauge | 可增可减的仪表盘 | 当前连接数、内存使用 |
| Histogram | 分布统计 | 请求延迟分布 |
| Summary | 分位数统计 | P50、P95、P99 延迟 |

## 📊 Java 对比

| 功能 | Java | Go |
|-----|------|-----|
| 日志框架 | Log4j/Logback/SLF4J | log/zap/logrus |
| 配置方式 | XML/Properties | 代码配置 |
| 性能 | 中等 | 高（zap 零分配）|
| 结构化日志 | 需要配置 | 原生支持 |
| 监控 | Micrometer | Prometheus |
| 指标暴露 | Actuator | /metrics 端点 |

## 🎓 日志最佳实践

### 1. 使用结构化日志

```go
// ❌ 不推荐
log.Printf("User %d login from %s", userID, ip)

// ✅ 推荐
logger.Info("user login",
    "userID", userID,
    "ip", ip,
    "timestamp", time.Now(),
)
```

### 2. 合理的日志级别

```go
// 开发环境：DEBUG
logger := NewLogger(DEBUG)
logger.Debug("详细的调试信息")

// 生产环境：INFO
logger := NewLogger(INFO)
logger.Info("重要的业务信息")
```

### 3. 不要记录敏感信息

```go
// ❌ 危险
logger.Info("user login", "password", password)

// ✅ 安全
logger.Info("user login", "userID", userID)
```

### 4. 使用日志轮转

```go
// 按大小轮转
file, _ := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)

// 或使用 lumberjack 库
logger := &lumberjack.Logger{
    Filename:   "app.log",
    MaxSize:    100, // MB
    MaxBackups: 3,
    MaxAge:     28, // days
}
```

### 5. 添加上下文信息

```go
// ✅ 推荐
logger.Info("database query",
    "query", "SELECT * FROM users",
    "duration", duration,
    "rows", rowCount,
    "requestID", requestID, // 关键：请求 ID
)
```

## 🔧 生产级日志库

### 1. zap（Uber 开源，性能最高）

```bash
go get go.uber.org/zap
```

```go
import "go.uber.org/zap"

// 开发环境
logger, _ := zap.NewDevelopment()

// 生产环境
logger, _ := zap.NewProduction()

// 使用
logger.Info("user login",
    zap.Int("userID", 123),
    zap.String("ip", "1.2.3.4"),
    zap.Duration("latency", time.Millisecond*100),
)
```

**性能**：零分配，每秒可处理百万级日志

### 2. logrus（功能丰富，易用）

```bash
go get github.com/sirupsen/logrus
```

```go
import log "github.com/sirupsen/logrus"

// 配置
log.SetFormatter(&log.JSONFormatter{})
log.SetLevel(log.InfoLevel)

// 使用
log.WithFields(log.Fields{
    "userID": 123,
    "ip": "1.2.3.4",
}).Info("user login")
```

**特点**：API 友好，插件丰富

### 3. zerolog（零分配，高性能）

```bash
go get github.com/rs/zerolog
```

```go
import "github.com/rs/zerolog/log"

log.Info().
    Int("userID", 123).
    Str("ip", "1.2.3.4").
    Msg("user login")
```

**特点**：链式 API，零分配

## 📈 Prometheus 监控

### 1. 安装 Prometheus 客户端

```bash
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp
```

### 2. 定义指标

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    // Counter: 请求总数
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "path", "status"},
    )
    
    // Histogram: 请求延迟
    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request latencies in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path"},
    )
    
    // Gauge: 当前连接数
    activeConnections = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "active_connections",
            Help: "Number of active connections",
        },
    )
)

func init() {
    // 注册指标
    prometheus.MustRegister(httpRequestsTotal)
    prometheus.MustRegister(httpRequestDuration)
    prometheus.MustRegister(activeConnections)
}
```

### 3. 记录指标

```go
func handler(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    
    // 增加连接数
    activeConnections.Inc()
    defer activeConnections.Dec()
    
    // 处理请求
    // ...
    
    // 记录指标
    duration := time.Since(start).Seconds()
    httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
    httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, "200").Inc()
}
```

### 4. 暴露指标端点

```go
http.Handle("/metrics", promhttp.Handler())
http.ListenAndServe(":8080", nil)
```

### 5. Prometheus 配置

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'go-app'
    static_configs:
      - targets: ['localhost:8080']
    scrape_interval: 15s
```

## 🎯 监控最佳实践

### 1. 四个黄金指标

```go
// 1. 延迟（Latency）
httpRequestDuration.Observe(duration)

// 2. 流量（Traffic）
httpRequestsTotal.Inc()

// 3. 错误（Errors）
httpErrorsTotal.Inc()

// 4. 饱和度（Saturation）
cpuUsage.Set(usage)
memoryUsage.Set(usage)
```

### 2. 监控中间件

```go
func MonitoringMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        // 包装 ResponseWriter 以捕获状态码
        wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}
        
        // 调用下一个处理器
        next.ServeHTTP(wrapped, r)
        
        // 记录指标
        duration := time.Since(start).Seconds()
        httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
        httpRequestsTotal.WithLabelValues(
            r.Method,
            r.URL.Path,
            strconv.Itoa(wrapped.statusCode),
        ).Inc()
    })
}

type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}
```

### 3. 告警规则

```yaml
# alerts.yml
groups:
  - name: app_alerts
    rules:
      # 错误率 > 1%
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.01
        for: 5m
        annotations:
          summary: "High error rate detected"
      
      # 响应时间 > 1s
      - alert: HighLatency
        expr: histogram_quantile(0.95, http_request_duration_seconds) > 1
        for: 5m
        annotations:
          summary: "High latency detected"
      
      # CPU 使用率 > 80%
      - alert: HighCPUUsage
        expr: cpu_usage > 0.8
        for: 10m
        annotations:
          summary: "High CPU usage"
```

## 🔍 日志聚合

### 1. ELK Stack

```
应用 → Filebeat → Logstash → Elasticsearch → Kibana
```

**配置示例**：
```yaml
# filebeat.yml
filebeat.inputs:
  - type: log
    enabled: true
    paths:
      - /var/log/app/*.log
    json.keys_under_root: true

output.logstash:
  hosts: ["localhost:5044"]
```

### 2. Loki + Grafana

```
应用 → Promtail → Loki → Grafana
```

**优势**：轻量级，与 Prometheus 集成好

### 3. 云服务

- AWS CloudWatch
- Google Cloud Logging
- Azure Monitor

## 📊 可视化

### 1. Grafana Dashboard

```json
{
  "dashboard": {
    "title": "Go Application Metrics",
    "panels": [
      {
        "title": "Request Rate",
        "targets": [
          {
            "expr": "rate(http_requests_total[5m])"
          }
        ]
      },
      {
        "title": "Error Rate",
        "targets": [
          {
            "expr": "rate(http_requests_total{status=~\"5..\"}[5m])"
          }
        ]
      },
      {
        "title": "Latency P95",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, http_request_duration_seconds)"
          }
        ]
      }
    ]
  }
}
```

### 2. 关键指标

- **QPS**（每秒请求数）
- **错误率**（5xx 错误 / 总请求）
- **P50/P95/P99 延迟**
- **CPU/内存使用率**
- **Goroutine 数量**

## 🎓 完整示例

查看 `main.go` 获取完整的可运行代码，包括：
- ✅ 标准日志库使用
- ✅ 结构化日志实现
- ✅ 日志分级管理
- ✅ 指标收集器
- ✅ HTTP 监控示例

## 📚 扩展阅读

- [zap 文档](https://pkg.go.dev/go.uber.org/zap)
- [Prometheus Go Client](https://github.com/prometheus/client_golang)
- [Grafana 文档](https://grafana.com/docs/)
- [ELK Stack](https://www.elastic.co/elastic-stack)

---

**总结**：日志和监控是生产环境的眼睛和耳朵，是系统可观测性的基础。掌握结构化日志和 Prometheus 监控是 Go 高级工程师的必备技能。
