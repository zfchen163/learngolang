package main

import (
	"fmt"
	"log"

	"github.com/example/blockchain-integration/client"
	"github.com/example/blockchain-integration/contract"
	"github.com/example/blockchain-integration/monitor"
	"github.com/example/blockchain-integration/transaction"
)

/*
区块链交互系统
Java 对比：类似 Web3j
Go 优势：
1. go-ethereum 是官方 Go 实现
2. 性能好，内存占用低
3. 并发处理能力强

本示例演示：
1. 钱包管理（创建、导入、查询余额）
2. 智能合约交互（ERC20 代币）
3. 交易处理（发送 ETH、Gas 估算）
4. 事件监听（实时监听链上事件）
*/

func main() {
	fmt.Println("=== 区块链交互系统 ===\n")

	// 连接到以太坊节点
	// 可以使用：
	// - 本地节点：http://localhost:8545
	// - Infura：https://mainnet.infura.io/v3/YOUR-PROJECT-ID
	// - Alchemy：https://eth-mainnet.alchemyapi.io/v2/YOUR-API-KEY
	nodeURL := "https://goerli.infura.io/v3/YOUR-PROJECT-ID"

	// 1. 钱包管理
	fmt.Println("1. 钱包管理")
	demoWalletManagement(nodeURL)

	// 2. 查询余额
	fmt.Println("\n2. 查询余额")
	demoQueryBalance(nodeURL)

	// 3. 发送交易
	fmt.Println("\n3. 发送交易")
	demoSendTransaction(nodeURL)

	// 4. 智能合约交互
	fmt.Println("\n4. 智能合约交互（ERC20）")
	demoContractInteraction(nodeURL)

	// 5. 事件监听
	fmt.Println("\n5. 事件监听")
	demoEventListener(nodeURL)

	// 6. 批量处理
	fmt.Println("\n6. 批量处理")
	demoBatchProcessing(nodeURL)
}

// demoWalletManagement 钱包管理演示
func demoWalletManagement(nodeURL string) {
	// 创建新钱包
	wallet, err := client.CreateWallet()
	if err != nil {
		log.Printf("创建钱包失败: %v", err)
		return
	}

	fmt.Printf("创建钱包成功:\n")
	fmt.Printf("  地址: %s\n", wallet.Address)
	fmt.Printf("  私钥: %s\n", wallet.PrivateKey)
	fmt.Println("  ⚠️  请妥善保管私钥，不要泄露！")

	// 从私钥导入钱包
	privateKey := "your-private-key-here"
	importedWallet, err := client.ImportWallet(privateKey)
	if err != nil {
		log.Printf("导入钱包失败: %v", err)
		return
	}

	fmt.Printf("\n导入钱包成功:\n")
	fmt.Printf("  地址: %s\n", importedWallet.Address)
}

// demoQueryBalance 查询余额演示
func demoQueryBalance(nodeURL string) {
	ethClient, err := client.NewEthClient(nodeURL)
	if err != nil {
		log.Printf("连接节点失败: %v", err)
		return
	}
	defer ethClient.Close()

	// 查询 ETH 余额
	address := "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"
	balance, err := ethClient.GetBalance(address)
	if err != nil {
		log.Printf("查询余额失败: %v", err)
		return
	}

	fmt.Printf("地址: %s\n", address)
	fmt.Printf("ETH 余额: %s ETH\n", balance)

	// 查询 ERC20 代币余额
	tokenAddress := "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48" // USDC
	tokenBalance, err := contract.GetTokenBalance(ethClient, tokenAddress, address)
	if err != nil {
		log.Printf("查询代币余额失败: %v", err)
		return
	}

	fmt.Printf("USDC 余额: %s USDC\n", tokenBalance)
}

