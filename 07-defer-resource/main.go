package main

import (
	"fmt"
	"os"
	"time"
)

/*
===========================================
Demo 07: defer 与资源管理
===========================================

Java 思维：
- try-finally 确保资源释放
- try-with-resources（Java 7+）自动关闭
- 需要实现 AutoCloseable 接口

Go 思维：
- defer 延迟执行
- LIFO（后进先出）顺序
- 简洁优雅的资源管理

核心哲学：
"defer 让资源管理变得简单和可靠"
"在获取资源的地方立即 defer 释放"
*/

// ============================================
// 1. defer 基础
// ============================================

func demonstrateDeferBasics() {
	fmt.Println("=== defer 基础 ===")

	defer fmt.Println("1. 这是第一个 defer")
	defer fmt.Println("2. 这是第二个 defer")
	defer fmt.Println("3. 这是第三个 defer")

	fmt.Println("正常代码执行")

	// 输出顺序：
	// 正常代码执行
	// 3. 这是第三个 defer
	// 2. 这是第二个 defer
	// 1. 这是第一个 defer

	// defer 的特点：
	// 1. 延迟到函数返回前执行
	// 2. LIFO 顺序（栈）
	// 3. 即使 panic 也会执行

	// Java 对比：
	// try {
	//     // 正常代码
	// } finally {
	//     // 清理代码
	// }

	fmt.Println()
}

// ============================================
// 2. defer 用于资源管理
// ============================================

func demonstrateDeferResource() {
	fmt.Println("=== defer 资源管理 ===")

	// 模拟打开文件
	file, err := openFile("test.txt")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer file.Close() // 立即 defer，确保关闭

	// 使用文件
	fmt.Println("使用文件...")

	// 函数返回时自动调用 file.Close()

	// Java 对比：
	// try (FileReader file = new FileReader("test.txt")) {
	//     // 使用文件
	// } // 自动关闭

	// Go 的优势：
	// 1. 不需要特殊语法（try-with-resources）
	// 2. 不需要实现接口（AutoCloseable）
	// 3. 更灵活（可以 defer 任何函数）

	fmt.Println()
}

// File 模拟文件对象
type File struct {
	name string
}

func openFile(name string) (*File, error) {
	fmt.Printf("打开文件: %s\n", name)
	return &File{name: name}, nil
}

func (f *File) Close() error {
	fmt.Printf("关闭文件: %s\n", f.name)
	return nil
}

// ============================================
// 3. defer 的执行时机
// ============================================

func demonstrateDeferTiming() int {
	fmt.Println("=== defer 执行时机 ===")

	x := 10

	defer func() {
		fmt.Printf("defer 中的 x: %d\n", x) // x = 20
	}()

	x = 20
	fmt.Printf("返回前的 x: %d\n", x)

	return x

	// 执行顺序：
	// 1. 返回前的 x: 20
	// 2. defer 中的 x: 20
	// 3. 函数返回

	// defer 在 return 之后、函数真正返回之前执行
}

// ============================================
// 4. defer 与返回值（陷阱！）
// ============================================

func deferWithNamedReturn() (result int) {
	defer func() {
		result++ // 修改返回值！
	}()
	return 10 // result = 10, 然后 defer 执行, result = 11
}

func deferWithAnonymousReturn() int {
	result := 10
	defer func() {
		result++ // 修改局部变量，不影响返回值
	}()
	return result // 返回 10（result 的副本）
}

func demonstrateDeferReturn() {
	fmt.Println("=== defer 与返回值 ===")

	r1 := deferWithNamedReturn()
	fmt.Printf("命名返回值: %d (被 defer 修改了)\n", r1)

	r2 := deferWithAnonymousReturn()
	fmt.Printf("匿名返回值: %d (未被 defer 修改)\n", r2)

	// 原因：
	// - 命名返回值：defer 可以访问和修改
	// - 匿名返回值：return 时已经复制，defer 修改不影响

	// 这是 Go 的一个陷阱，需要注意！

	fmt.Println()
}

// ============================================
// 5. defer 与 panic/recover
// ============================================

func demonstrateDeferPanic() {
	fmt.Println("=== defer 与 panic ===")

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("捕获 panic: %v\n", r)
		}
	}()

	fmt.Println("正常代码")
	panic("出错了！")
	fmt.Println("这行不会执行")

	// defer + recover 类似 Java 的 try-catch
	// 但 Go 的 panic 应该用于真正的"不可恢复"错误
	// 普通错误应该返回 error

	// Java 对比：
	// try {
	//     throw new RuntimeException("出错了！");
	// } catch (Exception e) {
	//     System.out.println("捕获异常: " + e.getMessage());
	// }
}

