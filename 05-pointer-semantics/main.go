package main

import "fmt"

/*
===========================================
Demo 05: 指针与值语义
===========================================

Java 思维：
- 基本类型（int, boolean）按值传递
- 对象引用按值传递（引用本身是值）
- 所有对象都在堆上
- 无法控制内存布局

Go 思维：
- 显式的值类型和指针类型
- 值传递是默认行为
- 可以选择栈或堆（逃逸分析）
- 性能可控

核心哲学：
"明确的优于隐式的"（Explicit is better than implicit）
"性能应该是可预测的"
*/

// User 结构体
type User struct {
	ID   int
	Name string
	Age  int
}

// ============================================
// 1. 值传递 vs 指针传递
// ============================================

// 值接收者：接收结构体的副本
func (u User) GetNameByValue() string {
	return u.Name
}

// 值接收者：修改不会影响原对象
func (u User) SetNameByValue(name string) {
	u.Name = name // 修改的是副本！
}

// 指针接收者：接收指针
func (u *User) GetNameByPointer() string {
	return u.Name
}

// 指针接收者：修改会影响原对象
func (u *User) SetNameByPointer(name string) {
	u.Name = name // 修改原对象
}

func demonstrateValueVsPointer() {
	fmt.Println("=== 值传递 vs 指针传递 ===")

	user := User{ID: 1, Name: "Alice", Age: 30}

	// 值接收者：修改不生效
	user.SetNameByValue("Bob")
	fmt.Printf("After SetNameByValue: %s (未改变)\n", user.Name)

	// 指针接收者：修改生效
	user.SetNameByPointer("Bob")
	fmt.Printf("After SetNameByPointer: %s (已改变)\n", user.Name)

	// Java 对比：
	// User user = new User(1, "Alice", 30);
	// user.setName("Bob"); // 总是修改原对象
	//
	// Java 的对象都是引用，无法选择值语义
	// Go 可以显式选择：值 or 指针

	fmt.Println()
}

// ============================================
// 2. 函数参数：值传递
// ============================================

func modifyUserByValue(u User) {
	u.Name = "Modified" // 修改副本
	fmt.Printf("Inside function: %s\n", u.Name)
}

func modifyUserByPointer(u *User) {
	u.Name = "Modified" // 修改原对象
	fmt.Printf("Inside function: %s\n", u.Name)
}

func demonstrateFunctionParameters() {
	fmt.Println("=== 函数参数传递 ===")

	user := User{ID: 1, Name: "Alice", Age: 30}

	// 值传递：复制整个结构体
	modifyUserByValue(user)
	fmt.Printf("After modifyByValue: %s (未改变)\n", user.Name)

	// 指针传递：只复制指针（8 字节）
	modifyUserByPointer(&user)
	fmt.Printf("After modifyByPointer: %s (已改变)\n", user.Name)

	// 性能考虑：
	// - 小结构体（< 64 字节）：值传递可能更快（避免指针解引用）
	// - 大结构体：指针传递更快（避免复制）
	// - 需要修改：必须用指针

	// Java 对比：
	// void modify(User user) {
	//     user.setName("Modified"); // 总是修改原对象
	// }
	// Java 传递的是引用的副本，但引用指向同一对象

	fmt.Println()
}

// ============================================
// 3. 何时使用指针，何时使用值
// ============================================

// 小型不可变结构体：使用值
type Point struct {
	X, Y int
}

func (p Point) Distance() float64 {
	return float64(p.X*p.X + p.Y*p.Y)
}

// 大型或可变结构体：使用指针
type Config struct {
	Host     string
	Port     int
	Timeout  int
	MaxConns int
	// ... 更多字段
}

func (c *Config) SetTimeout(timeout int) {
	c.Timeout = timeout
}

func demonstrateWhenToUsePointer() {
	fmt.Println("=== 何时使用指针 ===")

	// 值类型：适合小型、不可变数据
	p := Point{X: 3, Y: 4}
	fmt.Printf("Point: %+v\n", p)

	// 指针类型：适合大型、可变数据
	config := &Config{
		Host:     "localhost",
		Port:     8080,
		Timeout:  30,
		MaxConns: 100,
	}
	config.SetTimeout(60)
	fmt.Printf("Config: %+v\n", config)

	// 使用指针的场景：
	// 1. 需要修改对象
	// 2. 对象很大（避免复制）
	// 3. 需要表示"不存在"（nil）
	// 4. 实现接口时保持一致性

	// 使用值的场景：
	// 1. 小型对象（< 64 字节）
	// 2. 不可变对象
	// 3. 并发安全（每个 goroutine 有自己的副本）

	fmt.Println()
}

