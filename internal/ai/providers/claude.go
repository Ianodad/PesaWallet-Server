package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/Ianodad/pesawallet-backend/internal/ai"
	"github.com/Ianodad/pesawallet-backend/internal/config/models"
)

// ClaudeProvider implements AIProvider for Anthropic Claude
type ClaudeProvider struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewClaudeProvider creates a new Claude AI provider
func NewClaudeProvider() (*ClaudeProvider, error) {
	apiKey := os.Getenv("CLAUDE_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("CLAUDE_API_KEY not set")
	}

	model := os.Getenv("CLAUDE_MODEL")
	if model == "" {
		model = "claude-3-sonnet-20240229"
	}

	return &ClaudeProvider{
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{},
	}, nil
}

type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

// CategorizeTransaction categorizes a transaction using Claude
func (p *ClaudeProvider) CategorizeTransaction(ctx context.Context, tx *models.Transaction) (string, float64, error) {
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

	responseText, err := p.callClaude(ctx, prompt)
	if err != nil {
		return "", 0, err
	}

	var result struct {
		Category   string  `json:"category"`
		Confidence float64 `json:"confidence"`
	}

	responseText = cleanJSONResponse(responseText)
	if err := json.Unmarshal([]byte(responseText), &result); err != nil {
		return "", 0, fmt.Errorf("failed to parse Claude response: %w", err)
	}

	return result.Category, result.Confidence, nil
}

// GenerateInsights generates financial insights
func (p *ClaudeProvider) GenerateInsights(ctx context.Context, userID uint, transactions []*models.Transaction, period string) ([]ai.Insight, error) {
	if len(transactions) == 0 {
		return []ai.Insight{}, nil
	}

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

	responseText, err := p.callClaude(ctx, prompt)
	if err != nil {
		return nil, err
	}

	responseText = cleanJSONResponse(responseText)

	var insights []ai.Insight
	if err := json.Unmarshal([]byte(responseText), &insights); err != nil {
		return nil, fmt.Errorf("failed to parse insights: %w", err)
	}

	return insights, nil
}

// PredictExpenses predicts future expenses
func (p *ClaudeProvider) PredictExpenses(ctx context.Context, userID uint, transactions []*models.Transaction, period string) (*ai.ExpensePrediction, error) {
	// TODO: Implement expense prediction
	return &ai.ExpensePrediction{
		Period:          period,
		PredictedAmount: 0,
		Confidence:      0,
		ByCategory:      make(map[string]float64),
		Trend:           "stable",
	}, nil
}

// DetectAnomalies detects unusual transactions
func (p *ClaudeProvider) DetectAnomalies(ctx context.Context, transactions []*models.Transaction) ([]ai.Anomaly, error) {
	// TODO: Implement anomaly detection
	return []ai.Anomaly{}, nil
}

// GenerateDescription generates a human-readable description
func (p *ClaudeProvider) GenerateDescription(ctx context.Context, tx *models.Transaction) (string, error) {
	prompt := fmt.Sprintf(`Create a brief, user-friendly description (max 50 characters) for this transaction:
Type: %s
Amount: %.2f %s
Merchant: %s

Respond with ONLY the description text, no quotes or extra formatting.`,
		tx.TransactionType, tx.Amount, tx.Currency, getBusiness(tx))

	description, err := p.callClaude(ctx, prompt)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(description), nil
}

// SuggestTags suggests relevant tags
func (p *ClaudeProvider) SuggestTags(ctx context.Context, tx *models.Transaction) ([]string, error) {
	prompt := fmt.Sprintf(`Suggest 2-4 relevant tags for this transaction:
Type: %s
Amount: %.2f
Category: %s
Merchant: %s

Respond with a JSON array of tags: ["tag1", "tag2", "tag3"]`,
		tx.TransactionType, tx.Amount, tx.Category, getBusiness(tx))

	responseText, err := p.callClaude(ctx, prompt)
	if err != nil {
		return nil, err
	}

	responseText = cleanJSONResponse(responseText)

	var tags []string
	if err := json.Unmarshal([]byte(responseText), &tags); err != nil {
		return nil, fmt.Errorf("failed to parse tags: %w", err)
	}

	return tags, nil
}

// Name returns the provider name
func (p *ClaudeProvider) Name() string {
	return "claude"
}

// IsAvailable checks if the provider is configured
func (p *ClaudeProvider) IsAvailable() bool {
	return p.apiKey != ""
}

// callClaude makes a request to Claude API
func (p *ClaudeProvider) callClaude(ctx context.Context, prompt string) (string, error) {
	reqBody := claudeRequest{
		Model:     p.model,
		MaxTokens: 1024,
		Messages: []claudeMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Claude API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("claude API error (status %d): %s", resp.StatusCode, string(body))
	}

	var claudeResp claudeResponse
	if err := json.NewDecoder(resp.Body).Decode(&claudeResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return "", fmt.Errorf("no content in Claude response")
	}

	return claudeResp.Content[0].Text, nil
}
