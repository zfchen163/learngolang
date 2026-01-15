package main

import "fmt"

/*
===========================================
Demo 08: 结构体与方法
===========================================

Java 思维：
- 类（class）是核心
- 方法属于类
- this 隐式传递
- 构造函数、getter/setter

Go 思维：
- 结构体（struct）是数据
- 方法是函数 + 接收者
- 接收者显式传递
- 无构造函数，用工厂函数

核心哲学：
"Go 没有类，只有类型和方法"
"组合优于继承"
"简单胜于复杂"
*/

// ============================================
// 1. 结构体定义
// ============================================

// User 结构体（对比 Java 的 class）
type User struct {
	ID    int
	Name  string
	Email string
	age   int // 小写：包内可见（类似 Java private）
}

func demonstrateStructBasics() {
	fmt.Println("=== 结构体基础 ===")

	// 创建方式 1：字面量
	user1 := User{
		ID:    1,
		Name:  "Alice",
		Email: "alice@example.com",
		age:   30,
	}
	fmt.Printf("user1: %+v\n", user1)

	// 创建方式 2：部分字段（其他为零值）
	user2 := User{Name: "Bob"}
	fmt.Printf("user2: %+v\n", user2)

	// 创建方式 3：零值
	var user3 User
	fmt.Printf("user3: %+v\n", user3)

	// 创建方式 4：new（返回指针）
	user4 := new(User)
	fmt.Printf("user4: %+v\n", user4)

	// Java 对比：
	// User user = new User(1, "Alice", "alice@example.com");
	// 或使用 Builder 模式

	// Go 的优势：
	// - 零值可用
	// - 不需要构造函数
	// - 语法简洁

	fmt.Println()
}

// ============================================
// 2. 方法：值接收者 vs 指针接收者
// ============================================

// GetName 值接收者（接收副本）
func (u User) GetName() string {
	return u.Name
}

// SetName 值接收者（修改不生效）
func (u User) SetName(name string) {
	u.Name = name // 修改副本
}

// SetNamePointer 指针接收者（修改生效）
func (u *User) SetNamePointer(name string) {
	u.Name = name // 修改原对象
}

// GetAge 指针接收者（也可以读取）
func (u *User) GetAge() int {
	return u.age
}

func demonstrateMethods() {
	fmt.Println("=== 方法 ===")

	user := User{ID: 1, Name: "Alice", age: 30}

	// 值接收者：读取
	fmt.Printf("Name: %s\n", user.GetName())

	// 值接收者：修改不生效
	user.SetName("Bob")
	fmt.Printf("After SetName: %s (未改变)\n", user.Name)

	// 指针接收者：修改生效
	user.SetNamePointer("Bob")
	fmt.Printf("After SetNamePointer: %s (已改变)\n", user.Name)

	// 指针接收者：读取
	fmt.Printf("Age: %d\n", user.GetAge())

	// Java 对比：
	// public class User {
	//     private String name;
	//     public String getName() { return name; }
	//     public void setName(String name) { this.name = name; }
	// }

	// Go 的差异：
	// - 没有 this，接收者显式传递
	// - 可以选择值或指针接收者
	// - 方法可以定义在任何类型上（不只是结构体）

	fmt.Println()
}

// ============================================
// 3. 何时使用值接收者，何时使用指针接收者
// ============================================

// Point 小型不可变结构体：使用值接收者
type Point struct {
	X, Y int
}

func (p Point) Distance() float64 {
	return float64(p.X*p.X + p.Y*p.Y)
}

func (p Point) Add(other Point) Point {
	return Point{X: p.X + other.X, Y: p.Y + other.Y}
}

// Account 可变结构体：使用指针接收者
type Account struct {
	ID      int
	Balance float64
}

func (a *Account) Deposit(amount float64) {
	a.Balance += amount
}

func (a *Account) Withdraw(amount float64) error {
	if a.Balance < amount {
		return fmt.Errorf("insufficient balance")
	}
	a.Balance -= amount
	return nil
}

