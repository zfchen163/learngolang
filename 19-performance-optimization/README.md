# 19-performance-optimization：性能优化与分析

> **面向 Java 工程师的 Go 性能优化实战**

## 📋 项目概述

这是一个**完整的性能优化工具箱**，包含：
- pprof 性能分析（CPU、内存、Goroutine、阻塞）
- Benchmark 性能测试（Slice、Map、并发）
- 常见优化技巧（字符串、JSON、对象池）

## 🎯 学习目标

1. 掌握 pprof 性能分析工具
2. 学会编写 Benchmark 测试
3. 了解常见性能优化技巧
4. 对比 Go 和 Java 的性能差异

## 📁 项目结构

```
19-performance-optimization/
├── main.go                  # 主程序（pprof HTTP 服务）
├── pprof/
│   ├── cpu_profile.go       # CPU 性能分析
│   ├── mem_profile.go       # 内存分析
│   └── goroutine_leak.go    # Goroutine 泄漏检测
├── benchmark/
│   ├── slice_test.go        # Slice 性能测试
│   ├── map_test.go          # Map 性能测试
│   └── concurrent_test.go   # 并发性能测试
├── optimization/
│   ├── string_concat.go     # 字符串拼接优化
│   ├── json_marshal.go      # JSON 序列化优化
│   └── pool_usage.go        # sync.Pool 使用
└── README.md
```

## 🚀 快速开始

### 1. 运行 pprof 服务

```bash
cd 19-performance-optimization
go run main.go
```

访问：http://localhost:6060/debug/pprof/

### 2. 使用 pprof 分析

```bash
# CPU 分析（采样 30 秒）
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 内存分析
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutine 分析
go tool pprof http://localhost:6060/debug/pprof/goroutine

# 阻塞分析
go tool pprof http://localhost:6060/debug/pprof/block

# 生成火焰图
go tool pprof -http=:8080 http://localhost:6060/debug/pprof/profile?seconds=30
```

### 3. 运行 Benchmark 测试

```bash
# 运行所有 benchmark
go test ./benchmark/... -bench=. -benchmem

# 运行特定 benchmark
go test ./benchmark -bench=BenchmarkSliceAppend -benchmem

# 生成 CPU profile
go test ./benchmark -bench=. -cpuprofile=cpu.prof

# 生成内存 profile
go test ./benchmark -bench=. -memprofile=mem.prof

# 对比优化前后
go test ./benchmark -bench=BenchmarkSliceAppendNoPrealloc > old.txt
# 修改代码后
go test ./benchmark -bench=BenchmarkSliceAppendWithPrealloc > new.txt
benchcmp old.txt new.txt
```

## 📊 性能分析工具对比

### Go vs Java

| 功能 | Java | Go |
|-----|------|-----|
| CPU 分析 | JProfiler, VisualVM | pprof profile |
| 内存分析 | jmap, MAT | pprof heap |
| 线程分析 | jstack | pprof goroutine |
| 锁竞争分析 | JMC | pprof block/mutex |
| 性能测试 | JMH | go test -bench |
| 火焰图 | async-profiler | pprof -http |
| 安装 | 需要第三方工具 | 内置 |
| 性能开销 | ~20% | ~5% |
| 生产环境 | 谨慎使用 | 可以使用 |

## 🔍 pprof 使用指南

### 1. CPU 分析

**场景**：找到 CPU 密集型代码的热点

```bash
# 采样 30 秒
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 常用命令
(pprof) top          # 显示 top 10 函数
(pprof) top -cum     # 按累计时间排序
(pprof) list funcName # 显示函数源码
(pprof) web          # 生成调用图
(pprof) pdf          # 生成 PDF 报告
```

**输出解读**：
```
      flat  flat%   sum%        cum   cum%
     2.5s   50%    50%      2.5s   50%  main.fibonacci
     1.5s   30%    80%      1.5s   30%  runtime.mallocgc
```

- `flat`: 函数自身的 CPU 时间
- `cum`: 函数及其调用的所有函数的 CPU 时间

