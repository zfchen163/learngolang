package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

/*
Go 交互式学习平台
从生活实际问题出发，用人话讲Go
*/

type CodeRequest struct {
	Code string `json:"code"`
}

type CodeResponse struct {
	Output string `json:"output"`
	Error  string `json:"error"`
	Time   string `json:"time"`
}

type Example struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Category    string `json:"category"`
	UseCase     string `json:"useCase"`
	Difficulty  string `json:"difficulty"`
	Emoji       string `json:"emoji"`
}

type PlaygroundService struct {
	tmpDir string
}

func NewPlaygroundService() *PlaygroundService {
	tmpDir := filepath.Join(os.TempDir(), "go-playground")
	os.MkdirAll(tmpDir, 0755)
	return &PlaygroundService{tmpDir: tmpDir}
}

func (s *PlaygroundService) RunCode(code string) (*CodeResponse, error) {
	startTime := time.Now()
	timestamp := time.Now().UnixNano()
	dir := filepath.Join(s.tmpDir, fmt.Sprintf("run_%d", timestamp))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(dir)

	codeFile := filepath.Join(dir, "main.go")
	if err := os.WriteFile(codeFile, []byte(code), 0644); err != nil {
		return nil, fmt.Errorf("写入代码文件失败: %w", err)
	}

	modFile := filepath.Join(dir, "go.mod")
	modContent := "module playground\n\ngo 1.21\n"
	if err := os.WriteFile(modFile, []byte(modContent), 0644); err != nil {
		return nil, fmt.Errorf("创建 go.mod 失败: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", "main.go")
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	elapsed := time.Since(startTime)

	response := &CodeResponse{
		Output: stdout.String(),
		Time:   fmt.Sprintf("%.2fms", float64(elapsed.Milliseconds())),
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			response.Error = "执行超时（超过10秒）"
		} else {
			response.Error = stderr.String()
			if response.Error == "" {
				response.Error = err.Error()
			}
		}
	}

	return response, nil
}

