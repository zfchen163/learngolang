package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

/*
===========================================
Demo 13: Gin Web 服务器（生产级）
===========================================

Go vs Java Spring Boot 优势：
1. 启动速度：毫秒级 vs 秒级
2. 内存占用：~30MB vs ~200MB+
3. 性能：单机 QPS 10万+ vs 5万+
4. 部署：单一二进制 vs JAR + JRE
5. 并发：goroutine vs Thread Pool

应用场景：
- RESTful API 服务
- 微服务后端
- 管理后台
- 数据接口
*/

// ============================================
// 配置参数
// ============================================

const (
	ServerPort = ":8080"
	DSN        = "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true&charset=utf8mb4"
)

// ============================================
// 数据模型
// ============================================

type User struct {
	ID        int64     `json:"id" db:"id"`
	Username  string    `json:"username" db:"username" binding:"required,min=3,max=20"`
	Email     string    `json:"email" db:"email" binding:"required,email"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
}

type UpdateUserRequest struct {
	Username string `json:"username" binding:"omitempty,min=3,max=20"`
	Email    string `json:"email" binding:"omitempty,email"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ============================================
// 数据库服务
// ============================================

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) Create(req *CreateUserRequest) (*User, error) {
	query := `INSERT INTO users (username, email, created_at, updated_at) VALUES (?, ?, ?, ?)`
	result, err := s.db.Exec(query, req.Username, req.Email, time.Now(), time.Now())
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *UserService) GetByID(id int64) (*User, error) {
	query := `SELECT id, username, email, created_at, updated_at FROM users WHERE id = ?`
	user := &User{}
	err := s.db.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) List(page, pageSize int) ([]*User, error) {
	offset := (page - 1) * pageSize
	query := `SELECT id, username, email, created_at, updated_at FROM users ORDER BY id DESC LIMIT ? OFFSET ?`
	rows, err := s.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (s *UserService) Update(id int64, req *UpdateUserRequest) error {
	query := `UPDATE users SET username = ?, email = ?, updated_at = ? WHERE id = ?`
	result, err := s.db.Exec(query, req.Username, req.Email, time.Now(), id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (s *UserService) Delete(id int64) error {
	query := `DELETE FROM users WHERE id = ?`
	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

// ============================================
// HTTP 处理器
// ============================================

type UserHandler struct {
	service *UserService
}

func NewUserHandler(service *UserService) *UserHandler {
	return &UserHandler{service: service}
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: err.Error(),
		})
		return
	}

	user, err := h.service.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "success",
		Data:    user,
	})
}

// GetUser 获取用户
func (h *UserHandler) GetUser(c *gin.Context) {
	var id int64
	if err := c.ShouldBindUri(&struct {
		ID int64 `uri:"id" binding:"required,min=1"`
	}{ID: id}); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: err.Error(),
		})
		return
	}

	// 从 URI 参数获取 ID
	c.ShouldBindUri(&struct {
		ID int64 `uri:"id"`
	}{ID: id})

	user, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    user,
	})
}

// ListUsers 用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
	page := 1
	pageSize := 10

	if p, ok := c.GetQuery("page"); ok {
		fmt.Sscanf(p, "%d", &page)
	}
	if ps, ok := c.GetQuery("page_size"); ok {
		fmt.Sscanf(ps, "%d", &pageSize)
	}

	users, err := h.service.List(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    users,
	})
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser(c *gin.Context) {
	var id int64
	c.ShouldBindUri(&struct {
		ID int64 `uri:"id"`
	}{ID: id})

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: err.Error(),
		})
		return
	}

	if err := h.service.Update(id, &req); err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
	})
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	var id int64
	c.ShouldBindUri(&struct {
		ID int64 `uri:"id"`
	}{ID: id})

	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
	})
}

// ============================================
// 中间件
// ============================================

// Logger 日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		log.Printf("[%s] %s %d %v", method, path, statusCode, latency)
	}
}

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// ============================================
// 路由设置
// ============================================

func SetupRouter(handler *UserHandler) *gin.Engine {
	// 生产模式
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(Logger())
	r.Use(CORS())

	// 静态文件
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// 首页
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// API 路由
	api := r.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("", handler.CreateUser)
			users.GET("", handler.ListUsers)
			users.GET("/:id", handler.GetUser)
			users.PUT("/:id", handler.UpdateUser)
			users.DELETE("/:id", handler.DeleteUser)
		}

		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status": "ok",
				"time":   time.Now().Format(time.RFC3339),
			})
		})
	}

	return r
}

// ============================================
// 数据库初始化
// ============================================

func InitDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", DSN)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// 创建表
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) NOT NULL UNIQUE,
		email VARCHAR(100) NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		INDEX idx_username (username)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`
	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	log.Println("✓ Database initialized")
	return db, nil
}

// ============================================
// 主函数
// ============================================

func main() {
	// 初始化数据库
	db, err := InitDB()
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer db.Close()

	// 创建服务和处理器
	service := NewUserService(db)
	handler := NewUserHandler(service)

	// 设置路由
	router := SetupRouter(handler)

	// 启动服务器
	log.Printf("✓ Server starting on %s", ServerPort)
	log.Printf("✓ Visit http://localhost%s", ServerPort)
	if err := router.Run(ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

/*
===========================================
生产环境最佳实践
===========================================

1. 性能优化：
   - 使用 gin.ReleaseMode
   - 连接池配置
   - 使用缓存（Redis）
   - 数据库索引

2. 安全性：
   - 参数验证（binding）
   - SQL 注入防护
   - CORS 配置
   - 认证授权（JWT）

3. 可观测性：
   - 日志记录
   - 监控指标
   - 链路追踪
   - 健康检查

4. 高可用：
   - 优雅关闭
   - 错误恢复
   - 限流熔断
   - 负载均衡

===========================================
Go vs Spring Boot 性能对比
===========================================

启动时间：
- Go Gin: ~10ms
- Spring Boot: ~3-5s

内存占用：
- Go Gin: ~30MB
- Spring Boot: ~200MB+

QPS（单机）：
- Go Gin: 100,000+
- Spring Boot: 50,000+

并发连接：
- Go: 数万个 goroutine
- Java: 数百个线程

===========================================
运行前准备
===========================================

1. 安装依赖：
   go get github.com/gin-gonic/gin
   go get github.com/go-sql-driver/mysql

2. 创建目录：
   mkdir -p templates static

3. 创建 HTML 文件（见下方）

4. 运行：
   go run main.go

5. 测试 API：
   curl http://localhost:8080/api/v1/health
   curl -X POST http://localhost:8080/api/v1/users \
     -H "Content-Type: application/json" \
     -d '{"username":"alice","email":"alice@example.com"}'

*/
