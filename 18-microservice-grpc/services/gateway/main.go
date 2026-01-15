package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	orderpb "github.com/example/microservice-grpc/proto/order"
	userpb "github.com/example/microservice-grpc/proto/user"
	"github.com/example/microservice-grpc/discovery"
	"github.com/example/microservice-grpc/middleware"
)

/*
API 网关
Java 对比：类似 Spring Cloud Gateway 或 Zuul
Go 优势：
1. 高性能：Gin 框架 QPS 可达 10w+
2. 低延迟：HTTP -> gRPC 转换开销小
3. 简单部署：单一二进制文件
*/

// Gateway API 网关
type Gateway struct {
	userClient  userpb.UserServiceClient
	orderClient orderpb.OrderServiceClient
}

// NewGateway 创建网关
func NewGateway(userClient userpb.UserServiceClient, orderClient orderpb.OrderServiceClient) *Gateway {
	return &Gateway{
		userClient:  userClient,
		orderClient: orderClient,
	}
}

// 用户相关 API

// GetUser 获取用户信息
func (g *Gateway) GetUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := g.userClient.GetUser(ctx, &userpb.GetUserRequest{UserId: userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":    resp.UserId,
		"name":       resp.Name,
		"email":      resp.Email,
		"created_at": resp.CreatedAt,
	})
}

// CreateUser 创建用户
func (g *Gateway) CreateUser(c *gin.Context) {
	var req struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := g.userClient.CreateUser(ctx, &userpb.CreateUserRequest{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": resp.UserId,
		"success": resp.Success,
		"message": resp.Message,
	})
}

// 订单相关 API

// CreateOrder 创建订单
func (g *Gateway) CreateOrder(c *gin.Context) {
	var req struct {
		UserID      int64   `json:"user_id" binding:"required"`
		ProductName string  `json:"product_name" binding:"required"`
		Amount      float64 `json:"amount" binding:"required"`
		Quantity    int32   `json:"quantity" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := g.orderClient.CreateOrder(ctx, &orderpb.CreateOrderRequest{
		UserId:      req.UserID,
		ProductName: req.ProductName,
		Amount:      req.Amount,
		Quantity:    req.Quantity,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": resp.OrderId,
		"success":  resp.Success,
		"message":  resp.Message,
	})
}

// GetOrder 获取订单详情
func (g *Gateway) GetOrder(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := g.orderClient.GetOrder(ctx, &orderpb.GetOrderRequest{OrderId: orderID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":     resp.OrderId,
		"user_id":      resp.UserId,
		"product_name": resp.ProductName,
		"amount":       resp.Amount,
		"quantity":     resp.Quantity,
		"status":       resp.Status,
		"created_at":   resp.CreatedAt,
		"user_name":    resp.UserName,
		"user_email":   resp.UserEmail,
	})
}

// GetUserOrders 获取用户的所有订单
func (g *Gateway) GetUserOrders(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := g.orderClient.GetUserOrders(ctx, &orderpb.GetUserOrdersRequest{UserId: userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	orders := make([]gin.H, 0, len(resp.Orders))
	for _, order := range resp.Orders {
		orders = append(orders, gin.H{
			"order_id":     order.OrderId,
			"product_name": order.ProductName,
			"amount":       order.Amount,
			"quantity":     order.Quantity,
			"status":       order.Status,
			"created_at":   order.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

func main() {
	const (
		gatewayPort = 8080
		consulAddr  = "localhost:8500"
	)

	// 1. 初始化 Jaeger
	tracer, closer, err := middleware.InitJaeger("api-gateway")
	if err != nil {
		log.Printf("[WARN] Init Jaeger failed: %v", err)
	} else {
		defer closer.Close()
		log.Printf("[INFO] Jaeger tracer initialized: %v", tracer)
	}

	// 2. 连接到后端服务
	var userServiceAddr, orderServiceAddr string

	registry, err := discovery.NewConsulRegistry(consulAddr)
	if err != nil {
		log.Printf("[WARN] Connect to Consul failed: %v", err)
		userServiceAddr = "localhost:50051"
		orderServiceAddr = "localhost:50052"
	} else {
		// 从 Consul 发现服务
		if addr, err := registry.GetServiceAddress("user-service"); err == nil {
			userServiceAddr = addr
		} else {
			userServiceAddr = "localhost:50051"
		}

		if addr, err := registry.GetServiceAddress("order-service"); err == nil {
			orderServiceAddr = addr
		} else {
			orderServiceAddr = "localhost:50052"
		}
	}

	log.Printf("[INFO] User service: %s", userServiceAddr)
	log.Printf("[INFO] Order service: %s", orderServiceAddr)

	// 3. 创建 gRPC 客户端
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

	orderConn, err := grpc.Dial(
		orderServiceAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			middleware.UnaryClientLoggingInterceptor(),
			middleware.UnaryClientTracingInterceptor(),
			middleware.UnaryClientBreakerInterceptor(),
		),
	)
	if err != nil {
		log.Fatalf("Failed to connect to order service: %v", err)
	}
	defer orderConn.Close()

	userClient := userpb.NewUserServiceClient(userConn)
	orderClient := orderpb.NewOrderServiceClient(orderConn)

	// 4. 创建网关
	gateway := NewGateway(userClient, orderClient)

	// 5. 设置 Gin 路由
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// CORS 中间件
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API 路由
	v1 := router.Group("/api/v1")
	{
		// 用户 API
		users := v1.Group("/users")
		{
			users.GET("/:id", gateway.GetUser)
			users.POST("", gateway.CreateUser)
		}

		// 订单 API
		orders := v1.Group("/orders")
		{
			orders.POST("", gateway.CreateOrder)
			orders.GET("/:id", gateway.GetOrder)
			orders.GET("/user/:user_id", gateway.GetUserOrders)
		}
	}

	// 6. 启动 HTTP 服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", gatewayPort),
		Handler: router,
	}

	go func() {
		log.Printf("[INFO] API Gateway listening on port %d", gatewayPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 7. 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down API Gateway...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("[INFO] API Gateway stopped")
}

/*
运行说明：

1. 启动所有服务：
   # Terminal 1: 用户服务
   go run services/user/main.go

   # Terminal 2: 订单服务
   go run services/order/main.go

   # Terminal 3: API 网关
   go run services/gateway/main.go

2. 测试 API：
   # 获取用户
   curl http://localhost:8080/api/v1/users/1

   # 创建用户
   curl -X POST http://localhost:8080/api/v1/users \
     -H "Content-Type: application/json" \
     -d '{"name":"David","email":"david@example.com"}'

   # 创建订单
   curl -X POST http://localhost:8080/api/v1/orders \
     -H "Content-Type: application/json" \
     -d '{"user_id":1,"product_name":"Laptop","amount":999.99,"quantity":1}'

   # 获取订单
   curl http://localhost:8080/api/v1/orders/1

   # 获取用户的所有订单
   curl http://localhost:8080/api/v1/orders/user/1

3. 查看链路追踪：
   http://localhost:16686

API 网关优势：
1. 统一入口：对外提供 RESTful API
2. 协议转换：HTTP -> gRPC
3. 服务聚合：一个请求调用多个后端服务
4. 熔断保护：防止级联故障
5. 链路追踪：完整的请求链路可视化
*/
