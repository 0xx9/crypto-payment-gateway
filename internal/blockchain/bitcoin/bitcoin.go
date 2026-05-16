package bitcoin

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/crypto-payment-gateway/internal/blockchain/common"
	"github.com/tyler-smith/go-bip39"
)

type BitcoinManager struct {
	rpcURL  string
	network *chaincfg.Params
	testnet bool
}

func NewBitcoinManager(rpcURL string, testnet bool) *BitcoinManager {
	network := &chaincfg.MainNetParams
	if testnet {
		network = &chaincfg.TestNet3Params
	}

	return &BitcoinManager{
		rpcURL:  rpcURL,
		network: network,
		testnet: testnet,
	}
}

func (bm *BitcoinManager) GenerateWallet() (*common.WalletInfo, error) {
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return nil, fmt.Errorf("failed to generate entropy: %w", err)
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, fmt.Errorf("failed to generate mnemonic: %w", err)
	}

	seed := bip39.NewSeed(mnemonic, "")
	
	privKey, _ := btcec.PrivKeyFromBytes(seed[:32])
	
	wif, err := btcutil.NewWIF(privKey, bm.network, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create WIF: %w", err)
	}

	pubKeyHash := btcutil.Hash160(wif.SerializePubKey())
	addr, err := btcutil.NewAddressPubKeyHash(pubKeyHash, bm.network)
	if err != nil {
		return nil, fmt.Errorf("failed to create address: %w", err)
	}

	return &common.WalletInfo{
		Address:    addr.EncodeAddress(),
		PrivateKey: wif.String(),
		PublicKey:  hex.EncodeToString(wif.SerializePubKey()),
		Mnemonic:   mnemonic,
		Path:       "m/44'/0'/0'/0/0",
	}, nil
}

func (bm *BitcoinManager) GetBalance(address string) (*common.Balance, error) {
	if bm.testnet {
		url := fmt.Sprintf("%s/testnet/api/address/%s", bm.rpcURL, address)
		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("failed to get balance: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		var result struct {
			ChainStats struct {
				FundedTxoSum float64 `json:"funded_txo_sum"`
				SpentTxoSum  float64 `json:"spent_txo_sum"`
			} `json:"chain_stats"`
			MempoolStats struct {
				FundedTxoSum float64 `json:"funded_txo_sum"`
				SpentTxoSum  float64 `json:"spent_txo_sum"`
			} `json:"mempool_stats"`
		}

		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}

		confirmed := (result.ChainStats.FundedTxoSum - result.ChainStats.SpentTxoSum) / 100000000
		unconfirmed := (result.MempoolStats.FundedTxoSum - result.MempoolStats.SpentTxoSum) / 100000000

		return &common.Balance{
			Confirmed:   confirmed,
			Unconfirmed: unconfirmed,
			Total:       confirmed + unconfirmed,
		}, nil
	}

	url := fmt.Sprintf("%s/api/address/%s", bm.rpcURL, address)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		ChainStats struct {
			FundedTxoSum float64 `json:"funded_txo_sum"`
			SpentTxoSum  float64 `json:"spent_txo_sum"`
		} `json:"chain_stats"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	balance := (result.ChainStats.FundedTxoSum - result.ChainStats.SpentTxoSum) / 100000000

	return &common.Balance{
		Confirmed:   balance,
		Unconfirmed: 0,
		Total:       balance,
	}, nil
}

func (bm *BitcoinManager) SendTransaction(privateKey, toAddress string, amount float64) (string, error) {
	return "", fmt.Errorf("bitcoin transaction sending requires full node implementation")
}

func (bm *BitcoinManager) GetTransaction(txHash string) (*common.TransactionInfo, error) {
	url := fmt.Sprintf("%s/api/tx/%s", bm.rpcURL, txHash)
	if bm.testnet {
		url = fmt.Sprintf("%s/testnet/api/tx/%s", bm.rpcURL, txHash)
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Txid   string `json:"txid"`
		Status struct {
			Confirmed   bool   `json:"confirmed"`
			BlockHeight uint64 `json:"block_height"`
			BlockTime   int64  `json:"block_time"`
		} `json:"status"`
		Vout []struct {
			Value        float64 `json:"value"`
			ScriptPubKey struct {
				Address string `json:"address"`
			} `json:"scriptpubkey"`
		} `json:"vout"`
		Vin []struct {
			Prevout struct {
				ScriptPubKey struct {
					Address string `json:"address"`
				} `json:"scriptpubkey"`
			} `json:"prevout"`
		} `json:"vin"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	var from, to string
	var amount float64

	if len(result.Vin) > 0 {
		from = result.Vin[0].Prevout.ScriptPubKey.Address
	}
	if len(result.Vout) > 0 {
		to = result.Vout[0].ScriptPubKey.Address
		amount = result.Vout[0].Value / 100000000
	}

	confirmations := 0
	if result.Status.Confirmed {
		confirmations = 1
	}

	return &common.TransactionInfo{
		Hash:          result.Txid,
		From:          from,
		To:            to,
		Amount:        amount,
		Confirmations: confirmations,
		BlockNumber:   result.Status.BlockHeight,
		Timestamp:     result.Status.BlockTime,
	}, nil
}

