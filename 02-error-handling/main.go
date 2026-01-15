package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

/*
===========================================
Demo 02: 错误处理哲学
===========================================

Java 思维：
- 使用异常（Exception）机制
- try-catch-finally 控制流
- 受检异常（Checked Exception）强制处理
- 异常栈会自动传播

Go 思维：
- 错误是值（error is a value）
- 显式返回和检查错误
- 没有异常机制，没有 try-catch
- 控制流清晰可见

核心哲学：
"错误处理是代码的一部分，不是特殊控制流"
"Errors are values" - Rob Pike
*/

// User 业务对象
type User struct {
	ID    int
	Name  string
	Email string
}

// UserRepository 模拟数据访问层
type UserRepository struct {
	users map[int]User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: map[int]User{
			1: {ID: 1, Name: "Alice", Email: "alice@example.com"},
			2: {ID: 2, Name: "Bob", Email: "bob@example.com"},
		},
	}
}

// FindByID 演示基本错误返回
// Java 对比：User findById(int id) throws UserNotFoundException
func (r *UserRepository) FindByID(id int) (User, error) {
	user, exists := r.users[id]
	if !exists {
		// 返回零值 + 错误（Go 惯用法）
		return User{}, fmt.Errorf("user not found: id=%d", id)
	}
	return user, nil // nil 表示没有错误
}

// FindByIDWithSentinel 演示哨兵错误（可以用 errors.Is 判断）
var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrDatabaseTimeout = errors.New("database timeout")
)

func (r *UserRepository) FindByIDWithSentinel(id int) (User, error) {
	user, exists := r.users[id]
	if !exists {
		// 使用预定义的错误，调用者可以判断错误类型
		return User{}, ErrUserNotFound
	}
	return user, nil
}

// ValidationError 演示自定义错误类型（类似 Java 的自定义异常）
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on field '%s': %s", e.Field, e.Message)
}

// ValidateUser 演示自定义错误
func ValidateUser(user User) error {
	if user.Name == "" {
		return &ValidationError{
			Field:   "Name",
			Message: "name cannot be empty",
		}
	}
	if user.Email == "" {
		return &ValidationError{
			Field:   "Email",
			Message: "email cannot be empty",
		}
	}
	return nil
}

// CreateUser 演示错误传播和包装
func (r *UserRepository) CreateUser(name, email string) (User, error) {
	user := User{
		ID:    len(r.users) + 1,
		Name:  name,
		Email: email,
	}

	// 验证用户
	if err := ValidateUser(user); err != nil {
		// 包装错误，添加上下文（Go 1.13+）
		return User{}, fmt.Errorf("create user failed: %w", err)
	}

	r.users[user.ID] = user
	return user, nil
}

// UserService 演示业务层错误处理
type UserService struct {
	repo *UserRepository
}

func NewUserService(repo *UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUserInfo 演示多层错误传播
// Java 对比：
//
//	public String getUserInfo(int id) throws ServiceException {
//	    try {
//	        User user = repo.findById(id);
//	        return user.toString();
//	    } catch (UserNotFoundException e) {
//	        throw new ServiceException("Failed to get user info", e);
//	    }
//	}
func (s *UserService) GetUserInfo(id int) (string, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		// 包装错误，添加业务上下文
		return "", fmt.Errorf("get user info failed for id=%d: %w", id, err)
	}
	return fmt.Sprintf("User: %s <%s>", user.Name, user.Email), nil
}

func main() {
	fmt.Println("=== 1. 基本错误处理（对比 Java try-catch） ===")
	demonstrateBasicErrorHandling()

	fmt.Println("\n=== 2. 哨兵错误（对比 Java 异常类型） ===")
	demonstrateSentinelErrors()

	fmt.Println("\n=== 3. 自定义错误类型 ===")
	demonstrateCustomErrors()

	fmt.Println("\n=== 4. 错误包装与传播（对比 Java 异常链） ===")
	demonstrateErrorWrapping()

	fmt.Println("\n=== 5. 错误处理模式对比 ===")
	demonstrateErrorPatterns()

	fmt.Println("\n=== 6. 多返回值的优势 ===")
	demonstrateMultipleReturns()
}

