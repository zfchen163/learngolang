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
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	orderpb "github.com/example/microservice-grpc/proto/order"
	userpb "github.com/example/microservice-grpc/proto/user"
	"github.com/example/microservice-grpc/discovery"
	"github.com/example/microservice-grpc/middleware"
)

/*
订单微服务
演示：
1. 服务间调用（订单服务调用用户服务）
2. 链路追踪（Jaeger）
3. 熔断保护（Circuit Breaker）
*/

// OrderServer 订单服务实现
type OrderServer struct {
	orderpb.UnimplementedOrderServiceServer
	orders     map[int64]*orderpb.GetOrderResponse
	mu         sync.RWMutex
	userClient userpb.UserServiceClient
}

// NewOrderServer 创建订单服务
func NewOrderServer(userClient userpb.UserServiceClient) *OrderServer {
	// 初始化测试数据
	return &OrderServer{
		orders: map[int64]*orderpb.GetOrderResponse{
			1: {
				OrderId:     1,
				UserId:      1,
				ProductName: "Laptop",
				Amount:      999.99,
				Quantity:    1,
				Status:      "completed",
				CreatedAt:   time.Now().Unix(),
			},
			2: {
				OrderId:     2,
				UserId:      2,
				ProductName: "Mouse",
				Amount:      29.99,
				Quantity:    2,
				Status:      "pending",
				CreatedAt:   time.Now().Unix(),
			},
		},
		userClient: userClient,
	}
}

// CreateOrder 创建订单
func (s *OrderServer) CreateOrder(ctx context.Context, req *orderpb.CreateOrderRequest) (*orderpb.CreateOrderResponse, error) {
	log.Printf("[ORDER] CreateOrder called: user_id=%d, product=%s", req.UserId, req.ProductName)

	// 1. 调用用户服务验证用户是否存在
	userResp, err := s.userClient.GetUser(ctx, &userpb.GetUserRequest{UserId: req.UserId})
	if err != nil {
		log.Printf("[ORDER] Get user failed: %v", err)
		return &orderpb.CreateOrderResponse{
			Success: false,
			Message: fmt.Sprintf("User not found: %v", err),
		}, nil
	}

	log.Printf("[ORDER] User verified: %s (%s)", userResp.Name, userResp.Email)

	// 2. 创建订单
	s.mu.Lock()
	defer s.mu.Unlock()

	newID := int64(len(s.orders) + 1)
	order := &orderpb.GetOrderResponse{
		OrderId:     newID,
		UserId:      req.UserId,
		ProductName: req.ProductName,
		Amount:      req.Amount,
		Quantity:    req.Quantity,
		Status:      "pending",
		CreatedAt:   time.Now().Unix(),
		UserName:    userResp.Name,
		UserEmail:   userResp.Email,
	}

	s.orders[newID] = order

	return &orderpb.CreateOrderResponse{
		OrderId: newID,
		Success: true,
		Message: "Order created successfully",
	}, nil
}

// GetOrder 获取订单详情
func (s *OrderServer) GetOrder(ctx context.Context, req *orderpb.GetOrderRequest) (*orderpb.GetOrderResponse, error) {
	log.Printf("[ORDER] GetOrder called: order_id=%d", req.OrderId)

	s.mu.RLock()
	order, ok := s.orders[req.OrderId]
	s.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("order not found: %d", req.OrderId)
	}

	// 如果订单没有用户信息，从用户服务获取
	if order.UserName == "" {
		userResp, err := s.userClient.GetUser(ctx, &userpb.GetUserRequest{UserId: order.UserId})
		if err != nil {
			log.Printf("[ORDER] Get user failed: %v", err)
		} else {
			order.UserName = userResp.Name
			order.UserEmail = userResp.Email
		}
	}

	return order, nil
}

