package handlers

import (
	"github.com/crypto-payment-gateway/internal/service"
	"github.com/gofiber/fiber/v2"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

func (h *PaymentHandler) CreatePayment(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	var req struct {
		Currency         string                 `json:"currency"`
		Amount           float64                `json:"amount"`
		CallbackURL      string                 `json:"callback_url"`
		Metadata         map[string]interface{} `json:"metadata"`
		ExpiresInMinutes int                    `json:"expires_in_minutes"`
	}
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	
	if req.Currency == "" || req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "currency and amount are required",
		})
	}
	
	payment, wallet, err := h.paymentService.CreatePaymentRequest(
		userID,
		req.Currency,
		req.Amount,
		req.CallbackURL,
		req.Metadata,
		req.ExpiresInMinutes,
	)
	
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"payment_id":      payment.ID,
			"amount":          payment.Amount,
			"currency":        payment.Currency,
			"status":          payment.Status,
			"wallet_address":  wallet.Address,
			"expires_at":      payment.ExpiresAt,
			"created_at":      payment.CreatedAt,
		},
	})
}

func (h *PaymentHandler) GetPayment(c *fiber.Ctx) error {
	paymentID := c.Params("id")
	
	payment, err := h.paymentService.GetPaymentRequest(paymentID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "payment not found",
		})
	}
	
	userID := c.Locals("user_id").(string)
	if payment.UserID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "access denied",
		})
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data":    payment,
	})
}

func (h *PaymentHandler) GetPayments(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	payments, err := h.paymentService.GetUserPayments(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data":    payments,
	})
}

func (h *PaymentHandler) VerifyPayment(c *fiber.Ctx) error {
	paymentID := c.Params("id")
	
	payment, err := h.paymentService.CheckPaymentStatus(paymentID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "payment not found",
		})
	}
	
	userID := c.Locals("user_id").(string)
	if payment.UserID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "access denied",
		})
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"payment_id":      payment.ID,
			"status":          payment.Status,
			"amount":          payment.Amount,
			"received_amount": payment.ReceivedAmount,
			"currency":        payment.Currency,
		},
	})
}
