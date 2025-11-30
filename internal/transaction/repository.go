package transaction

import (
	"context"
	"fmt"
	"time"

	"github.com/Ianodad/pesawallet-backend/internal/config/models"
	"gorm.io/gorm"
)

// Repository defines the interface for transaction data access
type Repository interface {
	// Create operations
	Create(ctx context.Context, transaction *models.Transaction) error
	CreateBatch(ctx context.Context, transactions []*models.Transaction) error

	// Read operations
	GetByID(ctx context.Context, id uint) (*models.Transaction, error)
	GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]*models.Transaction, error)
	GetByDeviceID(ctx context.Context, deviceID uint, limit, offset int) ([]*models.Transaction, error)
	GetByTransactionCode(ctx context.Context, code string) (*models.Transaction, error)
	GetUnprocessedByAI(ctx context.Context, limit int) ([]*models.Transaction, error)

	// Update operations
	Update(ctx context.Context, transaction *models.Transaction) error
	MarkAsAIProcessed(ctx context.Context, id uint, category string, score float64, provider string) error
	UpdateBatch(ctx context.Context, transactions []*models.Transaction) error

	// Delete operations
	Delete(ctx context.Context, id uint) error
	SoftDelete(ctx context.Context, id uint) error

	// Query operations
	GetTransactionsByDateRange(ctx context.Context, userID uint, startDate, endDate time.Time) ([]*models.Transaction, error)
	GetTransactionsByType(ctx context.Context, userID uint, txType models.TransactionType) ([]*models.Transaction, error)
	GetTransactionsBySource(ctx context.Context, userID uint, source models.TransactionSource) ([]*models.Transaction, error)
	GetTransactionsByCategory(ctx context.Context, userID uint, category string) ([]*models.Transaction, error)

	// Aggregation operations
	GetSummary(ctx context.Context, userID uint, startDate, endDate time.Time) (*models.TransactionSummary, error)
	GetTotalByCategory(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error)
	GetTotalBySource(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error)

	// Statistics
	Count(ctx context.Context, userID uint) (int64, error)
	CountByDateRange(ctx context.Context, userID uint, startDate, endDate time.Time) (int64, error)
}

// repository implements the Repository interface
type repository struct {
	db *gorm.DB
}

// NewRepository creates a new transaction repository
func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

// Create creates a new transaction
func (r *repository) Create(ctx context.Context, transaction *models.Transaction) error {
	return r.db.WithContext(ctx).Create(transaction).Error
}

// CreateBatch creates multiple transactions in a single operation
func (r *repository) CreateBatch(ctx context.Context, transactions []*models.Transaction) error {
	if len(transactions) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(transactions, 100).Error
}

// GetByID retrieves a transaction by ID
func (r *repository) GetByID(ctx context.Context, id uint) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.WithContext(ctx).
		Preload("Device").
		First(&transaction, id).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetByUserID retrieves transactions for a specific user with pagination
func (r *repository) GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("transaction_date DESC").
		Limit(limit).
		Offset(offset).
		Preload("Device").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetByDeviceID retrieves transactions for a specific device
func (r *repository) GetByDeviceID(ctx context.Context, deviceID uint, limit, offset int) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("device_id = ?", deviceID).
		Order("transaction_date DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetByTransactionCode retrieves a transaction by its transaction code (e.g., M-Pesa code)
func (r *repository) GetByTransactionCode(ctx context.Context, code string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.WithContext(ctx).
		Where("transaction_code = ?", code).
		First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetUnprocessedByAI retrieves transactions that haven't been processed by AI
func (r *repository) GetUnprocessedByAI(ctx context.Context, limit int) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("ai_processed = ?", false).
		Order("created_at ASC").
		Limit(limit).
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// Update updates a transaction
func (r *repository) Update(ctx context.Context, transaction *models.Transaction) error {
	return r.db.WithContext(ctx).Save(transaction).Error
}

// MarkAsAIProcessed marks a transaction as processed by AI
func (r *repository) MarkAsAIProcessed(ctx context.Context, id uint, category string, score float64, provider string) error {
	return r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"ai_processed":   true,
			"category":       category,
			"category_score": score,
			"ai_provider":    provider,
		}).Error
}

