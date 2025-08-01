//go:build tools

package tools

// Development tools dependencies
// These imports ensure the tools are tracked in go.mod but not included in the binary
import (
	_ "github.com/air-verse/air" // Hot reload for development
)

// To add more dev tools:
// _ "github.com/golangci/golangci-lint/cmd/golangci-lint" // Linting
// _ "github.com/swaggo/swag/cmd/swag"                     // API documentation
// _ "github.com/golang/mock/mockgen"                      // Mock generation