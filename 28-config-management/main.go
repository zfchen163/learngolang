package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

/*
配置管理（Viper）
Java 对比：类似 Spring Boot @ConfigurationProperties
Go 优势：
1. 支持多种配置格式（JSON/YAML/TOML/ENV）
2. 环境变量自动覆盖
3. 配置热加载
4. 配置验证
5. 代码简洁

本示例演示：
1. Viper 基础使用
2. 多格式配置支持
3. 环境变量覆盖
4. 配置热加载
5. 配置验证
6. 实际应用场景
*/

// AppConfig 应用配置结构
type AppConfig struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	MaxConnections  int    `mapstructure:"max_connections"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// ConfigManager 配置管理器
type ConfigManager struct {
	viper *viper.Viper
	config *AppConfig
}

// NewConfigManager 创建配置管理器
func NewConfigManager(configFile string) (*ConfigManager, error) {
	v := viper.New()

	// 设置配置文件名（不含扩展名）
	v.SetConfigName(configFile)
	v.SetConfigType("yaml") // 支持 yaml, json, toml, env

	// 添加配置路径
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("$HOME/.app")

	// 读取环境变量
	v.AutomaticEnv()
	v.SetEnvPrefix("APP") // 环境变量前缀 APP_

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		log.Printf("读取配置文件失败: %v，使用默认配置", err)
	}

	// 设置默认值
	setDefaults(v)

	// 绑定环境变量
	bindEnvVars(v)

	// 解析配置
	var config AppConfig
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	return &ConfigManager{
		viper:  v,
		config: &config,
	}, nil
}

// setDefaults 设置默认值
func setDefaults(v *viper.Viper) {
	// 服务器默认值
	v.SetDefault("server.host", "localhost")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout", "30s")
	v.SetDefault("server.write_timeout", "30s")
	v.SetDefault("server.idle_timeout", "120s")

	// 数据库默认值
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 3306)
	v.SetDefault("database.user", "root")
	v.SetDefault("database.password", "")
	v.SetDefault("database.database", "app_db")
	v.SetDefault("database.max_connections", 100)
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.conn_max_lifetime", 3600)

	// Redis 默认值
	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.pool_size", 10)

	// 日志默认值
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")
	v.SetDefault("log.output", "stdout")
	v.SetDefault("log.max_size", 100)
	v.SetDefault("log.max_backups", 3)
	v.SetDefault("log.max_age", 28)
}

// bindEnvVars 绑定环境变量
func bindEnvVars(v *viper.Viper) {
	// 服务器环境变量
	v.BindEnv("server.host", "APP_SERVER_HOST")
	v.BindEnv("server.port", "APP_SERVER_PORT")

	// 数据库环境变量
	v.BindEnv("database.host", "APP_DB_HOST")
	v.BindEnv("database.port", "APP_DB_PORT")
	v.BindEnv("database.user", "APP_DB_USER")
	v.BindEnv("database.password", "APP_DB_PASSWORD")
	v.BindEnv("database.database", "APP_DB_NAME")

	// Redis 环境变量
	v.BindEnv("redis.host", "APP_REDIS_HOST")
	v.BindEnv("redis.port", "APP_REDIS_PORT")
	v.BindEnv("redis.password", "APP_REDIS_PASSWORD")
}

// GetConfig 获取配置
func (cm *ConfigManager) GetConfig() *AppConfig {
	return cm.config
}

// WatchConfig 监听配置变化
func (cm *ConfigManager) WatchConfig(onChange func(*AppConfig)) {
	cm.viper.WatchConfig()
	cm.viper.OnConfigChange(func(e fsnotify.Event) {
		log.Printf("配置文件已更改: %s", e.Name)

		var newConfig AppConfig
		if err := cm.viper.Unmarshal(&newConfig); err != nil {
			log.Printf("重新解析配置失败: %v", err)
			return
		}

		cm.config = &newConfig
		if onChange != nil {
			onChange(&newConfig)
		}
	})
}

// GetString 获取字符串配置
func (cm *ConfigManager) GetString(key string) string {
	return cm.viper.GetString(key)
}

// GetInt 获取整数配置
func (cm *ConfigManager) GetInt(key string) int {
	return cm.viper.GetInt(key)
}

// GetBool 获取布尔配置
func (cm *ConfigManager) GetBool(key string) bool {
	return cm.viper.GetBool(key)
}

// GetDuration 获取时长配置
func (cm *ConfigManager) GetDuration(key string) time.Duration {
	return cm.viper.GetDuration(key)
}

func main() {
	fmt.Println("=== 配置管理（Viper）===\n")

	// 1. 创建配置管理器
	fmt.Println("1. 创建配置管理器")
	configManager, err := NewConfigManager("config")
	if err != nil {
		log.Printf("创建配置管理器失败: %v", err)
		fmt.Println("   提示：将使用默认配置")
		// 创建一个基本的配置管理器
		v := viper.New()
		setDefaults(v)
		var config AppConfig
		v.Unmarshal(&config)
		configManager = &ConfigManager{viper: v, config: &config}
	} else {
		fmt.Println("   ✅ 配置管理器创建成功")
	}

	// 2. 读取配置
	fmt.Println("\n2. 读取配置")
	config := configManager.GetConfig()
	fmt.Printf("   服务器: %s:%d\n", config.Server.Host, config.Server.Port)
	fmt.Printf("   数据库: %s@%s:%d/%s\n", config.Database.User, config.Database.Host, config.Database.Port, config.Database.Database)
	fmt.Printf("   Redis: %s:%d\n", config.Redis.Host, config.Redis.Port)
	fmt.Printf("   日志级别: %s\n", config.Log.Level)

	// 3. 读取单个配置项
	fmt.Println("\n3. 读取单个配置项")
	fmt.Printf("   服务器端口: %d\n", configManager.GetInt("server.port"))
	fmt.Printf("   数据库主机: %s\n", configManager.GetString("database.host"))
	fmt.Printf("   日志格式: %s\n", configManager.GetString("log.format"))

	// 4. 环境变量覆盖
	fmt.Println("\n4. 环境变量覆盖")
	fmt.Println("   设置环境变量: export APP_SERVER_PORT=9090")
	fmt.Println("   设置环境变量: export APP_DB_HOST=db.example.com")
	fmt.Println("   环境变量会自动覆盖配置文件中的值")

	// 5. 配置热加载
	fmt.Println("\n5. 配置热加载")
	fmt.Println("   监听配置文件变化...")
	configManager.WatchConfig(func(newConfig *AppConfig) {
		fmt.Printf("   ✅ 配置已更新: 服务器端口 = %d\n", newConfig.Server.Port)
	})

	// 6. 创建示例配置文件
	fmt.Println("\n6. 创建示例配置文件")
	createExampleConfig()

	fmt.Println("\n✅ 配置管理示例完成！")
	fmt.Println("\n提示：")
	fmt.Println("  1. 配置文件支持 YAML、JSON、TOML、ENV 格式")
	fmt.Println("  2. 环境变量优先级高于配置文件")
	fmt.Println("  3. 使用 WatchConfig 实现配置热加载")
	fmt.Println("  4. 生产环境建议使用环境变量")
	fmt.Println("  5. 敏感信息应使用 Secret 管理")
}

// createExampleConfig 创建示例配置文件
func createExampleConfig() {
	configContent := `server:
  host: localhost
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 120s

