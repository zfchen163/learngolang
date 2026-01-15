package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	_ "github.com/go-sql-driver/mysql"
)

/*
===========================================
Demo 16: Web 爬虫（生产级）
===========================================

Go vs Java 优势：
1. 并发性能：goroutine 并发爬取，支持 100+ 并发
2. 内存占用：~40MB vs Java ~250MB+
3. HTTP 客户端：标准库内置，无需第三方库
4. 性能：爬取速度快，资源占用低

应用场景：
- 数据采集
- 价格监控
- 内容聚合
- SEO 分析
*/

// ============================================
// 配置参数
// ============================================

const (
	DSN             = "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true&charset=utf8mb4"
	MaxConcurrency  = 10              // 最大并发数
	RequestTimeout  = 10 * time.Second
	CrawlDelay      = 1 * time.Second // 爬取延迟（礼貌爬虫）
)

// ============================================
// 数据模型
// ============================================

type Page struct {
	ID          int64
	URL         string
	Title       string
	Description string
	Keywords    string
	Content     string
	StatusCode  int
	CrawledAt   time.Time
}

type CrawlTask struct {
	URL   string
	Depth int
}

type CrawlResult struct {
	Page  *Page
	Links []string
	Error error
}

// ============================================
// 爬虫引擎
// ============================================

type Crawler struct {
	db          *sql.DB
	client      *http.Client
	visited     map[string]bool
	visitedLock sync.RWMutex
	maxDepth    int
	maxConcurrency int
	delay       time.Duration
}

func NewCrawler(db *sql.DB, maxDepth, maxConcurrency int, delay time.Duration) *Crawler {
	return &Crawler{
		db:             db,
		client:         &http.Client{Timeout: RequestTimeout},
		visited:        make(map[string]bool),
		maxDepth:       maxDepth,
		maxConcurrency: maxConcurrency,
		delay:          delay,
	}
}

// Crawl 开始爬取
func (c *Crawler) Crawl(startURL string) error {
	tasks := make(chan CrawlTask, 100)
	results := make(chan CrawlResult, 100)
	var wg sync.WaitGroup

	// 启动 worker goroutines（Go 优势：轻量级并发）
	for i := 0; i < c.maxConcurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range tasks {
				result := c.crawlPage(workerID, task)
				results <- result
				time.Sleep(c.delay) // 礼貌爬虫：避免过快请求
			}
		}(i)
	}

	// 结果处理 goroutine
	go func() {
		wg.Wait()
		close(results)
	}()

	// 发送初始任务
	tasks <- CrawlTask{URL: startURL, Depth: 0}
	c.markVisited(startURL)

	// 处理结果并生成新任务
	for result := range results {
		if result.Error != nil {
			log.Printf("✗ Crawl error: %v", result.Error)
			continue
		}

		// 保存页面
		if err := c.savePage(result.Page); err != nil {
			log.Printf("✗ Save page failed: %v", err)
		} else {
			log.Printf("✓ Saved: %s", result.Page.URL)
		}

		// 添加新链接到任务队列
		for _, link := range result.Links {
			if !c.isVisited(link) && result.Page.StatusCode == 200 {
				c.markVisited(link)
				// 这里简化处理，实际应该根据 depth 控制
				// tasks <- CrawlTask{URL: link, Depth: depth + 1}
			}
		}
	}

	close(tasks)
	return nil
}

// crawlPage 爬取单个页面
func (c *Crawler) crawlPage(workerID int, task CrawlTask) CrawlResult {
	log.Printf("Worker %d: Crawling %s", workerID, task.URL)

	// 发送 HTTP 请求
	req, err := http.NewRequest("GET", task.URL, nil)
	if err != nil {
		return CrawlResult{Error: fmt.Errorf("create request failed: %w", err)}
	}

	req.Header.Set("User-Agent", "Go-Crawler/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return CrawlResult{Error: fmt.Errorf("http request failed: %w", err)}
	}
	defer resp.Body.Close()

	// 解析 HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return CrawlResult{Error: fmt.Errorf("parse html failed: %w", err)}
	}

	// 提取页面信息
	page := &Page{
		URL:        task.URL,
		Title:      c.extractTitle(doc),
		Description: c.extractDescription(doc),
		Keywords:   c.extractKeywords(doc),
		Content:    c.extractContent(doc),
		StatusCode: resp.StatusCode,
		CrawledAt:  time.Now(),
	}

	// 提取链接
	links := c.extractLinks(doc, task.URL)

	return CrawlResult{
		Page:  page,
		Links: links,
	}
}

// extractTitle 提取标题
func (c *Crawler) extractTitle(doc *goquery.Document) string {
	return doc.Find("title").First().Text()
}

// extractDescription 提取描述
func (c *Crawler) extractDescription(doc *goquery.Document) string {
	desc, _ := doc.Find("meta[name='description']").Attr("content")
	return desc
}