### 2. 内存分析

**场景**：找到内存分配热点和内存泄漏

```bash
# 内存分析
go tool pprof http://localhost:6060/debug/pprof/heap

# 查看当前内存使用
(pprof) top -inuse_space

# 查看累计内存分配
(pprof) top -alloc_space

# 对比两次快照（检测泄漏）
go tool pprof -base mem1.prof mem2.prof
```

### 3. Goroutine 分析

**场景**：检测 Goroutine 泄漏

```bash
# Goroutine 分析
go tool pprof http://localhost:6060/debug/pprof/goroutine

# 查看所有 goroutine 的堆栈
(pprof) top
(pprof) list leakFunction
```

### 4. 阻塞分析

**场景**：找到锁竞争和 channel 阻塞点

```bash
# 阻塞分析
go tool pprof http://localhost:6060/debug/pprof/block

# 查看阻塞热点
(pprof) top
```

## 📈 Benchmark 测试指南

### 1. 基本用法

```go
func BenchmarkFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        // 要测试的代码
    }
}
```

### 2. 结果解读

```
BenchmarkSliceAppendNoPrealloc-8    1000    1234567 ns/op    123456 B/op    12 allocs/op
```

- `BenchmarkSliceAppendNoPrealloc-8`: 函数名-GOMAXPROCS
- `1000`: 执行次数（b.N）
- `1234567 ns/op`: 每次操作耗时（纳秒）
- `123456 B/op`: 每次操作分配的内存（字节）
- `12 allocs/op`: 每次操作的内存分配次数

### 3. 高级技巧

```go
func BenchmarkFunction(b *testing.B) {
    // 准备数据
    data := prepareData()
    
    b.ResetTimer() // 重置计时器，排除准备数据的时间
    
    for i := 0; i < b.N; i++ {
        b.StopTimer()  // 暂停计时
        // 准备每次迭代的数据
        b.StartTimer() // 继续计时
        
        // 要测试的代码
    }
}
```

### 4. 并发测试

```go
func BenchmarkConcurrent(b *testing.B) {
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            // 并发执行的代码
        }
    })
}
```

## 💡 常见优化技巧

### 1. 字符串拼接

| 方式 | 性能 | 适用场景 |
|-----|------|---------|
| `+` | 最慢 | 少量拼接（<10） |
| `strings.Builder` | 最快 | 大量拼接 |
| `strings.Join` | 快 | 简单场景 |
| `fmt.Sprintf` | 慢 | 格式化场景 |

**优化效果**：50000 倍

```go
// ❌ 慢
result := ""
for _, s := range strs {
    result += s
}

// ✅ 快
var builder strings.Builder
builder.Grow(totalLen) // 预分配容量
for _, s := range strs {
    builder.WriteString(s)
}
result := builder.String()
```

### 2. Slice 预分配

**优化效果**：5-10 倍

```go
// ❌ 未预分配
var data []int
for i := 0; i < 10000; i++ {
    data = append(data, i)
}

// ✅ 预分配
data := make([]int, 0, 10000)
for i := 0; i < 10000; i++ {
    data = append(data, i)
}
```

### 3. Map 预分配

**优化效果**：2-3 倍

```go
// ❌ 未预分配
m := make(map[int]int)
for i := 0; i < 10000; i++ {
    m[i] = i
}

// ✅ 预分配
m := make(map[int]int, 10000)
for i := 0; i < 10000; i++ {
    m[i] = i
}
```

### 4. 使用 sync.Pool

**优化效果**：3-10 倍

```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

// ❌ 每次创建
func process() {
    buf := new(bytes.Buffer)
    // 使用 buf
}

// ✅ 使用对象池
func process() {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()
    // 使用 buf
}
```

### 5. 并发优化

| 方式 | 性能 | 适用场景 |
|-----|------|---------|
| `atomic` | 最快 | 简单计数器 |
| `RWMutex` | 快 | 读多写少 |
| `Mutex` | 中 | 读写均衡 |
| `Channel` | 中 | 消息传递 |

