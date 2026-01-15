package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

/*
===========================================
Demo 20: Kubernetes 云原生部署（企业级）
===========================================

核心功能：
1. Docker 容器化
2. Kubernetes 部署
3. 健康检查（Liveness/Readiness）
4. 配置管理（ConfigMap/Secret）
5. 服务发现（Service）
6. 自动扩缩容（HPA）
7. 滚动更新
8. 优雅关闭

Go vs Java 云原生优势：
1. 镜像大小：~10MB vs ~200MB+
2. 启动时间：毫秒级 vs 秒级
3. 内存占用：~50MB vs ~500MB+
4. 资源利用：更高的 Pod 密度
*/

// ============================================
// 应用配置
// ============================================

type Config struct {
	AppName     string `json:"app_name"`
	Port        string `json:"port"`
	Environment string `json:"environment"`
	Version     string `json:"version"`
	
	// 从环境变量读取
	DBHost     string `json:"db_host"`
	DBPort     string `json:"db_port"`
	RedisHost  string `json:"redis_host"`
	RedisPort  string `json:"redis_port"`
}

// LoadConfig 加载配置（从环境变量）
func LoadConfig() *Config {
	return &Config{
		AppName:     getEnv("APP_NAME", "go-k8s-demo"),
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		Version:     getEnv("VERSION", "1.0.0"),
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "3306"),
		RedisHost:   getEnv("REDIS_HOST", "localhost"),
		RedisPort:   getEnv("REDIS_PORT", "6379"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// ============================================
// HTTP 服务器
// ============================================

type Server struct {
	config *Config
	server *http.Server
	ready  bool // Readiness 状态
}

func NewServer(config *Config) *Server {
	return &Server{
		config: config,
		ready:  false,
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	mux := http.NewServeMux()
	
	// 业务接口
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/api/info", s.handleInfo)
	
	// Kubernetes 健康检查接口
	mux.HandleFunc("/health/live", s.handleLiveness)   // 存活探针
	mux.HandleFunc("/health/ready", s.handleReadiness) // 就绪探针
	
	// Prometheus 监控接口
	mux.HandleFunc("/metrics", s.handleMetrics)
	
	s.server = &http.Server{
		Addr:    ":" + s.config.Port,
		Handler: mux,
	}
	
	// 模拟初始化（数据库连接等）
	go s.initialize()
	
	log.Printf("✓ Server starting on port %s", s.config.Port)
	return s.server.ListenAndServe()
}

// Shutdown 优雅关闭
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Server shutting down gracefully...")
	s.ready = false // 标记为不可用
	
	// 等待一段时间，让 K8s 更新 Endpoints
	time.Sleep(2 * time.Second)
	
	return s.server.Shutdown(ctx)
}

// initialize 初始化（模拟数据库连接等）
func (s *Server) initialize() {
	log.Println("Initializing application...")
	
	// 模拟初始化延迟
	time.Sleep(3 * time.Second)
	
	s.ready = true
	log.Println("✓ Application ready")
}

// ============================================
// HTTP 处理函数
// ============================================

// handleRoot 根路径
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"message":     "Welcome to Go Kubernetes Demo",
		"app":         s.config.AppName,
		"version":     s.config.Version,
		"environment": s.config.Environment,
		"timestamp":   time.Now().Unix(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleInfo 应用信息
func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	
	info := map[string]interface{}{
		"app":         s.config.AppName,
		"version":     s.config.Version,
		"environment": s.config.Environment,
		"hostname":    hostname,
		"config": map[string]string{
			"db_host":    s.config.DBHost,
			"db_port":    s.config.DBPort,
			"redis_host": s.config.RedisHost,
			"redis_port": s.config.RedisPort,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// handleLiveness 存活探针（Liveness Probe）
// 用途：检测容器是否存活，失败则重启 Pod
func (s *Server) handleLiveness(w http.ResponseWriter, r *http.Request) {
	// 简单返回 200，表示进程存活
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// handleReadiness 就绪探针（Readiness Probe）
// 用途：检测容器是否就绪，失败则从 Service 移除
func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	if !s.ready {
		// 未就绪，返回 503
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("Not Ready"))
		return
	}
	
	// 检查依赖服务（数据库、Redis 等）
	if err := s.checkDependencies(); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(fmt.Sprintf("Dependencies not ready: %v", err)))
		return
	}
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ready"))
}

// checkDependencies 检查依赖服务
func (s *Server) checkDependencies() error {
	// 实际应该检查数据库、Redis 等连接
	// 这里简化处理
	return nil
}

// handleMetrics Prometheus 监控指标
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// 实际应该使用 prometheus client
	metrics := `# HELP go_k8s_demo_requests_total Total requests
# TYPE go_k8s_demo_requests_total counter
go_k8s_demo_requests_total 1234

# HELP go_k8s_demo_request_duration_seconds Request duration
# TYPE go_k8s_demo_request_duration_seconds histogram
go_k8s_demo_request_duration_seconds_sum 123.45
go_k8s_demo_request_duration_seconds_count 1000
`
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(metrics))
}

// ============================================
// 主函数
// ============================================

