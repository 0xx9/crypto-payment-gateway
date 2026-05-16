package handlers

import (
	"github.com/crypto-payment-gateway/internal/service"
	"github.com/gofiber/fiber/v2"
)

type WalletHandler struct {
	walletService *service.WalletService
}

func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{
		walletService: walletService,
	}
}

func (h *WalletHandler) CreateWallet(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	var req struct {
		Currency string `json:"currency"`
	}
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	
	if req.Currency == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "currency is required",
		})
	}
	
	wallet, err := h.walletService.CreateWallet(userID, req.Currency)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	wallet.PrivateKeyEncrypted = ""
	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    wallet,
	})
}

func (h *WalletHandler) GetWallets(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	wallets, err := h.walletService.GetUserWallets(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	for _, wallet := range wallets {
		wallet.PrivateKeyEncrypted = ""
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data":    wallets,
	})
}

func (h *WalletHandler) GetWallet(c *fiber.Ctx) error {
	walletID := c.Params("id")
	
	wallet, err := h.walletService.GetWallet(walletID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "wallet not found",
		})
	}
	
	userID := c.Locals("user_id").(string)
	if wallet.UserID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "access denied",
		})
	}
	
	wallet.PrivateKeyEncrypted = ""
	
	return c.JSON(fiber.Map{
		"success": true,
		"data":    wallet,
	})
}

func (h *WalletHandler) GetWalletBalance(c *fiber.Ctx) error {
	walletID := c.Params("id")
	
	wallet, err := h.walletService.GetWallet(walletID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "wallet not found",
		})
	}
	
	userID := c.Locals("user_id").(string)
	if wallet.UserID != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "access denied",
		})
	}
	
	balance, err := h.walletService.GetWalletBalance(walletID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"wallet_id": walletID,
			"currency":  wallet.Currency,
			"balance":   balance,
			"address":   wallet.Address,
		},
	})
}