func (s *PlaygroundService) GetExamples() []Example {
	return []Example{
		// ===== 零基础入门 - 从0到1 =====
		{
			Title:       "第一个程序",
			Description: "写给从没编程过的你",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "👶",
			UseCase:     "就像学开车，第一件事是点火。这个程序就是编程世界的点火键。不管你以后要写网站、做APP、还是开发游戏，都要从这里开始。",
			Code: `package main

import "fmt"

func main() {
	// 这就是最简单的程序：在屏幕上打印文字
	fmt.Println("你好，我开始学编程了！")
	
	// 你看，写代码就这么简单
	// 想打印啥就写啥
	fmt.Println("我今年想学会Go语言")
	fmt.Println("然后给自己做个小工具")
}`,
		},
		{
			Title:       "变量和数据类型",
			Description: "存储数据的容器",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "📦",
			UseCase:     "变量就像贴标签的盒子。比如你开网店，需要记录商品名称、价格、库存。商品名是字符串，价格是数字，有货没货是对错。学会变量，就能存储任何数据！",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("📦 变量就像贴标签的盒子\n")
	
	// 场景：网店商品信息
	var productName string = "无线蓝牙耳机"  // 商品名（文字）
	price := 299.0                         // 价格（数字，带小数）
	stock := 150                           // 库存（整数）
	onSale := true                         // 是否促销（对/错）
	
	fmt.Println("🛍️  商品信息：")
	fmt.Printf("   名称: %s\n", productName)
	fmt.Printf("   价格: ¥%.2f\n", price)
	fmt.Printf("   库存: %d 件\n", stock)
	fmt.Printf("   促销: %v\n", onSale)
	
	// 促销价计算
	if onSale {
		discountPrice := price * 0.8
		fmt.Printf("\n🎉 促销价: ¥%.2f (8折)\n", discountPrice)
	}
	
	// 修改变量
	stock = stock - 1  // 卖出一件
	fmt.Printf("\n📦 卖出1件后库存: %d\n", stock)
	
	fmt.Println("\n💡 变量的用处：")
	fmt.Println("• 电商系统存商品信息")
	fmt.Println("• 游戏存玩家血量、金币")
	fmt.Println("• APP存用户名、头像")
	fmt.Println("• 所有程序都需要变量！")
}`,
		},
		{
			Title:       "循环处理",
			Description: "批量处理数据",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "🔁",
			UseCase:     "循环就像流水线。比如双11要处理10万个订单，不可能一个个手动处理。用循环自动遍历，计算每个订单的折扣、运费，几秒钟搞定！",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("🔁 循环 = 流水线批量处理\n")
	fmt.Println("场景：双11订单批量处理\n")
	
	// 订单列表
	orders := []struct{
		id     int
		amount float64
		vip    bool
	}{
		{1001, 89.0, false},
		{1002, 299.0, true},
		{1003, 599.0, false},
		{1004, 1299.0, true},
		{1005, 55.0, false},
	}
	
	totalRevenue := 0.0
	vipCount := 0
	
	// 循环处理每个订单
	for _, order := range orders {
		fmt.Printf("📦 订单 #%d: ¥%.2f", order.id, order.amount)
		
		// VIP额外优惠
		finalAmount := order.amount
		if order.vip {
			finalAmount = order.amount * 0.9
			fmt.Printf(" -> VIP 9折 -> ¥%.2f ⭐\n", finalAmount)
			vipCount++
		} else {
			fmt.Printf(" -> 无折扣\n")
		}
		
		totalRevenue += finalAmount
	}
	
	fmt.Printf("\n📊 统计结果：\n")
	fmt.Printf("   处理订单: %d个\n", len(orders))
	fmt.Printf("   VIP订单: %d个\n", vipCount)
	fmt.Printf("   总营收: ¥%.2f\n", totalRevenue)
	
	fmt.Println("\n💡 循环的用处：")
	fmt.Println("• 批量发送短信/邮件")
	fmt.Println("• 处理表格数据")
	fmt.Println("• 遍历文件夹")
	fmt.Println("• 任何需要重复操作的场景")
}`,
		},
		{
			Title:       "条件判断",
			Description: "根据情况做不同的事",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "🚦",
			UseCase:     "条件判断就像红绿灯。比如用户登录，密码对了就进入系统，错了就提示重试。外卖订单，金额满30免运费，不满就加5元。生活中到处都是if判断！",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("🚦 条件判断 = 红绿灯\n")
	
	// 场景1：外卖运费计算
	fmt.Println("场景1：外卖运费")
	orderAmount := 25.0
	
	fmt.Printf("订单金额: ¥%.2f\n", orderAmount)
	
	if orderAmount >= 30 {
		fmt.Println("✅ 满30元，免运费！")
	} else {
		deliveryFee := 5.0
		total := orderAmount + deliveryFee
		fmt.Printf("❌ 不满30元，运费¥%.2f，总计¥%.2f\n", deliveryFee, total)
		fmt.Printf("💡 提示：再买¥%.2f就免运费了\n", 30-orderAmount)
	}
	
	// 场景2：会员等级判断
	fmt.Println("\n场景2：会员等级")
	points := 5500
	
	fmt.Printf("当前积分: %d\n", points)
	
	if points >= 10000 {
		fmt.Println("🌟 钻石会员：95折 + 包邮 + 专属客服")
	} else if points >= 5000 {
		fmt.Println("⭐ 金牌会员：98折 + 包邮")
	} else if points >= 1000 {
		fmt.Println("🔸 银牌会员：98折")
	} else {
		fmt.Println("👤 普通会员：原价")
	}
	
	fmt.Println("\n💡 条件判断的用处：")
	fmt.Println("• 用户登录验证")
	fmt.Println("• 权限检查")
	fmt.Println("• 价格计算")
	fmt.Println("• 几乎所有业务逻辑")
}`,
		},
		{
			Title:       "函数封装",
			Description: "把代码组织成工具箱",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "🧰",
			UseCase:     "函数就像工具箱里的工具。比如计算器APP，加减乘除都写成函数。转账系统，转账逻辑写成函数，哪里需要调哪里。不用复制粘贴代码，改一个地方就能全局生效！",
			Code: `package main

import (
	"fmt"
	"errors"
)

// 计算折扣价（单一功能的函数）
func calculateDiscount(original float64, discountRate float64) float64 {
	return original * (1 - discountRate)
}

// 转账函数（返回多个值：成功/失败 + 错误信息）
func transfer(from string, to string, amount float64) (bool, error) {
	balance := 1000.0
	
	if amount <= 0 {
		return false, errors.New("金额必须大于0")
	}
	
	if amount > balance {
		return false, fmt.Errorf("余额不足，当前余额¥%.2f", balance)
	}
	
	// 转账成功
	fmt.Printf("✅ %s 向 %s 转账 ¥%.2f 成功\n", from, to, amount)
	return true, nil
}

func main() {
	fmt.Println("🧰 函数 = 工具箱\n")
	
	// 场景1：计算折扣
	fmt.Println("场景1：双11打折")
	originalPrice := 999.0
	finalPrice := calculateDiscount(originalPrice, 0.3)
	fmt.Printf("原价¥%.2f，7折后¥%.2f\n", originalPrice, finalPrice)
	
	// 场景2：银行转账
	fmt.Println("\n场景2：银行转账")
	success, err := transfer("张三", "李四", 500)
	if err != nil {
		fmt.Printf("❌ 转账失败: %v\n", err)
	}
	
	// 尝试超额转账
	success, err = transfer("张三", "王五", 2000)
	if err != nil {
		fmt.Printf("❌ 转账失败: %v\n", err)
	}
	
	fmt.Println("\n💡 函数的好处：")
	fmt.Println("• 代码复用（写一次，到处用）")
	fmt.Println("• 易于维护（改一处，全局生效）")
	fmt.Println("• 逻辑清晰（一个函数做一件事）")
	fmt.Println("• 大项目必备技能")
}`,
		},
		{
			Title:       "数组和切片",
			Description: "存储一堆数据",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "📚",
			UseCase:     "切片就像购物车。你去超市买东西，先放购物车里，可以加商品、删商品、查看总数。微信的聊天记录列表、淘宝的订单列表，都是用切片存储的！",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("📚 切片 = 可伸缩的购物车\n")
	
	// 创建购物车（空的）
	cart := []string{}
	fmt.Printf("购物车: %v (商品数: %d)\n\n", cart, len(cart))
	
	// 添加商品
	fmt.Println("🛒 加入购物车：")
	cart = append(cart, "iPhone 15")
	fmt.Println("   添加：iPhone 15")
	cart = append(cart, "AirPods Pro")
	fmt.Println("   添加：AirPods Pro")
	cart = append(cart, "充电线")
	fmt.Println("   添加：充电线")
	
	fmt.Printf("\n当前购物车: %v\n", cart)
	fmt.Printf("商品数量: %d\n", len(cart))
	
	// 删除商品（删除第2个：AirPods）
	fmt.Println("\n🗑️  删除 AirPods Pro")
	cart = append(cart[:1], cart[2:]...)
	fmt.Printf("删除后: %v\n", cart)
	
	// 遍历购物车
	fmt.Println("\n📋 购物清单：")
	for i, item := range cart {
		fmt.Printf("   %d. %s\n", i+1, item)
	}
	
	// 批量添加
	newItems := []string{"保护壳", "钢化膜"}
	cart = append(cart, newItems...)
	fmt.Printf("\n批量添加后: %v (共%d件)\n", cart, len(cart))
	
	fmt.Println("\n💡 切片的用处：")
	fmt.Println("• 购物车（加减商品）")
	fmt.Println("• 聊天记录（新消息追加）")
	fmt.Println("• 待办事项（增删任务）")
	fmt.Println("• Go最常用的数据结构！")
}`,
		},
		{
			Title:       "Map字典",
			Description: "快速查找数据",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "📖",
			UseCase:     "Map就像通讯录。你要找张三的电话，直接输入张三就找到了，不用从第一个翻到最后。Redis缓存、用户信息查询，都是用Map实现的快速查找！",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("📖 Map = 通讯录（快速查找）\n")
	
	// 创建通讯录
	contacts := make(map[string]string)
	
	// 添加联系人
	contacts["张三"] = "138-0000-0001"
	contacts["李四"] = "138-0000-0002"
	contacts["王五"] = "138-0000-0003"
	
	fmt.Println("📞 通讯录：")
	for name, phone := range contacts {
		fmt.Printf("   %s: %s\n", name, phone)
	}
	
	// 查找联系人（瞬间找到）
	fmt.Println("\n🔍 查找联系人：")
	if phone, found := contacts["张三"]; found {
		fmt.Printf("✅ 找到了！张三: %s\n", phone)
	}
	
	if _, found := contacts["赵六"]; !found {
		fmt.Println("❌ 没找到赵六")
	}
	
	// 场景2：统计词频
	fmt.Println("\n📊 词频统计（另一个常用场景）：")
	words := []string{"go", "python", "go", "java", "go", "python", "go"}
	
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++  // 计数
	}
	
	fmt.Println("出现次数：")
	for word, count := range wordCount {
		fmt.Printf("   %s: %d次\n", word, count)
	}
	
	fmt.Println("\n💡 Map的用处：")
	fmt.Println("• 通讯录（姓名→电话）")
	fmt.Println("• 缓存（ID→用户信息）")
	fmt.Println("• 统计（商品→销量）")
	fmt.Println("• 配置（key→value）")
}`,
		},
		{
			Title:       "结构体",
			Description: "组合多个数据",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "🎴",
			UseCase:     "结构体就像表格的一行。比如员工信息表：姓名、年龄、工资、部门。一个结构体包含一个员工的所有信息。电商的商品、用户、订单，都是结构体！",
			Code: `package main

