package models

import "context"

// Runner interface for executing text rewriting modes
type Runner interface {
	Run(ctx context.Context, mode Mode, input string) (string, error)
}

// RewriteRequest represents a request to rewrite text
type RewriteRequest struct {
	Mode  Mode
	Input string
}

// RewriteResponse represents the response from a rewrite operation
type RewriteResponse struct {
	Original  string
	Rewritten string
	Mode      Mode
}
