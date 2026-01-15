package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

/*
定时任务（Cron）
Java 对比：类似 Spring @Scheduled / Quartz
Go 优势：
1. 轻量级，无依赖
2. 支持秒级精度
3. 并发安全
4. 易于集成

本示例演示：
1. 基础 Cron 任务
2. 多种时间表达式
3. 任务管理（添加/删除）
4. 任务执行统计
5. 分布式定时任务（概念）
6. 实际应用场景
*/

// TaskStats 任务统计
type TaskStats struct {
	mu          sync.RWMutex
	executions  map[string]int
	lastRun     map[string]time.Time
	errors      map[string]int
}

// NewTaskStats 创建任务统计
func NewTaskStats() *TaskStats {
	return &TaskStats{
		executions: make(map[string]int),
		lastRun:    make(map[string]time.Time),
		errors:     make(map[string]int),
	}
}

// RecordExecution 记录执行
func (ts *TaskStats) RecordExecution(taskName string) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.executions[taskName]++
	ts.lastRun[taskName] = time.Now()
}

// RecordError 记录错误
func (ts *TaskStats) RecordError(taskName string) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.errors[taskName]++
}

// GetStats 获取统计信息
func (ts *TaskStats) GetStats(taskName string) (executions int, lastRun time.Time, errors int) {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.executions[taskName], ts.lastRun[taskName], ts.errors[taskName]
}

// TaskManager 任务管理器
type TaskManager struct {
	cron *cron.Cron
	stats *TaskStats
	tasks map[string]cron.EntryID
	mu    sync.RWMutex
}

// NewTaskManager 创建任务管理器
func NewTaskManager() *TaskManager {
	// 支持秒级精度
	c := cron.New(cron.WithSeconds())

	return &TaskManager{
		cron:  c,
		stats: NewTaskStats(),
		tasks: make(map[string]cron.EntryID),
	}
}

// AddTask 添加任务
func (tm *TaskManager) AddTask(name, spec string, cmd func()) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// 包装任务，添加统计
	wrappedCmd := func() {
		defer func() {
			if r := recover(); r != nil {
				tm.stats.RecordError(name)
				log.Printf("任务 %s 执行失败: %v", name, r)
			}
		}()

		start := time.Now()
		cmd()
		duration := time.Since(start)

		tm.stats.RecordExecution(name)
		log.Printf("任务 %s 执行完成，耗时: %v", name, duration)
	}

	entryID, err := tm.cron.AddFunc(spec, wrappedCmd)
	if err != nil {
		return fmt.Errorf("添加任务失败: %w", err)
	}

	tm.tasks[name] = entryID
	log.Printf("任务 %s 已添加，调度: %s", name, spec)
	return nil
}

// RemoveTask 删除任务
func (tm *TaskManager) RemoveTask(name string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	entryID, exists := tm.tasks[name]
	if !exists {
		return fmt.Errorf("任务 %s 不存在", name)
	}

	tm.cron.Remove(entryID)
	delete(tm.tasks, name)
	log.Printf("任务 %s 已删除", name)
	return nil
}

// Start 启动任务管理器
func (tm *TaskManager) Start() {
	tm.cron.Start()
	log.Println("任务管理器已启动")
}

// Stop 停止任务管理器
func (tm *TaskManager) Stop() {
	ctx := tm.cron.Stop()
	log.Println("等待任务完成...")
	<-ctx.Done()
	log.Println("任务管理器已停止")
}

// GetStats 获取任务统计
func (tm *TaskManager) GetStats(name string) (executions int, lastRun time.Time, errors int) {
	return tm.stats.GetStats(name)
}

// ListTasks 列出所有任务
func (tm *TaskManager) ListTasks() []string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	names := make([]string, 0, len(tm.tasks))
	for name := range tm.tasks {
		names = append(names, name)
	}
	return names
}

// ==================== 示例任务 ====================

// 示例任务 1: 每 5 秒执行一次
func taskEvery5Seconds() {
	fmt.Println("  [任务] 每 5 秒执行 - 当前时间:", time.Now().Format("15:04:05"))
}

// 示例任务 2: 每分钟执行一次
func taskEveryMinute() {
	fmt.Println("  [任务] 每分钟执行 - 当前时间:", time.Now().Format("15:04:05"))
}

// 示例任务 3: 每天凌晨执行
func taskDaily() {
	fmt.Println("  [任务] 每天凌晨执行 - 当前时间:", time.Now().Format("2006-01-02 15:04:05"))
}

// 示例任务 4: 每周一执行
func taskWeekly() {
	fmt.Println("  [任务] 每周一执行 - 当前时间:", time.Now().Format("2006-01-02 15:04:05"))
}

// 示例任务 5: 带参数的任务
func createTaskWithParams(name string) func() {
	return func() {
		fmt.Printf("  [任务] %s - 当前时间: %s\n", name, time.Now().Format("15:04:05"))
	}
}

// 示例任务 6: 模拟数据处理
func dataProcessingTask() {
	fmt.Println("  [任务] 数据处理任务开始...")
	time.Sleep(100 * time.Millisecond) // 模拟处理时间
	fmt.Println("  [任务] 数据处理任务完成")
}

// 示例任务 7: 模拟错误任务
func errorTask() {
	panic("模拟任务执行错误")
}

// ==================== Cron 表达式示例 ====================