// demoSendTransaction 发送交易演示
func demoSendTransaction(nodeURL string) {
	ethClient, err := client.NewEthClient(nodeURL)
	if err != nil {
		log.Printf("连接节点失败: %v", err)
		return
	}
	defer ethClient.Close()

	// 发送 ETH
	privateKey := "your-private-key-here"
	toAddress := "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"
	amount := "0.01" // ETH

	txHash, err := transaction.SendETH(ethClient, privateKey, toAddress, amount)
	if err != nil {
		log.Printf("发送交易失败: %v", err)
		return
	}

	fmt.Printf("交易已发送:\n")
	fmt.Printf("  交易哈希: %s\n", txHash)
	fmt.Printf("  查看交易: https://goerli.etherscan.io/tx/%s\n", txHash)

	// 等待交易确认
	receipt, err := transaction.WaitForReceipt(ethClient, txHash)
	if err != nil {
		log.Printf("等待交易确认失败: %v", err)
		return
	}

	if receipt.Status == 1 {
		fmt.Println("  状态: ✅ 成功")
	} else {
		fmt.Println("  状态: ❌ 失败")
	}

	fmt.Printf("  Gas 使用: %d\n", receipt.GasUsed)
	fmt.Printf("  区块号: %d\n", receipt.BlockNumber)
}

// demoContractInteraction 智能合约交互演示
func demoContractInteraction(nodeURL string) {
	ethClient, err := client.NewEthClient(nodeURL)
	if err != nil {
		log.Printf("连接节点失败: %v", err)
		return
	}
	defer ethClient.Close()

	// ERC20 代币合约地址（USDC）
	tokenAddress := "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"

	// 查询代币信息
	name, symbol, decimals, err := contract.GetTokenInfo(ethClient, tokenAddress)
	if err != nil {
		log.Printf("查询代币信息失败: %v", err)
		return
	}

	fmt.Printf("代币信息:\n")
	fmt.Printf("  名称: %s\n", name)
	fmt.Printf("  符号: %s\n", symbol)
	fmt.Printf("  精度: %d\n", decimals)

	// 转账代币
	privateKey := "your-private-key-here"
	toAddress := "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"
	amount := "10.0" // USDC

	txHash, err := contract.TransferToken(ethClient, privateKey, tokenAddress, toAddress, amount)
	if err != nil {
		log.Printf("转账代币失败: %v", err)
		return
	}

	fmt.Printf("\n代币转账:\n")
	fmt.Printf("  交易哈希: %s\n", txHash)
	fmt.Printf("  查看交易: https://goerli.etherscan.io/tx/%s\n", txHash)
}

// demoEventListener 事件监听演示
func demoEventListener(nodeURL string) {
	ethClient, err := client.NewEthClient(nodeURL)
	if err != nil {
		log.Printf("连接节点失败: %v", err)
		return
	}
	defer ethClient.Close()

	// 监听 ERC20 Transfer 事件
	tokenAddress := "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48" // USDC

	fmt.Printf("开始监听 Transfer 事件...\n")
	fmt.Printf("代币地址: %s\n", tokenAddress)

	// 创建事件监听器
	listener := monitor.NewEventListener(ethClient)

	// 监听 Transfer 事件（示例：只监听 10 个事件）
	events, err := listener.WatchTransferEvents(tokenAddress, 10)
	if err != nil {
		log.Printf("监听事件失败: %v", err)
		return
	}

	fmt.Printf("\n收到 %d 个 Transfer 事件:\n", len(events))
	for i, event := range events {
		fmt.Printf("  %d. From: %s -> To: %s, Amount: %s\n",
			i+1, event.From, event.To, event.Amount)
	}
}

