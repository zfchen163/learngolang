package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

/*
并发 URL 状态检测器
生产级示例：同时检测上百个网站可用性

功能：
1. 批量添加 URL
2. 并发检测（goroutine + channel）
3. 状态记录到数据库
4. 实时监控
5. 统计报告

技术要点：
- goroutine 并发
- channel 通信
- worker pool 模式
- 数据库批量写入
*/

// URL 网址模型
type URL struct {
	ID          int       `json:"id"`
	URL         string    `json:"url"`
	Status      string    `json:"status"`      // up, down, timeout
	StatusCode  int       `json:"status_code"` // HTTP 状态码
	ResponseTime int64    `json:"response_time"` // 响应时间（毫秒）
	LastCheck   time.Time `json:"last_check"`
	CheckCount  int       `json:"check_count"`
}

// CheckResult 检测结果
type CheckResult struct {
	URL         string
	Status      string
	StatusCode  int
	ResponseTime int64
	Error       error
}

// Service 服务层
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// AddURL 添加 URL
func (s *Service) AddURL(url string) error {
	query := `INSERT INTO urls (url, status, check_count) VALUES (?, 'pending', 0) 
			  ON DUPLICATE KEY UPDATE url=url`
	_, err := s.db.Exec(query, url)
	return err
}

// UpdateURLStatus 更新 URL 状态
func (s *Service) UpdateURLStatus(result *CheckResult) error {
	query := `UPDATE urls SET status=?, status_code=?, response_time=?, 
			  last_check=NOW(), check_count=check_count+1 WHERE url=?`
	_, err := s.db.Exec(query, result.Status, result.StatusCode, result.ResponseTime, result.URL)
	return err
}

