package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

/*
Context 上下文模式
Java 对比：类似 ThreadLocal + Future
Go 优势：
1. 原生支持超时控制
2. 取消信号传播
3. 请求级别的值传递
4. 并发安全

本示例演示：
1. 超时控制（WithTimeout）
2. 取消信号（WithCancel）
3. 截止时间（WithDeadline）
4. 值传递（WithValue）
5. 实际应用场景
*/

func main() {
	fmt.Println("=== Context 上下文模式 ===\n")

	// 1. 超时控制
	fmt.Println("1. 超时控制")
	demoTimeout()

	// 2. 取消信号
	fmt.Println("\n2. 取消信号")
	demoCancel()

	// 3. 值传递
	fmt.Println("\n3. 值传递")
	demoValue()

	// 4. HTTP 请求中的 Context
	fmt.Println("\n4. HTTP 请求中的 Context")
	demoHTTPContext()
}

// demoTimeout 超时控制示例
func demoTimeout() {
	// 创建 3 秒超时的 context
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel() // 确保释放资源

	// 模拟耗时操作
	result := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second) // 模拟 2 秒的操作
		result <- "操作完成"
	}()

	// 等待结果或超时
	select {
	case res := <-result:
		fmt.Printf("  ✅ %s\n", res)
	case <-ctx.Done():
		fmt.Printf("  ❌ 超时: %v\n", ctx.Err())
	}
}

// demoCancel 取消信号示例
func demoCancel() {
	ctx, cancel := context.WithCancel(context.Background())

	// 启动多个 goroutine
	for i := 1; i <= 3; i++ {
		go worker(ctx, i)
	}

	// 2 秒后取消所有 goroutine
	time.Sleep(2 * time.Second)
	fmt.Println("  发送取消信号...")
	cancel()

	time.Sleep(1 * time.Second) // 等待 goroutine 退出
}

// worker 工作 goroutine
func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("  Worker %d 收到取消信号，退出\n", id)
			return
		default:
			fmt.Printf("  Worker %d 工作中...\n", id)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

// demoValue 值传递示例
func demoValue() {
	// 创建带值的 context
	ctx := context.WithValue(context.Background(), "userID", 12345)
	ctx = context.WithValue(ctx, "requestID", "abc-123")

	// 传递给函数
	processRequest(ctx)
}

// processRequest 处理请求
func processRequest(ctx context.Context) {
	userID := ctx.Value("userID")
	requestID := ctx.Value("requestID")

	fmt.Printf("  处理请求: userID=%v, requestID=%v\n", userID, requestID)

	// 继续传递
	callDatabase(ctx)
}

// callDatabase 调用数据库
func callDatabase(ctx context.Context) {
	userID := ctx.Value("userID")
	fmt.Printf("  查询数据库: userID=%v\n", userID)
}

// demoHTTPContext HTTP 请求中的 Context
func demoHTTPContext() {
	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		// 从请求中获取 context
		ctx := r.Context()

		// 创建 5 秒超时的子 context
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		// 模拟数据库查询
		result := make(chan string, 1)
		go func() {
			time.Sleep(2 * time.Second)
			result <- "查询结果"
		}()

		// 等待结果或超时/取消
		select {
		case data := <-result:
			fmt.Fprintf(w, "Success: %s", data)
		case <-ctx.Done():
			http.Error(w, "Request timeout or cancelled", http.StatusRequestTimeout)
		}
	})

	fmt.Println("  HTTP 服务器示例（未启动）")
	fmt.Println("  启动: go run main.go")
	fmt.Println("  访问: curl http://localhost:8080/api/data")
}

/*
Context 最佳实践：

1. Context 作为第一个参数：
   func DoSomething(ctx context.Context, arg string) error

2. 不要存储 Context：
   ❌ type Server struct { ctx context.Context }
   ✅ func (s *Server) Handle(ctx context.Context)

3. 不要传递 nil Context：
   ❌ DoSomething(nil, "arg")
   ✅ DoSomething(context.Background(), "arg")

4. Context.Value 仅用于请求级别的数据：
   ✅ 用户 ID、请求 ID、认证 token
   ❌ 可选参数、配置信息

5. 及时调用 cancel：
   ctx, cancel := context.WithTimeout(...)
   defer cancel() // 确保释放资源

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 超时控制        │ Future.get(timeout)│ WithTimeout   │
│ 取消操作        │ Future.cancel()  │ WithCancel      │
│ 值传递          │ ThreadLocal      │ WithValue       │
│ 传播方式        │ 手动传递         │ 自动传播        │
└─────────────────┴──────────────────┴─────────────────┘

Go Context 优势：
1. 统一的超时和取消机制
2. 自动传播到所有子操作
3. 并发安全
4. 标准库原生支持
5. 与 HTTP、gRPC 等框架集成

实际应用场景：
1. HTTP 请求处理
2. 数据库查询超时
3. gRPC 调用
4. 后台任务取消
5. 分布式追踪（trace ID）
6. 用户认证信息传递

运行示例：
go run main.go
*/
