package ai

import (
	"context"
	"fmt"
	"log"

	"github.com/Ianodad/pesawallet-backend/internal/config/models"
)

// Service orchestrates calls to different AI providers
type Service struct {
	providers      map[string]AIProvider
	defaultProvider string
	fallbackOrder  []string
}

// NewService creates a new AI service with multiple providers
func NewService() *Service {
	return &Service{
		providers:      make(map[string]AIProvider),
		fallbackOrder:  []string{}, // Will be set based on available providers
	}
}

// RegisterProvider registers an AI provider
func (s *Service) RegisterProvider(name string, provider AIProvider) {
	if provider.IsAvailable() {
		s.providers[name] = provider
		s.fallbackOrder = append(s.fallbackOrder, name)
		log.Printf("✅ Registered AI provider: %s", name)
	} else {
		log.Printf("⚠️  AI provider %s is not available (check configuration)", name)
	}
}

// SetDefaultProvider sets the default AI provider
func (s *Service) SetDefaultProvider(name string) error {
	if _, exists := s.providers[name]; !exists {
		return fmt.Errorf("provider %s is not registered", name)
	}
	s.defaultProvider = name
	return nil
}

// GetProvider returns a specific provider by name
func (s *Service) GetProvider(name string) (AIProvider, error) {
	provider, exists := s.providers[name]
	if !exists {
		return nil, fmt.Errorf("provider %s not found", name)
	}
	return provider, nil
}

// CategorizeTransaction categorizes a transaction using the specified provider with fallback
func (s *Service) CategorizeTransaction(ctx context.Context, tx *models.Transaction, preferredProvider string) (category string, score float64, providerUsed string, err error) {
	// Try preferred provider first
	if preferredProvider != "" {
		if provider, exists := s.providers[preferredProvider]; exists {
			category, score, err = provider.CategorizeTransaction(ctx, tx)
			if err == nil {
				return category, score, preferredProvider, nil
			}
			log.Printf("⚠️  Failed to categorize with %s: %v, trying fallback", preferredProvider, err)
		}
	}

	// Try default provider
	if s.defaultProvider != "" && s.defaultProvider != preferredProvider {
		if provider, exists := s.providers[s.defaultProvider]; exists {
			category, score, err = provider.CategorizeTransaction(ctx, tx)
			if err == nil {
				return category, score, s.defaultProvider, nil
			}
			log.Printf("⚠️  Failed to categorize with default provider %s: %v", s.defaultProvider, err)
		}
	}

	// Try all providers in fallback order
	for _, providerName := range s.fallbackOrder {
		if providerName == preferredProvider || providerName == s.defaultProvider {
			continue // Already tried
		}
		provider := s.providers[providerName]
		category, score, err = provider.CategorizeTransaction(ctx, tx)
		if err == nil {
			return category, score, providerName, nil
		}
		log.Printf("⚠️  Failed to categorize with fallback provider %s: %v", providerName, err)
	}

	// If all providers fail, use rule-based fallback
	return s.fallbackCategorization(tx), 0.5, "fallback", nil
}

// GenerateInsights generates insights using the preferred provider
func (s *Service) GenerateInsights(ctx context.Context, userID uint, transactions []*models.Transaction, period string, preferredProvider string) ([]Insight, error) {
	provider, err := s.selectProvider(preferredProvider)
	if err != nil {
		return nil, err
	}

	return provider.GenerateInsights(ctx, userID, transactions, period)
}

// PredictExpenses predicts expenses using the preferred provider
func (s *Service) PredictExpenses(ctx context.Context, userID uint, transactions []*models.Transaction, period string, preferredProvider string) (*ExpensePrediction, error) {
	provider, err := s.selectProvider(preferredProvider)
	if err != nil {
		return nil, err
	}

	return provider.PredictExpenses(ctx, userID, transactions, period)
}

// DetectAnomalies detects anomalies using the preferred provider
func (s *Service) DetectAnomalies(ctx context.Context, transactions []*models.Transaction, preferredProvider string) ([]Anomaly, error) {
	provider, err := s.selectProvider(preferredProvider)
	if err != nil {
		return nil, err
	}

	return provider.DetectAnomalies(ctx, transactions)
}

// GenerateDescription generates a description using the preferred provider
func (s *Service) GenerateDescription(ctx context.Context, tx *models.Transaction, preferredProvider string) (string, error) {
	provider, err := s.selectProvider(preferredProvider)
	if err != nil {
		return "", err
	}

	return provider.GenerateDescription(ctx, tx)
}

// SuggestTags suggests tags using the preferred provider
func (s *Service) SuggestTags(ctx context.Context, tx *models.Transaction, preferredProvider string) ([]string, error) {
	provider, err := s.selectProvider(preferredProvider)
	if err != nil {
		return nil, err
	}

	return provider.SuggestTags(ctx, tx)
}

// selectProvider selects a provider based on preference and availability
func (s *Service) selectProvider(preferredProvider string) (AIProvider, error) {
	// Try preferred provider
	if preferredProvider != "" {
		if provider, exists := s.providers[preferredProvider]; exists {
			return provider, nil
		}
	}

	// Try default provider
	if s.defaultProvider != "" {
		if provider, exists := s.providers[s.defaultProvider]; exists {
			return provider, nil
		}
	}

	// Use first available provider
	if len(s.fallbackOrder) > 0 {
		return s.providers[s.fallbackOrder[0]], nil
	}

	return nil, fmt.Errorf("no AI providers available")
}

// fallbackCategorization provides rule-based categorization when AI fails
func (s *Service) fallbackCategorization(tx *models.Transaction) string {
	// Simple rule-based categorization based on transaction type and merchant
	switch tx.TransactionType {
	case models.TransactionTypeReceived:
		if tx.Description != "" && containsAny(tx.Description, []string{"salary", "wages", "payment"}) {
			return "Salary & Income"
		}
		return "Transfer"

	case models.TransactionTypeAirtime:
		return "Airtime & Data"

	case models.TransactionTypePayBill, models.TransactionTypeBill:
		if tx.TransactionSource == models.SourceKenyaPower {
			return "Utilities"
		}
		return "Bills & Payments"

	case models.TransactionTypeBuyGoods:
		if containsAny(tx.BusinessName, []string{"supermarket", "grocery", "store"}) {
			return "Groceries"
		}
		if containsAny(tx.BusinessName, []string{"restaurant", "cafe", "hotel"}) {
			return "Food & Dining"
		}
		return "Shopping"

	case models.TransactionTypeWithdraw:
		return "Cash Withdrawal"

	case models.TransactionTypeDeposit:
		return "Savings & Investments"

	default:
		return "Other"
	}
}

// Helper function to check if string contains any of the keywords
func containsAny(str string, keywords []string) bool {
	if str == "" {
		return false
	}
	lowerStr := toLower(str)
	for _, keyword := range keywords {
		if contains(lowerStr, toLower(keyword)) {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'A' && char <= 'Z' {
			result += string(char + 32)
		} else {
			result += string(char)
		}
	}
	return result
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || indexOfSubstring(s, substr) >= 0)
}

func indexOfSubstring(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