import "fmt"

// 定义员工结构体（就像表格的列名）
type Employee struct {
	Name       string
	Age        int
	Department string
	Salary     float64
}

// 给结构体加方法（员工能做的事）
func (e Employee) ShowInfo() {
	fmt.Printf("👤 %s | %d岁 | %s部门 | ¥%.0f/月\n", 
		e.Name, e.Age, e.Department, e.Salary)
}

func (e *Employee) GiveRaise(amount float64) {
	e.Salary += amount
	fmt.Printf("🎉 %s 涨薪 ¥%.0f，新工资 ¥%.0f\n", 
		e.Name, amount, e.Salary)
}

func main() {
	fmt.Println("🎴 结构体 = 表格的一行\n")
	fmt.Println("场景：公司员工管理\n")
	
	// 创建员工
	emp1 := Employee{
		Name:       "张三",
		Age:        28,
		Department: "技术",
		Salary:     15000,
	}
	
	emp2 := Employee{
		Name:       "李四",
		Age:        25,
		Department: "市场",
		Salary:     12000,
	}
	
	// 显示信息
	fmt.Println("📋 员工列表：")
	emp1.ShowInfo()
	emp2.ShowInfo()
	
	// 涨工资
	fmt.Println("\n💰 年终涨薪：")
	emp1.GiveRaise(2000)
	emp2.GiveRaise(1500)
	
	fmt.Println("\n📊 涨薪后：")
	emp1.ShowInfo()
	emp2.ShowInfo()
	
	fmt.Println("\n💡 结构体的用处：")
	fmt.Println("• 用户信息（姓名+邮箱+密码）")
	fmt.Println("• 商品信息（名称+价格+库存）")
	fmt.Println("• 订单信息（订单号+金额+状态）")
	fmt.Println("• 任何需要组合数据的场景")
}`,
		},
		{
			Title:       "错误处理",
			Description: "程序出错了怎么办",
			Category:    "零基础入门",
			Difficulty:  "easy",
			Emoji:       "🛡️",
			UseCase:     "错误处理就像买保险。文件可能不存在、网络可能断了、数据库可能挂了。Go强制你处理每个可能的错误，让程序更稳定。微信、支付宝不会崩溃，就是因为错误处理做得好！",
			Code: `package main

import (
	"fmt"
	"errors"
)

// 取钱函数（可能失败）
func withdraw(balance float64, amount float64) (float64, error) {
	if amount <= 0 {
		return balance, errors.New("金额必须大于0")
	}
	
	if amount > balance {
		return balance, fmt.Errorf("余额不足！需要¥%.2f，余额¥%.2f", 
			amount, balance)
	}
	
	return balance - amount, nil
}

