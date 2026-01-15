# 18-microservice-grpc：完整微服务架构

> **面向 Java 工程师的 Go 微服务实战**

## 📋 项目概述

这是一个**生产级微服务架构**示例，包含：
- 3 个微服务：用户服务、订单服务、API 网关
- 服务注册与发现：Consul
- 分布式链路追踪：Jaeger
- 熔断降级：Circuit Breaker
- 高性能通信：gRPC + Protocol Buffers

## 🏗️ 架构图

```
┌─────────┐
│  Client │
└────┬────┘
     │ HTTP
     ▼
┌─────────────┐
│ API Gateway │ (Gin, Port 8080)
│  + Tracing  │
│  + Breaker  │
└──────┬──────┘
       │ gRPC
       ├──────────────┬──────────────┐
       ▼              ▼              ▼
┌──────────┐   ┌──────────┐   ┌──────────┐
│   User   │   │  Order   │   │  Consul  │
│ Service  │◄──│ Service  │   │ Registry │
│ :50051   │   │ :50052   │   │ :8500    │
└──────────┘   └──────────┘   └──────────┘
       │              │              │
       └──────────────┴──────────────┘
                      │
                      ▼
              ┌──────────────┐
              │    Jaeger    │
              │  Tracing UI  │
              │    :16686    │
              └──────────────┘
```

## 📁 项目结构

```
18-microservice-grpc/
├── proto/                    # Protocol Buffers 定义
│   ├── user.proto           # 用户服务接口
│   └── order.proto          # 订单服务接口
├── services/
│   ├── user/                # 用户微服务
│   │   └── main.go
│   ├── order/               # 订单微服务
│   │   └── main.go
│   └── gateway/             # API 网关
│       └── main.go
├── middleware/
│   ├── tracing.go           # Jaeger 链路追踪
│   ├── breaker.go           # 熔断器
│   └── logging.go           # 日志中间件
├── discovery/
│   └── consul.go            # Consul 服务发现
└── README.md
```

## 🚀 快速开始

### 1. 安装依赖

```bash
# 进入项目目录
cd 18-microservice-grpc

# 安装 Go 依赖
go mod init github.com/example/microservice-grpc
go get google.golang.org/grpc@latest
go get google.golang.org/protobuf@latest
go get github.com/gin-gonic/gin@latest
go get github.com/hashicorp/consul/api@latest
go get github.com/uber/jaeger-client-go@latest
go get github.com/opentracing/opentracing-go@latest
go get github.com/sony/gobreaker@latest
```

### 2. 生成 protobuf 代码

```bash
# 安装 protoc 编译器
# macOS
brew install protobuf

# Linux
# apt-get install -y protobuf-compiler

# 安装 Go 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 生成代码
cd proto
protoc --go_out=. --go-grpc_out=. user.proto order.proto
cd ..
```

### 3. 启动基础设施（可选）

```bash
# 启动 Consul（服务注册与发现）
docker run -d --name=consul \
  -p 8500:8500 \
  consul agent -dev -ui -client=0.0.0.0

# 启动 Jaeger（链路追踪）
docker run -d --name=jaeger \
  -p 6831:6831/udp \
  -p 16686:16686 \
  jaegertracing/all-in-one:latest
```

### 4. 启动微服务

```bash
# Terminal 1: 用户服务
go run services/user/main.go

# Terminal 2: 订单服务
go run services/order/main.go

# Terminal 3: API 网关
go run services/gateway/main.go
```

### 5. 测试 API

```bash
# 健康检查
curl http://localhost:8080/health

# 获取用户
curl http://localhost:8080/api/v1/users/1

# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'

# 创建订单（会调用用户服务）
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"product_name":"Laptop","amount":999.99,"quantity":1}'

# 获取订单详情
curl http://localhost:8080/api/v1/orders/1

# 获取用户的所有订单
curl http://localhost:8080/api/v1/orders/user/1
```

## 🔍 功能演示

### 1. 服务注册与发现

访问 Consul UI：http://localhost:8500

你会看到：
- `user-service`
- `order-service`

每个服务都有健康检查状态。

### 2. 分布式链路追踪

访问 Jaeger UI：http://localhost:16686

1. 选择服务：`api-gateway`
2. 点击 "Find Traces"
3. 查看完整的请求链路：
   ```
   api-gateway
   └── order-service
       └── user-service
   ```

### 3. 熔断保护

模拟用户服务故障：
```bash
# 停止用户服务
# Ctrl+C 停止 Terminal 1

# 创建订单（会触发熔断）
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"product_name":"Laptop","amount":999.99,"quantity":1}'

# 连续失败 5 次后，熔断器打开
# 后续请求会快速失败，不再调用用户服务
```

## 💡 核心技术点

### 1. gRPC vs REST