func main() {
	log.Println("=== Go Kubernetes 云原生部署 ===")
	
	// 加载配置
	config := LoadConfig()
	log.Printf("✓ Config loaded: %s v%s (%s)", config.AppName, config.Version, config.Environment)
	
	// 创建服务器
	server := NewServer(config)
	
	// 启动服务器（goroutine）
	go func() {
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()
	
	// 等待中断信号（优雅关闭）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}
	
	log.Println("✓ Server stopped gracefully")
}

/*
===========================================
Dockerfile 示例
===========================================

# 多阶段构建
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .

# 静态编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# 最小化镜像
FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]

# 镜像大小：~10MB
# Java 镜像：~200MB+

===========================================
Kubernetes Deployment 示例
===========================================

apiVersion: apps/v1
kind: Deployment
metadata:
  name: go-k8s-demo
  labels:
    app: go-k8s-demo
spec:
  replicas: 3
  selector:
    matchLabels:
      app: go-k8s-demo
  template:
    metadata:
      labels:
        app: go-k8s-demo
    spec:
      containers:
      - name: go-k8s-demo
        image: go-k8s-demo:1.0.0
        ports:
        - containerPort: 8080
        
        # 环境变量（从 ConfigMap）
        env:
        - name: APP_NAME
          valueFrom:
            configMapKeyRef:
              name: app-config
              key: app_name
        - name: ENVIRONMENT
          value: "production"
        
        # 环境变量（从 Secret）
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: password
        
        # 资源限制
        resources:
          requests:
            memory: "64Mi"    # Go: 64MB vs Java: 512MB+
            cpu: "100m"
          limits:
            memory: "128Mi"
            cpu: "200m"
        
        # 存活探针
        livenessProbe:
          httpGet:
            path: /health/live
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
          timeoutSeconds: 3
          failureThreshold: 3
        
        # 就绪探针
        readinessProbe:
          httpGet:
            path: /health/ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        
        # 优雅关闭
        lifecycle:
          preStop:
            exec:
              command: ["/bin/sh", "-c", "sleep 15"]

---
apiVersion: v1
kind: Service
metadata:
  name: go-k8s-demo
spec:
  selector:
    app: go-k8s-demo
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer

---
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
data:
  app_name: "go-k8s-demo"
  environment: "production"

---
apiVersion: v1
kind: Secret
metadata:
  name: db-secret
type: Opaque
data:
  password: cGFzc3dvcmQxMjM=  # base64 encoded

===========================================
HPA 自动扩缩容
===========================================

apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: go-k8s-demo-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: go-k8s-demo
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80

===========================================
部署命令
===========================================

1. 构建 Docker 镜像：
   docker build -t go-k8s-demo:1.0.0 .

2. 推送到镜像仓库：
   docker tag go-k8s-demo:1.0.0 registry.example.com/go-k8s-demo:1.0.0
   docker push registry.example.com/go-k8s-demo:1.0.0

3. 部署到 Kubernetes：
   kubectl apply -f deployment.yaml

4. 查看状态：
   kubectl get pods
   kubectl get svc
   kubectl logs -f <pod-name>

5. 滚动更新：
   kubectl set image deployment/go-k8s-demo go-k8s-demo=go-k8s-demo:1.1.0

6. 回滚：
   kubectl rollout undo deployment/go-k8s-demo

7. 扩容：
   kubectl scale deployment go-k8s-demo --replicas=5

===========================================
Helm Chart 示例
===========================================

# Chart.yaml
apiVersion: v2
name: go-k8s-demo
description: A Helm chart for Go K8s Demo
version: 1.0.0
appVersion: "1.0.0"

# values.yaml
replicaCount: 3

image:
  repository: go-k8s-demo
  tag: "1.0.0"
  pullPolicy: IfNotPresent

service:
  type: LoadBalancer
  port: 80

resources:
  requests:
    memory: "64Mi"
    cpu: "100m"
  limits:
    memory: "128Mi"
    cpu: "200m"

autoscaling:
  enabled: true
  minReplicas: 3
  maxReplicas: 10
  targetCPUUtilizationPercentage: 70

# 安装：
# helm install go-k8s-demo ./go-k8s-demo

===========================================
CI/CD Pipeline 示例（GitLab CI）
===========================================

stages:
  - build
  - test
  - deploy

variables:
  DOCKER_IMAGE: registry.example.com/go-k8s-demo

build:
  stage: build
  script:
    - docker build -t $DOCKER_IMAGE:$CI_COMMIT_SHA .
    - docker push $DOCKER_IMAGE:$CI_COMMIT_SHA

test:
  stage: test
  script:
    - go test -v ./...
    - go test -race ./...

deploy:
  stage: deploy
  script:
    - kubectl set image deployment/go-k8s-demo go-k8s-demo=$DOCKER_IMAGE:$CI_COMMIT_SHA
    - kubectl rollout status deployment/go-k8s-demo
  only:
    - master

===========================================
Go vs Java 云原生对比
===========================================

镜像大小：
- Go: ~10MB (alpine)
- Java: ~200MB+ (openjdk)

启动时间：
- Go: ~10ms
- Java: ~3s

内存占用：
- Go: ~50MB
- Java: ~500MB+

Pod 密度：
- Go: 10x+ 更高
- Java: 基准

资源成本：
- Go: 节省 80%+
- Java: 基准

冷启动：
- Go: 无预热
- Java: 需要 JIT 预热

*/