// UpdateBatch updates multiple transactions
func (r *repository) UpdateBatch(ctx context.Context, transactions []*models.Transaction) error {
	if len(transactions) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, t := range transactions {
			if err := tx.Save(t).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Delete permanently deletes a transaction
func (r *repository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.Transaction{}, id).Error
}

// SoftDelete soft deletes a transaction
func (r *repository) SoftDelete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Transaction{}, id).Error
}

// GetTransactionsByDateRange retrieves transactions within a date range
func (r *repository) GetTransactionsByDateRange(ctx context.Context, userID uint, startDate, endDate time.Time) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Order("transaction_date DESC").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetTransactionsByType retrieves transactions by type
func (r *repository) GetTransactionsByType(ctx context.Context, userID uint, txType models.TransactionType) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND transaction_type = ?", userID, txType).
		Order("transaction_date DESC").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetTransactionsBySource retrieves transactions by source
func (r *repository) GetTransactionsBySource(ctx context.Context, userID uint, source models.TransactionSource) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND transaction_source = ?", userID, source).
		Order("transaction_date DESC").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetTransactionsByCategory retrieves transactions by AI-generated category
func (r *repository) GetTransactionsByCategory(ctx context.Context, userID uint, category string) ([]*models.Transaction, error) {
	var transactions []*models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND category = ?", userID, category).
		Order("transaction_date DESC").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetSummary generates a transaction summary for a date range
func (r *repository) GetSummary(ctx context.Context, userID uint, startDate, endDate time.Time) (*models.TransactionSummary, error) {
	var totalIncome, totalExpense float64
	var count int64

	// Calculate total income (received money)
	r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Where("transaction_type IN ?", []models.TransactionType{
			models.TransactionTypeReceived,
			models.TransactionTypeDeposit,
		}).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalIncome)

	// Calculate total expense (sent money)
	r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Where("transaction_type IN ?", []models.TransactionType{
			models.TransactionTypeSent,
			models.TransactionTypePayBill,
			models.TransactionTypeBuyGoods,
			models.TransactionTypeWithdraw,
			models.TransactionTypeAirtime,
			models.TransactionTypeBill,
		}).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalExpense)

	// Count transactions
	r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Count(&count)

	// Get by category
	byCategory, _ := r.GetTotalByCategory(ctx, userID, startDate, endDate)

	// Get by source
	bySource, _ := r.GetTotalBySource(ctx, userID, startDate, endDate)

	return &models.TransactionSummary{
		TotalIncome:      totalIncome,
		TotalExpense:     totalExpense,
		NetAmount:        totalIncome - totalExpense,
		TransactionCount: count,
		ByCategory:       byCategory,
		BySource:         bySource,
	}, nil
}

// GetTotalByCategory gets total amounts grouped by category
func (r *repository) GetTotalByCategory(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error) {
	var results []struct {
		Category string
		Total    float64
	}

	err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Select("category, SUM(amount) as total").
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Where("category IS NOT NULL AND category != ''").
		Group("category").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	totals := make(map[string]float64)
	for _, result := range results {
		totals[result.Category] = result.Total
	}

	return totals, nil
}

// GetTotalBySource gets total amounts grouped by source
func (r *repository) GetTotalBySource(ctx context.Context, userID uint, startDate, endDate time.Time) (map[string]float64, error) {
	var results []struct {
		Source string
		Total  float64
	}

	err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Select("transaction_source as source, SUM(amount) as total").
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Group("transaction_source").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	totals := make(map[string]float64)
	for _, result := range results {
		totals[result.Source] = result.Total
	}

	return totals, nil
}

// Count returns the total number of transactions for a user
func (r *repository) Count(ctx context.Context, userID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

// CountByDateRange returns the number of transactions within a date range
func (r *repository) CountByDateRange(ctx context.Context, userID uint, startDate, endDate time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Where("user_id = ? AND transaction_date BETWEEN ? AND ?", userID, startDate, endDate).
		Count(&count).Error
	return count, err
}
