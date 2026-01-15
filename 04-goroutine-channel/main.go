package main

import (
	"fmt"
	"sync"
	"time"
)

/*
===========================================
Demo 04: Goroutine 与 Channel
===========================================

Java 思维：
- Thread 创建开销大（1MB+ 栈空间）
- 共享内存 + 锁（synchronized, Lock）
- ExecutorService 线程池
- Future/CompletableFuture 异步编程

Go 思维：
- Goroutine 轻量（2KB 初始栈）
- CSP 模型：通过通信共享内存
- Channel 作为通信管道
- select 多路复用

核心哲学：
"不要通过共享内存来通信，而要通过通信来共享内存"
(Don't communicate by sharing memory, share memory by communicating)
- Rob Pike
*/

// ============================================
// 1. Goroutine 基础
// ============================================

func demonstrateGoroutineBasics() {
	fmt.Println("=== Goroutine 基础 ===")

	// Java 对比：
	// Thread thread = new Thread(() -> {
	//     System.out.println("Hello from thread");
	// });
	// thread.start();

	// Go: 使用 go 关键字启动 goroutine
	go func() {
		fmt.Println("Hello from goroutine")
	}()

	// 启动多个 goroutine（非常轻量！）
	for i := 0; i < 5; i++ {
		go func(id int) {
			fmt.Printf("Goroutine %d is running\n", id)
		}(i) // 注意：传递参数避免闭包陷阱
	}

	// 等待 goroutine 执行（简单方式，生产环境用 WaitGroup）
	time.Sleep(100 * time.Millisecond)

	// Goroutine 的优势：
	// 1. 轻量：2KB 初始栈 vs Java Thread 1MB+
	// 2. 快速：创建和切换开销小
	// 3. 可扩展：可以轻松创建数万个 goroutine
	// 4. 调度器：Go runtime 自动管理（M:N 调度）

	fmt.Println()
}

// ============================================
// 2. Channel 基础：通信管道
// ============================================

func demonstrateChannelBasics() {
	fmt.Println("=== Channel 基础 ===")

	// 创建 channel（类似 Java 的 BlockingQueue）
	ch := make(chan string)

	// 发送者 goroutine
	go func() {
		ch <- "Hello" // 发送数据到 channel（会阻塞直到有接收者）
		ch <- "World"
		close(ch) // 关闭 channel，表示不再发送数据
	}()

	// 接收者：从 channel 接收数据
	msg1 := <-ch // 接收（会阻塞直到有数据）
	msg2 := <-ch
	fmt.Printf("Received: %s %s\n", msg1, msg2)

	// 检查 channel 是否关闭
	msg3, ok := <-ch
	if !ok {
		fmt.Println("Channel is closed")
	} else {
		fmt.Println(msg3)
	}

	// Java 对比：
	// BlockingQueue<String> queue = new LinkedBlockingQueue<>();
	// new Thread(() -> {
	//     queue.put("Hello");
	//     queue.put("World");
	// }).start();
	// String msg1 = queue.take();
	// String msg2 = queue.take();

	// Channel 的优势：
	// 1. 类型安全：chan string 只能传 string
	// 2. 语法简洁：<- 操作符直观
	// 3. 关闭语义：close() 通知所有接收者
	// 4. 零值可用：nil channel 会永久阻塞（有时很有用）

	fmt.Println()
}

// ============================================
// 3. 缓冲 Channel
// ============================================

