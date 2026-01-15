# 20-cloud-native-deploy：云原生部署

> **面向 Java 工程师的 Go 云原生部署实战**

## 📋 项目概述

这是一个**完整的云原生部署方案**，包含：
- Docker 多阶段构建
- Kubernetes 完整配置（Deployment、Service、Ingress、HPA）
- Helm Chart 模板化部署
- Go Kubernetes Operator

## 🎯 学习目标

1. 掌握 Docker 多阶段构建
2. 学会 Kubernetes 资源配置
3. 了解 Helm Chart 使用
4. 掌握 Go 操作 Kubernetes API

## 📁 项目结构

```
20-cloud-native-deploy/
├── app/
│   └── main.go              # 示例应用
├── docker/
│   ├── Dockerfile           # 多阶段构建
│   └── docker-compose.yml   # 本地测试
├── kubernetes/
│   ├── deployment.yaml      # K8s 部署
│   ├── service.yaml         # K8s 服务
│   ├── configmap.yaml       # 配置管理
│   ├── secret.yaml          # 密钥管理
│   └── hpa.yaml             # 水平扩缩容
├── helm/
│   └── go-app/              # Helm Chart
│       ├── Chart.yaml
│       ├── values.yaml
│       └── templates/
├── operator/
│   └── k8s_client.go        # Go 操作 K8s API
└── README.md
```

## 🚀 快速开始

### 1. 本地运行应用

```bash
cd app
go run main.go

# 测试
curl http://localhost:8080/healthz
curl http://localhost:8080/api/hello
```

### 2. Docker 构建和运行

```bash
# 构建镜像
docker build -t go-app:1.0.0 -f docker/Dockerfile .

# 运行容器
docker run -d -p 8080:8080 \
  -e ENV=production \
  -e VERSION=1.0.0 \
  --name go-app \
  go-app:1.0.0

# 查看日志
docker logs -f go-app

# 测试
curl http://localhost:8080/healthz

# 停止和删除
docker stop go-app
docker rm go-app
```

### 3. Docker Compose 运行

```bash
# 启动所有服务
docker-compose -f docker/docker-compose.yml up -d

# 查看日志
docker-compose -f docker/docker-compose.yml logs -f

# 停止所有服务
docker-compose -f docker/docker-compose.yml down
```

### 4. Kubernetes 部署

```bash
# 创建命名空间
kubectl create namespace production

# 部署应用
kubectl apply -f kubernetes/configmap.yaml
kubectl apply -f kubernetes/secret.yaml
kubectl apply -f kubernetes/deployment.yaml
kubectl apply -f kubernetes/service.yaml
kubectl apply -f kubernetes/hpa.yaml

# 查看资源
kubectl get all -n production
kubectl get pods -n production
kubectl get svc -n production

# 查看日志
kubectl logs -f deployment/go-app -n production

# 端口转发（本地测试）
kubectl port-forward service/go-app 8080:80 -n production

# 测试
curl http://localhost:8080/api/hello

# 删除资源
kubectl delete -f kubernetes/ -n production
```

### 5. Helm 部署

```bash
# 验证 Chart
helm lint helm/go-app

# 查看渲染的模板
helm template go-app helm/go-app

# 安装 Chart
helm install go-app helm/go-app -n production --create-namespace

# 查看 Release
helm list -n production
helm get all go-app -n production

# 升级 Release
helm upgrade go-app helm/go-app -n production

# 回滚
helm rollback go-app 1 -n production

# 卸载
helm uninstall go-app -n production
```

### 6. Go Operator

```bash
# 安装依赖
cd operator
go mod init k8s-operator
go get k8s.io/client-go@latest
go get k8s.io/api@latest
go get k8s.io/apimachinery@latest

# 运行
go run k8s_client.go
```

## 📊 性能对比

### 镜像大小

| 技术栈 | 基础镜像 | 应用大小 | 总大小 |
|-------|---------|---------|--------|
| Java (Spring Boot) | openjdk:11-jre-slim (200MB) | JAR (50MB) | ~250MB |
| Go | scratch (0MB) | Binary (10MB) | ~10MB |

**优化效果**：镜像体积减少 **25 倍**

### 资源占用

| 指标 | Java | Go | 优化效果 |
|-----|------|-----|---------|
| 启动时间 | 3-5s | 50-100ms | **30-50 倍** |
| 内存占用 | 200-500MB | 20-50MB | **5-10 倍** |
| CPU 占用 | 0.5-1.0 核 | 0.1-0.3 核 | **3-5 倍** |

### 成本对比

假设：
- 单个 Pod：Java 需要 500MB 内存，Go 需要 50MB 内存
- 集群节点：32GB 内存

