package models

import (
	"time"
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	APIKey    string    `json:"api_key"`
	APISecret string    `json:"-"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Wallet struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	Currency           string    `json:"currency"`
	Address            string    `json:"address"`
	PrivateKeyEncrypted string   `json:"-"`
	Balance            float64   `json:"balance"`
	BlockchainNetwork  string    `json:"blockchain_network"`
	DerivationPath     string    `json:"derivation_path,omitempty"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type PaymentRequest struct {
	ID             string                 `json:"id"`
	UserID         string                 `json:"user_id"`
	WalletID       string                 `json:"wallet_id"`
	Amount         float64                `json:"amount"`
	Currency       string                 `json:"currency"`
	ExpectedAmount float64                `json:"expected_amount"`
	ReceivedAmount float64                `json:"received_amount"`
	Status         string                 `json:"status"`
	CallbackURL    string                 `json:"callback_url,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	ExpiresAt      *time.Time             `json:"expires_at,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type Transaction struct {
	ID               string    `json:"id"`
	PaymentRequestID *string   `json:"payment_request_id,omitempty"`
	WalletID         string    `json:"wallet_id"`
	TxHash           string    `json:"tx_hash"`
	FromAddress      string    `json:"from_address"`
	ToAddress        string    `json:"to_address"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	Confirmations    int       `json:"confirmations"`
	BlockchainNetwork string   `json:"blockchain_network"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	ConfirmedAt      *time.Time `json:"confirmed_at,omitempty"`
}

type Webhook struct {
	ID               string                 `json:"id"`
	PaymentRequestID string                 `json:"payment_request_id"`
	URL              string                 `json:"url"`
	EventType        string                 `json:"event_type"`
	Payload          map[string]interface{} `json:"payload"`
	ResponseStatus   *int                   `json:"response_status,omitempty"`
	RetryCount       int                    `json:"retry_count"`
	NextRetryAt      *time.Time             `json:"next_retry_at,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	DeliveredAt      *time.Time             `json:"delivered_at,omitempty"`
}

type ExchangeRate struct {
	ID           string    `json:"id"`
	FromCurrency string    `json:"from_currency"`
	ToCurrency   string    `json:"to_currency"`
	Rate         float64   `json:"rate"`
	Source       string    `json:"source"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Withdrawal struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	WalletID    string     `json:"wallet_id"`
	ToAddress   string     `json:"to_address"`
	Amount      float64    `json:"amount"`
	Currency    string     `json:"currency"`
	TxHash      *string    `json:"tx_hash,omitempty"`
	Fee         float64    `json:"fee"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
}

const (
	StatusActive    = "active"
	StatusInactive  = "inactive"
	StatusPending   = "pending"
	StatusPartial   = "partial"
	StatusCompleted = "completed"
	StatusExpired   = "expired"
	StatusFailed    = "failed"
	StatusProcessing = "processing"
)

const (
	CurrencyBTC  = "BTC"
	CurrencyETH  = "ETH"
	CurrencyBNB  = "BNB"
	CurrencyUSDT = "USDT"
	CurrencyUSDC = "USDC"
	CurrencyDAI  = "DAI"
	CurrencyTON  = "TON"
)

const (
	NetworkBitcoin  = "bitcoin"
	NetworkEthereum = "ethereum"
	NetworkBSC      = "bsc"
	NetworkTON      = "ton"
	NetworkTron     = "tron"
)

const (
	EventPaymentReceived  = "payment.received"
	EventPaymentConfirmed = "payment.confirmed"
	EventPaymentExpired   = "payment.expired"
	EventWithdrawalComplete = "withdrawal.completed"
)
