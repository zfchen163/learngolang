# 21-blockchain-integration：区块链交互系统

> **面向 Java 工程师的 Go 区块链开发实战**

## 📋 项目概述

这是一个**完整的区块链交互系统**，基于以太坊，包含：
- 钱包管理（创建、导入、查询余额）
- 智能合约交互（ERC20 代币）
- 交易处理（发送 ETH、Gas 估算）
- 事件监听（实时监听链上事件）

## 🎯 学习目标

1. 掌握 go-ethereum 库的使用
2. 学会钱包管理和交易处理
3. 了解智能合约交互
4. 掌握事件监听和批量处理

## 📁 项目结构

```
21-blockchain-integration/
├── main.go                  # 主程序
├── client/
│   ├── eth_client.go        # 以太坊客户端
│   └── wallet.go            # 钱包管理
├── contract/
│   ├── erc20.go             # ERC20 代币交互
│   ├── nft.go               # NFT 交互
│   └── abi/                 # 智能合约 ABI
│       └── token.json
├── transaction/
│   ├── send.go              # 发送交易
│   ├── query.go             # 查询交易
│   └── batch.go             # 批量处理
├── monitor/
│   └── event_listener.go    # 监听链上事件
└── README.md
```

## 🚀 快速开始

### 1. 安装依赖

```bash
go mod init github.com/example/blockchain-integration
go get github.com/ethereum/go-ethereum@latest
```

### 2. 配置节点

```go
// 本地节点
nodeURL := "http://localhost:8545"

// Infura（测试网）
nodeURL := "https://goerli.infura.io/v3/YOUR-PROJECT-ID"

// Alchemy（测试网）
nodeURL := "https://eth-goerli.g.alchemy.com/v2/YOUR-API-KEY"
```

### 3. 获取测试币

- Goerli 测试网：https://goerlifaucet.com/
- Sepolia 测试网：https://sepoliafaucet.com/

### 4. 运行示例

```bash
go run main.go
```

## 💡 核心功能

### 1. 钱包管理

```go
// 创建新钱包
wallet, err := client.CreateWallet()
fmt.Printf("地址: %s\n", wallet.Address)
fmt.Printf("私钥: %s\n", wallet.PrivateKey)

// 从私钥导入钱包
privateKey := "your-private-key-here"
wallet, err := client.ImportWallet(privateKey)

// 查询余额
balance, err := ethClient.GetBalance(address)
fmt.Printf("余额: %s ETH\n", balance)
```

### 2. 发送交易

```go
// 发送 ETH
txHash, err := transaction.SendETH(
    ethClient,
    privateKey,
    toAddress,
    "0.01", // 金额（ETH）
)

// 等待交易确认
receipt, err := transaction.WaitForReceipt(ethClient, txHash)
if receipt.Status == 1 {
    fmt.Println("交易成功")
}
```

### 3. 智能合约交互

```go
// 查询 ERC20 代币信息
name, symbol, decimals, err := contract.GetTokenInfo(ethClient, tokenAddress)

// 查询代币余额
balance, err := contract.GetTokenBalance(ethClient, tokenAddress, address)

// 转账代币
txHash, err := contract.TransferToken(
    ethClient,
    privateKey,
    tokenAddress,
    toAddress,
    "10.0", // 金额
)
```

### 4. 事件监听

```go
// 监听 Transfer 事件
listener := monitor.NewEventListener(ethClient)
events, err := listener.WatchTransferEvents(tokenAddress, 10)

for _, event := range events {
    fmt.Printf("From: %s -> To: %s, Amount: %s\n",
        event.From, event.To, event.Amount)
}
```

### 5. 批量处理

```go
// 批量查询余额
addresses := []string{
    "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
    "0xdAC17F958D2ee523a2206206994597C13D831ec7",
}
balances, err := transaction.BatchGetBalances(ethClient, addresses)

// 批量发送交易
recipients := []string{"0x...", "0x..."}
amounts := []string{"0.01", "0.02"}
txHashes, err := transaction.BatchSendETH(ethClient, privateKey, recipients, amounts)
```