| 技术栈 | 单节点 Pod 数 | 总 Pod 数（10 节点） | 成本 |
|-------|-------------|-------------------|------|
| Java | 64 | 640 | 高 |
| Go | 640 | 6400 | 低（1/10） |

**成本优化**：相同资源可以运行 **10 倍** 的 Go 应用

## 🏗️ 架构设计

### 1. 12-Factor App 原则

✅ **配置**：通过环境变量管理
✅ **依赖**：显式声明（go.mod）
✅ **无状态**：不依赖本地存储
✅ **日志**：输出到 stdout
✅ **优雅关闭**：处理 SIGTERM 信号
✅ **端口绑定**：自包含服务
✅ **并发**：通过进程模型扩展
✅ **可丢弃性**：快速启动和关闭

### 2. Kubernetes 最佳实践

✅ **健康检查**：Liveness 和 Readiness Probe
✅ **资源限制**：Requests 和 Limits
✅ **自动扩缩容**：HPA
✅ **滚动更新**：零停机部署
✅ **配置管理**：ConfigMap 和 Secret
✅ **服务发现**：Service 和 DNS
✅ **监控指标**：Prometheus

### 3. 安全最佳实践

✅ **非 root 用户**：runAsNonRoot: true
✅ **只读文件系统**：readOnlyRootFilesystem: true
✅ **最小权限**：drop ALL capabilities
✅ **镜像扫描**：docker scan
✅ **Secret 管理**：Kubernetes Secret
✅ **网络策略**：NetworkPolicy

## 🔧 高级功能

### 1. 多环境部署

```bash
# 开发环境
helm install go-app helm/go-app \
  -f helm/go-app/values-dev.yaml \
  -n dev --create-namespace

# 预发布环境
helm install go-app helm/go-app \
  -f helm/go-app/values-staging.yaml \
  -n staging --create-namespace

# 生产环境
helm install go-app helm/go-app \
  -f helm/go-app/values-prod.yaml \
  -n production --create-namespace
```

### 2. 金丝雀发布

```yaml
# deployment-canary.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: go-app-canary
spec:
  replicas: 1  # 10% 流量
  template:
    metadata:
      labels:
        app: go-app
        version: v2  # 新版本
```

### 3. 蓝绿部署

```bash
# 部署绿色环境
kubectl apply -f deployment-green.yaml

# 测试绿色环境
kubectl port-forward deployment/go-app-green 8081:8080

# 切换流量
kubectl patch service go-app -p '{"spec":{"selector":{"version":"green"}}}'

# 删除蓝色环境
kubectl delete deployment go-app-blue
```

### 4. 自动扩缩容

```bash
# 查看 HPA 状态
kubectl get hpa go-app --watch

# 生成负载测试
kubectl run -it --rm load-generator \
  --image=busybox \
  --restart=Never \
  -- /bin/sh -c "while true; do wget -q -O- http://go-app; done"

# 观察扩容
kubectl get pods -w
```

## 📈 监控和可观测性

### 1. Prometheus 指标

应用暴露 `/metrics` 端点：

```
# HELP go_app_requests_total Total number of requests
# TYPE go_app_requests_total counter
go_app_requests_total 1000

# HELP go_app_request_duration_seconds Request duration in seconds
# TYPE go_app_request_duration_seconds histogram
go_app_request_duration_seconds_bucket{le="0.1"} 800
go_app_request_duration_seconds_sum 450.5
go_app_request_duration_seconds_count 1000
```

### 2. Grafana 仪表板

访问：http://localhost:3000（admin/admin）

导入仪表板：
- Go Application Dashboard
- Kubernetes Cluster Monitoring

### 3. 日志聚合

```bash
# 查看所有 Pod 日志
kubectl logs -f -l app=go-app

# 使用 stern（多 Pod 日志）
stern go-app -n production

# ELK Stack 集成
# Filebeat -> Elasticsearch -> Kibana
```

## 🎓 学习要点

1. **Docker 多阶段构建**：减小镜像体积
2. **Kubernetes 资源配置**：Deployment、Service、Ingress
3. **配置管理**：ConfigMap 和 Secret
4. **自动扩缩容**：HPA 根据 CPU/内存自动扩缩容
5. **Helm Chart**：模板化部署，多环境管理
6. **Go Operator**：使用 client-go 操作 Kubernetes

## 📚 扩展阅读

- [Kubernetes 官方文档](https://kubernetes.io/docs/)
- [Helm 官方文档](https://helm.sh/docs/)
- [client-go 文档](https://github.com/kubernetes/client-go)
- [12-Factor App](https://12factor.net/)

---

**总结**：这是一个完整的云原生部署方案，涵盖了 Docker、Kubernetes、Helm 和 Go Operator。通过这个示例，你可以掌握 Go 应用的云原生部署，并理解 Go 在云原生领域的优势。