```go
// ❌ 使用 Mutex（读多写少）
var mu sync.Mutex
var counter int

func read() int {
    mu.Lock()
    defer mu.Unlock()
    return counter
}

// ✅ 使用 RWMutex
var mu sync.RWMutex
var counter int

func read() int {
    mu.RLock()
    defer mu.RUnlock()
    return counter
}

// ✅✅ 使用 atomic（最快）
var counter int64

func read() int64 {
    return atomic.LoadInt64(&counter)
}
```

## 🎯 性能优化流程

1. **测量**：使用 pprof 找到性能瓶颈
2. **优化**：针对性优化代码
3. **验证**：使用 benchmark 验证效果
4. **对比**：对比优化前后的性能
5. **重复**：持续优化

## 📊 性能对比示例

### Slice 预分配

```bash
# 优化前
BenchmarkSliceAppendNoPrealloc-8    1000    1500000 ns/op    500000 B/op    10 allocs/op

# 优化后
BenchmarkSliceAppendWithPrealloc-8  5000     300000 ns/op    400000 B/op     1 allocs/op

# 优化效果
性能提升：5 倍
内存分配：减少 10 倍
```

### 字符串拼接

```bash
# 优化前（使用 +）
BenchmarkConcatWithPlus-8    1    5000000000 ns/op    500000000 B/op    10000 allocs/op

# 优化后（使用 Builder）
BenchmarkConcatWithBuilder-8 10000    100000 ns/op    200000 B/op    1 allocs/op

# 优化效果
性能提升：50000 倍
内存分配：减少 10000 倍
```

### 并发优化

```bash
# 优化前（Mutex）
BenchmarkMutex-8    30000000    50 ns/op

# 优化后（Atomic）
BenchmarkAtomic-8   100000000   10 ns/op

# 优化效果
性能提升：5 倍
```

## 🔧 生产环境最佳实践

1. **启用 pprof**：
```go
import _ "net/http/pprof"

go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

2. **监控指标**：
```go
// 暴露 runtime 指标
http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
    var m runtime.MemStats
    runtime.ReadMemStats(&m)
    fmt.Fprintf(w, "alloc=%d\n", m.Alloc)
    fmt.Fprintf(w, "goroutines=%d\n", runtime.NumGoroutine())
})
```

3. **定期采集**：
```bash
# 每小时采集一次 CPU profile
0 * * * * curl http://localhost:6060/debug/pprof/profile?seconds=30 > /tmp/cpu-$(date +\%Y\%m\%d-\%H).prof

# 每小时采集一次内存 profile
0 * * * * curl http://localhost:6060/debug/pprof/heap > /tmp/mem-$(date +\%Y\%m\%d-\%H).prof
```

4. **设置告警**：
```go
// Goroutine 数量告警
if runtime.NumGoroutine() > 10000 {
    log.Println("WARNING: too many goroutines")
}

// 内存使用告警
var m runtime.MemStats
runtime.ReadMemStats(&m)
if m.Alloc > 1024*1024*1024 { // 1GB
    log.Println("WARNING: high memory usage")
}
```

## 🎓 学习要点

1. **pprof 工具**：CPU、内存、Goroutine、阻塞分析
2. **Benchmark 测试**：性能测试和对比
3. **优化技巧**：字符串、Slice、Map、并发
4. **对象池**：sync.Pool 减少 GC 压力
5. **性能监控**：生产环境性能监控

## 📚 扩展阅读

- [pprof 官方文档](https://pkg.go.dev/net/http/pprof)
- [Go 性能优化](https://github.com/dgryski/go-perfbook)
- [Benchmark 最佳实践](https://dave.cheney.net/2013/06/30/how-to-write-benchmarks-in-go)

---

**总结**：这是一个完整的性能优化工具箱，涵盖了 pprof 分析、benchmark 测试和常见优化技巧。通过这个示例，你可以掌握 Go 性能优化的核心技能，并应用到实际项目中。
