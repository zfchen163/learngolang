package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

/*
===========================================
Demo 14: 文件处理（生产级）
===========================================

Go vs Java 优势：
1. 标准库强大：encoding/csv, encoding/json, encoding/xml 内置
2. 并发处理：goroutine 并发读取大文件
3. 内存效率：流式处理，不需要一次性加载
4. 性能：处理速度快，资源占用低

应用场景：
- 数据导入导出
- 日志文件解析
- 配置文件读取
- 批量数据处理
*/

// ============================================
// 配置参数
// ============================================

const (
	DSN       = "root:password@tcp(127.0.0.1:3306)/testdb?parseTime=true&charset=utf8mb4"
	BatchSize = 1000 // 批量插入大小
)

// ============================================
// 数据模型
// ============================================

type Product struct {
	ID          int64   `json:"id" csv:"id" xml:"id"`
	Name        string  `json:"name" csv:"name" xml:"name"`
	Price       float64 `json:"price" csv:"price" xml:"price"`
	Stock       int     `json:"stock" csv:"stock" xml:"stock"`
	Category    string  `json:"category" csv:"category" xml:"category"`
	Description string  `json:"description" csv:"description" xml:"description"`
}

type ProductList struct {
	XMLName  xml.Name   `xml:"products"`
	Products []*Product `xml:"product"`
}

// ============================================
// CSV 文件处理
// ============================================

// ReadCSV 读取 CSV 文件
func ReadCSV(filename string) ([]*Product, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open file failed: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	// 读取表头
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read headers failed: %w", err)
	}
	
	log.Printf("CSV Headers: %v", headers)

	var products []*Product
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read record failed: %w", err)
		}

		// 解析记录
		product := &Product{}
		fmt.Sscanf(record[0], "%d", &product.ID)
		product.Name = record[1]
		fmt.Sscanf(record[2], "%f", &product.Price)
		fmt.Sscanf(record[3], "%d", &product.Stock)
		product.Category = record[4]
		product.Description = record[5]

		products = append(products, product)
	}

	return products, nil
}

// WriteCSV 写入 CSV 文件
func WriteCSV(filename string, products []*Product) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create file failed: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头
	headers := []string{"id", "name", "price", "stock", "category", "description"}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("write headers failed: %w", err)
	}

	// 写入数据
	for _, product := range products {
		record := []string{
			fmt.Sprintf("%d", product.ID),
			product.Name,
			fmt.Sprintf("%.2f", product.Price),
			fmt.Sprintf("%d", product.Stock),
			product.Category,
			product.Description,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write record failed: %w", err)
		}
	}

	return nil
}

// ============================================
// JSON 文件处理
// ============================================

// ReadJSON 读取 JSON 文件
func ReadJSON(filename string) ([]*Product, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open file failed: %w", err)
	}
	defer file.Close()

	var products []*Product
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&products); err != nil {
		return nil, fmt.Errorf("decode json failed: %w", err)
	}

	return products, nil
}

// WriteJSON 写入 JSON 文件
func WriteJSON(filename string, products []*Product) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create file failed: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(products); err != nil {
		return fmt.Errorf("encode json failed: %w", err)
	}

	return nil
}

// ============================================
// XML 文件处理
// ============================================

// ReadXML 读取 XML 文件
func ReadXML(filename string) ([]*Product, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open file failed: %w", err)
	}
	defer file.Close()

	var productList ProductList
	decoder := xml.NewDecoder(file)
	if err := decoder.Decode(&productList); err != nil {
		return nil, fmt.Errorf("decode xml failed: %w", err)
	}

	return productList.Products, nil
}

// WriteXML 写入 XML 文件
func WriteXML(filename string, products []*Product) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create file failed: %w", err)
	}
	defer file.Close()

	productList := ProductList{Products: products}

	encoder := xml.NewEncoder(file)
	encoder.Indent("", "  ")
	
	// 写入 XML 声明
	file.WriteString(xml.Header)
	
	if err := encoder.Encode(productList); err != nil {
		return fmt.Errorf("encode xml failed: %w", err)
	}

	return nil
}

// ============================================
// 批量导入数据库
// ============================================

