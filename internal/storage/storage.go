package storage

import (
	"fmt"
	"path/filepath"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Storage manages local SQLite database for snippets and history
type Storage struct {
	db *gorm.DB
}

// NewStorage creates a new storage instance
func NewStorage(dataDir string) (*Storage, error) {
	dbPath := filepath.Join(dataDir, "goforward.db")

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Auto-migrate schemas
	if err := db.AutoMigrate(&Snippet{}, &ExecutionHistory{}, &SavedConnection{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &Storage{db: db}, nil
}

// Close closes the database connection
func (s *Storage) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Snippet operations

// CreateSnippet creates a new code snippet
func (s *Storage) CreateSnippet(snippet *Snippet) error {
	snippet.CreatedAt = time.Now()
	snippet.UpdatedAt = time.Now()
	return s.db.Create(snippet).Error
}

// GetSnippet retrieves a snippet by ID
func (s *Storage) GetSnippet(id uint) (*Snippet, error) {
	var snippet Snippet
	if err := s.db.First(&snippet, id).Error; err != nil {
		return nil, err
	}
	return &snippet, nil
}

// ListSnippets lists all snippets
func (s *Storage) ListSnippets() ([]Snippet, error) {
	var snippets []Snippet
	if err := s.db.Order("updated_at desc").Find(&snippets).Error; err != nil {
		return nil, err
	}
	return snippets, nil
}

// SearchSnippets searches snippets by name or tags
func (s *Storage) SearchSnippets(query string) ([]Snippet, error) {
	var snippets []Snippet
	if err := s.db.Where("name LIKE ? OR tags LIKE ?", "%"+query+"%", "%"+query+"%").
		Order("updated_at desc").Find(&snippets).Error; err != nil {
		return nil, err
	}
	return snippets, nil
}

// UpdateSnippet updates a snippet
func (s *Storage) UpdateSnippet(snippet *Snippet) error {
	snippet.UpdatedAt = time.Now()
	return s.db.Save(snippet).Error
}

// DeleteSnippet deletes a snippet
func (s *Storage) DeleteSnippet(id uint) error {
	return s.db.Delete(&Snippet{}, id).Error
}

// Execution history operations

// CreateHistory creates a new execution history entry
func (s *Storage) CreateHistory(history *ExecutionHistory) error {
	history.ExecutedAt = time.Now()
	return s.db.Create(history).Error
}

// ListHistory lists execution history with optional limit
func (s *Storage) ListHistory(limit int) ([]ExecutionHistory, error) {
	var history []ExecutionHistory
	query := s.db.Order("executed_at desc")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&history).Error; err != nil {
		return nil, err
	}
	return history, nil
}

// DeleteHistory deletes an execution history entry
func (s *Storage) DeleteHistory(id uint) error {
	return s.db.Delete(&ExecutionHistory{}, id).Error
}

// ClearHistory clears all execution history
func (s *Storage) ClearHistory() error {
	return s.db.Where("1 = 1").Delete(&ExecutionHistory{}).Error
}

// Saved connection operations

// CreateConnection creates a new saved connection
func (s *Storage) CreateConnection(conn *SavedConnection) error {
	conn.CreatedAt = time.Now()
	conn.UpdatedAt = time.Now()
	return s.db.Create(conn).Error
}

// GetConnection retrieves a connection by name
func (s *Storage) GetConnection(name string) (*SavedConnection, error) {
	var conn SavedConnection
	if err := s.db.Where("name = ?", name).First(&conn).Error; err != nil {
		return nil, err
	}
	return &conn, nil
}

// ListConnections lists all saved connections
func (s *Storage) ListConnections() ([]SavedConnection, error) {
	var connections []SavedConnection
	if err := s.db.Order("name").Find(&connections).Error; err != nil {
		return nil, err
	}
	return connections, nil
}

// UpdateConnection updates a connection
func (s *Storage) UpdateConnection(conn *SavedConnection) error {
	conn.UpdatedAt = time.Now()
	return s.db.Save(conn).Error
}

// DeleteConnection deletes a connection
func (s *Storage) DeleteConnection(name string) error {
	return s.db.Where("name = ?", name).Delete(&SavedConnection{}).Error
}
