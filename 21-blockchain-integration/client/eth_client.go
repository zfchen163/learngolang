package client

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// EthClient 以太坊客户端封装
type EthClient struct {
	client *ethclient.Client
	ctx    context.Context
}

// Wallet 钱包结构
type Wallet struct {
	Address    string
	PrivateKey string
}

// NewEthClient 创建以太坊客户端
func NewEthClient(nodeURL string) (*EthClient, error) {
	client, err := ethclient.Dial(nodeURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ethereum node: %v", err)
	}

	return &EthClient{
		client: client,
		ctx:    context.Background(),
	}, nil
}

// Close 关闭客户端
func (ec *EthClient) Close() {
	ec.client.Close()
}

// GetBalance 查询 ETH 余额
func (ec *EthClient) GetBalance(address string) (string, error) {
	account := common.HexToAddress(address)
	balance, err := ec.client.BalanceAt(ec.ctx, account, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get balance: %v", err)
	}

	// 转换为 ETH（1 ETH = 10^18 Wei）
	ethBalance := new(big.Float).Quo(
		new(big.Float).SetInt(balance),
		big.NewFloat(1e18),
	)

	return ethBalance.String(), nil
}

// CreateWallet 创建新钱包
func CreateWallet() (*Wallet, error) {
	// 生成私钥
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %v", err)
	}

	// 获取公钥
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to cast public key to ECDSA")
	}

	// 获取地址
	address := crypto.PubkeyToAddress(*publicKeyECDSA)

	// 导出私钥
	privateKeyBytes := crypto.FromECDSA(privateKey)

	return &Wallet{
		Address:    address.Hex(),
		PrivateKey: fmt.Sprintf("0x%x", privateKeyBytes),
	}, nil
}

// ImportWallet 从私钥导入钱包
func ImportWallet(privateKeyHex string) (*Wallet, error) {
	// 移除 0x 前缀
	if len(privateKeyHex) > 2 && privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}

	// 解析私钥
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %v", err)
	}

	// 获取地址
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to cast public key to ECDSA")
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA)

	return &Wallet{
		Address:    address.Hex(),
		PrivateKey: "0x" + privateKeyHex,
	}, nil
}

/*
以太坊客户端使用说明：

1. 连接节点：
   - 本地节点：http://localhost:8545
   - Infura：https://mainnet.infura.io/v3/YOUR-PROJECT-ID
   - Alchemy：https://eth-mainnet.alchemyapi.io/v2/YOUR-API-KEY

2. 测试网：
   - Goerli：https://goerli.infura.io/v3/YOUR-PROJECT-ID
   - Sepolia：https://sepolia.infura.io/v3/YOUR-PROJECT-ID

3. 钱包管理：
   - 创建钱包：CreateWallet()
   - 导入钱包：ImportWallet(privateKey)
   - 查询余额：GetBalance(address)

4. 安全提示：
   ⚠️  私钥是账户的唯一凭证，丢失无法找回
   ⚠️  永远不要泄露私钥
   ⚠️  不要在代码中硬编码私钥
   ⚠️  使用环境变量或密钥管理系统

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     功能        │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 连接节点        │ Web3j.build()    │ ethclient.Dial()│
│ 查询余额        │ getBalance()     │ BalanceAt()     │
│ 创建钱包        │ Credentials      │ crypto.Generate │
│ 性能            │ 中               │ 高              │
└─────────────────┴──────────────────┴─────────────────┘
*/
