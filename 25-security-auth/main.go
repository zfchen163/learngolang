package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/pbkdf2"
)

/*
Go 安全与认证
Java 对比：类似 Spring Security + JWT
Go 优势：
1. 标准库提供加密支持
2. 第三方库丰富（golang.org/x/crypto）
3. 性能优秀
4. 代码简洁

本示例演示：
1. 密码哈希（bcrypt）
2. JWT 认证
3. AES 加密解密
4. HTTPS/TLS
5. 实际应用场景
*/

// User 用户结构
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"-"` // 不序列化密码
}

// JWTClaims JWT 声明
type JWTClaims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Exp      int64  `json:"exp"`
}

// SimpleJWT 简化的 JWT 实现（生产环境应使用 github.com/golang-jwt/jwt）
type SimpleJWT struct {
	secretKey []byte
}

// NewSimpleJWT 创建 JWT 实例
func NewSimpleJWT(secretKey string) *SimpleJWT {
	// 使用 SHA256 生成密钥
	hash := sha256.Sum256([]byte(secretKey))
	return &SimpleJWT{secretKey: hash[:]}
}

// GenerateToken 生成 JWT Token
func (j *SimpleJWT) GenerateToken(userID int, username string) (string, error) {
	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		Exp:      time.Now().Add(24 * time.Hour).Unix(),
	}

	// 序列化 claims
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	// Base64 编码
	header := base64.URLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.URLEncoding.EncodeToString(claimsJSON)

	// 签名（简化版，生产环境应使用 HMAC-SHA256）
	hash := sha256.Sum256([]byte(header + "." + payload + string(j.secretKey)))
	signature := base64.URLEncoding.EncodeToString(hash[:])

	return fmt.Sprintf("%s.%s.%s", header, payload, signature), nil
}

// ValidateToken 验证 JWT Token
func (j *SimpleJWT) ValidateToken(token string) (*JWTClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	// 验证签名
	hash := sha256.Sum256([]byte(parts[0] + "." + parts[1] + string(j.secretKey)))
	expectedSignature := base64.URLEncoding.EncodeToString(hash[:])
	if parts[2] != expectedSignature {
		return nil, fmt.Errorf("invalid signature")
	}

	// 解码 payload
	payload, err := base64.URLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}

	// 解析 claims
	var claims JWTClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}

	// 检查过期时间
	if time.Now().Unix() > claims.Exp {
		return nil, fmt.Errorf("token expired")
	}

	return &claims, nil
}

// AESEncryption AES 加密工具
type AESEncryption struct {
	key []byte
}

// NewAESEncryption 创建 AES 加密实例
func NewAESEncryption(key string) (*AESEncryption, error) {
	// 使用 PBKDF2 派生密钥
	keyBytes := pbkdf2.Key([]byte(key), []byte("salt"), 4096, 32, sha256.New)
	return &AESEncryption{key: keyBytes}, nil
}

// Encrypt 加密数据
func (a *AESEncryption) Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return "", err
	}

	// 使用 GCM 模式
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// 生成随机 nonce
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// 加密
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 解密数据
func (a *AESEncryption) Decrypt(ciphertext string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce := data[:nonceSize]
	ciphertextBytes := data[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// AuthService 认证服务
type AuthService struct {
	jwt      *SimpleJWT
	users    map[string]*User
	encrypt  *AESEncryption
}

// NewAuthService 创建认证服务
func NewAuthService() (*AuthService, error) {
	jwt := NewSimpleJWT("your-secret-key-change-in-production")
	encrypt, err := NewAESEncryption("your-encryption-key")
	if err != nil {
		return nil, err
	}

	// 模拟用户数据库
	users := make(map[string]*User)
	hashedPassword, _ := HashPassword("password123")
	users["alice"] = &User{
		ID:       1,
		Username: "alice",
		Email:     "alice@example.com",
		Password: hashedPassword,
	}

	return &AuthService{
		jwt:     jwt,
		users:   users,
		encrypt: encrypt,
	}, nil
}

// HashPassword 使用 bcrypt 哈希密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Register 用户注册
func (a *AuthService) Register(username, email, password string) (*User, error) {
	// 检查用户是否已存在
	if _, exists := a.users[username]; exists {
		return nil, fmt.Errorf("username already exists")
	}

	// 哈希密码
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &User{
		ID:       len(a.users) + 1,
		Username: username,
		Email:    email,
		Password: hashedPassword,
	}

	a.users[username] = user
	return user, nil
}

// Login 用户登录
func (a *AuthService) Login(username, password string) (string, error) {
	user, exists := a.users[username]
	if !exists {
		return "", fmt.Errorf("invalid credentials")
	}

	// 验证密码
	if !CheckPassword(password, user.Password) {
		return "", fmt.Errorf("invalid credentials")
	}

	// 生成 JWT Token
	token, err := a.jwt.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", err
	}

	return token, nil
}

// VerifyToken 验证 Token
func (a *AuthService) VerifyToken(token string) (*JWTClaims, error) {
	return a.jwt.ValidateToken(token)
}

// EncryptSensitiveData 加密敏感数据
func (a *AuthService) EncryptSensitiveData(data string) (string, error) {
	return a.encrypt.Encrypt(data)
}

// DecryptSensitiveData 解密敏感数据
func (a *AuthService) DecryptSensitiveData(encryptedData string) (string, error) {
	return a.encrypt.Decrypt(encryptedData)
}

func main() {
	fmt.Println("=== Go 安全与认证 ===\n")

	// 创建认证服务
	authService, err := NewAuthService()
	if err != nil {
		log.Fatal(err)
	}

	// 1. 密码哈希
	fmt.Println("1. 密码哈希（bcrypt）")
	password := "mySecurePassword123"
	hashedPassword, _ := HashPassword(password)
	fmt.Printf("   原始密码: %s\n", password)
	fmt.Printf("   哈希密码: %s\n", hashedPassword)
	fmt.Printf("   验证结果: %v\n", CheckPassword(password, hashedPassword))
	fmt.Printf("   错误密码验证: %v\n", CheckPassword("wrong", hashedPassword))

	// 2. 用户注册
	fmt.Println("\n2. 用户注册")
	newUser, err := authService.Register("bob", "bob@example.com", "password456")
	if err != nil {
		log.Printf("注册失败: %v", err)
	} else {
		fmt.Printf("   注册成功: %s (ID: %d)\n", newUser.Username, newUser.ID)
	}

	// 3. 用户登录和 JWT
	fmt.Println("\n3. JWT 认证")
	token, err := authService.Login("alice", "password123")
	if err != nil {
		log.Printf("登录失败: %v", err)
	} else {
		fmt.Printf("   登录成功，Token: %s\n", token[:50]+"...")

		// 验证 Token
		claims, err := authService.VerifyToken(token)
		if err != nil {
			log.Printf("Token 验证失败: %v", err)
		} else {
			fmt.Printf("   Token 验证成功: UserID=%d, Username=%s\n", claims.UserID, claims.Username)
		}
	}

	// 4. AES 加密解密
	fmt.Println("\n4. AES 加密解密")
	sensitiveData := "信用卡号: 1234-5678-9012-3456"
	encrypted, err := authService.EncryptSensitiveData(sensitiveData)
	if err != nil {
		log.Printf("加密失败: %v", err)
	} else {
		fmt.Printf("   原始数据: %s\n", sensitiveData)
		fmt.Printf("   加密数据: %s\n", encrypted)

		decrypted, err := authService.DecryptSensitiveData(encrypted)
		if err != nil {
			log.Printf("解密失败: %v", err)
		} else {
			fmt.Printf("   解密数据: %s\n", decrypted)
		}
	}

	// 5. HTTP 认证中间件示例
	fmt.Println("\n5. HTTP 认证中间件示例")
	fmt.Println("   启动 HTTP 服务器...")
	fmt.Println("   访问: http://localhost:8080/api/protected")
	fmt.Println("   Header: Authorization: Bearer <token>")

	// 设置 HTTP 路由
	http.HandleFunc("/api/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		user, err := authService.Register(username, email, password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"user":    user,
		})
	})

	http.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		token, err := authService.Login(username, password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"token":   token,
		})
	})

	// 受保护的路由
	http.HandleFunc("/api/protected", func(w http.ResponseWriter, r *http.Request) {
		// 获取 Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}

		// 提取 Token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
			return
		}

		token := parts[1]
		claims, err := authService.VerifyToken(token)
		if err != nil {
			http.Error(w, "Invalid token: "+err.Error(), http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Protected resource accessed",
			"user":    claims,
		})
	})

	// 启动服务器（注释掉，避免阻塞）
	// go func() {
	//     log.Println("Server starting on :8080")
	//     log.Fatal(http.ListenAndServe(":8080", nil))
	// }()

	fmt.Println("\n✅ 安全与认证示例完成！")
	fmt.Println("\n提示：")
	fmt.Println("  1. 生产环境应使用 github.com/golang-jwt/jwt 库")
	fmt.Println("  2. 密码应使用 bcrypt，成本因子建议 >= 10")
	fmt.Println("  3. 敏感数据应使用 AES-256-GCM 加密")
	fmt.Println("  4. HTTPS 是必需的，使用 TLS 1.3")
	fmt.Println("  5. Token 应设置合理的过期时间")
}

/*
安全最佳实践：

1. 密码安全：
   ✅ 使用 bcrypt 哈希密码（成本因子 >= 10）
   ✅ 永远不要存储明文密码
   ✅ 使用强密码策略
   ✅ 定期更新密码

2. JWT 安全：
   ✅ 使用强密钥（至少 256 位）
   ✅ 设置合理的过期时间
   ✅ 使用 HTTPS 传输
   ✅ 验证签名和过期时间
   ✅ 不要在客户端存储敏感信息

3. 加密安全：
   ✅ 使用 AES-256-GCM（认证加密）
   ✅ 每次加密使用不同的 nonce
   ✅ 安全存储密钥
   ✅ 定期轮换密钥

4. HTTPS/TLS：
   ✅ 使用 TLS 1.3
   ✅ 配置强密码套件
   ✅ 使用有效的证书
   ✅ 启用 HSTS

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 密码哈希        │ BCrypt           │ bcrypt          │
│ JWT 库          │ java-jwt         │ golang-jwt/jwt  │
│ 加密库          │ BouncyCastle     │ crypto/aes      │
│ HTTPS           │ SSLContext       │ crypto/tls      │
│ 性能            │ 中等             │ 高              │
└─────────────────┴──────────────────┴─────────────────┘

Go 安全优势：
1. 标准库提供加密支持
2. 第三方库丰富且易用
3. 性能优秀
4. 代码简洁清晰

运行示例：
go run main.go

安装依赖：
go get golang.org/x/crypto/bcrypt
go get golang.org/x/crypto/pbkdf2
go get github.com/golang-jwt/jwt/v5  # 生产环境推荐
*/
