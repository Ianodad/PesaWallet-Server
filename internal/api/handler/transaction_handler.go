package handler

import (
	"strconv"
	"time"

	"github.com/Ianodad/pesawallet-backend/internal/config/models"
	"github.com/Ianodad/pesawallet-backend/internal/transaction"
	"github.com/Ianodad/pesawallet-backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

// TransactionHandler handles transaction-related HTTP requests
type TransactionHandler struct {
	service transaction.Service
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(service transaction.Service) *TransactionHandler {
	return &TransactionHandler{
		service: service,
	}
}

// SyncTransactionsRequest represents the request body for syncing transactions
type SyncTransactionsRequest struct {
	DeviceID     uint                     `json:"device_id"`
	Transactions []TransactionSyncPayload `json:"transactions"`
}

// TransactionSyncPayload represents a transaction from the mobile app
type TransactionSyncPayload struct {
	TransactionType   models.TransactionType   `json:"transaction_type"`
	TransactionSource models.TransactionSource `json:"transaction_source"`
	Amount            float64                  `json:"amount"`
	Currency          string                   `json:"currency"`
	Balance           float64                  `json:"balance"`
	TransactionCode   string                   `json:"transaction_code"`
	ReferenceNumber   string                   `json:"reference_number"`
	TransactionDate   time.Time                `json:"transaction_date"`
	SenderName        string                   `json:"sender_name,omitempty"`
	SenderPhone       string                   `json:"sender_phone,omitempty"`
	RecipientName     string                   `json:"recipient_name,omitempty"`
	RecipientPhone    string                   `json:"recipient_phone,omitempty"`
	BusinessNumber    string                   `json:"business_number,omitempty"`
	BusinessName      string                   `json:"business_name,omitempty"`
	AccountNumber     string                   `json:"account_number,omitempty"`
	SMSBody           string                   `json:"sms_body,omitempty"`
	SMSSender         string                   `json:"sms_sender,omitempty"`
	SMSTimestamp      *time.Time               `json:"sms_timestamp,omitempty"`
}

// SyncTransactions handles the POST /transactions/sync endpoint
func (h *TransactionHandler) SyncTransactions(c *fiber.Ctx) error {
	// Get user ID from JWT
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	// Parse request body
	var req SyncTransactionsRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.BadRequestResponse(c, "Invalid request body")
	}

	// Validate request
	if len(req.Transactions) == 0 {
		return utils.BadRequestResponse(c, "No transactions provided")
	}

	// Convert to domain models
	transactions := make([]*models.Transaction, len(req.Transactions))
	for i, payload := range req.Transactions {
		transactions[i] = &models.Transaction{
			TransactionType:   payload.TransactionType,
			TransactionSource: payload.TransactionSource,
			Amount:            payload.Amount,
			Currency:          payload.Currency,
			Balance:           payload.Balance,
			TransactionCode:   payload.TransactionCode,
			ReferenceNumber:   payload.ReferenceNumber,
			TransactionDate:   payload.TransactionDate,
			SenderName:        payload.SenderName,
			SenderPhone:       payload.SenderPhone,
			RecipientName:     payload.RecipientName,
			RecipientPhone:    payload.RecipientPhone,
			BusinessNumber:    payload.BusinessNumber,
			BusinessName:      payload.BusinessName,
			AccountNumber:     payload.AccountNumber,
			SMSBody:           payload.SMSBody,
			SMSSender:         payload.SMSSender,
			SMSTimestamp:      payload.SMSTimestamp,
		}
	}

	// Sync transactions
	response, err := h.service.SyncTransactions(c.Context(), userID, req.DeviceID, transactions)
	if err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to sync transactions", err)
	}

	return utils.SuccessResponse(c, "Transactions synced successfully", response)
}

