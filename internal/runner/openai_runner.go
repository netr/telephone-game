package runner

import (
	"context"
	"fmt"
	"strconv"
	"strings"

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

// Run executes a mode using OpenAI with feedback
func (r *OpenAIRunner) Run(ctx context.Context, mode models.Mode, input string) (string, error) {
	// First API call: Clean up the text
	cleanedText, err := r.cleanText(ctx, mode, input)
	if err != nil {
		return "", err
	}

	return cleanedText, nil
}

// cleanText performs the main text cleanup
func (r *OpenAIRunner) cleanText(ctx context.Context, mode models.Mode, input string) (string, error) {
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
		return "", fmt.Errorf("failed to call OpenAI for text cleanup: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI")
	}

	return resp.Choices[0].Message.Content, nil
}

// GenerateFeedback creates a fun roast/feedback of the original speech
func (r *OpenAIRunner) GenerateFeedback(ctx context.Context, originalText string) (*models.SpeechFeedback, error) {
	feedbackPrompt := `You're a speech coach giving fun, constructive feedback. Rate this transcribed speech and roast it a bit!

Analyze this text for:
- Filler word usage (um, uh, like, you know, so, actually, basically, etc.)
- Clarity and vocabulary choice
- Overall coherence and explanation quality
- Speaking confidence

Give a score 1-10 and SHORT feedback (2-3 sentences max). Be direct but encouraging - make it feel like a fun game to improve.

Format your response as:
Score: [1-10]
Fillers: [count]
Feedback: [2-3 sentences of constructive roasting]

Text to analyze:
` + originalText

	req := openai.ChatCompletionRequest{
		Messages: []openai.Message{
			{
				Role:    "user",
				Content: feedbackPrompt,
			},
		},
		MaxTokens:   200,
		Temperature: 0.8,
	}

	resp, err := r.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to call OpenAI for feedback: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no feedback response from OpenAI")
	}

	return r.parseFeedback(resp.Choices[0].Message.Content), nil
}

// parseFeedback extracts score, filler count, and summary from the feedback response
func (r *OpenAIRunner) parseFeedback(response string) *models.SpeechFeedback {
	feedback := &models.SpeechFeedback{
		Score:       5, // default
		FillerCount: 0, // default
		Summary:     "Analysis complete!",
	}

	lines := strings.Split(response, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(strings.ToLower(line), "score:") {
			scoreStr := strings.TrimSpace(strings.TrimPrefix(line, "Score:"))
			scoreStr = strings.TrimSpace(strings.TrimPrefix(scoreStr, "score:"))
			if score, err := strconv.Atoi(scoreStr); err == nil && score >= 1 && score <= 10 {
				feedback.Score = score
			}
		} else if strings.HasPrefix(strings.ToLower(line), "fillers:") {
			fillerStr := strings.TrimSpace(strings.TrimPrefix(line, "Fillers:"))
			fillerStr = strings.TrimSpace(strings.TrimPrefix(fillerStr, "fillers:"))
			if count, err := strconv.Atoi(fillerStr); err == nil && count >= 0 {
				feedback.FillerCount = count
			}
		} else if strings.HasPrefix(strings.ToLower(line), "feedback:") {
			feedbackText := strings.TrimSpace(strings.TrimPrefix(line, "Feedback:"))
			feedbackText = strings.TrimSpace(strings.TrimPrefix(feedbackText, "feedback:"))
			if feedbackText != "" {
				feedback.Summary = feedbackText
			}
		}
	}

	return feedback
}
