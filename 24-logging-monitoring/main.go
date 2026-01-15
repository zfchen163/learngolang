package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

/*
日志与监控
Java 对比：类似 Log4j + Prometheus
Go 优势：
1. 结构化日志（zap/logrus）
2. 高性能日志库
3. Prometheus 原生集成
4. 简单的指标暴露

本示例演示：
1. 标准日志库
2. 结构化日志（简化版）
3. 日志分级
4. Prometheus 指标（概念）
5. 性能监控
*/

// Logger 简化的结构化日志
type Logger struct {
	level LogLevel
}

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// NewLogger 创建日志器
func NewLogger(level LogLevel) *Logger {
	return &Logger{level: level}
}

// Debug 调试日志
func (l *Logger) Debug(msg string, fields ...interface{}) {
	if l.level <= DEBUG {
		l.log("DEBUG", msg, fields...)
	}
}

// Info 信息日志
func (l *Logger) Info(msg string, fields ...interface{}) {
	if l.level <= INFO {
		l.log("INFO", msg, fields...)
	}
}

// Warn 警告日志
func (l *Logger) Warn(msg string, fields ...interface{}) {
	if l.level <= WARN {
		l.log("WARN", msg, fields...)
	}
}

// Error 错误日志
func (l *Logger) Error(msg string, fields ...interface{}) {
	if l.level <= ERROR {
		l.log("ERROR", msg, fields...)
	}
}

// log 内部日志方法
func (l *Logger) log(level, msg string, fields ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] %s: %s", timestamp, level, msg)
	if len(fields) > 0 {
		fmt.Printf(" %v", fields)
	}
	fmt.Println()
}

// Metrics 指标收集器（简化版）
type Metrics struct {
	requestCount   int64
	errorCount     int64
	requestLatency []time.Duration
}

// NewMetrics 创建指标收集器
func NewMetrics() *Metrics {
	return &Metrics{
		requestLatency: make([]time.Duration, 0),
	}
}

// RecordRequest 记录请求
func (m *Metrics) RecordRequest(duration time.Duration, isError bool) {
	m.requestCount++
	if isError {
		m.errorCount++
	}
	m.requestLatency = append(m.requestLatency, duration)
}

// GetStats 获取统计信息
func (m *Metrics) GetStats() string {
	avgLatency := time.Duration(0)
	if len(m.requestLatency) > 0 {
		total := time.Duration(0)
		for _, d := range m.requestLatency {
			total += d
		}
		avgLatency = total / time.Duration(len(m.requestLatency))
	}

	return fmt.Sprintf(
		"Requests: %d, Errors: %d, Avg Latency: %v",
		m.requestCount, m.errorCount, avgLatency,
	)
}

func main() {
	fmt.Println("=== 日志与监控 ===\n")

	// 1. 标准日志
	fmt.Println("1. 标准日志库")
	demoStandardLog()

	// 2. 结构化日志
	fmt.Println("\n2. 结构化日志")
	demoStructuredLog()

	// 3. 日志分级
	fmt.Println("\n3. 日志分级")
	demoLogLevels()

	// 4. 指标监控
	fmt.Println("\n4. 指标监控")
	demoMetrics()

	// 5. HTTP 监控
	fmt.Println("\n5. HTTP 监控示例")
	demoHTTPMonitoring()
}

// demoStandardLog 标准日志示例
func demoStandardLog() {
	// 设置日志格式
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("这是一条普通日志")
	log.Printf("用户 %s 登录成功", "Alice")

	// 设置输出到文件
	file, _ := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	defer file.Close()
	log.SetOutput(file)

	log.Println("这条日志会写入文件")
	log.SetOutput(os.Stdout) // 恢复到标准输出
}

// demoStructuredLog 结构化日志示例
func demoStructuredLog() {
	logger := NewLogger(INFO)

	logger.Info("应用启动", "version", "1.0.0", "port", 8080)
	logger.Debug("调试信息", "detail", "这条不会显示")
	logger.Warn("警告信息", "reason", "内存使用率高")
	logger.Error("错误信息", "error", "数据库连接失败")
}

