package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

/*
===========================================
Demo 10: Redis 缓存操作（生产级）
===========================================

Go vs Java 优势：
1. 连接池内置：go-redis 自带连接池，Java 需要 Jedis/Lettuce 配置
2. 并发性能：goroutine 处理并发请求，资源占用低
3. Context 超时：原生支持超时控制，避免阻塞
4. 内存占用：Go 应用 ~10MB，Java 应用 ~100MB+

配置说明：
- 修改 Redis 地址、密码
- 调整连接池参数适配实际负载
*/

// ============================================
// 配置参数（生产环境从环境变量读取）
// ============================================

const (
	RedisAddr     = "localhost:6379"
	RedisPassword = ""  // 无密码留空
	RedisDB       = 0   // 使用默认 DB
	PoolSize      = 10  // 连接池大小
	MinIdleConns  = 5   // 最小空闲连接数
	MaxRetries    = 3   // 最大重试次数
	DialTimeout   = 5 * time.Second
	ReadTimeout   = 3 * time.Second
	WriteTimeout  = 3 * time.Second
)

// ============================================
// Redis 客户端初始化
// ============================================

func InitRedis() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:         RedisAddr,
		Password:     RedisPassword,
		DB:           RedisDB,
		PoolSize:     PoolSize,
		MinIdleConns: MinIdleConns,
		MaxRetries:   MaxRetries,
		DialTimeout:  DialTimeout,
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
	})

	// 测试连接
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect Redis: %v", err)
	}

	log.Println("✓ Redis connected successfully")
	return client
}

// ============================================
// 基础操作
// ============================================

// SetKey 设置键值（带过期时间）
func SetKey(client *redis.Client, key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	return client.Set(ctx, key, value, expiration).Err()
}

// GetKey 获取键值
func GetKey(client *redis.Client, key string) (string, error) {
	ctx := context.Background()
	return client.Get(ctx, key).Result()
}

// DeleteKey 删除键
func DeleteKey(client *redis.Client, key string) error {
	ctx := context.Background()
	return client.Del(ctx, key).Err()
}

// Exists 检查键是否存在
func Exists(client *redis.Client, key string) (bool, error) {
	ctx := context.Background()
	count, err := client.Exists(ctx, key).Result()
	return count > 0, err
}

// ============================================
// 分布式锁（Go 优势：简洁实现）
// ============================================

type DistributedLock struct {
	client     *redis.Client
	key        string
	value      string
	expiration time.Duration
}

// NewDistributedLock 创建分布式锁
func NewDistributedLock(client *redis.Client, key string, expiration time.Duration) *DistributedLock {
	return &DistributedLock{
		client:     client,
		key:        key,
		value:      fmt.Sprintf("%d", time.Now().UnixNano()),
		expiration: expiration,
	}
}

// Lock 获取锁
func (l *DistributedLock) Lock(ctx context.Context) (bool, error) {
	// 使用 SET NX EX 原子操作
	return l.client.SetNX(ctx, l.key, l.value, l.expiration).Result()
}

