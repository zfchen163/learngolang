package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"log"
	"net/http"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

/*
API 聚合服务（BFF - Backend For Frontend）
生产级示例：聚合多个后端 API

功能：
1. 聚合多个 API 调用
2. 并发请求（goroutine）
3. 结果缓存
4. 错误处理
5. 数据转换

技术要点：
- goroutine 并发
- channel 收集结果
- 缓存策略
- 超时控制
*/

// APIConfig API 配置
type APIConfig struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Method  string `json:"method"`
	Timeout int    `json:"timeout"` // 秒
}

// APIResponse API 响应
type APIResponse struct {
	Name      string      `json:"name"`
	Data      interface{} `json:"data"`
	Status    string      `json:"status"` // success, error
	Error     string      `json:"error,omitempty"`
	Duration  int64       `json:"duration"` // 毫秒
}

// AggregatedResponse 聚合响应
type AggregatedResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data"`
	TotalTime int64                `json:"total_time"`
}

// Service 服务层
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// SaveRequest 保存请求记录
func (s *Service) SaveRequest(endpoint string, responseTime int64) {
	s.db.Exec("INSERT INTO api_requests (endpoint, response_time) VALUES (?, ?)", endpoint, responseTime)
}

// APIAggregator API 聚合器
type APIAggregator struct {
	configs []APIConfig
	cache   map[string]*CachedResponse
	mu      sync.RWMutex
}

// CachedResponse 缓存响应
type CachedResponse struct {
	Data      interface{}
	ExpiresAt time.Time
}

// NewAPIAggregator 创建聚合器
func NewAPIAggregator(configs []APIConfig) *APIAggregator {
	return &APIAggregator{
		configs: configs,
		cache:   make(map[string]*CachedResponse),
	}
}

// CallAPI 调用单个 API
func (a *APIAggregator) CallAPI(config APIConfig) APIResponse {
	start := time.Now()
	response := APIResponse{Name: config.Name}

	// 检查缓存
	a.mu.RLock()
	cached, exists := a.cache[config.Name]
	a.mu.RUnlock()

	if exists && cached.ExpiresAt.After(time.Now()) {
		response.Data = cached.Data
		response.Status = "success"
		response.Duration = time.Since(start).Milliseconds()
		return response
	}

	// 创建请求
	req, err := http.NewRequest(config.Method, config.URL, nil)
	if err != nil {
		response.Status = "error"
		response.Error = err.Error()
		return response
	}

	// 执行请求
	timeout := time.Duration(config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		response.Status = "error"
		response.Error = err.Error()
		return response
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		response.Status = "error"
		response.Error = err.Error()
		return response
	}

	// 解析 JSON
	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		response.Status = "error"
		response.Error = "JSON 解析失败"
		return response
	}

	response.Data = data
	response.Status = "success"
	response.Duration = time.Since(start).Milliseconds()

	// 缓存结果（5分钟）
	a.mu.Lock()
	a.cache[config.Name] = &CachedResponse{
		Data:      data,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	a.mu.Unlock()

	return response
}

// Aggregate 聚合多个 API
func (a *APIAggregator) Aggregate() AggregatedResponse {
	start := time.Now()
	results := make(chan APIResponse, len(a.configs))
	var wg sync.WaitGroup

	// 并发调用所有 API
	for _, config := range a.configs {
		wg.Add(1)
		go func(cfg APIConfig) {
			defer wg.Done()
			results <- a.CallAPI(cfg)
		}(config)
	}

	// 等待所有请求完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	aggregated := AggregatedResponse{
		Success: true,
		Data:    make(map[string]interface{}),
	}

	for result := range results {
		if result.Status == "error" {
			aggregated.Success = false
		}
		aggregated.Data[result.Name] = result
	}

	aggregated.TotalTime = time.Since(start).Milliseconds()
	return aggregated
}

func initDatabase(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS api_requests (
		id INT AUTO_INCREMENT PRIMARY KEY,
		endpoint VARCHAR(200) NOT NULL,
		response_time INT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_endpoint (endpoint),
		INDEX idx_created_at (created_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	_, err := db.Exec(sql)
	return err
}

// WebHandler Web处理器
type WebHandler struct {
	aggregator *APIAggregator
	tmpl       *template.Template
}

func NewWebHandler(aggregator *APIAggregator) (*WebHandler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, err
	}
	return &WebHandler{aggregator: aggregator, tmpl: tmpl}, nil
}

func (h *WebHandler) IndexPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.Execute(w, nil)
}

// APIHandler API处理器
type APIHandler struct {
	aggregator *APIAggregator
	service    *Service
}

func NewAPIHandler(aggregator *APIAggregator, service *Service) *APIHandler {
	return &APIHandler{aggregator: aggregator, service: service}
}

func (h *APIHandler) AggregateAPI(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	result := h.aggregator.Aggregate()
	duration := time.Since(start).Milliseconds()

	// 记录请求
	h.service.SaveRequest("aggregate", duration)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	// API 配置
	configs := []APIConfig{
		{Name: "user_service", URL: "https://httpbin.org/json", Method: "GET", Timeout: 5},
		{Name: "order_service", URL: "https://httpbin.org/uuid", Method: "GET", Timeout: 5},
		{Name: "product_service", URL: "https://httpbin.org/get", Method: "GET", Timeout: 5},
	}

	// 数据库连接（可选）
	dsn := "root:password@tcp(localhost:3306)/api_aggregator?charset=utf8mb4"
	db, _ := sql.Open("mysql", dsn)
	if db != nil {
		db.Ping()
		initDatabase(db)
		defer db.Close()
	}

	aggregator := NewAPIAggregator(configs)
	service := NewService(db)
	webHandler, _ := NewWebHandler(aggregator)
	apiHandler := NewAPIHandler(aggregator, service)

	r := mux.NewRouter()
	r.HandleFunc("/", webHandler.IndexPage)
	r.HandleFunc("/api/aggregate", apiHandler.AggregateAPI).Methods("GET")

	fmt.Println("API 聚合服务启动在 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

/*
测试方法：
1. go run main.go
2. 访问 http://localhost:8080
3. API: curl http://localhost:8080/api/aggregate

性能：
- 并发调用多个 API
- 5分钟缓存
- 总耗时 = 最慢的 API 响应时间

安装依赖：
go get github.com/go-sql-driver/mysql
go get github.com/gorilla/mux
*/
