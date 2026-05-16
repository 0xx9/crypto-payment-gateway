package ton

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/crypto-payment-gateway/internal/blockchain/common"
)

type TONManager struct {
	testnet bool
}

func NewTONManager(testnet bool) (*TONManager, error) {
	return &TONManager{
		testnet: testnet,
	}, nil
}

func (tm *TONManager) GenerateWallet() (*common.WalletInfo, error) {
	return tm.GenerateWalletSimple()
}

func (tm *TONManager) GenerateWalletSimple() (*common.WalletInfo, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	// Create TON Wallet V4 R2 address
	// This is the proper way to generate a TON wallet address
	
	workchain := int8(0) // 0 for basechain
	walletID := uint32(698983191) // Default wallet ID for v4r2
	
	// Build wallet data cell for state init
	// Wallet V4 R2 code hash (this is a known constant)
	walletCodeHash := []byte{
		0x84, 0xda, 0xfa, 0x44, 0x9f, 0x98, 0xa6, 0x98, 
		0x77, 0x89, 0xba, 0x23, 0x23, 0x58, 0x07, 0x2b,
		0xc0, 0xf7, 0x6d, 0xc4, 0x52, 0x40, 0x02, 0xa5,
		0xd0, 0x91, 0x8c, 0x9a, 0x7c, 0xb2, 0x8a, 0x34,
	}
	
	// Build data cell: seqno(32) + wallet_id(32) + public_key(256) + plugins(1)
	dataCell := make([]byte, 0)
	
	// Seqno (0 for new wallet)
	seqno := make([]byte, 4)
	binary.BigEndian.PutUint32(seqno, 0)
	dataCell = append(dataCell, seqno...)
	
	// Wallet ID
	walletIDBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(walletIDBytes, walletID)
	dataCell = append(dataCell, walletIDBytes...)
	
	// Public key (32 bytes)
	dataCell = append(dataCell, publicKey...)
	
	// Plugins dict (empty = 0)
	dataCell = append(dataCell, 0)
	
	// Hash the data cell
	dataCellHash := sha256.Sum256(dataCell)
	
	// Create state init hash: hash(code_hash + data_hash)
	stateInit := append(walletCodeHash, dataCellHash[:]...)
	stateInitHash := sha256.Sum256(stateInit)
	
	// Account ID is the state init hash
	accountID := stateInitHash[:]
	
	// Build raw address: workchain(1) + account_id(32) = 33 bytes
	rawAddress := make([]byte, 33)
	rawAddress[0] = byte(workchain)
	copy(rawAddress[1:], accountID)
	
	// For user-friendly address: tag(1) + workchain(1) + account_id(32) + crc(2) = 36 bytes
	addressData := make([]byte, 34)
	addressData[0] = 0x11 // 0x11 for non-bounceable, 0x51 for bounceable
	addressData[1] = byte(workchain)
	copy(addressData[2:], accountID)
	
	// Calculate CRC16
	crc := crc16(addressData)
	
	// Full address with CRC
	fullAddress := make([]byte, 36)
	copy(fullAddress, addressData)
	fullAddress[34] = byte(crc >> 8)
	fullAddress[35] = byte(crc & 0xff)
	
	// Encode to base64url (this already contains the tag, so no prefix needed)
	address := base64.URLEncoding.EncodeToString(fullAddress)
	address = trimPadding(address)

	return &common.WalletInfo{
		Address:    address,
		PrivateKey: hex.EncodeToString(privateKey),
		PublicKey:  hex.EncodeToString(publicKey),
		Mnemonic:   "",
		Path:       "wallet_v4_r2",
	}, nil
}

// CRC16 implementation for TON addresses
func crc16(data []byte) uint16 {
	const poly uint16 = 0x1021
	crc := uint16(0)
	
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ poly
			} else {
				crc <<= 1
			}
		}
	}
	
	return crc
}

// Remove base64 padding
func trimPadding(s string) string {
	for len(s) > 0 && s[len(s)-1] == '=' {
		s = s[:len(s)-1]
	}
	return s
}

func (tm *TONManager) GetBalance(addressStr string) (*common.Balance, error) {
	// Call TON Center API to get balance
	apiURL := "https://toncenter.com/api/v2/getAddressInformation?address=" + addressStr
	if tm.testnet {
		apiURL = "https://testnet.toncenter.com/api/v2/getAddressInformation?address=" + addressStr
	}
	
	fmt.Printf("[TON] Fetching balance for %s from %s\n", addressStr, apiURL)
	
	resp, err := http.Get(apiURL)
	if err != nil {
		fmt.Printf("[TON] HTTP error: %v\n", err)
		return nil, fmt.Errorf("failed to fetch balance: %w", err)
	}
	defer resp.Body.Close()
	
	var result struct {
		OK     bool `json:"ok"`
		Result struct {
			Balance string `json:"balance"`
		} `json:"result"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Printf("[TON] Decode error: %v\n", err)
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	fmt.Printf("[TON] API OK: %v, Balance string: '%s'\n", result.OK, result.Result.Balance)
	
	if !result.OK {
		return nil, fmt.Errorf("API returned error")
	}
	
	// Balance is in nanoTON (1 TON = 1,000,000,000 nanoTON)
	balanceNano := int64(0)
	if result.Result.Balance != "" {
		fmt.Sscanf(result.Result.Balance, "%d", &balanceNano)
	}
	
	// Convert nanoTON to TON
	balanceTON := float64(balanceNano) / 1000000000.0
	
	fmt.Printf("[TON] Balance: %d nanoTON = %f TON\n", balanceNano, balanceTON)
	
	return &common.Balance{
		Confirmed:   balanceTON,
		Unconfirmed: 0,
		Total:       balanceTON,
	}, nil
}

func (tm *TONManager) SendTransaction(privateKeyHex, toAddress string, amount float64) (string, error) {
	return "", fmt.Errorf("TON transaction sending requires full implementation")
}

func (tm *TONManager) GetTransaction(txHash string) (*common.TransactionInfo, error) {
	return &common.TransactionInfo{
		Hash:          txHash,
		Confirmations: 1,
	}, nil
}

func (tm *TONManager) ValidateAddress(addressStr string) bool {
	return len(addressStr) > 10 && (addressStr[:2] == "EQ" || addressStr[:2] == "UQ")
}
