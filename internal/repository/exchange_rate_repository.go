package repository

import (
	"database/sql"
	"fmt"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/google/uuid"
)

type ExchangeRateRepository struct {
	db *Database
}

func NewExchangeRateRepository(db *Database) *ExchangeRateRepository {
	return &ExchangeRateRepository{db: db}
}

func (r *ExchangeRateRepository) UpsertRate(rate *models.ExchangeRate) error {
	query := `
		INSERT INTO exchange_rates (id, from_currency, to_currency, rate, source, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (from_currency, to_currency)
		DO UPDATE SET rate = $4, source = $5, updated_at = NOW()
	`
	
	id := uuid.New().String()
	_, err := r.db.DB.Exec(query, id, rate.FromCurrency, rate.ToCurrency, rate.Rate, rate.Source)
	if err != nil {
		return fmt.Errorf("failed to upsert rate: %w", err)
	}
	
	return nil
}

func (r *ExchangeRateRepository) GetRate(fromCurrency, toCurrency string) (*models.ExchangeRate, error) {
	rate := &models.ExchangeRate{}
	
	query := `
		SELECT id, from_currency, to_currency, rate, source, created_at, updated_at
		FROM exchange_rates 
		WHERE from_currency = $1 AND to_currency = $2
	`
	
	err := r.db.DB.QueryRow(query, fromCurrency, toCurrency).Scan(
		&rate.ID, &rate.FromCurrency, &rate.ToCurrency, &rate.Rate,
		&rate.Source, &rate.CreatedAt, &rate.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get rate: %w", err)
	}
	
	return rate, nil
}

func (r *ExchangeRateRepository) GetAllRates() ([]*models.ExchangeRate, error) {
	query := `
		SELECT id, from_currency, to_currency, rate, source, created_at, updated_at
		FROM exchange_rates
		ORDER BY from_currency, to_currency
	`
	
	rows, err := r.db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get rates: %w", err)
	}
	defer rows.Close()
	
	var rates []*models.ExchangeRate
	for rows.Next() {
		rate := &models.ExchangeRate{}
		err := rows.Scan(
			&rate.ID, &rate.FromCurrency, &rate.ToCurrency, &rate.Rate,
			&rate.Source, &rate.CreatedAt, &rate.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rate: %w", err)
		}
		rates = append(rates, rate)
	}
	
	return rates, nil
}