// ============================================
// 4. 指针的零值：nil
// ============================================

func demonstrateNilPointer() {
	fmt.Println("=== nil 指针 ===")

	var user *User // nil 指针

	if user == nil {
		fmt.Println("user is nil")
	}

	// 解引用 nil 指针会 panic
	// fmt.Println(user.Name) // 💥 panic: invalid memory address

	// 安全检查
	if user != nil {
		fmt.Println(user.Name)
	}

	// 创建指针的方式
	// 方式 1：使用 new
	user = new(User) // 分配零值并返回指针
	fmt.Printf("new(User): %+v\n", user)

	// 方式 2：取地址
	u := User{ID: 1, Name: "Alice"}
	user = &u
	fmt.Printf("&User{}: %+v\n", user)

	// 方式 3：字面量取地址（最常用）
	user = &User{ID: 2, Name: "Bob"}
	fmt.Printf("&User{...}: %+v\n", user)

	// Java 对比：
	// User user = null; // 默认就是 null
	// user = new User(); // 必须 new
	//
	// Go 的优势：
	// - 零值可用（结构体）
	// - 显式指针（意图清晰）

	fmt.Println()
}

// ============================================
// 5. 逃逸分析：栈 vs 堆
// ============================================

// 返回值：可能逃逸到堆
func createUserOnHeap() *User {
	user := User{ID: 1, Name: "Alice"} // 在栈上创建
	return &user                       // 逃逸到堆（因为返回了指针）
}

// 不返回指针：在栈上
func createUserOnStack() User {
	user := User{ID: 1, Name: "Alice"}
	return user // 在栈上，返回后复制
}

func demonstrateEscapeAnalysis() {
	fmt.Println("=== 逃逸分析 ===")

	// 堆分配：需要 GC
	heapUser := createUserOnHeap()
	fmt.Printf("Heap user: %+v\n", heapUser)

	// 栈分配：函数返回后自动释放
	stackUser := createUserOnStack()
	fmt.Printf("Stack user: %+v\n", stackUser)

	// 查看逃逸分析：
	// go build -gcflags="-m" main.go
	//
	// 输出示例：
	// ./main.go:123: &user escapes to heap
	// ./main.go:122: moved to heap: user

	// Java 对比：
	// - 所有对象都在堆上
	// - 无法控制内存布局
	// - JIT 可能做逃逸分析，但不透明

	// Go 的优势：
	// - 栈分配快（无 GC 压力）
	// - 可预测的性能
	// - 编译器会优化

	fmt.Println()
}

// ============================================
// 6. 方法集：值 vs 指针
// ============================================

type Counter struct {
	count int
}

// 值接收者
func (c Counter) ValueMethod() {
	fmt.Println("Value method")
}

// 指针接收者
func (c *Counter) PointerMethod() {
	fmt.Println("Pointer method")
}

func demonstrateMethodSet() {
	fmt.Println("=== 方法集 ===")

	// 值类型
	c1 := Counter{count: 0}
	c1.ValueMethod()   // ✓ 可以调用
	c1.PointerMethod() // ✓ 编译器自动转换为 (&c1).PointerMethod()

	// 指针类型
	c2 := &Counter{count: 0}
	c2.ValueMethod()   // ✓ 编译器自动转换为 (*c2).ValueMethod()
	c2.PointerMethod() // ✓ 可以调用

	// 方法集规则：
	// - 值类型 T：可以调用 T 和 *T 的方法（编译器自动转换）
	// - 指针类型 *T：可以调用 T 和 *T 的方法

	// 接口实现的陷阱：
	type Incrementer interface {
		Increment()
	}

	// 如果 Increment 是指针接收者：
	// var i Incrementer = Counter{} // ❌ 编译错误
	// var i Incrementer = &Counter{} // ✓ 正确

	fmt.Println()
}

// ============================================
// 7. 指针性能对比
// ============================================

type LargeStruct struct {
	Data [1024]int // 8KB
}

func processByValue(s LargeStruct) int {
	return s.Data[0]
}

func processByPointer(s *LargeStruct) int {
	return s.Data[0]
}

