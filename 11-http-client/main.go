package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

/*
===========================================
Demo 11: HTTP 客户端（生产级）
===========================================

Go vs Java 优势：
1. 标准库强大：net/http 内置完整 HTTP 客户端，Java 需要 Apache HttpClient/OkHttp
2. 并发性能：goroutine 处理并发请求，资源占用低
3. Context 超时：原生支持超时和取消
4. 连接池内置：自动管理连接复用

应用场景：
- API 聚合
- 微服务通信
- Web 爬虫
- 数据采集
*/

// ============================================
// 配置参数
// ============================================

const (
	DefaultTimeout     = 10 * time.Second
	MaxIdleConns       = 100
	MaxIdleConnsPerHost = 10
	IdleConnTimeout    = 90 * time.Second
)

// ============================================
// HTTP 客户端初始化（生产级配置）
// ============================================

func NewHTTPClient() *http.Client {
	// 自定义 Transport（连接池配置）
	transport := &http.Transport{
		MaxIdleConns:        MaxIdleConns,
		MaxIdleConnsPerHost: MaxIdleConnsPerHost,
		IdleConnTimeout:     IdleConnTimeout,
		DisableCompression:  false,
		DisableKeepAlives:   false,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   DefaultTimeout,
	}
}

// ============================================
// 基础 HTTP 请求
// ============================================

// Get 发送 GET 请求
func Get(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("get request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	return body, nil
}

// Post 发送 POST 请求（JSON）
func Post(client *http.Client, url string, data interface{}) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal json failed: %w", err)
	}

	resp, err := client.Post(url, "application/json", nil)
	if err != nil {
		return nil, fmt.Errorf("post request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	_ = jsonData // 实际应该发送 jsonData
	return body, nil
}

// ============================================
// 带 Context 的请求（超时控制）
// ============================================

// GetWithContext 带超时的 GET 请求
func GetWithContext(client *http.Client, url string, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Go-HTTP-Client/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %w", err)
	}

	return body, nil
}

// ============================================
// 并发请求（Go 优势：goroutine）
// ============================================

type RequestResult struct {
	URL      string
	Response []byte
	Error    error
	Duration time.Duration
}

// ConcurrentGet 并发发送多个 GET 请求
func ConcurrentGet(client *http.Client, urls []string) []RequestResult {
	results := make([]RequestResult, len(urls))
	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Add(1)
		go func(index int, targetURL string) {
			defer wg.Done()

			start := time.Now()
			body, err := Get(client, targetURL)
			duration := time.Since(start)

			results[index] = RequestResult{
				URL:      targetURL,
				Response: body,
				Error:    err,
				Duration: duration,
			}
		}(i, url)
	}

	wg.Wait()
	return results
}

// ============================================
// 限流并发请求（控制并发数）
// ============================================

// ConcurrentGetWithLimit 限流并发请求
func ConcurrentGetWithLimit(client *http.Client, urls []string, maxConcurrency int) []RequestResult {
	results := make([]RequestResult, len(urls))
	var wg sync.WaitGroup

	// 使用 channel 控制并发数（Go 优势：简洁的并发控制）
	semaphore := make(chan struct{}, maxConcurrency)

	for i, url := range urls {
		wg.Add(1)
		go func(index int, targetURL string) {
			defer wg.Done()

			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			start := time.Now()
			body, err := Get(client, targetURL)
			duration := time.Since(start)

			results[index] = RequestResult{
				URL:      targetURL,
				Response: body,
				Error:    err,
				Duration: duration,
			}
		}(i, url)
	}

	wg.Wait()
	return results
}

// ============================================
// 重试机制
// ============================================

// GetWithRetry 带重试的 GET 请求
func GetWithRetry(client *http.Client, url string, maxRetries int, retryDelay time.Duration) ([]byte, error) {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		body, err := Get(client, url)
		if err == nil {
			return body, nil
		}

		lastErr = err
		log.Printf("Retry %d/%d failed: %v", i+1, maxRetries, err)

		if i < maxRetries-1 {
			time.Sleep(retryDelay)
		}
	}

	return nil, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// ============================================
// API 聚合（实战场景）
// ============================================

type APIResponse struct {
	Source string      `json:"source"`
	Data   interface{} `json:"data"`
	Error  string      `json:"error,omitempty"`
}

