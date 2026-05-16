package common

type WalletInfo struct {
	Address    string
	PrivateKey string
	PublicKey  string
	Mnemonic   string
	Path       string
}

type Balance struct {
	Confirmed   float64
	Unconfirmed float64
	Total       float64
}

type TransactionInfo struct {
	Hash          string
	From          string
	To            string
	Amount        float64
	Confirmations int
	BlockNumber   uint64
	Timestamp     int64
}

type WalletManager interface {
	GenerateWallet() (*WalletInfo, error)
	GetBalance(address string) (*Balance, error)
	SendTransaction(privateKey, toAddress string, amount float64) (string, error)
	GetTransaction(txHash string) (*TransactionInfo, error)
	ValidateAddress(address string) bool
}
