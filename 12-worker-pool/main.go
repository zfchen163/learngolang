package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

/*
===========================================
Demo 12: Worker Pool 模式（生产级）
===========================================

Go vs Java 优势：
1. goroutine 轻量：可创建数万个 worker，Java Thread 通常数百个
2. channel 通信：天然支持生产者-消费者模式，Java 需要 BlockingQueue
3. select 多路复用：优雅处理多个 channel，Java 需要复杂的线程协调
4. 资源占用低：Go worker pool ~50MB，Java ThreadPoolExecutor ~200MB+

应用场景：
- 任务队列处理
- 批量数据处理
- 异步任务调度
- 消息队列消费
*/

// ============================================
// 任务定义
// ============================================

type Task struct {
	ID      int
	Payload interface{}
}

type Result struct {
	TaskID int
	Data   interface{}
	Error  error
}

// ============================================
// 简单 Worker Pool
// ============================================

type SimpleWorkerPool struct {
	workerCount int
	taskQueue   chan Task
	resultQueue chan Result
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewSimpleWorkerPool 创建简单 Worker Pool
func NewSimpleWorkerPool(workerCount, queueSize int) *SimpleWorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &SimpleWorkerPool{
		workerCount: workerCount,
		taskQueue:   make(chan Task, queueSize),
		resultQueue: make(chan Result, queueSize),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start 启动 Worker Pool
func (p *SimpleWorkerPool) Start() {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("✓ Started %d workers", p.workerCount)
}

// worker 工作协程
func (p *SimpleWorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case task, ok := <-p.taskQueue:
			if !ok {
				log.Printf("Worker %d: task queue closed, exiting", id)
				return
			}

			// 处理任务
			result := p.processTask(id, task)
			p.resultQueue <- result

		case <-p.ctx.Done():
			log.Printf("Worker %d: context cancelled, exiting", id)
			return
		}
	}
}

// processTask 处理任务（模拟业务逻辑）
func (p *SimpleWorkerPool) processTask(workerID int, task Task) Result {
	// 模拟耗时操作
	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)

	log.Printf("Worker %d processing task %d", workerID, task.ID)

	return Result{
		TaskID: task.ID,
		Data:   fmt.Sprintf("Processed by worker %d", workerID),
		Error:  nil,
	}
}

// Submit 提交任务
func (p *SimpleWorkerPool) Submit(task Task) {
	p.taskQueue <- task
}

// Stop 停止 Worker Pool
func (p *SimpleWorkerPool) Stop() {
	close(p.taskQueue)
	p.wg.Wait()
	close(p.resultQueue)
	log.Println("✓ Worker pool stopped")
}

// Results 获取结果 channel
func (p *SimpleWorkerPool) Results() <-chan Result {
	return p.resultQueue
}

// ============================================
// 高级 Worker Pool（带优雅关闭）
// ============================================

type AdvancedWorkerPool struct {
	workerCount int
	taskQueue   chan Task
	resultQueue chan Result
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	once        sync.Once
}

// NewAdvancedWorkerPool 创建高级 Worker Pool
func NewAdvancedWorkerPool(workerCount, queueSize int) *AdvancedWorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &AdvancedWorkerPool{
		workerCount: workerCount,
		taskQueue:   make(chan Task, queueSize),
		resultQueue: make(chan Result, queueSize),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start 启动 Worker Pool
func (p *AdvancedWorkerPool) Start(processor func(Task) Result) {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i, processor)
	}
	log.Printf("✓ Started %d advanced workers", p.workerCount)
}

// worker 工作协程
func (p *AdvancedWorkerPool) worker(id int, processor func(Task) Result) {
	defer p.wg.Done()

	for {
		select {
		case task, ok := <-p.taskQueue:
			if !ok {
				return
			}

			// 使用自定义处理器
			result := processor(task)
			p.resultQueue <- result

		case <-p.ctx.Done():
			return
		}
	}
}

// Submit 提交任务
func (p *AdvancedWorkerPool) Submit(task Task) error {
	select {
	case p.taskQueue <- task:
		return nil
	case <-p.ctx.Done():
		return fmt.Errorf("worker pool is shutting down")
	}
}

// Shutdown 优雅关闭
func (p *AdvancedWorkerPool) Shutdown(timeout time.Duration) error {
	p.once.Do(func() {
		close(p.taskQueue)
	})

	// 等待所有任务完成或超时
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		close(p.resultQueue)
		log.Println("✓ Advanced worker pool shutdown gracefully")
		return nil
	case <-time.After(timeout):
		p.cancel()
		return fmt.Errorf("shutdown timeout")
	}
}

// Results 获取结果 channel
func (p *AdvancedWorkerPool) Results() <-chan Result {
	return p.resultQueue
}

// ============================================
// 动态 Worker Pool（可调整 worker 数量）
// ============================================