func demonstrateReceiverChoice() {
	fmt.Println("=== 接收者选择 ===")

	// 值接收者：不可变语义
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 3, Y: 4}
	p3 := p1.Add(p2)
	fmt.Printf("p1: %+v (未改变)\n", p1)
	fmt.Printf("p3: %+v (新值)\n", p3)

	// 指针接收者：可变语义
	account := &Account{ID: 1, Balance: 100}
	account.Deposit(50)
	fmt.Printf("After deposit: Balance=%.2f\n", account.Balance)
	account.Withdraw(30)
	fmt.Printf("After withdraw: Balance=%.2f\n", account.Balance)

	// 选择原则：
	// 值接收者：
	// ✓ 小型结构体（< 64 字节）
	// ✓ 不可变语义
	// ✓ 并发安全
	//
	// 指针接收者：
	// ✓ 需要修改
	// ✓ 大型结构体
	// ✓ 保持一致性（如果有一个方法用指针，其他也用）

	fmt.Println()
}

// ============================================
// 4. 工厂函数（构造函数）
// ============================================

// NewUser 工厂函数（类似 Java 构造函数）
func NewUser(id int, name, email string) *User {
	return &User{
		ID:    id,
		Name:  name,
		Email: email,
		age:   0, // 默认值
	}
}

// NewUserWithAge 带更多参数的工厂函数
func NewUserWithAge(id int, name, email string, age int) *User {
	return &User{
		ID:    id,
		Name:  name,
		Email: email,
		age:   age,
	}
}

func demonstrateFactoryFunctions() {
	fmt.Println("=== 工厂函数 ===")

	user1 := NewUser(1, "Alice", "alice@example.com")
	fmt.Printf("user1: %+v\n", user1)

	user2 := NewUserWithAge(2, "Bob", "bob@example.com", 25)
	fmt.Printf("user2: %+v\n", user2)

	// Java 对比：
	// public User(int id, String name, String email) {
	//     this.id = id;
	//     this.name = name;
	//     this.email = email;
	// }

	// Go 的优势：
	// - 可以返回接口而不是具体类型
	// - 可以有多个"构造函数"（不同名字）
	// - 可以做额外的初始化和验证

	fmt.Println()
}

// ============================================
// 5. 方法可以定义在任何类型上
// ============================================

// MyInt 自定义类型
type MyInt int

func (m MyInt) Double() MyInt {
	return m * 2
}

func (m MyInt) IsEven() bool {
	return m%2 == 0
}

// Celsius 温度类型
type Celsius float64

func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

type Fahrenheit float64

func (f Fahrenheit) ToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

func demonstrateMethodsOnTypes() {
	fmt.Println("=== 任意类型的方法 ===")

	// 基本类型的方法
	var n MyInt = 5
	fmt.Printf("%d doubled: %d\n", n, n.Double())
	fmt.Printf("%d is even: %t\n", n, n.IsEven())

	// 温度转换
	c := Celsius(100)
	f := c.ToFahrenheit()
	fmt.Printf("%.2f°C = %.2f°F\n", c, f)

	// Java 对比：
	// 不能为基本类型添加方法
	// 需要包装类或工具类

	// Go 的优势：
	// - 可以为任何类型添加方法
	// - 类型安全（Celsius vs Fahrenheit）
	// - 代码更自然

	fmt.Println()
}

// ============================================
// 6. 嵌入（Embedding）：组合的实现
// ============================================

// Person 基础结构体
type Person struct {
	Name string
	Age  int
}

func (p *Person) Greet() {
	fmt.Printf("Hi, I'm %s\n", p.Name)
}

// Employee 嵌入 Person
type Employee struct {
	Person      // 嵌入（匿名字段）
	EmployeeID  int
	Department  string
}

func (e *Employee) Work() {
	fmt.Printf("%s is working in %s\n", e.Name, e.Department)
}

// Manager 嵌入 Employee
type Manager struct {
	Employee
	TeamSize int
}

