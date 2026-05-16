package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/crypto-payment-gateway/internal/models"
)

type WebhookRepository struct {
	db *Database
}

func NewWebhookRepository(db *Database) *WebhookRepository {
	return &WebhookRepository{db: db}
}

func (r *WebhookRepository) Create(webhook *models.Webhook) error {
	payloadJSON, err := json.Marshal(webhook.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}
	
	query := `
		INSERT INTO webhooks (id, payment_request_id, url, event_type, payload, 
			response_status, retry_count, next_retry_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`
	
	_, err = r.db.DB.Exec(query, webhook.ID, webhook.PaymentRequestID, webhook.URL,
		webhook.EventType, payloadJSON, webhook.ResponseStatus, webhook.RetryCount,
		webhook.NextRetryAt)
	
	if err != nil {
		return fmt.Errorf("failed to create webhook: %w", err)
	}
	
	return nil
}

func (r *WebhookRepository) Update(webhook *models.Webhook) error {
	payloadJSON, err := json.Marshal(webhook.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}
	
	query := `
		UPDATE webhooks 
		SET response_status = $1, retry_count = $2, next_retry_at = $3, 
			delivered_at = $4, payload = $5
		WHERE id = $6
	`
	
	_, err = r.db.DB.Exec(query, webhook.ResponseStatus, webhook.RetryCount,
		webhook.NextRetryAt, webhook.DeliveredAt, payloadJSON, webhook.ID)
	
	if err != nil {
		return fmt.Errorf("failed to update webhook: %w", err)
	}
	
	return nil
}

func (r *WebhookRepository) GetPendingRetries() ([]*models.Webhook, error) {
	query := `
		SELECT id, payment_request_id, url, event_type, payload, response_status,
			retry_count, next_retry_at, created_at, delivered_at
		FROM webhooks
		WHERE delivered_at IS NULL 
		AND next_retry_at IS NOT NULL 
		AND next_retry_at <= NOW()
		ORDER BY created_at ASC
		LIMIT 100
	`
	
	rows, err := r.db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending webhooks: %w", err)
	}
	defer rows.Close()
	
	var webhooks []*models.Webhook
	for rows.Next() {
		webhook := &models.Webhook{}
		var payloadJSON []byte
		var responseStatus sql.NullInt32
		var nextRetryAt, deliveredAt sql.NullTime
		
		err := rows.Scan(
			&webhook.ID, &webhook.PaymentRequestID, &webhook.URL, &webhook.EventType,
			&payloadJSON, &responseStatus, &webhook.RetryCount, &nextRetryAt,
			&webhook.CreatedAt, &deliveredAt,
		)
		
		if err != nil {
			return nil, fmt.Errorf("failed to scan webhook: %w", err)
		}
		
		if err := json.Unmarshal(payloadJSON, &webhook.Payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
		}
		
		if responseStatus.Valid {
			status := int(responseStatus.Int32)
			webhook.ResponseStatus = &status
		}
		if nextRetryAt.Valid {
			webhook.NextRetryAt = &nextRetryAt.Time
		}
		if deliveredAt.Valid {
			webhook.DeliveredAt = &deliveredAt.Time
		}
		
		webhooks = append(webhooks, webhook)
	}
	
	return webhooks, nil
}
