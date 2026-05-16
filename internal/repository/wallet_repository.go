package repository

import (
	"database/sql"
	"fmt"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/google/uuid"
)

type WalletRepository struct {
	db *Database
}

func NewWalletRepository(db *Database) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) Create(wallet *models.Wallet) error {
	wallet.ID = uuid.New().String()
	
	query := `
		INSERT INTO wallets (id, user_id, currency, address, private_key_encrypted, 
			balance, blockchain_network, derivation_path, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
	`
	
	_, err := r.db.DB.Exec(query, wallet.ID, wallet.UserID, wallet.Currency, wallet.Address,
		wallet.PrivateKeyEncrypted, wallet.Balance, wallet.BlockchainNetwork,
		wallet.DerivationPath, wallet.Status)
	
	if err != nil {
		return fmt.Errorf("failed to create wallet: %w", err)
	}
	
	return nil
}

func (r *WalletRepository) GetByID(id string) (*models.Wallet, error) {
	wallet := &models.Wallet{}
	
	query := `
		SELECT id, user_id, currency, address, private_key_encrypted, balance,
			blockchain_network, derivation_path, status, created_at, updated_at
		FROM wallets WHERE id = $1
	`
	
	var derivationPath sql.NullString
	err := r.db.DB.QueryRow(query, id).Scan(
		&wallet.ID, &wallet.UserID, &wallet.Currency, &wallet.Address,
		&wallet.PrivateKeyEncrypted, &wallet.Balance, &wallet.BlockchainNetwork,
		&derivationPath, &wallet.Status, &wallet.CreatedAt, &wallet.UpdatedAt,
	)
	
	if derivationPath.Valid {
		wallet.DerivationPath = derivationPath.String
	}
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("wallet not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}
	
	return wallet, nil
}

func (r *WalletRepository) GetByAddress(address string) (*models.Wallet, error) {
	wallet := &models.Wallet{}
	
	query := `
		SELECT id, user_id, currency, address, private_key_encrypted, balance,
			blockchain_network, derivation_path, status, created_at, updated_at
		FROM wallets WHERE address = $1
	`
	
	var derivationPath sql.NullString
	err := r.db.DB.QueryRow(query, address).Scan(
		&wallet.ID, &wallet.UserID, &wallet.Currency, &wallet.Address,
		&wallet.PrivateKeyEncrypted, &wallet.Balance, &wallet.BlockchainNetwork,
		&derivationPath, &wallet.Status, &wallet.CreatedAt, &wallet.UpdatedAt,
	)
	
	if derivationPath.Valid {
		wallet.DerivationPath = derivationPath.String
	}
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("wallet not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}
	
	return wallet, nil
}

func (r *WalletRepository) GetByUserID(userID string) ([]*models.Wallet, error) {
	query := `
		SELECT id, user_id, currency, address, private_key_encrypted, balance,
			blockchain_network, derivation_path, status, created_at, updated_at
		FROM wallets WHERE user_id = $1 ORDER BY created_at DESC
	`
	
	rows, err := r.db.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallets: %w", err)
	}
	defer rows.Close()
	
	var wallets []*models.Wallet
	for rows.Next() {
		wallet := &models.Wallet{}
		var derivationPath sql.NullString
		
		err := rows.Scan(
			&wallet.ID, &wallet.UserID, &wallet.Currency, &wallet.Address,
			&wallet.PrivateKeyEncrypted, &wallet.Balance, &wallet.BlockchainNetwork,
			&derivationPath, &wallet.Status, &wallet.CreatedAt, &wallet.UpdatedAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan wallet: %w", err)
		}
		
		if derivationPath.Valid {
			wallet.DerivationPath = derivationPath.String
		}
		
		wallets = append(wallets, wallet)
	}
	
	return wallets, nil
}

func (r *WalletRepository) GetByUserAndCurrency(userID, currency, network string) (*models.Wallet, error) {
	wallet := &models.Wallet{}
	
	query := `
		SELECT id, user_id, currency, address, private_key_encrypted, balance,
			blockchain_network, derivation_path, status, created_at, updated_at
		FROM wallets WHERE user_id = $1 AND currency = $2 AND blockchain_network = $3
	`
	
	var derivationPath sql.NullString
	err := r.db.DB.QueryRow(query, userID, currency, network).Scan(
		&wallet.ID, &wallet.UserID, &wallet.Currency, &wallet.Address,
		&wallet.PrivateKeyEncrypted, &wallet.Balance, &wallet.BlockchainNetwork,
		&derivationPath, &wallet.Status, &wallet.CreatedAt, &wallet.UpdatedAt,
	)
	
	if derivationPath.Valid {
		wallet.DerivationPath = derivationPath.String
	}
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}
	
	return wallet, nil
}

func (r *WalletRepository) UpdateBalance(id string, balance float64) error {
	query := `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`
	
	_, err := r.db.DB.Exec(query, balance, id)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}
	
	return nil
}

func (r *WalletRepository) Update(wallet *models.Wallet) error {
	query := `
		UPDATE wallets 
		SET balance = $1, status = $2, updated_at = NOW()
		WHERE id = $3
	`
	
	_, err := r.db.DB.Exec(query, wallet.Balance, wallet.Status, wallet.ID)
	if err != nil {
		return fmt.Errorf("failed to update wallet: %w", err)
	}
	
	return nil
}

func (r *WalletRepository) Delete(id string) error {
	query := `DELETE FROM wallets WHERE id = $1`
	
	_, err := r.db.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete wallet: %w", err)
	}
	
	return nil
}
