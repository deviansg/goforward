package executor

import (
	"bytes"
	"context"
	"io"
	"os"
	"reflect"
	"time"

	"goforward/internal/parser"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

// YaegiExecutor implements Go code execution using Yaegi interpreter
type YaegiExecutor struct {
	interp *interp.Interpreter
}

// NewYaegiExecutor creates a new Yaegi executor
func NewYaegiExecutor() *YaegiExecutor {
	i := interp.New(interp.Options{})
	i.Use(stdlib.Symbols)

	return &YaegiExecutor{
		interp: i,
	}
}

// Execute runs Go code using Yaegi interpreter
func (y *YaegiExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	startTime := time.Now()

	// Create a new interpreter for each execution to ensure isolation
	i := interp.New(interp.Options{})
	i.Use(stdlib.Symbols)

	// Inject DB connections if available
	if req.DBConnections != nil {
		for name, conn := range req.DBConnections {
			if conn != nil {
				dbSymbol := map[string]reflect.Value{
					name: reflect.ValueOf(conn),
				}
				i.Use(interp.Exports{
					"goforward/db": dbSymbol,
				})
			}
		}
	}

	// Capture stdout - Yaegi doesn't support SetOutput, use os.Stdout redirection
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Start goroutine to capture output
	outputChan := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outputChan <- buf.String()
	}()

	// Wrap code intelligently - respects user's imports
	wrappedCode := parser.WrapCode(req.Code)

	// Execute with timeout
	done := make(chan error, 1)
	go func() {
		_, err := i.Eval(wrappedCode)
		done <- err
	}()

	select {
	case err := <-done:
		// Restore stdout and get captured output
		w.Close()
		os.Stdout = oldStdout
		output := <-outputChan
		duration := time.Since(startTime)

		result := &ExecutionResult{
			Output:       output,
			ExecutorType: "yaegi",
			Duration:     duration,
		}

		if err != nil {
			result.Error = err.Error()
			return result, nil
		}

		return result, nil

	case <-ctx.Done():
		w.Close()
		os.Stdout = oldStdout
		return &ExecutionResult{
			Error:        "execution timeout",
			ExecutorType: "yaegi",
			Duration:     time.Since(startTime),
		}, ctx.Err()
	}
}

// IsCompatible checks if code can be executed by Yaegi
func (y *YaegiExecutor) IsCompatible(code string) bool {
	// Yaegi has limitations with:
	// - CGO
	// - Complex reflection
	// - Certain stdlib packages
	// For now, we'll try to execute and fallback on error
	return true
}
