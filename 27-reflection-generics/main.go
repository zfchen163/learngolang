package main

import (
	"fmt"
	"log"
	"reflect"
	"sort"
)

/*
反射与泛型
Java 对比：类似 Java Reflection + Generics
Go 优势：
1. 反射性能好（相比 Java）
2. 泛型简洁（Go 1.18+）
3. 类型安全
4. 编译时检查

本示例演示：
1. 反射基础（Type、Value）
2. 类型断言和类型切换
3. 泛型函数和类型
4. 反射与泛型结合
5. 实际应用场景
*/

// ==================== 反射基础 ====================

// InspectStruct 检查结构体
func InspectStruct(v interface{}) {
	t := reflect.TypeOf(v)
	vVal := reflect.ValueOf(v)

	fmt.Printf("类型: %s\n", t.Name())
	fmt.Printf("种类: %s\n", t.Kind())
	fmt.Printf("字段数: %d\n", t.NumField())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := vVal.Field(i)
		fmt.Printf("  字段 %d: %s (%s) = %v\n", i, field.Name, field.Type, value.Interface())
	}
}

// SetFieldValue 设置字段值（使用指针）
func SetFieldValue(obj interface{}, fieldName string, newValue interface{}) error {
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr {
		return fmt.Errorf("obj must be a pointer")
	}

	v = v.Elem()
	field := v.FieldByName(fieldName)
	if !field.IsValid() {
		return fmt.Errorf("field %s not found", fieldName)
	}

	if !field.CanSet() {
		return fmt.Errorf("field %s cannot be set", fieldName)
	}

	newVal := reflect.ValueOf(newValue)
	if field.Type() != newVal.Type() {
		return fmt.Errorf("type mismatch: expected %s, got %s", field.Type(), newVal.Type())
	}

	field.Set(newVal)
	return nil
}

// CallMethod 调用方法
func CallMethod(obj interface{}, methodName string, args ...interface{}) ([]interface{}, error) {
	v := reflect.ValueOf(obj)
	method := v.MethodByName(methodName)
	if !method.IsValid() {
		return nil, fmt.Errorf("method %s not found", methodName)
	}

	// 准备参数
	argValues := make([]reflect.Value, len(args))
	for i, arg := range args {
		argValues[i] = reflect.ValueOf(arg)
	}

	// 调用方法
	results := method.Call(argValues)

	// 转换返回值
	retValues := make([]interface{}, len(results))
	for i, result := range results {
		retValues[i] = result.Interface()
	}

	return retValues, nil
}

// ==================== 类型断言和类型切换 ====================

// TypeAssertionExample 类型断言示例
func TypeAssertionExample(v interface{}) {
	// 类型断言
	if str, ok := v.(string); ok {
		fmt.Printf("是字符串: %s\n", str)
	} else if num, ok := v.(int); ok {
		fmt.Printf("是整数: %d\n", num)
	} else {
		fmt.Printf("未知类型: %T\n", v)
	}

	// 类型切换
	switch val := v.(type) {
	case string:
		fmt.Printf("字符串长度: %d\n", len(val))
	case int:
		fmt.Printf("整数值: %d\n", val)
	case float64:
		fmt.Printf("浮点数: %.2f\n", val)
	case bool:
		fmt.Printf("布尔值: %v\n", val)
	default:
		fmt.Printf("其他类型: %T\n", val)
	}
}

// ==================== 泛型（Go 1.18+）====================

// Find 在切片中查找元素（泛型）
func Find[T comparable](slice []T, value T) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

// Max 返回最大值（泛型，需要 Ordered 约束）
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