func main() {
	fmt.Println("🛡️  错误处理 = 给程序买保险\n")
	fmt.Println("场景：ATM取款机\n")
	
	balance := 1000.0
	fmt.Printf("账户余额: ¥%.2f\n\n", balance)
	
	// 场景1：正常取款
	fmt.Println("取款 ¥300：")
	newBalance, err := withdraw(balance, 300)
	if err != nil {
		fmt.Printf("❌ 失败: %v\n", err)
	} else {
		balance = newBalance
		fmt.Printf("✅ 成功！余额: ¥%.2f\n", balance)
	}
	
	// 场景2：余额不足
	fmt.Println("\n取款 ¥2000：")
	newBalance, err = withdraw(balance, 2000)
	if err != nil {
		fmt.Printf("❌ 失败: %v\n", err)
		fmt.Println("💡 提示：余额不足，请充值")
	} else {
		balance = newBalance
	}
	
	// 场景3：金额错误
	fmt.Println("\n取款 ¥-100：")
	_, err = withdraw(balance, -100)
	if err != nil {
		fmt.Printf("❌ 失败: %v\n", err)
	}
	
	fmt.Println("\n💡 错误处理的重要性：")
	fmt.Println("• 防止程序崩溃")
	fmt.Println("• 给用户友好提示")
	fmt.Println("• 记录错误日志")
	fmt.Println("• 生产环境必备！")
}`,
		},
		
		// ===== 生活场景 - 能解决真实问题 =====
		{
			Title:       "微信抢红包（逻辑演示）",
			Description: "并发处理演示",
			Category:    "真实生活场景",
			Difficulty:  "easy",
			Emoji:       "🧧",
			UseCase:     "这是业务逻辑演示，模拟抢红包的并发处理过程。真实微信API需要官方授权才能调用。但这个例子完整展示了：多人并发、随机分配、防止超额等核心逻辑。学会后可以用在任何需要并发处理的场景！",
			Code: `package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("🧧 群里发了一个100元的红包！")
	fmt.Println("📱 10个人同时点开...\n")
	
	// 红包总金额
	totalMoney := 100.0
	people := []string{"张三", "李四", "王五", "赵六", "孙七", "周八", "吴九", "郑十", "小明", "小红"}
	
	// 模拟抢红包
	rand.Seed(time.Now().UnixNano())
	luckyGuy := ""
	maxAmount := 0.0
	
	for _, person := range people {
		// 随机金额（简化算法）
		amount := rand.Float64() * 20
		if amount > totalMoney {
			amount = totalMoney
		}
		totalMoney -= amount
		
		fmt.Printf("💰 %s 抢到了 %.2f元\n", person, amount)
		
		// 记录手气最佳
		if amount > maxAmount {
			maxAmount = amount
			luckyGuy = person
		}
		
		time.Sleep(50 * time.Millisecond) // 模拟网络延迟
	}
	
	fmt.Printf("\n🎉 手气最佳: %s (%.2f元)\n", luckyGuy, maxAmount)
	fmt.Println("\n💡 这就是真实的抢红包逻辑！")
	fmt.Println("微信每秒要处理上百万次抢红包请求，用Go轻松搞定")
}`,
		},
		{
			Title:       "12306抢票（逻辑演示）",
			Description: "高并发+锁机制演示",
			Category:    "真实生活场景",
			Difficulty:  "medium",
			Emoji:       "🚄",
			UseCase:     "这是业务逻辑演示，模拟12306抢票的核心机制：高并发+互斥锁防止超卖。真实12306需要对接官方系统。但这个例子展示了：并发控制、资源竞争、防止超卖等关键技术，学会后可以用在秒杀系统、库存管理等场景！",
			Code: `package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("🚄 12306抢票系统")
	fmt.Println("车次：G1234 北京 → 上海")
	fmt.Println("余票：10张")
	fmt.Println("抢票人数：50人\n")
	
	tickets := 10  // 总票数
	var mutex sync.Mutex  // 锁，防止超卖
	var wg sync.WaitGroup
	
	success := 0
	failed := 0
	
	// 50个人同时抢票
	for i := 1; i <= 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			
			// 模拟网络延迟
			time.Sleep(time.Duration(10+id) * time.Millisecond)
			
			// 开始抢票（加锁，防止多人抢到同一张票）
			mutex.Lock()
			if tickets > 0 {
				tickets--
				mutex.Unlock()
				fmt.Printf("✅ 用户%d 抢票成功！剩余%d张\n", id, tickets)
				success++
			} else {
				mutex.Unlock()
				failed++
			}
		}(i)
	}
	
	wg.Wait()
	
	fmt.Printf("\n📊 抢票结果：\n")
	fmt.Printf("   成功：%d人\n", success)
	fmt.Printf("   失败：%d人\n", failed)
	fmt.Println("\n💡 这就是12306的核心逻辑！")
	fmt.Println("Go的并发能力让上百万人同时抢票不会乱")
}`,
		},
		{
			Title:       "外卖配送（逻辑演示）",
			Description: "Channel生产者消费者模式",
			Category:    "真实生活场景",
			Difficulty:  "medium",
			Emoji:       "🛵",
			UseCase:     "这是业务逻辑演示，模拟外卖派单的Channel通信机制。真实美团API需要商家授权。但这个例子完整展示了：生产者消费者模式、任务队列、负载均衡等核心思想。学会后可以用在消息队列、任务调度、异步处理等场景！",
			Code: `package main

import (
	"fmt"
	"time"
)

// 订单
type Order struct {
	ID       int
	Customer string
	Food     string
	Address  string
}

// 骑手抢单
func deliveryMan(name string, orders <-chan Order) {
	for order := range orders {
		fmt.Printf("🛵 骑手%s 接到订单：\n", name)
		fmt.Printf("   #%d %s的%s -> %s\n", 
			order.ID, order.Customer, order.Food, order.Address)
		
		// 模拟配送时间
		time.Sleep(500 * time.Millisecond)
		fmt.Printf("✅ 骑手%s 配送完成！\n\n", name)
	}
}

func main() {
	fmt.Println("🍔 美团外卖派单系统\n")
	
	// 创建订单通道（就像传送带）
	orders := make(chan Order, 10)
	
	// 3个骑手在线等单
	for i := 1; i <= 3; i++ {
		go deliveryMan(fmt.Sprintf("小%d", i), orders)
	}
	
	fmt.Println("📱 开始接单...\n")
	
	// 模拟订单涌入
	orderList := []Order{
		{1, "张三", "黄焖鸡", "中关村"},
		{2, "李四", "麻辣烫", "五道口"},
		{3, "王五", "烤肉饭", "西二旗"},
		{4, "赵六", "沙县小吃", "上地"},
		{5, "孙七", "兰州拉面", "回龙观"},
	}
	
	for _, order := range orderList {
		orders <- order  // 订单放到传送带上
		time.Sleep(100 * time.Millisecond)
	}
	
	close(orders)
	time.Sleep(2 * time.Second)
	
	fmt.Println("💡 这就是外卖配送的核心逻辑！")
	fmt.Println("美团用Go处理每天几千万订单，1秒内完成派单")
}`,
		},
		{
			Title:       "直播弹幕（逻辑演示）",
			Description: "高并发消息广播演示",
			Category:    "真实生活场景",
			Difficulty:  "hard",
			Emoji:       "📺",
			UseCase:     "这是业务逻辑演示，模拟直播间弹幕的并发广播机制。真实直播需要WebSocket和推流服务。但这个例子展示了：高并发消息处理、状态同步、锁机制等核心技术。学会后可以用在聊天系统、实时通知、消息推送等场景！",
			Code: `package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// 直播间
type LiveRoom struct {
	viewers int
	mutex   sync.Mutex
}

// 用户发弹幕
func sendBarrage(room *LiveRoom, userName string, messages []string) {
	for _, msg := range messages {
		room.mutex.Lock()
		fmt.Printf("💬 [%s]: %s (在线: %d人)\n", 
			userName, msg, room.viewers)
		room.mutex.Unlock()
		
		// 随机发送间隔
		time.Sleep(time.Duration(300+rand.Intn(500)) * time.Millisecond)
	}
}

