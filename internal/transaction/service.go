package transaction

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Ianodad/pesawallet-backend/internal/ai"
	"github.com/Ianodad/pesawallet-backend/internal/config/models"
)

// Service defines the business logic for transactions
type Service interface {
	// Transaction operations
	CreateTransaction(ctx context.Context, tx *models.Transaction) error
	SyncTransactions(ctx context.Context, userID uint, deviceID uint, transactions []*models.Transaction) (*SyncResponse, error)
	GetTransaction(ctx context.Context, id uint) (*models.Transaction, error)
	GetUserTransactions(ctx context.Context, userID uint, filter *TransactionFilter) ([]*models.Transaction, error)
	DeleteTransaction(ctx context.Context, userID uint, id uint) error

	// AI-powered operations
	ProcessWithAI(ctx context.Context, txID uint, preferredProvider string) error
	ProcessPendingTransactions(ctx context.Context, limit int) error
	GenerateInsights(ctx context.Context, userID uint, period string) ([]ai.Insight, error)
	PredictExpenses(ctx context.Context, userID uint, period string) (*ai.ExpensePrediction, error)
	DetectAnomalies(ctx context.Context, userID uint) ([]ai.Anomaly, error)

	// Analytics
	GetSummary(ctx context.Context, userID uint, startDate, endDate time.Time) (*models.TransactionSummary, error)
	GetCategoryBreakdown(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error)
	GetSourceBreakdown(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error)
}

// service implements the Service interface
type service struct {
	repo      Repository
	aiService *ai.Service
}

// NewService creates a new transaction service
func NewService(repo Repository, aiService *ai.Service) Service {
	return &service{
		repo:      repo,
		aiService: aiService,
	}
}

// TransactionFilter represents filter criteria for querying transactions
type TransactionFilter struct {
	StartDate   *time.Time
	EndDate     *time.Time
	Type        *models.TransactionType
	Source      *models.TransactionSource
	Category    *string
	MinAmount   *float64
	MaxAmount   *float64
	Limit       int
	Offset      int
}

// SyncResponse represents the response from syncing transactions
type SyncResponse struct {
	TotalReceived   int              `json:"total_received"`
	TotalProcessed  int              `json:"total_processed"`
	TotalNew        int              `json:"total_new"`
	TotalDuplicates int              `json:"total_duplicates"`
	TotalErrors     int              `json:"total_errors"`
	Errors          []string         `json:"errors,omitempty"`
	ProcessedIDs    []uint           `json:"processed_ids"`
}

// CreateTransaction creates a new transaction
func (s *service) CreateTransaction(ctx context.Context, tx *models.Transaction) error {
	// Set timestamps
	now := time.Now()
	tx.CreatedAt = now
	tx.UpdatedAt = now

	// Create transaction
	if err := s.repo.Create(ctx, tx); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	// Process with AI asynchronously if enabled
	go func() {
		bgCtx := context.Background()
		if err := s.ProcessWithAI(bgCtx, tx.ID, ""); err != nil {
			log.Printf("⚠️  Failed to process transaction %d with AI: %v", tx.ID, err)
		}
	}()

	return nil
}

// SyncTransactions syncs multiple transactions from a device
func (s *service) SyncTransactions(ctx context.Context, userID uint, deviceID uint, transactions []*models.Transaction) (*SyncResponse, error) {
	response := &SyncResponse{
		TotalReceived:  len(transactions),
		ProcessedIDs:   []uint{},
		Errors:         []string{},
	}

	for _, tx := range transactions {
		// Set user and device
		tx.UserID = userID
		if deviceID > 0 {
			tx.DeviceID = &deviceID
		}

		// Check for duplicates by transaction code
		if tx.TransactionCode != "" {
			existing, err := s.repo.GetByTransactionCode(ctx, tx.TransactionCode)
			if err == nil && existing != nil {
				response.TotalDuplicates++
				continue
			}
		}

		// Create transaction
		if err := s.repo.Create(ctx, tx); err != nil {
			response.TotalErrors++
			response.Errors = append(response.Errors, fmt.Sprintf("Failed to create transaction %s: %v", tx.TransactionCode, err))
			continue
		}

		response.TotalNew++
		response.ProcessedIDs = append(response.ProcessedIDs, tx.ID)
	}

	response.TotalProcessed = response.TotalNew

	// Process new transactions with AI asynchronously
	if len(response.ProcessedIDs) > 0 {
		go func() {
			bgCtx := context.Background()
			if err := s.ProcessPendingTransactions(bgCtx, len(response.ProcessedIDs)); err != nil {
				log.Printf("⚠️  Failed to process pending transactions: %v", err)
			}
		}()
	}

	return response, nil
}

// GetTransaction retrieves a transaction by ID
func (s *service) GetTransaction(ctx context.Context, id uint) (*models.Transaction, error) {
	return s.repo.GetByID(ctx, id)
}

// GetUserTransactions retrieves transactions for a user with filters
func (s *service) GetUserTransactions(ctx context.Context, userID uint, filter *TransactionFilter) ([]*models.Transaction, error) {
	if filter == nil {
		filter = &TransactionFilter{
			Limit:  50,
			Offset: 0,
		}
	}

	// Set defaults
	if filter.Limit == 0 {
		filter.Limit = 50
	}
	if filter.Limit > 1000 {
		filter.Limit = 1000
	}

	// Apply filters
	if filter.StartDate != nil && filter.EndDate != nil {
		return s.repo.GetTransactionsByDateRange(ctx, userID, *filter.StartDate, *filter.EndDate)
	}

	if filter.Type != nil {
		return s.repo.GetTransactionsByType(ctx, userID, *filter.Type)
	}

	if filter.Source != nil {
		return s.repo.GetTransactionsBySource(ctx, userID, *filter.Source)
	}

	if filter.Category != nil {
		return s.repo.GetTransactionsByCategory(ctx, userID, *filter.Category)
	}

	return s.repo.GetByUserID(ctx, userID, filter.Limit, filter.Offset)
}

