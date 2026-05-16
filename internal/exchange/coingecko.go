package exchange

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/crypto-payment-gateway/pkg/logger"
)

type CoinGeckoService struct {
	apiURL string
	apiKey string
	repo   *repository.ExchangeRateRepository
	cache  map[string]*CachedRate
}

type CachedRate struct {
	Rate      float64
	UpdatedAt time.Time
}

type CoinGeckoResponse struct {
	Prices map[string]float64 `json:"prices"`
}

func NewCoinGeckoService(apiURL, apiKey string, repo *repository.ExchangeRateRepository) *CoinGeckoService {
	return &CoinGeckoService{
		apiURL: apiURL,
		apiKey: apiKey,
		repo:   repo,
		cache:  make(map[string]*CachedRate),
	}
}

func (s *CoinGeckoService) GetRate(fromCurrency, toCurrency string) (float64, error) {
	cacheKey := fmt.Sprintf("%s_%s", fromCurrency, toCurrency)
	
	if cached, ok := s.cache[cacheKey]; ok {
		if time.Since(cached.UpdatedAt) < 5*time.Minute {
			return cached.Rate, nil
		}
	}
	
	rate, err := s.fetchRateFromAPI(fromCurrency, toCurrency)
	if err != nil {
		dbRate, dbErr := s.repo.GetRate(fromCurrency, toCurrency)
		if dbErr == nil && dbRate != nil {
			return dbRate.Rate, nil
		}
		return 0, err
	}
	
	s.cache[cacheKey] = &CachedRate{
		Rate:      rate,
		UpdatedAt: time.Now(),
	}
	
	s.repo.UpsertRate(&models.ExchangeRate{
		FromCurrency: fromCurrency,
		ToCurrency:   toCurrency,
		Rate:         rate,
		Source:       "coingecko",
	})
	
	return rate, nil
}

func (s *CoinGeckoService) fetchRateFromAPI(fromCurrency, toCurrency string) (float64, error) {
	coinID := s.getCoinID(fromCurrency)
	if coinID == "" {
		return 0, fmt.Errorf("unsupported currency: %s", fromCurrency)
	}
	
	url := fmt.Sprintf("%s/simple/price?ids=%s&vs_currencies=%s",
		s.apiURL, coinID, strings.ToLower(toCurrency))
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}
	
	if s.apiKey != "" {
		req.Header.Set("X-CG-API-KEY", s.apiKey)
	}
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API error: %s", string(body))
	}
	
	var result map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}
	
	if prices, ok := result[coinID]; ok {
		if rate, ok := prices[strings.ToLower(toCurrency)]; ok {
			return rate, nil
		}
	}
	
	return 0, fmt.Errorf("rate not found")
}

func (s *CoinGeckoService) getCoinID(currency string) string {
	mapping := map[string]string{
		"BTC":  "bitcoin",
		"ETH":  "ethereum",
		"BNB":  "binancecoin",
		"USDT": "tether",
		"USDC": "usd-coin",
		"DAI":  "dai",
		"TON":  "the-open-network",
	}
	return mapping[currency]
}

func (s *CoinGeckoService) UpdateAllRates() error {
	currencies := []string{"BTC", "ETH", "BNB", "USDT", "USDC", "DAI", "TON"}
	fiatCurrencies := []string{"USD", "EUR", "GBP", "AED", "SAR"}
	
	for _, crypto := range currencies {
		for _, fiat := range fiatCurrencies {
			rate, err := s.fetchRateFromAPI(crypto, fiat)
			if err != nil {
				logger.Error("Failed to fetch rate", map[string]interface{}{
					"from":  crypto,
					"to":    fiat,
					"error": err.Error(),
				})
				continue
			}
			
			s.cache[fmt.Sprintf("%s_%s", crypto, fiat)] = &CachedRate{
				Rate:      rate,
				UpdatedAt: time.Now(),
			}
			
			s.repo.UpsertRate(&models.ExchangeRate{
				FromCurrency: crypto,
				ToCurrency:   fiat,
				Rate:         rate,
				Source:       "coingecko",
			})
			
			logger.Debug("Updated rate", map[string]interface{}{
				"from": crypto,
				"to":   fiat,
				"rate": rate,
			})
		}
	}
	
	return nil
}

func (s *CoinGeckoService) ConvertAmount(amount float64, fromCurrency, toCurrency string) (float64, error) {
	if fromCurrency == toCurrency {
		return amount, nil
	}
	
	rate, err := s.GetRate(fromCurrency, toCurrency)
	if err != nil {
		return 0, err
	}
	
	return amount * rate, nil
}