func (bm *BitcoinManager) ValidateAddress(address string) bool {
	_, err := btcutil.DecodeAddress(address, bm.network)
	return err == nil
}

func (bm *BitcoinManager) MonitorAddress(address string) ([]*common.TransactionInfo, error) {
	url := fmt.Sprintf("%s/api/address/%s/txs", bm.rpcURL, address)
	if bm.testnet {
		url = fmt.Sprintf("%s/testnet/api/address/%s/txs", bm.rpcURL, address)
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to monitor address: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var txs []struct {
		Txid   string `json:"txid"`
		Status struct {
			Confirmed   bool   `json:"confirmed"`
			BlockHeight uint64 `json:"block_height"`
			BlockTime   int64  `json:"block_time"`
		} `json:"status"`
		Vout []struct {
			Value        float64 `json:"value"`
			ScriptPubKey struct {
				Address string `json:"address"`
			} `json:"scriptpubkey"`
		} `json:"vout"`
	}

	if err := json.Unmarshal(body, &txs); err != nil {
		return nil, err
	}

	var transactions []*common.TransactionInfo
	for _, tx := range txs {
		for _, vout := range tx.Vout {
			if vout.ScriptPubKey.Address == address {
				confirmations := 0
				if tx.Status.Confirmed {
					confirmations = 1
				}

				transactions = append(transactions, &common.TransactionInfo{
					Hash:          tx.Txid,
					To:            address,
					Amount:        vout.Value / 100000000,
					Confirmations: confirmations,
					BlockNumber:   tx.Status.BlockHeight,
					Timestamp:     tx.Status.BlockTime,
				})
			}
		}
	}

	return transactions, nil
}

type BlockstreamUTXO struct {
	Txid   string `json:"txid"`
	Vout   int    `json:"vout"`
	Value  int64  `json:"value"`
	Status struct {
		Confirmed bool `json:"confirmed"`
	} `json:"status"`
}

func (bm *BitcoinManager) GetUTXOs(address string) ([]BlockstreamUTXO, error) {
	url := fmt.Sprintf("%s/api/address/%s/utxo", bm.rpcURL, address)
	if bm.testnet {
		url = fmt.Sprintf("%s/testnet/api/address/%s/utxo", bm.rpcURL, address)
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var utxos []BlockstreamUTXO
	if err := json.NewDecoder(resp.Body).Decode(&utxos); err != nil {
		return nil, err
	}

	return utxos, nil
}

func (bm *BitcoinManager) BroadcastTransaction(txHex string) (string, error) {
	url := fmt.Sprintf("%s/api/tx", bm.rpcURL)
	if bm.testnet {
		url = fmt.Sprintf("%s/testnet/api/tx", bm.rpcURL)
	}

	resp, err := http.Post(url, "text/plain", bytes.NewBufferString(txHex))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