// ============================================
// 6. defer 实战：数据库事务
// ============================================

type DB struct {
	name string
}

func (db *DB) Begin() *Tx {
	fmt.Println("开始事务")
	return &Tx{db: db}
}

type Tx struct {
	db     *DB
	closed bool
}

func (tx *Tx) Commit() error {
	if tx.closed {
		return fmt.Errorf("transaction already closed")
	}
	fmt.Println("提交事务")
	tx.closed = true
	return nil
}

func (tx *Tx) Rollback() error {
	if tx.closed {
		return nil // 已关闭，忽略
	}
	fmt.Println("回滚事务")
	tx.closed = true
	return nil
}

func demonstrateDeferTransaction() {
	fmt.Println("=== defer 管理事务 ===")

	db := &DB{name: "mydb"}

	// 成功场景
	fmt.Println("\n场景 1: 成功提交")
	executeTransaction(db, false)

	// 失败场景
	fmt.Println("\n场景 2: 失败回滚")
	executeTransaction(db, true)

	// Java 对比：
	// try {
	//     tx.begin();
	//     // 业务逻辑
	//     tx.commit();
	// } catch (Exception e) {
	//     tx.rollback();
	//     throw e;
	// }

	// Go 的优势：
	// - defer 确保回滚一定执行
	// - 代码更简洁
	// - 不会忘记回滚

	fmt.Println()
}

func executeTransaction(db *DB, shouldFail bool) error {
	tx := db.Begin()

	// 关键：立即 defer 回滚
	// 如果成功提交，Rollback 会被忽略（已关闭）
	defer tx.Rollback()

	// 业务逻辑
	if shouldFail {
		return fmt.Errorf("业务逻辑失败")
	}

	// 提交事务
	return tx.Commit()
}

// ============================================
// 7. defer 实战：互斥锁
// ============================================

type Counter struct {
	value int
	// mu sync.Mutex // 实际应该用 Mutex
}

func (c *Counter) Increment() {
	// c.mu.Lock()
	// defer c.mu.Unlock() // 确保解锁

	fmt.Println("Lock acquired")
	defer fmt.Println("Lock released")

	c.value++

	// 即使中间有 return 或 panic，也会解锁
}

func demonstrateDeferMutex() {
	fmt.Println("=== defer 管理锁 ===")

	counter := &Counter{}
	counter.Increment()

	// Java 对比：
	// lock.lock();
	// try {
	//     // 临界区
	// } finally {
	//     lock.unlock();
	// }

	// Go 的优势：
	// - defer 确保解锁
	// - 代码更简洁
	// - 不会忘记解锁（死锁）

	fmt.Println()
}

// ============================================
// 8. defer 的性能考虑
// ============================================

func demonstrateDeferPerformance() {
	fmt.Println("=== defer 性能 ===")

	// defer 有小的性能开销（纳秒级）
	// 但换来的是代码简洁和正确性

	start := time.Now()
	for i := 0; i < 1000000; i++ {
		func() {
			defer func() {}()
		}()
	}
	elapsed := time.Since(start)
	fmt.Printf("100 万次 defer: %v\n", elapsed)

	// 性能建议：
	// - 不要在热点路径中过度使用 defer
	// - 大多数情况下，defer 的开销可以忽略
	// - 优先考虑代码正确性，而不是微优化

	fmt.Println()
}

// ============================================
// 9. defer 的最佳实践
// ============================================

func demonstrateDeferBestPractices() {
	fmt.Println("=== defer 最佳实践 ===")

	// 1. 在获取资源后立即 defer 释放
	file, err := openFile("example.txt")
	if err != nil {
		return
	}
	defer file.Close() // 紧跟在获取资源后

	// 2. defer 函数参数立即求值
	x := 10
	defer fmt.Println(x) // 立即求值，打印 10
	x = 20

	// 3. defer 闭包延迟求值
	y := 10
	defer func() {
		fmt.Println(y) // 延迟求值，打印 20
	}()
	y = 20

	// 4. 避免在循环中 defer（会累积）
	// 不好：
	// for i := 0; i < 1000; i++ {
	//     f, _ := openFile(...)
	//     defer f.Close() // 累积 1000 个 defer！
	// }
	//
	// 好：
	// for i := 0; i < 1000; i++ {
	//     func() {
	//         f, _ := openFile(...)
	//         defer f.Close() // 每次迭代都释放
	//     }()
	// }

	// 5. 使用 defer 确保清理代码一定执行
	// 即使有 panic 或多个 return 路径

	fmt.Println()
}