func (m *Manager) Manage() {
	fmt.Printf("%s manages %d people\n", m.Name, m.TeamSize)
}

func demonstrateEmbedding() {
	fmt.Println("=== 嵌入（组合） ===")

	// 创建 Employee
	emp := Employee{
		Person:     Person{Name: "Alice", Age: 30},
		EmployeeID: 1001,
		Department: "Engineering",
	}

	// 可以直接访问嵌入字段（字段提升）
	fmt.Printf("Name: %s\n", emp.Name) // 等同于 emp.Person.Name
	emp.Greet()                        // 方法提升
	emp.Work()

	// 创建 Manager
	mgr := Manager{
		Employee: Employee{
			Person:     Person{Name: "Bob", Age: 35},
			EmployeeID: 2001,
			Department: "Engineering",
		},
		TeamSize: 10,
	}

	mgr.Greet()  // 来自 Person
	mgr.Work()   // 来自 Employee
	mgr.Manage() // Manager 自己的方法

	// Java 对比：
	// public class Employee extends Person {
	//     private int employeeId;
	//     private String department;
	// }

	// Go 的差异：
	// - 不是继承，是组合
	// - 可以嵌入多个类型
	// - 没有虚方法、重写等概念

	fmt.Println()
}

// ============================================
// 7. 方法重写（覆盖）
// ============================================

type Animal struct {
	Name string
}

func (a *Animal) Speak() {
	fmt.Printf("%s makes a sound\n", a.Name)
}

type Dog struct {
	Animal
	Breed string
}

// "重写" Speak 方法
func (d *Dog) Speak() {
	fmt.Printf("%s barks: Woof!\n", d.Name)
}

func demonstrateMethodOverride() {
	fmt.Println("=== 方法覆盖 ===")

	dog := Dog{
		Animal: Animal{Name: "Buddy"},
		Breed:  "Golden Retriever",
	}

	// 调用 Dog 的 Speak
	dog.Speak()

	// 调用 Animal 的 Speak
	dog.Animal.Speak()

	// Go 的"重写"：
	// - 不是真正的重写（没有虚方法表）
	// - 只是同名方法
	// - 可以显式调用被"覆盖"的方法

	// Java 对比：
	// @Override
	// public void speak() { ... }
	// 无法调用父类的被重写方法（除非用 super）

	fmt.Println()
}

// ============================================
// 8. 接口实现（隐式）
// ============================================

type Speaker interface {
	Speak()
}

func MakeSpeak(s Speaker) {
	s.Speak()
}

func demonstrateInterfaceImplementation() {
	fmt.Println("=== 接口实现 ===")

	dog := &Dog{
		Animal: Animal{Name: "Max"},
		Breed:  "Labrador",
	}

	// Dog 自动实现了 Speaker 接口
	MakeSpeak(dog)

	// Java 对比：
	// public class Dog implements Speaker {
	//     @Override
	//     public void speak() { ... }
	// }

	// Go 的优势：
	// - 隐式实现，解耦
	// - 不需要修改类型定义
	// - 第三方类型也能实现你的接口

	fmt.Println()
}

// ============================================
// 9. 结构体标签（Tags）
// ============================================

type Product struct {
	ID    int     `json:"id" db:"product_id"`
	Name  string  `json:"name" db:"product_name"`
	Price float64 `json:"price" db:"price"`
}

func demonstrateStructTags() {
	fmt.Println("=== 结构体标签 ===")

	// 标签用于元数据，常用于：
	// - JSON 序列化：json:"field_name"
	// - 数据库映射：db:"column_name"
	// - 验证：validate:"required,min=1"

	product := Product{
		ID:    1,
		Name:  "Laptop",
		Price: 999.99,
	}

	fmt.Printf("Product: %+v\n", product)

	// 使用反射读取标签：
	// field, _ := reflect.TypeOf(product).FieldByName("ID")
	// tag := field.Tag.Get("json") // "id"

	// Java 对比：
	// @JsonProperty("id")
	// @Column(name = "product_id")
	// private int id;

	// Go 的标签更轻量，但功能类似

	fmt.Println()
}