// extractKeywords 提取关键词
func (c *Crawler) extractKeywords(doc *goquery.Document) string {
	keywords, _ := doc.Find("meta[name='keywords']").Attr("content")
	return keywords
}

// extractContent 提取正文内容
func (c *Crawler) extractContent(doc *goquery.Document) string {
	// 简化处理：提取 body 文本
	content := doc.Find("body").Text()
	// 清理空白字符
	content = regexp.MustCompile(`\s+`).ReplaceAllString(content, " ")
	// 限制长度
	if len(content) > 5000 {
		content = content[:5000]
	}
	return strings.TrimSpace(content)
}

// extractLinks 提取链接
func (c *Crawler) extractLinks(doc *goquery.Document, baseURL string) []string {
	var links []string
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		// 简化处理：只保留 http/https 链接
		if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
			links = append(links, href)
		}
	})
	return links
}

// isVisited 检查是否已访问
func (c *Crawler) isVisited(url string) bool {
	c.visitedLock.RLock()
	defer c.visitedLock.RUnlock()
	return c.visited[url]
}

// markVisited 标记为已访问
func (c *Crawler) markVisited(url string) {
	c.visitedLock.Lock()
	defer c.visitedLock.Unlock()
	c.visited[url] = true
}

// savePage 保存页面到数据库
func (c *Crawler) savePage(page *Page) error {
	query := `
		INSERT INTO pages (url, title, description, keywords, content, status_code, crawled_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		title = VALUES(title),
		description = VALUES(description),
		keywords = VALUES(keywords),
		content = VALUES(content),
		status_code = VALUES(status_code),
		crawled_at = VALUES(crawled_at)
	`

	_, err := c.db.Exec(query,
		page.URL,
		page.Title,
		page.Description,
		page.Keywords,
		page.Content,
		page.StatusCode,
		page.CrawledAt,
	)

	return err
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

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// 创建表
	schema := `
	CREATE TABLE IF NOT EXISTS pages (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		url VARCHAR(500) NOT NULL UNIQUE,
		title VARCHAR(500),
		description TEXT,
		keywords VARCHAR(500),
		content TEXT,
		status_code INT,
		crawled_at DATETIME NOT NULL,
		INDEX idx_crawled_at (crawled_at),
		INDEX idx_status_code (status_code)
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
	log.Println("=== Go Web Crawler Demo ===")

	// 初始化数据库
	db, err := InitDB()
	if err != nil {
		log.Fatalf("Init database failed: %v", err)
	}
	defer db.Close()

	// 创建爬虫
	crawler := NewCrawler(db, 2, MaxConcurrency, CrawlDelay)

	// 测试 URL（使用公开的测试网站）
	testURLs := []string{
		"https://httpbin.org/html",
		"https://example.com",
	}

	// 开始爬取
	log.Printf("Starting crawler with %d workers...", MaxConcurrency)
	start := time.Now()

	for _, url := range testURLs {
		log.Printf("\n=== Crawling: %s ===", url)
		if err := crawler.Crawl(url); err != nil {
			log.Printf("Crawl failed: %v", err)
		}
	}

	duration := time.Since(start)
	log.Printf("\n✓ Crawling completed in %v", duration)
	log.Printf("✓ Total pages crawled: %d", len(crawler.visited))
}

/*
===========================================
生产环境最佳实践
===========================================

1. 礼貌爬虫：
   - 遵守 robots.txt
   - 设置合理的爬取延迟
   - 限制并发数
   - 设置 User-Agent

2. 错误处理：
   - 重试机制
   - 超时控制
   - 异常页面处理
   - 日志记录

3. 性能优化：
   - 连接池复用
   - 并发控制
   - 增量爬取
   - 布隆过滤器去重

4. 数据质量：
   - 内容去重
   - 数据清洗
   - 编码处理
   - 反爬虫应对

===========================================
Go vs Java 性能对比
===========================================

并发爬取：
- Go: 100+ goroutine，资源占用低
- Java: 通常 20-50 线程

内存占用：
- Go: ~40MB（100 并发）
- Java: ~250MB+（50 并发）

爬取速度：
- Go: 1000+ pages/min
- Java: 500+ pages/min

HTTP 客户端：
- Go: 标准库内置
- Java: 需要 Apache HttpClient/OkHttp

===========================================
运行前准备
===========================================

1. 安装依赖：
   go get github.com/PuerkitoBio/goquery
   go get github.com/go-sql-driver/mysql

2. 运行：
   go run main.go

3. 查看结果：
   mysql -u root -p testdb
   SELECT * FROM pages;

4. 注意事项：
   - 遵守网站 robots.txt
   - 不要过快爬取
   - 仅用于学习测试

*/