func BatchInsertToDB(db *sql.DB, products []*Product) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO products (name, price, stock, category, description) 
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare statement failed: %w", err)
	}
	defer stmt.Close()

	for i, product := range products {
		_, err := stmt.Exec(
			product.Name,
			product.Price,
			product.Stock,
			product.Category,
			product.Description,
		)
		if err != nil {
			return fmt.Errorf("insert product %d failed: %w", i, err)
		}

		// 每 BatchSize 条提交一次
		if (i+1)%BatchSize == 0 {
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("commit batch failed: %w", err)
			}
			log.Printf("✓ Inserted %d products", i+1)
			
			// 开始新事务
			tx, err = db.Begin()
			if err != nil {
				return fmt.Errorf("begin new transaction failed: %w", err)
			}
			defer tx.Rollback()
			
			stmt, err = tx.Prepare(`
				INSERT INTO products (name, price, stock, category, description) 
				VALUES (?, ?, ?, ?, ?)
			`)
			if err != nil {
				return fmt.Errorf("prepare new statement failed: %w", err)
			}
			defer stmt.Close()
		}
	}

	// 提交剩余数据
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit final batch failed: %w", err)
	}

	return nil
}

// ============================================
// 大文件流式处理（Go 优势）
// ============================================

// ProcessLargeCSV 流式处理大 CSV 文件
func ProcessLargeCSV(filename string, processor func(*Product) error) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("open file failed: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	// 跳过表头
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("read headers failed: %w", err)
	}

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read record failed: %w", err)
		}

		product := &Product{}
		fmt.Sscanf(record[0], "%d", &product.ID)
		product.Name = record[1]
		fmt.Sscanf(record[2], "%f", &product.Price)
		fmt.Sscanf(record[3], "%d", &product.Stock)
		product.Category = record[4]
		product.Description = record[5]

		// 处理每一行（流式处理，不占用大量内存）
		if err := processor(product); err != nil {
			return fmt.Errorf("process product failed: %w", err)
		}

		count++
		if count%10000 == 0 {
			log.Printf("Processed %d records", count)
		}
	}

	log.Printf("✓ Total processed: %d records", count)
	return nil
}

// ============================================
// 并发文件处理（Go 优势）
// ============================================

