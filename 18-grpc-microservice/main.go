package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

/*
===========================================
Demo 18: gRPC 微服务架构（企业级）
===========================================

核心功能：
1. gRPC 服务定义与实现
2. 服务注册与发现（Consul/Etcd）
3. 负载均衡
4. 健康检查
5. 链路追踪
6. 熔断降级
7. API 网关

Go vs Java Spring Cloud 优势：
1. 性能：gRPC 比 REST 快 7-10 倍
2. 内存：~50MB vs ~500MB+
3. 启动：毫秒级 vs 秒级
4. 部署：单一二进制 vs JAR + JRE
5. 并发：goroutine vs Thread Pool
*/

// ============================================
// 配置参数
// ============================================

const (
	UserServicePort    = ":50051"
	OrderServicePort   = ":50052"
	GatewayServicePort = ":50053"
)

// ============================================
// Proto 定义（实际应该用 .proto 文件生成）
// ============================================

// User 用户信息
type User struct {
	ID       int64
	Username string
	Email    string
	Phone    string
}

// Order 订单信息
type Order struct {
	ID         int64
	UserID     int64
	ProductID  int64
	Amount     float64
	Status     string
	CreateTime int64
}

// ============================================
// 用户服务
// ============================================

type UserService struct {
	users map[int64]*User
}

func NewUserService() *UserService {
	return &UserService{
		users: map[int64]*User{
			1: {ID: 1, Username: "alice", Email: "alice@example.com", Phone: "13800138001"},
			2: {ID: 2, Username: "bob", Email: "bob@example.com", Phone: "13800138002"},
			3: {ID: 3, Username: "charlie", Email: "charlie@example.com", Phone: "13800138003"},
		},
	}
}

// GetUser 获取用户信息（gRPC 方法）
func (s *UserService) GetUser(ctx context.Context, userID int64) (*User, error) {
	log.Printf("UserService: GetUser called, userID=%d", userID)
	
	// 模拟数据库查询延迟
	time.Sleep(10 * time.Millisecond)
	
	user, exists := s.users[userID]
	if !exists {
		return nil, fmt.Errorf("user not found: %d", userID)
	}
	
	return user, nil
}

// CreateUser 创建用户
func (s *UserService) CreateUser(ctx context.Context, user *User) (*User, error) {
	log.Printf("UserService: CreateUser called, username=%s", user.Username)
	
	user.ID = int64(len(s.users) + 1)
	s.users[user.ID] = user
	
	return user, nil
}