// Unlock 释放锁（使用 Lua 脚本保证原子性）
func (l *DistributedLock) Unlock(ctx context.Context) error {
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`
	return l.client.Eval(ctx, script, []string{l.key}, l.value).Err()
}

// TryLockWithRetry 带重试的加锁
func (l *DistributedLock) TryLockWithRetry(ctx context.Context, maxRetries int, retryInterval time.Duration) (bool, error) {
	for i := 0; i < maxRetries; i++ {
		locked, err := l.Lock(ctx)
		if err != nil {
			return false, err
		}
		if locked {
			return true, nil
		}
		time.Sleep(retryInterval)
	}
	return false, nil
}

// ============================================
// 缓存模式
// ============================================

// CacheAside Cache-Aside 模式
func CacheAside(client *redis.Client, key string, ttl time.Duration, loader func() (string, error)) (string, error) {
	ctx := context.Background()

	// 1. 先查缓存
	val, err := client.Get(ctx, key).Result()
	if err == nil {
		log.Printf("✓ Cache hit: %s", key)
		return val, nil
	}

	// 2. 缓存未命中，从数据源加载
	if err == redis.Nil {
		log.Printf("✗ Cache miss: %s, loading from source", key)
		val, err := loader()
		if err != nil {
			return "", fmt.Errorf("load data failed: %w", err)
		}

		// 3. 写入缓存
		if err := client.Set(ctx, key, val, ttl).Err(); err != nil {
			log.Printf("Warning: set cache failed: %v", err)
		}

		return val, nil
	}

	return "", fmt.Errorf("get cache failed: %w", err)
}

// ============================================
// 计数器（原子操作）
// ============================================

// IncrCounter 递增计数器
func IncrCounter(client *redis.Client, key string) (int64, error) {
	ctx := context.Background()
	return client.Incr(ctx, key).Result()
}

// DecrCounter 递减计数器
func DecrCounter(client *redis.Client, key string) (int64, error) {
	ctx := context.Background()
	return client.Decr(ctx, key).Result()
}

// IncrByFloat 浮点数递增
func IncrByFloat(client *redis.Client, key string, value float64) (float64, error) {
	ctx := context.Background()
	return client.IncrByFloat(ctx, key, value).Result()
}

// ============================================
// 限流器（令牌桶算法）
// ============================================

type RateLimiter struct {
	client   *redis.Client
	key      string
	limit    int           // 限流阈值
	window   time.Duration // 时间窗口
}

// NewRateLimiter 创建限流器
func NewRateLimiter(client *redis.Client, key string, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		client: client,
		key:    key,
		limit:  limit,
		window: window,
	}
}

// Allow 检查是否允许请求（滑动窗口）
func (r *RateLimiter) Allow(ctx context.Context) (bool, error) {
	now := time.Now().UnixNano()
	windowStart := now - r.window.Nanoseconds()

	pipe := r.client.Pipeline()

	// 删除过期记录
	pipe.ZRemRangeByScore(ctx, r.key, "0", fmt.Sprintf("%d", windowStart))

	// 统计当前窗口内的请求数
	pipe.ZCard(ctx, r.key)

	// 添加当前请求
	pipe.ZAdd(ctx, r.key, redis.Z{Score: float64(now), Member: now})

	// 设置过期时间
	pipe.Expire(ctx, r.key, r.window)

	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	// 获取当前请求数
	count := cmds[1].(*redis.IntCmd).Val()

	return count < int64(r.limit), nil
}

// ============================================
// 列表操作（队列）
// ============================================

// PushToQueue 推入队列（右侧）
func PushToQueue(client *redis.Client, key string, values ...interface{}) error {
	ctx := context.Background()
	return client.RPush(ctx, key, values...).Err()
}

// PopFromQueue 从队列弹出（左侧）
func PopFromQueue(client *redis.Client, key string) (string, error) {
	ctx := context.Background()
	return client.LPop(ctx, key).Result()
}

// BlockingPopFromQueue 阻塞式弹出
func BlockingPopFromQueue(client *redis.Client, key string, timeout time.Duration) (string, error) {
	ctx := context.Background()
	result, err := client.BLPop(ctx, timeout, key).Result()
	if err != nil {
		return "", err
	}
	if len(result) < 2 {
		return "", fmt.Errorf("invalid result")
	}
	return result[1], nil
}

// ============================================
// 哈希操作
// ============================================

// SetHash 设置哈希字段
func SetHash(client *redis.Client, key string, field string, value interface{}) error {
	ctx := context.Background()
	return client.HSet(ctx, key, field, value).Err()
}

// GetHash 获取哈希字段
func GetHash(client *redis.Client, key string, field string) (string, error) {
	ctx := context.Background()
	return client.HGet(ctx, key, field).Result()
}

// GetAllHash 获取所有哈希字段
func GetAllHash(client *redis.Client, key string) (map[string]string, error) {
	ctx := context.Background()
	return client.HGetAll(ctx, key).Result()
}

// ============================================
// 集合操作
// ============================================

// AddToSet 添加到集合
func AddToSet(client *redis.Client, key string, members ...interface{}) error {
	ctx := context.Background()
	return client.SAdd(ctx, key, members...).Err()
}

// IsMemberOfSet 检查是否是集合成员
func IsMemberOfSet(client *redis.Client, key string, member interface{}) (bool, error) {
	ctx := context.Background()
	return client.SIsMember(ctx, key, member).Result()
}

// GetSetMembers 获取集合所有成员
func GetSetMembers(client *redis.Client, key string) ([]string, error) {
	ctx := context.Background()
	return client.SMembers(ctx, key).Result()
}

// ============================================
// 有序集合操作（排行榜）
// ============================================

// AddToLeaderboard 添加到排行榜
func AddToLeaderboard(client *redis.Client, key string, score float64, member string) error {
	ctx := context.Background()
	return client.ZAdd(ctx, key, redis.Z{Score: score, Member: member}).Err()
}

// GetTopN 获取排行榜前 N 名
func GetTopN(client *redis.Client, key string, n int64) ([]redis.Z, error) {
	ctx := context.Background()
	return client.ZRevRangeWithScores(ctx, key, 0, n-1).Result()
}

// GetRank 获取排名（从 0 开始）
func GetRank(client *redis.Client, key string, member string) (int64, error) {
	ctx := context.Background()
	return client.ZRevRank(ctx, key, member).Result()
}

// ============================================
// 主函数演示
// ============================================

func main() {
	// 初始化 Redis 客户端
	client := InitRedis()
	defer client.Close()

	ctx := context.Background()

	// 1. 基础操作
	log.Println("\n=== 1. Basic Operations ===")
	if err := SetKey(client, "user:1:name", "Alice", 10*time.Minute); err != nil {
		log.Printf("Set key failed: %v", err)
	} else {
		log.Println("✓ Key set successfully")
	}

	if val, err := GetKey(client, "user:1:name"); err != nil {
		log.Printf("Get key failed: %v", err)
	} else {
		log.Printf("✓ Value: %s", val)
	}

	// 2. 分布式锁
	log.Println("\n=== 2. Distributed Lock ===")
	lock := NewDistributedLock(client, "resource:lock", 10*time.Second)

	locked, err := lock.Lock(ctx)
	if err != nil {
		log.Printf("Lock failed: %v", err)
	} else if locked {
		log.Println("✓ Lock acquired")

		// 模拟业务处理
		time.Sleep(1 * time.Second)

		if err := lock.Unlock(ctx); err != nil {
			log.Printf("Unlock failed: %v", err)
		} else {
			log.Println("✓ Lock released")
		}
	} else {
		log.Println("✗ Failed to acquire lock")
	}

	// 3. Cache-Aside 模式
	log.Println("\n=== 3. Cache-Aside Pattern ===")
	loader := func() (string, error) {
		// 模拟从数据库加载
		time.Sleep(100 * time.Millisecond)
		return "Data from database", nil
	}

	val, err := CacheAside(client, "cache:user:1", 5*time.Minute, loader)
	if err != nil {
		log.Printf("Cache aside failed: %v", err)
	} else {
		log.Printf("✓ Value: %s", val)
	}

	// 再次查询（命中缓存）
	val, _ = CacheAside(client, "cache:user:1", 5*time.Minute, loader)
	log.Printf("✓ Value: %s", val)

	// 4. 计数器
	log.Println("\n=== 4. Counter ===")
	for i := 0; i < 5; i++ {
		count, err := IncrCounter(client, "page:views")
		if err != nil {
			log.Printf("Incr failed: %v", err)
		} else {
			log.Printf("✓ Page views: %d", count)
		}
	}

	// 5. 限流器
	log.Println("\n=== 5. Rate Limiter ===")
	limiter := NewRateLimiter(client, "api:limit", 3, 10*time.Second)

	for i := 0; i < 5; i++ {
		allowed, err := limiter.Allow(ctx)
		if err != nil {
			log.Printf("Rate limiter error: %v", err)
		} else if allowed {
			log.Printf("✓ Request %d: allowed", i+1)
		} else {
			log.Printf("✗ Request %d: rate limited", i+1)
		}
	}

	// 6. 队列操作
	log.Println("\n=== 6. Queue Operations ===")
	if err := PushToQueue(client, "task:queue", "task1", "task2", "task3"); err != nil {
		log.Printf("Push to queue failed: %v", err)
	} else {
		log.Println("✓ Tasks pushed to queue")
	}

	for i := 0; i < 3; i++ {
		task, err := PopFromQueue(client, "task:queue")
		if err != nil {
			log.Printf("Pop from queue failed: %v", err)
		} else {
			log.Printf("✓ Popped task: %s", task)
		}
	}

	// 7. 哈希操作
	log.Println("\n=== 7. Hash Operations ===")
	if err := SetHash(client, "user:1", "name", "Alice"); err != nil {
		log.Printf("Set hash failed: %v", err)
	}
	if err := SetHash(client, "user:1", "age", "30"); err != nil {
		log.Printf("Set hash failed: %v", err)
	}

	if user, err := GetAllHash(client, "user:1"); err != nil {
		log.Printf("Get hash failed: %v", err)
	} else {
		log.Printf("✓ User: %v", user)
	}

	// 8. 排行榜
	log.Println("\n=== 8. Leaderboard ===")
	AddToLeaderboard(client, "game:scores", 100, "Alice")
	AddToLeaderboard(client, "game:scores", 200, "Bob")
	AddToLeaderboard(client, "game:scores", 150, "Charlie")

	topPlayers, err := GetTopN(client, "game:scores", 3)
	if err != nil {
		log.Printf("Get top players failed: %v", err)
	} else {
		log.Println("✓ Top 3 players:")
		for i, player := range topPlayers {
			log.Printf("  %d. %s: %.0f", i+1, player.Member, player.Score)
		}
	}

	log.Println("\n=== Demo Completed ===")
}

/*
===========================================
生产环境最佳实践
===========================================

1. 连接池配置：
   - PoolSize: 根据并发量设置（通常 10-100）
   - MinIdleConns: 保持最小连接数，减少延迟
   - 设置合理的超时时间

2. 错误处理：
   - 区分 redis.Nil（键不存在）和其他错误
   - 使用 context.Context 控制超时
   - 记录详细日志

3. 分布式锁：
   - 使用 Lua 脚本保证原子性
   - 设置合理的过期时间
   - 考虑锁续期（Redlock 算法）

4. 缓存策略：
   - Cache-Aside: 适合读多写少
   - Write-Through: 适合写多读多
   - Write-Behind: 适合写多读少
   - 设置合理的 TTL，避免缓存雪崩

5. 性能优化：
   - 使用 Pipeline 批量操作
   - 避免大 key（超过 10KB）
   - 使用 Hash 存储对象
   - 合理使用数据结构

6. 监控：
   - 监控连接池状态
   - 监控命令执行时间
   - 监控内存使用
   - 设置慢查询日志

===========================================
Go vs Java 性能对比
===========================================

内存占用：
- Go + go-redis: ~15MB
- Java + Jedis: ~120MB+

并发性能：
- Go: goroutine 轻量级，可处理数万并发
- Java: Thread 重量级，通常数百并发

响应时间：
- Go: 纳秒级上下文切换
- Java: 微秒级线程切换

部署：
- Go: 单一二进制文件
- Java: JAR + JRE 依赖

===========================================
运行前准备
===========================================

1. 安装 Redis：
   brew install redis  (macOS)
   apt install redis   (Linux)

2. 启动 Redis：
   redis-server

3. 安装 go-redis：
   go get github.com/redis/go-redis/v9

4. 修改配置（第 25-34 行）

5. 运行：
   go run main.go

*/