// demoBatchProcessing 批量处理演示
func demoBatchProcessing(nodeURL string) {
	ethClient, err := client.NewEthClient(nodeURL)
	if err != nil {
		log.Printf("连接节点失败: %v", err)
		return
	}
	defer ethClient.Close()

	// 批量查询余额
	addresses := []string{
		"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		"0xdAC17F958D2ee523a2206206994597C13D831ec7",
		"0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
	}

	fmt.Println("批量查询余额:")
	balances, err := transaction.BatchGetBalances(ethClient, addresses)
	if err != nil {
		log.Printf("批量查询失败: %v", err)
		return
	}

	for i, addr := range addresses {
		fmt.Printf("  %d. %s: %s ETH\n", i+1, addr, balances[i])
	}

	// 批量发送交易
	privateKey := "your-private-key-here"
	recipients := []string{
		"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		"0xdAC17F958D2ee523a2206206994597C13D831ec7",
	}
	amounts := []string{"0.01", "0.02"}

	fmt.Println("\n批量发送交易:")
	txHashes, err := transaction.BatchSendETH(ethClient, privateKey, recipients, amounts)
	if err != nil {
		log.Printf("批量发送失败: %v", err)
		return
	}

	for i, hash := range txHashes {
		fmt.Printf("  %d. %s\n", i+1, hash)
	}
}

/*
使用说明：

1. 安装依赖：
   go get github.com/ethereum/go-ethereum@latest

2. 配置节点：
   - 本地节点：运行 Geth 或 Ganache
   - 测试网：使用 Infura 或 Alchemy
   - 主网：谨慎操作，使用真实资金

3. 获取测试币：
   - Goerli 测试网：https://goerlifaucet.com/
   - Sepolia 测试网：https://sepoliafaucet.com/

4. 运行示例：
   go run main.go

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 以太坊库        │ Web3j            │ go-ethereum     │
│ 钱包管理        │ Credentials      │ crypto          │
│ 合约交互        │ Contract         │ bind            │
│ 事件监听        │ Filter           │ FilterQuery     │
│ 性能            │ 中               │ 高              │
└─────────────────┴──────────────────┴─────────────────┘

Go 优势：
1. go-ethereum 是官方实现，功能最完整
2. 性能好，适合高频交易
3. 并发处理能力强
4. 内存占用低

实际应用场景：

1. 交易所：
   - 充值监听
   - 提现处理
   - 余额查询
   - 批量转账

2. DeFi 应用：
   - 流动性挖矿
   - 自动做市
   - 套利机器人
   - 价格预言机

3. NFT 平台：
   - NFT 铸造
   - 转账监听
   - 元数据查询
   - 市场交易

4. 钱包服务：
   - 多链支持
   - 资产管理
   - 交易签名
   - 助记词管理

5. 数据分析：
   - 链上数据采集
   - 交易分析
   - 地址标签
   - 资金流向

安全最佳实践：

1. 私钥管理：
   ✅ 使用环境变量或密钥管理系统
   ✅ 永远不要硬编码私钥
   ✅ 使用 HD 钱包
   ❌ 不要在代码中明文存储

2. 交易安全：
   ✅ 验证接收地址
   ✅ 设置合理的 Gas Price
   ✅ 使用 Nonce 管理防止重放
   ✅ 实现交易重试机制

3. 合约交互：
   ✅ 验证合约地址
   ✅ 检查合约代码
   ✅ 使用 Gas Limit 保护
   ✅ 处理交易失败

4. 网络安全：
   ✅ 使用 HTTPS 连接节点
   ✅ 验证节点响应
   ✅ 实现请求限流
   ✅ 监控异常交易

性能优化：

1. 并发处理：
   - 使用 goroutine 并发查询
   - 批量处理交易
   - 连接池管理

2. 缓存策略：
   - 缓存合约 ABI
   - 缓存链上数据
   - 使用 Redis 缓存

3. Gas 优化：
   - 动态 Gas Price
   - Gas 估算
   - 交易打包

4. 错误处理：
   - 自动重试
   - 降级策略
   - 告警通知

扩展阅读：
- go-ethereum 文档：https://geth.ethereum.org/docs/
- 以太坊开发：https://ethereum.org/developers
- Solidity 文档：https://docs.soliditylang.org/
*/