func demonstrateBufferedChannel() {
	fmt.Println("=== 缓冲 Channel ===")

	// 无缓冲 channel：发送和接收必须同步
	unbuffered := make(chan int)

	// 缓冲 channel：可以存储 N 个元素
	buffered := make(chan int, 3)

	// 向缓冲 channel 发送数据（不会阻塞，直到缓冲区满）
	buffered <- 1
	buffered <- 2
	buffered <- 3

	fmt.Printf("Sent 3 items to buffered channel\n")

	// 接收数据
	fmt.Printf("Received: %d\n", <-buffered)
	fmt.Printf("Received: %d\n", <-buffered)
	fmt.Printf("Received: %d\n", <-buffered)

	// 无缓冲 channel 演示（需要 goroutine）
	go func() {
		unbuffered <- 42 // 发送（会阻塞直到有接收者）
	}()

	value := <-unbuffered // 接收
	fmt.Printf("Received from unbuffered: %d\n", value)

	// 缓冲大小的选择：
	// - 无缓冲（0）：强同步，适合信号传递
	// - 小缓冲（1-10）：解耦发送和接收，提高吞吐
	// - 大缓冲：类似消息队列，但要注意内存

	fmt.Println()
}

// ============================================
// 4. Select 多路复用（Go 的杀手锏）
// ============================================

func demonstrateSelect() {
	fmt.Println("=== Select 多路复用 ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	// Goroutine 1：1 秒后发送
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "from ch1"
	}()

	// Goroutine 2：2 秒后发送
	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "from ch2"
	}()

	// select 等待多个 channel 操作（类似 Java NIO Selector）
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("Received %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("Received %s\n", msg2)
		}
	}

	// select 的威力：
	// 1. 同时等待多个 channel
	// 2. 非阻塞操作（default 分支）
	// 3. 超时控制（time.After）
	// 4. 优雅地处理多路 IO

	// Java 对比：需要 CompletableFuture.anyOf() 或 NIO Selector

	fmt.Println()
}

// ============================================
// 5. Select 超时模式
// ============================================

func demonstrateTimeout() {
	fmt.Println("=== 超时模式 ===")

	ch := make(chan string)

	// 模拟慢操作
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "result"
	}()

	// 使用 select 实现超时
	select {
	case result := <-ch:
		fmt.Printf("Got result: %s\n", result)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout! Operation took too long")
	}

	// Java 对比：
	// Future<String> future = executor.submit(() -> slowOperation());
	// try {
	//     String result = future.get(1, TimeUnit.SECONDS);
	// } catch (TimeoutException e) {
	//     System.out.println("Timeout!");
	// }

	// Go 的优势：语法简洁，不需要异常处理

	fmt.Println()
}

// ============================================
// 6. Worker Pool 模式
// ============================================

func demonstrateWorkerPool() {
	fmt.Println("=== Worker Pool 模式 ===")

	// 任务 channel
	jobs := make(chan int, 100)
	// 结果 channel
	results := make(chan int, 100)

	// 启动 3 个 worker goroutine
	numWorkers := 3
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// 发送 5 个任务
	numJobs := 5
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // 关闭任务 channel，worker 会退出

	// 收集结果
	for a := 1; a <= numJobs; a++ {
		result := <-results
		fmt.Printf("Result: %d\n", result)
	}

	// Java 对比：
	// ExecutorService executor = Executors.newFixedThreadPool(3);
	// List<Future<Integer>> futures = new ArrayList<>();
	// for (int i = 1; i <= 5; i++) {
	//     futures.add(executor.submit(() -> process(i)));
	// }
	// for (Future<Integer> future : futures) {
	//     Integer result = future.get();
	// }
	// executor.shutdown();

	// Go 的优势：
	// 1. 不需要线程池管理
	// 2. Channel 天然支持生产者-消费者模式
	// 3. 代码更简洁

	fmt.Println()
}

func worker(id int, jobs <-chan int, results chan<- int) {
	// <-chan 只接收，chan<- 只发送（类型安全）
	for job := range jobs { // range 会自动处理 channel 关闭
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(100 * time.Millisecond) // 模拟工作
		results <- job * 2                  // 发送结果
	}
}

// ============================================
// 7. Pipeline 模式
// ============================================