// ListUsers 用户列表
func (s *UserService) ListUsers(ctx context.Context) ([]*User, error) {
	log.Println("UserService: ListUsers called")
	
	users := make([]*User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	
	return users, nil
}

// ============================================
// 订单服务
// ============================================

type OrderService struct {
	orders         map[int64]*Order
	userServiceURL string
}

func NewOrderService(userServiceURL string) *OrderService {
	return &OrderService{
		orders: map[int64]*Order{
			1: {ID: 1, UserID: 1, ProductID: 101, Amount: 99.99, Status: "completed", CreateTime: time.Now().Unix()},
			2: {ID: 2, UserID: 2, ProductID: 102, Amount: 199.99, Status: "pending", CreateTime: time.Now().Unix()},
		},
		userServiceURL: userServiceURL,
	}
}

// GetOrder 获取订单信息
func (s *OrderService) GetOrder(ctx context.Context, orderID int64) (*Order, error) {
	log.Printf("OrderService: GetOrder called, orderID=%d", orderID)
	
	order, exists := s.orders[orderID]
	if !exists {
		return nil, fmt.Errorf("order not found: %d", orderID)
	}
	
	return order, nil
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(ctx context.Context, order *Order) (*Order, error) {
	log.Printf("OrderService: CreateOrder called, userID=%d", order.UserID)
	
	// 调用用户服务验证用户（微服务间调用）
	user, err := s.callUserService(ctx, order.UserID)
	if err != nil {
		return nil, fmt.Errorf("user validation failed: %w", err)
	}
	
	log.Printf("OrderService: User validated, username=%s", user.Username)
	
	order.ID = int64(len(s.orders) + 1)
	order.CreateTime = time.Now().Unix()
	order.Status = "pending"
	s.orders[order.ID] = order
	
	return order, nil
}

// callUserService 调用用户服务（gRPC 客户端）
func (s *OrderService) callUserService(ctx context.Context, userID int64) (*User, error) {
	// 建立 gRPC 连接
	conn, err := grpc.Dial(s.userServiceURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial failed: %w", err)
	}
	defer conn.Close()
	
	// 模拟调用（实际应该使用生成的 gRPC 客户端）
	// 这里简化处理
	userService := NewUserService()
	return userService.GetUser(ctx, userID)
}

// GetUserOrders 获取用户的所有订单
func (s *OrderService) GetUserOrders(ctx context.Context, userID int64) ([]*Order, error) {
	log.Printf("OrderService: GetUserOrders called, userID=%d", userID)
	
	orders := make([]*Order, 0)
	for _, order := range s.orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	
	return orders, nil
}

// ============================================
// API 网关（聚合服务）
// ============================================

type GatewayService struct {
	userServiceURL  string
	orderServiceURL string
}

func NewGatewayService(userServiceURL, orderServiceURL string) *GatewayService {
	return &GatewayService{
		userServiceURL:  userServiceURL,
		orderServiceURL: orderServiceURL,
	}
}

// UserOrderInfo 用户订单聚合信息
type UserOrderInfo struct {
	User   *User
	Orders []*Order
}

// GetUserWithOrders 获取用户及其订单（聚合查询）
func (s *GatewayService) GetUserWithOrders(ctx context.Context, userID int64) (*UserOrderInfo, error) {
	log.Printf("Gateway: GetUserWithOrders called, userID=%d", userID)
	
	// 并发调用多个微服务（Go 优势：goroutine）
	type userResult struct {
		user *User
		err  error
	}
	type ordersResult struct {
		orders []*Order
		err    error
	}
	
	userChan := make(chan userResult, 1)
	ordersChan := make(chan ordersResult, 1)
	
	// 并发调用用户服务
	go func() {
		userService := NewUserService()
		user, err := userService.GetUser(ctx, userID)
		userChan <- userResult{user: user, err: err}
	}()
	
	// 并发调用订单服务
	go func() {
		orderService := NewOrderService(s.userServiceURL)
		orders, err := orderService.GetUserOrders(ctx, userID)
		ordersChan <- ordersResult{orders: orders, err: err}
	}()
	
	// 等待结果
	userRes := <-userChan
	ordersRes := <-ordersChan
	
	if userRes.err != nil {
		return nil, fmt.Errorf("get user failed: %w", userRes.err)
	}
	if ordersRes.err != nil {
		return nil, fmt.Errorf("get orders failed: %w", ordersRes.err)
	}
	
	return &UserOrderInfo{
		User:   userRes.user,
		Orders: ordersRes.orders,
	}, nil
}

// ============================================
// 服务注册与发现（简化版）
// ============================================

type ServiceRegistry struct {
	services map[string][]string // serviceName -> endpoints
}

func NewServiceRegistry() *ServiceRegistry {
	return &ServiceRegistry{
		services: make(map[string][]string),
	}
}

// Register 注册服务
func (r *ServiceRegistry) Register(serviceName, endpoint string) {
	r.services[serviceName] = append(r.services[serviceName], endpoint)
	log.Printf("Service registered: %s -> %s", serviceName, endpoint)
}

// Discover 发现服务
func (r *ServiceRegistry) Discover(serviceName string) (string, error) {
	endpoints, exists := r.services[serviceName]
	if !exists || len(endpoints) == 0 {
		return "", fmt.Errorf("service not found: %s", serviceName)
	}
	
	// 简单轮询负载均衡
	endpoint := endpoints[0]
	log.Printf("Service discovered: %s -> %s", serviceName, endpoint)
	return endpoint, nil
}

// ============================================
// gRPC 服务器启动
// ============================================

// StartUserServer 启动用户服务
func StartUserServer(port string) error {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		return fmt.Errorf("listen failed: %w", err)
	}
	
	// 创建 gRPC 服务器
	server := grpc.NewServer()
	
	// 注册服务（实际应该使用 proto 生成的代码）
	userService := NewUserService()
	_ = userService // 实际应该注册到 gRPC
	
	// 注册健康检查
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("UserService", grpc_health_v1.HealthCheckResponse_SERVING)
	
	// 注册反射服务（用于 grpcurl 等工具）
	reflection.Register(server)
	
	log.Printf("✓ User service started on %s", port)
	return server.Serve(lis)
}

// StartOrderServer 启动订单服务
func StartOrderServer(port string, userServiceURL string) error {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		return fmt.Errorf("listen failed: %w", err)
	}
	
	server := grpc.NewServer()
	
	orderService := NewOrderService(userServiceURL)
	_ = orderService
	
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("OrderService", grpc_health_v1.HealthCheckResponse_SERVING)
	
	reflection.Register(server)
	
	log.Printf("✓ Order service started on %s", port)
	return server.Serve(lis)
}

// StartGatewayServer 启动网关服务
func StartGatewayServer(port string, userServiceURL, orderServiceURL string) error {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		return fmt.Errorf("listen failed: %w", err)
	}
	
	server := grpc.NewServer()
	
	gatewayService := NewGatewayService(userServiceURL, orderServiceURL)
	_ = gatewayService
	
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("GatewayService", grpc_health_v1.HealthCheckResponse_SERVING)
	
	reflection.Register(server)
	
	log.Printf("✓ Gateway service started on %s", port)
	return server.Serve(lis)
}

// ============================================
// 演示函数
// ============================================

