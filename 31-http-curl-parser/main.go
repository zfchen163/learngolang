package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

/*
HTTP Curl 请求解析器
生产级示例：解析 curl 命令并执行 HTTP 请求

功能：
1. 解析 curl 命令字符串
2. 提取 HTTP 方法、URL、Headers、Body
3. 执行 HTTP 请求
4. 显示响应结果
5. 前端页面展示

Java 对比：类似 Postman/Insomnia 的功能
Go 优势：
1. 标准库支持完善
2. 并发性能好
3. 代码简洁
*/

// CurlRequest Curl 请求结构
type CurlRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// CurlResponse HTTP 响应结构
type CurlResponse struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Time       string            `json:"time"`
}

// ParseCurlCommand 解析 curl 命令
func ParseCurlCommand(curlCmd string) (*CurlRequest, error) {
	req := &CurlRequest{
		Method:  "GET",
		Headers: make(map[string]string),
	}

	lines := strings.Split(curlCmd, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 解析 -X 方法
		if strings.Contains(line, "-X") {
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "-X" && i+1 < len(parts) {
					req.Method = strings.ToUpper(parts[i+1])
					break
				}
			}
		}

		// 解析 -H Header
		if strings.Contains(line, "-H") {
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "-H" && i+1 < len(parts) {
					header := parts[i+1]
					header = strings.Trim(header, `"'`)
					kv := strings.SplitN(header, ":", 2)
					if len(kv) == 2 {
						req.Headers[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
					}
					break
				}
			}
		}

		// 解析 -d Body
		if strings.Contains(line, "-d") {
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "-d" && i+1 < len(parts) {
					req.Body = strings.Trim(parts[i+1], `"'`)
					break
				}
			}
		}

		// 解析 URL（最后一个参数通常是 URL）
		if strings.HasPrefix(line, "curl") || strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") {
			parts := strings.Fields(line)
			for _, part := range parts {
				if strings.HasPrefix(part, "http://") || strings.HasPrefix(part, "https://") {
					req.URL = strings.Trim(part, `"'`)
					break
				}
			}
		}
	}

	if req.URL == "" {
		return nil, fmt.Errorf("未找到 URL")
	}

	return req, nil
}

// ExecuteRequest 执行 HTTP 请求
func ExecuteRequest(req *CurlRequest) (*CurlResponse, error) {
	start := time.Now()

	// 创建请求
	httpReq, err := http.NewRequest(req.Method, req.URL, strings.NewReader(req.Body))
	if err != nil {
		return nil, err
	}

	// 设置 Headers
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	// 如果没有 Content-Type，根据 Body 设置
	if req.Body != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	// 执行请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应体
	bodyBytes := make([]byte, 0)
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			bodyBytes = append(bodyBytes, buf[:n]...)
		}
		if err != nil {
			break
		}
	}

	// 构建响应
	response := &CurlResponse{
		StatusCode: resp.StatusCode,
		Headers:    make(map[string]string),
		Body:       string(bodyBytes),
		Time:       time.Since(start).String(),
	}

	for k, v := range resp.Header {
		if len(v) > 0 {
			response.Headers[k] = v[0]
		}
	}

	return response, nil
}

// WebHandler Web 处理器
type WebHandler struct {
	tmpl *template.Template
}

// NewWebHandler 创建 Web 处理器
func NewWebHandler() (*WebHandler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, err
	}
	return &WebHandler{tmpl: tmpl}, nil
}

// IndexPage 首页
func (h *WebHandler) IndexPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.Execute(w, nil)
}

// ParseAndExecuteAPI 解析并执行 API
func (h *WebHandler) ParseAndExecuteAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		CurlCommand string `json:"curl_command"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 解析 curl 命令
	curlReq, err := ParseCurlCommand(request.CurlCommand)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// 执行请求
	response, err := ExecuteRequest(curlReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// 返回结果
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"request":  curlReq,
		"response": response,
	})
}

func main() {
	// 创建处理器
	handler, err := NewWebHandler()
	if err != nil {
		log.Fatalf("创建处理器失败: %v", err)
	}

	// 设置路由
	r := mux.NewRouter()
	r.HandleFunc("/", handler.IndexPage).Methods("GET")
	r.HandleFunc("/api/execute", handler.ParseAndExecuteAPI).Methods("POST")

	// 静态文件
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 启动服务器
	port := ":8080"
	fmt.Printf("服务器启动在 http://localhost%s\n", port)
	fmt.Println("访问 http://localhost:8080 使用 curl 解析器")
	log.Fatal(http.ListenAndServe(port, r))
}

/*
测试方法：

1. 运行程序：
   go run main.go

2. 访问 http://localhost:8080

3. 测试 curl 命令示例：
   curl -X GET https://httpbin.org/get
   
   curl -X POST https://httpbin.org/post \
     -H "Content-Type: application/json" \
     -d '{"name":"test","value":123}'

4. API 测试：
   curl -X POST http://localhost:8080/api/execute \
     -H "Content-Type: application/json" \
     -d '{"curl_command":"curl -X GET https://httpbin.org/get"}'

安装依赖：
go get github.com/gorilla/mux
*/
