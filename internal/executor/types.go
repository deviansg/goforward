package executor

import (
	"context"
	"time"
)

// ExecutionRequest represents a code execution request
type ExecutionRequest struct {
	Code          string                 `json:"code"`
	Context       *ExecutionContext      `json:"context,omitempty"`
	Timeout       time.Duration          `json:"timeout"`
	DBConnections map[string]interface{} `json:"dbConnections,omitempty"`
	SSHConfig     *SSHConfig             `json:"sshConfig,omitempty"`
}

// ExecutionContext holds persistent state between executions
type ExecutionContext struct {
	Variables     map[string]interface{} `json:"variables"`
	Imports       []string               `json:"imports"`
	PreviousCode  string                 `json:"previousCode"`
	DBConnections map[string]interface{} `json:"dbConnections"`
}

// ExecutionResult represents the result of code execution
type ExecutionResult struct {
	Output       string                 `json:"output"`
	Error        string                 `json:"error,omitempty"`
	ExecutorType string                 `json:"executorType"` // "yaegi" or "gorun"
	Duration     time.Duration          `json:"duration"`
	Context      *ExecutionContext      `json:"context,omitempty"`
	Data         map[string]interface{} `json:"data,omitempty"` // Structured data (tables, JSON)
}

// SSHConfig holds SSH connection configuration
type SSHConfig struct {
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password,omitempty"`
	PrivateKey string `json:"privateKey,omitempty"`
}

// Executor interface for code execution
type Executor interface {
	Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error)
	IsCompatible(code string) bool
}
