package executor

import (
	"encoding/json"
	"sync"
)

// ContextManager manages execution context persistence
type ContextManager struct {
	mu      sync.RWMutex
	context *ExecutionContext
}

// NewContextManager creates a new context manager
func NewContextManager() *ContextManager {
	return &ContextManager{
		context: &ExecutionContext{
			Variables:     make(map[string]interface{}),
			Imports:       make([]string, 0),
			DBConnections: make(map[string]interface{}),
		},
	}
}

// GetContext returns a copy of the current context
func (cm *ContextManager) GetContext() *ExecutionContext {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// Deep copy to prevent race conditions
	contextCopy := &ExecutionContext{
		Variables:     make(map[string]interface{}),
		Imports:       make([]string, len(cm.context.Imports)),
		PreviousCode:  cm.context.PreviousCode,
		DBConnections: make(map[string]interface{}),
	}

	for k, v := range cm.context.Variables {
		contextCopy.Variables[k] = v
	}
	copy(contextCopy.Imports, cm.context.Imports)
	for k, v := range cm.context.DBConnections {
		contextCopy.DBConnections[k] = v
	}

	return contextCopy
}

// UpdateContext updates the execution context
func (cm *ContextManager) UpdateContext(ctx *ExecutionContext) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if ctx == nil {
		return
	}

	// Update variables
	if ctx.Variables != nil {
		for k, v := range ctx.Variables {
			cm.context.Variables[k] = v
		}
	}

	// Update imports (merge unique)
	if ctx.Imports != nil {
		importMap := make(map[string]bool)
		for _, imp := range cm.context.Imports {
			importMap[imp] = true
		}
		for _, imp := range ctx.Imports {
			if !importMap[imp] {
				cm.context.Imports = append(cm.context.Imports, imp)
			}
		}
	}

	// Update previous code
	if ctx.PreviousCode != "" {
		cm.context.PreviousCode = ctx.PreviousCode
	}

	// Update DB connections
	if ctx.DBConnections != nil {
		for k, v := range ctx.DBConnections {
			cm.context.DBConnections[k] = v
		}
	}
}

// Reset clears the execution context
func (cm *ContextManager) Reset() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.context = &ExecutionContext{
		Variables:     make(map[string]interface{}),
		Imports:       make([]string, 0),
		DBConnections: make(map[string]interface{}),
	}
}

// SerializeContext serializes the context to JSON
func (cm *ContextManager) SerializeContext() (string, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	data, err := json.Marshal(cm.context)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// DeserializeContext deserializes the context from JSON
func (cm *ContextManager) DeserializeContext(data string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	var ctx ExecutionContext
	if err := json.Unmarshal([]byte(data), &ctx); err != nil {
		return err
	}

	cm.context = &ctx
	return nil
}