// demoLogLevels 日志分级示例
func demoLogLevels() {
	// 生产环境：INFO 级别
	prodLogger := NewLogger(INFO)
	prodLogger.Debug("调试信息") // 不会输出
	prodLogger.Info("生产日志")

	// 开发环境：DEBUG 级别
	devLogger := NewLogger(DEBUG)
	devLogger.Debug("调试信息") // 会输出
	devLogger.Info("开发日志")
}

// demoMetrics 指标监控示例
func demoMetrics() {
	metrics := NewMetrics()

	// 模拟请求
	for i := 0; i < 10; i++ {
		start := time.Now()
		time.Sleep(time.Millisecond * time.Duration(10+i*5))
		duration := time.Since(start)

		isError := i%5 == 0 // 每 5 个请求一个错误
		metrics.RecordRequest(duration, isError)
	}

	fmt.Printf("  %s\n", metrics.GetStats())
}

// demoHTTPMonitoring HTTP 监控示例
func demoHTTPMonitoring() {
	logger := NewLogger(INFO)
	metrics := NewMetrics()

	http.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 记录请求
		logger.Info("收到请求",
			"method", r.Method,
			"path", r.URL.Path,
			"ip", r.RemoteAddr,
		)

		// 处理请求
		time.Sleep(50 * time.Millisecond)
		fmt.Fprintf(w, "Hello, World!")

		// 记录指标
		duration := time.Since(start)
		metrics.RecordRequest(duration, false)

		logger.Info("请求完成", "duration", duration)
	})

	// 指标端点
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "# 应用指标\n%s\n", metrics.GetStats())
	})

	fmt.Println("  HTTP 服务器示例（未启动）")
	fmt.Println("  启动: go run main.go")
	fmt.Println("  访问: curl http://localhost:8080/api/hello")
	fmt.Println("  指标: curl http://localhost:8080/metrics")
}

/*
日志最佳实践：

1. 使用结构化日志：
   ✅ logger.Info("user login", "userID", 123, "ip", "1.2.3.4")
   ❌ logger.Info("user 123 login from 1.2.3.4")

2. 合理的日志级别：
   - DEBUG: 调试信息（开发环境）
   - INFO: 重要信息（生产环境）
   - WARN: 警告信息
   - ERROR: 错误信息

3. 不要记录敏感信息：
   ❌ 密码、token、信用卡号

4. 使用日志轮转：
   - 按大小轮转
   - 按时间轮转
   - 保留历史日志

5. 集中式日志：
   - ELK Stack (Elasticsearch + Logstash + Kibana)
   - Loki + Grafana

监控最佳实践：

1. 四个黄金指标：
   - 延迟（Latency）
   - 流量（Traffic）
   - 错误（Errors）
   - 饱和度（Saturation）

2. Prometheus 指标类型：
   - Counter: 累计计数
   - Gauge: 当前值
   - Histogram: 分布统计
   - Summary: 分位数

3. 告警规则：
   - 错误率 > 1%
   - 响应时间 > 1s
   - CPU 使用率 > 80%
   - 内存使用率 > 90%

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 日志框架        │ Log4j/Logback    │ zap/logrus      │
│ 结构化日志      │ 需要配置         │ 原生支持        │
│ 性能            │ 中               │ 高（zap）       │
│ 监控            │ Micrometer       │ Prometheus      │
│ 指标暴露        │ Actuator         │ /metrics 端点   │
└─────────────────┴──────────────────┴─────────────────┘

推荐日志库：
1. zap - Uber 开源，性能最高
2. logrus - 功能丰富，易用
3. zerolog - 零分配，高性能

推荐监控工具：
1. Prometheus - 指标收集
2. Grafana - 可视化
3. Jaeger - 分布式追踪
4. ELK Stack - 日志聚合

生产环境配置：
// 使用 zap
import "go.uber.org/zap"

logger, _ := zap.NewProduction()
defer logger.Sync()

logger.Info("user login",
    zap.Int("userID", 123),
    zap.String("ip", "1.2.3.4"),
)

// 使用 Prometheus
import "github.com/prometheus/client_golang/prometheus"

requestCounter := prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total HTTP requests",
    },
    []string{"method", "path", "status"},
)
*/