| 特性 | gRPC | REST |
|-----|------|------|
| 协议 | HTTP/2 | HTTP/1.1 |
| 序列化 | Protobuf（二进制） | JSON（文本） |
| 性能 | 高（~10x） | 中 |
| 流式传输 | 支持 | 不支持 |
| 浏览器支持 | 需要代理 | 原生支持 |

### 2. 服务发现

**Java 对比**：
```java
// Spring Cloud Consul
@EnableDiscoveryClient
public class UserService {
    @Autowired
    private DiscoveryClient discoveryClient;
}
```

**Go 实现**：
```go
// 直接使用 Consul API
registry.Register("user-service", "user-1", "localhost", 50051, tags)
address, _ := registry.GetServiceAddress("user-service")
```

### 3. 链路追踪

**Java 对比**：
```java
// Spring Cloud Sleuth
@Autowired
private Tracer tracer;

Span span = tracer.nextSpan().name("operation");
```

**Go 实现**：
```go
// OpenTracing + Jaeger
span := tracer.StartSpan("operation")
defer span.Finish()
```

### 4. 熔断器

**Java 对比**：
```java
// Hystrix
@HystrixCommand(fallbackMethod = "fallback")
public User getUser(Long id) { ... }
```

**Go 实现**：
```go
// gobreaker
cb := gobreaker.NewCircuitBreaker(settings)
result, err := cb.Execute(func() (interface{}, error) {
    return callService()
})
```

## 🎯 Go 微服务优势

### 1. 性能对比

| 指标 | Go 微服务 | Java 微服务 |
|-----|----------|------------|
| 启动时间 | ~50ms | ~3-5s |
| 内存占用 | ~20MB | ~200MB |
| QPS | 50k+ | 20k+ |
| 镜像大小 | ~10MB | ~200MB |

### 2. 并发模型

**Java**：
```java
// Thread Pool
ExecutorService executor = Executors.newFixedThreadPool(100);
executor.submit(() -> handleRequest());
```

**Go**：
```go
// Goroutine（轻量级线程）
go handleRequest() // 只需 2KB 内存
```

### 3. 部署优势

**Java**：
- 需要 JVM
- 多个 JAR 文件
- 复杂的依赖管理

**Go**：
- 单一二进制文件
- 无运行时依赖
- 跨平台编译

```bash
# 编译为单一可执行文件
GOOS=linux GOARCH=amd64 go build -o user-service services/user/main.go

# 创建最小镜像（~10MB）
FROM scratch
COPY user-service /
CMD ["/user-service"]
```

## 📊 性能测试

```bash
# 安装 wrk
brew install wrk

# 测试 API 网关
wrk -t4 -c100 -d30s http://localhost:8080/api/v1/users/1

# 典型结果：
# Requests/sec: 50000+
# Latency: p50=2ms, p99=10ms
```

## 🔧 生产环境优化

### 1. 连接池配置

```go
// gRPC 连接池
conn, _ := grpc.Dial(
    address,
    grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
    grpc.WithKeepaliveParams(keepalive.ClientParameters{
        Time:    10 * time.Second,
        Timeout: 3 * time.Second,
    }),
)
```

### 2. 超时控制

```go
// 每个请求都应设置超时
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

resp, err := client.GetUser(ctx, req)
```

### 3. 限流

```go
// 使用 rate limiter
limiter := rate.NewLimiter(1000, 100) // 1000 QPS, burst 100

if !limiter.Allow() {
    return errors.New("rate limit exceeded")
}
```

## 🎓 学习要点

1. **gRPC 通信**：高性能服务间调用
2. **服务发现**：动态服务注册与发现
3. **链路追踪**：分布式请求追踪
4. **熔断降级**：防止级联故障
5. **API 网关**：统一入口，协议转换

## 📚 扩展阅读

- [gRPC 官方文档](https://grpc.io/docs/languages/go/)
- [Consul 服务发现](https://www.consul.io/)
- [Jaeger 链路追踪](https://www.jaegertracing.io/)
- [微服务设计模式](https://microservices.io/patterns/)

## 🤔 常见问题

**Q: 为什么不用 REST？**
A: gRPC 基于 HTTP/2 和 Protobuf，性能是 REST+JSON 的 5-10 倍，更适合服务间通信。

**Q: 生产环境如何部署？**
A: 使用 Kubernetes + Docker，每个服务独立部署，通过 Service Mesh（如 Istio）管理。

**Q: 如何实现负载均衡？**
A: gRPC 客户端内置负载均衡，配合 Consul 服务发现，自动实现轮询/随机等策略。

---

**总结**：这是一个完整的微服务架构示例，涵盖了生产环境的核心组件。通过这个示例，你可以理解 Go 在微服务领域的优势，以及如何构建高性能、高可用的分布式系统。
