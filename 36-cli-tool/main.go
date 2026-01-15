package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
)

/*
命令行工具（CLI）
生产级示例：功能完整的 CLI 工具

功能：
1. 多子命令支持
2. 配置文件管理
3. 日志输出
4. 错误处理
5. 帮助信息

Java 对比：类似 Apache Commons CLI
Go 优势：
1. flag 包简单易用
2. 第三方库丰富（cobra）
3. 编译成单个二进制文件
*/

// Config 配置结构
type Config struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Verbose  bool   `json:"verbose"`
}

// App CLI 应用
type App struct {
	config *Config
}

// NewApp 创建应用
func NewApp() *App {
	return &App{
		config: &Config{
			Host:     "localhost",
			Port:     8080,
			Username: "admin",
			Verbose:  false,
		},
	}
}

// LoadConfig 加载配置
func (a *App) LoadConfig(configFile string) error {
	if configFile == "" {
		return nil
	}

	data, err := ioutil.ReadFile(configFile)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, a.config)
}

// SaveConfig 保存配置
func (a *App) SaveConfig(configFile string) error {
	data, err := json.MarshalIndent(a.config, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(configFile, data, 0644)
}

// RunCommand 运行命令
func (a *App) RunCommand(cmd string, args []string) error {
	switch cmd {
	case "hello":
		return a.cmdHello(args)
	case "config":
		return a.cmdConfig(args)
	case "process":
		return a.cmdProcess(args)
	default:
		return fmt.Errorf("未知命令: %s", cmd)
	}
}

// cmdHello Hello 命令
func (a *App) cmdHello(args []string) error {
	name := "World"
	if len(args) > 0 {
		name = strings.Join(args, " ")
	}
	fmt.Printf("Hello, %s!\n", name)
	return nil
}

// cmdConfig 配置命令
func (a *App) cmdConfig(args []string) error {
	if len(args) == 0 {
		// 显示配置
		fmt.Printf("当前配置:\n")
		fmt.Printf("  Host: %s\n", a.config.Host)
		fmt.Printf("  Port: %d\n", a.config.Port)
		fmt.Printf("  Username: %s\n", a.config.Username)
		fmt.Printf("  Verbose: %v\n", a.config.Verbose)
		return nil
	}

	// 设置配置
	key := args[0]
	if len(args) < 2 {
		return fmt.Errorf("缺少值")
	}
	value := args[1]

	switch key {
	case "host":
		a.config.Host = value
	case "port":
		fmt.Sscanf(value, "%d", &a.config.Port)
	case "username":
		a.config.Username = value
	case "verbose":
		a.config.Verbose = (value == "true")
	default:
		return fmt.Errorf("未知配置项: %s", key)
	}

	fmt.Printf("配置已更新: %s = %s\n", key, value)
	return nil
}

// cmdProcess 处理命令
func (a *App) cmdProcess(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("缺少文件路径")
	}

	filePath := args[0]
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}

	if a.config.Verbose {
		fmt.Printf("处理文件: %s\n", filePath)
		fmt.Printf("文件大小: %d 字节\n", len(data))
	}

	// 处理逻辑
	lines := strings.Split(string(data), "\n")
	fmt.Printf("文件行数: %d\n", len(lines))

	return nil
}

func main() {
	var (
		configFile = flag.String("config", "", "配置文件路径")
		verbose    = flag.Bool("verbose", false, "详细输出")
		help       = flag.Bool("help", false, "显示帮助")
	)

	flag.Parse()

	if *help {
		printUsage()
		return
	}

	app := NewApp()

	// 加载配置
	if *configFile != "" {
		if err := app.LoadConfig(*configFile); err != nil {
			log.Printf("加载配置失败: %v", err)
		}
	}

	app.config.Verbose = *verbose

	// 获取命令和参数
	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		return
	}

	cmd := args[0]
	cmdArgs := args[1:]

	// 运行命令
	if err := app.RunCommand(cmd, cmdArgs); err != nil {
		log.Fatal(err)
	}

	// 保存配置
	if *configFile != "" {
		app.SaveConfig(*configFile)
	}
}

func printUsage() {
	fmt.Println("CLI 工具使用说明:")
	fmt.Println("")
	fmt.Println("用法:")
	fmt.Println("  cli-tool [选项] <命令> [参数...]")
	fmt.Println("")
	fmt.Println("命令:")
	fmt.Println("  hello [名字]            - 打招呼")
	fmt.Println("  config [key] [value]   - 配置管理")
	fmt.Println("  process <文件>         - 处理文件")
	fmt.Println("")
	fmt.Println("选项:")
	fmt.Println("  -config <文件>         - 配置文件路径")
	fmt.Println("  -verbose               - 详细输出")
	fmt.Println("  -help                  - 显示帮助")
	fmt.Println("")
	fmt.Println("示例:")
	fmt.Println("  cli-tool hello World")
	fmt.Println("  cli-tool config host localhost")
	fmt.Println("  cli-tool process data.txt")
	fmt.Println("  cli-tool -config config.json config")
}

/*
测试方法：

1. 编译：
   go build -o cli-tool main.go

2. 运行命令：
   ./cli-tool hello World
   ./cli-tool config host localhost
   ./cli-tool config port 9090
   ./cli-tool -config config.json config
   ./cli-tool -verbose process data.txt

3. 配置文件示例（config.json）：
   {
     "host": "localhost",
     "port": 8080,
     "username": "admin",
     "verbose": true
   }

安装依赖：
无需外部依赖，使用标准库
*/