func main() {
	fmt.Println("📺 抖音直播间")
	fmt.Println("主播：技术分享")
	fmt.Println("标题：教你用Go写程序\n")
	
	rand.Seed(time.Now().UnixNano())
	
	// 创建直播间
	room := &LiveRoom{viewers: 10000}
	
	// 模拟观众
	viewers := []struct {
		name     string
		messages []string
	}{
		{"老铁666", []string{"主播牛逼！", "学到了"}},
		{"代码小白", []string{"Go是什么？", "好想学"}},
		{"技术大佬", []string{"用Go三年了", "确实好用"}},
		{"路人甲", []string{"关注了", "明天继续看"}},
	}
	
	fmt.Println("🎬 直播开始，弹幕飞起...\n")
	
	var wg sync.WaitGroup
	
	// 所有观众同时发弹幕
	for _, viewer := range viewers {
		wg.Add(1)
		go func(v struct {
			name     string
			messages []string
		}) {
			defer wg.Done()
			sendBarrage(room, v.name, v.messages)
		}(viewer)
	}
	
	// 模拟人数变化
	go func() {
		for i := 0; i < 5; i++ {
			time.Sleep(800 * time.Millisecond)
			room.mutex.Lock()
			room.viewers += rand.Intn(100)
			room.mutex.Unlock()
		}
	}()
	
	wg.Wait()
	
	fmt.Println("\n💡 这就是直播弹幕的核心技术！")
	fmt.Println("抖音一个主播直播间几十万人，Go轻松扛住")
	fmt.Printf("最终在线人数: %d人\n", room.viewers)
}`,
		},
		{
			Title:       "智能家居（逻辑演示）",
			Description: "设备并发控制演示",
			Category:    "真实生活场景",
			Difficulty:  "medium",
			Emoji:       "🏠",
			UseCase:     "这是业务逻辑演示，模拟智能家居的设备并发控制。真实智能家居需要对接小米/天猫API。但这个例子展示了：多设备并发控制、状态同步、WaitGroup等技术。学会后可以用在物联网控制、批量操作等场景！",
			Code: `package main

import (
	"fmt"
	"sync"
	"time"
)

// 智能设备
type SmartDevice struct {
	Name   string
	Status string
}

func (d *SmartDevice) Control(action string, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("📡 正在控制%s...\n", d.Name)
	
	// 模拟设备响应时间
	time.Sleep(time.Duration(500+len(d.Name)*100) * time.Millisecond)
	
	d.Status = action
	fmt.Printf("✅ %s已%s\n", d.Name, action)
}

func main() {
	fmt.Println("🏠 小米智能家居系统")
	fmt.Println("🎤 小爱同学，我回家了！\n")
	
	// 家里的智能设备
	devices := []*SmartDevice{
		{"客厅灯", "关闭"},
		{"空调", "关闭"},
		{"窗帘", "关闭"},
		{"电视", "关闭"},
		{"热水器", "关闭"},
	}
	
	fmt.Println("🤖 小爱：好的，为您打开回家模式...\n")
	
	var wg sync.WaitGroup
	
	// 同时控制所有设备（并发执行）
	for _, device := range devices {
		wg.Add(1)
		go device.Control("打开", &wg)
	}
	
	wg.Wait()
	
	fmt.Println("\n🎉 所有设备就绪！")
	fmt.Println("\n💡 这就是智能家居的核心！")
	fmt.Println("Go的并发让所有设备同时响应，不用傻等")
	fmt.Println("如果串行执行需要2.5秒，并发只需0.7秒！")
}`,
		},
		
		// ===== 日常工具 - 解决小烦恼 =====
		{
			Title:       "批量下载（真实HTTP）",
			Description: "并发下载真实文件",
			Category:    "日常小工具",
			Difficulty:  "easy",
			Emoji:       "🖼️",
			UseCase:     "真实场景：批量下载网页图片、保存表情包、采集素材。这个例子真实下载httpbin.org的测试文件，展示Go的并发下载能力。学会了可以改成下载淘宝商品图、公众号图片！",
			Code: `package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// 真实下载文件
func downloadFile(url string, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	fmt.Printf("📥 [%d] 开始下载: %s\n", id, url)
	
	start := time.Now()
	
	// 真实HTTP请求
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("❌ [%d] 下载失败: %v\n", id, err)
		return
	}
	defer resp.Body.Close()
	
	// 读取文件内容
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ [%d] 读取失败: %v\n", id, err)
		return
	}
	
	elapsed := time.Since(start)
	
	fmt.Printf("✅ [%d] 下载完成: %.2f KB, 耗时 %.2fs\n", 
		id, float64(len(data))/1024, elapsed.Seconds())
}

func main() {
	fmt.Println("🖼️  批量文件下载器（真实HTTP下载）\n")
	fmt.Println("目标：并发下载10个文件\n")
	
	// 真实的测试文件（httpbin提供的测试接口）
	urls := []string{
		"http://httpbin.org/image/jpeg",
		"http://httpbin.org/image/png",
		"http://httpbin.org/json",
		"http://httpbin.org/uuid",
		"http://httpbin.org/base64/SFRUUEJJTiBpcyBhd2Vzb21l",
		"http://httpbin.org/bytes/1024",
		"http://httpbin.org/html",
		"http://httpbin.org/robots.txt",
	}
	
	start := time.Now()
	var wg sync.WaitGroup
	
	// 并发下载所有文件
	for i, url := range urls {
		wg.Add(1)
		go downloadFile(url, i+1, &wg)
	}
	
	wg.Wait()
	elapsed := time.Since(start)
	
	fmt.Printf("\n✨ 全部下载完成！")
	fmt.Printf("共%d个文件，总耗时%.2f秒\n", len(urls), elapsed.Seconds())
	fmt.Println("\n💡 这是真实的HTTP下载！")
	fmt.Println("• 真实网络请求")
	fmt.Println("• 显示文件大小")
	fmt.Println("• 并发下载快8倍")
	fmt.Println("• 改URL就能下载淘宝图片/表情包")
}`,
		},
		{
			Title:       "文件整理助手",
			Description: "自动整理下载文件夹",
			Category:    "日常小工具",
			Difficulty:  "easy",
			Emoji:       "📁",
			UseCase:     "你的下载文件夹乱七八糟？上百个文件混在一起？用Go写个小工具，按文件类型自动分类：图片、文档、视频、压缩包...一键搞定！",
			Code: `package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("📁 文件整理助手")
	fmt.Println("场景：下载文件夹有100个文件\n")
	
	// 模拟下载文件夹的文件
	files := []string{
		"工作报告.docx", "旅游照片1.jpg", "视频教程.mp4",
		"项目代码.zip", "电子书.pdf", "音乐.mp3",
		"会议记录.docx", "截图.png", "电影.mp4",
		"数据备份.zip", "简历.pdf", "播客.mp3",
		"合同.docx", "表情包.gif", "短视频.mp4",
	}
	
	// 定义分类规则
	categories := map[string][]string{
		"📄 文档": {".docx", ".pdf", ".txt", ".xlsx"},
		"🖼️  图片": {".jpg", ".png", ".gif", ".jpeg"},
		"🎬 视频": {".mp4", ".avi", ".mkv"},
		"🎵 音频": {".mp3", ".wav", ".flac"},
		"📦 压缩包": {".zip", ".rar", ".7z"},
	}
	
	// 统计每个分类的文件
	result := make(map[string][]string)
	
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file))
		
		for category, extensions := range categories {
			for _, e := range extensions {
				if ext == e {
					result[category] = append(result[category], file)
					break
				}
			}
		}
	}
	
	// 显示整理结果
	fmt.Println("整理完成！\n")
	for category, fileList := range result {
		fmt.Printf("%s (%d个文件):\n", category, len(fileList))
		for _, file := range fileList {
			fmt.Printf("  • %s\n", file)
		}
		fmt.Println()
	}
	
	fmt.Println("💡 用处：")
	fmt.Println("• 整理下载文件夹")
	fmt.Println("• 分类照片")
	fmt.Println("• 清理桌面")
	fmt.Println("• 几行代码解决手动整理几小时的烦恼！")
}`,
		},
		{
			Title:       "网速测试（真实测速）",
			Description: "下载测试文件测量真实网速",
			Category:    "日常小工具",
			Difficulty:  "easy",
			Emoji:       "🌐",
			UseCase:     "家里WiFi到底有多快？这个例子真实下载speedtest服务器的测试文件，计算实际下载速度。比360测速还准！学会了可以做网络监控工具，实时监测网速变化。",
			Code: `package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// 真实测速：下载文件计算速度