func demonstratePipeline() {
	fmt.Println("=== Pipeline 模式 ===")

	// 阶段 1：生成数字
	numbers := generate(2, 3, 4, 5)

	// 阶段 2：平方
	squares := square(numbers)

	// 阶段 3：消费结果
	for result := range squares {
		fmt.Printf("Result: %d\n", result)
	}

	// Pipeline 的优势：
	// 1. 流式处理：不需要等待所有数据
	// 2. 组合性：可以轻松添加/删除阶段
	// 3. 并发：每个阶段可以并发执行

	// Java 对比：Stream API 类似，但不是真正的并发 pipeline
	// List.of(2, 3, 4, 5).stream()
	//     .map(x -> x * x)
	//     .forEach(System.out::println);

	fmt.Println()
}

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// ============================================
// 8. Fan-out/Fan-in 模式
// ============================================

func demonstrateFanOutFanIn() {
	fmt.Println("=== Fan-out/Fan-in 模式 ===")

	// 输入 channel
	input := generate(1, 2, 3, 4, 5)

	// Fan-out：启动多个 worker 处理同一个输入
	c1 := square(input)
	c2 := square(input)

	// Fan-in：合并多个 channel 的输出
	for result := range merge(c1, c2) {
		fmt.Printf("Result: %d\n", result)
	}

	// 这个模式适合：
	// 1. CPU 密集型任务（并行处理）
	// 2. 多个数据源（合并结果）

	fmt.Println()
}

func merge(cs ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)

	// 为每个输入 channel 启动一个 goroutine
	output := func(c <-chan int) {
		for n := range c {
			out <- n
		}
		wg.Done()
	}

	wg.Add(len(cs))
	for _, c := range cs {
		go output(c)
	}

	// 等待所有输入完成后关闭输出
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// ============================================
// 9. Context 模式（取消和超时）
// ============================================

