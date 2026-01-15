package main

import (
	"fmt"
)

/*
Go 测试最佳实践
Java 对比：类似 JUnit + Mockito
Go 优势：
1. 内置测试框架，无需第三方依赖
2. 表驱动测试（Table-Driven Tests）简洁高效
3. Benchmark 性能测试内置
4. 测试覆盖率工具完善

本示例演示：
1. 单元测试基础
2. 表驱动测试
3. Mock 测试
4. 测试覆盖率
5. 集成测试
*/

// Calculator 计算器（待测试的代码）
type Calculator struct{}

// Add 加法
func (c *Calculator) Add(a, b int) int {
	return a + b
}

// Subtract 减法
func (c *Calculator) Subtract(a, b int) int {
	return a - b
}

// Multiply 乘法
func (c *Calculator) Multiply(a, b int) int {
	return a * b
}

// Divide 除法
func (c *Calculator) Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// UserService 用户服务（演示依赖注入和 Mock）
type UserService struct {
	repo UserRepository
}

// UserRepository 用户仓库接口
type UserRepository interface {
	GetUser(id int) (*User, error)
	SaveUser(user *User) error
}

// User 用户结构
type User struct {
	ID   int
	Name string
	Age  int
}

// NewUserService 创建用户服务
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUserName 获取用户名
func (s *UserService) GetUserName(id int) (string, error) {
	user, err := s.repo.GetUser(id)
	if err != nil {
		return "", err
	}
	return user.Name, nil
}

// IsAdult 判断是否成年
func (s *UserService) IsAdult(id int) (bool, error) {
	user, err := s.repo.GetUser(id)
	if err != nil {
		return false, err
	}
	return user.Age >= 18, nil
}

func main() {
	fmt.Println("=== Go 测试最佳实践 ===")

	// 演示计算器
	calc := &Calculator{}
	fmt.Printf("2 + 3 = %d\n", calc.Add(2, 3))
	fmt.Printf("5 - 2 = %d\n", calc.Subtract(5, 2))
	fmt.Printf("4 * 3 = %d\n", calc.Multiply(4, 3))

	result, err := calc.Divide(10, 2)
	if err != nil {
		fmt.Printf("除法错误: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %d\n", result)
	}

	fmt.Println("\n✅ 运行测试:")
	fmt.Println("  go test ./...")
	fmt.Println("  go test -v ./...")
	fmt.Println("  go test -cover ./...")
	fmt.Println("  go test -coverprofile=coverage.out ./...")
	fmt.Println("  go tool cover -html=coverage.out")
}

/*
测试文件说明：

1. main_test.go - 基础单元测试
2. calculator_test.go - 表驱动测试
3. user_service_test.go - Mock 测试
4. integration_test.go - 集成测试

运行测试：
# 运行所有测试
go test ./...

# 详细输出
go test -v ./...

# 测试覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 运行特定测试
go test -run TestAdd

# Benchmark 测试
go test -bench=.

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 测试框架        │ JUnit            │ testing（内置） │
│ Mock 框架       │ Mockito          │ gomock/testify  │
│ 断言库          │ AssertJ          │ testify/assert  │
│ 表驱动测试      │ @ParameterizedTest│ 原生支持       │
│ 测试覆盖率      │ JaCoCo           │ go test -cover  │
│ 性能测试        │ JMH              │ go test -bench  │
└─────────────────┴──────────────────┴─────────────────┘

Go 测试优势：
1. 内置测试框架，零配置
2. 表驱动测试简洁高效
3. Benchmark 性能测试内置
4. 测试覆盖率工具完善
5. 并行测试支持好

测试最佳实践：
1. 使用表驱动测试
2. 测试文件命名：*_test.go
3. 测试函数命名：TestXxx
4. Benchmark 函数：BenchmarkXxx
5. 使用 t.Helper() 标记辅助函数
6. 使用 t.Parallel() 并行测试
7. 使用 testify 简化断言
8. 使用 gomock 生成 Mock
9. 保持测试独立性
10. 追求高测试覆盖率（>80%）
*/
