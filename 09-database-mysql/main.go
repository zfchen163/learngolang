package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

/*
===========================================
Demo 09: MySQL 数据库操作（生产级）
===========================================

Go vs Java 优势：
1. 连接池内置：database/sql 自带连接池，Java 需要 HikariCP/Druid
2. 并发性能：goroutine 处理并发查询，资源占用低
3. 错误处理：显式 error 返回，避免异常开销
4. 编译型：单一二进制文件部署，无需 JVM

配置说明：
- 修改 DSN 中的用户名、密码、数据库名
- 调整连接池参数适配实际负载
*/

// ============================================
// 配置参数（生产环境从环境变量读取）
// ============================================

const (
	// DSN 格式：username:password@tcp(host:port)/database?parseTime=true
	DSN = "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true&charset=utf8mb4"

	// 连接池配置
	MaxOpenConns    = 25              // 最大打开连接数
	MaxIdleConns    = 10              // 最大空闲连接数
	ConnMaxLifetime = 5 * time.Minute // 连接最大生命周期
	ConnMaxIdleTime = 3 * time.Minute // 连接最大空闲时间
)

// ============================================
// 数据模型
// ============================================

type User struct {
	ID        int64
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ============================================
// 数据库连接池初始化
// ============================================

func InitDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", DSN)
	if err != nil {
		return nil, fmt.Errorf("open database failed: %w", err)
	}

	// 配置连接池（Go 优势：内置连接池管理）
	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)
	db.SetConnMaxLifetime(ConnMaxLifetime)
	db.SetConnMaxIdleTime(ConnMaxIdleTime)

	// 验证连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database failed: %w", err)
	}

	log.Println("✓ Database connected successfully")
	return db, nil
}

// ============================================
// CRUD 操作
// ============================================

// CreateUser 插入用户
func CreateUser(db *sql.DB, user *User) (int64, error) {
	query := `INSERT INTO users (username, email, created_at, updated_at) 
	          VALUES (?, ?, ?, ?)`

	result, err := db.Exec(query,
		user.Username,
		user.Email,
		time.Now(),
		time.Now(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert user failed: %w", err)
	}

	// 获取自增 ID
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id failed: %w", err)
	}

	return id, nil
}

// GetUserByID 根据 ID 查询用户
func GetUserByID(db *sql.DB, id int64) (*User, error) {
	query := `SELECT id, username, email, created_at, updated_at 
	          FROM users WHERE id = ?`

	user := &User{}
	err := db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query user failed: %w", err)
	}

	return user, nil
}

// GetAllUsers 查询所有用户
func GetAllUsers(db *sql.DB) ([]*User, error) {
	query := `SELECT id, username, email, created_at, updated_at FROM users`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query users failed: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan user failed: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return users, nil
}

// UpdateUser 更新用户
func UpdateUser(db *sql.DB, user *User) error {
	query := `UPDATE users SET username = ?, email = ?, updated_at = ? WHERE id = ?`

	result, err := db.Exec(query,
		user.Username,
		user.Email,
		time.Now(),
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("update user failed: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// DeleteUser 删除用户
func DeleteUser(db *sql.DB, id int64) error {
	query := `DELETE FROM users WHERE id = ?`

	result, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete user failed: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

// ============================================
// 事务操作（Go 优势：defer 确保回滚）
// ============================================

// TransferBalance 转账示例（事务）
func TransferBalance(db *sql.DB, fromID, toID int64, amount float64) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}

	// defer 确保事务回滚（Go 优势：资源管理简洁）
	defer tx.Rollback()

	// 扣减转出账户
	_, err = tx.Exec("UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromID)
	if err != nil {
		return fmt.Errorf("deduct balance failed: %w", err)
	}

	// 增加转入账户
	_, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
	if err != nil {
		return fmt.Errorf("add balance failed: %w", err)
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %w", err)
	}

	return nil
}

// ============================================
// 批量操作（Go 优势：高效内存管理）
// ============================================

// BatchInsertUsers 批量插入用户
func BatchInsertUsers(db *sql.DB, users []*User) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO users (username, email, created_at, updated_at) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare statement failed: %w", err)
	}
	defer stmt.Close()

	for _, user := range users {
		_, err := stmt.Exec(user.Username, user.Email, time.Now(), time.Now())
		if err != nil {
			return fmt.Errorf("insert user failed: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %w", err)
	}

	return nil
}

// ============================================
// 并发查询（Go 优势：goroutine 轻量级并发）
// ============================================

// GetUsersConcurrently 并发查询多个用户
func GetUsersConcurrently(db *sql.DB, ids []int64) ([]*User, error) {
	type result struct {
		user *User
		err  error
	}

	results := make(chan result, len(ids))

	// 启动 goroutine 并发查询
	for _, id := range ids {
		go func(userID int64) {
			user, err := GetUserByID(db, userID)
			results <- result{user: user, err: err}
		}(id)
	}

	// 收集结果
	var users []*User
	for i := 0; i < len(ids); i++ {
		res := <-results
		if res.err != nil {
			log.Printf("Warning: query user failed: %v", res.err)
			continue
		}
		users = append(users, res.user)
	}

	return users, nil
}

// ============================================
// 数据库初始化（创建表）
// ============================================

func InitSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) NOT NULL UNIQUE,
		email VARCHAR(100) NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		INDEX idx_username (username),
		INDEX idx_email (email)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("create table failed: %w", err)
	}

	log.Println("✓ Schema initialized successfully")
	return nil
}