database:
  host: localhost
  port: 3306
  user: root
  password: password
  database: app_db
  max_connections: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

log:
  level: info
  format: json
  output: stdout
  max_size: 100
  max_backups: 3
  max_age: 28
`

	// 创建 config 目录
	if err := os.MkdirAll("config", 0755); err != nil {
		log.Printf("创建目录失败: %v", err)
		return
	}

	// 写入配置文件
	configFile := "config/config.yaml"
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		log.Printf("写入配置文件失败: %v", err)
		return
	}

	fmt.Printf("   ✅ 示例配置文件已创建: %s\n", configFile)
}

/*
配置管理最佳实践：

1. 配置文件格式：
   ✅ 开发环境：YAML（易读）
   ✅ 生产环境：环境变量（安全）
   ✅ 配置模板：JSON/TOML

2. 配置优先级：
   环境变量 > 配置文件 > 默认值

3. 敏感信息：
   ✅ 使用环境变量
   ✅ 使用 Secret 管理工具
   ✅ 不要提交到版本控制

4. 配置验证：
   ✅ 启动时验证配置
   ✅ 使用结构体标签验证
   ✅ 提供清晰的错误信息

5. 配置热加载：
   ✅ 监听配置文件变化
   ✅ 优雅地重新加载
   ✅ 记录配置变更日志

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 配置框架        │ Spring Boot      │ Viper           │
│ 配置文件        │ application.yml  │ config.yaml     │
│ 环境变量        │ @Value           │ AutomaticEnv    │
│ 配置热加载      │ @RefreshScope    │ WatchConfig     │
│ 配置验证        │ @Valid           │ 结构体标签      │
└─────────────────┴──────────────────┴─────────────────┘

Viper 优势：
1. 支持多种配置格式
2. 环境变量自动覆盖
3. 配置热加载简单
4. API 友好
5. 社区活跃

运行示例：
go run main.go

安装依赖：
go get github.com/spf13/viper
*/
