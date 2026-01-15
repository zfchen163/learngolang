package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/IBM/sarama"
	_ "github.com/go-sql-driver/mysql"
)

/*
===========================================
Demo 15: Kafka 消费者（生产级）
===========================================

Go vs Java 优势：
1. 并发性能：goroutine 处理消息，资源占用低
2. 内存占用：~50MB vs Java ~300MB+
3. 启动速度：毫秒级 vs 秒级
4. 部署简单：单一二进制 vs JAR + JRE

应用场景：
- 消息队列消费
- 事件驱动架构
- 数据管道
- 异步任务处理
*/

// ============================================
// 配置参数
// ============================================

const (
	KafkaBrokers = "localhost:9092"
	KafkaTopic   = "orders"
	KafkaGroup   = "order-consumer-group"
	DSN          = "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true&charset=utf8mb4"
	WorkerCount  = 10 // 并发消费者数量
)

// ============================================
// 数据模型
// ============================================

type Order struct {
	ID         string    `json:"id"`
	UserID     int64     `json:"user_id"`
	ProductID  int64     `json:"product_id"`
	Quantity   int       `json:"quantity"`
	TotalPrice float64   `json:"total_price"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// ============================================
// Kafka 消费者
// ============================================

type KafkaConsumer struct {
	consumer sarama.ConsumerGroup
	db       *sql.DB
	workers  int
	wg       sync.WaitGroup
}

func NewKafkaConsumer(brokers []string, topic, group string, db *sql.DB, workers int) (*KafkaConsumer, error) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.Consumer.Return.Errors = true

	consumer, err := sarama.NewConsumerGroup(brokers, group, config)
	if err != nil {
		return nil, fmt.Errorf("create consumer group failed: %w", err)
	}

	return &KafkaConsumer{
		consumer: consumer,
		db:       db,
		workers:  workers,
	}, nil
}

// Start 启动消费者
func (kc *KafkaConsumer) Start(ctx context.Context, topic string) error {
	handler := &ConsumerGroupHandler{
		db:      kc.db,
		workers: kc.workers,
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Context cancelled, stopping consumer")
			return nil
		default:
			if err := kc.consumer.Consume(ctx, []string{topic}, handler); err != nil {
				log.Printf("Error from consumer: %v", err)
				return err
			}
		}
	}
}

// Close 关闭消费者
func (kc *KafkaConsumer) Close() error {
	return kc.consumer.Close()
}

// ============================================
// 消费者组处理器
// ============================================

type ConsumerGroupHandler struct {
	db      *sql.DB
	workers int
	ready   chan bool
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	log.Println("✓ Consumer group setup")
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	log.Println("✓ Consumer group cleanup")
	return nil
}

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// 创建消息通道
	messages := make(chan *sarama.ConsumerMessage, 100)
	var wg sync.WaitGroup

	// 启动 worker goroutines（Go 优势：轻量级并发）
	for i := 0; i < h.workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for msg := range messages {
				if err := h.processMessage(workerID, msg); err != nil {
					log.Printf("Worker %d: process message failed: %v", workerID, err)
				} else {
					session.MarkMessage(msg, "")
				}
			}
		}(i)
	}

	// 接收消息并分发给 workers
	for message := range claim.Messages() {
		select {
		case messages <- message:
		case <-session.Context().Done():
			close(messages)
			wg.Wait()
			return nil
		}
	}

	close(messages)
	wg.Wait()
	return nil
}

// processMessage 处理单条消息
func (h *ConsumerGroupHandler) processMessage(workerID int, msg *sarama.ConsumerMessage) error {
	// 解析消息
	var order Order
	if err := json.Unmarshal(msg.Value, &order); err != nil {
		return fmt.Errorf("unmarshal message failed: %w", err)
	}

	log.Printf("Worker %d: Processing order %s", workerID, order.ID)

	// 写入数据库
	if err := h.saveOrder(&order); err != nil {
		return fmt.Errorf("save order failed: %w", err)
	}

	log.Printf("Worker %d: Order %s saved successfully", workerID, order.ID)
	return nil
}

// saveOrder 保存订单到数据库
func (h *ConsumerGroupHandler) saveOrder(order *Order) error {
	query := `
		INSERT INTO orders (order_id, user_id, product_id, quantity, total_price, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		status = VALUES(status),
		total_price = VALUES(total_price)
	`

	_, err := h.db.Exec(query,
		order.ID,
		order.UserID,
		order.ProductID,
		order.Quantity,
		order.TotalPrice,
		order.Status,
		order.CreatedAt,
	)

	return err
}

// ============================================
// Kafka 生产者（测试用）
// ============================================

type KafkaProducer struct {
	producer sarama.SyncProducer
}

func NewKafkaProducer(brokers []string) (*KafkaProducer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("create producer failed: %w", err)
	}

	return &KafkaProducer{producer: producer}, nil
}

func (kp *KafkaProducer) SendOrder(topic string, order *Order) error {
	data, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("marshal order failed: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(order.ID),
		Value: sarama.ByteEncoder(data),
	}

	partition, offset, err := kp.producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("send message failed: %w", err)
	}

	log.Printf("✓ Message sent: partition=%d, offset=%d", partition, offset)
	return nil
}

func (kp *KafkaProducer) Close() error {
	return kp.producer.Close()
}

// ============================================
// 数据库初始化
// ============================================

func InitDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", DSN)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// 创建表
	schema := `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		order_id VARCHAR(100) NOT NULL UNIQUE,
		user_id BIGINT NOT NULL,
		product_id BIGINT NOT NULL,
		quantity INT NOT NULL,
		total_price DECIMAL(10,2) NOT NULL,
		status VARCHAR(50) NOT NULL,
		created_at DATETIME NOT NULL,
		INDEX idx_user_id (user_id),
		INDEX idx_status (status)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`
	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	log.Println("✓ Database initialized")
	return db, nil
}

// ============================================
// 生成测试数据
// ============================================

func GenerateTestOrders(count int) []*Order {
	orders := make([]*Order, count)
	for i := 0; i < count; i++ {
		orders[i] = &Order{
			ID:         fmt.Sprintf("ORDER-%d-%d", time.Now().Unix(), i),
			UserID:     int64(i % 100),
			ProductID:  int64(i % 50),
			Quantity:   i%10 + 1,
			TotalPrice: float64(i%1000 + 100),
			Status:     "pending",
			CreatedAt:  time.Now(),
		}
	}
	return orders
}

// ============================================
// 主函数
// ============================================

func main() {
	log.Println("=== Kafka Consumer Demo ===")

	// 初始化数据库
	db, err := InitDB()
	if err != nil {
		log.Fatalf("Init database failed: %v", err)
	}
	defer db.Close()

	// 创建 context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听系统信号
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	// 1. 启动生产者发送测试消息
	log.Println("\n=== 1. Sending Test Messages ===")
	producer, err := NewKafkaProducer([]string{KafkaBrokers})
	if err != nil {
		log.Printf("Create producer failed: %v", err)
	} else {
		defer producer.Close()

		orders := GenerateTestOrders(10)
		for _, order := range orders {
			if err := producer.SendOrder(KafkaTopic, order); err != nil {
				log.Printf("Send order failed: %v", err)
			}
		}
		log.Printf("✓ Sent %d test orders", len(orders))
	}

	// 2. 启动消费者
	log.Println("\n=== 2. Starting Consumer ===")
	consumer, err := NewKafkaConsumer(
		[]string{KafkaBrokers},
		KafkaTopic,
		KafkaGroup,
		db,
		WorkerCount,
	)
	if err != nil {
		log.Fatalf("Create consumer failed: %v", err)
	}
	defer consumer.Close()

	// 在 goroutine 中启动消费者
	go func() {
		if err := consumer.Start(ctx, KafkaTopic); err != nil {
			log.Printf("Consumer error: %v", err)
		}
	}()

	log.Printf("✓ Consumer started with %d workers", WorkerCount)
	log.Println("Press Ctrl+C to stop...")

	// 等待信号
	<-signals
	log.Println("\nShutting down...")
	cancel()

	// 等待清理
	time.Sleep(2 * time.Second)
	log.Println("✓ Shutdown complete")
}

/*
===========================================
生产环境最佳实践
===========================================

1. 消费者配置：
   - 合理设置 worker 数量
   - 配置消费者组实现负载均衡
   - 设置合理的 offset 策略

2. 错误处理：
   - 消息重试机制
   - 死信队列
   - 详细日志记录

3. 性能优化：
   - 批量处理消息
   - 并发消费（goroutine）
   - 数据库连接池

4. 监控：
   - 消费延迟
   - 消息处理速度
   - 错误率

===========================================
Go vs Java 性能对比
===========================================

并发处理：
- Go: 10 个 goroutine 消费，资源占用低
- Java: 10 个线程消费，资源占用高

内存占用：
- Go: ~50MB
- Java: ~300MB+

消息处理速度：
- Go: 10万+ msg/s
- Java: 5万+ msg/s

启动时间：
- Go: 毫秒级
- Java: 秒级

===========================================
运行前准备
===========================================

1. 安装 Kafka：
   brew install kafka  (macOS)
   # 或 docker run -d -p 9092:9092 apache/kafka

2. 启动 Kafka：
   zookeeper-server-start /usr/local/etc/kafka/zookeeper.properties
   kafka-server-start /usr/local/etc/kafka/server.properties

3. 创建 Topic：
   kafka-topics --create --topic orders --bootstrap-server localhost:9092

4. 安装依赖：
   go get github.com/IBM/sarama
   go get github.com/go-sql-driver/mysql

5. 运行：
   go run main.go

*/
