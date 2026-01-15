package main

import "fmt"

/*
===========================================
Demo 06: Slice 内部机制
===========================================

Java 思维：
- ArrayList：动态数组，自动扩容
- 容量管理对用户透明
- 不区分长度和容量

Go 思维：
- Slice：底层数组的视图
- 显式的长度（len）和容量（cap）
- 理解内部结构才能正确使用

核心哲学：
"Slice 是对数组的引用，不是值"
"理解底层机制，避免意外的共享"
*/

// ============================================
// 1. Slice 的内部结构
// ============================================

func demonstrateSliceStructure() {
	fmt.Println("=== Slice 内部结构 ===")

	// Slice 的内部结构（简化）：
	// type slice struct {
	//     ptr *array  // 指向底层数组的指针
	//     len int     // 长度（当前元素个数）
	//     cap int     // 容量（底层数组大小）
	// }

	s := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice: %v\n", s)
	fmt.Printf("len=%d, cap=%d\n", len(s), cap(s))

	// Java 对比：
	// ArrayList<Integer> list = new ArrayList<>(Arrays.asList(1, 2, 3, 4, 5));
	// list.size() // 只有大小，容量是内部细节

	// Go 的优势：
	// - 显式的 len 和 cap，性能可控
	// - 可以预分配容量，减少扩容

	fmt.Println()
}

// ============================================
// 2. 创建 Slice 的方式
// ============================================

func demonstrateSliceCreation() {
	fmt.Println("=== 创建 Slice ===")

	// 方式 1：字面量
	s1 := []int{1, 2, 3}
	fmt.Printf("字面量: %v, len=%d, cap=%d\n", s1, len(s1), cap(s1))

	// 方式 2：make（指定长度）
	s2 := make([]int, 5) // len=5, cap=5, 元素为零值
	fmt.Printf("make([]int, 5): %v, len=%d, cap=%d\n", s2, len(s2), cap(s2))

	// 方式 3：make（指定长度和容量）
	s3 := make([]int, 3, 10) // len=3, cap=10
	fmt.Printf("make([]int, 3, 10): %v, len=%d, cap=%d\n", s3, len(s3), cap(s3))

	// 方式 4：nil slice
	var s4 []int // nil slice, len=0, cap=0
	fmt.Printf("nil slice: %v, len=%d, cap=%d, is nil=%t\n",
		s4, len(s4), cap(s4), s4 == nil)

	// 方式 5：空 slice
	s5 := []int{} // 非 nil, len=0, cap=0
	fmt.Printf("empty slice: %v, len=%d, cap=%d, is nil=%t\n",
		s5, len(s5), cap(s5), s5 == nil)

	// nil slice vs 空 slice：
	// - nil slice：未分配内存
	// - 空 slice：分配了内存但长度为 0
	// - 大多数情况下行为相同，但 JSON 序列化不同

	fmt.Println()
}

// ============================================
// 3. Slice 切片操作
// ============================================

func demonstrateSlicing() {
	fmt.Println("=== Slice 切片操作 ===")

	s := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("原始 slice: %v\n", s)

	// 切片语法：s[low:high]
	s1 := s[2:5] // [2, 3, 4]
	fmt.Printf("s[2:5]: %v, len=%d, cap=%d\n", s1, len(s1), cap(s1))

	// 注意：cap 是从 low 到底层数组末尾！
	// s1 的 cap = len(s) - 2 = 8

	// 省略 low（默认 0）
	s2 := s[:3] // [0, 1, 2]
	fmt.Printf("s[:3]: %v\n", s2)

	// 省略 high（默认 len）
	s3 := s[7:] // [7, 8, 9]
	fmt.Printf("s[7:]: %v\n", s3)

	// 完整切片（复制引用，不复制数据）
	s4 := s[:] // 整个 slice
	fmt.Printf("s[:]: %v\n", s4)

	// 三索引切片：s[low:high:max]（限制容量）
	s5 := s[2:5:7] // len=3, cap=5
	fmt.Printf("s[2:5:7]: %v, len=%d, cap=%d\n", s5, len(s5), cap(s5))

	// Java 对比：
	// List<Integer> subList = list.subList(2, 5);
	// subList 是视图，修改会影响原 list

	fmt.Println()
}

