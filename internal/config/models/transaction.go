package models

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string

const (
	TransactionTypeSent     TransactionType = "sent"
	TransactionTypeReceived TransactionType = "received"
	TransactionTypePayBill  TransactionType = "paybill"
	TransactionTypeBuyGoods TransactionType = "buygoods"
	TransactionTypeDeposit  TransactionType = "deposit"
	TransactionTypeWithdraw TransactionType = "withdraw"
	TransactionTypeAirtime  TransactionType = "airtime"
	TransactionTypeReverse  TransactionType = "reverse"
	TransactionTypeBill     TransactionType = "bill"     // Utility bills
	TransactionTypeBank     TransactionType = "bank"     // Bank transactions
)

type TransactionSource string

const (
	SourceMPesa       TransactionSource = "mpesa"
	SourceKCB         TransactionSource = "kcb"
	SourceEquity      TransactionSource = "equity"
	SourceNCBA        TransactionSource = "ncba"
	SourceKenyaPower  TransactionSource = "kenya_power"
	SourceSafaricom   TransactionSource = "safaricom"
	SourceZuku        TransactionSource = "zuku"
	SourceManual      TransactionSource = "manual"
)

type Transaction struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Foreign Keys
	UserID   uint   `gorm:"not null;index" json:"user_id"`
	DeviceID *uint  `gorm:"index" json:"device_id"`

	// Transaction Details
	TransactionType   TransactionType   `gorm:"not null;index" json:"transaction_type"`
	TransactionSource TransactionSource `gorm:"not null;index" json:"transaction_source"`
	Amount            float64           `gorm:"not null" json:"amount"`
	Currency          string            `gorm:"default:'KES'" json:"currency"`
	Balance           float64           `json:"balance"` // Balance after transaction

	// Transaction Identifiers
	TransactionCode string    `gorm:"index" json:"transaction_code"` // e.g., M-Pesa code
	ReferenceNumber string    `gorm:"index" json:"reference_number"`
	TransactionDate time.Time `gorm:"index" json:"transaction_date"`

	// Parties Involved
	SenderName      string `json:"sender_name"`
	SenderPhone     string `json:"sender_phone"`
	RecipientName   string `json:"recipient_name"`
	RecipientPhone  string `json:"recipient_phone"`
	BusinessNumber  string `json:"business_number"`  // PayBill/BuyGoods number
	BusinessName    string `json:"business_name"`
	AccountNumber   string `json:"account_number"`   // For PayBill

	// AI-Generated Fields
	Category        string  `gorm:"index" json:"category"` // e.g., food, transport, utilities
	CategoryScore   float64 `json:"category_score"`        // Confidence score
	Description     string  `json:"description"`
	Tags            []string `gorm:"type:text[]" json:"tags"`
	IsAnomaly       bool    `gorm:"default:false" json:"is_anomaly"`
	AnomalyScore    float64 `json:"anomaly_score"`
	AIProcessed     bool    `gorm:"default:false;index" json:"ai_processed"`
	AIProvider      string  `json:"ai_provider"` // Which AI processed this

	// SMS Metadata
	SMSBody         string             `gorm:"type:text" json:"sms_body"`
	SMSSender       string             `json:"sms_sender"`
	SMSTimestamp    *time.Time         `json:"sms_timestamp"`

	// Status and Flags
	Status          string `gorm:"default:'completed'" json:"status"` // completed, pending, failed, reversed
	IsReconciled    bool   `gorm:"default:false" json:"is_reconciled"`
	IsSynced        bool   `gorm:"default:false;index" json:"is_synced"`

	// Relationships
	User   User    `gorm:"foreignKey:UserID" json:"-"`
	Device *Device `gorm:"foreignKey:DeviceID" json:"device,omitempty"`

	// Metadata
	Metadata map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (Transaction) TableName() string {
	return "transactions"
}

// TransactionSummary represents aggregated transaction data
type TransactionSummary struct {
	TotalIncome      float64            `json:"total_income"`
	TotalExpense     float64            `json:"total_expense"`
	NetAmount        float64            `json:"net_amount"`
	TransactionCount int64              `json:"transaction_count"`
	ByCategory       map[string]float64 `json:"by_category"`
	BySource         map[string]float64 `json:"by_source"`
	Period           string             `json:"period"` // daily, weekly, monthly, yearly
}
