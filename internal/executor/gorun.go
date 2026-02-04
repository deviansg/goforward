package executor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"goforward/internal/parser"
)

// GoRunExecutor implements code execution using `go run`
type GoRunExecutor struct {
	tempDir string
}

// NewGoRunExecutor creates a new go run executor
func NewGoRunExecutor(tempDir string) *GoRunExecutor {
	if tempDir == "" {
		tempDir = os.TempDir()
	}
	return &GoRunExecutor{
		tempDir: tempDir,
	}
}

// Execute runs Go code using `go run`
func (g *GoRunExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	startTime := time.Now()

	// Create temporary directory for this execution
	execDir, err := os.MkdirTemp(g.tempDir, "goforward-*")
	if err != nil {
		return &ExecutionResult{
			Error:        fmt.Sprintf("failed to create temp dir: %v", err),
			ExecutorType: "gorun",
			Duration:     time.Since(startTime),
		}, err
	}
	defer os.RemoveAll(execDir)

	// Initialize go module
	if err := g.initModule(ctx, execDir); err != nil {
		return &ExecutionResult{
			Error:        fmt.Sprintf("failed to init module: %v", err),
			ExecutorType: "gorun",
			Duration:     time.Since(startTime),
		}, err
	}

	// Write code to main.go
	mainFile := filepath.Join(execDir, "main.go")
	wrappedCode := g.wrapCode(req.Code, req.Context)
	if err := os.WriteFile(mainFile, []byte(wrappedCode), 0644); err != nil {
		return &ExecutionResult{
			Error:        fmt.Sprintf("failed to write code: %v", err),
			ExecutorType: "gorun",
			Duration:     time.Since(startTime),
		}, err
	}

	// Download dependencies
	if err := g.downloadDependencies(ctx, execDir); err != nil {
		// Non-fatal, continue execution
		fmt.Printf("warning: failed to download dependencies: %v\n", err)
	}

	// Run the code
	cmd := exec.CommandContext(ctx, "go", "run", mainFile)
	cmd.Dir = execDir

	output, err := cmd.CombinedOutput()
	duration := time.Since(startTime)

	result := &ExecutionResult{
		Output:       string(output),
		ExecutorType: "gorun",
		Duration:     duration,
	}

	if err != nil {
		result.Error = err.Error()
	}

	return result, nil
}

// IsCompatible checks if code can be executed (always true for go run)
func (g *GoRunExecutor) IsCompatible(code string) bool {
	return true
}

// initModule initializes a Go module in the temp directory
func (g *GoRunExecutor) initModule(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, "go", "mod", "init", "goforward/temp")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go mod init failed: %v\nOutput: %s", err, output)
	}
	return nil
}

// downloadDependencies runs go mod tidy to download dependencies
func (g *GoRunExecutor) downloadDependencies(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, "go", "mod", "tidy")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go mod tidy failed: %v\nOutput: %s", err, output)
	}
	return nil
}

// wrapCode wraps user code in a proper main package
func (g *GoRunExecutor) wrapCode(code string, ctx *ExecutionContext) string {
	// Use the parser wrapper to intelligently handle user's imports
	return parser.WrapCode(code)
}
