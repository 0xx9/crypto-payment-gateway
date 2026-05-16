package service

import (
	"fmt"

	"github.com/crypto-payment-gateway/internal/blockchain/bitcoin"
	"github.com/crypto-payment-gateway/internal/blockchain/bsc"
	commonTypes "github.com/crypto-payment-gateway/internal/blockchain/common"
	"github.com/crypto-payment-gateway/internal/blockchain/ethereum"
	"github.com/crypto-payment-gateway/internal/blockchain/ton"
	"github.com/crypto-payment-gateway/internal/models"
	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/crypto-payment-gateway/pkg/config"
	"github.com/crypto-payment-gateway/pkg/utils"
)

type WalletService struct {
	walletRepo *repository.WalletRepository
	cfg        *config.Config
	btcManager *bitcoin.BitcoinManager
	ethManager *ethereum.EthereumManager
	bscManager *bsc.BSCManager
	tonManager *ton.TONManager
}

func NewWalletService(walletRepo *repository.WalletRepository, cfg *config.Config) (*WalletService, error) {
	btcManager := bitcoin.NewBitcoinManager(cfg.Blockchain.Bitcoin.RPCURL, cfg.Blockchain.Bitcoin.Testnet)
	
	ethRPCURL := cfg.Blockchain.Ethereum.RPCURL
	if cfg.Blockchain.Ethereum.Testnet {
		ethRPCURL = cfg.Blockchain.Ethereum.TestnetRPCURL
	}
	ethManager, err := ethereum.NewEthereumManager(ethRPCURL, cfg.Blockchain.Ethereum.Testnet)
	if err != nil {
		return nil, fmt.Errorf("failed to create ethereum manager: %w", err)
	}
	
	bscRPCURL := cfg.Blockchain.BSC.RPCURL
	if cfg.Blockchain.BSC.Testnet {
		bscRPCURL = cfg.Blockchain.BSC.TestnetRPCURL
	}
	bscManager, err := bsc.NewBSCManager(bscRPCURL, cfg.Blockchain.BSC.Testnet)
	if err != nil {
		return nil, fmt.Errorf("failed to create bsc manager: %w", err)
	}
	
	tonManager, err := ton.NewTONManager(cfg.Blockchain.TON.Testnet)
	if err != nil {
		return nil, fmt.Errorf("failed to create ton manager: %w", err)
	}
	
	return &WalletService{
		walletRepo: walletRepo,
		cfg:        cfg,
		btcManager: btcManager,
		ethManager: ethManager,
		bscManager: bscManager,
		tonManager: tonManager,
	}, nil
}

func (s *WalletService) CreateWallet(userID, currency string) (*models.Wallet, error) {
	network := s.getNetworkForCurrency(currency)
	
	existing, err := s.walletRepo.GetByUserAndCurrency(userID, currency, network)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	
	var walletInfo interface{}
	var genErr error
	
	switch network {
	case models.NetworkBitcoin:
		walletInfo, genErr = s.btcManager.GenerateWallet()
	case models.NetworkEthereum:
		walletInfo, genErr = s.ethManager.GenerateWallet()
	case models.NetworkBSC:
		walletInfo, genErr = s.bscManager.GenerateWallet()
	case models.NetworkTON:
		walletInfo, genErr = s.tonManager.GenerateWalletSimple()
	default:
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}
	
	if genErr != nil {
		return nil, fmt.Errorf("failed to generate wallet: %w", genErr)
	}
	
	wi := walletInfo.(*commonTypes.WalletInfo)
	
	encryptedPrivateKey, err := utils.EncryptAES(wi.PrivateKey, []byte(s.cfg.Security.EncryptionKey))
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt private key: %w", err)
	}
	
	wallet := &models.Wallet{
		UserID:              userID,
		Currency:            currency,
		Address:             wi.Address,
		PrivateKeyEncrypted: encryptedPrivateKey,
		Balance:             0,
		BlockchainNetwork:   network,
		DerivationPath:      wi.Path,
		Status:              models.StatusActive,
	}
	
	if err := s.walletRepo.Create(wallet); err != nil {
		return nil, fmt.Errorf("failed to save wallet: %w", err)
	}
	
	return wallet, nil
}

func (s *WalletService) GetWalletBalance(walletID string) (float64, error) {
	wallet, err := s.walletRepo.GetByID(walletID)
	if err != nil {
		return 0, err
	}
	
	var balance float64
	
	switch wallet.BlockchainNetwork {
	case models.NetworkBitcoin:
		bal, err := s.btcManager.GetBalance(wallet.Address)
		if err != nil {
			return 0, err
		}
		balance = bal.Total
	case models.NetworkEthereum:
		bal, err := s.ethManager.GetBalance(wallet.Address)
		if err != nil {
			return 0, err
		}
		balance = bal.Total
	case models.NetworkBSC:
		bal, err := s.bscManager.GetBalance(wallet.Address)
		if err != nil {
			return 0, err
		}
		balance = bal.Total
	case models.NetworkTON:
		bal, err := s.tonManager.GetBalance(wallet.Address)
		if err != nil {
			return 0, err
		}
		balance = bal.Total
	default:
		return 0, fmt.Errorf("unsupported network: %s", wallet.BlockchainNetwork)
	}
	
	if err := s.walletRepo.UpdateBalance(walletID, balance); err != nil {
		return balance, err
	}
	
	return balance, nil
}

func (s *WalletService) GetUserWallets(userID string) ([]*models.Wallet, error) {
	return s.walletRepo.GetByUserID(userID)
}

func (s *WalletService) GetWallet(walletID string) (*models.Wallet, error) {
	return s.walletRepo.GetByID(walletID)
}

func (s *WalletService) getNetworkForCurrency(currency string) string {
	switch currency {
	case models.CurrencyBTC:
		return models.NetworkBitcoin
	case models.CurrencyETH, models.CurrencyUSDT, models.CurrencyUSDC, models.CurrencyDAI:
		return models.NetworkEthereum
	case models.CurrencyBNB:
		return models.NetworkBSC
	case models.CurrencyTON:
		return models.NetworkTON
	default:
		return models.NetworkEthereum
	}
}
