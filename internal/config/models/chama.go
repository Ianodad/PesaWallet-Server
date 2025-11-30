package models

import (
	"time"

	"gorm.io/gorm"
)

// Chama represents an investment pool (Rotating Savings and Credit Association)
type Chama struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Chama Information
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Code        string `gorm:"uniqueIndex;not null" json:"code"` // Unique join code

	// Chama Settings
	TotalSlots       int     `gorm:"not null" json:"total_slots"`        // e.g., 5 slots
	AmountPerSlot    float64 `gorm:"not null" json:"amount_per_slot"`    // e.g., 1000 KES
	Currency         string  `gorm:"default:'KES'" json:"currency"`
	ContributionCycle string `gorm:"not null" json:"contribution_cycle"` // weekly, bi-weekly, monthly

	// Payment Settings
	PaymentDay      int    `json:"payment_day"`       // Day of week (1-7) or day of month (1-31)
	PayoutOrder     []uint `gorm:"type:integer[]" json:"payout_order"` // Order of user IDs to receive payouts
	CurrentPayoutIndex int `gorm:"default:0" json:"current_payout_index"`

	// Treasurer Information
	TreasurerID     uint   `gorm:"not null;index" json:"treasurer_id"`
	TreasurerPhone  string `json:"treasurer_phone"` // M-Pesa number for contributions

	// Chairman Information (optional)
	ChairmanID      *uint  `gorm:"index" json:"chairman_id"`

	// Status
	Status          string `gorm:"default:'active'" json:"status"` // active, paused, completed, cancelled
	IsActive        bool   `gorm:"default:true" json:"is_active"`
	StartDate       time.Time `json:"start_date"`
	ExpectedEndDate *time.Time `json:"expected_end_date"`
	ActualEndDate   *time.Time `json:"actual_end_date"`

	// Statistics
	TotalContributions float64 `gorm:"default:0" json:"total_contributions"`
	TotalPayouts      float64 `gorm:"default:0" json:"total_payouts"`
	CurrentCycle      int     `gorm:"default:1" json:"current_cycle"`
	CompletedCycles   int     `gorm:"default:0" json:"completed_cycles"`

	// Relationships
	Treasurer User                `gorm:"foreignKey:TreasurerID" json:"-"`
	Chairman  *User               `gorm:"foreignKey:ChairmanID" json:"chairman,omitempty"`
	Members   []ChamaUser         `gorm:"foreignKey:ChamaID" json:"members,omitempty"`
	Contributions []ChamaContribution `gorm:"foreignKey:ChamaID" json:"-"`
	Payouts   []ChamaPayout       `gorm:"foreignKey:ChamaID" json:"-"`

	// Metadata
	Metadata map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (Chama) TableName() string {
	return "chamas"
}

// ChamaUser represents a member of a Chama
type ChamaUser struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Foreign Keys
	ChamaID uint `gorm:"not null;index" json:"chama_id"`
	UserID  uint `gorm:"not null;index" json:"user_id"`

	// Membership Details
	SlotsOwned       int     `gorm:"not null" json:"slots_owned"` // Number of slots this user owns
	ContributionAmount float64 `json:"contribution_amount"` // Amount = slots_owned * amount_per_slot
	JoinedAt         time.Time `json:"joined_at"`
	PayoutPosition   int     `json:"payout_position"` // Position in payout queue

	// Status
	IsActive         bool   `gorm:"default:true" json:"is_active"`
	HasReceivedPayout bool  `gorm:"default:false" json:"has_received_payout"`
	PayoutReceivedAt *time.Time `json:"payout_received_at"`

	// Contribution Tracking
	TotalContributed float64 `gorm:"default:0" json:"total_contributed"`
	MissedPayments   int     `gorm:"default:0" json:"missed_payments"`
	OnTimePayments   int     `gorm:"default:0" json:"on_time_payments"`

	// Relationships
	Chama User `gorm:"foreignKey:ChamaID" json:"-"`
	User  User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// Metadata
	Metadata map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (ChamaUser) TableName() string {
	return "chama_users"
}

// ChamaContribution represents a contribution made to a Chama
type ChamaContribution struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Foreign Keys
	ChamaID      uint `gorm:"not null;index" json:"chama_id"`
	UserID       uint `gorm:"not null;index" json:"user_id"`
	TransactionID *uint `gorm:"index" json:"transaction_id"` // Link to actual M-Pesa transaction

	// Contribution Details
	Amount          float64   `gorm:"not null" json:"amount"`
	Currency        string    `gorm:"default:'KES'" json:"currency"`
	CycleNumber     int       `json:"cycle_number"`
	ContributionDate time.Time `json:"contribution_date"`

	// Payment Information
	PaymentMethod   string `json:"payment_method"` // mpesa, bank, cash
	PaymentReference string `json:"payment_reference"`

	// Status
	Status          string `gorm:"default:'pending'" json:"status"` // pending, confirmed, rejected
	IsVerified      bool   `gorm:"default:false" json:"is_verified"`
	VerifiedBy      *uint  `json:"verified_by"` // Treasurer ID
	VerifiedAt      *time.Time `json:"verified_at"`

	// Relationships
	Chama       Chama        `gorm:"foreignKey:ChamaID" json:"-"`
	User        User         `gorm:"foreignKey:UserID" json:"-"`
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`

	// Metadata
	Metadata map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (ChamaContribution) TableName() string {
	return "chama_contributions"
}

// ChamaPayout represents a payout from a Chama to a member
type ChamaPayout struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Foreign Keys
	ChamaID uint `gorm:"not null;index" json:"chama_id"`
	UserID  uint `gorm:"not null;index" json:"user_id"`

	// Payout Details
	Amount        float64   `gorm:"not null" json:"amount"`
	Currency      string    `gorm:"default:'KES'" json:"currency"`
	CycleNumber   int       `json:"cycle_number"`
	PayoutDate    time.Time `json:"payout_date"`
	ScheduledDate time.Time `json:"scheduled_date"`

	// Payment Information
	PaymentMethod    string `json:"payment_method"` // mpesa, bank, cash
	PaymentReference string `json:"payment_reference"`
	RecipientPhone   string `json:"recipient_phone"`

	// Status
	Status     string     `gorm:"default:'scheduled'" json:"status"` // scheduled, processing, completed, failed
	PaidBy     *uint      `json:"paid_by"` // Treasurer ID
	PaidAt     *time.Time `json:"paid_at"`

	// Relationships
	Chama Chama `gorm:"foreignKey:ChamaID" json:"-"`
	User  User  `gorm:"foreignKey:UserID" json:"-"`

	// Metadata
	Metadata map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (ChamaPayout) TableName() string {
	return "chama_payouts"
}
