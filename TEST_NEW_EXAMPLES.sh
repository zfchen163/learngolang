#!/bin/bash

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

PASS=0
FAIL=0

echo "=== 测试新增的 5 个示例 ==="
echo ""

# 测试 25-security-auth
echo "1️⃣  测试 25-security-auth..."
cd 25-security-auth
go mod init security-auth 2>/dev/null
go get golang.org/x/crypto/bcrypt golang.org/x/crypto/pbkdf2 2>/dev/null
if go build -o /tmp/test_security main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 编译成功${NC}"
    rm -f /tmp/test_security
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 编译失败${NC}"
    FAIL=$((FAIL+1))
fi
cd ..

# 测试 26-gorm-database
echo "2️⃣  测试 26-gorm-database..."
cd 26-gorm-database
go mod init gorm-database 2>/dev/null
go get gorm.io/gorm gorm.io/driver/mysql 2>/dev/null
if go build -o /tmp/test_gorm main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 编译成功${NC}"
    rm -f /tmp/test_gorm
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 编译失败${NC}"
    FAIL=$((FAIL+1))
fi
cd ..

# 测试 27-reflection-generics
echo "3️⃣  测试 27-reflection-generics..."
cd 27-reflection-generics
go mod init reflection-generics 2>/dev/null
if go build -o /tmp/test_reflection main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 编译成功${NC}"
    rm -f /tmp/test_reflection
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 编译失败${NC}"
    FAIL=$((FAIL+1))
fi
cd ..

# 测试 28-config-management
echo "4️⃣  测试 28-config-management..."
cd 28-config-management
go mod init config-management 2>/dev/null
go get github.com/spf13/viper 2>/dev/null
if go build -o /tmp/test_config main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 编译成功${NC}"
    rm -f /tmp/test_config
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 编译失败${NC}"
    FAIL=$((FAIL+1))
fi
cd ..

# 测试 29-cron-scheduler
echo "5️⃣  测试 29-cron-scheduler..."
cd 29-cron-scheduler
go mod init cron-scheduler 2>/dev/null
go get github.com/robfig/cron/v3 2>/dev/null
if go build -o /tmp/test_cron main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 编译成功${NC}"
    rm -f /tmp/test_cron
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 编译失败${NC}"
    FAIL=$((FAIL+1))
fi
cd ..

echo ""
echo "======================================"
echo "测试总结:"
echo -e "${GREEN}✅ 通过: $PASS${NC}"
echo -e "${RED}❌ 失败: $FAIL${NC}"
echo "======================================"
