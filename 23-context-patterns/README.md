# 23-context-patterns：Context 上下文模式

> **面向 Java 工程师的 Go Context 实战**

## 📋 项目概述

这是一个**完整的 Go Context 模式**示例，展示如何使用 Context 进行：
- 超时控制
- 取消信号传播
- 截止时间管理
- 请求级别的值传递
- 实际应用场景

## 🎯 学习目标

1. 理解 Context 的设计理念
2. 掌握 4 种 Context 创建方式
3. 学会在 HTTP/gRPC 中使用 Context
4. 了解 Context 的最佳实践

## 📁 项目结构

```
23-context-patterns/
├── main.go          # 主程序和所有示例
└── README.md        # 本文件
```

## 🚀 快速开始

### 运行示例

```bash
cd 23-context-patterns
go run main.go
```

### 预期输出

```
=== Context 上下文模式 ===

1. 超时控制
  ✅ 操作完成

2. 取消信号
  Worker 1 工作中...
  Worker 2 工作中...
  Worker 3 工作中...
  发送取消信号...
  Worker 1 收到取消信号，退出
  Worker 2 收到取消信号，退出
  Worker 3 收到取消信号，退出

3. 值传递
  处理请求: userID=12345, requestID=abc-123
  查询数据库: userID=12345

4. HTTP 请求中的 Context
  HTTP 服务器示例（未启动）
```

## 💡 核心概念

### 1. Context 是什么？

Context 是 Go 语言中用于**跨 API 边界传递截止时间、取消信号和请求级别值**的标准方式。

**Java 对比**：
```java
// Java: ThreadLocal + Future
ThreadLocal<String> requestId = new ThreadLocal<>();
Future<Result> future = executor.submit(task);
future.get(5, TimeUnit.SECONDS); // 超时

// Go: Context
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
result := doSomething(ctx)
```

### 2. 四种 Context 创建方式

#### WithTimeout - 超时控制
```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

select {
case <-ctx.Done():
    fmt.Println("超时:", ctx.Err())
}
```

#### WithCancel - 手动取消
```go
ctx, cancel := context.WithCancel(context.Background())
go func() {
    time.Sleep(2 * time.Second)
    cancel() // 手动取消
}()
```

#### WithDeadline - 截止时间
```go
deadline := time.Now().Add(5 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()
```

#### WithValue - 值传递
```go
ctx := context.WithValue(context.Background(), "userID", 12345)
userID := ctx.Value("userID").(int)
```

## 📊 Java 对比

| 功能 | Java | Go |
|-----|------|-----|
| 超时控制 | Future.get(timeout) | WithTimeout |
| 取消操作 | Future.cancel() | WithCancel |
| 值传递 | ThreadLocal | WithValue |
| 传播方式 | 手动传递 | 自动传播 |
| 线程安全 | 需要注意 | 天然并发安全 |

## 🎓 最佳实践

### 1. Context 作为第一个参数

```go
// ✅ 正确
func DoSomething(ctx context.Context, arg string) error {
    // ...
}

// ❌ 错误
func DoSomething(arg string, ctx context.Context) error {
    // ...
}
```

### 2. 不要存储 Context

```go
// ❌ 错误
type Server struct {
    ctx context.Context
}

// ✅ 正确
func (s *Server) Handle(ctx context.Context) {
    // 作为参数传递
}
```

### 3. 不要传递 nil Context

```go
// ❌ 错误
DoSomething(nil, "arg")

// ✅ 正确
DoSomething(context.Background(), "arg")
DoSomething(context.TODO(), "arg") // 不确定用哪个时
```

### 4. Context.Value 仅用于请求级别数据

```go
// ✅ 正确用法
ctx = context.WithValue(ctx, "userID", 123)
ctx = context.WithValue(ctx, "requestID", "abc-123")
ctx = context.WithValue(ctx, "traceID", "xyz-789")

// ❌ 错误用法
ctx = context.WithValue(ctx, "config", appConfig)     // 配置应该用参数
ctx = context.WithValue(ctx, "logger", logger)        // 依赖应该用参数
ctx = context.WithValue(ctx, "optional", "value")     // 可选参数应该用参数
```

### 5. 及时调用 cancel

```go
// ✅ 正确
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel() // 确保释放资源

// ❌ 错误（忘记调用 cancel）
ctx, _ := context.WithTimeout(parent, 5*time.Second)
// 资源泄漏！
```

