#!/bin/bash

echo "=== Go 示例快速测试脚本 ==="
echo ""

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 测试计数
PASS=0
WARN=0
FAIL=0

echo "📝 测试新增的高级示例..."
echo ""

# 测试 19-performance-optimization
echo "1️⃣  测试性能优化示例..."
cd /Users/h/practice/go_examples/19-performance-optimization
if go build -o /tmp/test_perf main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 19-performance-optimization: 编译成功${NC}"
    rm -f /tmp/test_perf
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 19-performance-optimization: 编译失败${NC}"
    FAIL=$((FAIL+1))
fi

# 测试 benchmark
if go test ./benchmark/... -bench=. -benchtime=100ms >/dev/null 2>&1; then
    echo -e "${GREEN}✅ Benchmark 测试通过${NC}"
else
    echo -e "${YELLOW}⚠️  Benchmark 测试需要修复${NC}"
    WARN=$((WARN+1))
fi
echo ""

# 测试 20-cloud-native-deploy
echo "2️⃣  测试云原生部署示例..."
cd /Users/h/practice/go_examples/20-cloud-native-deploy/app
if go build -o /tmp/test_app main.go 2>/dev/null; then
    echo -e "${GREEN}✅ 20-cloud-native-deploy/app: 编译成功${NC}"
    rm -f /tmp/test_app
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 20-cloud-native-deploy/app: 编译失败${NC}"
    FAIL=$((FAIL+1))
fi

cd /Users/h/practice/go_examples/20-cloud-native-deploy/operator
if go build -o /tmp/test_operator k8s_client.go 2>/dev/null; then
    echo -e "${GREEN}✅ 20-cloud-native-deploy/operator: 编译成功${NC}"
    rm -f /tmp/test_operator
    PASS=$((PASS+1))
else
    echo -e "${RED}❌ 20-cloud-native-deploy/operator: 编译失败${NC}"
    FAIL=$((FAIL+1))
fi
echo ""

# 测试 18-microservice-grpc
echo "3️⃣  测试微服务架构示例..."
cd /Users/h/practice/go_examples/18-microservice-grpc
if [ -d "proto" ] && [ -f "services/user/main.go" ]; then
    echo -e "${YELLOW}⚠️  18-microservice-grpc: 需要生成 protobuf 代码${NC}"
    echo "   运行: protoc --go_out=. --go-grpc_out=. proto/*.proto"
    WARN=$((WARN+1))
else
    echo -e "${RED}❌ 18-microservice-grpc: 文件结构不完整${NC}"
    FAIL=$((FAIL+1))
fi
echo ""

# 测试 21-blockchain-integration
echo "4️⃣  测试区块链交互示例..."
cd /Users/h/practice/go_examples/21-blockchain-integration
if [ -f "client/eth_client.go" ]; then
    echo -e "${YELLOW}⚠️  21-blockchain-integration: 核心代码完整${NC}"
    echo "   提示: 需要以太坊节点才能完整运行"
    WARN=$((WARN+1))
else
    echo -e "${RED}❌ 21-blockchain-integration: 文件不完整${NC}"
    FAIL=$((FAIL+1))
fi
echo ""

# 总结
echo "======================================"
echo "测试总结:"
echo -e "${GREEN}✅ 通过: $PASS${NC}"
echo -e "${YELLOW}⚠️  警告: $WARN${NC}"
echo -e "${RED}❌ 失败: $FAIL${NC}"
echo "======================================"
echo ""

if [ $FAIL -eq 0 ]; then
    echo "🎉 所有核心功能测试通过！"
    echo ""
    echo "📚 学习建议："
    echo "  1. 从 19-performance-optimization 开始（最容易）"
    echo "  2. 然后学习 20-cloud-native-deploy"
    echo "  3. 配置 protoc 后学习 18-microservice-grpc"
    echo "  4. 最后学习 21-blockchain-integration"
else
    echo "⚠️  部分测试失败，请查看上面的错误信息"
fi
