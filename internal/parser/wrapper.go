package parser

import (
	"fmt"
	"strings"
)

// WrapCode wraps user code in a proper Go program structure
// It intelligently handles imports and creates a main function
func WrapCode(code string) string {
	lines := strings.Split(code, "\n")

	// Check if code already has package declaration
	hasPackage := false
	hasMain := false
	userImports := []string{}
	codeLines := []string{}
	inImportBlock := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Skip empty lines at the start
		if trimmed == "" && i == 0 {
			continue
		}

		// Check for package declaration
		if strings.HasPrefix(trimmed, "package ") {
			hasPackage = true
			continue
		}

		// Check for func main
		if strings.Contains(trimmed, "func main()") {
			hasMain = true
		}

		// Handle import statements
		if strings.HasPrefix(trimmed, "import (") {
			inImportBlock = true
			continue
		}

		if inImportBlock {
			if strings.HasPrefix(trimmed, ")") {
				inImportBlock = false
				continue
			}
			if trimmed != "" && !strings.HasPrefix(trimmed, "//") {
				userImports = append(userImports, trimmed)
			}
			continue
		}

		if strings.HasPrefix(trimmed, "import ") {
			// Single import
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				userImports = append(userImports, parts[1])
			}
			continue
		}

		// Add actual code lines
		if trimmed != "" || len(codeLines) > 0 {
			codeLines = append(codeLines, line)
		}
	}

	// If already has package and main, return as-is
	if hasPackage && hasMain {
		return code
	}

	// Build the wrapped code
	var result strings.Builder

	// Add package declaration
	result.WriteString("package main\n\n")

	// Add imports
	if len(userImports) > 0 {
		result.WriteString("import (\n")

		// Deduplicate imports
		importMap := make(map[string]bool)
		for _, imp := range userImports {
			cleaned := strings.Trim(imp, `"`)
			if !importMap[cleaned] {
				result.WriteString(fmt.Sprintf("\t%q\n", cleaned))
				importMap[cleaned] = true
			}
		}

		result.WriteString(")\n\n")
	}

	// Add main function if needed
	if !hasMain {
		result.WriteString("func main() {\n")
		for _, line := range codeLines {
			if line == "" {
				result.WriteString("\n")
			} else {
				result.WriteString("\t" + line + "\n")
			}
		}
		result.WriteString("}\n")
	} else {
		// Just add the code as-is
		for _, line := range codeLines {
			result.WriteString(line + "\n")
		}
	}

	return result.String()
}
