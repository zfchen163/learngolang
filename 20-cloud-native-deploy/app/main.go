package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

/*
云原生应用示例
Java 对比：类似 Spring Boot 应用
Go 优势：
1. 启动速度快（毫秒级）
2. 内存占用低（~20MB）
3. 单一二进制文件，易于部署
4. 原生支持容器化
*/

func main() {
	// 从环境变量读取配置
	port := getEnv("PORT", "8080")
	env := getEnv("ENV", "development")
	version := getEnv("VERSION", "1.0.0")

	log.Printf("Starting application...")
	log.Printf("Environment: %s", env)
	log.Printf("Version: %s", version)
	log.Printf("Port: %s", port)

	// 创建 Gin 路由
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// 健康检查端点（Kubernetes Liveness Probe）
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": version,
		})
	})

	// 就绪检查端点（Kubernetes Readiness Probe）
	router.GET("/readyz", func(c *gin.Context) {
		// 检查依赖服务是否就绪
		// 例如：数据库连接、Redis 连接等
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	// 指标端点（Prometheus）
	router.GET("/metrics", func(c *gin.Context) {
		// 暴露应用指标
		c.String(http.StatusOK, `
# HELP go_app_requests_total Total number of requests
# TYPE go_app_requests_total counter
go_app_requests_total 1000

# HELP go_app_request_duration_seconds Request duration in seconds
# TYPE go_app_request_duration_seconds histogram
go_app_request_duration_seconds_bucket{le="0.1"} 800
go_app_request_duration_seconds_bucket{le="0.5"} 950
go_app_request_duration_seconds_bucket{le="1.0"} 990
go_app_request_duration_seconds_bucket{le="+Inf"} 1000
go_app_request_duration_seconds_sum 450.5
go_app_request_duration_seconds_count 1000
`)
	})

	// 业务 API
	router.GET("/api/hello", func(c *gin.Context) {
		name := c.DefaultQuery("name", "World")
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Hello, %s!", name),
			"version": version,
			"env":     env,
		})
	})

	router.GET("/api/info", func(c *gin.Context) {
		hostname, _ := os.Hostname()
		c.JSON(http.StatusOK, gin.H{
			"hostname": hostname,
			"version":  version,
			"env":      env,
			"pid":      os.Getpid(),
		})
	})

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// 启动服务器
	go func() {
		log.Printf("Server listening on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// 给服务器 5 秒时间完成正在处理的请求
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

/*
云原生应用特性：

1. 12-Factor App 原则：
   ✅ 配置通过环境变量
   ✅ 无状态设计
   ✅ 优雅关闭
   ✅ 健康检查
   ✅ 日志输出到 stdout

2. Kubernetes 集成：
   ✅ Liveness Probe: /healthz
   ✅ Readiness Probe: /readyz
   ✅ Metrics: /metrics
   ✅ 优雅关闭（SIGTERM）

3. 可观测性：
   ✅ 结构化日志
   ✅ 指标暴露
   ✅ 健康检查
   ✅ 版本信息

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     特性        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 启动时间        │ 3-5 秒           │ 50-100 毫秒     │
│ 内存占用        │ 200-500 MB       │ 20-50 MB        │
│ 镜像大小        │ 200-500 MB       │ 10-50 MB        │
│ 部署文件        │ JAR + JVM        │ 单一二进制      │
│ 健康检查        │ Actuator         │ 自定义端点      │
│ 配置管理        │ application.yml  │ 环境变量        │
└─────────────────┴──────────────────┴─────────────────┘

运行方法：

# 本地运行
go run main.go

# 编译
go build -o app main.go

# 运行（带环境变量）
ENV=production VERSION=1.0.0 PORT=8080 ./app

# 测试健康检查
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
curl http://localhost:8080/metrics

# 测试 API
curl http://localhost:8080/api/hello?name=Go
curl http://localhost:8080/api/info

优雅关闭流程：
1. 接收 SIGTERM 信号
2. 停止接受新请求
3. 等待现有请求完成（最多 5 秒）
4. 关闭服务器
5. 清理资源

生产环境最佳实践：
1. 使用环境变量配置
2. 实现健康检查端点
3. 支持优雅关闭
4. 暴露指标端点
5. 结构化日志
6. 版本信息管理
*/