// ConcurrentProcessFiles 并发处理多个文件
func ConcurrentProcessFiles(files []string) error {
	type result struct {
		file  string
		count int
		err   error
	}

	results := make(chan result, len(files))

	// 并发处理每个文件
	for _, file := range files {
		go func(filename string) {
			count := 0
			err := ProcessLargeCSV(filename, func(p *Product) error {
				count++
				return nil
			})
			results <- result{file: filename, count: count, err: err}
		}(file)
	}

	// 收集结果
	for i := 0; i < len(files); i++ {
		res := <-results
		if res.err != nil {
			log.Printf("✗ %s: %v", res.file, res.err)
		} else {
			log.Printf("✓ %s: %d records", res.file, res.count)
		}
	}

	return nil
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
	CREATE TABLE IF NOT EXISTS products (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(200) NOT NULL,
		price DECIMAL(10,2) NOT NULL,
		stock INT NOT NULL,
		category VARCHAR(100) NOT NULL,
		description TEXT,
		INDEX idx_category (category)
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

func GenerateTestData() []*Product {
	products := []*Product{
		{ID: 1, Name: "iPhone 15 Pro", Price: 7999.00, Stock: 100, Category: "手机", Description: "苹果旗舰手机"},
		{ID: 2, Name: "MacBook Pro", Price: 12999.00, Stock: 50, Category: "电脑", Description: "专业笔记本电脑"},
		{ID: 3, Name: "AirPods Pro", Price: 1999.00, Stock: 200, Category: "耳机", Description: "无线降噪耳机"},
		{ID: 4, Name: "iPad Air", Price: 4799.00, Stock: 80, Category: "平板", Description: "轻薄平板电脑"},
		{ID: 5, Name: "Apple Watch", Price: 2999.00, Stock: 150, Category: "手表", Description: "智能手表"},
	}
	return products
}

// ============================================
// 主函数
// ============================================

func main() {
	log.Println("=== Go 文件处理示例 ===")

	// 生成测试数据
	products := GenerateTestData()

	// 1. CSV 文件处理
	log.Println("\n=== 1. CSV 文件处理 ===")
	if err := WriteCSV("products.csv", products); err != nil {
		log.Printf("Write CSV failed: %v", err)
	} else {
		log.Println("✓ CSV file created: products.csv")
	}

	readProducts, err := ReadCSV("products.csv")
	if err != nil {
		log.Printf("Read CSV failed: %v", err)
	} else {
		log.Printf("✓ Read %d products from CSV", len(readProducts))
	}

	// 2. JSON 文件处理
	log.Println("\n=== 2. JSON 文件处理 ===")
	if err := WriteJSON("products.json", products); err != nil {
		log.Printf("Write JSON failed: %v", err)
	} else {
		log.Println("✓ JSON file created: products.json")
	}

	jsonProducts, err := ReadJSON("products.json")
	if err != nil {
		log.Printf("Read JSON failed: %v", err)
	} else {
		log.Printf("✓ Read %d products from JSON", len(jsonProducts))
	}

	// 3. XML 文件处理
	log.Println("\n=== 3. XML 文件处理 ===")
	if err := WriteXML("products.xml", products); err != nil {
		log.Printf("Write XML failed: %v", err)
	} else {
		log.Println("✓ XML file created: products.xml")
	}

	xmlProducts, err := ReadXML("products.xml")
	if err != nil {
		log.Printf("Read XML failed: %v", err)
	} else {
		log.Printf("✓ Read %d products from XML", len(xmlProducts))
	}

	// 4. 批量导入数据库
	log.Println("\n=== 4. 批量导入数据库 ===")
	db, err := InitDB()
	if err != nil {
		log.Printf("Init database failed: %v", err)
	} else {
		defer db.Close()

		start := time.Now()
		if err := BatchInsertToDB(db, products); err != nil {
			log.Printf("Batch insert failed: %v", err)
		} else {
			duration := time.Since(start)
			log.Printf("✓ Inserted %d products in %v", len(products), duration)
		}
	}

	// 5. 流式处理大文件
	log.Println("\n=== 5. 流式处理大文件 ===")
	err = ProcessLargeCSV("products.csv", func(p *Product) error {
		// 处理每一行（这里只是打印）
		// 实际应用中可以：验证、转换、入库等
		return nil
	})
	if err != nil {
		log.Printf("Process large CSV failed: %v", err)
	}

	log.Println("\n=== Demo Completed ===")
	log.Println("生成的文件：products.csv, products.json, products.xml")
}

/*
===========================================
生产环境最佳实践
===========================================

1. 大文件处理：
   - 使用流式处理，避免一次性加载
   - 分批处理，控制内存占用
   - 使用 goroutine 并发处理

2. 错误处理：
   - 记录详细错误信息
   - 事务回滚
   - 断点续传

3. 性能优化：
   - 批量插入（BatchSize）
   - 使用 Prepared Statement
   - 并发处理多个文件

4. 数据验证：
   - 格式验证
   - 业务规则验证
   - 重复数据检查

===========================================
Go vs Java 性能对比
===========================================

文件读取速度：
- Go: 流式处理，内存占用低
- Java: BufferedReader，需要更多内存

并发处理：
- Go: goroutine 轻量级，可并发处理数千个文件
- Java: Thread 重量级，通常数百个

内存占用：
- Go: ~20MB（处理 1GB 文件）
- Java: ~100MB+（处理 1GB 文件）

编码支持：
- Go: 标准库内置 CSV/JSON/XML
- Java: 需要第三方库（Jackson/Gson）

===========================================
运行前准备
===========================================

1. 安装依赖：
   go get github.com/go-sql-driver/mysql

2. 运行：
   go run main.go

3. 查看生成的文件：
   cat products.csv
   cat products.json
   cat products.xml

4. 测试大文件处理：
   # 生成大文件测试
   for i in {1..100000}; do
     echo "$i,Product$i,99.99,100,Category,Description" >> large.csv
   done

*/