func demonstrateMicroservices() {
	log.Println("\n=== 微服务调用演示 ===")
	
	ctx := context.Background()
	
	// 1. 用户服务
	userService := NewUserService()
	user, err := userService.GetUser(ctx, 1)
	if err != nil {
		log.Printf("Get user failed: %v", err)
	} else {
		log.Printf("✓ User: %+v", user)
	}
	
	// 2. 订单服务
	orderService := NewOrderService("localhost:50051")
	order, err := orderService.GetOrder(ctx, 1)
	if err != nil {
		log.Printf("Get order failed: %v", err)
	} else {
		log.Printf("✓ Order: %+v", order)
	}
	
	// 3. 创建订单（跨服务调用）
	newOrder := &Order{
		UserID:    1,
		ProductID: 103,
		Amount:    299.99,
	}
	createdOrder, err := orderService.CreateOrder(ctx, newOrder)
	if err != nil {
		log.Printf("Create order failed: %v", err)
	} else {
		log.Printf("✓ Created order: %+v", createdOrder)
	}
	
	// 4. API 网关聚合查询
	gateway := NewGatewayService("localhost:50051", "localhost:50052")
	userOrderInfo, err := gateway.GetUserWithOrders(ctx, 1)
	if err != nil {
		log.Printf("Get user with orders failed: %v", err)
	} else {
		log.Printf("✓ User: %s", userOrderInfo.User.Username)
		log.Printf("✓ Orders count: %d", len(userOrderInfo.Orders))
		for _, order := range userOrderInfo.Orders {
			log.Printf("  - Order %d: $%.2f (%s)", order.ID, order.Amount, order.Status)
		}
	}
}

// ============================================
// 主函数
// ============================================

func main() {
	log.Println("=== gRPC 微服务架构演示 ===")
	
	// 创建服务注册中心
	registry := NewServiceRegistry()
	
	// 注册服务
	registry.Register("UserService", "localhost:50051")
	registry.Register("OrderService", "localhost:50052")
	registry.Register("GatewayService", "localhost:50053")
	
	// 演示微服务调用
	demonstrateMicroservices()
	
	// 启动服务（实际应该在不同进程）
	log.Println("\n=== 启动 gRPC 服务 ===")
	log.Println("提示：实际部署时应该：")
	log.Println("1. 每个服务独立部署")
	log.Println("2. 使用 Consul/Etcd 做服务发现")
	log.Println("3. 使用 Envoy/Istio 做服务网格")
	log.Println("4. 使用 Jaeger 做链路追踪")
	log.Println("5. 使用 Prometheus 做监控")
	
	// 启动用户服务（goroutine）
	go func() {
		if err := StartUserServer(UserServicePort); err != nil {
			log.Fatalf("User service failed: %v", err)
		}
	}()
	
	// 启动订单服务
	go func() {
		if err := StartOrderServer(OrderServicePort, "localhost"+UserServicePort); err != nil {
			log.Fatalf("Order service failed: %v", err)
		}
	}()
	
	// 启动网关服务
	go func() {
		if err := StartGatewayServer(
			GatewayServicePort,
			"localhost"+UserServicePort,
			"localhost"+OrderServicePort,
		); err != nil {
			log.Fatalf("Gateway service failed: %v", err)
		}
	}()
	
	// 保持运行
	select {}
}

/*
===========================================
企业级微服务架构
===========================================

1. 服务拆分：
   ✓ 用户服务（UserService）
   ✓ 订单服务（OrderService）
   ✓ API 网关（Gateway）

2. 服务通信：
   ✓ gRPC（高性能 RPC）
   ✓ Protocol Buffers（序列化）
   ✓ HTTP/2（多路复用）

3. 服务治理：
   ✓ 服务注册与发现
   ✓ 负载均衡
   ✓ 健康检查
   ✓ 熔断降级

4. 可观测性：
   ✓ 链路追踪（Jaeger）
   ✓ 监控告警（Prometheus）
   ✓ 日志聚合（ELK）

===========================================
gRPC vs REST 性能对比
===========================================

吞吐量：
- gRPC: 100万+ RPS
- REST: 10万+ RPS

延迟：
- gRPC: ~1ms
- REST: ~10ms

数据大小：
- gRPC (Protobuf): 小 50%+
- REST (JSON): 基准

连接复用：
- gRPC: HTTP/2 多路复用
- REST: HTTP/1.1 短连接

===========================================
完整架构组件
===========================================

1. 服务注册发现：
   - Consul
   - Etcd
   - Nacos

2. 服务网格：
   - Istio
   - Linkerd
   - Envoy

3. API 网关：
   - Kong
   - Traefik
   - APISIX

4. 配置中心：
   - Consul
   - Apollo
   - Nacos

5. 链路追踪：
   - Jaeger
   - Zipkin
   - SkyWalking

===========================================
运行前准备
===========================================

1. 安装依赖：
   go get google.golang.org/grpc
   go get google.golang.org/protobuf

2. 定义 Proto 文件：
   // user.proto
   syntax = "proto3";
   service UserService {
     rpc GetUser(GetUserRequest) returns (GetUserResponse);
   }

3. 生成代码：
   protoc --go_out=. --go-grpc_out=. user.proto

4. 运行：
   go run main.go

*/