// ============================================
// 10. 最佳实践
// ============================================

func demonstrateBestPractices() {
	fmt.Println("=== 最佳实践 ===")

	// 1. 工厂函数返回指针
	user := NewUser(1, "Alice", "alice@example.com")
	_ = user

	// 2. 方法接收者保持一致
	// - 如果有一个方法用指针，其他也用指针

	// 3. 小型不可变结构体用值接收者
	p := Point{X: 1, Y: 2}
	_ = p.Distance()

	// 4. 需要修改的方法用指针接收者
	account := &Account{ID: 1, Balance: 100}
	account.Deposit(50)

	// 5. 使用嵌入实现组合
	emp := Employee{
		Person:     Person{Name: "Bob", Age: 30},
		EmployeeID: 1001,
	}
	emp.Greet()

	// 6. 导出字段用大写，私有字段用小写
	// type User struct {
	//     ID   int    // 导出
	//     name string // 私有
	// }

	// 7. 使用结构体标签进行元数据标注

	fmt.Println()
}

func main() {
	demonstrateStructBasics()
	demonstrateMethods()
	demonstrateReceiverChoice()
	demonstrateFactoryFunctions()
	demonstrateMethodsOnTypes()
	demonstrateEmbedding()
	demonstrateMethodOverride()
	demonstrateInterfaceImplementation()
	demonstrateStructTags()
	demonstrateBestPractices()
}

/*
===========================================
核心要点总结
===========================================

1. 结构体 vs 类：
   Go: 结构体是数据，方法是函数
   Java: 类是数据 + 方法的封装

2. 方法接收者：
   - 值接收者：接收副本，不可变
   - 指针接收者：接收指针，可变

3. 构造函数：
   Go: 工厂函数（NewXxx）
   Java: 构造函数（new Xxx()）

4. 继承 vs 组合：
   Go: 嵌入（组合）
   Java: 继承（extends）

5. 接口实现：
   Go: 隐式（Duck Typing）
   Java: 显式（implements）

6. 可见性：
   Go: 大写导出，小写私有
   Java: public, private, protected

7. 方法定义：
   Go: 可以为任何类型定义方法
   Java: 只能在类内定义方法

8. 设计哲学：
   - "组合优于继承"
   - "简单胜于复杂"
   - "显式优于隐式"

===========================================
练习题
===========================================

1. 实现一个 Stack 结构体，支持 Push, Pop, Peek 操作，
   对比 Java 的 Stack 类

2. 实现一个 LinkedList，使用结构体和指针

3. 实现一个 Shape 接口和多个实现（Circle, Rectangle），
   体会隐式接口

4. 使用嵌入实现一个 Logger 功能，
   让任何结构体都能"继承"日志能力

5. 对比实现：
   - Java: 类继承体系
   - Go: 结构体组合
   体会设计差异

===========================================
常见陷阱
===========================================

1. 值接收者陷阱：
   func (u User) SetName(name string) {
       u.Name = name // 修改副本，不生效！
   }

2. 接口实现陷阱：
   type Counter struct { count int }
   func (c *Counter) Increment() { c.count++ }
   var i Incrementer = Counter{} // ❌ 编译错误
   var i Incrementer = &Counter{} // ✓ 正确

3. 嵌入字段冲突：
   type A struct { Name string }
   type B struct { Name string }
   type C struct { A; B }
   c.Name // ❌ 编译错误：ambiguous selector

4. 方法集陷阱：
   - T 的方法集：T 的方法
   - *T 的方法集：T 和 *T 的方法

===========================================
延伸阅读
===========================================

- Effective Go: Methods
  https://go.dev/doc/effective_go#methods

- Go FAQ: Why is there no type inheritance?
  https://go.dev/doc/faq#inheritance

- Go Blog: Object-Oriented Programming in Go
  https://go.dev/blog/object-oriented-programming

*/
