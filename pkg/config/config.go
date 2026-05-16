package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Blockchain BlockchainConfig
	Security  SecurityConfig
	Webhook   WebhookConfig
	Exchange  ExchangeConfig
	Worker    WorkerConfig
	Logging   LoggingConfig
}

type ServerConfig struct {
	Port       string
	Env        string
	APIVersion string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type BlockchainConfig struct {
	Bitcoin  ChainConfig
	Ethereum ChainConfig
	BSC      ChainConfig
	TON      ChainConfig
	Tron     ChainConfig
}

type ChainConfig struct {
	RPCURL        string
	TestnetRPCURL string
	APIKey        string
	Testnet       bool
}

type SecurityConfig struct {
	EncryptionKey  string
	APIKeyLength   int
	RateLimitReqs  int
	RateLimitWindow int
	MaxWithdrawal  float64
}

type WebhookConfig struct {
	MaxRetries  int
	RetryDelay  int
	Timeout     int
}

type ExchangeConfig struct {
	CoinGeckoURL    string
	CoinGeckoAPIKey string
	UpdateInterval  int
}

type WorkerConfig struct {
	PaymentMonitorInterval int
	ConfirmationBTC        int
	ConfirmationETH        int
	ConfirmationBSC        int
	ConfirmationTON        int
}

type LoggingConfig struct {
	Level  string
	Format string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:       getEnv("PORT", "8080"),
			Env:        getEnv("ENV", "development"),
			APIVersion: getEnv("API_VERSION", "v1"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "crypto_gateway"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Blockchain: BlockchainConfig{
			Bitcoin: ChainConfig{
				RPCURL:  getEnv("BITCOIN_RPC_URL", "https://blockstream.info/api"),
				Testnet: getEnvBool("BITCOIN_TESTNET", true),
			},
			Ethereum: ChainConfig{
				RPCURL:        getEnv("ETHEREUM_RPC_URL", ""),
				TestnetRPCURL: getEnv("ETHEREUM_TESTNET_RPC_URL", ""),
				Testnet:       getEnvBool("ETHEREUM_TESTNET", true),
			},
			BSC: ChainConfig{
				RPCURL:        getEnv("BSC_RPC_URL", "https://bsc-dataseed.binance.org"),
				TestnetRPCURL: getEnv("BSC_TESTNET_RPC_URL", "https://data-seed-prebsc-1-s1.binance.org:8545"),
				Testnet:       getEnvBool("BSC_TESTNET", true),
			},
			TON: ChainConfig{
				RPCURL:  getEnv("TON_RPC_URL", "https://toncenter.com/api/v2/jsonRPC"),
				APIKey:  getEnv("TON_API_KEY", ""),
				Testnet: getEnvBool("TON_TESTNET", true),
			},
			Tron: ChainConfig{
				RPCURL:  getEnv("TRON_RPC_URL", "https://api.trongrid.io"),
				APIKey:  getEnv("TRON_API_KEY", ""),
				Testnet: getEnvBool("TRON_TESTNET", true),
			},
		},
		Security: SecurityConfig{
			EncryptionKey:   getEnv("ENCRYPTION_KEY", ""),
			APIKeyLength:    getEnvInt("API_KEY_LENGTH", 32),
			RateLimitReqs:   getEnvInt("RATE_LIMIT_REQUESTS", 100),
			RateLimitWindow: getEnvInt("RATE_LIMIT_WINDOW", 60),
			MaxWithdrawal:   getEnvFloat("MAX_WITHDRAWAL_AMOUNT", 10000),
		},
		Webhook: WebhookConfig{
			MaxRetries: getEnvInt("WEBHOOK_MAX_RETRIES", 5),
			RetryDelay: getEnvInt("WEBHOOK_RETRY_DELAY", 60),
			Timeout:    getEnvInt("WEBHOOK_TIMEOUT", 30),
		},
		Exchange: ExchangeConfig{
			CoinGeckoURL:    getEnv("COINGECKO_API_URL", "https://api.coingecko.com/api/v3"),
			CoinGeckoAPIKey: getEnv("COINGECKO_API_KEY", ""),
			UpdateInterval:  getEnvInt("RATE_UPDATE_INTERVAL", 300),
		},
		Worker: WorkerConfig{
			PaymentMonitorInterval: getEnvInt("PAYMENT_MONITOR_INTERVAL", 30),
			ConfirmationBTC:        getEnvInt("CONFIRMATION_REQUIRED_BTC", 3),
			ConfirmationETH:        getEnvInt("CONFIRMATION_REQUIRED_ETH", 12),
			ConfirmationBSC:        getEnvInt("CONFIRMATION_REQUIRED_BSC", 15),
			ConfirmationTON:        getEnvInt("CONFIRMATION_REQUIRED_TON", 1),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.Password == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	if c.Security.EncryptionKey == "" {
		return fmt.Errorf("ENCRYPTION_KEY is required")
	}
	if len(c.Security.EncryptionKey) != 32 {
		return fmt.Errorf("ENCRYPTION_KEY must be exactly 32 bytes")
	}
	return nil
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.DBName,
		c.Database.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}
