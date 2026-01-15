package pprof

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
)

/*
内存性能分析
用于找到内存分配热点和内存泄漏
*/

// MemoryProfileExample 内存分析示例
func MemoryProfileExample() {
	fmt.Println("内存分析开始...")

	// 1. 执行要分析的代码
	data := allocateMemory()

	// 2. 触发 GC，获取准确的内存统计
	runtime.GC()

	// 3. 创建内存 profile 文件
	f, err := os.Create("mem.prof")
	if err != nil {
		fmt.Printf("创建内存 profile 文件失败: %v\n", err)
		return
	}
	defer f.Close()

	// 4. 写入内存 profile
	if err := pprof.WriteHeapProfile(f); err != nil {
		fmt.Printf("写入内存 profile 失败: %v\n", err)
		return
	}

	// 5. 打印内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("分配内存: %d MB\n", len(data))
	fmt.Printf("堆内存: %d MB\n", m.Alloc/1024/1024)
	fmt.Printf("系统内存: %d MB\n", m.Sys/1024/1024)
	fmt.Printf("GC 次数: %d\n", m.NumGC)
	fmt.Println("内存分析结束，结果保存到 mem.prof")
	fmt.Println("\n分析方法：")
	fmt.Println("  go tool pprof mem.prof")
	fmt.Println("  (pprof) top")
	fmt.Println("  (pprof) list allocateMemory")
	fmt.Println("  (pprof) web")

	// 保持引用，防止被 GC
	_ = data
}

// allocateMemory 分配内存（未优化版本）
func allocateMemory() [][]byte {
	var data [][]byte

	// 分配 1000 个 1MB 的切片
	for i := 0; i < 1000; i++ {
		chunk := make([]byte, 1024*1024)
		data = append(data, chunk)
	}

	return data
}

// OptimizedMemoryExample 优化后的内存分配
func OptimizedMemoryExample() {
	fmt.Println("优化后的内存分配...")

	// 预分配容量，减少内存重新分配
	data := make([][]byte, 0, 1000)

	for i := 0; i < 1000; i++ {
		chunk := make([]byte, 1024*1024)
		data = append(data, chunk)
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("优化后堆内存: %d MB\n", m.Alloc/1024/1024)
	fmt.Printf("GC 次数: %d\n", m.NumGC)

	_ = data
}

// MemoryLeakExample 内存泄漏示例
func MemoryLeakExample() {
	fmt.Println("内存泄漏检测...")

	// 全局变量持有大量数据（模拟泄漏）
	leakedData := make([][]byte, 0)

	for i := 0; i < 100; i++ {
		chunk := make([]byte, 1024*1024)
		leakedData = append(leakedData, chunk)
	}

	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("泄漏内存: %d MB\n", m.Alloc/1024/1024)
	fmt.Println("提示：使用 pprof 对比两次内存快照，找到泄漏点")

	// 故意保持引用，模拟泄漏
	_ = leakedData
}

/*
内存分析最佳实践：

1. 分析类型：
   - inuse_space: 当前使用的内存（默认）
   - inuse_objects: 当前对象数量
   - alloc_space: 累计分配的内存
   - alloc_objects: 累计分配的对象数量

2. 分析命令：
   # 查看当前内存使用
   go tool pprof -inuse_space mem.prof

   # 查看累计内存分配
   go tool pprof -alloc_space mem.prof

3. 内存泄漏检测：
   a. 在不同时间点生成多个内存 profile
   b. 使用 pprof -base 对比差异
   c. 找到持续增长的内存分配点

   go tool pprof -base mem1.prof mem2.prof

4. 优化方向：
   - 预分配：make([]T, 0, capacity)
   - 对象池：sync.Pool
   - 减少逃逸：使用值类型而非指针
   - 及时释放：设置为 nil，帮助 GC

5. Java 对比：
   Java: jmap, jhat, MAT (Eclipse Memory Analyzer)
   Go:   pprof heap (更轻量，实时分析)

示例输出：
(pprof) top
Showing nodes accounting for 1024MB, 100% of 1024MB total
      flat  flat%   sum%        cum   cum%
   1024MB   100%   100%    1024MB   100%  main.allocateMemory

flat: 函数自身分配的内存
cum:  函数及其调用的所有函数分配的内存

常见内存问题：
1. 切片容量不足：频繁扩容导致内存分配
2. 字符串拼接：使用 + 导致大量临时对象
3. 闭包捕获：goroutine 持有大对象引用
4. 全局变量：长期持有不再使用的数据
*/
