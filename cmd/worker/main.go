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
	"github.com/Ianodad/pesawallet-backend/internal/config"
	"github.com/Ianodad/pesawallet-backend/internal/transaction"
	"github.com/Ianodad/pesawallet-backend/internal/worker"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	log.Println("🚀 Starting PesaWallet Background Worker...")
	log.Printf("📝 Environment: %s", cfg.Environment)

	// Initialize database
	db, err := config.NewDatabase()
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize AI service
	aiService := initializeAIService(cfg)

	// Initialize repositories
	transactionRepo := transaction.NewRepository(db.DB)

	// Initialize services
	transactionService := transaction.NewService(transactionRepo, aiService)

	// Initialize Supabase client
	supabaseClient, err := worker.NewSupabaseClient()
	if err != nil {
		log.Printf("⚠️  Failed to initialize Supabase client: %v", err)
	}

	log.Println("✅ Worker initialized successfully")

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start background jobs
	go processAIPendingTransactions(ctx, transactionService)

	// TODO: Add more background jobs
	// - Process WhatsApp notifications
	// - Generate daily/weekly reports
	// - Clean up old data
	// - Sync with Supabase Storage

	_ = supabaseClient // Use supabase client in background jobs

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down worker...")
	cancel() // Cancel all background jobs

	// Wait a bit for jobs to finish
	time.Sleep(5 * time.Second)

	log.Println("✅ Worker stopped gracefully")
}

// processAIPendingTransactions processes transactions that need AI categorization
func processAIPendingTransactions(ctx context.Context, service transaction.Service) {
	ticker := time.NewTicker(5 * time.Minute) // Run every 5 minutes
	defer ticker.Stop()

	log.Println("🤖 Starting AI processing job...")

	for {
		select {
		case <-ctx.Done():
			log.Println("🛑 Stopping AI processing job")
			return

		case <-ticker.C:
			log.Println("🔄 Processing pending transactions with AI...")

			if err := service.ProcessPendingTransactions(ctx, 100); err != nil {
				log.Printf("⚠️  Error processing pending transactions: %v", err)
			}
		}
	}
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

	// Set default provider
	if cfg.GeminiAPIKey != "" {
		aiService.SetDefaultProvider("gemini")
	} else if cfg.ClaudeAPIKey != "" {
		aiService.SetDefaultProvider("claude")
	}

	return aiService
}
