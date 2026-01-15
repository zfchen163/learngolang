package main

import "fmt"

/*
===========================================
Demo 01: 零值设计哲学
===========================================

Java 思维：
- 对象默认是 null，使用前必须 new
- 基本类型有默认值（int=0, boolean=false）
- NullPointerException 是最常见的运行时错误

Go 思维：
- 所有类型都有零值（zero value），且零值是可用的
- 不需要显式初始化就能安全使用
- 设计目标：减少"未初始化"导致的错误

核心哲学：
"零值应该是有用的"（Zero value should be useful）
*/

// User 结构体 - 对比 Java 的 class
type User struct {
	ID       int
	Name     string
	Email    string
	IsActive bool
	Tags     []string // slice 的零值是 nil，但可以安全使用
}

// Counter 演示零值即可用的设计
type Counter struct {
	count int
	// 在 Java 中，你可能会写构造函数初始化为 0
	// 在 Go 中，int 的零值就是 0，不需要构造函数
}

// Increment 方法可以直接在零值上调用
func (c *Counter) Increment() {
	c.count++
}

func (c *Counter) Value() int {
	return c.count
}

// SafeMap 演示 map 的零值陷阱（少数例外）
type SafeMap struct {
	data map[string]int
}

// Get 安全读取，即使 map 是 nil
func (s *SafeMap) Get(key string) int {
	// 读取 nil map 返回零值，不会 panic
	return s.data[key]
}

// Set 需要先初始化 map（这是 Go 少数需要显式初始化的情况）
func (s *SafeMap) Set(key string, value int) {
	if s.data == nil {
		s.data = make(map[string]int)
	}
	s.data[key] = value
}

func main() {
	fmt.Println("=== 1. 基本类型的零值 ===")
	demonstrateBasicZeroValues()

	fmt.Println("\n=== 2. 结构体的零值（对比 Java null） ===")
	demonstrateStructZeroValue()

	fmt.Println("\n=== 3. 零值即可用的设计优势 ===")
	demonstrateUsefulZeroValue()

	fmt.Println("\n=== 4. Slice 的零值特性 ===")
	demonstrateSliceZeroValue()

	fmt.Println("\n=== 5. Map 的零值陷阱（例外情况） ===")
	demonstrateMapZeroValue()

	fmt.Println("\n=== 6. 指针的零值（nil） ===")
	demonstratePointerZeroValue()
}

func demonstrateBasicZeroValues() {
	// 在 Java 中：int i; 会编译错误（未初始化）
	// 在 Go 中：声明即可用，自动赋零值
	var i int
	var f float64
	var b bool
	var s string

	fmt.Printf("int 零值: %d (Java: 0)\n", i)
	fmt.Printf("float64 零值: %f (Java: 0.0)\n", f)
	fmt.Printf("bool 零值: %t (Java: false)\n", b)
	fmt.Printf("string 零值: %q (Java: null!)\n", s)

	// 设计优势：string 的零值是 ""，不是 nil
	// 这意味着你可以直接使用，不会 NullPointerException
	fmt.Printf("字符串长度: %d (不会 panic)\n", len(s))
}

func demonstrateStructZeroValue() {
	// Java 思维：User user = new User(); 或者 user = null;
	// Go 思维：声明即可用，所有字段都是零值
	var user User

	fmt.Printf("未初始化的 User: %+v\n", user)
	fmt.Printf("可以安全访问字段: ID=%d, Name=%q, IsActive=%t\n",
		user.ID, user.Name, user.IsActive)

	// 在 Java 中，这样会 NullPointerException：
	// User user = null;
	// user.getName(); // 💥 NPE!

	// 在 Go 中，零值结构体的字段都是可访问的
	if user.Name == "" {
		fmt.Println("✓ 可以安全判断字符串是否为空")
	}

	// 对比：显式初始化
	user2 := User{
		ID:       1,
		Name:     "Alice",
		Email:    "alice@example.com",
		IsActive: true,
	}
	fmt.Printf("显式初始化的 User: %+v\n", user2)
}

func demonstrateUsefulZeroValue() {
	// 这是 Go 设计哲学的精髓：零值即可用
	var counter Counter // 零值，count = 0

	// 不需要构造函数，直接使用！
	counter.Increment()
	counter.Increment()
	fmt.Printf("Counter 值: %d\n", counter.Value())

	// Java 对比：
	// Counter counter = new Counter(); // 必须 new
	// 或者更糟：
	// Counter counter = null;
	// counter.increment(); // 💥 NPE!

	// Go 的优势：
	// 1. 减少样板代码（不需要构造函数）
	// 2. 减少运行时错误（不会 NPE）
	// 3. API 更简洁（使用者不需要记住初始化步骤）
}