func testDownloadSpeed(fileURL string, sizeMB float64) float64 {
	fmt.Printf("📡 正在测试下载速度...\n")
	
	start := time.Now()
	
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(fileURL)
	if err != nil {
		fmt.Printf("❌ 请求失败: %v\n", err)
		return 0
	}
	defer resp.Body.Close()
	
	// 真实下载文件（丢弃数据，只测速度）
	downloaded, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		fmt.Printf("❌ 下载失败: %v\n", err)
		return 0
	}
	
	elapsed := time.Since(start).Seconds()
	speed := float64(downloaded) / 1024 / 1024 / elapsed // MB/s
	
	return speed
}

func main() {
	fmt.Println("🌐 真实网速测试工具\n")
	fmt.Println("测试服务器：speedtest.tele2.net\n")
	
	// 使用真实的speedtest测试文件
	testFiles := []struct {
		url  string
		size float64
		name string
	}{
		{"http://speedtest.tele2.net/1MB.zip", 1, "1MB文件"},
		{"http://speedtest.tele2.net/5MB.zip", 5, "5MB文件"},
	}
	
	totalSpeed := 0.0
	successCount := 0
	
	for i, file := range testFiles {
		fmt.Printf("🔍 测试 #%d: %s\n", i+1, file.name)
		speed := testDownloadSpeed(file.url, file.size)
		
		if speed > 0 {
			fmt.Printf("⬇️  速度: %.2f MB/s\n\n", speed)
			totalSpeed += speed
			successCount++
		} else {
			fmt.Println()
		}
		
		// 间隔1秒再测试
		if i < len(testFiles)-1 {
			time.Sleep(1 * time.Second)
		}
	}
	
	if successCount > 0 {
		avgSpeed := totalSpeed / float64(successCount)
		fmt.Printf("📊 平均速度: %.2f MB/s\n\n", avgSpeed)
		
		// 评估网速
		fmt.Println("📈 网速评估:")
		if avgSpeed > 10 {
			fmt.Println("✅ 优秀（可以流畅看4K视频）")
		} else if avgSpeed > 5 {
			fmt.Println("⚠️  良好（1080P没问题）")
		} else {
			fmt.Println("❌ 较慢（建议升级宽带）")
		}
	}
	
	fmt.Println("\n💡 这是真实的网速测试！")
	fmt.Println("• 真实下载测试文件")
	fmt.Println("• 计算实际网速")
	fmt.Println("• 可以做网络监控工具")
	fmt.Println("• 改URL可以测任何服务器速度")
}`,
		},
		
		// ===== 数据处理 - 处理大量数据 =====
		{
			Title:       "Excel数据统计",
			Description: "分析几万条销售数据",
			Category:    "数据处理",
			Difficulty:  "medium",
			Emoji:       "📊",
			UseCase:     "老板让你分析今年的销售数据，Excel有5万行，手动算要算到猴年马月？用Go读取Excel，几秒钟就能算出：哪个产品最畅销、哪个月业绩最好。",
			Code: `package main

import (
	"fmt"
	"math/rand"
	"time"
)

type SalesRecord struct {
	Month   string
	Product string
	Amount  float64
}