// GetTransactions handles the GET /transactions endpoint
func (h *TransactionHandler) GetTransactions(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	// Parse query parameters
	filter := &transaction.TransactionFilter{
		Limit:  50,
		Offset: 0,
	}

	// Parse limit and offset
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = limit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			filter.Offset = offset
		}
	}

	// Parse type filter
	if typeStr := c.Query("type"); typeStr != "" {
		txType := models.TransactionType(typeStr)
		filter.Type = &txType
	}

	// Parse source filter
	if sourceStr := c.Query("source"); sourceStr != "" {
		source := models.TransactionSource(sourceStr)
		filter.Source = &source
	}

	// Parse category filter
	if category := c.Query("category"); category != "" {
		filter.Category = &category
	}

	// Parse date range
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
			filter.StartDate = &startDate
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
			filter.EndDate = &endDate
		}
	}

	// Get transactions
	transactions, err := h.service.GetUserTransactions(c.Context(), userID, filter)
	if err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to get transactions", err)
	}

	return utils.SuccessResponse(c, "Transactions retrieved successfully", transactions)
}

// GetTransaction handles the GET /transactions/:id endpoint
func (h *TransactionHandler) GetTransaction(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	// Parse ID
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return utils.BadRequestResponse(c, "Invalid transaction ID")
	}

	// Get transaction
	tx, err := h.service.GetTransaction(c.Context(), uint(id))
	if err != nil {
		return utils.NotFoundResponse(c, "Transaction not found")
	}

	// Verify ownership
	if tx.UserID != userID {
		return utils.ForbiddenResponse(c, "Access denied")
	}

	return utils.SuccessResponse(c, "Transaction retrieved successfully", tx)
}

// DeleteTransaction handles the DELETE /transactions/:id endpoint
func (h *TransactionHandler) DeleteTransaction(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	// Parse ID
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return utils.BadRequestResponse(c, "Invalid transaction ID")
	}

	// Delete transaction
	if err := h.service.DeleteTransaction(c.Context(), userID, uint(id)); err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to delete transaction", err)
	}

	return utils.SuccessResponse(c, "Transaction deleted successfully", nil)
}

// GetSummary handles the GET /transactions/summary endpoint
func (h *TransactionHandler) GetSummary(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	// Parse date range
	period := c.Query("period", "month")
	startDate, endDate := parsePeriod(period)

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = parsed
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = parsed
		}
	}

	// Get summary
	summary, err := h.service.GetSummary(c.Context(), userID, startDate, endDate)
	if err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to get summary", err)
	}

	return utils.SuccessResponse(c, "Summary retrieved successfully", summary)
}

// GetInsights handles the GET /transactions/insights endpoint
func (h *TransactionHandler) GetInsights(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	period := c.Query("period", "month")

	// Generate insights
	insights, err := h.service.GenerateInsights(c.Context(), userID, period)
	if err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to generate insights", err)
	}

	return utils.SuccessResponse(c, "Insights generated successfully", insights)
}

// PredictExpenses handles the GET /transactions/predict endpoint
func (h *TransactionHandler) PredictExpenses(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	period := c.Query("period", "next_month")

	// Predict expenses
	prediction, err := h.service.PredictExpenses(c.Context(), userID, period)
	if err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to predict expenses", err)
	}

	return utils.SuccessResponse(c, "Expense prediction generated successfully", prediction)
}

// DetectAnomalies handles the GET /transactions/anomalies endpoint
func (h *TransactionHandler) DetectAnomalies(c *fiber.Ctx) error {
	userID, err := utils.GetUserID(c)
	if err != nil {
		return utils.UnauthorizedResponse(c, "Unauthorized")
	}

	// Detect anomalies
	anomalies, err := h.service.DetectAnomalies(c.Context(), userID)
	if err != nil {
		return utils.InternalServerErrorResponse(c, "Failed to detect anomalies", err)
	}

	return utils.SuccessResponse(c, "Anomaly detection completed", anomalies)
}

// Helper function to parse period string to date range
func parsePeriod(period string) (time.Time, time.Time) {
	now := time.Now()
	endDate := now

	switch period {
	case "today":
		startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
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