// ============================================
// 10. defer 实战：计时器
// ============================================

func timeTrack(name string) func() {
	start := time.Now()
	return func() {
		elapsed := time.Since(start)
		fmt.Printf("%s took %v\n", name, elapsed)
	}
}

func slowOperation() {
	defer timeTrack("slowOperation")() // 注意：双括号！

	fmt.Println("执行慢操作...")
	time.Sleep(100 * time.Millisecond)
}

func demonstrateDeferTimer() {
	fmt.Println("=== defer 计时器 ===")

	slowOperation()

	// 这是一个优雅的计时模式：
	// 1. timeTrack 返回一个清理函数
	// 2. defer 调用清理函数
	// 3. 清理函数计算耗时

	fmt.Println()
}

func main() {
	demonstrateDeferBasics()
	demonstrateDeferResource()
	result := demonstrateDeferTiming()
	fmt.Printf("函数返回值: %d\n\n", result)
	demonstrateDeferReturn()
	demonstrateDeferPanic()
	fmt.Println()
	demonstrateDeferTransaction()
	demonstrateDeferMutex()
	demonstrateDeferPerformance()
	demonstrateDeferBestPractices()
	demonstrateDeferTimer()
}

/*
===========================================
核心要点总结
===========================================

1. defer 基础：
   - 延迟到函数返回前执行
   - LIFO 顺序（栈）
   - 即使 panic 也会执行

2. defer vs finally：
   Go defer:
   ✓ 语法简洁
   ✓ 可以 defer 任何函数
   ✓ 多个 defer 自动管理
   ✗ 有小的性能开销

   Java finally:
   ✓ 无性能开销
   ✗ 语法啰嗦
   ✗ 嵌套 try 复杂

3. 执行时机：
   - return 之后
   - 函数真正返回之前
   - 可以修改命名返回值

4. 常见用途：
   - 关闭文件
   - 释放锁
   - 回滚事务
   - 计时统计
   - 恢复 panic

5. 最佳实践：
   - 在获取资源后立即 defer
   - 避免在循环中 defer
   - 注意参数求值时机
   - 优先考虑正确性

6. 陷阱：
   - defer 参数立即求值
   - 闭包延迟求值
   - 循环中累积 defer
   - 修改返回值

===========================================
练习题
===========================================

1. 实现一个 Mutex 包装器，使用 defer 确保解锁：
   type SafeMutex struct {
       mu sync.Mutex
   }
   func (s *SafeMutex) Lock() func() {
       s.mu.Lock()
       return s.mu.Unlock
   }
   使用：defer m.Lock()()

2. 实现一个性能分析器，使用 defer 记录函数耗时和内存使用

3. 实现一个资源池，使用 defer 确保资源归还

4. 对比实现：
   - Java: try-with-resources
   - Go: defer
   体会资源管理的差异

5. 分析以下代码的输出：
   func test() (x int) {
       defer func() { x++ }()
       x = 1
       return x
   }

===========================================
常见陷阱详解
===========================================

1. 参数求值陷阱：
   x := 10
   defer fmt.Println(x) // 立即求值，打印 10
   x = 20

2. 闭包陷阱：
   x := 10
   defer func() { fmt.Println(x) }() // 延迟求值，打印 20
   x = 20

3. 循环陷阱：
   for i := 0; i < 5; i++ {
       defer fmt.Println(i) // 打印 4 3 2 1 0
   }

4. 返回值陷阱：
   func test() (x int) {
       defer func() { x = 2 }()
       return 1 // 返回 2！
   }

5. 循环资源陷阱：
   for _, file := range files {
       f, _ := os.Open(file)
       defer f.Close() // 累积！文件不会立即关闭
   }

===========================================
延伸阅读
===========================================

- Effective Go: Defer
  https://go.dev/doc/effective_go#defer

- Go Blog: Defer, Panic, and Recover
  https://go.dev/blog/defer-panic-and-recover

- Defer performance
  https://github.com/golang/go/issues/14939

*/
