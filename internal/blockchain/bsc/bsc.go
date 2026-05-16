package bsc

import (
	"github.com/crypto-payment-gateway/internal/blockchain/ethereum"
)

type BSCManager struct {
	*ethereum.EthereumManager
}

func NewBSCManager(rpcURL string, testnet bool) (*BSCManager, error) {
	ethManager, err := ethereum.NewEthereumManager(rpcURL, testnet)
	if err != nil {
		return nil, err
	}

	return &BSCManager{
		EthereumManager: ethManager,
	}, nil
}
