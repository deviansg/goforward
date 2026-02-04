package database

import (
	"fmt"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Manager manages database connections
type Manager struct {
	mu          sync.RWMutex
	connections map[string]*Connection
}

// NewManager creates a new database manager
func NewManager() *Manager {
	return &Manager{
		connections: make(map[string]*Connection),
	}
}

// Connect establishes a database connection
func (m *Manager) Connect(config *ConnectionConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if connection already exists
	if _, exists := m.connections[config.Name]; exists {
		return fmt.Errorf("connection '%s' already exists", config.Name)
	}

	var db *gorm.DB
	var err error

	switch config.Type {
	case "postgres":
		db, err = m.connectPostgres(config)
	case "mysql":
		db, err = m.connectMySQL(config)
	case "sqlite":
		db, err = m.connectSQLite(config)
	default:
		return fmt.Errorf("unsupported database type: %s", config.Type)
	}

	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", config.Type, err)
	}

	// Test connection
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get DB instance: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Store connection
	m.connections[config.Name] = &Connection{
		Name:   config.Name,
		Config: config,
		DB:     db,
	}

	return nil
}

// Disconnect closes a database connection
func (m *Manager) Disconnect(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	conn, exists := m.connections[name]
	if !exists {
		return fmt.Errorf("connection '%s' not found", name)
	}

	sqlDB, err := conn.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get DB instance: %w", err)
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close connection: %w", err)
	}

	delete(m.connections, name)
	return nil
}

// GetConnection retrieves a connection by name
func (m *Manager) GetConnection(name string) (*gorm.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, exists := m.connections[name]
	if !exists {
		return nil, fmt.Errorf("connection '%s' not found", name)
	}

	return conn.DB, nil
}

// ListConnections returns all active connections
func (m *Manager) ListConnections() []ConnectionStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make([]ConnectionStatus, 0, len(m.connections))
	for _, conn := range m.connections {
		status := ConnectionStatus{
			Name:      conn.Name,
			Type:      conn.Config.Type,
			Connected: true,
		}

		// Test connection
		sqlDB, err := conn.DB.DB()
		if err != nil {
			status.Connected = false
			status.Error = err.Error()
		} else if err := sqlDB.Ping(); err != nil {
			status.Connected = false
			status.Error = err.Error()
		}

		statuses = append(statuses, status)
	}

	return statuses
}

// connectPostgres creates a PostgreSQL connection
func (m *Manager) connectPostgres(config *ConnectionConfig) (*gorm.DB, error) {
	sslMode := config.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.Username, config.Password, config.Database, sslMode)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

// connectMySQL creates a MySQL connection
func (m *Manager) connectMySQL(config *ConnectionConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.Username, config.Password, config.Host, config.Port, config.Database)

	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}

// connectSQLite creates a SQLite connection
func (m *Manager) connectSQLite(config *ConnectionConfig) (*gorm.DB, error) {
	if config.FilePath == "" {
		return nil, fmt.Errorf("filePath is required for SQLite")
	}

	return gorm.Open(sqlite.Open(config.FilePath), &gorm.Config{})
}