func Max[T Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Filter 过滤切片（泛型）
func Filter[T any](slice []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Map 映射切片（泛型）
func Map[T any, R any](slice []T, mapper func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = mapper(v)
	}
	return result
}

// Reduce 归约切片（泛型）
func Reduce[T any, R any](slice []T, initial R, reducer func(R, T) R) R {
	result := initial
	for _, v := range slice {
		result = reducer(result, v)
	}
	return result
}

// Stack 泛型栈
type Stack[T any] struct {
	items []T
}

// NewStack 创建栈
func NewStack[T any]() *Stack[T] {
	return &Stack[T]{items: make([]T, 0)}
}

// Push 入栈
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop 出栈
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

// Peek 查看栈顶
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Size 栈大小
func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Queue 泛型队列
type Queue[T any] struct {
	items []T
}

// NewQueue 创建队列
func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{items: make([]T, 0)}
}

// Enqueue 入队
func (q *Queue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

// Dequeue 出队
func (q *Queue[T]) Dequeue() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

// Size 队列大小
func (q *Queue[T]) Size() int {
	return len(q.items)
}

// Comparable 可比较类型约束
type Comparable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

// SortSlice 排序切片（泛型）
func SortSlice[T Comparable](slice []T) {
	sort.Slice(slice, func(i, j int) bool {
		return slice[i] < slice[j]
	})
}

// ==================== 反射与泛型结合 ====================

// GetFieldNames 获取结构体字段名（反射）
func GetFieldNames[T any](obj T) []string {
	t := reflect.TypeOf(obj)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil
	}

	names := make([]string, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		names[i] = t.Field(i).Name
	}
	return names
}

// GetFieldValues 获取结构体字段值（反射）
func GetFieldValues[T any](obj T) map[string]interface{} {
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil
	}

	result := make(map[string]interface{})
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		result[field.Name] = value.Interface()
	}
	return result
}

// CopyStruct 复制结构体（反射）
func CopyStruct(src, dst interface{}) error {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	if srcVal.Kind() == reflect.Ptr {
		srcVal = srcVal.Elem()
	}
	if dstVal.Kind() != reflect.Ptr {
		return fmt.Errorf("dst must be a pointer")
	}
	dstVal = dstVal.Elem()

	if srcVal.Type() != dstVal.Type() {
		return fmt.Errorf("type mismatch")
	}

	for i := 0; i < srcVal.NumField(); i++ {
		dstVal.Field(i).Set(srcVal.Field(i))
	}

	return nil
}

// ==================== 实际应用 ====================

// Person 人员结构
type Person struct {
	Name string
	Age  int
	City string
}

// String 方法
func (p Person) String() string {
	return fmt.Sprintf("%s (%d) from %s", p.Name, p.Age, p.City)
}

// GetInfo 方法
func (p Person) GetInfo() string {
	return fmt.Sprintf("Name: %s, Age: %d", p.Name, p.Age)
}

