package main

import (
	"fmt"
	"io"
	"strings"
)

/*
===========================================
Demo 03: 接口与组合
===========================================

Java 思维：
- 类继承体系（extends）
- 显式接口实现（implements）
- 抽象类和接口
- 深层继承树

Go 思维：
- 组合优于继承（Composition over Inheritance）
- 隐式接口实现（Duck Typing）
- 小接口（Interface Segregation）
- 扁平结构

核心哲学：
"接受接口，返回结构体"（Accept interfaces, return structs）
"接口越小越好"（The bigger the interface, the weaker the abstraction）
*/

// ============================================
// 1. 小接口设计（对比 Java 大接口）
// ============================================

// Reader 是 Go 标准库的核心接口，只有一个方法
// Java 对比：InputStream 有 read(), available(), close() 等多个方法
type Reader interface {
	Read(p []byte) (n int, err error)
}

// Writer 同样只有一个方法
type Writer interface {
	Write(p []byte) (n int, err error)
}

// Closer 关闭资源
type Closer interface {
	Close() error
}

// ReadWriter 通过组合创建新接口（不是继承！）
// Java 对比：interface ReadWriter extends Reader, Writer
type ReadWriter interface {
	Reader
	Writer
}

// ReadWriteCloser 组合三个接口
type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

// ============================================
// 2. 隐式接口实现（Duck Typing）
// ============================================

// Logger 业务接口
type Logger interface {
	Log(message string)
}

// ConsoleLogger 实现 - 注意：没有 "implements Logger"
type ConsoleLogger struct {
	prefix string
}

// Log 方法的存在使 ConsoleLogger 自动实现了 Logger 接口
// 这就是 Duck Typing："如果它走起来像鸭子，叫起来像鸭子，那它就是鸭子"
func (l *ConsoleLogger) Log(message string) {
	fmt.Printf("[%s] %s\n", l.prefix, message)
}

// FileLogger 另一个实现
type FileLogger struct {
	filename string
}

func (l *FileLogger) Log(message string) {
	// 简化实现，实际应该写入文件
	fmt.Printf("[FILE:%s] %s\n", l.filename, message)
}

// Java 对比：
// public class ConsoleLogger implements Logger {
//     @Override
//     public void log(String message) { ... }
// }
// 必须显式声明 implements

// ============================================
// 3. 组合优于继承
// ============================================

// Animal 基础结构体（不是基类！）
type Animal struct {
	Name string
	Age  int
}

func (a *Animal) Eat() {
	fmt.Printf("%s is eating\n", a.Name)
}

func (a *Animal) Sleep() {
	fmt.Printf("%s is sleeping\n", a.Name)
}

// Dog 通过嵌入（embedding）组合 Animal
// 这不是继承！是组合！
type Dog struct {
	Animal        // 嵌入 Animal，获得其所有字段和方法
	Breed  string // Dog 特有字段
}

// Bark 是 Dog 特有的方法
func (d *Dog) Bark() {
	fmt.Printf("%s (breed: %s) is barking: Woof!\n", d.Name, d.Breed)
}

// Cat 同样组合 Animal
type Cat struct {
	Animal
	Color string
}

func (c *Cat) Meow() {
	fmt.Printf("%s (color: %s) is meowing: Meow!\n", c.Name, c.Color)
}

// Java 对比：
// public class Dog extends Animal {
//     private String breed;
//     public void bark() { ... }
// }
// 这是继承，Dog "is-a" Animal

// Go 的组合：Dog "has-a" Animal
// 优势：更灵活，避免深层继承树

// ============================================
// 4. 接口组合实战：构建灵活的服务
// ============================================

// DataStore 数据存储接口
type DataStore interface {
	Save(key string, value string) error
	Load(key string) (string, error)
}

// Cache 缓存接口
type Cache interface {
	Get(key string) (string, bool)
	Set(key string, value string)
}

