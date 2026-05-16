package handlers

import (
	"github.com/crypto-payment-gateway/internal/exchange"
	"github.com/gofiber/fiber/v2"
)

type RateHandler struct {
	exchangeService *exchange.CoinGeckoService
}

func NewRateHandler(exchangeService *exchange.CoinGeckoService) *RateHandler {
	return &RateHandler{
		exchangeService: exchangeService,
	}
}

func (h *RateHandler) GetRate(c *fiber.Ctx) error {
	from := c.Params("from")
	to := c.Params("to")
	
	if from == "" || to == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "from and to currencies are required",
		})
	}
	
	rate, err := h.exchangeService.GetRate(from, to)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"from": from,
			"to":   to,
			"rate": rate,
		},
	})
}

func (h *RateHandler) ConvertAmount(c *fiber.Ctx) error {
	var req struct {
		Amount       float64 `json:"amount"`
		FromCurrency string  `json:"from_currency"`
		ToCurrency   string  `json:"to_currency"`
	}
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	
	if req.Amount <= 0 || req.FromCurrency == "" || req.ToCurrency == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "amount, from_currency, and to_currency are required",
		})
	}
	
	converted, err := h.exchangeService.ConvertAmount(req.Amount, req.FromCurrency, req.ToCurrency)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"original_amount":   req.Amount,
			"from_currency":     req.FromCurrency,
			"converted_amount":  converted,
			"to_currency":       req.ToCurrency,
		},
	})
}