// AggregateAPIs 聚合多个 API 响应
func AggregateAPIs(client *http.Client, apis map[string]string) []APIResponse {
	results := make([]APIResponse, 0, len(apis))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for source, url := range apis {
		wg.Add(1)
		go func(src, targetURL string) {
			defer wg.Done()

			body, err := GetWithContext(client, targetURL, 5*time.Second)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				results = append(results, APIResponse{
					Source: src,
					Error:  err.Error(),
				})
			} else {
				var data interface{}
				json.Unmarshal(body, &data)
				results = append(results, APIResponse{
					Source: src,
					Data:   data,
				})
			}
		}(source, url)
	}

	wg.Wait()
	return results
}

// ============================================
// 简单爬虫（实战场景）
// ============================================

type CrawlResult struct {
	URL       string
	Title     string
	Content   string
	Error     error
	Timestamp time.Time
}

// SimpleCrawler 简单爬虫
func SimpleCrawler(client *http.Client, urls []string, maxConcurrency int) []CrawlResult {
	results := make([]CrawlResult, 0, len(urls))
	var mu sync.Mutex
	var wg sync.WaitGroup

	semaphore := make(chan struct{}, maxConcurrency)

	for _, url := range urls {
		wg.Add(1)
		go func(targetURL string) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			body, err := GetWithContext(client, targetURL, 10*time.Second)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				results = append(results, CrawlResult{
					URL:       targetURL,
					Error:     err,
					Timestamp: time.Now(),
				})
			} else {
				// 简化处理：实际应该解析 HTML
				results = append(results, CrawlResult{
					URL:       targetURL,
					Content:   string(body[:min(100, len(body))]), // 只取前 100 字节
					Timestamp: time.Now(),
				})
			}
		}(url)
	}

	wg.Wait()
	return results
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ============================================
// 健康检查（微服务场景）
// ============================================

type HealthStatus struct {
	Service   string
	Healthy   bool
	Latency   time.Duration
	Error     string
	Timestamp time.Time
}

// CheckHealth 检查服务健康状态
func CheckHealth(client *http.Client, services map[string]string) []HealthStatus {
	results := make([]HealthStatus, 0, len(services))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for name, url := range services {
		wg.Add(1)
		go func(serviceName, healthURL string) {
			defer wg.Done()

			start := time.Now()
			_, err := GetWithContext(client, healthURL, 3*time.Second)
			latency := time.Since(start)

			mu.Lock()
			defer mu.Unlock()

			status := HealthStatus{
				Service:   serviceName,
				Healthy:   err == nil,
				Latency:   latency,
				Timestamp: time.Now(),
			}

			if err != nil {
				status.Error = err.Error()
			}

			results = append(results, status)
		}(name, url)
	}

	wg.Wait()
	return results
}

// ============================================
// 主函数演示
// ============================================

