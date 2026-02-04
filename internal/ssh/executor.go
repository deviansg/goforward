package ssh

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"goforward/internal/parser"
)

// ExecutionRequest represents a remote code execution request
type ExecutionRequest struct {
	Code    string
	Timeout time.Duration
}

// ExecutionResult represents the result of remote code execution
type ExecutionResult struct {
	Output   string
	Error    string
	Duration time.Duration
}

// Executor handles remote code execution via SSH
type Executor struct {
	client  *Client
	tempDir string
}

// NewExecutor creates a new SSH executor
func NewExecutor(client *Client) *Executor {
	return &Executor{
		client:  client,
		tempDir: "/tmp/goforward",
	}
}

// Execute executes Go code on the remote host
func (e *Executor) Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	startTime := time.Now()

	// Create local temp directory
	localTempDir, err := os.MkdirTemp("", "goforward-ssh-*")
	if err != nil {
		return &ExecutionResult{
			Error:    fmt.Sprintf("failed to create local temp dir: %v", err),
			Duration: time.Since(startTime),
		}, err
	}
	defer os.RemoveAll(localTempDir)

	// Write code to local file
	localMainFile := filepath.Join(localTempDir, "main.go")
	wrappedCode := e.wrapCode(req.Code)
	if err := os.WriteFile(localMainFile, []byte(wrappedCode), 0644); err != nil {
		return &ExecutionResult{
			Error:    fmt.Sprintf("failed to write code: %v", err),
			Duration: time.Since(startTime),
		}, err
	}

	// Create remote temp directory
	createDirCmd := fmt.Sprintf("mkdir -p %s", e.tempDir)
	if _, err := e.client.ExecuteCommand(createDirCmd); err != nil {
		return &ExecutionResult{
			Error:    fmt.Sprintf("failed to create remote temp dir: %v", err),
			Duration: time.Since(startTime),
		}, err
	}

	// Upload code to remote host
	remoteMainFile := fmt.Sprintf("%s/main.go", e.tempDir)
	if err := e.client.UploadFile(localMainFile, remoteMainFile); err != nil {
		return &ExecutionResult{
			Error:    fmt.Sprintf("failed to upload code: %v", err),
			Duration: time.Since(startTime),
		}, err
	}

	// Initialize Go module on remote
	initModCmd := fmt.Sprintf("cd %s && go mod init goforward/remote 2>&1", e.tempDir)
	if _, err := e.client.ExecuteCommand(initModCmd); err != nil {
		// Non-fatal, might already exist
	}

	// Run go mod tidy
	tidyCmd := fmt.Sprintf("cd %s && go mod tidy 2>&1", e.tempDir)
	if _, err := e.client.ExecuteCommand(tidyCmd); err != nil {
		// Non-fatal
	}

	// Execute code with timeout
	done := make(chan struct {
		output string
		err    error
	}, 1)

	go func() {
		runCmd := fmt.Sprintf("cd %s && timeout %ds go run main.go 2>&1",
			e.tempDir, int(req.Timeout.Seconds()))
		output, err := e.client.ExecuteCommand(runCmd)
		done <- struct {
			output string
			err    error
		}{output, err}
	}()

	select {
	case result := <-done:
		duration := time.Since(startTime)

		execResult := &ExecutionResult{
			Output:   result.output,
			Duration: duration,
		}

		if result.err != nil {
			execResult.Error = result.err.Error()
		}

		// Cleanup remote directory
		cleanupCmd := fmt.Sprintf("rm -rf %s", e.tempDir)
		e.client.ExecuteCommand(cleanupCmd)

		return execResult, nil

	case <-ctx.Done():
		// Cleanup on timeout
		cleanupCmd := fmt.Sprintf("rm -rf %s", e.tempDir)
		e.client.ExecuteCommand(cleanupCmd)

		return &ExecutionResult{
			Error:    "execution timeout",
			Duration: time.Since(startTime),
		}, ctx.Err()
	}
}

// wrapCode wraps user code in a proper main package
func (e *Executor) wrapCode(code string) string {
	return parser.WrapCode(code)
}

// SetTempDir sets the remote temporary directory
func (e *Executor) SetTempDir(dir string) {
	e.tempDir = dir
}