// ============================================
// 4. Slice 共享底层数组（陷阱！）
// ============================================

func demonstrateSharedArray() {
	fmt.Println("=== Slice 共享底层数组 ===")

	s1 := []int{1, 2, 3, 4, 5}
	s2 := s1[1:4] // [2, 3, 4]

	fmt.Printf("s1: %v\n", s1)
	fmt.Printf("s2: %v\n", s2)

	// 修改 s2 会影响 s1（共享底层数组）
	s2[0] = 999
	fmt.Printf("修改 s2[0] 后:\n")
	fmt.Printf("s1: %v (被影响了！)\n", s1)
	fmt.Printf("s2: %v\n", s2)

	// 这是 Go slice 最常见的陷阱！
	// Java 的 subList 也有类似问题，但 Go 更隐蔽

	// 如何避免？使用 copy
	s3 := make([]int, len(s2))
	copy(s3, s2) // 深拷贝
	s3[0] = 777
	fmt.Printf("使用 copy 后:\n")
	fmt.Printf("s2: %v (未被影响)\n", s2)
	fmt.Printf("s3: %v\n", s3)

	fmt.Println()
}

// ============================================
// 5. Append 操作：扩容机制
// ============================================

func demonstrateAppend() {
	fmt.Println("=== Append 操作 ===")

	s := make([]int, 0, 3) // len=0, cap=3
	fmt.Printf("初始: len=%d, cap=%d\n", len(s), cap(s))

	// Append 1
	s = append(s, 1)
	fmt.Printf("append(1): %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// Append 2
	s = append(s, 2)
	fmt.Printf("append(2): %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// Append 3
	s = append(s, 3)
	fmt.Printf("append(3): %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// Append 4（触发扩容！）
	s = append(s, 4)
	fmt.Printf("append(4): %v, len=%d, cap=%d (扩容了！)\n", s, len(s), cap(s))

	// 扩容规则（简化）：
	// - cap < 1024：翻倍
	// - cap >= 1024：增长 25%

	// Java 对比：
	// ArrayList 扩容：capacity * 1.5

	fmt.Println()
}

// ============================================
// 6. Append 陷阱：共享底层数组
// ============================================

func demonstrateAppendTrap() {
	fmt.Println("=== Append 陷阱 ===")

	s1 := []int{1, 2, 3, 4, 5}
	s2 := s1[0:3] // [1, 2, 3], 但 cap=5

	fmt.Printf("s1: %v, len=%d, cap=%d\n", s1, len(s1), cap(s1))
	fmt.Printf("s2: %v, len=%d, cap=%d\n", s2, len(s2), cap(s2))

	// Append 到 s2（不会扩容，因为 cap 够）
	s2 = append(s2, 999)
	fmt.Printf("append 后:\n")
	fmt.Printf("s1: %v (被影响了！)\n", s1)
	fmt.Printf("s2: %v\n", s2)

	// 为什么？
	// s2 的 cap=5，append 不会扩容，直接修改底层数组
	// s1[3] 被覆盖为 999

	// 如何避免？使用三索引切片限制容量
	s3 := s1[0:3:3] // len=3, cap=3
	s3 = append(s3, 777)
	fmt.Printf("使用三索引切片后:\n")
	fmt.Printf("s1: %v (未被影响)\n", s1)
	fmt.Printf("s3: %v (新数组)\n", s3)

	fmt.Println()
}

// ============================================
// 7. Copy 操作
// ============================================

func demonstrateCopy() {
	fmt.Println("=== Copy 操作 ===")

	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)

	// copy(dst, src) 返回复制的元素个数
	n := copy(dst, src)
	fmt.Printf("复制了 %d 个元素\n", n)
	fmt.Printf("src: %v\n", src)
	fmt.Printf("dst: %v\n", dst)

	// 修改 dst 不影响 src
	dst[0] = 999
	fmt.Printf("修改 dst 后:\n")
	fmt.Printf("src: %v (未被影响)\n", src)
	fmt.Printf("dst: %v\n", dst)

	// copy 的特点：
	// - 复制 min(len(dst), len(src)) 个元素
	// - 深拷贝，不共享底层数组
	// - 返回实际复制的元素个数

	// Java 对比：
	// System.arraycopy(src, 0, dst, 0, length);
	// 或 Arrays.copyOf(src, length);

	fmt.Println()
}

// ============================================
// 8. Slice 作为函数参数
// ============================================

func modifySlice(s []int) {
	s[0] = 999 // 修改底层数组
}

func appendToSlice(s []int) []int {
	s = append(s, 999) // 可能扩容，返回新 slice
	return s
}

func demonstrateSliceAsParameter() {
	fmt.Println("=== Slice 作为参数 ===")

	s := []int{1, 2, 3}
	fmt.Printf("原始: %v\n", s)

	// 修改元素（影响原 slice）
	modifySlice(s)
	fmt.Printf("修改后: %v (被影响了)\n", s)

	// Append（不影响原 slice，除非不扩容）
	s2 := appendToSlice(s)
	fmt.Printf("原 slice: %v\n", s)
	fmt.Printf("新 slice: %v\n", s2)

	// Slice 作为参数的行为：
	// - 传递的是 slice 结构体的副本（ptr, len, cap）
	// - 修改元素：影响原 slice（共享底层数组）
	// - Append：可能扩容，返回新 slice

	// Java 对比：
	// void modify(List<Integer> list) {
	//     list.set(0, 999); // 影响原 list
	//     list.add(999);    // 也影响原 list
	// }

	fmt.Println()
}

// ============================================
// 9. 性能优化：预分配容量
// ============================================

func demonstratePreallocation() {
	fmt.Println("=== 预分配容量 ===")

	// 不好的做法：频繁扩容
	s1 := []int{}
	for i := 0; i < 10; i++ {
		s1 = append(s1, i)
		// 可能触发多次扩容和内存分配
	}
	fmt.Printf("未预分配: %v\n", s1)

	// 好的做法：预分配容量
	s2 := make([]int, 0, 10) // 预分配 cap=10
	for i := 0; i < 10; i++ {
		s2 = append(s2, i)
		// 不会扩容，性能更好
	}
	fmt.Printf("预分配: %v\n", s2)

	// 性能差异：
	// - 未预分配：多次扩容，多次内存分配和复制
	// - 预分配：一次分配，无复制

	// Java 对比：
	// List<Integer> list = new ArrayList<>(10); // 预分配

	fmt.Println()
}

// ============================================
// 10. Slice 的最佳实践
// ============================================

func demonstrateBestPractices() {
	fmt.Println("=== 最佳实践 ===")

	// 1. 预分配容量（已知大小）
	s1 := make([]int, 0, 100)
	_ = s1

	// 2. 使用三索引切片限制容量（避免意外共享）
	s2 := []int{1, 2, 3, 4, 5}
	s3 := s2[0:3:3] // len=3, cap=3
	_ = s3

	// 3. 需要独立副本时使用 copy
	s4 := make([]int, len(s2))
	copy(s4, s2)

	// 4. 检查 nil slice
	var s5 []int
	if s5 == nil {
		fmt.Println("s5 is nil")
	}

	// 5. 使用 range 遍历（安全）
	for i, v := range s2 {
		fmt.Printf("s2[%d] = %d\n", i, v)
	}

	// 6. 避免在循环中 append（预分配）
	// 不好：
	// var result []int
	// for ... { result = append(result, x) }
	//
	// 好：
	// result := make([]int, 0, expectedSize)
	// for ... { result = append(result, x) }

	fmt.Println()
}

// ============================================
// 11. 常见 Slice 操作（类似 Java Stream API）
// ============================================

// Filter 过滤元素
func Filter(s []int, predicate func(int) bool) []int {
	result := make([]int, 0, len(s)) // 预分配容量
	for _, v := range s {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Map 转换元素
func Map(s []int, mapper func(int) int) []int {
	result := make([]int, len(s)) // 预分配确切大小
	for i, v := range s {
		result[i] = mapper(v)
	}
	return result
}

// Reduce 聚合元素
func Reduce(s []int, initial int, reducer func(int, int) int) int {
	result := initial
	for _, v := range s {
		result = reducer(result, v)
	}
	return result
}

// Contains 检查元素是否存在
func Contains(s []int, target int) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

// IndexOf 查找元素位置
func IndexOf(s []int, target int) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1 // 未找到
}

func demonstrateCommonOperations() {
	fmt.Println("=== 常见 Slice 操作 ===")

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("原始数据: %v\n", numbers)

	// Filter：过滤偶数
	evens := Filter(numbers, func(n int) bool { return n%2 == 0 })
	fmt.Printf("偶数: %v\n", evens)

	// Map：每个元素乘以 2
	doubled := Map(numbers, func(n int) int { return n * 2 })
	fmt.Printf("翻倍: %v\n", doubled)

	// Reduce：求和
	sum := Reduce(numbers, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("求和: %d\n", sum)

	// Contains：检查是否包含 5
	hasFive := Contains(numbers, 5)
	fmt.Printf("包含 5: %t\n", hasFive)

	// IndexOf：查找 7 的位置
	index := IndexOf(numbers, 7)
	fmt.Printf("7 的位置: %d\n", index)

	// Java 对比：
	// List<Integer> numbers = Arrays.asList(1, 2, 3, 4, 5);
	// List<Integer> evens = numbers.stream()
	//     .filter(n -> n % 2 == 0)
	//     .collect(Collectors.toList());
	// List<Integer> doubled = numbers.stream()
	//     .map(n -> n * 2)
	//     .collect(Collectors.toList());
	// int sum = numbers.stream()
	//     .reduce(0, Integer::sum);
	// boolean hasfive = numbers.contains(5);
	// int index = numbers.indexOf(7);

	// Go 的差异：
	// - 没有内置的 Stream API
	// - 需要自己实现或使用第三方库
	// - 但实现简单，性能可控
	// - 没有装箱/拆箱开销

	fmt.Println()
}

// ============================================
// 12. Slice 操作模式
// ============================================

// Insert 在指定位置插入元素
func Insert(s []int, index int, value int) []int {
	// 扩展 slice
	s = append(s, 0)
	// 移动元素
	copy(s[index+1:], s[index:])
	// 插入新值
	s[index] = value
	return s
}

// Remove 删除指定位置的元素
func Remove(s []int, index int) []int {
	return append(s[:index], s[index+1:]...)
}

// RemoveByValue 删除第一个匹配的值
func RemoveByValue(s []int, value int) []int {
	for i, v := range s {
		if v == value {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}

// Deduplicate 去重
func Deduplicate(s []int) []int {
	seen := make(map[int]bool)
	result := make([]int, 0, len(s))
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// Reverse 原地反转
func Reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func demonstrateSliceManipulation() {
	fmt.Println("=== Slice 操作模式 ===")

	// Insert：在索引 2 插入 99
	s1 := []int{1, 2, 3, 4, 5}
	s1 = Insert(s1, 2, 99)
	fmt.Printf("插入后: %v\n", s1)

	// Remove：删除索引 2 的元素
	s2 := []int{1, 2, 3, 4, 5}
	s2 = Remove(s2, 2)
	fmt.Printf("删除后: %v\n", s2)

	// RemoveByValue：删除值为 3 的元素
	s3 := []int{1, 2, 3, 4, 5}
	s3 = RemoveByValue(s3, 3)
	fmt.Printf("删除值 3 后: %v\n", s3)

	// Deduplicate：去重
	s4 := []int{1, 2, 2, 3, 3, 3, 4, 5, 5}
	s4 = Deduplicate(s4)
	fmt.Printf("去重后: %v\n", s4)

	// Reverse：反转
	s5 := []int{1, 2, 3, 4, 5}
	Reverse(s5)
	fmt.Printf("反转后: %v\n", s5)

	// Java 对比：
	// List<Integer> list = new ArrayList<>(Arrays.asList(1, 2, 3, 4, 5));
	// list.add(2, 99);           // 插入
	// list.remove(2);            // 删除索引
	// list.remove(Integer.valueOf(3)); // 删除值
	// Set<Integer> set = new LinkedHashSet<>(list); // 去重
	// Collections.reverse(list); // 反转

	// Go 的差异：
	// - 需要手动实现这些操作
	// - 但实现简单，性能可控
	// - 理解底层机制后很容易

	fmt.Println()
}

// ============================================
// 13. 高级 Slice 技巧
// ============================================

// Chunk 将 slice 分成多个块
func Chunk(s []int, chunkSize int) [][]int {
	var chunks [][]int
	for i := 0; i < len(s); i += chunkSize {
		end := i + chunkSize
		if end > len(s) {
			end = len(s)
		}
		chunks = append(chunks, s[i:end])
	}
	return chunks
}

// Equal 比较两个 slice 是否相等
func Equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Create2DSlice 创建二维 slice
func Create2DSlice(rows, cols int) [][]int {
	matrix := make([][]int, rows)
	for i := range matrix {
		matrix[i] = make([]int, cols)
	}
	return matrix
}

// SlicePool 简单的 slice 池
type SlicePool struct {
	pool [][]int
}

func NewSlicePool() *SlicePool {
	return &SlicePool{
		pool: make([][]int, 0, 10),
	}
}

func (p *SlicePool) Get(capacity int) []int {
	if len(p.pool) > 0 {
		// 从池中取出
		s := p.pool[len(p.pool)-1]
		p.pool = p.pool[:len(p.pool)-1]
		return s[:0] // 重置长度但保留容量
	}
	// 创建新的
	return make([]int, 0, capacity)
}

func (p *SlicePool) Put(s []int) {
	if cap(s) > 0 {
		p.pool = append(p.pool, s)
	}
}

func demonstrateAdvancedTechniques() {
	fmt.Println("=== 高级 Slice 技巧 ===")

	// Chunk：分块处理
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	chunks := Chunk(numbers, 3)
	fmt.Printf("分块 (每块 3 个): %v\n", chunks)

	// Equal：比较 slice
	s1 := []int{1, 2, 3}
	s2 := []int{1, 2, 3}
	s3 := []int{1, 2, 4}
	fmt.Printf("%v == %v: %t\n", s1, s2, Equal(s1, s2))
	fmt.Printf("%v == %v: %t\n", s1, s3, Equal(s1, s3))

	// 二维 slice
	matrix := Create2DSlice(3, 4)
	matrix[0][0] = 1
	matrix[1][1] = 2
	matrix[2][2] = 3
	fmt.Printf("3x4 矩阵: %v\n", matrix)

	// Slice 池（性能优化）
	pool := NewSlicePool()
	s := pool.Get(10)
	s = append(s, 1, 2, 3)
	fmt.Printf("从池中获取: %v\n", s)
	pool.Put(s)
	fmt.Println("归还到池中")

	// Java 对比：
	// // 分块
	// Lists.partition(list, 3);
	// 
	// // 比较
	// list1.equals(list2);
	// 
	// // 二维数组
	// int[][] matrix = new int[3][4];
	// 
	// // 对象池
	// ObjectPool<List<Integer>> pool = new GenericObjectPool<>(...);

	// Go 的优势：
	// - 分块简单直接
	// - 二维 slice 灵活（每行可以不同长度）
	// - 池化可以减少 GC 压力

	fmt.Println()
}

// ============================================
// 14. 实战场景
// ============================================

// Join 连接字符串 slice（类似 String.join）
func JoinInts(s []int, sep string) string {
	if len(s) == 0 {
		return ""
	}
	result := fmt.Sprintf("%d", s[0])
	for i := 1; i < len(s); i++ {
		result += sep + fmt.Sprintf("%d", s[i])
	}
	return result
}

// Queue 使用 slice 实现队列
type Queue struct {
	items []int
}

func NewQueue() *Queue {
	return &Queue{
		items: make([]int, 0),
	}
}

func (q *Queue) Enqueue(item int) {
	q.items = append(q.items, item)
}

func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

// RingBuffer 环形缓冲区
type RingBuffer struct {
	data  []int
	head  int
	tail  int
	size  int
	count int
}

func NewRingBuffer(size int) *RingBuffer {
	return &RingBuffer{
		data: make([]int, size),
		size: size,
	}
}

func (rb *RingBuffer) Push(value int) bool {
	if rb.count == rb.size {
		return false // 满了
	}
	rb.data[rb.tail] = value
	rb.tail = (rb.tail + 1) % rb.size
	rb.count++
	return true
}

func (rb *RingBuffer) Pop() (int, bool) {
	if rb.count == 0 {
		return 0, false // 空了
	}
	value := rb.data[rb.head]
	rb.head = (rb.head + 1) % rb.size
	rb.count--
	return value, true
}

// SlidingWindow 滑动窗口
func SlidingWindowSum(s []int, windowSize int) []int {
	if len(s) < windowSize {
		return nil
	}
	
	result := make([]int, 0, len(s)-windowSize+1)
	
	// 计算第一个窗口的和
	sum := 0
	for i := 0; i < windowSize; i++ {
		sum += s[i]
	}
	result = append(result, sum)
	
	// 滑动窗口
	for i := windowSize; i < len(s); i++ {
		sum = sum - s[i-windowSize] + s[i]
		result = append(result, sum)
	}
	
	return result
}

func demonstrateRealWorldScenarios() {
	fmt.Println("=== 实战场景 ===")

	// 1. 连接字符串（类似 CSV）
	numbers := []int{1, 2, 3, 4, 5}
	csv := JoinInts(numbers, ",")
	fmt.Printf("CSV 格式: %s\n", csv)

	// 2. 队列实现
	queue := NewQueue()
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)
	fmt.Print("队列出队: ")
	for !queue.IsEmpty() {
		item, _ := queue.Dequeue()
		fmt.Printf("%d ", item)
	}
	fmt.Println()

	// 3. 环形缓冲区
	ring := NewRingBuffer(3)
	ring.Push(1)
	ring.Push(2)
	ring.Push(3)
	fmt.Print("环形缓冲区: ")
	for i := 0; i < 3; i++ {
		val, _ := ring.Pop()
		fmt.Printf("%d ", val)
	}
	fmt.Println()

	// 4. 滑动窗口
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	windowSums := SlidingWindowSum(data, 3)
	fmt.Printf("滑动窗口和 (窗口大小=3): %v\n", windowSums)

	// Java 对比：
	// // 连接
	// String.join(",", list.stream().map(String::valueOf).collect(Collectors.toList()));
	// 
	// // 队列
	// Queue<Integer> queue = new LinkedList<>();
	// queue.offer(1);
	// queue.poll();
	// 
	// // 环形缓冲区
	// CircularFifoQueue<Integer> ring = new CircularFifoQueue<>(3);
	// 
	// // 滑动窗口
	// // 需要手动实现或使用第三方库

	// Go 的优势：
	// - Slice 足够灵活，可以实现各种数据结构
	// - 性能可控，没有隐藏的开销
	// - 代码简洁明了

	fmt.Println()
}

func main() {
	demonstrateSliceStructure()
	demonstrateSliceCreation()
	demonstrateSlicing()
	demonstrateSharedArray()
	demonstrateAppend()
	demonstrateAppendTrap()
	demonstrateCopy()
	demonstrateSliceAsParameter()
	demonstratePreallocation()
	demonstrateBestPractices()
	
	// 新增的示例
	demonstrateCommonOperations()
	demonstrateSliceManipulation()
	demonstrateAdvancedTechniques()
	demonstrateRealWorldScenarios()
}

/*
===========================================
核心要点总结
===========================================

1. Slice 结构：
   - ptr：指向底层数组
   - len：当前长度
   - cap：容量

2. Slice vs ArrayList：
   Go Slice:
   ✓ 显式 len 和 cap
   ✓ 性能可控
   ✓ 轻量（24 字节）
   ✗ 需要理解内部机制
   ✗ 容易出错（共享数组）

   Java ArrayList:
   ✓ 简单易用
   ✓ 自动扩容
   ✗ 容量不透明
   ✗ 性能不可控

3. 创建方式：
   - 字面量：[]int{1, 2, 3}
   - make：make([]int, len, cap)
   - nil slice：var s []int
   - 切片：s[low:high:max]

4. 共享底层数组：
   - 切片操作：共享
   - Append：可能共享（不扩容时）
   - Copy：不共享

5. Append 扩容：
   - cap < 1024：翻倍
   - cap >= 1024：增长 25%

6. 性能优化：
   - 预分配容量
   - 避免频繁扩容
   - 使用 copy 避免意外共享

7. 常见陷阱：
   - 切片共享底层数组
   - Append 可能覆盖原数组
   - 循环中的闭包

8. 常见操作（类似 Java Stream）：
   - Filter：过滤元素
   - Map：转换元素
   - Reduce：聚合元素
   - Contains：检查存在
   - IndexOf：查找位置

9. 操作模式：
   - Insert：在指定位置插入
   - Remove：删除指定位置
   - RemoveByValue：删除指定值
   - Deduplicate：去重
   - Reverse：反转

10. 高级技巧：
    - Chunk：分块处理
    - Equal：比较 slice
    - 二维 slice：灵活的矩阵
    - Slice 池：性能优化

11. 实战场景：
    - CSV 处理：连接和分割
    - Queue：FIFO 队列
    - Ring Buffer：环形缓冲区
    - Sliding Window：滑动窗口

===========================================
练习题
===========================================

基础练习：

1. 实现一个函数 RemoveDuplicates(s []int) []int，
   去除 slice 中的重复元素（已在示例中实现，尝试优化）

2. 实现一个函数 Reverse(s []int)，
   原地反转 slice（不分配新内存）（已在示例中实现）

3. 实现一个 Stack 使用 slice，
   支持 Push, Pop, Peek 操作

4. 分析以下代码的输出：
   s := []int{1, 2, 3, 4, 5}
   s1 := s[0:2]
   s2 := s[1:3]
   s1 = append(s1, 999)
   fmt.Println(s, s1, s2)

5. 使用 benchmark 测试预分配 vs 不预分配的性能差异

进阶练习：

6. 实现泛型版本的 Filter, Map, Reduce（使用 Go 1.18+ 泛型）

7. 实现一个 LRU Cache，使用 slice + map

8. 实现一个优先队列（Priority Queue），使用 slice 实现堆

9. 实现 FlatMap 函数：
   func FlatMap(s [][]int) []int
   将二维 slice 展平为一维

10. 实现 Zip 函数：
    func Zip(a, b []int) [][2]int
    将两个 slice 组合成键值对

11. 实现一个循环队列（Circular Queue），
    对比 RingBuffer 的实现差异

12. 实现滑动窗口最大值：
    给定数组和窗口大小，返回每个窗口的最大值

实战练习：

13. 实现一个简单的 CSV 解析器，
    将 CSV 字符串解析为 [][]string

14. 实现一个批处理器：
    将大量数据分批处理，每批最多 N 个元素

15. 实现一个去重并保持顺序的函数（不使用 map）

16. 对比实现：
    - Java: ArrayList + Stream API
    - Go: Slice + 自定义函数
    体会性能和代码风格的差异

===========================================
常见陷阱详解
===========================================

1. 切片陷阱：
   s1 := []int{1, 2, 3, 4, 5}
   s2 := s1[0:3]
   s2[0] = 999
   // s1[0] 也变成 999！

2. Append 陷阱：
   s1 := []int{1, 2, 3, 4, 5}
   s2 := s1[0:3]
   s2 = append(s2, 999)
   // s1[3] 变成 999！

3. 循环陷阱：
   var funcs []func()
   for _, v := range []int{1, 2, 3} {
       funcs = append(funcs, func() {
           fmt.Println(v) // 错误！都打印 3
       })
   }

4. nil slice 陷阱：
   var s []int // nil
   s[0] = 1    // 💥 panic: index out of range

===========================================
延伸阅读
===========================================

- Go Slices: usage and internals
  https://go.dev/blog/slices-intro

- Go Blog: Arrays, slices (and strings)
  https://go.dev/blog/slices

- Effective Go: Slices
  https://go.dev/doc/effective_go#slices

*/