type DynamicWorkerPool struct {
	minWorkers  int
	maxWorkers  int
	taskQueue   chan Task
	resultQueue chan Result
	workerCount int
	mu          sync.Mutex
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewDynamicWorkerPool 创建动态 Worker Pool
func NewDynamicWorkerPool(minWorkers, maxWorkers, queueSize int) *DynamicWorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &DynamicWorkerPool{
		minWorkers:  minWorkers,
		maxWorkers:  maxWorkers,
		workerCount: minWorkers,
		taskQueue:   make(chan Task, queueSize),
		resultQueue: make(chan Result, queueSize),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start 启动动态 Worker Pool
func (p *DynamicWorkerPool) Start() {
	for i := 0; i < p.minWorkers; i++ {
		p.addWorker()
	}
	log.Printf("✓ Started dynamic worker pool with %d workers", p.minWorkers)
}

// addWorker 添加 worker
func (p *DynamicWorkerPool) addWorker() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.workerCount >= p.maxWorkers {
		return
	}

	p.workerCount++
	p.wg.Add(1)

	go func(id int) {
		defer p.wg.Done()
		defer func() {
			p.mu.Lock()
			p.workerCount--
			p.mu.Unlock()
		}()

		for {
			select {
			case task, ok := <-p.taskQueue:
				if !ok {
					return
				}

				// 处理任务
				time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
				p.resultQueue <- Result{
					TaskID: task.ID,
					Data:   fmt.Sprintf("Processed by worker %d", id),
				}

			case <-p.ctx.Done():
				return
			}
		}
	}(p.workerCount)
}

// Submit 提交任务
func (p *DynamicWorkerPool) Submit(task Task) {
	p.taskQueue <- task
}

// ScaleUp 扩容 worker
func (p *DynamicWorkerPool) ScaleUp(count int) {
	for i := 0; i < count; i++ {
		p.addWorker()
	}
	log.Printf("✓ Scaled up to %d workers", p.workerCount)
}

// Stop 停止
func (p *DynamicWorkerPool) Stop() {
	close(p.taskQueue)
	p.wg.Wait()
	close(p.resultQueue)
	log.Println("✓ Dynamic worker pool stopped")
}

// Results 获取结果
func (p *DynamicWorkerPool) Results() <-chan Result {
	return p.resultQueue
}

// ============================================
// 实战场景：批量数据处理
// ============================================

type DataRecord struct {
	ID   int
	Data string
}

// BatchProcessor 批量数据处理器
type BatchProcessor struct {
	pool        *AdvancedWorkerPool
	batchSize   int
	flushTicker *time.Ticker
	buffer      []Task
	mu          sync.Mutex
}

// NewBatchProcessor 创建批量处理器
func NewBatchProcessor(workerCount, batchSize int, flushInterval time.Duration) *BatchProcessor {
	pool := NewAdvancedWorkerPool(workerCount, batchSize*2)

	processor := func(task Task) Result {
		// 批量处理逻辑
		records := task.Payload.([]DataRecord)
		time.Sleep(50 * time.Millisecond) // 模拟处理

		return Result{
			TaskID: task.ID,
			Data:   fmt.Sprintf("Processed %d records", len(records)),
		}
	}

	pool.Start(processor)

	bp := &BatchProcessor{
		pool:        pool,
		batchSize:   batchSize,
		flushTicker: time.NewTicker(flushInterval),
		buffer:      make([]Task, 0, batchSize),
	}

	// 定时刷新
	go bp.autoFlush()

	return bp
}

// Add 添加数据
func (bp *BatchProcessor) Add(record DataRecord) {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	bp.buffer = append(bp.buffer, Task{
		ID:      record.ID,
		Payload: []DataRecord{record},
	})

	if len(bp.buffer) >= bp.batchSize {
		bp.flush()
	}
}

// flush 刷新缓冲区
func (bp *BatchProcessor) flush() {
	if len(bp.buffer) == 0 {
		return
	}

	// 合并为批量任务
	batchTask := Task{
		ID:      bp.buffer[0].ID,
		Payload: make([]DataRecord, 0, len(bp.buffer)),
	}

	for _, task := range bp.buffer {
		records := task.Payload.([]DataRecord)
		batchTask.Payload = append(batchTask.Payload.([]DataRecord), records...)
	}

	bp.pool.Submit(batchTask)
	bp.buffer = bp.buffer[:0]
}

// autoFlush 自动刷新
func (bp *BatchProcessor) autoFlush() {
	for range bp.flushTicker.C {
		bp.mu.Lock()
		bp.flush()
		bp.mu.Unlock()
	}
}

// Stop 停止
func (bp *BatchProcessor) Stop() {
	bp.flushTicker.Stop()
	bp.mu.Lock()
	bp.flush()
	bp.mu.Unlock()
	bp.pool.Shutdown(5 * time.Second)
}

// Results 获取结果
func (bp *BatchProcessor) Results() <-chan Result {
	return bp.pool.Results()
}

// ============================================
// 主函数演示
// ============================================

func main() {
	rand.Seed(time.Now().UnixNano())

	// 1. 简单 Worker Pool
	log.Println("\n=== 1. Simple Worker Pool ===")
	simplePool := NewSimpleWorkerPool(3, 10)
	simplePool.Start()

	// 提交任务
	go func() {
		for i := 1; i <= 10; i++ {
			simplePool.Submit(Task{ID: i, Payload: fmt.Sprintf("Task %d", i)})
		}
	}()

	// 收集结果
	go func() {
		for result := range simplePool.Results() {
			if result.Error != nil {
				log.Printf("✗ Task %d failed: %v", result.TaskID, result.Error)
			} else {
				log.Printf("✓ Task %d: %v", result.TaskID, result.Data)
			}
		}
	}()

	time.Sleep(2 * time.Second)
	simplePool.Stop()

	// 2. 高级 Worker Pool（自定义处理器）
	log.Println("\n=== 2. Advanced Worker Pool ===")
	advancedPool := NewAdvancedWorkerPool(5, 20)

	// 自定义处理器
	processor := func(task Task) Result {
		time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
		return Result{
			TaskID: task.ID,
			Data:   fmt.Sprintf("Custom processed: %v", task.Payload),
		}
	}

	advancedPool.Start(processor)

	// 提交任务
	for i := 1; i <= 15; i++ {
		advancedPool.Submit(Task{ID: i, Payload: fmt.Sprintf("Advanced task %d", i)})
	}

	// 收集结果
	go func() {
		for result := range advancedPool.Results() {
			log.Printf("✓ Task %d completed: %v", result.TaskID, result.Data)
		}
	}()

	time.Sleep(2 * time.Second)
	advancedPool.Shutdown(5 * time.Second)

	// 3. 动态 Worker Pool
	log.Println("\n=== 3. Dynamic Worker Pool ===")
	dynamicPool := NewDynamicWorkerPool(2, 10, 20)
	dynamicPool.Start()

	// 提交任务
	go func() {
		for i := 1; i <= 20; i++ {
			dynamicPool.Submit(Task{ID: i, Payload: fmt.Sprintf("Dynamic task %d", i)})

			// 任务多时扩容
			if i == 10 {
				dynamicPool.ScaleUp(3)
			}
		}
	}()

	// 收集结果
	go func() {
		for result := range dynamicPool.Results() {
			log.Printf("✓ Task %d: %v", result.TaskID, result.Data)
		}
	}()

	time.Sleep(3 * time.Second)
	dynamicPool.Stop()

	// 4. 批量数据处理
	log.Println("\n=== 4. Batch Processor ===")
	batchProcessor := NewBatchProcessor(3, 5, 1*time.Second)

	// 添加数据
	go func() {
		for i := 1; i <= 12; i++ {
			batchProcessor.Add(DataRecord{
				ID:   i,
				Data: fmt.Sprintf("Record %d", i),
			})
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// 收集结果
	go func() {
		for result := range batchProcessor.Results() {
			log.Printf("✓ Batch %d: %v", result.TaskID, result.Data)
		}
	}()

	time.Sleep(3 * time.Second)
	batchProcessor.Stop()

	log.Println("\n=== Demo Completed ===")
}

/*
===========================================
生产环境最佳实践
===========================================

1. Worker 数量选择：
   - CPU 密集型：worker 数 = CPU 核心数
   - IO 密集型：worker 数 = CPU 核心数 * 2-4
   - 根据实际负载调整

2. 队列大小：
   - 过小：生产者阻塞
   - 过大：内存占用高
   - 通常设置为 worker 数的 2-10 倍

3. 优雅关闭：
   - 停止接收新任务
   - 等待现有任务完成
   - 设置超时时间
   - 清理资源

4. 错误处理：
   - 捕获 panic
   - 记录错误日志
   - 重试机制
   - 死信队列

5. 监控指标：
   - 任务处理速度
   - 队列长度
   - Worker 利用率
   - 错误率

6. 性能优化：
   - 批量处理
   - 预分配内存
   - 避免锁竞争
   - 使用对象池

===========================================
Go vs Java 性能对比
===========================================

并发模型：
- Go: goroutine (2KB 初始栈)
- Java: Thread (1MB+ 栈)

Worker 数量：
- Go: 可创建数万个 goroutine
- Java: 通常数百个线程

内存占用：
- Go Worker Pool: ~50MB (1000 workers)
- Java ThreadPoolExecutor: ~200MB+ (100 threads)

通信机制：
- Go: channel (类型安全，无锁)
- Java: BlockingQueue (需要锁)

代码复杂度：
- Go: ~100 行实现完整 Worker Pool
- Java: ~200+ 行 + 第三方库

===========================================
实战场景
===========================================

1. 消息队列消费：
   - Kafka/RabbitMQ 消息处理
   - 并发消费提高吞吐量
   - 批量提交提高效率

2. 数据采集：
   - 并发爬取多个网站
   - 限流避免被封
   - 数据清洗和入库

3. 批量任务：
   - 批量发送邮件/短信
   - 批量数据导入
   - 批量文件处理

4. 异步任务：
   - 后台任务处理
   - 定时任务调度
   - 延迟任务执行

===========================================
运行前准备
===========================================

1. 无需额外依赖（使用标准库）

2. 运行：
   go run main.go

3. 调整参数：
   - 修改 worker 数量
   - 修改队列大小
   - 修改任务数量
   - 观察性能差异

*/
