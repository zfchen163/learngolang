# 22-testing-best-practices：测试最佳实践

> **面向 Java 工程师的 Go 测试实战**

## 📋 项目概述

这是一个**完整的 Go 测试最佳实践**示例，包含：
- 单元测试基础
- 表驱动测试（Table-Driven Tests）
- Mock 测试
- Benchmark 性能测试
- 测试覆盖率

## 🎯 学习目标

1. 掌握 Go 内置测试框架
2. 学会表驱动测试
3. 了解 Mock 测试
4. 掌握测试覆盖率工具

## 📁 项目结构

```
22-testing-best-practices/
├── main.go                  # 待测试的代码
├── calculator_test.go       # 表驱动测试
├── user_service_test.go     # Mock 测试
└── README.md
```

## 🚀 快速开始

### 1. 运行所有测试

```bash
cd 22-testing-best-practices

# 运行所有测试
go test

# 详细输出
go test -v

# 显示覆盖率
go test -cover
```

### 2. 运行特定测试

```bash
# 运行特定测试函数
go test -run TestAdd

# 运行特定测试文件
go test calculator_test.go main.go
```

### 3. 生成覆盖率报告

```bash
# 生成覆盖率文件
go test -coverprofile=coverage.out

# 查看覆盖率详情
go tool cover -func=coverage.out

# 生成 HTML 报告
go tool cover -html=coverage.out
```

### 4. 运行 Benchmark

```bash
# 运行所有 Benchmark
go test -bench=.

# 运行特定 Benchmark
go test -bench=BenchmarkAdd

# 显示内存分配
go test -bench=. -benchmem
```

## 💡 核心概念

### 1. 表驱动测试

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"正数相加", 2, 3, 5},
        {"负数相加", -2, -3, -5},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := calc.Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("got %d, want %d", result, tt.expected)
            }
        })
    }
}
```

### 2. Mock 测试

```go
type MockUserRepository struct {
    users map[int]*User
}

func (m *MockUserRepository) GetUser(id int) (*User, error) {
    return m.users[id], nil
}
```

### 3. Benchmark 测试

```go
func BenchmarkAdd(b *testing.B) {
    calc := &Calculator{}
    for i := 0; i < b.N; i++ {
        calc.Add(2, 3)
    }
}
```

## 📊 Java 对比

| 功能 | Java | Go |
|-----|------|-----|
| 测试框架 | JUnit | testing（内置） |
| Mock 框架 | Mockito | gomock/手动 |
| 断言库 | AssertJ | testify/手动 |
| 表驱动测试 | @ParameterizedTest | 原生支持 |
| 覆盖率 | JaCoCo | go test -cover |
| 性能测试 | JMH | go test -bench |

## 🎓 测试最佳实践

### 1. 命名规范

```
文件命名：*_test.go
测试函数：TestXxx
Benchmark：BenchmarkXxx
示例函数：ExampleXxx
```

### 2. 测试结构

```go
// AAA 模式：Arrange, Act, Assert
func TestFunction(t *testing.T) {
    // Arrange - 准备测试数据
    input := 42
    
    // Act - 执行被测试的代码
    result := Function(input)
    
    // Assert - 验证结果
    if result != expected {
        t.Errorf("got %v, want %v", result, expected)
    }
}
```

### 3. 使用 t.Helper()

```go
func assertEqual(t *testing.T, got, want int) {
    t.Helper() // 标记为辅助函数
    if got != want {
        t.Errorf("got %d, want %d", got, want)
    }
}
```

### 4. 并行测试

```go
func TestParallel(t *testing.T) {
    t.Parallel() // 并行运行
    // 测试代码
}
```

### 5. 测试覆盖率目标

- 核心业务逻辑：>90%
- 一般代码：>80%
- 工具函数：>70%

## 🔧 常用测试工具

### 1. testify

```bash
go get github.com/stretchr/testify
```

```go
import "github.com/stretchr/testify/assert"

func TestWithTestify(t *testing.T) {
    assert.Equal(t, 5, Add(2, 3))
    assert.NotNil(t, user)
    assert.Contains(t, list, item)
}
```

### 2. gomock

```bash
go install github.com/golang/mock/mockgen@latest
```

```go
//go:generate mockgen -destination=mocks/mock_repo.go -package=mocks . UserRepository
```

## 📈 测试报告示例

```bash
$ go test -v -cover
=== RUN   TestAdd
=== RUN   TestAdd/正数相加
=== RUN   TestAdd/负数相加
--- PASS: TestAdd (0.00s)
    --- PASS: TestAdd/正数相加 (0.00s)
    --- PASS: TestAdd/负数相加 (0.00s)
PASS
coverage: 85.7% of statements
ok      testing-best-practices  0.123s
```

## 🎯 学习要点

1. **表驱动测试**：Go 的最佳实践
2. **Mock 测试**：隔离依赖
3. **测试覆盖率**：追求高覆盖率
4. **Benchmark**：性能测试
5. **并行测试**：提高测试速度

## 📚 扩展阅读

- [Go Testing 官方文档](https://pkg.go.dev/testing)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [gomock 文档](https://github.com/golang/mock)

---

**总结**：Go 的测试框架简单强大，表驱动测试是最佳实践，追求高测试覆盖率是高质量代码的保证。
