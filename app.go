package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"goforward/internal/database"
	"goforward/internal/executor"
	"goforward/internal/ssh"
	"goforward/internal/storage"
)

// App struct
type App struct {
	ctx       context.Context
	executor  *executor.HybridExecutor
	dbManager *database.Manager
	storage   *storage.Storage
	sshClient *ssh.Client
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize executor with temp directory
	tempDir := os.TempDir()
	a.executor = executor.NewHybridExecutor(tempDir)

	// Initialize database manager
	a.dbManager = database.NewManager()

	// Initialize storage
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Failed to get home directory: %v\n", err)
		return
	}

	dataDir := filepath.Join(homeDir, ".goforward")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		fmt.Printf("Failed to create data directory: %v\n", err)
		return
	}

	a.storage, err = storage.NewStorage(dataDir)
	if err != nil {
		fmt.Printf("Failed to initialize storage: %v\n", err)
	}
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.storage != nil {
		a.storage.Close()
	}
	if a.sshClient != nil {
		a.sshClient.Close()
	}
}

// Execute runs Go code
func (a *App) Execute(req *executor.ExecutionRequest) (*executor.ExecutionResult, error) {
	ctx, cancel := context.WithTimeout(a.ctx, req.Timeout*time.Millisecond)
	defer cancel()

	// Add DB connections to request
	if req.DBConnections == nil {
		req.DBConnections = make(map[string]interface{})
	}

	// Execute code
	result, err := a.executor.Execute(ctx, req)

	// Save to history if storage is available
	if a.storage != nil && result != nil {
		history := &storage.ExecutionHistory{
			Code:         req.Code,
			Output:       result.Output,
			Error:        result.Error,
			ExecutorType: result.ExecutorType,
			Duration:     result.Duration.Milliseconds(),
		}
		a.storage.CreateHistory(history)
	}

	return result, err
}

// GetExecutionContext returns the current execution context
func (a *App) GetExecutionContext() *executor.ExecutionContext {
	return a.executor.GetContext()
}

// ResetExecutionContext clears the execution context
func (a *App) ResetExecutionContext() {
	a.executor.ResetContext()
}

// Database operations

// ConnectDatabase creates a database connection
func (a *App) ConnectDatabase(config *database.ConnectionConfig) error {
	return a.dbManager.Connect(config)
}

// DisconnectDatabase closes a database connection
func (a *App) DisconnectDatabase(name string) error {
	return a.dbManager.Disconnect(name)
}

// ListDatabaseConnections returns all active database connections
func (a *App) ListDatabaseConnections() []database.ConnectionStatus {
	return a.dbManager.ListConnections()
}

// SSH operations

// ConnectSSH creates an SSH connection
func (a *App) ConnectSSH(config *ssh.Config) error {
	client, err := ssh.NewClient(config)
	if err != nil {
		return err
	}

	// Test connection
	if err := client.TestConnection(); err != nil {
		client.Close()
		return err
	}

	// Close existing connection if any
	if a.sshClient != nil {
		a.sshClient.Close()
	}

	a.sshClient = client
	return nil
}

// DisconnectSSH closes the SSH connection
func (a *App) DisconnectSSH() error {
	if a.sshClient != nil {
		err := a.sshClient.Close()
		a.sshClient = nil
		return err
	}
	return nil
}

// ExecuteRemote executes code on remote SSH host
func (a *App) ExecuteRemote(code string, timeout int64) (*ssh.ExecutionResult, error) {
	if a.sshClient == nil {
		return nil, fmt.Errorf("no SSH connection established")
	}

	ctx, cancel := context.WithTimeout(a.ctx, time.Duration(timeout)*time.Millisecond)
	defer cancel()

	executor := ssh.NewExecutor(a.sshClient)
	return executor.Execute(ctx, &ssh.ExecutionRequest{
		Code:    code,
		Timeout: time.Duration(timeout) * time.Millisecond,
	})
}

// Storage operations - Snippets

// CreateSnippet creates a new code snippet
func (a *App) CreateSnippet(snippet *storage.Snippet) error {
	if a.storage == nil {
		return fmt.Errorf("storage not initialized")
	}
	return a.storage.CreateSnippet(snippet)
}

// GetSnippet retrieves a snippet by ID
func (a *App) GetSnippet(id uint) (*storage.Snippet, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("storage not initialized")
	}
	return a.storage.GetSnippet(id)
}

// ListSnippets lists all snippets
func (a *App) ListSnippets() ([]storage.Snippet, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("storage not initialized")
	}
	return a.storage.ListSnippets()
}

// SearchSnippets searches snippets by name or tags
func (a *App) SearchSnippets(query string) ([]storage.Snippet, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("storage not initialized")
	}
	return a.storage.SearchSnippets(query)
}

// UpdateSnippet updates a snippet
func (a *App) UpdateSnippet(snippet *storage.Snippet) error {
	if a.storage == nil {
		return fmt.Errorf("storage not initialized")
	}
	return a.storage.UpdateSnippet(snippet)
}

// DeleteSnippet deletes a snippet
func (a *App) DeleteSnippet(id uint) error {
	if a.storage == nil {
		return fmt.Errorf("storage not initialized")
	}
	return a.storage.DeleteSnippet(id)
}

// Storage operations - History

// ListExecutionHistory lists execution history
func (a *App) ListExecutionHistory(limit int) ([]storage.ExecutionHistory, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("storage not initialized")
	}
	return a.storage.ListHistory(limit)
}

// ClearExecutionHistory clears all execution history
func (a *App) ClearExecutionHistory() error {
	if a.storage == nil {
		return fmt.Errorf("storage not initialized")
	}
	return a.storage.ClearHistory()
}

// Storage operations - Saved Connections

// SaveConnection saves a connection configuration
func (a *App) SaveConnection(conn *storage.SavedConnection) error {
	if a.storage == nil {
		return fmt.Errorf("storage not initialized")
	}
	return a.storage.CreateConnection(conn)
}

// GetSavedConnection retrieves a saved connection
func (a *App) GetSavedConnection(name string) (*storage.SavedConnection, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("storage not initialized")
	}
	return a.storage.GetConnection(name)
}

// ListSavedConnections lists all saved connections
func (a *App) ListSavedConnections() ([]storage.SavedConnection, error) {
	if a.storage == nil {
		return nil, fmt.Errorf("storage not initialized")
	}
	return a.storage.ListConnections()
}

// DeleteSavedConnection deletes a saved connection
func (a *App) DeleteSavedConnection(name string) error {
	if a.storage == nil {
		return fmt.Errorf("storage not initialized")
	}
	return a.storage.DeleteConnection(name)
}
