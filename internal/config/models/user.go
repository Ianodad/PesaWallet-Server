package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// User Information
	Email         string `gorm:"uniqueIndex;not null" json:"email"`
	PhoneNumber   string `gorm:"uniqueIndex" json:"phone_number"`
	PasswordHash  string `gorm:"not null" json:"-"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	ProfileImage  string `json:"profile_image"`

	// Account Status
	IsEmailVerified bool   `gorm:"default:false" json:"is_email_verified"`
	IsPhoneVerified bool   `gorm:"default:false" json:"is_phone_verified"`
	Status          string `gorm:"default:'active'" json:"status"` // active, suspended, deleted

	// Subscription
	SubscriptionTier string     `gorm:"default:'free'" json:"subscription_tier"` // free, starter, business
	SubscriptionEnd  *time.Time `json:"subscription_end"`

	// Settings
	Currency       string `gorm:"default:'KES'" json:"currency"`
	Timezone       string `gorm:"default:'Africa/Nairobi'" json:"timezone"`
	Language       string `gorm:"default:'en'" json:"language"`
	AIProvider     string `gorm:"default:'gemini'" json:"ai_provider"` // gemini, claude, openai, custom
	AIEnabled      bool   `gorm:"default:true" json:"ai_enabled"`

	// WhatsApp Integration
	WhatsAppEnabled bool   `json:"whatsapp_enabled"`
	WhatsAppNumber  string `json:"whatsapp_number"`

	// Relationships
	Transactions []Transaction `gorm:"foreignKey:UserID" json:"-"`
	Devices      []Device      `gorm:"foreignKey:UserID" json:"-"`
	Chamas       []ChamaUser   `gorm:"foreignKey:UserID" json:"-"`

	// Metadata
	LastLoginAt     *time.Time             `json:"last_login_at"`
	LastLoginIP     string                 `json:"last_login_ip"`
	RefreshToken    string                 `json:"-"`
	Metadata        map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (User) TableName() string {
	return "users"
}
