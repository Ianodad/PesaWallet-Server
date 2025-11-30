package providers

import (
	"context"
	"fmt"
	"os"

	"github.com/Ianodad/pesawallet-backend/internal/ai"
	"github.com/Ianodad/pesawallet-backend/internal/config/models"
)

// CustomProvider implements AIProvider for custom Python/gRPC ML service
type CustomProvider struct {
	grpcURL string
	enabled bool
	// TODO: Add gRPC client when implementing
	// client  pb.AIServiceClient
}

// NewCustomProvider creates a new custom AI provider
func NewCustomProvider() (*CustomProvider, error) {
	grpcURL := os.Getenv("CUSTOM_AI_GRPC_URL")
	if grpcURL == "" {
		grpcURL = "localhost:50051"
	}

	enabled := os.Getenv("CUSTOM_AI_ENABLED") == "true"

	// TODO: Initialize gRPC connection
	// conn, err := grpc.Dial(grpcURL, grpc.WithInsecure())
	// if err != nil {
	//     return nil, fmt.Errorf("failed to connect to custom AI service: %w", err)
	// }
	// client := pb.NewAIServiceClient(conn)

	return &CustomProvider{
		grpcURL: grpcURL,
		enabled: enabled,
	}, nil
}

// CategorizeTransaction categorizes a transaction using custom ML model
func (p *CustomProvider) CategorizeTransaction(ctx context.Context, tx *models.Transaction) (string, float64, error) {
	if !p.enabled {
		return "", 0, fmt.Errorf("custom AI provider is not enabled")
	}

	// TODO: Implement gRPC call to custom Python ML service
	// Example:
	// req := &pb.CategorizeRequest{
	//     TransactionType: string(tx.TransactionType),
	//     Amount:         tx.Amount,
	//     Merchant:       getBusiness(tx),
	//     Description:    tx.Description,
	// }
	// resp, err := p.client.Categorize(ctx, req)
	// if err != nil {
	//     return "", 0, err
	// }
	// return resp.Category, resp.Confidence, nil

	return "", 0, fmt.Errorf("custom AI provider not yet implemented")
}

// GenerateInsights generates financial insights using custom model
func (p *CustomProvider) GenerateInsights(ctx context.Context, userID uint, transactions []*models.Transaction, period string) ([]ai.Insight, error) {
	if !p.enabled {
		return nil, fmt.Errorf("custom AI provider is not enabled")
	}

	// TODO: Implement gRPC call
	return []ai.Insight{}, fmt.Errorf("custom AI provider not yet implemented")
}

// PredictExpenses predicts future expenses using custom model
func (p *CustomProvider) PredictExpenses(ctx context.Context, userID uint, transactions []*models.Transaction, period string) (*ai.ExpensePrediction, error) {
	if !p.enabled {
		return nil, fmt.Errorf("custom AI provider is not enabled")
	}

	// TODO: Implement gRPC call
	return &ai.ExpensePrediction{
		Period:          period,
		PredictedAmount: 0,
		Confidence:      0,
		ByCategory:      make(map[string]float64),
		Trend:           "stable",
	}, nil
}

// DetectAnomalies detects unusual transactions using custom model
func (p *CustomProvider) DetectAnomalies(ctx context.Context, transactions []*models.Transaction) ([]ai.Anomaly, error) {
	if !p.enabled {
		return nil, fmt.Errorf("custom AI provider is not enabled")
	}

	// TODO: Implement gRPC call
	return []ai.Anomaly{}, fmt.Errorf("custom AI provider not yet implemented")
}

// GenerateDescription generates a human-readable description
func (p *CustomProvider) GenerateDescription(ctx context.Context, tx *models.Transaction) (string, error) {
	if !p.enabled {
		return "", fmt.Errorf("custom AI provider is not enabled")
	}

	// TODO: Implement gRPC call
	return "", fmt.Errorf("custom AI provider not yet implemented")
}

// SuggestTags suggests relevant tags
func (p *CustomProvider) SuggestTags(ctx context.Context, tx *models.Transaction) ([]string, error) {
	if !p.enabled {
		return nil, fmt.Errorf("custom AI provider is not enabled")
	}

	// TODO: Implement gRPC call
	return []string{}, fmt.Errorf("custom AI provider not yet implemented")
}

// Name returns the provider name
func (p *CustomProvider) Name() string {
	return "custom"
}

// IsAvailable checks if the provider is configured and enabled
func (p *CustomProvider) IsAvailable() bool {
	return p.enabled && p.grpcURL != ""
}