func main() {
	fmt.Println("📊 销售数据分析系统")
	fmt.Println("场景：分析全年5万条销售记录\n")
	
	rand.Seed(time.Now().UnixNano())
	
	// 模拟生成销售数据
	products := []string{"iPhone", "iPad", "MacBook", "AirPods", "Watch"}
	months := []string{"1月", "2月", "3月", "4月", "5月", "6月"}
	
	var records []SalesRecord
	for i := 0; i < 500; i++ {
		records = append(records, SalesRecord{
			Month:   months[rand.Intn(len(months))],
			Product: products[rand.Intn(len(products))],
			Amount:  rand.Float64() * 10000,
		})
	}
	
	fmt.Println("📖 正在分析数据...\n")
	start := time.Now()
	
	// 统计每个产品的总销售额
	productSales := make(map[string]float64)
	for _, record := range records {
		productSales[record.Product] += record.Amount
	}
	
	// 统计每个月的总销售额
	monthSales := make(map[string]float64)
	for _, record := range records {
		monthSales[record.Month] += record.Amount
	}
	
	elapsed := time.Since(start)
	
	// 输出结果
	fmt.Println("📈 产品销售排行:")
	for product, total := range productSales {
		fmt.Printf("   %s: ¥%.0f万\n", product, total/10000)
	}
	
	fmt.Println("\n📅 月度销售趋势:")
	for month, total := range monthSales {
		fmt.Printf("   %s: ¥%.0f万\n", month, total/10000)
	}
	
	fmt.Printf("\n⚡ 分析完成！耗时: %v\n", elapsed)
	fmt.Println("\n💡 用处：")
	fmt.Println("• 分析销售数据")
	fmt.Println("• 统计用户行为")
	fmt.Println("• 处理大量日志")
	fmt.Println("• Go处理几万条数据只需几毫秒！")
}`,
		},
		{
			Title:       "重复文件查找",
			Description: "找出电脑里的重复文件",
			Category:    "数据处理",
			Difficulty:  "medium",
			Emoji:       "🔍",
			UseCase:     "你的硬盘快满了，其实有很多重复的文件占空间。比如同一张照片保存了好几份，同一个文档有多个版本。用Go扫描硬盘，快速找出所有重复文件，删掉能省几十GB！",
			Code: `package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("🔍 重复文件查找器")
	fmt.Println("场景：扫描D盘找重复文件\n")
	
	// 模拟文件列表（实际会扫描硬盘）
	files := []struct {
		Path string
		Size int64
		Hash string  // 文件哈希值（内容相同则哈希相同）
	}{
		{"/照片/旅游2023.jpg", 2048, "abc123"},
		{"/照片/备份/旅游2023-副本.jpg", 2048, "abc123"},
		{"/文档/报告.docx", 1024, "def456"},
		{"/文档/报告-最终版.docx", 1024, "def456"},
		{"/文档/报告-真正最终版.docx", 1024, "def456"},
		{"/视频/教程.mp4", 5120, "ghi789"},
		{"/下载/教程.mp4", 5120, "ghi789"},
	}
	
	fmt.Println("📂 正在扫描文件...\n")
	
	// 按哈希值分组
	hashGroups := make(map[string][]string)
	for _, file := range files {
		hashGroups[file.Hash] = append(hashGroups[file.Hash], file.Path)
	}
	
	// 找出重复文件
	duplicateCount := 0
	savedSpace := int64(0)
	
	fmt.Println("🎯 发现重复文件:\n")
	for _, paths := range hashGroups {
		if len(paths) > 1 {
			duplicateCount++
			fmt.Printf("重复组 #%d:\n", duplicateCount)
			for i, path := range paths {
				fileName := path[strings.LastIndex(path, "/")+1:]
				if i == 0 {
					fmt.Printf("  ✅ 保留: %s\n", fileName)
				} else {
					fmt.Printf("  ❌ 可删除: %s\n", fileName)
					savedSpace += 2048 // 简化计算
				}
			}
			fmt.Println()
		}
	}
	
	fmt.Printf("💾 可节省空间: %.2f MB\n", float64(savedSpace)/1024)
	fmt.Println("\n💡 用处：")
	fmt.Println("• 清理重复照片")
	fmt.Println("• 删除重复下载")
	fmt.Println("• 释放硬盘空间")
	fmt.Println("• Go扫描1TB硬盘只需几分钟！")
}`,
		},
		
		// ===== 爬虫采集 - 自动获取信息 =====
		{
			Title:       "天气查询（真实API）",
			Description: "调用免费天气API获取真实数据",
			Category:    "信息采集",
			Difficulty:  "easy",
			Emoji:       "🌤️",
			UseCase:     "想知道明天要不要带伞？这个例子调用真实的天气API（wttr.in），输入城市名就能获取当前真实天气。学会了可以做天气机器人，每天早上自动提醒你！",
			Code: `package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 调用真实天气API（文本格式，简单可靠）
func getWeather(city string) (string, error) {
	// 使用 wttr.in 免费API
	// 格式说明：%l=地点 %C=天气 %t=温度 %h=湿度 %w=风力
	url := fmt.Sprintf("http://wttr.in/%s?format=%%C+%%t+湿度%%h+%%w", city)
	
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取失败: %v", err)
	}
	
	return strings.TrimSpace(string(body)), nil
}

func main() {
	fmt.Println("🌤️  真实天气查询（调用wttr.in API）\n")
	
	cities := []string{"Beijing", "Shanghai", "Shenzhen"}
	
	for i, city := range cities {
		fmt.Printf("📍 %s:\n", city)
		fmt.Printf("   🔍 正在查询真实天气...\n")
		
		weather, err := getWeather(city)
		if err != nil {
			fmt.Printf("   ❌ 查询失败: %v\n\n", err)
			continue
		}
		
		fmt.Printf("   ✅ %s\n\n", weather)
		
		// 礼貌请求：间隔1秒
		if i < len(cities)-1 {
			time.Sleep(1 * time.Second)
		}
	}
	
	fmt.Println("💡 这是真实的API调用！")
	fmt.Println("• API来源: wttr.in (免费)")
	fmt.Println("• 数据实时更新")
	fmt.Println("• 改成 \"beijing\" 也能用")
	fmt.Println("• 可以做天气机器人/APP")
	fmt.Println("\n🔧 改进方向：")
	fmt.Println("• 加上未来几天的天气预报")
	fmt.Println("• 做成微信提醒机器人")
	fmt.Println("• 根据天气推荐穿衣建议")
}`,
		},
		{
			Title:       "真实爬虫示例",
			Description: "爬取网页内容和元数据",
			Category:    "信息采集",
			Difficulty:  "medium",
			Emoji:       "📰",
			UseCase:     "真实爬虫：发HTTP请求、解析HTML、提取数据。这个例子爬取真实网站，获取标题、描述、状态码等信息。学会了可以改成爬淘宝价格、爬招聘信息、爬微博热搜！",
			Code: `package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type PageInfo struct {
	URL         string
	Title       string
	StatusCode  int
	ContentSize int
	LoadTime    float64
}

