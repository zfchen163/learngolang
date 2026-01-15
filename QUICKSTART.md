# 快速开始指南

## 环境准备

### 1. 安装 Go

```bash
# macOS
brew install go

# 或从官网下载
# https://go.dev/dl/
```

### 2. 验证安装

```bash
go version
# 输出：go version go1.21.x darwin/arm64
```

### 3. 设置环境变量（可选）

```bash
# 添加到 ~/.zshrc 或 ~/.bash_profile
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
```

## 运行示例

### 方式 1：直接运行

```bash
# 进入任意示例目录
cd 01-zero-values

# 运行
go run main.go
```

### 方式 2：编译后运行

```bash
# 编译
go build -o demo main.go

# 运行
./demo
```

### 方式 3：使用 go run（推荐）

```bash
# 从项目根目录运行任意示例
go run ./01-zero-values/main.go
go run ./02-error-handling/main.go
# ...
```

## 学习路径

### 第一天：核心概念（必读）

1. **零值设计** - 理解 Go 如何避免 NullPointerException
   ```bash
   go run ./01-zero-values/main.go
   ```

2. **错误处理** - 理解为什么 Go 不用异常
   ```bash
   go run ./02-error-handling/main.go
   ```

3. **接口与组合** - 理解 Go 的"继承"方式
   ```bash
   go run ./03-interface-composition/main.go
   ```

### 第二天：并发编程（Go 的杀手锏）

4. **Goroutine 与 Channel** - 理解 CSP 并发模型
   ```bash
   go run ./04-goroutine-channel/main.go
   ```

### 第三天：内存与性能

5. **指针语义** - 理解值传递和指针传递
   ```bash
   go run ./05-pointer-semantics/main.go
   ```

6. **Slice 内部机制** - 理解 Go 的动态数组
   ```bash
   go run ./06-slice-internals/main.go
   ```

### 第四天：工程实践

7. **defer 与资源管理** - 理解 Go 的清理机制
   ```bash
   go run ./07-defer-resource/main.go
   ```

8. **结构体与方法** - 理解 Go 的"面向对象"
   ```bash
   go run ./08-struct-methods/main.go
   ```

## 调试技巧

### 1. 打印调试

```go
// 基本打印
fmt.Println(value)

// 格式化打印
fmt.Printf("value: %v\n", value)

// 详细打印（显示字段名）
fmt.Printf("value: %+v\n", value)

// 打印类型
fmt.Printf("type: %T\n", value)
```

### 2. 使用 Delve 调试器

```bash
# 安装
go install github.com/go-delve/delve/cmd/dlv@latest

# 调试
dlv debug main.go
```

### 3. 查看逃逸分析

```bash
go build -gcflags="-m" main.go
```

### 4. 性能分析

```bash
# CPU 分析
go test -cpuprofile=cpu.prof -bench=.

# 内存分析
go test -memprofile=mem.prof -bench=.

# 查看分析结果
go tool pprof cpu.prof
```

## 常用命令

```bash
# 运行代码
go run main.go

# 编译
go build main.go

# 格式化代码
go fmt main.go

# 检查代码
go vet main.go

# 运行测试
go test

# 查看文档
go doc fmt.Println

# 安装依赖
go get github.com/some/package

# 初始化模块
go mod init example.com/myproject

# 整理依赖
go mod tidy
```

## IDE 推荐

### 1. VS Code + Go 插件

```bash
# 安装 VS Code
brew install --cask visual-studio-code

# 安装 Go 插件
# 在 VS Code 中搜索 "Go" 并安装
```

### 2. GoLand（JetBrains）

- 专业的 Go IDE
- 类似 IntelliJ IDEA
- 收费但功能强大

### 3. Cursor（推荐）

- 你现在正在使用！
- AI 辅助编程
- 基于 VS Code

## 学习资源

### 官方资源

- [Go 官方文档](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Tour](https://go.dev/tour/)
- [Go Playground](https://go.dev/play/)

### 推荐书籍

- **The Go Programming Language** (Alan Donovan & Brian Kernighan)
  - Go 语言圣经
  - 适合有编程经验的读者

- **Go in Action** (William Kennedy)
  - 实战导向
  - 适合快速上手

- **Concurrency in Go** (Katherine Cox-Buday)
  - 并发编程深入
  - 适合进阶学习

### 在线资源

- [Go by Example](https://gobyexample.com/)
- [Go 101](https://go101.org/)
- [Awesome Go](https://github.com/avelino/awesome-go)

## 常见问题

### Q: Go 没有 Maven/Gradle，如何管理依赖？

A: Go 使用 `go.mod` 文件管理依赖：

```bash
# 初始化模块
go mod init example.com/myproject

# 添加依赖
go get github.com/gin-gonic/gin

# 整理依赖
go mod tidy
```

### Q: Go 没有类，如何做面向对象？

A: Go 使用结构体 + 接口 + 组合：

```go
// 定义接口
type Reader interface {
    Read(p []byte) (n int, err error)
}

// 定义结构体
type File struct { ... }

// 实现接口（隐式）
func (f *File) Read(p []byte) (n int, err error) { ... }
```

### Q: Go 的错误处理太啰嗦？

A: 这是设计权衡：

- 优点：控制流清晰，性能好
- 缺点：代码稍显冗长
- 建议：习惯后会发现很自然

### Q: 如何选择值接收者还是指针接收者？

A: 遵循以下原则：

- 需要修改：用指针
- 大型结构体：用指针
- 小型不可变：用值
- 保持一致性

### Q: Goroutine 会不会泄漏？

A: 会！常见原因：

- 忘记关闭 channel
- 忘记发送取消信号
- 使用 `pprof` 检测

## 下一步

1. **完成所有示例**：按顺序运行并理解每个示例

2. **做练习题**：每个示例末尾都有练习题

3. **阅读源码**：阅读 Go 标准库源码，学习最佳实践

4. **写项目**：
   - Web API（使用 Gin 或 Echo）
   - CLI 工具（使用 Cobra）
   - 微服务（使用 gRPC）

5. **参与社区**：
   - [Go Forum](https://forum.golangbridge.org/)
   - [Gophers Slack](https://gophers.slack.com/)
   - [Reddit r/golang](https://www.reddit.com/r/golang/)

## 获取帮助

- **官方文档**：https://go.dev/doc/
- **Stack Overflow**：标签 `go` 或 `golang`
- **GitHub Issues**：各个项目的 issue 区
- **Go Forum**：https://forum.golangbridge.org/

---

**开始你的 Go 之旅吧！** 🚀

记住：Go 的设计哲学是"简单、实用、高效"。
不要用 Java 的思维写 Go，要拥抱 Go 的设计哲学。
