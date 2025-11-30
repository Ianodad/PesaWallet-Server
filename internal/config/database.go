package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Ianodad/pesawallet-backend/internal/config/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database holds the database connection
type Database struct {
	DB *gorm.DB
}

// NewDatabase creates a new database connection to Supabase Postgres
func NewDatabase() (*Database, error) {
	// Get database URI from environment
	dsn := os.Getenv("SUPABASE_DB_URI")
	if dsn == "" {
		return nil, fmt.Errorf("SUPABASE_DB_URI environment variable is not set")
	}

	// Configure GORM logger
	logLevel := logger.Info
	if os.Getenv("ENVIRONMENT") == "production" {
		logLevel = logger.Error
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying SQL database
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings
	maxIdleConns := 10
	maxOpenConns := 100
	if v := os.Getenv("DATABASE_MAX_IDLE_CONNS"); v != "" {
		fmt.Sscanf(v, "%d", &maxIdleConns)
	}
	if v := os.Getenv("DATABASE_MAX_OPEN_CONNS"); v != "" {
		fmt.Sscanf(v, "%d", &maxOpenConns)
	}

	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("✅ Successfully connected to Supabase Postgres")

	return &Database{DB: db}, nil
}

// AutoMigrate runs database migrations
func (d *Database) AutoMigrate() error {
	log.Println("🔄 Running database migrations...")

	err := d.DB.AutoMigrate(
		&models.User{},
		&models.Device{},
		&models.Transaction{},
		&models.Chama{},
		&models.ChamaUser{},
		&models.ChamaContribution{},
		&models.ChamaPayout{},
	)

	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("✅ Database migrations completed successfully")
	return nil
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// CreateIndexes creates additional indexes for better performance
func (d *Database) CreateIndexes() error {
	log.Println("🔄 Creating additional database indexes...")

	// Transaction indexes for common queries
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_transactions_user_date ON transactions(user_id, transaction_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_transactions_user_type ON transactions(user_id, transaction_type)",
		"CREATE INDEX IF NOT EXISTS idx_transactions_user_source ON transactions(user_id, transaction_source)",
		"CREATE INDEX IF NOT EXISTS idx_transactions_category ON transactions(category)",
		"CREATE INDEX IF NOT EXISTS idx_transactions_ai_pending ON transactions(ai_processed) WHERE ai_processed = false",

		// Device indexes
		"CREATE INDEX IF NOT EXISTS idx_devices_user_active ON devices(user_id, is_active)",
		"CREATE INDEX IF NOT EXISTS idx_devices_master ON devices(master_device_id) WHERE master_device_id IS NOT NULL",

		// Chama indexes
		"CREATE INDEX IF NOT EXISTS idx_chama_users_active ON chama_users(chama_id, is_active)",
		"CREATE INDEX IF NOT EXISTS idx_chama_contributions_cycle ON chama_contributions(chama_id, cycle_number)",
		"CREATE INDEX IF NOT EXISTS idx_chama_payouts_status ON chama_payouts(chama_id, status)",
	}

	for _, idx := range indexes {
		if err := d.DB.Exec(idx).Error; err != nil {
			log.Printf("⚠️  Warning: Failed to create index: %v", err)
		}
	}

	log.Println("✅ Database indexes created successfully")
	return nil
}
