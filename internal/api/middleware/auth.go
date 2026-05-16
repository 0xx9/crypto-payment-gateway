package middleware

import (
	"strings"

	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/crypto-payment-gateway/pkg/logger"
	"github.com/gofiber/fiber/v2"
)

type AuthMiddleware struct {
	userRepo *repository.UserRepository
}

func NewAuthMiddleware(userRepo *repository.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{userRepo: userRepo}
}

func (m *AuthMiddleware) Authenticate(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "missing authorization header",
		})
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid authorization format",
		})
	}

	apiKey := parts[1]
	
	user, err := m.userRepo.GetByAPIKey(apiKey)
	if err != nil {
		logger.Warn("Invalid API key attempt", map[string]interface{}{
			"api_key": apiKey[:8] + "...",
		})
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid API key",
		})
	}

	if user.Status != "active" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "user account is not active",
		})
	}

	c.Locals("user_id", user.ID)
	c.Locals("user", user)

	return c.Next()
}
