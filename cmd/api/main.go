package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/crypto-payment-gateway/internal/api/handlers"
	"github.com/crypto-payment-gateway/internal/api/middleware"
	"github.com/crypto-payment-gateway/internal/models"
	"github.com/crypto-payment-gateway/internal/repository"
	"github.com/crypto-payment-gateway/internal/service"
	"github.com/crypto-payment-gateway/pkg/config"
	"github.com/crypto-payment-gateway/pkg/logger"
	"github.com/crypto-payment-gateway/pkg/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	logger.Init(cfg.Logging.Level, cfg.Logging.Format)
	logger.Info("Starting Crypto Payment Gateway API")

	db, err := repository.NewDatabase(cfg.GetDSN())
	if err != nil {
		logger.Fatal("Failed to connect to database", map[string]interface{}{
			"error": err.Error(),
		})
	}
	defer db.Close()

	logger.Info("Database connected successfully")

	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)

	walletService, err := service.NewWalletService(walletRepo, cfg)
	if err != nil {
		logger.Fatal("Failed to create wallet service", map[string]interface{}{
			"error": err.Error(),
		})
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(fiberLogger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"service": "crypto-payment-gateway",
		})
	})

	api := app.Group("/api/" + cfg.Server.APIVersion)

	authGroup := api.Group("/auth")
	authGroup.Post("/register", func(c *fiber.Ctx) error {
		var req struct {
			Email string `json:"email"`
		}
		
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid request body",
			})
		}
		
		if req.Email == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "email is required",
			})
		}
		
		existing, _ := userRepo.GetByEmail(req.Email)
		if existing != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "email already registered",
			})
		}
		
		apiKey, _ := utils.GenerateRandomString(cfg.Security.APIKeyLength)
		apiSecret, _ := utils.GenerateRandomString(cfg.Security.APIKeyLength)
		
		user := &models.User{
			Email:     req.Email,
			APIKey:    apiKey,
			APISecret: utils.HashAPIKey(apiSecret),
			Status:    models.StatusActive,
		}
		
		if err := userRepo.Create(user); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to create user",
			})
		}
		
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"user_id":    user.ID,
				"email":      user.Email,
				"api_key":    apiKey,
				"api_secret": apiSecret,
			},
			"message": "Save your API key and secret securely. The secret will not be shown again.",
		})
	})

	walletHandler := handlers.NewWalletHandler(walletService)
	
	protected := api.Use(middleware.AuthMiddleware(userRepo))
	
	wallets := protected.Group("/wallets")
	wallets.Post("/", walletHandler.CreateWallet)
	wallets.Get("/", walletHandler.GetWallets)
	wallets.Get("/:id", walletHandler.GetWallet)
	wallets.Get("/:id/balance", walletHandler.GetWalletBalance)

	port := cfg.Server.Port
	logger.Info("Starting server", map[string]interface{}{
		"port": port,
		"env":  cfg.Server.Env,
	})

	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Fatal("Failed to start server", map[string]interface{}{
				"error": err.Error(),
			})
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		logger.Error("Server shutdown error", map[string]interface{}{
			"error": err.Error(),
		})
	}

	logger.Info("Server stopped")
}
