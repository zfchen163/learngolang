package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // 导入 pprof，自动注册 HTTP 路由
	"runtime"
	"time"
)

/*
性能优化与分析
Java 对比：类似 JProfiler、VisualVM、JMH
Go 优势：
1. 内置 pprof 工具，无需第三方依赖
2. 性能开销极低（~5%）
3. 支持 CPU、内存、Goroutine、阻塞分析
4. 可视化火焰图

本示例演示：
1. pprof 性能分析（CPU、内存、Goroutine）
2. Benchmark 性能测试
3. 常见优化技巧
*/

func main() {
	// 启动 pprof HTTP 服务器
	// 访问 http://localhost:6060/debug/pprof/ 查看所有分析选项
	go func() {
		log.Println("[INFO] pprof server started at http://localhost:6060/debug/pprof/")
		log.Println("[INFO] Available profiles:")
		log.Println("  - CPU:       http://localhost:6060/debug/pprof/profile?seconds=30")
		log.Println("  - Heap:      http://localhost:6060/debug/pprof/heap")
		log.Println("  - Goroutine: http://localhost:6060/debug/pprof/goroutine")
		log.Println("  - Block:     http://localhost:6060/debug/pprof/block")
		log.Println("  - Mutex:     http://localhost:6060/debug/pprof/mutex")
		if err := http.ListenAndServe("localhost:6060", nil); err != nil {
			log.Fatal(err)
		}
	}()

	// 演示各种性能分析场景
	fmt.Println("\n=== Go 性能优化与分析 ===\n")

	// 1. CPU 密集型任务
	fmt.Println("1. CPU 密集型任务（斐波那契计算）")
	demonstrateCPUProfile()

	// 2. 内存分配
	fmt.Println("\n2. 内存分配分析")
	demonstrateMemoryProfile()

	// 3. Goroutine 泄漏检测
	fmt.Println("\n3. Goroutine 泄漏检测")
	demonstrateGoroutineLeak()

	// 4. 阻塞分析
	fmt.Println("\n4. 阻塞分析（锁竞争）")
	demonstrateBlockProfile()

	// 保持程序运行，以便使用 pprof 工具分析
	fmt.Println("\n=== 程序运行中，可以使用 pprof 工具分析 ===")
	fmt.Println("\n使用方法：")
	fmt.Println("  1. 浏览器访问: http://localhost:6060/debug/pprof/")
	fmt.Println("  2. 命令行分析:")
	fmt.Println("     go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30")
	fmt.Println("     go tool pprof http://localhost:6060/debug/pprof/heap")
	fmt.Println("  3. 生成火焰图:")
	fmt.Println("     go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile?seconds=30")
	fmt.Println("\n按 Ctrl+C 退出...")

	select {} // 阻塞主 goroutine
}

// demonstrateCPUProfile CPU 密集型任务
func demonstrateCPUProfile() {
	start := time.Now()

	// 计算斐波那契数列（递归，性能较差）
	result := fibonacci(35)

	fmt.Printf("  fibonacci(35) = %d, 耗时: %v\n", result, time.Since(start))
	fmt.Println("  提示：使用 pprof 可以看到哪个函数占用 CPU 最多")
}

// fibonacci 递归计算斐波那契数列（未优化版本）
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// demonstrateMemoryProfile 内存分配分析
func demonstrateMemoryProfile() {
	// 分配大量内存
	var data [][]byte

	for i := 0; i < 1000; i++ {
		// 每次分配 1MB
		chunk := make([]byte, 1024*1024)
		data = append(data, chunk)
	}

	// 打印内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("  分配内存: %d MB\n", len(data))
	fmt.Printf("  堆内存: %d MB\n", m.Alloc/1024/1024)
	fmt.Printf("  GC 次数: %d\n", m.NumGC)
	fmt.Println("  提示：使用 pprof heap 可以看到内存分配热点")

	// 保持引用，防止被 GC
	_ = data
}

// demonstrateGoroutineLeak Goroutine 泄漏检测
func demonstrateGoroutineLeak() {
	before := runtime.NumGoroutine()

	// 创建一些永远不会退出的 goroutine（模拟泄漏）
	for i := 0; i < 100; i++ {
		go func() {
			// 永远阻塞
			select {}
		}()
	}

	time.Sleep(100 * time.Millisecond)
	after := runtime.NumGoroutine()

	fmt.Printf("  Goroutine 数量: %d -> %d (增加 %d)\n", before, after, after-before)
	fmt.Println("  提示：使用 pprof goroutine 可以看到所有 goroutine 的堆栈")
}

// demonstrateBlockProfile 阻塞分析
func demonstrateBlockProfile() {
	// 启用阻塞分析
	runtime.SetBlockProfileRate(1)

	// 模拟锁竞争
	ch := make(chan int)

	// 启动多个 goroutine 竞争同一个 channel
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				ch <- id
				time.Sleep(1 * time.Millisecond)
			}
		}(i)
	}

	// 慢速消费
	go func() {
		for range ch {
			time.Sleep(5 * time.Millisecond)
		}
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("  模拟了 channel 阻塞")
	fmt.Println("  提示：使用 pprof block 可以看到阻塞热点")
}

/*
使用说明：

1. 运行程序：
   go run main.go

2. 浏览器查看：
   http://localhost:6060/debug/pprof/

3. 命令行分析：
   # CPU 分析（采样 30 秒）
   go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

   # 内存分析
   go tool pprof http://localhost:6060/debug/pprof/heap

   # Goroutine 分析
   go tool pprof http://localhost:6060/debug/pprof/goroutine

   # 阻塞分析
   go tool pprof http://localhost:6060/debug/pprof/block

4. 生成火焰图：
   go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile?seconds=30

5. 常用 pprof 命令：
   (pprof) top          # 显示 top 10 函数
   (pprof) top -cum     # 按累计时间排序
   (pprof) list funcName # 显示函数源码
   (pprof) web          # 生成调用图（需要 graphviz）
   (pprof) pdf          # 生成 PDF 报告

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ CPU 分析        │ JProfiler        │ pprof profile   │
│ 内存分析        │ VisualVM         │ pprof heap      │
│ 线程分析        │ jstack           │ pprof goroutine │
│ 锁竞争分析      │ JMC              │ pprof block     │
│ 性能测试        │ JMH              │ go test -bench  │
│ 火焰图          │ async-profiler   │ pprof -http     │
└─────────────────┴──────────────────┴─────────────────┘

Go 优势：
1. 内置工具，无需安装第三方软件
2. 性能开销低（~5% vs Java 的 ~20%）
3. 可以在生产环境使用
4. 支持远程分析
5. 火焰图生成简单

性能优化流程：
1. 使用 pprof 找到性能瓶颈
2. 使用 benchmark 验证优化效果
3. 使用 pprof 对比优化前后
4. 重复上述步骤

常见性能问题：
1. CPU 热点：使用 pprof profile 定位
2. 内存泄漏：使用 pprof heap 定位
3. Goroutine 泄漏：使用 pprof goroutine 定位
4. 锁竞争：使用 pprof block/mutex 定位
5. GC 压力：减少内存分配，使用 sync.Pool
*/
