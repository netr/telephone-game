package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/netr/telephone-game/pkg/models"
)

// MockRunner implements the Runner interface for testing without API calls
type MockRunner struct {
	delay time.Duration
}

// NewMockRunner creates a new mock runner
func NewMockRunner() *MockRunner {
	return &MockRunner{
		delay: time.Second * 2, // Simulate API delay
	}
}

// Run simulates text rewriting for testing
func (r *MockRunner) Run(ctx context.Context, mode models.Mode, input string) (string, error) {
	// Simulate processing delay
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(r.delay):
	}

	// Simple mock transformations based on mode
	switch mode.Name {
	case "TTS Cleanup":
		return r.mockTTSCleanup(input), nil
	default:
		return fmt.Sprintf("Mock rewrite of: %s", input), nil
	}
}

// mockTTSCleanup simulates TTS cleanup transformations
func (r *MockRunner) mockTTSCleanup(input string) string {
	result := input

	// Simple transformations that TTS cleanup might do
	replacements := map[string]string{
		"um":       "",
		"uh":       "",
		"like":     "",
		"you know": "",
		"..":       ".",
		"  ":       " ",
	}

	for old, new := range replacements {
		result = strings.ReplaceAll(result, old, new)
	}

	// Clean up extra spaces
	result = strings.TrimSpace(result)

	// Capitalize first letter
	if len(result) > 0 {
		result = strings.ToUpper(string(result[0])) + result[1:]
	}

	// Add period if missing
	if len(result) > 0 && !strings.HasSuffix(result, ".") && !strings.HasSuffix(result, "!") && !strings.HasSuffix(result, "?") {
		result += "."
	}

	return result
}
