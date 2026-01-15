package pprof

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"time"
)

/*
Goroutine 泄漏检测
Goroutine 泄漏是 Go 程序中常见的问题，类似 Java 的线程泄漏
*/

// GoroutineLeakExample Goroutine 泄漏示例
func GoroutineLeakExample() {
	fmt.Println("Goroutine 泄漏检测...")

	before := runtime.NumGoroutine()
	fmt.Printf("初始 Goroutine 数量: %d\n", before)

	// 1. 泄漏场景 1：channel 永远阻塞
	leakWithBlockedChannel()

	// 2. 泄漏场景 2：select 没有 default
	leakWithSelectNoDefault()

	// 3. 泄漏场景 3：HTTP 请求未关闭 Body
	leakWithHTTPRequest()

	time.Sleep(1 * time.Second)

	after := runtime.NumGoroutine()
	fmt.Printf("泄漏后 Goroutine 数量: %d (增加 %d)\n", after, after-before)

	fmt.Println("\n检测方法：")
	fmt.Println("  1. 访问 http://localhost:6060/debug/pprof/goroutine")
	fmt.Println("  2. go tool pprof http://localhost:6060/debug/pprof/goroutine")
	fmt.Println("  3. (pprof) top")
	fmt.Println("  4. (pprof) list leakWithBlockedChannel")
}

// leakWithBlockedChannel 场景 1：channel 永远阻塞
func leakWithBlockedChannel() {
	ch := make(chan int)

	// 启动 goroutine，但没有人发送数据
	go func() {
		// 永远阻塞在这里
		<-ch
		fmt.Println("这行代码永远不会执行")
	}()

	// 正确做法：使用 context 或 close channel
	// go func() {
	//     select {
	//     case <-ch:
	//         fmt.Println("received")
	//     case <-ctx.Done():
	//         return
	//     }
	// }()
}

// leakWithSelectNoDefault 场景 2：select 没有 default
func leakWithSelectNoDefault() {
	ch := make(chan int)

	go func() {
		// 如果 ch 一直没有数据，会永远阻塞
		select {
		case <-ch:
			fmt.Println("received")
		}
	}()

	// 正确做法：添加 timeout 或 default
	// go func() {
	//     select {
	//     case <-ch:
	//         fmt.Println("received")
	//     case <-time.After(5 * time.Second):
	//         fmt.Println("timeout")
	//         return
	//     }
	// }()
}

// leakWithHTTPRequest 场景 3：HTTP 请求未关闭 Body
func leakWithHTTPRequest() {
	go func() {
		resp, err := http.Get("http://example.com")
		if err != nil {
			return
		}
		// 忘记关闭 Body，导致连接泄漏
		_ = resp

		// 正确做法：
		// defer resp.Body.Close()
		// io.Copy(io.Discard, resp.Body)
	}()
}

// CorrectGoroutinePattern 正确的 Goroutine 使用模式
func CorrectGoroutinePattern() {
	fmt.Println("\n正确的 Goroutine 使用模式...")

	// 1. 使用 context 控制生命周期
	// ctx, cancel := context.WithCancel(context.Background())
	// defer cancel()

	// go func() {
	//     for {
	//         select {
	//         case <-ctx.Done():
	//             return
	//         default:
	//             // do work
	//         }
	//     }
	// }()

	// 2. 使用 WaitGroup 等待完成
	// var wg sync.WaitGroup
	// wg.Add(1)
	// go func() {
	//     defer wg.Done()
	//     // do work
	// }()
	// wg.Wait()

	// 3. 使用 channel 通知退出
	// quit := make(chan struct{})
	// go func() {
	//     for {
	//         select {
	//         case <-quit:
	//             return
	//         default:
	//             // do work
	//         }
	//     }
	// }()
	// close(quit)
}

/*
Goroutine 泄漏检测最佳实践：

1. 检测方法：
   a. 监控 runtime.NumGoroutine()
   b. 使用 pprof goroutine profile
   c. 定期对比 goroutine 数量变化

2. 常见泄漏场景：
   - channel 阻塞：没有发送者或接收者
   - select 阻塞：没有 default 或 timeout
   - HTTP 连接泄漏：未关闭 Body
   - 死锁：多个 goroutine 互相等待
   - 无限循环：没有退出条件

3. 预防措施：
   - 使用 context 控制生命周期
   - 使用 WaitGroup 等待完成
   - 使用 channel 通知退出
   - 设置超时时间
   - 及时关闭资源

4. Java 对比：
   ┌──────────────┬─────────────────┬──────────────────┐
   │    问题      │      Java       │        Go        │
   ├──────────────┼─────────────────┼──────────────────┤
   │ 线程泄漏     │ Thread          │ Goroutine        │
   │ 检测工具     │ jstack          │ pprof goroutine  │
   │ 资源开销     │ ~1MB/Thread     │ ~2KB/Goroutine   │
   │ 创建成本     │ 高              │ 低               │
   │ 泄漏影响     │ OOM (快)        │ OOM (慢)         │
   └──────────────┴─────────────────┴──────────────────┘

5. 分析示例：
   (pprof) top
   Showing nodes accounting for 100, 100% of 100 total
         flat  flat%   sum%        cum   cum%
          100   100%   100%        100   100%  runtime.gopark
                                              main.leakWithBlockedChannel

   (pprof) list leakWithBlockedChannel
   Total: 100
   ROUTINE ======================== main.leakWithBlockedChannel
         100        100 (flat, cum)   100% of Total
           .          .     10:func leakWithBlockedChannel() {
           .          .     11:    ch := make(chan int)
           .          .     12:    go func() {
         100        100     13:        <-ch  // 永远阻塞在这里
           .          .     14:    }()
           .          .     15:}

6. 生产环境监控：
   - 定期采集 goroutine profile
   - 设置 goroutine 数量告警
   - 使用 runtime.NumGoroutine() 暴露指标
   - 集成到监控系统（Prometheus）

示例代码：
// 暴露 goroutine 数量指标
http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "goroutines %d\n", runtime.NumGoroutine())
})
*/
