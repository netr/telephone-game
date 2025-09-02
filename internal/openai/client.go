package openai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
	"github.com/openai/openai-go/v2/shared"
)

// Client wraps the OpenAI client with our configuration
type Client struct {
	client openai.Client
	model  shared.ChatModel
}

// NewClient creates a new OpenAI client
func NewClient(apiKey string, model string) *Client {
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	// Convert string model to shared.ChatModel
	var chatModel shared.ChatModel
	switch model {
	case "gpt-4":
		chatModel = shared.ChatModelGPT4
	case "gpt-4-turbo":
		chatModel = shared.ChatModelGPT4Turbo
	case "gpt-3.5-turbo":
		chatModel = "gpt-3.5-turbo" // Use string directly
	case "gpt-4o":
		chatModel = "gpt-4o" // Use string directly
	case "gpt-5-2025-08-07":
		chatModel = "gpt-5-2025-08-07" // Use string directly for GPT-5
	default:
		chatModel = shared.ChatModel(model) // Use the model string directly for any other models
	}

	return &Client{
		client: client,
		model:  chatModel,
	}
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse represents a chat completion response
type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
}

// Choice represents a completion choice
type Choice struct {
	Index   int     `json:"index"`
	Message Message `json:"message"`
}

// CreateChatCompletion creates a chat completion
func (c *Client) CreateChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	// Convert our messages to OpenAI format
	messages := make([]openai.ChatCompletionMessageParamUnion, len(req.Messages))
	for i, msg := range req.Messages {
		switch msg.Role {
		case "user":
			messages[i] = openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(msg.Content),
					},
				},
			}
		case "assistant":
			messages[i] = openai.ChatCompletionMessageParamUnion{
				OfAssistant: &openai.ChatCompletionAssistantMessageParam{
					Content: openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: openai.String(msg.Content),
					},
				},
			}
		case "system":
			messages[i] = openai.ChatCompletionMessageParamUnion{
				OfSystem: &openai.ChatCompletionSystemMessageParam{
					Content: openai.ChatCompletionSystemMessageParamContentUnion{
						OfString: openai.String(msg.Content),
					},
				},
			}
		default:
			return nil, fmt.Errorf("unsupported message role: %s", msg.Role)
		}
	}

	// Create the completion request
	params := openai.ChatCompletionNewParams{
		Messages: messages,
		Model:    c.model,
	}

	params.ReasoningEffort = openai.ReasoningEffort("low")
	params.Verbosity = openai.ChatCompletionNewParamsVerbosity("low")

	completion, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create chat completion: %w", err)
	}

	// Convert response to our format
	response := &ChatCompletionResponse{
		ID:      completion.ID,
		Object:  string(completion.Object),
		Created: completion.Created,
		Model:   completion.Model,
		Choices: make([]Choice, len(completion.Choices)),
	}

	for i, choice := range completion.Choices {
		response.Choices[i] = Choice{
			Index: int(choice.Index),
			Message: Message{
				Role:    string(choice.Message.Role),
				Content: choice.Message.Content,
			},
		}
	}

	return response, nil
}