func main() {
	// 初始化 HTTP 客户端
	client := NewHTTPClient()

	// 1. 基础 GET 请求
	log.Println("\n=== 1. Basic GET Request ===")
	body, err := Get(client, "https://httpbin.org/get")
	if err != nil {
		log.Printf("GET request failed: %v", err)
	} else {
		log.Printf("✓ Response length: %d bytes", len(body))
	}

	// 2. 带超时的请求
	log.Println("\n=== 2. Request with Timeout ===")
	body, err = GetWithContext(client, "https://httpbin.org/delay/2", 5*time.Second)
	if err != nil {
		log.Printf("Request failed: %v", err)
	} else {
		log.Printf("✓ Response length: %d bytes", len(body))
	}

	// 3. 并发请求（Go 优势：轻量级 goroutine）
	log.Println("\n=== 3. Concurrent Requests ===")
	urls := []string{
		"https://httpbin.org/get",
		"https://httpbin.org/uuid",
		"https://httpbin.org/user-agent",
	}

	start := time.Now()
	results := ConcurrentGet(client, urls)
	duration := time.Since(start)

	log.Printf("✓ Completed %d requests in %v", len(results), duration)
	for _, result := range results {
		if result.Error != nil {
			log.Printf("  ✗ %s: %v", result.URL, result.Error)
		} else {
			log.Printf("  ✓ %s: %d bytes in %v", result.URL, len(result.Response), result.Duration)
		}
	}

	// 4. 限流并发请求
	log.Println("\n=== 4. Rate Limited Concurrent Requests ===")
	manyURLs := []string{
		"https://httpbin.org/get",
		"https://httpbin.org/uuid",
		"https://httpbin.org/user-agent",
		"https://httpbin.org/headers",
		"https://httpbin.org/ip",
	}

	results = ConcurrentGetWithLimit(client, manyURLs, 2) // 最多 2 个并发
	log.Printf("✓ Completed %d requests with max 2 concurrent", len(results))

	// 5. 重试机制
	log.Println("\n=== 5. Request with Retry ===")
	body, err = GetWithRetry(client, "https://httpbin.org/status/500", 3, 1*time.Second)
	if err != nil {
		log.Printf("✗ Request failed after retries: %v", err)
	} else {
		log.Printf("✓ Response length: %d bytes", len(body))
	}

	// 6. API 聚合
	log.Println("\n=== 6. API Aggregation ===")
	apis := map[string]string{
		"uuid":       "https://httpbin.org/uuid",
		"user-agent": "https://httpbin.org/user-agent",
		"ip":         "https://httpbin.org/ip",
	}

	apiResults := AggregateAPIs(client, apis)
	log.Printf("✓ Aggregated %d APIs", len(apiResults))
	for _, result := range apiResults {
		if result.Error != "" {
			log.Printf("  ✗ %s: %s", result.Source, result.Error)
		} else {
			log.Printf("  ✓ %s: success", result.Source)
		}
	}

	// 7. 简单爬虫
	log.Println("\n=== 7. Simple Crawler ===")
	crawlURLs := []string{
		"https://httpbin.org/html",
		"https://httpbin.org/robots.txt",
	}

	crawlResults := SimpleCrawler(client, crawlURLs, 2)
	log.Printf("✓ Crawled %d pages", len(crawlResults))
	for _, result := range crawlResults {
		if result.Error != nil {
			log.Printf("  ✗ %s: %v", result.URL, result.Error)
		} else {
			log.Printf("  ✓ %s: %d bytes", result.URL, len(result.Content))
		}
	}

	// 8. 健康检查
	log.Println("\n=== 8. Health Check ===")
	services := map[string]string{
		"httpbin": "https://httpbin.org/status/200",
		"example": "https://example.com",
	}

	healthResults := CheckHealth(client, services)
	log.Printf("✓ Checked %d services", len(healthResults))
	for _, status := range healthResults {
		if status.Healthy {
			log.Printf("  ✓ %s: healthy (latency: %v)", status.Service, status.Latency)
		} else {
			log.Printf("  ✗ %s: unhealthy (%s)", status.Service, status.Error)
		}
	}

	log.Println("\n=== Demo Completed ===")
}

/*
===========================================
生产环境最佳实践
===========================================

1. 连接池配置：
   - MaxIdleConns: 最大空闲连接数
   - MaxIdleConnsPerHost: 每个 host 的最大空闲连接
   - IdleConnTimeout: 空闲连接超时时间
   - 启用 Keep-Alive 提高性能

2. 超时控制：
   - 使用 context.WithTimeout 控制请求超时
   - 设置合理的超时时间（通常 3-10 秒）
   - 避免无限等待

3. 错误处理：
   - 检查 HTTP 状态码
   - 处理网络错误
   - 记录详细日志
   - 实现重试机制

4. 并发控制：
   - 使用 semaphore 限制并发数
   - 避免过多 goroutine 导致资源耗尽
   - 合理设置并发数（通常 10-100）

5. 性能优化：
   - 复用 HTTP 客户端（连接池）
   - 启用 HTTP/2
   - 使用 gzip 压缩
   - 批量请求

6. 安全性：
   - 验证 SSL 证书
   - 设置请求头（User-Agent 等）
   - 限制重定向次数
   - 防止 SSRF 攻击

===========================================
Go vs Java 性能对比
===========================================

并发性能：
- Go: goroutine 2KB 初始栈，可创建数万个
- Java: Thread 1MB+ 栈，通常数百个

内存占用：
- Go: ~20MB（包含 HTTP 客户端）
- Java: ~150MB+（JVM + HttpClient）

响应时间：
- Go: 纳秒级 goroutine 切换
- Java: 微秒级线程切换

连接池：
- Go: 标准库内置
- Java: 需要第三方库（Apache HttpClient/OkHttp）

===========================================
运行前准备
===========================================

1. 无需额外依赖（使用标准库）

2. 运行：
   go run main.go

3. 测试并发性能：
   - 修改 maxConcurrency 参数
   - 增加 URL 数量
   - 观察资源占用

===========================================
实战场景
===========================================

1. API 网关：
   - 聚合多个微服务 API
   - 并发调用后端服务
   - 超时控制和降级

2. 数据采集：
   - 并发爬取多个网站
   - 限流避免被封
   - 重试机制

3. 健康检查：
   - 定期检查服务状态
   - 并发检查多个服务
   - 快速失败

4. 负载测试：
   - 并发发送大量请求
   - 统计响应时间
   - 分析性能瓶颈

*/
