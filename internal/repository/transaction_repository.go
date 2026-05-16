package repository

import (
	"database/sql"
	"fmt"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/google/uuid"
)

type TransactionRepository struct {
	db *Database
}

func NewTransactionRepository(db *Database) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(tx *models.Transaction) error {
	tx.ID = uuid.New().String()
	
	query := `
		INSERT INTO transactions (id, payment_request_id, wallet_id, tx_hash, 
			from_address, to_address, amount, currency, confirmations, 
			blockchain_network, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
	`
	
	_, err := r.db.DB.Exec(query, tx.ID, tx.PaymentRequestID, tx.WalletID,
		tx.TxHash, tx.FromAddress, tx.ToAddress, tx.Amount, tx.Currency,
		tx.Confirmations, tx.BlockchainNetwork, tx.Status)
	
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	
	return nil
}

func (r *TransactionRepository) GetByTxHash(txHash string) (*models.Transaction, error) {
	tx := &models.Transaction{}
	
	query := `
		SELECT id, payment_request_id, wallet_id, tx_hash, from_address, 
			to_address, amount, currency, confirmations, blockchain_network, 
			status, created_at, confirmed_at
		FROM transactions WHERE tx_hash = $1
	`
	
	var paymentRequestID sql.NullString
	var confirmedAt sql.NullTime
	
	err := r.db.DB.QueryRow(query, txHash).Scan(
		&tx.ID, &paymentRequestID, &tx.WalletID, &tx.TxHash,
		&tx.FromAddress, &tx.ToAddress, &tx.Amount, &tx.Currency,
		&tx.Confirmations, &tx.BlockchainNetwork, &tx.Status,
		&tx.CreatedAt, &confirmedAt,
	)
	
	if paymentRequestID.Valid {
		tx.PaymentRequestID = &paymentRequestID.String
	}
	if confirmedAt.Valid {
		tx.ConfirmedAt = &confirmedAt.Time
	}
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	
	return tx, nil
}

func (r *TransactionRepository) GetByWalletID(walletID string) ([]*models.Transaction, error) {
	query := `
		SELECT id, payment_request_id, wallet_id, tx_hash, from_address, 
			to_address, amount, currency, confirmations, blockchain_network, 
			status, created_at, confirmed_at
		FROM transactions WHERE wallet_id = $1 ORDER BY created_at DESC
	`
	
	rows, err := r.db.DB.Query(query, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close()
	
	var transactions []*models.Transaction
	for rows.Next() {
		tx := &models.Transaction{}
		var paymentRequestID sql.NullString
		var confirmedAt sql.NullTime
		
		err := rows.Scan(
			&tx.ID, &paymentRequestID, &tx.WalletID, &tx.TxHash,
			&tx.FromAddress, &tx.ToAddress, &tx.Amount, &tx.Currency,
			&tx.Confirmations, &tx.BlockchainNetwork, &tx.Status,
			&tx.CreatedAt, &confirmedAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		
		if paymentRequestID.Valid {
			tx.PaymentRequestID = &paymentRequestID.String
		}
		if confirmedAt.Valid {
			tx.ConfirmedAt = &confirmedAt.Time
		}
		
		transactions = append(transactions, tx)
	}
	
	return transactions, nil
}

func (r *TransactionRepository) UpdateConfirmations(txHash string, confirmations int) error {
	query := `
		UPDATE transactions 
		SET confirmations = $1, 
			status = CASE WHEN confirmations >= 1 THEN 'confirmed' ELSE status END,
			confirmed_at = CASE WHEN confirmations >= 1 AND confirmed_at IS NULL THEN NOW() ELSE confirmed_at END
		WHERE tx_hash = $2
	`
	
	_, err := r.db.DB.Exec(query, confirmations, txHash)
	if err != nil {
		return fmt.Errorf("failed to update confirmations: %w", err)
	}
	
	return nil
}

func (r *TransactionRepository) GetPendingTransactions() ([]*models.Transaction, error) {
	query := `
		SELECT id, payment_request_id, wallet_id, tx_hash, from_address, 
			to_address, amount, currency, confirmations, blockchain_network, 
			status, created_at, confirmed_at
		FROM transactions 
		WHERE status = 'pending' OR confirmations < 6
		ORDER BY created_at ASC
	`
	
	rows, err := r.db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending transactions: %w", err)
	}
	defer rows.Close()
	
	var transactions []*models.Transaction
	for rows.Next() {
		tx := &models.Transaction{}
		var paymentRequestID sql.NullString
		var confirmedAt sql.NullTime
		
		err := rows.Scan(
			&tx.ID, &paymentRequestID, &tx.WalletID, &tx.TxHash,
			&tx.FromAddress, &tx.ToAddress, &tx.Amount, &tx.Currency,
			&tx.Confirmations, &tx.BlockchainNetwork, &tx.Status,
			&tx.CreatedAt, &confirmedAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		
		if paymentRequestID.Valid {
			tx.PaymentRequestID = &paymentRequestID.String
		}
		if confirmedAt.Valid {
			tx.ConfirmedAt = &confirmedAt.Time
		}
		
		transactions = append(transactions, tx)
	}
	
	return transactions, nil
}
