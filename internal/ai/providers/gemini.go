package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Ianodad/pesawallet-backend/internal/ai"
	"github.com/Ianodad/pesawallet-backend/internal/config/models"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// GeminiProvider implements AIProvider for Google Gemini
type GeminiProvider struct {
	client *genai.Client
	model  *genai.GenerativeModel
	apiKey string
}

// NewGeminiProvider creates a new Gemini AI provider
func NewGeminiProvider(ctx context.Context) (*GeminiProvider, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not set")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	modelName := os.Getenv("GEMINI_MODEL")
	if modelName == "" {
		modelName = "gemini-pro"
	}

	model := client.GenerativeModel(modelName)

	// Configure model settings
	model.SetTemperature(0.2) // Lower temperature for more consistent categorization
	model.SetTopP(0.8)
	model.SetTopK(40)
	model.SetMaxOutputTokens(1024)

	return &GeminiProvider{
		client: client,
		model:  model,
		apiKey: apiKey,
	}, nil
}

// CategorizeTransaction categorizes a transaction using Gemini
func (p *GeminiProvider) CategorizeTransaction(ctx context.Context, tx *models.Transaction) (string, float64, error) {
	prompt := fmt.Sprintf(`You are a financial transaction categorizer. Categorize the following transaction into ONE of these categories:
%s

Transaction Details:
- Type: %s
- Amount: %.2f %s
- Merchant/Business: %s
- Description: %s
- Source: %s

Respond ONLY with a JSON object in this exact format:
{"category": "category_name", "confidence": 0.95}

Choose the most appropriate category from the list above.`,
		strings.Join(ai.CommonCategories, ", "),
		tx.TransactionType,
		tx.Amount,
		tx.Currency,
		getBusiness(tx),
		tx.Description,
		tx.TransactionSource,
	)

	resp, err := p.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", 0, fmt.Errorf("gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return "", 0, fmt.Errorf("no response from Gemini")
	}

	// Extract text from response
	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			responseText += string(txt)
		}
	}

	// Parse JSON response
	var result struct {
		Category   string  `json:"category"`
		Confidence float64 `json:"confidence"`
	}

	// Clean the response text (remove markdown code blocks if present)
	responseText = strings.TrimSpace(responseText)
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	if err := json.Unmarshal([]byte(responseText), &result); err != nil {
		return "", 0, fmt.Errorf("failed to parse Gemini response: %w", err)
	}

	return result.Category, result.Confidence, nil
}

// GenerateInsights generates financial insights
func (p *GeminiProvider) GenerateInsights(ctx context.Context, userID uint, transactions []*models.Transaction, period string) ([]ai.Insight, error) {
	if len(transactions) == 0 {
		return []ai.Insight{}, nil
	}

	// Prepare transaction summary
	summary := prepareTransactionSummary(transactions)

	prompt := fmt.Sprintf(`Analyze these financial transactions and provide 3-5 actionable insights:

Period: %s
Total Transactions: %d
%s

Provide insights as a JSON array with this structure:
[{
  "type": "spending_pattern|saving_opportunity|anomaly|trend",
  "title": "Short title",
  "description": "Detailed description",
  "impact": "high|medium|low",
  "category": "relevant category",
  "amount": 0.0,
  "suggestion": "Actionable suggestion",
  "confidence": 0.95
}]`, period, len(transactions), summary)

	resp, err := p.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no response from Gemini")
	}

	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			responseText += string(txt)
		}
	}

	responseText = cleanJSONResponse(responseText)

	var insights []ai.Insight
	if err := json.Unmarshal([]byte(responseText), &insights); err != nil {
		return nil, fmt.Errorf("failed to parse insights: %w", err)
	}

	return insights, nil
}

// PredictExpenses predicts future expenses
func (p *GeminiProvider) PredictExpenses(ctx context.Context, userID uint, transactions []*models.Transaction, period string) (*ai.ExpensePrediction, error) {
	// TODO: Implement expense prediction logic
	return &ai.ExpensePrediction{
		Period:          period,
		PredictedAmount: 0,
		Confidence:      0,
		ByCategory:      make(map[string]float64),
		Trend:           "stable",
	}, nil
}

// DetectAnomalies detects unusual transactions
func (p *GeminiProvider) DetectAnomalies(ctx context.Context, transactions []*models.Transaction) ([]ai.Anomaly, error) {
	// TODO: Implement anomaly detection logic
	return []ai.Anomaly{}, nil
}

// GenerateDescription generates a human-readable description
func (p *GeminiProvider) GenerateDescription(ctx context.Context, tx *models.Transaction) (string, error) {
	prompt := fmt.Sprintf(`Create a brief, user-friendly description (max 50 characters) for this transaction:
Type: %s
Amount: %.2f %s
Merchant: %s

Respond with ONLY the description text, no quotes or extra formatting.`,
		tx.TransactionType, tx.Amount, tx.Currency, getBusiness(tx))

	resp, err := p.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no response from Gemini")
	}

	var description string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			description += string(txt)
		}
	}

	return strings.TrimSpace(description), nil
}

// SuggestTags suggests relevant tags
func (p *GeminiProvider) SuggestTags(ctx context.Context, tx *models.Transaction) ([]string, error) {
	prompt := fmt.Sprintf(`Suggest 2-4 relevant tags for this transaction:
Type: %s
Amount: %.2f
Category: %s
Merchant: %s

Respond with a JSON array of tags: ["tag1", "tag2", "tag3"]`,
		tx.TransactionType, tx.Amount, tx.Category, getBusiness(tx))

	resp, err := p.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no response from Gemini")
	}

	var responseText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			responseText += string(txt)
		}
	}

	responseText = cleanJSONResponse(responseText)

	var tags []string
	if err := json.Unmarshal([]byte(responseText), &tags); err != nil {
		return nil, fmt.Errorf("failed to parse tags: %w", err)
	}

	return tags, nil
}

// Name returns the provider name
func (p *GeminiProvider) Name() string {
	return "gemini"
}

// IsAvailable checks if the provider is configured
func (p *GeminiProvider) IsAvailable() bool {
	return p.apiKey != ""
}

// Helper functions

func getBusiness(tx *models.Transaction) string {
	if tx.BusinessName != "" {
		return tx.BusinessName
	}
	if tx.RecipientName != "" {
		return tx.RecipientName
	}
	return "Unknown"
}

func prepareTransactionSummary(transactions []*models.Transaction) string {
	totalAmount := 0.0
	categoryTotals := make(map[string]float64)

	for _, tx := range transactions {
		totalAmount += tx.Amount
		if tx.Category != "" {
			categoryTotals[tx.Category] += tx.Amount
		}
	}

	summary := fmt.Sprintf("Total Amount: %.2f\n", totalAmount)
	summary += "By Category:\n"
	for category, amount := range categoryTotals {
		summary += fmt.Sprintf("- %s: %.2f\n", category, amount)
	}

	return summary
}

func cleanJSONResponse(text string) string {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	return strings.TrimSpace(text)
}
