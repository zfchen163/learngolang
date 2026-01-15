package benchmark

import (
	"testing"
)

/*
Slice 性能测试
Java 对比：类似 JMH (Java Microbenchmark Harness)
Go 优势：内置 benchmark 工具，无需第三方依赖

运行方法：
go test -bench=. -benchmem
go test -bench=BenchmarkSliceAppend -benchmem
go test -bench=. -benchmem -cpuprofile=cpu.prof
go tool pprof cpu.prof
*/

// BenchmarkSliceAppendNoPrealloc 未预分配容量
func BenchmarkSliceAppendNoPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var data []int
		for j := 0; j < 10000; j++ {
			data = append(data, j)
		}
	}
}

// BenchmarkSliceAppendWithPrealloc 预分配容量
func BenchmarkSliceAppendWithPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		data := make([]int, 0, 10000)
		for j := 0; j < 10000; j++ {
			data = append(data, j)
		}
	}
}

// BenchmarkSliceAppendWithMake 直接使用 make
func BenchmarkSliceAppendWithMake(b *testing.B) {
	for i := 0; i < b.N; i++ {
		data := make([]int, 10000)
		for j := 0; j < 10000; j++ {
			data[j] = j
		}
	}
}

// BenchmarkSliceCopy 切片复制
func BenchmarkSliceCopy(b *testing.B) {
	src := make([]int, 10000)
	for i := 0; i < len(src); i++ {
		src[i] = i
	}

	b.ResetTimer() // 重置计时器，排除准备数据的时间

	for i := 0; i < b.N; i++ {
		dst := make([]int, len(src))
		copy(dst, src)
		_ = dst // 使用变量避免编译错误
	}
}

// BenchmarkSliceAppendCopy 使用 append 复制
func BenchmarkSliceAppendCopy(b *testing.B) {
	src := make([]int, 10000)
	for i := 0; i < len(src); i++ {
		src[i] = i
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dst := append([]int(nil), src...)
		_ = dst // 使用变量避免编译错误
	}
}

/*
Benchmark 结果解读：

BenchmarkSliceAppendNoPrealloc-8        1000    1234567 ns/op    123456 B/op    12 allocs/op
BenchmarkSliceAppendWithPrealloc-8      5000     234567 ns/op     80896 B/op     1 allocs/op
BenchmarkSliceAppendWithMake-8         10000     123456 ns/op     80896 B/op     1 allocs/op

字段说明：
- BenchmarkSliceAppendNoPrealloc-8: 函数名-GOMAXPROCS
- 1000: 执行次数（b.N）
- 1234567 ns/op: 每次操作耗时（纳秒）
- 123456 B/op: 每次操作分配的内存（字节）
- 12 allocs/op: 每次操作的内存分配次数

优化效果：
1. 预分配容量：性能提升 5 倍，内存分配减少 12 倍
2. 直接使用 make：性能提升 10 倍

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 性能测试框架    │ JMH              │ go test -bench  │
│ 预热            │ @Warmup          │ 自动预热        │
│ 内存分析        │ -prof gc         │ -benchmem       │
│ CPU 分析        │ -prof perf       │ -cpuprofile     │
│ 结果格式        │ JSON/CSV         │ 文本            │
└─────────────────┴──────────────────┴─────────────────┘

最佳实践：
1. 使用 b.ResetTimer() 排除准备数据的时间
2. 使用 b.StopTimer() 和 b.StartTimer() 排除非核心代码
3. 使用 -benchmem 查看内存分配
4. 使用 -cpuprofile 生成 CPU profile
5. 使用 benchcmp 对比优化前后的结果

高级用法：
# 运行特定测试
go test -bench=BenchmarkSliceAppend -benchmem

# 指定运行时间
go test -bench=. -benchtime=10s

# 指定运行次数
go test -bench=. -benchtime=1000x

# 生成 CPU profile
go test -bench=. -cpuprofile=cpu.prof

# 生成内存 profile
go test -bench=. -memprofile=mem.prof

# 对比结果（需要安装 benchcmp）
go test -bench=. > old.txt
# 修改代码后
go test -bench=. > new.txt
benchcmp old.txt new.txt
*/
