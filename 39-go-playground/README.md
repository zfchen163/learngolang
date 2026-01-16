# Go 交互式学习平台

一个功能完整的 Go 语言在线学习平台，支持在线编写、运行和学习 Go 代码。

## ✨ 功能特性

- 🎨 **代码编辑器**：基于 CodeMirror 的专业代码编辑器
  - 语法高亮
  - 自动补全
  - 括号匹配
  - 代码折叠

- ▶️ **在线运行**：实时编译和执行 Go 代码
  - 10秒执行超时保护
  - 完整的错误信息
  - 执行时间统计

- 📚 **示例代码库**：内置10+个精选示例
  - 基础语法
  - 并发编程
  - 接口和结构体
  - 错误处理

- 🛠️ **实用工具**
  - 代码格式化 (gofmt)
  - 一键清空
  - 代码分享/下载
  - 快捷键支持 (Ctrl/Cmd+Enter 运行)

## 🚀 快速开始

### 1. 安装依赖

```bash
cd 39-go-playground
go mod tidy
```

### 2. 运行服务器

```bash
go run main.go
```

### 3. 访问平台

打开浏览器访问：http://localhost:8080

## 📖 使用说明

### 编写代码

1. 在左侧示例库选择一个示例，或直接在编辑器中编写代码
2. 代码必须包含 `package main` 和 `func main()`

### 运行代码

- 点击"运行代码"按钮
- 或使用快捷键 `Ctrl+Enter` (Mac: `Cmd+Enter`)

### 格式化代码

点击"格式化"按钮，自动使用 `gofmt` 格式化代码

### 分享代码

点击"分享"按钮，将代码下载为 `.go` 文件

## 🎯 示例代码

平台内置了以下类别的示例：

### 基础篇
- Hello World
- 变量与类型
- 循环与条件
- 函数

### 进阶篇
- 切片操作
- 结构体和方法
- 接口
- 错误处理

### 并发篇
- Goroutine
- Channel 通信

## 🔒 安全特性

- 代码执行超时限制（10秒）
- 临时文件自动清理
- 独立的执行环境

## 🛠️ 技术栈

- **后端**: Go + Gorilla Mux
- **前端**: HTML/CSS/JavaScript
- **编辑器**: CodeMirror 5
- **主题**: Monokai

## 📝 API 接口

### POST /api/run
运行 Go 代码

请求体：
```json
{
  "code": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello\")\n}"
}
```

响应：
```json
{
  "output": "Hello\n",
  "error": "",
  "time": "45.23ms"
}
```

### GET /api/examples
获取示例代码列表

### POST /api/format
格式化 Go 代码

## 🎨 自定义

### 修改端口

在 `main.go` 中修改：
```go
port := ":8080" // 改为你想要的端口
```

### 添加示例代码

在 `GetExamples()` 函数中添加新的示例：
```go
{
    Title:       "你的示例标题",
    Description: "示例描述",
    Category:    "分类",
    Code:        `package main...`,
}
```

### 修改超时时间

在 `RunCode()` 函数中修改：
```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
```

## 📄 许可证

MIT License
