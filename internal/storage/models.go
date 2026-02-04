package storage

import (
	"time"

	"gorm.io/gorm"
)

// Snippet represents a saved code snippet
type Snippet struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Description string         `json:"description"`
	Code        string         `gorm:"type:text;not null" json:"code"`
	Tags        string         `json:"tags"` // Comma-separated tags
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// ExecutionHistory represents execution history
type ExecutionHistory struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	Code         string         `gorm:"type:text;not null" json:"code"`
	Output       string         `gorm:"type:text" json:"output"`
	Error        string         `gorm:"type:text" json:"error"`
	ExecutorType string         `json:"executorType"`
	Duration     int64          `json:"duration"` // Duration in milliseconds
	ExecutedAt   time.Time      `json:"executedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// SavedConnection represents a saved database or SSH connection
type SavedConnection struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	Name         string         `gorm:"uniqueIndex;not null" json:"name"`
	Type         string         `gorm:"not null" json:"type"` // "database" or "ssh"
	DatabaseType string         `json:"databaseType"`         // postgres, mysql, sqlite
	Host         string         `json:"host"`
	Port         int            `json:"port"`
	Database     string         `json:"database"`
	Username     string         `json:"username"`
	Password     string         `json:"password"` // Should be encrypted
	SSLMode      string         `json:"sslMode"`
	FilePath     string         `json:"filePath"` // For SQLite
	PrivateKey   string         `gorm:"type:text" json:"privateKey"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
