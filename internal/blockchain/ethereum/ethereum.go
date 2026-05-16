package ethereum

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	commonTypes "github.com/crypto-payment-gateway/internal/blockchain/common"
	"github.com/tyler-smith/go-bip39"
)

type EthereumManager struct {
	client  *ethclient.Client
	rpcURL  string
	testnet bool
	chainID *big.Int
}

func NewEthereumManager(rpcURL string, testnet bool) (*EthereumManager, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ethereum node: %w", err)
	}

	chainID := big.NewInt(1)
	if testnet {
		chainID = big.NewInt(11155111)
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if id, err := client.ChainID(ctx); err == nil {
		chainID = id
	}

	return &EthereumManager{
		client:  client,
		rpcURL:  rpcURL,
		testnet: testnet,
		chainID: chainID,
	}, nil
}

func (em *EthereumManager) GenerateWallet() (*commonTypes.WalletInfo, error) {
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return nil, fmt.Errorf("failed to generate entropy: %w", err)
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, fmt.Errorf("failed to generate mnemonic: %w", err)
	}

	seed := bip39.NewSeed(mnemonic, "")
	
	privateKey, err := crypto.ToECDSA(seed[:32])
	if err != nil {
		return nil, fmt.Errorf("failed to create private key: %w", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("failed to cast public key to ECDSA")
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	privateKeyBytes := crypto.FromECDSA(privateKey)

	return &commonTypes.WalletInfo{
		Address:    address.Hex(),
		PrivateKey: fmt.Sprintf("%x", privateKeyBytes),
		PublicKey:  fmt.Sprintf("%x", crypto.FromECDSAPub(publicKeyECDSA)),
		Mnemonic:   mnemonic,
		Path:       "m/44'/60'/0'/0/0",
	}, nil
}

func (em *EthereumManager) GetBalance(address string) (*commonTypes.Balance, error) {
	account := common.HexToAddress(address)
	balance, err := em.client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	pendingBalance, err := em.client.PendingBalanceAt(context.Background(), account)
	if err != nil {
		pendingBalance = balance
	}

	balanceEth := new(big.Float).Quo(new(big.Float).SetInt(balance), big.NewFloat(1e18))
	pendingBalanceEth := new(big.Float).Quo(new(big.Float).SetInt(pendingBalance), big.NewFloat(1e18))

	confirmed, _ := balanceEth.Float64()
	pending, _ := pendingBalanceEth.Float64()
	unconfirmed := pending - confirmed

	return &commonTypes.Balance{
		Confirmed:   confirmed,
		Unconfirmed: unconfirmed,
		Total:       pending,
	}, nil
}

func (em *EthereumManager) SendTransaction(privateKeyHex, toAddress string, amount float64) (string, error) {
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("invalid private key: %w", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("failed to cast public key")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := em.client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get nonce: %w", err)
	}

	gasPrice, err := em.client.SuggestGasPrice(context.Background())
	if err != nil {
		return "", fmt.Errorf("failed to get gas price: %w", err)
	}

	toAddr := common.HexToAddress(toAddress)
	value := new(big.Float).Mul(big.NewFloat(amount), big.NewFloat(1e18))
	valueInt, _ := value.Int(nil)

	gasLimit := uint64(21000)

	tx := types.NewTransaction(nonce, toAddr, valueInt, gasLimit, gasPrice, nil)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(em.chainID), privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign transaction: %w", err)
	}

	err = em.client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return signedTx.Hash().Hex(), nil
}

func (em *EthereumManager) GetTransaction(txHash string) (*commonTypes.TransactionInfo, error) {
	hash := common.HexToHash(txHash)
	tx, isPending, err := em.client.TransactionByHash(context.Background(), hash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	var from string
	if msg, err := tx.AsMessage(types.NewEIP155Signer(em.chainID), nil); err == nil {
		from = msg.From().Hex()
	}

	to := ""
	if tx.To() != nil {
		to = tx.To().Hex()
	}

	value := new(big.Float).Quo(new(big.Float).SetInt(tx.Value()), big.NewFloat(1e18))
	amount, _ := value.Float64()

	confirmations := 0
	var blockNumber uint64
	var timestamp int64

	if !isPending {
		receipt, err := em.client.TransactionReceipt(context.Background(), hash)
		if err == nil {
			blockNumber = receipt.BlockNumber.Uint64()
			currentBlock, err := em.client.BlockNumber(context.Background())
			if err == nil {
				confirmations = int(currentBlock - blockNumber)
			}

			block, err := em.client.BlockByNumber(context.Background(), receipt.BlockNumber)
			if err == nil {
				timestamp = int64(block.Time())
			}
		}
	}

	return &commonTypes.TransactionInfo{
		Hash:          tx.Hash().Hex(),
		From:          from,
		To:            to,
		Amount:        amount,
		Confirmations: confirmations,
		BlockNumber:   blockNumber,
		Timestamp:     timestamp,
	}, nil
}

func (em *EthereumManager) ValidateAddress(address string) bool {
	return common.IsHexAddress(address)
}

func (em *EthereumManager) GetCurrentBlockNumber() (uint64, error) {
	return em.client.BlockNumber(context.Background())
}

func (em *EthereumManager) GetTransactionReceipt(txHash string) (*types.Receipt, error) {
	hash := common.HexToHash(txHash)
	return em.client.TransactionReceipt(context.Background(), hash)
}

func (em *EthereumManager) EstimateGas(from, to string, amount float64) (uint64, error) {
	fromAddr := common.HexToAddress(from)
	toAddr := common.HexToAddress(to)
	
	value := new(big.Float).Mul(big.NewFloat(amount), big.NewFloat(1e18))
	valueInt, _ := value.Int(nil)

	msg := ethereum.CallMsg{
		From:  fromAddr,
		To:    &toAddr,
		Value: valueInt,
	}

	return em.client.EstimateGas(context.Background(), msg)
}

func (em *EthereumManager) Close() {
	if em.client != nil {
		em.client.Close()
	}
}