// ListURLs 列出所有 URL
func (s *Service) ListURLs() ([]URL, error) {
	rows, err := s.db.Query(`SELECT id, url, status, status_code, response_time, 
		last_check, check_count FROM urls ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []URL
	for rows.Next() {
		var u URL
		rows.Scan(&u.ID, &u.URL, &u.Status, &u.StatusCode, &u.ResponseTime, &u.LastCheck, &u.CheckCount)
		urls = append(urls, u)
	}
	return urls, nil
}

// GetStats 获取统计信息
func (s *Service) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var total, up, down, timeout int
	s.db.QueryRow("SELECT COUNT(*) FROM urls").Scan(&total)
	s.db.QueryRow("SELECT COUNT(*) FROM urls WHERE status='up'").Scan(&up)
	s.db.QueryRow("SELECT COUNT(*) FROM urls WHERE status='down'").Scan(&down)
	s.db.QueryRow("SELECT COUNT(*) FROM urls WHERE status='timeout'").Scan(&timeout)

	stats["total"] = total
	stats["up"] = up
	stats["down"] = down
	stats["timeout"] = timeout
	stats["uptime_rate"] = float64(up) / float64(total) * 100

	return stats, nil
}

// URLChecker URL 检测器
type URLChecker struct {
	service    *Service
	workers    int
	urlChan    chan string
	resultChan chan *CheckResult
	wg         sync.WaitGroup
}

// NewURLChecker 创建检测器
func NewURLChecker(service *Service, workers int) *URLChecker {
	return &URLChecker{
		service:    service,
		workers:    workers,
		urlChan:    make(chan string, 100),
		resultChan: make(chan *CheckResult, 100),
	}
}

// CheckURL 检测单个 URL
func (c *URLChecker) CheckURL(url string) *CheckResult {
	start := time.Now()
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	result := &CheckResult{
		URL:         url,
		ResponseTime: time.Since(start).Milliseconds(),
	}

	if err != nil {
		result.Status = "down"
		result.StatusCode = 0
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		result.Status = "up"
	} else {
		result.Status = "down"
	}

	return result
}

// Worker 工作协程
func (c *URLChecker) Worker() {
	defer c.wg.Done()
	for url := range c.urlChan {
		result := c.CheckURL(url)
		c.resultChan <- result
	}
}

// Start 启动检测器
func (c *URLChecker) Start() {
	// 启动工作协程
	for i := 0; i < c.workers; i++ {
		c.wg.Add(1)
		go c.Worker()
	}

	// 结果处理协程
	go func() {
		for result := range c.resultChan {
			c.service.UpdateURLStatus(result)
		}
	}()
}

// CheckURLs 检测 URL 列表
func (c *URLChecker) CheckURLs(urls []string) {
	for _, url := range urls {
		c.urlChan <- url
	}
	close(c.urlChan)
	c.wg.Wait()
	close(c.resultChan)
}

// BatchCheck 批量检测所有 URL
func (c *URLChecker) BatchCheck() error {
	urls, err := c.service.ListURLs()
	if err != nil {
		return err
	}

	urlStrings := make([]string, len(urls))
	for i, u := range urls {
		urlStrings[i] = u.URL
	}

	c.CheckURLs(urlStrings)
	return nil
}

func initDatabase(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS urls (
		id INT AUTO_INCREMENT PRIMARY KEY,
		url VARCHAR(500) UNIQUE NOT NULL,
		status ENUM('pending', 'up', 'down', 'timeout') DEFAULT 'pending',
		status_code INT DEFAULT 0,
		response_time INT DEFAULT 0,
		last_check TIMESTAMP NULL,
		check_count INT DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_status (status),
		INDEX idx_last_check (last_check)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	if _, err := db.Exec(sql); err != nil {
		return err
	}

	// 插入测试 URL
	testURLs := []string{
		"https://www.google.com",
		"https://www.github.com",
		"https://www.stackoverflow.com",
		"https://httpbin.org/status/200",
		"https://httpbin.org/status/404",
	}

	for _, url := range testURLs {
		db.Exec("INSERT IGNORE INTO urls (url) VALUES (?)", url)
	}

	return nil
}

// WebHandler Web处理器
type WebHandler struct {
	service *Service
	tmpl    *template.Template
}

func NewWebHandler(service *Service) (*WebHandler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, err
	}
	return &WebHandler{service: service, tmpl: tmpl}, nil
}

func (h *WebHandler) IndexPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.Execute(w, nil)
}

// APIHandler API处理器
type APIHandler struct {
	service     *Service
	urlChecker  *URLChecker
}

func NewAPIHandler(service *Service) *APIHandler {
	checker := NewURLChecker(service, 50) // 50 个并发 worker
	checker.Start()
	return &APIHandler{service: service, urlChecker: checker}
}

func (h *APIHandler) AddURLAPI(w http.ResponseWriter, r *http.Request) {
	url := r.FormValue("url")
	if err := h.service.AddURL(url); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (h *APIHandler) ListURLsAPI(w http.ResponseWriter, r *http.Request) {
	urls, err := h.service.ListURLs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": urls})
}

func (h *APIHandler) CheckAllAPI(w http.ResponseWriter, r *http.Request) {
	go h.urlChecker.BatchCheck()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "检测已启动"})
}

func (h *APIHandler) GetStatsAPI(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": stats})
}

func main() {
	dsn := "root:password@tcp(localhost:3306)/url_checker?charset=utf8mb4&parseTime=True"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := initDatabase(db); err != nil {
		log.Fatal(err)
	}

	service := NewService(db)
	webHandler, _ := NewWebHandler(service)
	apiHandler := NewAPIHandler(service)

	r := mux.NewRouter()
	r.HandleFunc("/", webHandler.IndexPage)
	r.HandleFunc("/api/urls", apiHandler.AddURLAPI).Methods("POST")
	r.HandleFunc("/api/urls", apiHandler.ListURLsAPI).Methods("GET")
	r.HandleFunc("/api/check-all", apiHandler.CheckAllAPI).Methods("POST")
	r.HandleFunc("/api/stats", apiHandler.GetStatsAPI).Methods("GET")

	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println("支持并发检测上百个 URL")
	log.Fatal(http.ListenAndServe(":8080", r))
}

/*
测试方法：
1. 启动 MySQL
2. go run main.go
3. 访问 http://localhost:8080
4. 添加 URL -> 批量检测 -> 查看统计

性能：
- 50 个并发 worker
- 可同时检测上百个 URL
- 响应时间 < 10秒

安装依赖：
go get github.com/go-sql-driver/mysql
go get github.com/gorilla/mux
*/
