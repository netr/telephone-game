package runner

import (
	"context"
	"fmt"

	"github.com/netr/telephone-game/internal/openai"
	"github.com/netr/telephone-game/pkg/models"
)

// OpenAIRunner implements the Runner interface using OpenAI
type OpenAIRunner struct {
	client *openai.Client
}

// NewOpenAIRunner creates a new OpenAI runner
func NewOpenAIRunner(client *openai.Client) *OpenAIRunner {
	return &OpenAIRunner{
		client: client,
	}
}

// Run executes a mode using OpenAI
func (r *OpenAIRunner) Run(ctx context.Context, mode models.Mode, input string) (string, error) {
	// Combine the mode prompt with the user input
	fullPrompt := mode.Prompt + "\n\n" + input

	req := openai.ChatCompletionRequest{
		Messages: []openai.Message{
			{
				Role:    "user",
				Content: fullPrompt,
			},
		},
		MaxTokens:   1000,
		Temperature: 0.7,
	}

	resp, err := r.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to call OpenAI: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI")
	}

	return resp.Choices[0].Message.Content, nil
}
