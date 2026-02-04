package database

import (
	"gorm.io/gorm"
)

// ConnectionConfig represents database connection configuration
type ConnectionConfig struct {
	Name     string `json:"name"`
	Type     string `json:"type"` // postgres, mysql, sqlite
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
	SSLMode  string `json:"sslMode,omitempty"`
	FilePath string `json:"filePath,omitempty"` // For SQLite
}

// Connection represents an active database connection
type Connection struct {
	Name   string
	Config *ConnectionConfig
	DB     *gorm.DB
}

// ConnectionStatus represents the status of a database connection
type ConnectionStatus struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Connected bool   `json:"connected"`
	Error     string `json:"error,omitempty"`
}
