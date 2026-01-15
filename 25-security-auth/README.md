# 25-security-auth：安全与认证

> **面向 Java 工程师的 Go 安全实战**

## 📋 项目概述

这是一个**完整的 Go 安全与认证**示例，包含：
- 密码哈希（bcrypt）
- JWT 认证
- AES 加密解密
- HTTPS/TLS 配置
- HTTP 认证中间件

## 🎯 学习目标

1. 掌握密码安全存储
2. 理解 JWT 认证机制
3. 学会数据加密解密
4. 了解 HTTPS/TLS 配置
5. 实现认证中间件

## 📁 项目结构

```
25-security-auth/
├── main.go          # 主程序和所有示例
└── README.md        # 本文件
```

## 🚀 快速开始

### 安装依赖

```bash
go get golang.org/x/crypto/bcrypt
go get golang.org/x/crypto/pbkdf2
go get github.com/golang-jwt/jwt/v5  # 生产环境推荐
```

### 运行示例

```bash
cd 25-security-auth
go run main.go
```

## 💡 核心概念

### 1. 密码哈希（bcrypt）

```go
// 哈希密码
hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 验证密码
err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
```

**特点**：
- 单向哈希，无法逆向
- 内置盐值，防止彩虹表攻击
- 可调节成本因子（计算复杂度）

### 2. JWT 认证

```go
// 生成 Token
token, _ := jwt.GenerateToken(userID, username)

// 验证 Token
claims, _ := jwt.ValidateToken(token)
```

**JWT 结构**：
```
Header.Payload.Signature
```

### 3. AES 加密

```go
// 加密
encrypted, _ := aes.Encrypt(plaintext)

// 解密
decrypted, _ := aes.Decrypt(encrypted)
```

**特点**：
- AES-256-GCM（认证加密）
- 每次加密使用不同的 nonce
- 防止篡改

## 📊 Java 对比

| 功能 | Java | Go |
|-----|------|-----|
| 密码哈希 | BCrypt | bcrypt |
| JWT 库 | java-jwt | golang-jwt/jwt |
| 加密库 | BouncyCastle | crypto/aes |
| HTTPS | SSLContext | crypto/tls |
| 性能 | 中等 | 高 |

## 🎓 最佳实践

### 1. 密码安全

- ✅ 使用 bcrypt，成本因子 >= 10
- ✅ 永远不存储明文密码
- ✅ 使用强密码策略
- ✅ 定期更新密码

### 2. JWT 安全

- ✅ 使用强密钥（至少 256 位）
- ✅ 设置合理的过期时间
- ✅ 使用 HTTPS 传输
- ✅ 验证签名和过期时间
- ✅ 不在客户端存储敏感信息

### 3. 加密安全

- ✅ 使用 AES-256-GCM
- ✅ 每次加密使用不同的 nonce
- ✅ 安全存储密钥
- ✅ 定期轮换密钥

### 4. HTTPS/TLS

- ✅ 使用 TLS 1.3
- ✅ 配置强密码套件
- ✅ 使用有效的证书
- ✅ 启用 HSTS

## 🔧 实际应用

### HTTP 认证中间件

```go
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := extractToken(r)
        claims, err := jwt.ValidateToken(token)
        if err != nil {
            http.Error(w, "Unauthorized", 401)
            return
        }
        // 将用户信息添加到上下文
        ctx := context.WithValue(r.Context(), "user", claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

## 📚 扩展阅读

- [Go crypto 包文档](https://pkg.go.dev/crypto)
- [JWT 官方文档](https://jwt.io/)
- [OWASP 密码存储指南](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)

---

**总结**：安全是系统的基础，密码哈希、JWT 认证和数据加密是生产环境的必备技能。