// GetUserOrders 获取用户的所有订单
func (s *OrderServer) GetUserOrders(ctx context.Context, req *orderpb.GetUserOrdersRequest) (*orderpb.GetUserOrdersResponse, error) {
	log.Printf("[ORDER] GetUserOrders called: user_id=%d", req.UserId)

	s.mu.RLock()
	defer s.mu.RUnlock()

	var orders []*orderpb.GetOrderResponse
	for _, order := range s.orders {
		if order.UserId == req.UserId {
			orders = append(orders, order)
		}
	}

	return &orderpb.GetUserOrdersResponse{Orders: orders}, nil
}

func main() {
	const (
		serviceName = "order-service"
		serviceID   = "order-service-1"
		port        = 50052
		consulAddr  = "localhost:8500"
	)

	// 1. 初始化 Jaeger 追踪
	tracer, closer, err := middleware.InitJaeger(serviceName)
	if err != nil {
		log.Printf("[WARN] Init Jaeger failed: %v", err)
	} else {
		defer closer.Close()
		log.Printf("[INFO] Jaeger tracer initialized: %v", tracer)
	}

	// 2. 连接用户服务
	var userServiceAddr string
	registry, err := discovery.NewConsulRegistry(consulAddr)
	if err != nil {
		log.Printf("[WARN] Connect to Consul failed: %v, using default address", err)
		userServiceAddr = "localhost:50051"
	} else {
		// 从 Consul 发现用户服务
		addr, err := registry.GetServiceAddress("user-service")
		if err != nil {
			log.Printf("[WARN] Discover user service failed: %v, using default address", err)
			userServiceAddr = "localhost:50051"
		} else {
			userServiceAddr = addr
		}
	}

	log.Printf("[INFO] Connecting to user service at: %s", userServiceAddr)

	// 3. 创建用户服务客户端（带中间件）
	userConn, err := grpc.Dial(
		userServiceAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			middleware.UnaryClientLoggingInterceptor(),
			middleware.UnaryClientTracingInterceptor(),
			middleware.UnaryClientBreakerInterceptor(),
		),
	)
	if err != nil {
		log.Fatalf("Failed to connect to user service: %v", err)
	}
	defer userConn.Close()

	userClient := userpb.NewUserServiceClient(userConn)

	// 4. 创建 gRPC 服务器
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.UnaryServerLoggingInterceptor(),
			middleware.UnaryServerTracingInterceptor(),
		),
	)

	// 5. 注册订单服务
	orderServer := NewOrderServer(userClient)
	orderpb.RegisterOrderServiceServer(server, orderServer)

	// 6. 注册健康检查
	healthServer := health.NewServer()
	healthServer.SetServingStatus(serviceName, grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	// 7. 启动服务器
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// 8. 注册到 Consul
	if registry != nil {
		err = registry.Register(serviceName, serviceID, "localhost", port, []string{"grpc", "order"})
		if err != nil {
			log.Printf("[WARN] Register to Consul failed: %v", err)
		}
	}

	// 9. 优雅关闭
	go func() {
		log.Printf("[INFO] Order service listening on port %d", port)
		if err := server.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down order service...")

	if registry != nil {
		registry.Deregister(serviceID)
	}

	server.GracefulStop()
	log.Println("[INFO] Order service stopped")
}

/*
运行说明：

1. 先启动用户服务：
   go run services/user/main.go

2. 再启动订单服务：
   go run services/order/main.go

3. 测试服务间调用（使用 grpcurl）：
   # 创建订单（会调用用户服务）
   grpcurl -plaintext -d '{"user_id":1,"product_name":"Laptop","amount":999.99,"quantity":1}' \
     localhost:50052 order.OrderService/CreateOrder

4. 查看链路追踪：
   打开 http://localhost:16686 查看 Jaeger UI

Go 微服务间调用优势：
1. gRPC 高性能：基于 HTTP/2，支持多路复用
2. Protocol Buffers：二进制序列化，比 JSON 更快更小
3. 链路追踪：自动传播 trace context
4. 熔断保护：防止级联故障
5. 服务发现：自动从 Consul 获取服务地址
*/