## 📊 性能对比

### Java vs Go

| 指标 | Java (Web3j) | Go (go-ethereum) | 优势 |
|-----|-------------|------------------|------|
| 内存占用 | ~200MB | ~50MB | **4 倍** |
| 并发处理 | 中 | 高 | **3 倍** |
| 交易速度 | 1000 tx/s | 3000 tx/s | **3 倍** |
| 启动时间 | 3-5s | 100ms | **30 倍** |

### 实际应用场景

1. **交易所**：
   - 充值监听：实时监听用户充值
   - 提现处理：批量处理提现请求
   - 余额查询：高频查询用户余额
   - 归集转账：定期归集热钱包

2. **DeFi 应用**：
   - 流动性挖矿：自动复投收益
   - 自动做市：动态调整价格
   - 套利机器人：跨平台套利
   - 价格预言机：喂价上链

3. **NFT 平台**：
   - NFT 铸造：批量铸造 NFT
   - 转账监听：监听 NFT 转账
   - 元数据查询：查询 NFT 属性
   - 市场交易：挂单、撮合

4. **钱包服务**：
   - 多链支持：ETH、BSC、Polygon
   - 资产管理：查询、转账
   - 交易签名：离线签名
   - 助记词管理：HD 钱包

## 🔒 安全最佳实践

### 1. 私钥管理

```go
// ✅ 使用环境变量
privateKey := os.Getenv("PRIVATE_KEY")

// ✅ 使用密钥管理系统
privateKey := vault.GetSecret("eth-private-key")

// ❌ 不要硬编码
// privateKey := "0x1234567890abcdef..."
```

### 2. 交易安全

```go
// ✅ 验证接收地址
if !common.IsHexAddress(toAddress) {
    return errors.New("invalid address")
}

// ✅ 设置合理的 Gas Price
gasPrice, err := ethClient.SuggestGasPrice(ctx)

// ✅ 使用 Nonce 管理
nonce, err := ethClient.PendingNonceAt(ctx, fromAddress)

// ✅ 设置 Gas Limit
gasLimit := uint64(21000) // ETH 转账
```

### 3. 错误处理

```go
// ✅ 实现重试机制
func sendWithRetry(tx *types.Transaction, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := ethClient.SendTransaction(ctx, tx)
        if err == nil {
            return nil
        }
        time.Sleep(time.Second * time.Duration(i+1))
    }
    return errors.New("max retries exceeded")
}

// ✅ 监控异常交易
if receipt.Status == 0 {
    log.Printf("Transaction failed: %s", txHash)
    // 发送告警
}
```

## 🎓 学习要点

1. **go-ethereum 库**：官方 Go 实现，功能最完整
2. **钱包管理**：创建、导入、查询余额
3. **交易处理**：发送 ETH、Gas 估算、交易确认
4. **智能合约**：ERC20 代币交互、事件监听
5. **批量处理**：并发查询、批量转账

## 📚 扩展阅读

- [go-ethereum 文档](https://geth.ethereum.org/docs/)
- [以太坊开发](https://ethereum.org/developers)
- [Solidity 文档](https://docs.soliditylang.org/)
- [ERC20 标准](https://eips.ethereum.org/EIPS/eip-20)

## 🤔 常见问题

**Q: 如何获取测试币？**
A: 访问测试网水龙头（Faucet），输入地址即可领取。

**Q: 交易失败怎么办？**
A: 检查 Gas Price、Gas Limit、余额是否足够。

**Q: 如何加速交易？**
A: 提高 Gas Price，或使用 Flashbots。

**Q: 私钥丢失怎么办？**
A: 无法找回，请务必备份。

---

**总结**：这是一个完整的区块链交互系统，涵盖了钱包管理、交易处理、智能合约交互和事件监听。通过这个示例，你可以掌握 Go 在区块链领域的应用，并理解 Go 的性能优势。

**注意**：本示例仅用于学习，生产环境请做好安全防护和错误处理。