## 🔧 实际应用场景

### 1. HTTP 请求处理

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // 创建 5 秒超时
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    
    // 调用数据库
    result, err := db.QueryContext(ctx, "SELECT ...")
    if err != nil {
        if err == context.DeadlineExceeded {
            http.Error(w, "Request timeout", 504)
            return
        }
        http.Error(w, err.Error(), 500)
        return
    }
    
    json.NewEncoder(w).Encode(result)
}
```

### 2. 数据库查询

```go
func GetUser(ctx context.Context, userID int) (*User, error) {
    // Context 自动传递给数据库查询
    row := db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = ?", userID)
    
    var user User
    err := row.Scan(&user.ID, &user.Name)
    return &user, err
}
```

### 3. gRPC 调用

```go
func CallUserService(ctx context.Context, userID int) (*User, error) {
    // Context 自动传递给 gRPC 调用
    ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    
    resp, err := userClient.GetUser(ctx, &pb.GetUserRequest{
        UserId: userID,
    })
    return resp.User, err
}
```

### 4. 后台任务取消

```go
func BackgroundWorker(ctx context.Context) {
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            log.Println("Worker stopped:", ctx.Err())
            return
        case <-ticker.C:
            log.Println("Working...")
        }
    }
}

// 使用
ctx, cancel := context.WithCancel(context.Background())
go BackgroundWorker(ctx)

// 5 秒后停止
time.Sleep(5 * time.Second)
cancel()
```

## 🎯 Context 的优势

### 1. 统一的超时和取消机制

**Go**:
```go
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

// 所有操作自动继承超时
db.QueryContext(ctx, ...)
httpClient.Do(req.WithContext(ctx))
grpcClient.Call(ctx, ...)
```

**Java**:
```java
// 每个操作需要单独设置超时
connection.setConnectTimeout(5000);
statement.setQueryTimeout(5);
httpClient.setConnectionTimeout(5000);
```

### 2. 自动传播到所有子操作

Context 会自动传播到所有使用它的子操作，无需手动管理。

### 3. 并发安全

Context 的所有方法都是并发安全的，可以被多个 goroutine 同时使用。

### 4. 标准库原生支持

Go 标准库的 `net/http`、`database/sql`、`net` 等包都原生支持 Context。

## 📈 性能考虑

### 1. Context 的开销很小

创建 Context 的开销非常小，不用担心性能问题。

### 2. 避免在 Context.Value 中存储大对象

```go
// ❌ 避免
ctx = context.WithValue(ctx, "largeData", hugeSlice)

// ✅ 推荐
ctx = context.WithValue(ctx, "dataID", 123)
// 需要时再查询
```

### 3. 使用类型安全的 key

```go
// 定义私有类型作为 key
type contextKey string

const (
    userIDKey contextKey = "userID"
    requestIDKey contextKey = "requestID"
)

// 使用
ctx = context.WithValue(ctx, userIDKey, 123)
userID := ctx.Value(userIDKey).(int)
```

## 🔍 常见错误

### 1. 忘记调用 cancel

```go
// ❌ 错误
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
doSomething(ctx)
// 忘记调用 cancel，导致资源泄漏

// ✅ 正确
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel()
doSomething(ctx)
```

### 2. 在结构体中存储 Context

```go
// ❌ 错误
type Handler struct {
    ctx context.Context
}

// ✅ 正确
type Handler struct {
    // 其他字段
}

func (h *Handler) Handle(ctx context.Context) {
    // Context 作为参数传递
}
```

### 3. 使用错误的 key 类型

```go
// ❌ 错误（容易冲突）
ctx = context.WithValue(ctx, "userID", 123)

// ✅ 正确（使用私有类型）
type contextKey string
const userIDKey contextKey = "userID"
ctx = context.WithValue(ctx, userIDKey, 123)
```

## 📚 扩展阅读

- [Go Context 官方文档](https://pkg.go.dev/context)
- [Go Blog: Context](https://go.dev/blog/context)
- [Context Best Practices](https://go.dev/blog/context-and-structs)

---

**总结**：Context 是 Go 并发编程的核心工具，用于超时控制、取消信号传播和值传递。掌握 Context 是成为 Go 高级工程师的必备技能。