func main() {
	fmt.Println("=== 反射与泛型 ===\n")

	// 1. 反射基础
	fmt.Println("1. 反射基础")
	person := Person{Name: "Alice", Age: 25, City: "Beijing"}
	InspectStruct(person)

	// 修改字段值
	personPtr := &person
	if err := SetFieldValue(personPtr, "Age", 26); err != nil {
		log.Printf("设置字段失败: %v", err)
	} else {
		fmt.Printf("   修改后年龄: %d\n", person.Age)
	}

	// 调用方法
	results, err := CallMethod(person, "GetInfo")
	if err != nil {
		log.Printf("调用方法失败: %v", err)
	} else {
		fmt.Printf("   方法返回值: %v\n", results[0])
	}

	// 2. 类型断言和类型切换
	fmt.Println("\n2. 类型断言和类型切换")
	TypeAssertionExample("hello")
	TypeAssertionExample(42)
	TypeAssertionExample(3.14)
	TypeAssertionExample(true)

	// 3. 泛型函数
	fmt.Println("\n3. 泛型函数")

	// Find
	intSlice := []int{1, 2, 3, 4, 5}
	index := Find(intSlice, 3)
	fmt.Printf("   Find([1,2,3,4,5], 3) = %d\n", index)

	// Filter
	evenNumbers := Filter(intSlice, func(x int) bool {
		return x%2 == 0
	})
	fmt.Printf("   Filter(偶数): %v\n", evenNumbers)

	// Map
	doubled := Map(intSlice, func(x int) int {
		return x * 2
	})
	fmt.Printf("   Map(翻倍): %v\n", doubled)

	// Reduce
	sum := Reduce(intSlice, 0, func(acc, x int) int {
		return acc + x
	})
	fmt.Printf("   Reduce(求和): %d\n", sum)

	// 4. 泛型数据结构
	fmt.Println("\n4. 泛型数据结构")

	// Stack
	stack := NewStack[int]()
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)
	fmt.Printf("   栈大小: %d\n", stack.Size())
	if top, ok := stack.Peek(); ok {
		fmt.Printf("   栈顶: %d\n", top)
	}
	if item, ok := stack.Pop(); ok {
		fmt.Printf("   出栈: %d\n", item)
	}

	// Queue
	queue := NewQueue[string]()
	queue.Enqueue("first")
	queue.Enqueue("second")
	queue.Enqueue("third")
	fmt.Printf("   队列大小: %d\n", queue.Size())
	if item, ok := queue.Dequeue(); ok {
		fmt.Printf("   出队: %s\n", item)
	}

	// 5. 排序（泛型）
	fmt.Println("\n5. 排序（泛型）")
	unsorted := []int{3, 1, 4, 1, 5, 9, 2, 6}
	fmt.Printf("   排序前: %v\n", unsorted)
	SortSlice(unsorted)
	fmt.Printf("   排序后: %v\n", unsorted)

	// 6. 反射与泛型结合
	fmt.Println("\n6. 反射与泛型结合")

	// 获取字段名
	fieldNames := GetFieldNames(person)
	fmt.Printf("   字段名: %v\n", fieldNames)

	// 获取字段值
	fieldValues := GetFieldValues(person)
	fmt.Printf("   字段值: %v\n", fieldValues)

	// 复制结构体
	var newPerson Person
	if err := CopyStruct(person, &newPerson); err != nil {
		log.Printf("复制失败: %v", err)
	} else {
		fmt.Printf("   复制成功: %v\n", newPerson)
	}

	fmt.Println("\n✅ 反射与泛型示例完成！")
	fmt.Println("\n提示：")
	fmt.Println("  1. 反射性能比直接调用慢，谨慎使用")
	fmt.Println("  2. 泛型在 Go 1.18+ 才支持")
	fmt.Println("  3. 类型约束可以组合使用")
	fmt.Println("  4. 反射适合框架和工具开发")
	fmt.Println("  5. 泛型适合通用数据结构和算法")
}

/*
反射最佳实践：

1. 性能考虑：
   ✅ 反射比直接调用慢 10-100 倍
   ✅ 缓存反射结果
   ✅ 避免在热点路径使用反射

2. 类型安全：
   ✅ 使用类型断言检查类型
   ✅ 使用类型切换处理多种类型
   ✅ 检查 CanSet() 和 IsValid()

3. 常见用途：
   ✅ JSON/XML 序列化
   ✅ ORM 框架
   ✅ 依赖注入
   ✅ 代码生成工具

泛型最佳实践：

1. 类型约束：
   ✅ 使用接口约束
   ✅ 使用 ~ 表示底层类型
   ✅ 组合多个约束

2. 使用场景：
   ✅ 通用数据结构（栈、队列、树）
   ✅ 通用算法（排序、查找）
   ✅ 工具函数（Map、Filter、Reduce）

3. 限制：
   ❌ 不能用于方法
   ❌ 不能用于接口类型
   ❌ 某些操作不支持

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 反射库          │ java.lang.reflect│ reflect         │
│ 泛型            │ Generics (1.5+)  │ Generics (1.18+)│
│ 类型擦除        │ 是               │ 否              │
│ 性能            │ 慢               │ 相对快          │
│ 类型安全        │ 运行时检查       │ 编译时检查      │
└─────────────────┴──────────────────┴─────────────────┘

Go 优势：
1. 反射性能相对好
2. 泛型无类型擦除
3. 编译时类型检查
4. 代码简洁

运行示例：
go run main.go
*/
