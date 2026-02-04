package executor

import (
	"context"
	"fmt"
	"strings"
)

// HybridExecutor tries Yaegi first, falls back to go run
type HybridExecutor struct {
	yaegi         *YaegiExecutor
	gorun         *GoRunExecutor
	contextMgr    *ContextManager
	forceGoRun    bool
	forceYaegi    bool
}

// NewHybridExecutor creates a new hybrid executor
func NewHybridExecutor(tempDir string) *HybridExecutor {
	return &HybridExecutor{
		yaegi:      NewYaegiExecutor(),
		gorun:      NewGoRunExecutor(tempDir),
		contextMgr: NewContextManager(),
	}
}

// Execute runs code using the hybrid strategy
func (h *HybridExecutor) Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	// Merge request context with persistent context
	if req.Context == nil {
		req.Context = h.contextMgr.GetContext()
	} else {
		h.contextMgr.UpdateContext(req.Context)
		req.Context = h.contextMgr.GetContext()
	}

	// Set default timeout if not specified
	if req.Timeout == 0 {
		req.Timeout = 30000 // 30 seconds
	}

	// For now, prefer go run for reliability (Yaegi has output capture issues)
	// TODO: Fix Yaegi stdout capture and re-enable
	useGoRun := true

	// Check if code should skip Yaegi
	if h.shouldSkipYaegi(req.Code) || h.forceGoRun || useGoRun {
		return h.gorun.Execute(ctx, req)
	}

	// Try Yaegi first
	if !h.forceGoRun && !useGoRun {
		result, err := h.yaegi.Execute(ctx, req)

		// If Yaegi succeeds, update context and return
		if err == nil && result.Error == "" {
			h.updateContextFromResult(req.Code, result)
			return result, nil
		}

		// If Yaegi fails with certain errors, don't fallback
		if err != nil && !h.shouldFallback(err) {
			return result, err
		}

		// If result has error but it's not a timeout/critical error, fallback
		if result != nil && result.Error != "" && h.shouldFallback(fmt.Errorf(result.Error)) {
			// Fallback to go run
		} else if result != nil {
			return result, err
		}
	}

	// Fallback to go run
	result, err := h.gorun.Execute(ctx, req)
	if err == nil {
		h.updateContextFromResult(req.Code, result)
	}
	return result, err
}

// IsCompatible checks if code can be executed
func (h *HybridExecutor) IsCompatible(code string) bool {
	return true // Always compatible via fallback
}

// GetContext returns the current execution context
func (h *HybridExecutor) GetContext() *ExecutionContext {
	return h.contextMgr.GetContext()
}

// ResetContext clears the execution context
func (h *HybridExecutor) ResetContext() {
	h.contextMgr.Reset()
}

// SetForceGoRun forces the use of go run instead of Yaegi
func (h *HybridExecutor) SetForceGoRun(force bool) {
	h.forceGoRun = force
}

// SetForceYaegi forces the use of Yaegi (will fail if incompatible)
func (h *HybridExecutor) SetForceYaegi(force bool) {
	h.forceYaegi = force
}

// shouldSkipYaegi determines if Yaegi should be skipped based on code analysis
func (h *HybridExecutor) shouldSkipYaegi(code string) bool {
	// Skip Yaegi for code that imports known incompatible packages
	incompatiblePackages := []string{
		"github.com/mattn/go-sqlite3", // CGO
		"C",                            // CGO
		"unsafe",                       // Unsafe operations
	}

	for _, pkg := range incompatiblePackages {
		if strings.Contains(code, pkg) {
			return true
		}
	}

	return false
}

// shouldFallback determines if we should fallback to go run based on error
func (h *HybridExecutor) shouldFallback(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()

	// Don't fallback on timeout errors
	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		return false
	}

	// Fallback on Yaegi-specific errors
	fallbackIndicators := []string{
		"not defined",
		"cannot use",
		"undefined",
		"unsupported",
		"not implemented",
	}

	for _, indicator := range fallbackIndicators {
		if strings.Contains(errStr, indicator) {
			return true
		}
	}

	return false
}

// updateContextFromResult updates the execution context based on result
func (h *HybridExecutor) updateContextFromResult(code string, result *ExecutionResult) {
	ctx := &ExecutionContext{
		PreviousCode: code,
	}

	// Extract imports from code
	imports := h.extractImports(code)
	if len(imports) > 0 {
		ctx.Imports = imports
	}

	h.contextMgr.UpdateContext(ctx)

	// Update result context
	result.Context = h.contextMgr.GetContext()
}

// extractImports extracts import statements from code
func (h *HybridExecutor) extractImports(code string) []string {
	imports := make([]string, 0)
	lines := strings.Split(code, "\n")

	inImportBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "import (") {
			inImportBlock = true
			continue
		}

		if inImportBlock {
			if strings.HasPrefix(trimmed, ")") {
				inImportBlock = false
				continue
			}

			// Extract import path
			trimmed = strings.Trim(trimmed, `"`)
			if trimmed != "" && !strings.HasPrefix(trimmed, "//") {
				imports = append(imports, trimmed)
			}
		} else if strings.HasPrefix(trimmed, "import ") {
			// Single import statement
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				importPath := strings.Trim(parts[1], `"`)
				imports = append(imports, importPath)
			}
		}
	}

	return imports
}
