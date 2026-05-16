package webhook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/crypto-payment-gateway/pkg/logger"
	"github.com/crypto-payment-gateway/pkg/utils"
	"github.com/google/uuid"
)

type WebhookService struct {
	repo       *repository.WebhookRepository
	maxRetries int
	retryDelay int
	timeout    int
}

func NewWebhookService(repo *repository.WebhookRepository, maxRetries, retryDelay, timeout int) *WebhookService {
	return &WebhookService{
		repo:       repo,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
		timeout:    timeout,
	}
}

func (s *WebhookService) SendWebhook(paymentRequestID, url, eventType string, payload map[string]interface{}) error {
	webhook := &models.Webhook{
		ID:               uuid.New().String(),
		PaymentRequestID: paymentRequestID,
		URL:              url,
		EventType:        eventType,
		Payload:          payload,
		RetryCount:       0,
	}
	
	if err := s.repo.Create(webhook); err != nil {
		return fmt.Errorf("failed to create webhook: %w", err)
	}
	
	go s.deliverWebhook(webhook)
	
	return nil
}

func (s *WebhookService) deliverWebhook(webhook *models.Webhook) {
	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if attempt > 0 {
			delay := time.Duration(s.retryDelay*(1<<uint(attempt-1))) * time.Second
			time.Sleep(delay)
		}
		
		success, statusCode := s.attemptDelivery(webhook)
		
		webhook.RetryCount = attempt
		webhook.ResponseStatus = &statusCode
		
		if success {
			now := time.Now()
			webhook.DeliveredAt = &now
			s.repo.Update(webhook)
			
			logger.Info("Webhook delivered successfully", map[string]interface{}{
				"webhook_id": webhook.ID,
				"url":        webhook.URL,
				"attempt":    attempt + 1,
			})
			return
		}
		
		if attempt < s.maxRetries {
			nextRetry := time.Now().Add(time.Duration(s.retryDelay*(1<<uint(attempt))) * time.Second)
			webhook.NextRetryAt = &nextRetry
		}
		
		s.repo.Update(webhook)
		
		logger.Warn("Webhook delivery failed", map[string]interface{}{
			"webhook_id": webhook.ID,
			"url":        webhook.URL,
			"attempt":    attempt + 1,
			"status":     statusCode,
		})
	}
	
	logger.Error("Webhook delivery failed after all retries", map[string]interface{}{
		"webhook_id": webhook.ID,
		"url":        webhook.URL,
		"retries":    s.maxRetries,
	})
}

func (s *WebhookService) attemptDelivery(webhook *models.Webhook) (bool, int) {
	payload, err := json.Marshal(webhook.Payload)
	if err != nil {
		return false, 0
	}
	
	signature := utils.GenerateHMACSignature(string(payload), webhook.ID)
	
	req, err := http.NewRequest("POST", webhook.URL, bytes.NewBuffer(payload))
	if err != nil {
		return false, 0
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", signature)
	req.Header.Set("X-Webhook-ID", webhook.ID)
	req.Header.Set("X-Event-Type", webhook.EventType)
	
	client := &http.Client{
		Timeout: time.Duration(s.timeout) * time.Second,
	}
	
	resp, err := client.Do(req)
	if err != nil {
		return false, 0
	}
	defer resp.Body.Close()
	
	return resp.StatusCode >= 200 && resp.StatusCode < 300, resp.StatusCode
}

func (s *WebhookService) RetryFailedWebhooks() error {
	webhooks, err := s.repo.GetPendingRetries()
	if err != nil {
		return err
	}
	
	for _, webhook := range webhooks {
		go s.deliverWebhook(webhook)
	}
	
	return nil
}