func demonstrateBasicErrorHandling() {
	repo := NewUserRepository()

	// Go 风格：显式检查错误
	user, err := repo.FindByID(1)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	fmt.Printf("✓ Found user: %s\n", user.Name)

	// 查找不存在的用户
	user, err = repo.FindByID(999)
	if err != nil {
		fmt.Printf("❌ Expected error: %v\n", err)
		// 在 Go 中，错误处理是正常控制流的一部分
		// 不会有"异常栈展开"的性能开销
	}

	// Java 对比：
	// try {
	//     User user = repo.findById(999);
	//     System.out.println(user.getName());
	// } catch (UserNotFoundException e) {
	//     System.err.println("Error: " + e.getMessage());
	//     // 异常栈展开有性能开销
	// }

	// Go 的优势：
	// 1. 控制流清晰：一眼看出哪里可能出错
	// 2. 性能可预测：没有栈展开开销
	// 3. 强制处理：编译器会警告未使用的 err
}

func demonstrateSentinelErrors() {
	repo := NewUserRepository()

	user, err := repo.FindByIDWithSentinel(999)
	if err != nil {
		// 使用 errors.Is 判断错误类型（Go 1.13+）
		if errors.Is(err, ErrUserNotFound) {
			fmt.Println("✓ 可以精确判断错误类型")
			// 根据不同错误类型做不同处理
		}
	}

	// Java 对比：
	// try {
	//     User user = repo.findById(999);
	// } catch (UserNotFoundException e) {
	//     // 通过异常类型判断
	// } catch (DatabaseException e) {
	//     // 不同的异常不同的处理
	// }

	// Go 的优势：
	// 1. 错误是值，可以预定义和复用
	// 2. 不需要定义异常类继承体系
	// 3. 可以用 == 或 errors.Is 判断
	fmt.Printf("User: %v, Error: %v\n", user, err)
}

func demonstrateCustomErrors() {
	repo := NewUserRepository()

	// 尝试创建无效用户
	_, err := repo.CreateUser("", "test@example.com")
	if err != nil {
		fmt.Printf("❌ Create failed: %v\n", err)

		// 类型断言检查具体错误类型（类似 Java instanceof）
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("✓ 验证失败字段: %s\n", validationErr.Field)
			fmt.Printf("✓ 错误信息: %s\n", validationErr.Message)
		}
	}

	// Java 对比：
	// try {
	//     repo.createUser("", "test@example.com");
	// } catch (ValidationException e) {
	//     System.out.println("Field: " + e.getField());
	//     System.out.println("Message: " + e.getMessage());
	// }

	// Go 的设计：
	// 1. 错误类型实现 Error() 接口即可
	// 2. 可以携带任意结构化信息
	// 3. 使用 errors.As 进行类型转换
}

func demonstrateErrorWrapping() {
	repo := NewUserRepository()
	service := NewUserService(repo)

	// 获取不存在的用户
	info, err := service.GetUserInfo(999)
	if err != nil {
		fmt.Printf("❌ Service error: %v\n", err)

		// 使用 errors.Unwrap 或 %+v 查看错误链
		fmt.Printf("\n错误链分析：\n")
		fmt.Printf("%+v\n", err)

		// 可以判断原始错误（穿透包装）
		if errors.Is(err, ErrUserNotFound) {
			fmt.Println("✓ 可以识别底层的 ErrUserNotFound")
		}
	}

	// Java 对比：
	// try {
	//     service.getUserInfo(999);
	// } catch (ServiceException e) {
	//     System.out.println(e.getMessage());
	//     Throwable cause = e.getCause(); // 获取原始异常
	//     if (cause instanceof UserNotFoundException) {
	//         // 处理原始异常
	//     }
	// }

	// Go 的优势：
	// 1. fmt.Errorf 的 %w 自动包装错误
	// 2. errors.Is/As 可以穿透包装层
	// 3. 错误链清晰，易于调试
	fmt.Printf("Info: %s\n", info)
}

func demonstrateErrorPatterns() {
	fmt.Println("【模式对比】")

	// Go 模式 1：Early Return（卫语句）
	fmt.Println("\n1. Go Early Return 模式：")
	result, err := processDataGo(10)
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   Result: %d\n", result)
	}

	// Java 模式：深层嵌套 try-catch
	fmt.Println("\n2. Java 深层嵌套模式（伪代码）：")
	fmt.Println("   try {")
	fmt.Println("       int step1 = validate(data);")
	fmt.Println("       try {")
	fmt.Println("           int step2 = process(step1);")
	fmt.Println("           return step2;")
	fmt.Println("       } catch (ProcessException e) { ... }")
	fmt.Println("   } catch (ValidationException e) { ... }")

	// Go 的优势：
	// - 扁平的控制流（避免"箭头代码"）
	// - 每个错误点都清晰可见
	// - 易于添加日志和监控
}

