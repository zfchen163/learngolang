package pprof

import (
	"fmt"
	"os"
	"runtime/pprof"
	"time"
)

/*
CPU 性能分析
用于找到 CPU 密集型代码的热点
*/

// CPUProfileExample CPU 分析示例
func CPUProfileExample() {
	// 1. 创建 CPU profile 文件
	f, err := os.Create("cpu.prof")
	if err != nil {
		fmt.Printf("创建 CPU profile 文件失败: %v\n", err)
		return
	}
	defer f.Close()

	// 2. 开始 CPU 分析
	if err := pprof.StartCPUProfile(f); err != nil {
		fmt.Printf("启动 CPU profile 失败: %v\n", err)
		return
	}
	defer pprof.StopCPUProfile()

	fmt.Println("CPU 分析开始...")

	// 3. 执行要分析的代码
	start := time.Now()

	// 模拟 CPU 密集型任务
	result := 0
	for i := 0; i < 100000000; i++ {
		result += i * i
	}

	fmt.Printf("计算完成，结果: %d, 耗时: %v\n", result, time.Since(start))
	fmt.Println("CPU 分析结束，结果保存到 cpu.prof")
	fmt.Println("\n分析方法：")
	fmt.Println("  go tool pprof cpu.prof")
	fmt.Println("  (pprof) top")
	fmt.Println("  (pprof) list CPUProfileExample")
	fmt.Println("  (pprof) web")
}

// OptimizedCPUExample 优化后的 CPU 示例
func OptimizedCPUExample() {
	// 使用并发优化 CPU 密集型任务
	start := time.Now()

	// 将任务分成多个 goroutine
	numWorkers := 4
	chunkSize := 100000000 / numWorkers
	results := make(chan int, numWorkers)

	for i := 0; i < numWorkers; i++ {
		go func(start, end int) {
			result := 0
			for j := start; j < end; j++ {
				result += j * j
			}
			results <- result
		}(i*chunkSize, (i+1)*chunkSize)
	}

	// 收集结果
	total := 0
	for i := 0; i < numWorkers; i++ {
		total += <-results
	}

	fmt.Printf("并发计算完成，结果: %d, 耗时: %v\n", total, time.Since(start))
}

/*
CPU 分析最佳实践：

1. 采样时间：
   - 开发环境：10-30 秒
   - 生产环境：30-60 秒

2. 分析步骤：
   a. 使用 top 命令查看热点函数
   b. 使用 list 命令查看函数源码
   c. 使用 web 命令生成调用图

3. 优化方向：
   - 算法优化：降低时间复杂度
   - 并发优化：使用 goroutine 并行计算
   - 缓存优化：避免重复计算
   - 数据结构优化：使用更高效的数据结构

4. Java 对比：
   Java: jvisualvm, JProfiler, YourKit
   Go:   pprof (内置，零依赖)

示例输出：
(pprof) top
Showing nodes accounting for 2.5s, 100% of 2.5s total
      flat  flat%   sum%        cum   cum%
     2.5s   100%   100%      2.5s   100%  main.CPUProfileExample

flat: 函数自身的 CPU 时间
cum:  函数及其调用的所有函数的 CPU 时间
*/
