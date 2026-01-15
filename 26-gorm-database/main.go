package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

/*
GORM ORM 框架
Java 对比：类似 Hibernate/JPA
Go 优势：
1. 代码简洁，API 友好
2. 性能优秀
3. 支持多种数据库
4. 自动迁移
5. 关联查询简单

本示例演示：
1. 数据库连接
2. 模型定义
3. CRUD 操作
4. 关联查询
5. 事务处理
6. 数据库迁移
*/

// User 用户模型
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name     string `gorm:"size:100;not null" json:"name"`
	Email    string `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Age      int    `gorm:"default:0" json:"age"`
	IsActive bool   `gorm:"default:true" json:"is_active"`

	// 关联：一个用户有多个订单
	Orders []Order `gorm:"foreignKey:UserID" json:"orders,omitempty"`
}

// Order 订单模型
type Order struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	UserID    uint   `gorm:"not null;index" json:"user_id"`
	Product   string `gorm:"size:200;not null" json:"product"`
	Amount    float64 `gorm:"type:decimal(10,2);not null" json:"amount"`
	Status    string `gorm:"size:50;default:'pending'" json:"status"`

	// 关联：订单属于用户
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 自定义表名
func (User) TableName() string {
	return "users"
}

func (Order) TableName() string {
	return "orders"
}

// UserService 用户服务
type UserService struct {
	db *gorm.DB
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(name, email string, age int) (*User, error) {
	user := &User{
		Name:     name,
		Email:    email,
		Age:      age,
		IsActive: true,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID 根据 ID 获取用户
func (s *UserService) GetUserByID(id uint) (*User, error) {
	var user User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserWithOrders 获取用户及其订单
func (s *UserService) GetUserWithOrders(id uint) (*User, error) {
	var user User
	if err := s.db.Preload("Orders").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id uint, updates map[string]interface{}) error {
	return s.db.Model(&User{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteUser 软删除用户
func (s *UserService) DeleteUser(id uint) error {
	return s.db.Delete(&User{}, id).Error
}

// ListUsers 列出用户（分页）
func (s *UserService) ListUsers(page, pageSize int) ([]User, int64, error) {
	var users []User
	var total int64

	// 获取总数
	s.db.Model(&User{}).Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	if err := s.db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// OrderService 订单服务
type OrderService struct {
	db *gorm.DB
}

// NewOrderService 创建订单服务
func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(userID uint, product string, amount float64) (*Order, error) {
	order := &Order{
		UserID:  userID,
		Product: product,
		Amount:  amount,
		Status:  "pending",
	}

	if err := s.db.Create(order).Error; err != nil {
		return nil, err
	}

	return order, nil
}

// GetOrdersByUserID 获取用户的订单
func (s *OrderService) GetOrdersByUserID(userID uint) ([]Order, error) {
	var orders []Order
	if err := s.db.Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

// UpdateOrderStatus 更新订单状态
func (s *OrderService) UpdateOrderStatus(orderID uint, status string) error {
	return s.db.Model(&Order{}).Where("id = ?", orderID).Update("status", status).Error
}

// TransactionExample 事务示例
func TransactionExample(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 创建用户
		user := &User{
			Name:     "Transaction User",
			Email:    "transaction@example.com",
			Age:      25,
			IsActive: true,
		}
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// 创建订单
		order := &Order{
			UserID:  user.ID,
			Product: "Product A",
			Amount:  99.99,
			Status:  "pending",
		}
		if err := tx.Create(order).Error; err != nil {
			return err // 自动回滚
		}

		// 如果返回 nil，事务提交
		return nil
	})
}

// RawQueryExample 原生 SQL 查询示例
func RawQueryExample(db *gorm.DB) ([]User, error) {
	var users []User
	if err := db.Raw("SELECT * FROM users WHERE age > ?", 20).Scan(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// ComplexQueryExample 复杂查询示例
func ComplexQueryExample(db *gorm.DB) ([]Order, error) {
	var orders []Order
	if err := db.
		Joins("User").
		Where("orders.amount > ?", 50).
		Where("users.is_active = ?", true).
		Order("orders.created_at DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func main() {
	fmt.Println("=== GORM ORM 框架 ===\n")

	// 数据库连接配置
	dsn := "user:password@tcp(localhost:3306)/gorm_example?charset=utf8mb4&parseTime=True&loc=Local"

	// 配置 GORM
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 显示 SQL 日志
	}

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), config)
	if err != nil {
		log.Printf("数据库连接失败: %v", err)
		fmt.Println("\n提示：请先启动 MySQL 数据库")
		fmt.Println("  或修改 DSN 配置为你的数据库连接信息")
		return
	}

	// 获取底层 sql.DB 设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	fmt.Println("✅ 数据库连接成功\n")

	// 1. 自动迁移
	fmt.Println("1. 数据库迁移")
	if err := db.AutoMigrate(&User{}, &Order{}); err != nil {
		log.Printf("迁移失败: %v", err)
	} else {
		fmt.Println("   ✅ 表创建成功")
	}

	// 2. CRUD 操作
	fmt.Println("\n2. CRUD 操作")

	userService := NewUserService(db)

	// 创建用户
	user, err := userService.CreateUser("Alice", "alice@example.com", 25)
	if err != nil {
		log.Printf("创建用户失败: %v", err)
	} else {
		fmt.Printf("   ✅ 创建用户: %s (ID: %d)\n", user.Name, user.ID)
	}

	// 查询用户
	foundUser, err := userService.GetUserByID(user.ID)
	if err != nil {
		log.Printf("查询用户失败: %v", err)
	} else {
		fmt.Printf("   ✅ 查询用户: %s\n", foundUser.Name)
	}

	// 更新用户
	if err := userService.UpdateUser(user.ID, map[string]interface{}{
		"age": 26,
	}); err != nil {
		log.Printf("更新用户失败: %v", err)
	} else {
		fmt.Println("   ✅ 更新用户成功")
	}

	// 3. 关联查询
	fmt.Println("\n3. 关联查询")

	orderService := NewOrderService(db)

	// 创建订单
	order1, err := orderService.CreateOrder(user.ID, "Product A", 99.99)
	if err != nil {
		log.Printf("创建订单失败: %v", err)
	} else {
		fmt.Printf("   ✅ 创建订单: %s (金额: %.2f)\n", order1.Product, order1.Amount)
	}

	order2, err := orderService.CreateOrder(user.ID, "Product B", 199.99)
	if err != nil {
		log.Printf("创建订单失败: %v", err)
	} else {
		fmt.Printf("   ✅ 创建订单: %s (金额: %.2f)\n", order2.Product, order2.Amount)
	}

	// 查询用户及其订单
	userWithOrders, err := userService.GetUserWithOrders(user.ID)
	if err != nil {
		log.Printf("查询用户订单失败: %v", err)
	} else {
		fmt.Printf("   ✅ 用户 %s 有 %d 个订单\n", userWithOrders.Name, len(userWithOrders.Orders))
	}

	// 4. 分页查询
	fmt.Println("\n4. 分页查询")
	users, total, err := userService.ListUsers(1, 10)
	if err != nil {
		log.Printf("分页查询失败: %v", err)
	} else {
		fmt.Printf("   ✅ 查询到 %d 个用户（第 1 页，每页 10 条）\n", len(users))
		fmt.Printf("   ✅ 总计: %d 条\n", total)
	}

	// 5. 事务处理
	fmt.Println("\n5. 事务处理")
	if err := TransactionExample(db); err != nil {
		log.Printf("事务执行失败: %v", err)
	} else {
		fmt.Println("   ✅ 事务执行成功")
	}

	// 6. 复杂查询
	fmt.Println("\n6. 复杂查询")
	orders, err := ComplexQueryExample(db)
	if err != nil {
		log.Printf("复杂查询失败: %v", err)
	} else {
		fmt.Printf("   ✅ 查询到 %d 个符合条件的订单\n", len(orders))
	}

	// 7. 软删除
	fmt.Println("\n7. 软删除")
	if err := userService.DeleteUser(user.ID); err != nil {
		log.Printf("删除用户失败: %v", err)
	} else {
		fmt.Println("   ✅ 用户已软删除（DeletedAt 字段已设置）")
	}

	fmt.Println("\n✅ GORM 示例完成！")
	fmt.Println("\n提示：")
	fmt.Println("  1. 生产环境应使用连接池配置")
	fmt.Println("  2. 使用事务保证数据一致性")
	fmt.Println("  3. 使用 Preload 预加载关联数据")
	fmt.Println("  4. 使用索引优化查询性能")
	fmt.Println("  5. 定期备份数据库")
}

/*
GORM 最佳实践：

1. 模型定义：
   ✅ 使用结构体标签定义字段属性
   ✅ 使用 gorm.Model 嵌入通用字段
   ✅ 定义表名和索引
   ✅ 使用软删除（DeletedAt）

2. 查询优化：
   ✅ 使用 Preload 预加载关联
   ✅ 使用 Select 指定查询字段
   ✅ 使用索引优化查询
   ✅ 避免 N+1 查询问题

3. 事务处理：
   ✅ 使用 Transaction 方法
   ✅ 确保事务边界清晰
   ✅ 处理事务回滚

4. 性能优化：
   ✅ 配置连接池
   ✅ 使用批量操作
   ✅ 避免查询所有字段
   ✅ 使用原生 SQL 优化性能

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ ORM 框架        │ Hibernate/JPA    │ GORM            │
│ 查询方式        │ JPQL/Criteria    │ 链式 API         │
│ 关联查询        │ @OneToMany       │ Preload         │
│ 事务管理        │ @Transactional   │ Transaction     │
│ 数据库迁移      │ Flyway/Liquibase │ AutoMigrate     │
│ 性能            │ 中等             │ 高              │
└─────────────────┴──────────────────┴─────────────────┘

GORM 优势：
1. API 简洁，链式调用
2. 自动迁移，无需手动管理
3. 关联查询简单
4. 支持多种数据库
5. 性能优秀

运行示例：
go run main.go

安装依赖：
go get gorm.io/gorm
go get gorm.io/driver/mysql
*/
