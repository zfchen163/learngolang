package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

/*
MySQL CRUD Web 应用
生产级示例：完整的 CRUD 操作 + 前端页面

功能：
1. 数据库连接池管理
2. 完整的 CRUD 操作
3. RESTful API
4. 前端页面（HTML + JavaScript）
5. 错误处理
6. 数据验证

Java 对比：类似 Spring Boot + JPA + Thymeleaf
Go 优势：
1. 轻量级，启动快
2. 并发性能好
3. 代码简洁
*/

// Product 产品模型
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// ProductService 产品服务
type ProductService struct {
	db *sql.DB
}

// NewProductService 创建产品服务
func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{db: db}
}

// CreateProduct 创建产品
func (s *ProductService) CreateProduct(p *Product) error {
	query := `INSERT INTO products (name, description, price, stock) 
			  VALUES (?, ?, ?, ?)`
	result, err := s.db.Exec(query, p.Name, p.Description, p.Price, p.Stock)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = int(id)
	return nil
}

// GetProduct 获取产品
func (s *ProductService) GetProduct(id int) (*Product, error) {
	query := `SELECT id, name, description, price, stock, created_at, updated_at 
			  FROM products WHERE id = ?`
	p := &Product{}
	err := s.db.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// ListProducts 列出产品（分页）
func (s *ProductService) ListProducts(page, pageSize int) ([]Product, int, error) {
	offset := (page - 1) * pageSize
	
	// 获取总数
	var total int
	err := s.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查询列表
	query := `SELECT id, name, description, price, stock, created_at, updated_at 
			  FROM products ORDER BY id DESC LIMIT ? OFFSET ?`
	rows, err := s.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}

	return products, total, nil
}

// UpdateProduct 更新产品
func (s *ProductService) UpdateProduct(id int, p *Product) error {
	query := `UPDATE products SET name=?, description=?, price=?, stock=?, updated_at=NOW() 
			  WHERE id=?`
	_, err := s.db.Exec(query, p.Name, p.Description, p.Price, p.Stock, id)
	return err
}

// DeleteProduct 删除产品
func (s *ProductService) DeleteProduct(id int) error {
	query := `DELETE FROM products WHERE id=?`
	_, err := s.db.Exec(query, id)
	return err
}

// WebHandler Web 处理器
type WebHandler struct {
	service *ProductService
	tmpl    *template.Template
}

// NewWebHandler 创建 Web 处理器
func NewWebHandler(service *ProductService) (*WebHandler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, err
	}
	return &WebHandler{
		service: service,
		tmpl:    tmpl,
	}, nil
}

// IndexPage 首页
func (h *WebHandler) IndexPage(w http.ResponseWriter, r *http.Request) {
	products, _, err := h.service.ListProducts(1, 100)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.tmpl.Execute(w, map[string]interface{}{
		"Products": products,
	})
}

// APIHandler API 处理器
type APIHandler struct {
	service *ProductService
}

// NewAPIHandler 创建 API 处理器
func NewAPIHandler(service *ProductService) *APIHandler {
	return &APIHandler{service: service}
}

// CreateProductAPI 创建产品 API
func (h *APIHandler) CreateProductAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var p Product
	p.Name = r.FormValue("name")
	p.Description = r.FormValue("description")
	p.Price, _ = strconv.ParseFloat(r.FormValue("price"), 64)
	p.Stock, _ = strconv.Atoi(r.FormValue("stock"))

	if err := h.service.CreateProduct(&p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true, "id": %d}`, p.ID)
}

// GetProductAPI 获取产品 API
func (h *APIHandler) GetProductAPI(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	product, err := h.service.GetProduct(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true, "data": {"id": %d, "name": "%s", "description": "%s", "price": %.2f, "stock": %d}}`,
		product.ID, product.Name, product.Description, product.Price, product.Stock)
}

