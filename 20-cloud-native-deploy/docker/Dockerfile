# 多阶段构建 Dockerfile
# Java 对比：类似 Maven/Gradle 多阶段构建
# Go 优势：编译后的二进制文件可以在 scratch 镜像中运行，镜像体积极小

# ============================================
# 阶段 1：构建阶段
# ============================================
FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /build

# 安装构建依赖
RUN apk add --no-cache git ca-certificates tzdata

# 复制 go.mod 和 go.sum（利用 Docker 缓存）
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 编译应用
# -ldflags="-s -w": 去除调试信息，减小二进制文件大小
# CGO_ENABLED=0: 禁用 CGO，生成静态链接的二进制文件
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.version=${VERSION:-1.0.0}" \
    -o app \
    ./app/main.go

# ============================================
# 阶段 2：运行阶段
# ============================================
FROM scratch

# 从构建阶段复制必要文件
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /build/app /app

# 设置时区
ENV TZ=Asia/Shanghai

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/app", "healthcheck"] || exit 1

# 运行应用
ENTRYPOINT ["/app"]

# ============================================
# 镜像大小对比：
# ============================================
# Java (Spring Boot):
#   - openjdk:11-jre-slim: ~200MB
#   - 应用 JAR: ~50MB
#   - 总计: ~250MB
#
# Go:
#   - scratch: 0MB
#   - 应用二进制: ~10MB
#   - 总计: ~10MB
#
# 优化效果：镜像体积减少 25 倍
# ============================================

# ============================================
# 构建和运行命令：
# ============================================
# 构建镜像
# docker build -t go-app:1.0.0 -f docker/Dockerfile .

# 运行容器
# docker run -d -p 8080:8080 \
#   -e ENV=production \
#   -e VERSION=1.0.0 \
#   --name go-app \
#   go-app:1.0.0

# 查看日志
# docker logs -f go-app

# 健康检查
# docker inspect --format='{{.State.Health.Status}}' go-app

# 停止容器
# docker stop go-app

# 删除容器
# docker rm go-app
# ============================================

# ============================================
# 多阶段构建优势：
# ============================================
# 1. 镜像体积小：只包含运行时必需的文件
# 2. 安全性高：没有构建工具和源代码
# 3. 启动快：镜像小，拉取和启动都快
# 4. 资源占用低：运行时内存占用小
# ============================================

# ============================================
# scratch 镜像说明：
# ============================================
# scratch 是一个空镜像，没有任何文件系统
# 适合静态链接的 Go 二进制文件
# 如果需要 shell 或其他工具，可以使用 alpine:
#
# FROM alpine:latest
# RUN apk --no-cache add ca-certificates
# COPY --from=builder /build/app /app
# ENTRYPOINT ["/app"]
# ============================================

# ============================================
# 生产环境优化：
# ============================================
# 1. 使用非 root 用户运行
# USER 1000:1000

# 2. 只读文件系统
# docker run --read-only ...

# 3. 资源限制
# docker run --memory=128m --cpus=0.5 ...

# 4. 安全扫描
# docker scan go-app:1.0.0
# ============================================