func demonstrateSliceZeroValue() {
	var tags []string // nil slice

	// 神奇之处：nil slice 可以直接使用！
	fmt.Printf("nil slice: %v, len=%d, cap=%d\n", tags, len(tags), cap(tags))

	// 可以安全遍历（不会 panic）
	for _, tag := range tags {
		fmt.Println(tag) // 不会执行，因为长度为 0
	}

	// 可以直接 append（Go 会自动处理 nil）
	tags = append(tags, "go")
	tags = append(tags, "java")
	fmt.Printf("append 后: %v\n", tags)

	// Java 对比：
	// List<String> tags = null;
	// tags.add("go"); // 💥 NPE!
	// 必须先：tags = new ArrayList<>();

	// Go 的设计哲学：
	// nil slice 在语义上等同于空 slice，可以直接使用
	// 这减少了大量的 nil 检查代码
}

func demonstrateMapZeroValue() {
	var m SafeMap // map 字段是 nil

	// 读取 nil map 是安全的，返回零值
	value := m.Get("key")
	fmt.Printf("从 nil map 读取: %d (安全，返回零值)\n", value)

	// 写入会自动初始化
	m.Set("count", 42)
	fmt.Printf("写入后读取: %d\n", m.Get("count"))

	// 为什么 map 是例外？
	// 因为 map 需要内部哈希表结构，nil map 无法写入
	// 但 Go 的设计让这个问题很容易处理：
	// - 读 nil map：安全，返回零值
	// - 写 nil map：在第一次写入时初始化（如上面的 Set 方法）

	// 裸 map 的陷阱（不推荐）：
	var rawMap map[string]int
	fmt.Printf("读 nil map: %d (安全)\n", rawMap["key"])
	// rawMap["key"] = 1 // 💥 会 panic: assignment to entry in nil map

	// 正确做法：
	rawMap = make(map[string]int)
	rawMap["key"] = 1
	fmt.Printf("初始化后: %d\n", rawMap["key"])
}

func demonstratePointerZeroValue() {
	var ptr *User // nil 指针

	// 检查 nil 是惯用法
	if ptr == nil {
		fmt.Println("指针是 nil（类似 Java 的 null）")
	}

	// 解引用 nil 指针会 panic（类似 Java NPE）
	// fmt.Println(ptr.Name) // 💥 panic: invalid memory address

	// 但 Go 的优势在于：
	// 1. 大多数情况下使用值类型，不需要指针
	// 2. 零值结构体可用，减少了指针的必要性
	// 3. 编译器会帮你做逃逸分析，自动优化

	// 安全使用指针：
	user := &User{Name: "Bob"} // 创建并获取指针
	if user != nil {
		fmt.Printf("安全访问: %s\n", user.Name)
	}

	// 对比 Java：
	// User user = null; // 默认就是 null
	// 在 Go 中，你需要显式声明指针，这让代码意图更清晰
}

/*
===========================================
核心要点总结
===========================================

1. 零值哲学：
   - Go: 所有类型都有零值，且零值应该是有用的
   - Java: 对象默认 null，基本类型有默认值

2. 安全性：
   - Go: 零值可用，减少 NPE 类错误
   - Java: null 是"十亿美元的错误"（Tony Hoare）

3. 简洁性：
   - Go: 不需要构造函数初始化零值
   - Java: 需要 new 或工厂方法

4. 例外情况：
   - map 和 channel 需要 make 初始化才能写入
   - 但读取 nil map 是安全的（返回零值）

5. 设计权衡：
   - Go 牺牲了一点灵活性（没有 null 的三态逻辑）
   - 换来了更好的安全性和简洁性
   - 如果真需要"未设置"的语义，用指针：*int 可以是 nil

===========================================
练习题
===========================================

1. 修改 Counter，添加一个 Reset() 方法，思考零值的作用

2. 创建一个 Buffer 结构体，内部用 []byte，
   确保零值 Buffer 可以直接 Write()

3. 对比：在 Java 中实现一个"零值可用"的类需要什么？
   提示：构造函数、防御式编程、大量 null 检查

4. 思考：为什么 Go 选择 string 零值是 ""，而不是 nil？
   提示：考虑 len(s) 和 s + "x" 的行为

*/