// ListProductsAPI 列出产品 API
func (h *APIHandler) ListProductsAPI(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 {
		pageSize = 10
	}

	products, total, err := h.service.ListProducts(page, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true, "data": %v, "total": %d, "page": %d, "page_size": %d}`,
		products, total, page, pageSize)
}

// UpdateProductAPI 更新产品 API
func (h *APIHandler) UpdateProductAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	var p Product
	p.Name = r.FormValue("name")
	p.Description = r.FormValue("description")
	p.Price, _ = strconv.ParseFloat(r.FormValue("price"), 64)
	p.Stock, _ = strconv.Atoi(r.FormValue("stock"))

	if err := h.service.UpdateProduct(id, &p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true}`)
}

// DeleteProductAPI 删除产品 API
func (h *APIHandler) DeleteProductAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	if err := h.service.DeleteProduct(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true}`)
}

// initDatabase 初始化数据库
func initDatabase(db *sql.DB) error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS products (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10, 2) NOT NULL,
		stock INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_name (name),
		INDEX idx_price (price)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`

	if _, err := db.Exec(createTableSQL); err != nil {
		return err
	}

	// 插入测试数据
	testData := []Product{
		{Name: "笔记本电脑", Description: "高性能笔记本电脑", Price: 5999.00, Stock: 50},
		{Name: "智能手机", Description: "5G智能手机", Price: 3999.00, Stock: 100},
		{Name: "无线耳机", Description: "蓝牙无线耳机", Price: 299.00, Stock: 200},
	}

	for _, p := range testData {
		_, err := db.Exec(
			"INSERT IGNORE INTO products (name, description, price, stock) VALUES (?, ?, ?, ?)",
			p.Name, p.Description, p.Price, p.Stock,
		)
		if err != nil {
			log.Printf("插入测试数据失败: %v", err)
		}
	}

	return nil
}

func main() {
	// 数据库连接
	dsn := "root:password@tcp(localhost:3306)/product_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	defer db.Close()

	// 设置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatalf("数据库连接测试失败: %v", err)
	}

	// 初始化数据库
	if err := initDatabase(db); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 创建服务
	service := NewProductService(db)

	// 创建处理器
	webHandler, err := NewWebHandler(service)
	if err != nil {
		log.Fatalf("创建 Web 处理器失败: %v", err)
	}

	apiHandler := NewAPIHandler(service)

	// 设置路由
	r := mux.NewRouter()

	// Web 页面
	r.HandleFunc("/", webHandler.IndexPage).Methods("GET")

	// API 路由
	api := r.PathPrefix("/api/products").Subrouter()
	api.HandleFunc("", apiHandler.CreateProductAPI).Methods("POST")
	api.HandleFunc("", apiHandler.ListProductsAPI).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", apiHandler.GetProductAPI).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", apiHandler.UpdateProductAPI).Methods("PUT")
	api.HandleFunc("/{id:[0-9]+}", apiHandler.DeleteProductAPI).Methods("DELETE")

	// 静态文件
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 启动服务器
	port := ":8080"
	fmt.Printf("服务器启动在 http://localhost%s\n", port)
	fmt.Println("访问 http://localhost:8080 查看产品管理页面")
	log.Fatal(http.ListenAndServe(port, r))
}

/*
测试方法：

1. 启动 MySQL 数据库：
   docker run -d --name mysql -e MYSQL_ROOT_PASSWORD=password -e MYSQL_DATABASE=product_db -p 3306:3306 mysql:8.0

2. 修改数据库连接信息（如需要）

3. 运行程序：
   go run main.go

4. 访问 http://localhost:8080

5. API 测试：
   # 创建产品
   curl -X POST http://localhost:8080/api/products \
     -d "name=测试产品&description=这是测试&price=99.99&stock=10"

   # 获取产品列表
   curl http://localhost:8080/api/products?page=1&page_size=10

   # 获取单个产品
   curl http://localhost:8080/api/products/1

   # 更新产品
   curl -X PUT http://localhost:8080/api/products/1 \
     -d "name=更新产品&description=已更新&price=199.99&stock=20"

   # 删除产品
   curl -X DELETE http://localhost:8080/api/products/1

安装依赖：
go get github.com/go-sql-driver/mysql
go get github.com/gorilla/mux
*/
