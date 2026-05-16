package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/crypto-payment-gateway/internal/exchange"
	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/crypto-payment-gateway/internal/service"
	"github.com/crypto-payment-gateway/internal/webhook"
	"github.com/crypto-payment-gateway/pkg/config"
	"github.com/crypto-payment-gateway/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	logger.Init(cfg.Logging.Level, cfg.Logging.Format)
	logger.Info("Starting Crypto Payment Gateway Worker")

	db, err := repository.NewDatabase(cfg.GetDSN())
	if err != nil {
		logger.Fatal("Failed to connect to database", map[string]interface{}{
			"error": err.Error(),
		})
	}
	defer db.Close()

	logger.Info("Database connected successfully")

	paymentRepo := repository.NewPaymentRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	webhookRepo := repository.NewWebhookRepository(db)
	rateRepo := repository.NewExchangeRateRepository(db)

	walletService, err := service.NewWalletService(walletRepo, cfg)
	if err != nil {
		logger.Fatal("Failed to create wallet service", map[string]interface{}{
			"error": err.Error(),
		})
	}

	paymentService := service.NewPaymentService(paymentRepo, walletRepo, txRepo)
	webhookService := webhook.NewWebhookService(webhookRepo, cfg.Webhook.MaxRetries, cfg.Webhook.RetryDelay, cfg.Webhook.Timeout)
	exchangeService := exchange.NewCoinGeckoService(cfg.Exchange.CoinGeckoURL, cfg.Exchange.CoinGeckoAPIKey, rateRepo)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	paymentTicker := time.NewTicker(time.Duration(cfg.Worker.PaymentMonitorInterval) * time.Second)
	webhookTicker := time.NewTicker(1 * time.Minute)
	rateTicker := time.NewTicker(time.Duration(cfg.Exchange.UpdateInterval) * time.Second)

	logger.Info("Worker started successfully")

	go func() {
		for {
			select {
			case <-paymentTicker.C:
				monitorPayments(paymentService, walletService, webhookService, cfg)
			case <-webhookTicker.C:
				retryWebhooks(webhookService)
			case <-rateTicker.C:
				updateRates(exchangeService)
			}
		}
	}()

	<-quit
	logger.Info("Shutting down worker...")
	paymentTicker.Stop()
	webhookTicker.Stop()
	rateTicker.Stop()
	logger.Info("Worker stopped")
}

func monitorPayments(paymentService *service.PaymentService, walletService *service.WalletService, webhookService *webhook.WebhookService, cfg *config.Config) {
	logger.Debug("Monitoring payments...")
	
	payments, err := paymentService.GetPendingPayments()
	if err != nil {
		logger.Error("Failed to get pending payments", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	for _, payment := range payments {
		updatedPayment, err := paymentService.CheckPaymentStatus(payment.ID)
		if err != nil {
			logger.Error("Failed to check payment status", map[string]interface{}{
				"payment_id": payment.ID,
				"error":      err.Error(),
			})
			continue
		}

		if updatedPayment.Status != payment.Status && updatedPayment.CallbackURL != "" {
			payload := map[string]interface{}{
				"payment_id":      updatedPayment.ID,
				"status":          updatedPayment.Status,
				"amount":          updatedPayment.Amount,
				"received_amount": updatedPayment.ReceivedAmount,
				"currency":        updatedPayment.Currency,
				"metadata":        updatedPayment.Metadata,
			}

			eventType := "payment.updated"
			if updatedPayment.Status == "completed" {
				eventType = "payment.confirmed"
			} else if updatedPayment.Status == "expired" {
				eventType = "payment.expired"
			}

			webhookService.SendWebhook(updatedPayment.ID, updatedPayment.CallbackURL, eventType, payload)
		}
	}
}

func retryWebhooks(webhookService *webhook.WebhookService) {
	logger.Debug("Retrying failed webhooks...")
	
	if err := webhookService.RetryFailedWebhooks(); err != nil {
		logger.Error("Failed to retry webhooks", map[string]interface{}{
			"error": err.Error(),
		})
	}
}

func updateRates(exchangeService *exchange.CoinGeckoService) {
	logger.Debug("Updating exchange rates...")
	
	if err := exchangeService.UpdateAllRates(); err != nil {
		logger.Error("Failed to update rates", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		logger.Info("Exchange rates updated successfully")
	}
}