func printCronExamples() {
	fmt.Println("\nCron 表达式示例：")
	fmt.Println("  */5 * * * * *     - 每 5 秒执行")
	fmt.Println("  0 * * * * *      - 每分钟执行")
	fmt.Println("  0 */5 * * * *    - 每 5 分钟执行")
	fmt.Println("  0 0 * * * *      - 每小时执行")
	fmt.Println("  0 0 0 * * *      - 每天凌晨执行")
	fmt.Println("  0 0 0 * * 1      - 每周一凌晨执行")
	fmt.Println("  0 0 0 1 * *      - 每月 1 号凌晨执行")
	fmt.Println("  0 0 9-17 * * 1-5 - 工作日上午 9 点到下午 5 点每小时执行")
	fmt.Println("  0 30 14 * * *    - 每天下午 2:30 执行")
}

func main() {
	fmt.Println("=== 定时任务（Cron）===\n")

	// 创建任务管理器
	taskManager := NewTaskManager()

	// 1. 添加基础任务
	fmt.Println("1. 添加基础任务")

	// 每 5 秒执行
	if err := taskManager.AddTask("every-5-seconds", "*/5 * * * * *", taskEvery5Seconds); err != nil {
		log.Printf("添加任务失败: %v", err)
	}

	// 每分钟执行
	if err := taskManager.AddTask("every-minute", "0 * * * * *", taskEveryMinute); err != nil {
		log.Printf("添加任务失败: %v", err)
	}

	// 2. 添加带参数的任务
	fmt.Println("\n2. 添加带参数的任务")
	customTask := createTaskWithParams("自定义任务")
	if err := taskManager.AddTask("custom-task", "*/10 * * * * *", customTask); err != nil {
		log.Printf("添加任务失败: %v", err)
	}

	// 3. 添加数据处理任务
	fmt.Println("\n3. 添加数据处理任务")
	if err := taskManager.AddTask("data-processing", "*/15 * * * * *", dataProcessingTask); err != nil {
		log.Printf("添加任务失败: %v", err)
	}

	// 4. 启动任务管理器
	fmt.Println("\n4. 启动任务管理器")
	taskManager.Start()

	// 5. 运行一段时间后查看统计
	fmt.Println("\n5. 运行 30 秒后查看统计...")
	time.Sleep(30 * time.Second)

	// 查看任务统计
	fmt.Println("\n任务执行统计：")
	for _, taskName := range taskManager.ListTasks() {
		executions, lastRun, errors := taskManager.GetStats(taskName)
		fmt.Printf("  任务: %s\n", taskName)
		fmt.Printf("    执行次数: %d\n", executions)
		fmt.Printf("    最后执行: %s\n", lastRun.Format("15:04:05"))
		fmt.Printf("    错误次数: %d\n", errors)
	}

	// 6. 动态添加/删除任务
	fmt.Println("\n6. 动态管理任务")
	newTask := createTaskWithParams("动态添加的任务")
	if err := taskManager.AddTask("dynamic-task", "*/20 * * * * *", newTask); err != nil {
		log.Printf("添加任务失败: %v", err)
	} else {
		fmt.Println("  ✅ 动态任务已添加")
		time.Sleep(25 * time.Second)

		if err := taskManager.RemoveTask("dynamic-task"); err != nil {
			log.Printf("删除任务失败: %v", err)
		} else {
			fmt.Println("  ✅ 动态任务已删除")
		}
	}

	// 7. Cron 表达式示例
	printCronExamples()

	// 8. 停止任务管理器
	fmt.Println("\n7. 停止任务管理器")
	taskManager.Stop()

	fmt.Println("\n✅ 定时任务示例完成！")
	fmt.Println("\n提示：")
	fmt.Println("  1. Cron 表达式支持秒级精度（6 位）")
	fmt.Println("  2. 使用 AddFunc 添加任务")
	fmt.Println("  3. 使用 Remove 删除任务")
	fmt.Println("  4. 任务执行是并发安全的")
	fmt.Println("  5. 生产环境建议添加任务执行日志")
	fmt.Println("  6. 分布式环境需要使用分布式锁")
}

/*
定时任务最佳实践：

1. Cron 表达式：
   ✅ 使用标准格式：秒 分 时 日 月 周
   ✅ 避免过于频繁的任务
   ✅ 考虑时区问题

2. 任务设计：
   ✅ 任务应该是幂等的
   ✅ 添加超时控制
   ✅ 记录执行日志
   ✅ 处理错误和重试

3. 性能优化：
   ✅ 避免长时间运行的任务
   ✅ 使用 goroutine 并发执行
   ✅ 监控任务执行时间

4. 分布式环境：
   ✅ 使用分布式锁（Redis/Etcd）
   ✅ 确保任务只执行一次
   ✅ 处理节点故障

5. 监控和告警：
   ✅ 记录任务执行统计
   ✅ 监控任务失败率
   ✅ 设置告警规则

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 定时任务库      │ Quartz/Spring    │ cron            │
│ Cron 表达式     │ 5 位或 6 位      │ 6 位（秒级）    │
│ 任务管理        │ Scheduler        │ TaskManager     │
│ 分布式          │ Quartz Cluster  │ 需要自己实现    │
│ 性能            │ 中等             │ 高              │
└─────────────────┴──────────────────┴─────────────────┘

Go cron 优势：
1. 轻量级，无依赖
2. 支持秒级精度
3. 并发安全
4. API 简洁
5. 性能优秀

运行示例：
go run main.go

安装依赖：
go get github.com/robfig/cron/v3
*/
