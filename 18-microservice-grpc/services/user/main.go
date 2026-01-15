package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	pb "github.com/example/microservice-grpc/proto/user"
	"github.com/example/microservice-grpc/discovery"
	"github.com/example/microservice-grpc/middleware"
)

/*
用户微服务
Java 对比：类似 Spring Boot + Spring Cloud 的微服务
Go 优势：
1. 启动速度快（毫秒级 vs Java 的秒级）
2. 内存占用低（~20MB vs Java 的 ~200MB）
3. 原生支持高并发（goroutine vs Thread）
*/

// UserServer 用户服务实现
type UserServer struct {
	pb.UnimplementedUserServiceServer
	users map[int64]*pb.GetUserResponse
	mu    sync.RWMutex
}

// NewUserServer 创建用户服务
func NewUserServer() *UserServer {
	// 初始化一些测试数据
	return &UserServer{
		users: map[int64]*pb.GetUserResponse{
			1: {UserId: 1, Name: "Alice", Email: "alice@example.com", CreatedAt: time.Now().Unix()},
			2: {UserId: 2, Name: "Bob", Email: "bob@example.com", CreatedAt: time.Now().Unix()},
			3: {UserId: 3, Name: "Charlie", Email: "charlie@example.com", CreatedAt: time.Now().Unix()},
		},
	}
}

// GetUser 获取用户信息
func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	log.Printf("[USER] GetUser called: user_id=%d", req.UserId)

	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[req.UserId]
	if !ok {
		return nil, fmt.Errorf("user not found: %d", req.UserId)
	}

	// 模拟数据库查询延迟
	time.Sleep(50 * time.Millisecond)

	return user, nil
}

// CreateUser 创建用户
func (s *UserServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	log.Printf("[USER] CreateUser called: name=%s, email=%s", req.Name, req.Email)

	s.mu.Lock()
	defer s.mu.Unlock()

	// 生成新用户 ID
	newID := int64(len(s.users) + 1)

	user := &pb.GetUserResponse{
		UserId:    newID,
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now().Unix(),
	}

	s.users[newID] = user

	return &pb.CreateUserResponse{
		UserId:  newID,
		Success: true,
		Message: "User created successfully",
	}, nil
}

// GetUsers 批量获取用户
func (s *UserServer) GetUsers(ctx context.Context, req *pb.GetUsersRequest) (*pb.GetUsersResponse, error) {
	log.Printf("[USER] GetUsers called: user_ids=%v", req.UserIds)

	s.mu.RLock()
	defer s.mu.RUnlock()

	var users []*pb.GetUserResponse
	for _, id := range req.UserIds {
		if user, ok := s.users[id]; ok {
			users = append(users, user)
		}
	}

	return &pb.GetUsersResponse{Users: users}, nil
}

func main() {
	const (
		serviceName = "user-service"
		serviceID   = "user-service-1"
		port        = 50051
		consulAddr  = "localhost:8500"
	)

	// 1. 初始化 Jaeger 追踪
	tracer, closer, err := middleware.InitJaeger(serviceName)
	if err != nil {
		log.Printf("[WARN] Init Jaeger failed: %v (continue without tracing)", err)
	} else {
		defer closer.Close()
		log.Printf("[INFO] Jaeger tracer initialized: %v", tracer)
	}

	// 2. 创建 gRPC 服务器（带中间件）
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.UnaryServerLoggingInterceptor(),
			middleware.UnaryServerTracingInterceptor(),
		),
	)

	// 3. 注册用户服务
	userServer := NewUserServer()
	pb.RegisterUserServiceServer(server, userServer)

	// 4. 注册健康检查服务
	healthServer := health.NewServer()
	healthServer.SetServingStatus(serviceName, grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	// 5. 启动 gRPC 服务器
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// 6. 注册到 Consul
	registry, err := discovery.NewConsulRegistry(consulAddr)
	if err != nil {
		log.Printf("[WARN] Connect to Consul failed: %v (continue without service discovery)", err)
	} else {
		err = registry.Register(serviceName, serviceID, "localhost", port, []string{"grpc", "user"})
		if err != nil {
			log.Printf("[WARN] Register to Consul failed: %v", err)
		}
	}

	// 7. 优雅关闭
	go func() {
		log.Printf("[INFO] User service listening on port %d", port)
		if err := server.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// 8. 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down user service...")

	// 9. 从 Consul 注销
	if registry != nil {
		registry.Deregister(serviceID)
	}

	// 10. 停止 gRPC 服务器
	server.GracefulStop()
	log.Println("[INFO] User service stopped")
}

/*
运行说明：

1. 启动 Consul（可选）：
   docker run -d -p 8500:8500 consul agent -dev -ui -client=0.0.0.0

2. 启动 Jaeger（可选）：
   docker run -d -p 6831:6831/udp -p 16686:16686 jaegertracing/all-in-one:latest

3. 生成 protobuf 代码：
   cd proto
   protoc --go_out=. --go-grpc_out=. user.proto

4. 运行用户服务：
   go run services/user/main.go

5. 查看服务：
   - Consul UI: http://localhost:8500
   - Jaeger UI: http://localhost:16686

Go 微服务优势总结：
1. 轻量级：单个服务内存占用 ~20MB（Java ~200MB）
2. 快速启动：毫秒级（Java 秒级）
3. 原生并发：goroutine 轻量级线程
4. 简单部署：单一二进制文件，无需 JVM
5. 高性能：原生支持 gRPC，性能优于 HTTP/REST
*/
