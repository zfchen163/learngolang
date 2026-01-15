package main

import (
	"flag"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

/*
端口扫描 / 服务探活工具
生产级示例：并发端口扫描

功能：
1. 扫描指定 IP 的端口范围
2. 并发扫描（goroutine）
3. 服务识别
4. 结果统计
5. 超时控制

技术要点：
- goroutine 并发
- channel 通信
- 超时控制
- 服务指纹识别
*/

// ScanResult 扫描结果
type ScanResult struct {
	Port     int
	Status   string // open, closed, filtered
	Service  string
	Banner   string
}

// PortScanner 端口扫描器
type PortScanner struct {
	host      string
	ports     []int
	timeout   time.Duration
	workers   int
	results   []ScanResult
	mu        sync.Mutex
	wg        sync.WaitGroup
}

// NewPortScanner 创建扫描器
func NewPortScanner(host string, startPort, endPort int, timeout time.Duration, workers int) *PortScanner {
	ports := make([]int, 0)
	for i := startPort; i <= endPort; i++ {
		ports = append(ports, i)
	}

	return &PortScanner{
		host:    host,
		ports:   ports,
		timeout: timeout,
		workers: workers,
		results: make([]ScanResult, 0),
	}
}

// ScanPort 扫描单个端口
func (ps *PortScanner) ScanPort(port int) ScanResult {
	result := ScanResult{Port: port, Status: "closed"}

	address := fmt.Sprintf("%s:%d", ps.host, port)
	conn, err := net.DialTimeout("tcp", address, ps.timeout)
	if err != nil {
		return result
	}
	defer conn.Close()

	result.Status = "open"
	result.Service = ps.identifyService(port)

	// 尝试读取 banner
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	banner := make([]byte, 1024)
	n, _ := conn.Read(banner)
	if n > 0 {
		result.Banner = string(banner[:n])
	}

	return result
}

// identifyService 识别服务
func (ps *PortScanner) identifyService(port int) string {
	services := map[int]string{
		21:   "FTP",
		22:   "SSH",
		23:   "Telnet",
		25:   "SMTP",
		53:   "DNS",
		80:   "HTTP",
		110:  "POP3",
		143:  "IMAP",
		443:  "HTTPS",
		3306: "MySQL",
		5432: "PostgreSQL",
		6379: "Redis",
		8080: "HTTP-Proxy",
		9200: "Elasticsearch",
	}

	if service, ok := services[port]; ok {
		return service
	}
	return "Unknown"
}

// Worker 工作协程
func (ps *PortScanner) Worker(portChan chan int) {
	defer ps.wg.Done()
	for port := range portChan {
		result := ps.ScanPort(port)
		ps.mu.Lock()
		ps.results = append(ps.results, result)
		ps.mu.Unlock()
	}
}

// Scan 开始扫描
func (ps *PortScanner) Scan() {
	portChan := make(chan int, ps.workers)

	// 启动工作协程
	for i := 0; i < ps.workers; i++ {
		ps.wg.Add(1)
		go ps.Worker(portChan)
	}

	// 发送端口到 channel
	go func() {
		for _, port := range ps.ports {
			portChan <- port
		}
		close(portChan)
	}()

	ps.wg.Wait()
}

// GetResults 获取结果
func (ps *PortScanner) GetResults() []ScanResult {
	sort.Slice(ps.results, func(i, j int) bool {
		return ps.results[i].Port < ps.results[j].Port
	})
	return ps.results
}

// PrintResults 打印结果
func (ps *PortScanner) PrintResults() {
	openPorts := 0
	fmt.Printf("\n扫描结果 (%s):\n", ps.host)
	fmt.Println("端口\t状态\t服务\tBanner")
	fmt.Println("----------------------------------------")

	for _, result := range ps.results {
		if result.Status == "open" {
			openPorts++
			banner := result.Banner
			if len(banner) > 30 {
				banner = banner[:30] + "..."
			}
			fmt.Printf("%d\t%s\t%s\t%s\n", result.Port, result.Status, result.Service, banner)
		}
	}

	fmt.Printf("\n总计: %d 个开放端口 / %d 个扫描端口\n", openPorts, len(ps.ports))
}

func main() {
	var (
		host     = flag.String("host", "localhost", "目标主机")
		startPort = flag.Int("start", 1, "起始端口")
		endPort   = flag.Int("end", 1000, "结束端口")
		timeout   = flag.Duration("timeout", 2*time.Second, "超时时间")
		workers   = flag.Int("workers", 100, "并发数")
	)

	flag.Parse()

	fmt.Printf("开始扫描 %s (端口 %d-%d)...\n", *host, *startPort, *endPort)
	fmt.Printf("并发数: %d, 超时: %v\n", *workers, *timeout)

	scanner := NewPortScanner(*host, *startPort, *endPort, *timeout, *workers)
	
	startTime := time.Now()
	scanner.Scan()
	duration := time.Since(startTime)

	scanner.PrintResults()
	fmt.Printf("\n扫描耗时: %v\n", duration)
}

/*
测试方法：

1. 编译：
   go build -o port-scanner main.go

2. 扫描本地端口：
   ./port-scanner -host localhost -start 1 -end 1000

3. 扫描远程主机：
   ./port-scanner -host example.com -start 80 -end 443

4. 自定义参数：
   ./port-scanner -host localhost -start 1 -end 65535 -workers 200 -timeout 1s

5. 常见端口扫描：
   ./port-scanner -host localhost -start 20 -end 100

性能：
- 100 个并发 worker
- 扫描 1000 个端口约需 10-20 秒
- 支持超时控制

安装依赖：
无需外部依赖，使用标准库
*/