// MemoryStore 实现 DataStore 和 Cache
type MemoryStore struct {
	data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

func (m *MemoryStore) Save(key string, value string) error {
	m.data[key] = value
	return nil
}

func (m *MemoryStore) Load(key string) (string, error) {
	value, exists := m.data[key]
	if !exists {
		return "", fmt.Errorf("key not found: %s", key)
	}
	return value, nil
}

func (m *MemoryStore) Get(key string) (string, bool) {
	value, exists := m.data[key]
	return value, exists
}

func (m *MemoryStore) Set(key string, value string) {
	m.data[key] = value
}

// UserService 依赖接口，不依赖具体实现
type UserService struct {
	store DataStore // 依赖接口
	cache Cache     // 依赖接口
}

func NewUserService(store DataStore, cache Cache) *UserService {
	return &UserService{
		store: store,
		cache: cache,
	}
}

func (s *UserService) GetUser(id string) (string, error) {
	// 先查缓存
	if value, ok := s.cache.Get(id); ok {
		return value, nil
	}

	// 缓存未命中，查存储
	value, err := s.store.Load(id)
	if err != nil {
		return "", err
	}

	// 更新缓存
	s.cache.Set(id, value)
	return value, nil
}

// Java 对比：
// public class UserService {
//     private final DataStore store;
//     private final Cache cache;
//
//     public UserService(DataStore store, Cache cache) {
//         this.store = store;
//         this.cache = cache;
//     }
// }
// 类似，但 Go 的接口更轻量

// ============================================
// 5. 接口适配器模式
// ============================================

// LogWriter 将 Logger 适配为 io.Writer
// 这展示了接口的强大组合能力
type LogWriter struct {
	logger Logger
}

func (lw *LogWriter) Write(p []byte) (n int, err error) {
	lw.logger.Log(string(p))
	return len(p), nil
}

// 现在 LogWriter 实现了 io.Writer 接口
// 可以用在任何需要 io.Writer 的地方

// ============================================
// 6. 空接口与类型断言
// ============================================

// 空接口 interface{} 可以持有任何类型（类似 Java Object）
// Go 1.18+ 推荐使用 any 作为 interface{} 的别名
func PrintAnything(value any) {
	fmt.Printf("Value: %v, Type: %T\n", value, value)

	// 类型断言（Type Assertion）
	if str, ok := value.(string); ok {
		fmt.Printf("  It's a string: %s\n", str)
	} else if num, ok := value.(int); ok {
		fmt.Printf("  It's an int: %d\n", num)
	}
}

// 类型开关（Type Switch）
func DescribeType(value any) {
	switch v := value.(type) {
	case string:
		fmt.Printf("String of length %d\n", len(v))
	case int:
		fmt.Printf("Integer: %d\n", v)
	case Logger:
		fmt.Println("It's a Logger!")
		v.Log("Hello from type switch")
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

func main() {
	fmt.Println("=== 1. 小接口的威力 ===")
	demonstrateSmallInterfaces()

	fmt.Println("\n=== 2. 隐式接口实现（Duck Typing） ===")
	demonstrateDuckTyping()

	fmt.Println("\n=== 3. 组合 vs 继承 ===")
	demonstrateComposition()

	fmt.Println("\n=== 4. 接口组合实战 ===")
	demonstrateInterfaceComposition()

	fmt.Println("\n=== 5. 接口适配器 ===")
	demonstrateAdapter()

	fmt.Println("\n=== 6. 类型断言与类型开关 ===")
	demonstrateTypeAssertion()

	fmt.Println("\n=== 7. 接口的零值（nil） ===")
	demonstrateNilInterface()
}

func demonstrateSmallInterfaces() {
	// 使用 strings.Reader 实现 io.Reader
	reader := strings.NewReader("Hello, Go!")

	// 可以传给任何接受 io.Reader 的函数
	data := make([]byte, 5)
	n, err := reader.Read(data)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Read %d bytes: %s\n", n, string(data))

	// 小接口的优势：
	// 1. 易于实现（只需实现一个方法）
	// 2. 易于组合（多个小接口组合成大接口）
	// 3. 易于测试（mock 简单）

	// Java 对比：InputStream 有 10+ 个方法，实现复杂
}

func demonstrateDuckTyping() {
	// 创建不同的 Logger 实现
	console := &ConsoleLogger{prefix: "CONSOLE"}
	file := &FileLogger{filename: "app.log"}

	// 都可以赋值给 Logger 接口
	// 注意：没有显式的 "implements" 声明！
	var logger Logger

	logger = console
	logger.Log("Message from console")

	logger = file
	logger.Log("Message from file")

	// 隐式接口的优势：
	// 1. 解耦：接口定义者和实现者不需要互相知道
	// 2. 灵活：第三方类型也能实现你的接口
	// 3. 演化：可以为已有类型定义新接口

	// Java 对比：必须显式 implements，修改类定义
}

func demonstrateComposition() {
	// 创建 Dog
	dog := &Dog{
		Animal: Animal{Name: "Buddy", Age: 3},
		Breed:  "Golden Retriever",
	}

	// 可以调用嵌入的 Animal 方法（提升）
	dog.Eat()   // 来自 Animal
	dog.Sleep() // 来自 Animal
	dog.Bark()  // Dog 特有

	// 也可以显式访问嵌入字段
	fmt.Printf("Dog's name: %s\n", dog.Animal.Name)
	// 或者简写（字段提升）
	fmt.Printf("Dog's age: %d\n", dog.Age)

	// 创建 Cat
	cat := &Cat{
		Animal: Animal{Name: "Whiskers", Age: 2},
		Color:  "Orange",
	}
	cat.Eat()
	cat.Meow()

	// 组合的优势：
	// 1. 扁平结构：没有深层继承树
	// 2. 灵活：可以组合多个类型
	// 3. 明确：清楚地看到"有什么"，而不是"是什么"

	// Java 继承的问题：
	// - 脆弱的基类问题（Fragile Base Class）
	// - 钻石继承问题（Diamond Problem）
	// - 过度耦合
}

func demonstrateInterfaceComposition() {
	// 创建存储
	store := NewMemoryStore()

	// MemoryStore 同时实现了 DataStore 和 Cache
	// 可以传给需要不同接口的函数
	service := NewUserService(store, store)

	// 保存用户
	store.Save("user:1", "Alice")

	// 通过服务获取（会使用缓存）
	user, err := service.GetUser("user:1")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("User: %s\n", user)

	// 接口组合的优势：
	// 1. 单一职责：每个接口只做一件事
	// 2. 灵活组合：根据需要组合不同接口
	// 3. 易于测试：可以 mock 单个接口

	// Java 对比：倾向于大接口（God Interface）
	// 例如：Repository<T> 有 save, find, delete, update...
}

func demonstrateAdapter() {
	logger := &ConsoleLogger{prefix: "ADAPTER"}

	// 将 Logger 适配为 io.Writer
	writer := &LogWriter{logger: logger}

	// 现在可以用在需要 io.Writer 的地方
	// 例如：fmt.Fprintf
	fmt.Fprintf(writer, "This goes through the logger!")

	// 适配器模式的威力：
	// 1. 接口之间可以轻松转换
	// 2. 复用现有代码
	// 3. 保持接口简洁

	// 这在 Java 中也可以做，但 Go 的隐式接口让它更自然
}

func demonstrateTypeAssertion() {
	// 类型断言
	PrintAnything("Hello")
	PrintAnything(42)
	PrintAnything(3.14)

	fmt.Println()

	// 类型开关
	DescribeType("Go")
	DescribeType(100)
	DescribeType(&ConsoleLogger{prefix: "TEST"})
	DescribeType([]int{1, 2, 3})

	// 类型断言的用途：
	// 1. 从接口中提取具体类型
	// 2. 检查接口是否实现了其他接口
	// 3. 实现多态行为

	// Java 对比：instanceof + 强制转换
	// if (obj instanceof String) {
	//     String str = (String) obj;
	// }
}

func demonstrateNilInterface() {
	var logger Logger // nil 接口

	// 检查接口是否为 nil
	if logger == nil {
		fmt.Println("Logger is nil")
	}

	// 调用 nil 接口会 panic
	// logger.Log("test") // 💥 panic: nil pointer dereference

	// 但是！接口的陷阱：
	var ptr *ConsoleLogger = nil
	logger = ptr // 接口持有 nil 指针

	// 此时 logger != nil！（因为接口有类型信息）
	if logger != nil {
		fmt.Println("Logger is not nil (but holds nil pointer)")
		// logger.Log("test") // 💥 仍然会 panic
	}

	// 正确检查：
	if logger != nil {
		// 需要额外检查具体值是否为 nil
		// 或者使用反射
		fmt.Println("Interface is not nil, but value might be")
	}

	// 这是 Go 接口的一个陷阱，需要注意
	// Java 的 null 更简单，但也更危险（NPE）
}

/*
===========================================
核心要点总结
===========================================

1. 接口设计哲学：
   Go: 小接口，单一职责，组合使用
   Java: 倾向于大接口，功能丰富

2. 接口实现：
   Go: 隐式（Duck Typing），解耦
   Java: 显式（implements），耦合

3. 代码复用：
   Go: 组合（Composition），扁平
   Java: 继承（Inheritance），树状

4. 类型系统：
   Go: 结构化类型（Structural Typing）
   Java: 名义类型（Nominal Typing）

5. 接口组合：
   Go: 嵌入接口，自然组合
   Java: 接口继承，extends

6. 设计原则：
   - "接受接口，返回结构体"
   - "接口越小越好"
   - "组合优于继承"
   - "为行为定义接口，不是为数据"

7. 优势对比：
   Go 接口：
   ✓ 解耦性强
   ✓ 易于演化
   ✓ 测试友好
   ✓ 第三方类型可实现
   ✗ 运行时检查（略有开销）
   ✗ nil 接口陷阱

   Java 接口：
   ✓ 编译时检查
   ✓ IDE 支持好
   ✓ 显式契约
   ✗ 耦合性强
   ✗ 难以为第三方类型添加接口
   ✗ 深层继承树

===========================================
练习题
===========================================

1. 设计一个 Shape 接口（Area(), Perimeter()），
   实现 Circle, Rectangle, Triangle，
   对比 Java 的抽象类实现

2. 实现一个 MultiWriter，将数据写入多个 Writer，
   体会接口组合的威力

3. 创建一个 Cache 接口，实现 MemoryCache 和 RedisCache（模拟），
   在 UserService 中使用，体会依赖注入

4. 思考：为什么 Go 标准库的 io.Reader 只有一个方法？
   如果有 Read, ReadAll, ReadLine 会怎样？

5. 重构一个 Java 继承体系到 Go 组合，
   体会"组合优于继承"的好处

===========================================
延伸阅读
===========================================

- Effective Go: Interfaces
  https://go.dev/doc/effective_go#interfaces

- Go Blog: Laws of Reflection
  https://go.dev/blog/laws-of-reflection

- Go Proverbs: "The bigger the interface, the weaker the abstraction"
  https://go-proverbs.github.io/

*/