// DeleteTransaction deletes a transaction
func (s *service) DeleteTransaction(ctx context.Context, userID uint, id uint) error {
	// Verify ownership
	tx, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("transaction not found: %w", err)
	}

	if tx.UserID != userID {
		return fmt.Errorf("unauthorized: transaction belongs to another user")
	}

	return s.repo.SoftDelete(ctx, id)
}

// ProcessWithAI processes a transaction with AI
func (s *service) ProcessWithAI(ctx context.Context, txID uint, preferredProvider string) error {
	// Get transaction
	tx, err := s.repo.GetByID(ctx, txID)
	if err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	// Skip if already processed
	if tx.AIProcessed {
		return nil
	}

	// Categorize with AI
	category, score, provider, err := s.aiService.CategorizeTransaction(ctx, tx, preferredProvider)
	if err != nil {
		return fmt.Errorf("failed to categorize transaction: %w", err)
	}

	// Update transaction
	if err := s.repo.MarkAsAIProcessed(ctx, txID, category, score, provider); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	log.Printf("✅ Transaction %d categorized as '%s' (score: %.2f) by %s", txID, category, score, provider)
	return nil
}

// ProcessPendingTransactions processes transactions that haven't been processed by AI
func (s *service) ProcessPendingTransactions(ctx context.Context, limit int) error {
	// Get unprocessed transactions
	transactions, err := s.repo.GetUnprocessedByAI(ctx, limit)
	if err != nil {
		return fmt.Errorf("failed to get unprocessed transactions: %w", err)
	}

	log.Printf("🔄 Processing %d pending transactions with AI", len(transactions))

	successCount := 0
	errorCount := 0

	for _, tx := range transactions {
		if err := s.ProcessWithAI(ctx, tx.ID, ""); err != nil {
			errorCount++
			log.Printf("⚠️  Failed to process transaction %d: %v", tx.ID, err)
		} else {
			successCount++
		}
	}

	log.Printf("✅ Processed %d/%d transactions (errors: %d)", successCount, len(transactions), errorCount)
	return nil
}

// GenerateInsights generates AI-powered financial insights
func (s *service) GenerateInsights(ctx context.Context, userID uint, period string) ([]ai.Insight, error) {
	// Determine date range based on period
	startDate, endDate := getDateRange(period)

	// Get transactions for the period
	transactions, err := s.repo.GetTransactionsByDateRange(ctx, userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	if len(transactions) == 0 {
		return []ai.Insight{}, nil
	}

	// Generate insights
	return s.aiService.GenerateInsights(ctx, userID, transactions, period, "")
}

// PredictExpenses predicts future expenses using AI
func (s *service) PredictExpenses(ctx context.Context, userID uint, period string) (*ai.ExpensePrediction, error) {
	// Get historical transactions (last 3 months)
	startDate := time.Now().AddDate(0, -3, 0)
	endDate := time.Now()

	transactions, err := s.repo.GetTransactionsByDateRange(ctx, userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	if len(transactions) == 0 {
		return &ai.ExpensePrediction{
			Period:          period,
			PredictedAmount: 0,
			Confidence:      0,
			ByCategory:      make(map[string]float64),
			Trend:           "stable",
		}, nil
	}

	// Predict expenses
	return s.aiService.PredictExpenses(ctx, userID, transactions, period, "")
}

// DetectAnomalies detects unusual transactions using AI
func (s *service) DetectAnomalies(ctx context.Context, userID uint) ([]ai.Anomaly, error) {
	// Get recent transactions (last 30 days)
	startDate := time.Now().AddDate(0, 0, -30)
	endDate := time.Now()

	transactions, err := s.repo.GetTransactionsByDateRange(ctx, userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	if len(transactions) == 0 {
		return []ai.Anomaly{}, nil
	}

	// Detect anomalies
	return s.aiService.DetectAnomalies(ctx, transactions, "")
}

// GetSummary gets transaction summary for a date range
func (s *service) GetSummary(ctx context.Context, userID uint, startDate, endDate time.Time) (*models.TransactionSummary, error) {
	return s.repo.GetSummary(ctx, userID, startDate, endDate)
}

// GetCategoryBreakdown gets spending breakdown by category
func (s *service) GetCategoryBreakdown(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error) {
	return s.repo.GetTotalByCategory(ctx, userID, startDate, endDate)
}

// GetSourceBreakdown gets transaction breakdown by source
func (s *service) GetSourceBreakdown(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error) {
	return s.repo.GetTotalBySource(ctx, userID, startDate, endDate)
}

// Helper functions

func getDateRange(period string) (time.Time, time.Time) {
	now := time.Now()
	endDate := now

	switch period {
	case "today":
		startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		return startDate, endDate
	case "yesterday":
		yesterday := now.AddDate(0, 0, -1)
		startDate := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, now.Location())
		endDate := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, now.Location())
		return startDate, endDate
	case "week":
		startDate := now.AddDate(0, 0, -7)
		return startDate, endDate
	case "month":
		startDate := now.AddDate(0, -1, 0)
		return startDate, endDate
	case "quarter":
		startDate := now.AddDate(0, -3, 0)
		return startDate, endDate
	case "year":
		startDate := now.AddDate(-1, 0, 0)
		return startDate, endDate
	default:
		// Default to current month
		startDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return startDate, endDate
	}
}
