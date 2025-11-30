package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ianodad/pesawallet-backend/internal/ai"
	"github.com/Ianodad/pesawallet-backend/internal/ai/providers"
	"github.com/Ianodad/pesawallet-backend/internal/api/handler"
	"github.com/Ianodad/pesawallet-backend/internal/config"
	"github.com/Ianodad/pesawallet-backend/internal/transaction"
	"github.com/Ianodad/pesawallet-backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	log.Println("🚀 Starting PesaWallet API Server...")
	log.Printf("📝 Environment: %s", cfg.Environment)

	// Initialize database
	db, err := config.NewDatabase()
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("❌ Failed to run migrations: %v", err)
	}

	// Create indexes
	if err := db.CreateIndexes(); err != nil {
		log.Printf("⚠️  Warning: Failed to create indexes: %v", err)
	}

	// Initialize AI service
	aiService := initializeAIService(cfg)

	// Initialize repositories
	transactionRepo := transaction.NewRepository(db.DB)

	// Initialize services
	transactionService := transaction.NewService(transactionRepo, aiService)

	// Initialize handlers
	transactionHandler := handler.NewTransactionHandler(transactionService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "PesaWallet API",
		ServerHeader: "PesaWallet",
		ErrorHandler: customErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: getOrigins(cfg.AllowedOrigins),
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"service": "pesawallet-api",
			"time":    time.Now().UTC(),
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// Public routes (no auth required)
	// TODO: Add auth routes (login, register, etc.)

	// Protected routes (require JWT)
	protected := api.Use(utils.JWTMiddleware(cfg.JWTSecret))

	// Transaction routes
	transactions := protected.Group("/transactions")
	transactions.Post("/sync", transactionHandler.SyncTransactions)
	transactions.Get("/", transactionHandler.GetTransactions)
	transactions.Get("/summary", transactionHandler.GetSummary)
	transactions.Get("/insights", transactionHandler.GetInsights)
	transactions.Get("/predict", transactionHandler.PredictExpenses)
	transactions.Get("/anomalies", transactionHandler.DetectAnomalies)
	transactions.Get("/:id", transactionHandler.GetTransaction)
	transactions.Delete("/:id", transactionHandler.DeleteTransaction)

	// Start server
	port := cfg.Port
	log.Printf("✅ Server ready on port %s", port)

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Printf("⚠️  Server shutdown error: %v", err)
	}

	log.Println("✅ Server stopped gracefully")
}

// initializeAIService initializes the AI service with all available providers
func initializeAIService(cfg *config.Config) *ai.Service {
	aiService := ai.NewService()

	// Register Gemini provider
	if cfg.GeminiAPIKey != "" {
		ctx := context.Background()
		geminiProvider, err := providers.NewGeminiProvider(ctx)
		if err != nil {
			log.Printf("⚠️  Failed to initialize Gemini provider: %v", err)
		} else {
			aiService.RegisterProvider("gemini", geminiProvider)
		}
	}

	// Register Claude provider
	if cfg.ClaudeAPIKey != "" {
		claudeProvider, err := providers.NewClaudeProvider()
		if err != nil {
			log.Printf("⚠️  Failed to initialize Claude provider: %v", err)
		} else {
			aiService.RegisterProvider("claude", claudeProvider)
		}
	}

	// Register Custom provider (if enabled)
	if cfg.CustomAIEnabled {
		customProvider, err := providers.NewCustomProvider()
		if err != nil {
			log.Printf("⚠️  Failed to initialize Custom AI provider: %v", err)
		} else {
			aiService.RegisterProvider("custom", customProvider)
		}
	}

	// Set default provider (prefer Gemini, fallback to Claude)
	if cfg.GeminiAPIKey != "" {
		aiService.SetDefaultProvider("gemini")
	} else if cfg.ClaudeAPIKey != "" {
		aiService.SetDefaultProvider("claude")
	}

	return aiService
}

// customErrorHandler handles errors globally
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error":   err.Error(),
	})
}

// getOrigins converts allowed origins slice to comma-separated string
func getOrigins(origins []string) string {
	if len(origins) == 0 {
		return "*"
	}
	result := ""
	for i, origin := range origins {
		if i > 0 {
			result += ","
		}
		result += origin
	}
	return result
}
