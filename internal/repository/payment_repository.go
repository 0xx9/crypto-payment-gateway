package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/google/uuid"
)

type PaymentRepository struct {
	db *Database
}

func NewPaymentRepository(db *Database) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *models.PaymentRequest) error {
	payment.ID = uuid.New().String()
	
	var metadataJSON []byte
	var err error
	if payment.Metadata != nil {
		metadataJSON, err = json.Marshal(payment.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	
	query := `
		INSERT INTO payment_requests (id, user_id, wallet_id, amount, currency, 
			expected_amount, received_amount, status, callback_url, metadata, 
			expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
	`
	
	_, err = r.db.DB.Exec(query, payment.ID, payment.UserID, payment.WalletID,
		payment.Amount, payment.Currency, payment.ExpectedAmount, payment.ReceivedAmount,
		payment.Status, payment.CallbackURL, metadataJSON, payment.ExpiresAt)
	
	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}
	
	return nil
}

func (r *PaymentRepository) GetByID(id string) (*models.PaymentRequest, error) {
	payment := &models.PaymentRequest{}
	
	query := `
		SELECT id, user_id, wallet_id, amount, currency, expected_amount, 
			received_amount, status, callback_url, metadata, expires_at, 
			created_at, updated_at
		FROM payment_requests WHERE id = $1
	`
	
	var callbackURL, metadataJSON sql.NullString
	var expiresAt sql.NullTime
	
	err := r.db.DB.QueryRow(query, id).Scan(
		&payment.ID, &payment.UserID, &payment.WalletID, &payment.Amount,
		&payment.Currency, &payment.ExpectedAmount, &payment.ReceivedAmount,
		&payment.Status, &callbackURL, &metadataJSON, &expiresAt,
		&payment.CreatedAt, &payment.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	
	if callbackURL.Valid {
		payment.CallbackURL = callbackURL.String
	}
	if metadataJSON.Valid && metadataJSON.String != "" {
		json.Unmarshal([]byte(metadataJSON.String), &payment.Metadata)
	}
	if expiresAt.Valid {
		payment.ExpiresAt = &expiresAt.Time
	}
	
	return payment, nil
}

func (r *PaymentRepository) GetPending() ([]*models.PaymentRequest, error) {
	query := `
		SELECT id, user_id, wallet_id, amount, currency, expected_amount, 
			received_amount, status, callback_url, metadata, created_at, 
			updated_at, expires_at
		FROM payment_requests 
		WHERE status IN ('pending', 'partial')
		ORDER BY created_at ASC
	`
	
	rows, err := r.db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending payments: %w", err)
	}
	defer rows.Close()
	
	var payments []*models.PaymentRequest
	for rows.Next() {
		payment := &models.PaymentRequest{}
		var metadataJSON []byte
		var expiresAt sql.NullTime
		
		err := rows.Scan(
			&payment.ID, &payment.UserID, &payment.WalletID, &payment.Amount,
			&payment.Currency, &payment.ExpectedAmount, &payment.ReceivedAmount,
			&payment.Status, &payment.CallbackURL, &metadataJSON,
			&payment.CreatedAt, &payment.UpdatedAt, &expiresAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment: %w", err)
		}
		
		if len(metadataJSON) > 0 {
			json.Unmarshal(metadataJSON, &payment.Metadata)
		}
		
		if expiresAt.Valid {
			payment.ExpiresAt = &expiresAt.Time
		}
		
		payments = append(payments, payment)
	}
	
	return payments, nil
}

func (r *PaymentRepository) GetByUserID(userID string) ([]*models.PaymentRequest, error) {
	query := `
		SELECT id, user_id, wallet_id, amount, currency, expected_amount, 
			received_amount, status, callback_url, metadata, expires_at, 
			created_at, updated_at
		FROM payment_requests WHERE user_id = $1 ORDER BY created_at DESC
	`
	
	rows, err := r.db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}
	defer rows.Close()
	
	var payments []*models.PaymentRequest
	for rows.Next() {
		payment := &models.PaymentRequest{}
		var callbackURL, metadataJSON sql.NullString
		var expiresAt sql.NullTime
		
		err := rows.Scan(
			&payment.ID, &payment.UserID, &payment.WalletID, &payment.Amount,
			&payment.Currency, &payment.ExpectedAmount, &payment.ReceivedAmount,
			&payment.Status, &callbackURL, &metadataJSON, &expiresAt,
			&payment.CreatedAt, &payment.UpdatedAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment: %w", err)
		}
		
		if callbackURL.Valid {
			payment.CallbackURL = callbackURL.String
		}
		if metadataJSON.Valid && metadataJSON.String != "" {
			json.Unmarshal([]byte(metadataJSON.String), &payment.Metadata)
		}
		if expiresAt.Valid {
			payment.ExpiresAt = &expiresAt.Time
		}
		
		payments = append(payments, payment)
	}
	
	return payments, nil
}

func (r *PaymentRepository) Update(payment *models.PaymentRequest) error {
	var metadataJSON []byte
	var err error
	if payment.Metadata != nil {
		metadataJSON, err = json.Marshal(payment.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	
	query := `
		UPDATE payment_requests 
		SET received_amount = $1, status = $2, metadata = $3, updated_at = NOW()
		WHERE id = $4
	`
	
	_, err = r.db.DB.Exec(query, payment.ReceivedAmount, payment.Status, metadataJSON, payment.ID)
	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}
	
	return nil
}

func (r *PaymentRepository) UpdateStatus(id, status string) error {
	query := `UPDATE payment_requests SET status = $1, updated_at = NOW() WHERE id = $2`
	
	_, err := r.db.DB.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}
	
	return nil
}

func (r *PaymentRepository) UpdateReceivedAmount(id string, amount float64) error {
	query := `UPDATE payment_requests SET received_amount = $1, updated_at = NOW() WHERE id = $2`
	
	_, err := r.db.DB.Exec(query, amount, id)
	if err != nil {
		return fmt.Errorf("failed to update received amount: %w", err)
	}
	
	return nil
}
