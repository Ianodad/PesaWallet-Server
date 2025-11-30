package models

import (
	"time"

	"gorm.io/gorm"
)

type DeviceRole string

const (
	DeviceRoleMaster DeviceRole = "master" // Primary device (business owner)
	DeviceRoleSlave  DeviceRole = "slave"  // Secondary device (employee/till)
)

type Device struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Foreign Keys
	UserID uint `gorm:"not null;index" json:"user_id"`

	// Device Information
	DeviceID       string `gorm:"uniqueIndex;not null" json:"device_id"` // UUID from mobile app
	DeviceName     string `json:"device_name"`                           // User-assigned name
	DeviceModel    string `json:"device_model"`                          // e.g., "Samsung Galaxy S21"
	OSVersion      string `json:"os_version"`                            // e.g., "Android 12"
	AppVersion     string `json:"app_version"`                           // PesaWallet app version
	PhoneNumber    string `gorm:"index" json:"phone_number"`             // Phone number on this device

	// Role and Permissions
	Role        DeviceRole `gorm:"not null;default:'master'" json:"role"`
	IsActive    bool       `gorm:"default:true" json:"is_active"`
	Permissions []string   `gorm:"type:text[]" json:"permissions"` // read, write, delete, export

	// Multi-Device Business Setup
	MasterDeviceID *uint   `gorm:"index" json:"master_device_id"` // Reference to master device
	TillNumber     *string `json:"till_number"`                   // For business with multiple tills
	EmployeeName   *string `json:"employee_name"`                 // For slave devices

	// Activity Tracking
	LastSyncAt     *time.Time `json:"last_sync_at"`
	LastActiveAt   *time.Time `json:"last_active_at"`
	LastIP         string     `json:"last_ip"`
	SyncCount      int64      `gorm:"default:0" json:"sync_count"`
	TransactionCount int64    `gorm:"default:0" json:"transaction_count"`

	// SMS Permissions
	CanReadSMS     bool `gorm:"default:true" json:"can_read_sms"`
	CanParseMPesa  bool `gorm:"default:true" json:"can_parse_mpesa"`
	CanParseBank   bool `gorm:"default:true" json:"can_parse_bank"`
	CanParseBills  bool `gorm:"default:true" json:"can_parse_bills"`

	// Relationships
	User         User          `gorm:"foreignKey:UserID" json:"-"`
	MasterDevice *Device       `gorm:"foreignKey:MasterDeviceID" json:"master_device,omitempty"`
	SlaveDevices []Device      `gorm:"foreignKey:MasterDeviceID" json:"slave_devices,omitempty"`
	Transactions []Transaction `gorm:"foreignKey:DeviceID" json:"-"`

	// Metadata
	FCMToken string                 `json:"fcm_token"` // For push notifications
	Metadata map[string]interface{} `gorm:"type:jsonb" json:"metadata"`
}

// TableName overrides the table name
func (Device) TableName() string {
	return "devices"
}

// IsMaster checks if device is a master device
func (d *Device) IsMaster() bool {
	return d.Role == DeviceRoleMaster
}

// IsSlave checks if device is a slave device
func (d *Device) IsSlave() bool {
	return d.Role == DeviceRoleSlave
}