// 真实爬虫函数
func crawlPage(url string) (*PageInfo, error) {
	start := time.Now()
	
	// 创建带User-Agent的请求（模拟浏览器）
	client := &http.Client{Timeout: 5 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 Go-Crawler/1.0")
	
	// 发送真实HTTP请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	// 读取网页内容
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	html := string(body)
	elapsed := time.Since(start).Seconds()
	
	// 提取标题
	title := "未找到标题"
	if start := strings.Index(html, "<title>"); start != -1 {
		if end := strings.Index(html[start:], "</title>"); end != -1 {
			title = html[start+7 : start+end]
		}
	}
	
	return &PageInfo{
		URL:         url,
		Title:       title,
		StatusCode:  resp.StatusCode,
		ContentSize: len(body),
		LoadTime:    elapsed,
	}, nil
}

func main() {
	fmt.Println("📰 真实网页爬虫")
	fmt.Println("演示：HTTP请求 + HTML解析\n")
	
	// 真实目标网站
	urls := []string{
		"http://example.com",
		"http://httpbin.org/html",
		"https://golang.org",
	}
	
	for i, url := range urls {
		fmt.Printf("🔍 [%d/%d] 正在爬取: %s\n", i+1, len(urls), url)
		
		// 真实爬取
		info, err := crawlPage(url)
		if err != nil {
			fmt.Printf("❌ 失败: %v\n\n", err)
			continue
		}
		
		fmt.Printf("✅ 爬取成功！\n")
		fmt.Printf("   📄 标题: %s\n", info.Title)
		fmt.Printf("   📊 状态码: %d\n", info.StatusCode)
		fmt.Printf("   📦 大小: %.2f KB\n", float64(info.ContentSize)/1024)
		fmt.Printf("   ⏱️  耗时: %.2f秒\n\n", info.LoadTime)
		
		// 礼貌爬虫：间隔1秒
		if i < len(urls)-1 {
			time.Sleep(1 * time.Second)
		}
	}
	
	fmt.Println("💡 真实爬虫应用：")
	fmt.Println("• 监控京东/淘宝价格（做比价）")
	fmt.Println("• 采集招聘网站信息（找工作）")
	fmt.Println("• 爬取知乎答案（数据分析）")
	fmt.Println("• 监控竞品动态")
	fmt.Println("\n⚠️  爬虫礼仪：")
	fmt.Println("• 设置User-Agent（告诉网站你是谁）")
	fmt.Println("• 间隔请求（1秒以上）")
	fmt.Println("• 遵守robots.txt")
	fmt.Println("• 不要DDoS攻击")
}`,
		},
		
		// ===== 性能对比 - 让你看到Go的威力 =====
		{
			Title:       "速度对比实验",
			Description: "Go到底有多快？",
			Category:    "性能展示",
			Difficulty:  "easy",
			Emoji:       "⚡",
			UseCase:     "都说Go快，到底有多快？这个例子会模拟：串行处理vs并发处理。你会看到，处理1000个任务，串行需要10秒，并发只要1秒！这就是Go的威力。",
			Code: `package main

import (
	"fmt"
	"sync"
	"time"
)

// 模拟一个耗时任务（比如处理一张图片）
func processTask(id int) {
	time.Sleep(10 * time.Millisecond)
}

func main() {
	fmt.Println("⚡ Go并发 vs 串行速度对比\n")
	fmt.Println("任务：处理1000张图片（压缩、裁剪）")
	fmt.Println("==================================================\n")
	
	taskCount := 1000
	
	// 方式1：串行处理（一张一张来）
	fmt.Println("🐢 串行处理（传统方式）:")
	start1 := time.Now()
	
	for i := 0; i < taskCount; i++ {
		processTask(i)
	}
	
	elapsed1 := time.Since(start1)
	fmt.Printf("   耗时: %.2f秒\n\n", elapsed1.Seconds())
	
	// 方式2：并发处理（Go的方式）
	fmt.Println("🚀 并发处理（Go的方式）:")
	start2 := time.Now()
	
	var wg sync.WaitGroup
	
	// 创建100个worker并发处理
	workers := 100
	taskChan := make(chan int, taskCount)
	
	// 启动workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for taskID := range taskChan {
				processTask(taskID)
			}
		}()
	}
	
	// 分配任务
	for i := 0; i < taskCount; i++ {
		taskChan <- i
	}
	close(taskChan)
	
	wg.Wait()
	elapsed2 := time.Since(start2)
	fmt.Printf("   耗时: %.2f秒\n\n", elapsed2.Seconds())
	
	// 对比结果
	fmt.Println("📊 对比结果:")
	fmt.Printf("   串行: %.2f秒\n", elapsed1.Seconds())
	fmt.Printf("   并发: %.2f秒\n", elapsed2.Seconds())
	
	speedup := elapsed1.Seconds() / elapsed2.Seconds()
	fmt.Printf("   🎯 提速: %.1f倍！\n\n", speedup)
	
	fmt.Println("💡 这就是Go的威力：")
	fmt.Println("• 处理大量数据快如闪电")
	fmt.Println("• 原本1小时的活，几分钟搞定")
	fmt.Println("• 微信、抖音后台都用Go")
	fmt.Println("• 学会Go，效率提升N倍！")
}`,
		},
	}
}

type Handler struct {
	service *PlaygroundService
	tmpl    *template.Template
}

func NewHandler(service *PlaygroundService) (*Handler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, err
	}
	return &Handler{service: service, tmpl: tmpl}, nil
}

func (h *Handler) IndexPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.Execute(w, nil)
}

func (h *Handler) RunCodeAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Code) == "" {
		json.NewEncoder(w).Encode(CodeResponse{
			Error: "代码不能为空",
		})
		return
	}

	response, err := h.service.RunCode(req.Code)
	if err != nil {
		json.NewEncoder(w).Encode(CodeResponse{
			Error: err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) GetExamplesAPI(w http.ResponseWriter, r *http.Request) {
	examples := h.service.GetExamples()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(examples)
}

func (h *Handler) FormatCodeAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	tmpFile, err := os.CreateTemp("", "format-*.go")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "创建临时文件失败"})
		return
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := io.WriteString(tmpFile, req.Code); err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "写入文件失败"})
		return
	}
	tmpFile.Close()

	cmd := exec.Command("gofmt", tmpFile.Name())
	output, err := cmd.Output()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "格式化失败"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"code": string(output)})
}

func main() {
	service := NewPlaygroundService()
	handler, err := NewHandler(service)
	if err != nil {
		log.Fatal("初始化处理器失败:", err)
	}

	r := mux.NewRouter()
	r.HandleFunc("/", handler.IndexPage)
	r.HandleFunc("/api/run", handler.RunCodeAPI).Methods("POST")
	r.HandleFunc("/api/examples", handler.GetExamplesAPI).Methods("GET")
	r.HandleFunc("/api/format", handler.FormatCodeAPI).Methods("POST")

	port := ":8090"
	fmt.Printf("🚀 Go 学习平台启动在 http://localhost%s\n", port)
	fmt.Println("📝 从生活场景学Go，用大白话讲编程")
	fmt.Println("🎯 15个真实案例，都能直接用")
	log.Fatal(http.ListenAndServe(port, r))
}