func processDataGo(value int) (int, error) {
	// 步骤 1：验证
	if value < 0 {
		return 0, errors.New("value must be positive")
	}

	// 步骤 2：处理
	result := value * 2

	// 步骤 3：更多处理
	if result > 100 {
		return 0, errors.New("result too large")
	}

	return result, nil
	// 控制流清晰：从上到下，遇错即返
}

func demonstrateMultipleReturns() {
	fmt.Println("【多返回值的优势】")

	// Go：一次调用返回结果和错误
	value, err := parseAndValidate("42")
	if err != nil {
		fmt.Printf("❌ Parse failed: %v\n", err)
	} else {
		fmt.Printf("✓ Parsed value: %d\n", value)
	}

	// Java 对比：
	// 方式 1：抛异常（性能差）
	// try {
	//     int value = Integer.parseInt("42");
	// } catch (NumberFormatException e) { ... }
	//
	// 方式 2：返回 Optional（啰嗦）
	// Optional<Integer> value = parseOptional("42");
	// if (value.isPresent()) { ... }
	//
	// 方式 3：返回特殊值（不安全）
	// int value = parseInt("42"); // 返回 -1 表示错误？

	// Go 的优势：
	// 1. 语法简洁：(value, error) 模式统一
	// 2. 性能好：没有异常开销
	// 3. 类型安全：错误不会被忽略（编译器检查）
}

func parseAndValidate(s string) (int, error) {
	// strconv.Atoi 也遵循 (value, error) 模式
	value, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse failed: %w", err)
	}

	if value < 0 {
		return 0, errors.New("value must be positive")
	}

	return value, nil
}

// 演示：错误处理不影响性能
func demonstratePerformance() {
	// Go 错误处理是零成本抽象：
	// - 返回值在寄存器或栈上
	// - 没有栈展开
	// - 没有异常表查找

	// Java 异常有开销：
	// - 创建异常对象（堆分配）
	// - 捕获栈帧
	// - 栈展开过程

	file, err := os.Open("nonexistent.txt")
	if err != nil {
		// 这个检查几乎零开销
		fmt.Printf("File open failed (expected): %v\n", err)
		return
	}
	defer file.Close()
}

/*
===========================================
核心要点总结
===========================================

1. 哲学差异：
   Go: 错误是值，是正常返回的一部分
   Java: 异常是特殊控制流，用于"异常情况"

2. 控制流：
   Go: 显式、线性、可预测
   Java: 隐式、跳跃、难以追踪

3. 性能：
   Go: 零开销（返回值）
   Java: 有开销（对象创建、栈展开）

4. 错误信息：
   Go: fmt.Errorf 包装，errors.Is/As 判断
   Java: 异常链，getCause() 获取

5. 强制处理：
   Go: 编译器警告未使用的 err
   Java: 受检异常强制 catch（但可以 throws 逃避）

6. 设计权衡：
   Go: 代码稍显冗长（if err != nil 重复）
   换来：控制流清晰、性能好、易于理解

7. 最佳实践：
   - 使用哨兵错误（ErrXxx）表示已知错误
   - 使用 fmt.Errorf 包装错误添加上下文
   - 使用自定义错误类型携带结构化信息
   - Early Return 避免深层嵌套

===========================================
练习题
===========================================

1. 实现一个 Divide(a, b int) (int, error) 函数，
   处理除零错误，对比 Java 的 ArithmeticException

2. 创建一个 FileProcessor，读取文件并解析 JSON，
   使用错误包装展示完整的错误链

3. 思考：为什么 Go 没有 finally？
   提示：defer 的作用

4. 对比：在 Java 中实现"错误是值"需要什么？
   提示：Result<T, E> 类型，类似 Rust

5. 性能测试：对比 Go error 和 Java Exception 的性能差异
   提示：循环 100 万次，测量时间

===========================================
延伸阅读
===========================================

- Go Blog: Error handling and Go
  https://go.dev/blog/error-handling-and-go

- Go Blog: Working with Errors in Go 1.13
  https://go.dev/blog/go1.13-errors

- Effective Go: Errors
  https://go.dev/doc/effective_go#errors

*/