func demonstrateContext() {
	fmt.Println("=== Context 模式 ===")

	// Context 用于传递取消信号、超时、截止时间
	// 这是 Go 1.7+ 的标准做法

	ch := make(chan int)
	done := make(chan bool)

	// 模拟可取消的 goroutine
	go func() {
		for {
			select {
			case <-done:
				fmt.Println("Goroutine cancelled")
				return
			case ch <- 1:
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()

	// 接收几个值后取消
	for i := 0; i < 3; i++ {
		fmt.Printf("Received: %d\n", <-ch)
	}

	// 发送取消信号
	close(done)
	time.Sleep(100 * time.Millisecond)

	// 实际项目中应该使用 context.Context
	// ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	// defer cancel()

	fmt.Println()
}

// ============================================
// 10. 对比：共享内存 vs Channel
// ============================================

// 方式 1：共享内存 + 锁（Java 风格）
type CounterWithMutex struct {
	mu    sync.Mutex
	count int
}

func (c *CounterWithMutex) Increment() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

func (c *CounterWithMutex) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

// 方式 2：Channel 通信（Go 风格）
type CounterWithChannel struct {
	ops chan func(*int)
}

func NewCounterWithChannel() *CounterWithChannel {
	c := &CounterWithChannel{
		ops: make(chan func(*int)),
	}
	go c.run()
	return c
}

func (c *CounterWithChannel) run() {
	var count int
	for op := range c.ops {
		op(&count) // 执行操作
	}
}

func (c *CounterWithChannel) Increment() {
	c.ops <- func(count *int) {
		*count++
	}
}

func (c *CounterWithChannel) Value() int {
	result := make(chan int)
	c.ops <- func(count *int) {
		result <- *count
	}
	return <-result
}

func demonstrateSharedMemoryVsChannel() {
	fmt.Println("=== 共享内存 vs Channel ===")

	// 方式 1：Mutex
	counter1 := &CounterWithMutex{}
	var wg1 sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg1.Add(1)
		go func() {
			counter1.Increment()
			wg1.Done()
		}()
	}
	wg1.Wait()
	fmt.Printf("Mutex counter: %d\n", counter1.Value())

	// 方式 2：Channel
	counter2 := NewCounterWithChannel()
	var wg2 sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg2.Add(1)
		go func() {
			counter2.Increment()
			wg2.Done()
		}()
	}
	wg2.Wait()
	fmt.Printf("Channel counter: %d\n", counter2.Value())

	// 何时用 Mutex，何时用 Channel？
	// Mutex：
	// - 简单的状态保护
	// - 性能关键路径
	// - 读多写少（sync.RWMutex）
	//
	// Channel：
	// - 数据流动
	// - 协调 goroutine
	// - 传递所有权

	fmt.Println()
}

func main() {
	demonstrateGoroutineBasics()
	demonstrateChannelBasics()
	demonstrateBufferedChannel()
	demonstrateSelect()
	demonstrateTimeout()
	demonstrateWorkerPool()
	demonstratePipeline()
	demonstrateFanOutFanIn()
	demonstrateContext()
	demonstrateSharedMemoryVsChannel()
}

/*
===========================================
核心要点总结
===========================================

1. Goroutine vs Thread：
   - 轻量：2KB vs 1MB+
   - 快速：创建和切换开销小
   - 可扩展：数万个 vs 数百个
   - 调度：Go runtime vs OS

2. Channel vs BlockingQueue：
   - 类型安全：chan T
   - 语法简洁：<- 操作符
   - 关闭语义：close() 通知所有接收者
   - 方向性：<-chan（只读）、chan<-（只写）

3. Select vs Future/Selector：
   - 多路复用：同时等待多个 channel
   - 超时控制：time.After
   - 非阻塞：default 分支
   - 语法简洁：类似 switch

4. 并发模式：
   - Worker Pool：生产者-消费者
   - Pipeline：流式处理
   - Fan-out/Fan-in：并行处理和合并
   - Context：取消和超时

5. 设计哲学：
   - "通过通信共享内存"
   - "不要启动无法停止的 goroutine"
   - "Channel 传递所有权"

6. Mutex vs Channel：
   - Mutex：保护状态
   - Channel：传递数据
   - 原则：能用 channel 就用 channel

7. 性能对比：
   - Goroutine 创建：纳秒级
   - Thread 创建：微秒级
   - Channel 通信：纳秒级（无锁）
   - Mutex：纳秒级（无竞争时）

===========================================
练习题
===========================================

1. 实现一个并发安全的 LRU Cache，
   对比 Mutex 和 Channel 两种实现

2. 实现一个 Web Crawler，使用 goroutine 并发抓取，
   用 channel 传递 URL，限制并发数

3. 实现一个 Rate Limiter（令牌桶算法），
   使用 channel 和 time.Ticker

4. 对比实现：
   - Java: ExecutorService + Future
   - Go: Goroutine + Channel
   体会并发模型的差异

5. 实现一个 Pipeline 处理日志文件：
   读取 -> 解析 -> 过滤 -> 聚合 -> 输出
   每个阶段用独立的 goroutine

===========================================
常见陷阱
===========================================

1. Goroutine 泄漏：
   - 忘记关闭 channel
   - 忘记发送取消信号
   - 使用 pprof 检测

2. Channel 死锁：
   - 向无缓冲 channel 发送但没有接收者
   - 所有 goroutine 都在等待
   - 编译器会检测部分情况

3. 闭包陷阱：
   for i := 0; i < 10; i++ {
       go func() { fmt.Println(i) }() // 错误！
   }
   正确：go func(i int) { ... }(i)

4. 过早优化：
   - 不是所有地方都需要并发
   - 先写正确的串行代码
   - 再根据性能瓶颈优化

===========================================
延伸阅读
===========================================

- Go Concurrency Patterns (Rob Pike)
  https://go.dev/talks/2012/concurrency.slide

- Advanced Go Concurrency Patterns
  https://go.dev/talks/2013/advconc.slide

- Effective Go: Concurrency
  https://go.dev/doc/effective_go#concurrency

*/
