package service

import (
	"fmt"
	"time"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/google/uuid"
)

type PaymentService struct {
	paymentRepo *repository.PaymentRepository
	walletRepo  *repository.WalletRepository
	txRepo      *repository.TransactionRepository
}

func NewPaymentService(
	paymentRepo *repository.PaymentRepository,
	walletRepo *repository.WalletRepository,
	txRepo *repository.TransactionRepository,
) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		walletRepo:  walletRepo,
		txRepo:      txRepo,
	}
}

func (s *PaymentService) CreatePaymentRequest(
	userID, currency string,
	amount float64,
	callbackURL string,
	metadata map[string]interface{},
	expiresInMinutes int,
) (*models.PaymentRequest, *models.Wallet, error) {
	
	wallet, err := s.walletRepo.GetByUserAndCurrency(userID, currency, getNetworkForCurrency(currency))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get wallet: %w", err)
	}
	
	if wallet == nil {
		return nil, nil, fmt.Errorf("wallet not found for currency %s", currency)
	}
	
	var expiresAt *time.Time
	if expiresInMinutes > 0 {
		expiry := time.Now().Add(time.Duration(expiresInMinutes) * time.Minute)
		expiresAt = &expiry
	}
	
	payment := &models.PaymentRequest{
		ID:             uuid.New().String(),
		UserID:         userID,
		WalletID:       wallet.ID,
		Amount:         amount,
		Currency:       currency,
		ExpectedAmount: amount,
		ReceivedAmount: 0,
		Status:         models.StatusPending,
		CallbackURL:    callbackURL,
		Metadata:       metadata,
		ExpiresAt:      expiresAt,
	}
	
	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, nil, fmt.Errorf("failed to create payment request: %w", err)
	}
	
	return payment, wallet, nil
}

func (s *PaymentService) GetPaymentRequest(paymentID string) (*models.PaymentRequest, error) {
	return s.paymentRepo.GetByID(paymentID)
}

func (s *PaymentService) GetUserPayments(userID string) ([]*models.PaymentRequest, error) {
	return s.paymentRepo.GetByUserID(userID)
}

func (s *PaymentService) GetPendingPayments() ([]*models.PaymentRequest, error) {
	return s.paymentRepo.GetPending()
}

func (s *PaymentService) CheckPaymentStatus(paymentID string) (*models.PaymentRequest, error) {
	payment, err := s.paymentRepo.GetByID(paymentID)
	if err != nil {
		return nil, err
	}
	
	if payment.Status == models.StatusCompleted || payment.Status == models.StatusExpired {
		return payment, nil
	}
	
	if payment.ExpiresAt != nil && time.Now().After(*payment.ExpiresAt) {
		payment.Status = models.StatusExpired
		s.paymentRepo.UpdateStatus(paymentID, models.StatusExpired)
		return payment, nil
	}
	
	transactions, err := s.txRepo.GetByWalletID(payment.WalletID)
	if err != nil {
		return payment, nil
	}
	
	var totalReceived float64
	for _, tx := range transactions {
		if tx.Status == models.StatusCompleted || tx.Confirmations >= 1 {
			totalReceived += tx.Amount
		}
	}
	
	if totalReceived != payment.ReceivedAmount {
		payment.ReceivedAmount = totalReceived
		s.paymentRepo.UpdateReceivedAmount(paymentID, totalReceived)
		
		if totalReceived >= payment.ExpectedAmount {
			payment.Status = models.StatusCompleted
			s.paymentRepo.UpdateStatus(paymentID, models.StatusCompleted)
		} else if totalReceived > 0 {
			payment.Status = models.StatusPartial
			s.paymentRepo.UpdateStatus(paymentID, models.StatusPartial)
		}
	}
	
	return payment, nil
}

func getNetworkForCurrency(currency string) string {
	switch currency {
	case models.CurrencyBTC:
		return models.NetworkBitcoin
	case models.CurrencyETH, models.CurrencyUSDT, models.CurrencyUSDC, models.CurrencyDAI:
		return models.NetworkEthereum
	case models.CurrencyBNB:
		return models.NetworkBSC
	case models.CurrencyTON:
		return models.NetworkTON
	default:
		return models.NetworkEthereum
	}
}