// ============================================
// 主函数演示
// ============================================

func main() {
	// 初始化数据库连接池
	db, err := InitDB()
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}
	defer db.Close()

	// 初始化表结构
	if err := InitSchema(db); err != nil {
		log.Fatalf("Failed to init schema: %v", err)
	}

	// 1. 创建用户
	log.Println("\n=== 1. Create User ===")
	user := &User{
		Username: "alice",
		Email:    "alice@example.com",
	}
	id, err := CreateUser(db, user)
	if err != nil {
		log.Printf("Create user failed: %v", err)
	} else {
		log.Printf("✓ User created with ID: %d", id)
	}

	// 2. 查询用户
	log.Println("\n=== 2. Get User ===")
	user, err = GetUserByID(db, id)
	if err != nil {
		log.Printf("Get user failed: %v", err)
	} else {
		log.Printf("✓ User: %+v", user)
	}

	// 3. 更新用户
	log.Println("\n=== 3. Update User ===")
	user.Email = "alice.new@example.com"
	if err := UpdateUser(db, user); err != nil {
		log.Printf("Update user failed: %v", err)
	} else {
		log.Println("✓ User updated successfully")
	}

	// 4. 批量插入
	log.Println("\n=== 4. Batch Insert ===")
	batchUsers := []*User{
		{Username: "bob", Email: "bob@example.com"},
		{Username: "charlie", Email: "charlie@example.com"},
		{Username: "david", Email: "david@example.com"},
	}
	if err := BatchInsertUsers(db, batchUsers); err != nil {
		log.Printf("Batch insert failed: %v", err)
	} else {
		log.Printf("✓ Batch inserted %d users", len(batchUsers))
	}

	// 5. 查询所有用户
	log.Println("\n=== 5. Get All Users ===")
	users, err := GetAllUsers(db)
	if err != nil {
		log.Printf("Get all users failed: %v", err)
	} else {
		log.Printf("✓ Total users: %d", len(users))
		for _, u := range users {
			log.Printf("  - %s (%s)", u.Username, u.Email)
		}
	}

	// 6. 并发查询（Go 优势：轻量级 goroutine）
	log.Println("\n=== 6. Concurrent Query ===")
	ids := []int64{1, 2, 3, 4}
	concurrentUsers, err := GetUsersConcurrently(db, ids)
	if err != nil {
		log.Printf("Concurrent query failed: %v", err)
	} else {
		log.Printf("✓ Concurrent query returned %d users", len(concurrentUsers))
	}

	// 7. 删除用户
	log.Println("\n=== 7. Delete User ===")
	if err := DeleteUser(db, id); err != nil {
		log.Printf("Delete user failed: %v", err)
	} else {
		log.Println("✓ User deleted successfully")
	}

	log.Println("\n=== Demo Completed ===")
}

/*
===========================================
生产环境最佳实践
===========================================

1. 连接池配置：
   - MaxOpenConns: 根据数据库最大连接数设置
   - MaxIdleConns: 通常设置为 MaxOpenConns 的 1/2
   - ConnMaxLifetime: 避免长连接问题

2. 错误处理：
   - 使用 fmt.Errorf 包装错误，保留堆栈信息
   - 区分业务错误和系统错误
   - 记录详细日志便于排查

3. 事务管理：
   - 使用 defer tx.Rollback() 确保回滚
   - 事务尽量短，避免长事务
   - 注意死锁问题

4. 性能优化：
   - 使用 Prepare Statement 批量操作
   - 合理使用索引
   - 避免 N+1 查询问题
   - 使用 goroutine 并发查询

5. 安全性：
   - 使用参数化查询防止 SQL 注入
   - 敏感信息从环境变量读取
   - 限制查询结果数量

6. 监控：
   - db.Stats() 监控连接池状态
   - 记录慢查询日志
   - 设置查询超时

===========================================
Go vs Java 性能对比
===========================================

内存占用：
- Go: ~10MB (单一二进制)
- Java: ~100MB+ (JVM + 应用)

并发处理：
- Go: goroutine 2KB 初始栈，可创建数万个
- Java: Thread 1MB+ 栈，通常数百个

启动时间：
- Go: 毫秒级
- Java: 秒级（JVM 预热）

部署：
- Go: 单一二进制文件
- Java: JAR + JRE 依赖

===========================================
运行前准备
===========================================

1. 安装 MySQL 驱动：
   go get -u github.com/go-sql-driver/mysql

2. 创建数据库：
   CREATE DATABASE testdb CHARACTER SET utf8mb4;

3. 修改 DSN 配置（第 23 行）

4. 运行：
   go run main.go

*/