func demonstratePerformance() {
	fmt.Println("=== 性能对比 ===")

	large := LargeStruct{}

	// 值传递：复制 8KB
	_ = processByValue(large)

	// 指针传递：复制 8 字节
	_ = processByPointer(&large)

	// 性能建议：
	// - 小对象（< 64 字节）：值传递可能更快
	// - 大对象（> 64 字节）：指针传递更快
	// - 需要修改：必须指针
	// - 并发安全：值传递（每个 goroutine 独立副本）

	// 实际测试（benchmark）：
	// go test -bench=. -benchmem

	fmt.Println("性能测试需要使用 benchmark，这里仅演示概念")
	fmt.Println()
}

// ============================================
// 8. 指针的最佳实践
// ============================================

func demonstrateBestPractices() {
	fmt.Println("=== 最佳实践 ===")

	// 1. 接受接口，返回结构体（通常是指针）
	// func NewUser() *User { return &User{} }

	// 2. 构造函数返回指针
	user := NewUser(1, "Alice")
	fmt.Printf("User: %+v\n", user)

	// 3. 方法接收者保持一致
	// - 如果有一个方法用指针接收者，其他方法也应该用指针
	// - 保持 API 的一致性

	// 4. 不要返回局部变量的指针（除非你知道它会逃逸）
	// 编译器会处理，但要理解成本

	// 5. nil 指针检查
	var ptr *User
	if ptr != nil {
		fmt.Println(ptr.Name)
	}

	// 6. 避免不必要的指针
	// 不是所有东西都需要指针！

	fmt.Println()
}

func NewUser(id int, name string) *User {
	return &User{ID: id, Name: name}
}

func main() {
	demonstrateValueVsPointer()
	demonstrateFunctionParameters()
	demonstrateWhenToUsePointer()
	demonstrateNilPointer()
	demonstrateEscapeAnalysis()
	demonstrateMethodSet()
	demonstratePerformance()
	demonstrateBestPractices()
}

/*
===========================================
核心要点总结
===========================================

1. 值 vs 指针：
   Go: 显式选择，性能可控
   Java: 对象都是引用，无法选择

2. 传递方式：
   Go: 值传递（包括指针的值）
   Java: 引用传递（引用本身是值）

3. 内存分配：
   Go: 栈或堆（逃逸分析）
   Java: 对象都在堆上

4. 性能：
   Go: 可预测，可优化
   Java: JIT 优化，但不透明

5. 何时使用指针：
   ✓ 需要修改对象
   ✓ 对象很大
   ✓ 需要表示"不存在"（nil）
   ✓ 实现接口时保持一致性

6. 何时使用值：
   ✓ 小型对象
   ✓ 不可变对象
   ✓ 并发安全
   ✓ 值语义更清晰

7. 方法接收者：
   - 需要修改：用指针
   - 大型结构体：用指针
   - 小型不可变：用值
   - 保持一致性

8. 逃逸分析：
   - 返回指针：逃逸到堆
   - 局部使用：在栈上
   - 使用 -gcflags="-m" 查看

===========================================
练习题
===========================================

1. 实现一个 Stack 数据结构，
   对比值接收者和指针接收者的性能

2. 创建一个大型结构体（> 1KB），
   使用 benchmark 测试值传递和指针传递的性能差异

3. 实现一个链表，理解指针的必要性
   type Node struct {
       Value int
       Next  *Node
   }

4. 思考：为什么 Go 的 slice、map、channel 不需要指针？
   提示：它们内部已经是引用类型

5. 使用逃逸分析工具分析你的代码：
   go build -gcflags="-m -m" main.go

===========================================
常见陷阱
===========================================

1. 循环中的闭包：
   for _, user := range users {
       go func() {
           fmt.Println(user.Name) // 错误！
       }()
   }
   正确：go func(u User) { ... }(user)

2. nil 指针解引用：
   var user *User
   user.Name // 💥 panic

3. 方法集陷阱：
   type Incrementer interface { Increment() }
   func (c *Counter) Increment() { ... }
   var i Incrementer = Counter{} // ❌ 编译错误

4. 返回局部变量指针：
   func bad() *int {
       x := 42
       return &x // 会逃逸到堆，有 GC 开销
   }

===========================================
延伸阅读
===========================================

- Go FAQ: Why do T and *T have different method sets?
  https://go.dev/doc/faq#methods_on_values_or_pointers

- Go Blog: Go's Declaration Syntax
  https://go.dev/blog/declaration-syntax

- Escape Analysis in Go
  https://www.ardanlabs.com/blog/2017/05/language-mechanics-on-escape-analysis.html

*/
