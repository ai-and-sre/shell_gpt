// Package client provides streaming OpenAI API integration with function calling support.
package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/sashabaranov/go-openai"
	"github.com/ther1d/shell_gpt/internal/config"
)

// Client wraps the OpenAI client with configuration.
type Client struct {
	client *openai.Client
	config *config.Config
}

// Message represents a chat message with optional tool calls.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall represents a function call requested by the model.
type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function represents a function call with name and arguments.
type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// StreamResponse represents a chunk of the streaming response.
type StreamResponse struct {
	Text      string
	ToolCalls []ToolCall
	Done      bool
	Error     error
}

// CompletionRequest represents a request to the OpenAI API.
type CompletionRequest struct {
	Model       string
	Messages    []Message
	Temperature float32
	TopP        float32
	Tools       []Tool
}

// Tool represents a function tool definition.
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction represents the function definition within a tool.
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// New creates a new OpenAI client with the given configuration.
func New(cfg *config.Config) *Client {
	apiKey := cfg.OpenAIAPIKey
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}

	clientCfg := openai.DefaultConfig(apiKey)

	// Handle custom base URL
	if cfg.APIBaseURL != "" && cfg.APIBaseURL != "default" {
		clientCfg.BaseURL = cfg.APIBaseURL
	}

	return &Client{
		client: openai.NewClientWithConfig(clientCfg),
		config: cfg,
	}
}

// GetCompletion sends a completion request and returns a channel of streaming responses.
func (c *Client) GetCompletion(ctx context.Context, req CompletionRequest) (<-chan StreamResponse, error) {
	responseChan := make(chan StreamResponse, 10)

	// Convert our Message format to openai.ChatCompletionMessage
	messages := make([]openai.ChatCompletionMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}

		// Handle tool call messages
		if len(msg.ToolCalls) > 0 {
			toolCalls := make([]openai.ToolCall, len(msg.ToolCalls))
			for j, tc := range msg.ToolCalls {
				toolCalls[j] = openai.ToolCall{
					ID:   tc.ID,
					Type: openai.ToolTypeFunction,
					Function: openai.FunctionCall{
						Name:      tc.Function.Name,
						Arguments: tc.Function.Arguments,
					},
				}
			}
			messages[i].ToolCalls = toolCalls
		}

		// Handle tool response messages
		if msg.ToolCallID != "" {
			messages[i].ToolCallID = msg.ToolCallID
		}
	}

	// Convert tools
	var tools []openai.Tool
	if len(req.Tools) > 0 {
		tools = make([]openai.Tool, len(req.Tools))
		for i, t := range req.Tools {
			tools[i] = openai.Tool{
				Type: openai.ToolTypeFunction,
				Function: &openai.FunctionDefinition{
					Name:        t.Function.Name,
					Description: t.Function.Description,
					Parameters:  t.Function.Parameters,
				},
			}
		}
	}

	go func() {
		defer close(responseChan)

		if c.config.DisableStreaming {
			// Non-streaming mode
			resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
				Model:       req.Model,
				Messages:    messages,
				Temperature: req.Temperature,
				TopP:        req.TopP,
				Tools:       tools,
			})

			if err != nil {
				responseChan <- StreamResponse{Error: fmt.Errorf("failed to create completion: %w", err)}
				return
			}

			if len(resp.Choices) > 0 {
				choice := resp.Choices[0]

				// Check for tool calls
				if len(choice.Message.ToolCalls) > 0 {
					toolCalls := make([]ToolCall, len(choice.Message.ToolCalls))
					for i, tc := range choice.Message.ToolCalls {
						toolCalls[i] = ToolCall{
							ID:   tc.ID,
							Type: string(tc.Type),
							Function: Function{
								Name:      tc.Function.Name,
								Arguments: tc.Function.Arguments,
							},
						}
					}
					responseChan <- StreamResponse{ToolCalls: toolCalls}
				} else {
					responseChan <- StreamResponse{Text: choice.Message.Content}
				}
			}

			responseChan <- StreamResponse{Done: true}
			return
		}

		// Streaming mode
		stream, err := c.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
			Model:       req.Model,
			Messages:    messages,
			Temperature: req.Temperature,
			TopP:        req.TopP,
			Tools:       tools,
			Stream:      true,
		})

		if err != nil {
			responseChan <- StreamResponse{Error: fmt.Errorf("failed to create completion stream: %w", err)}
			return
		}
		defer stream.Close()

		var accumulatedToolCalls []ToolCall

		for {
			select {
			case <-ctx.Done():
				responseChan <- StreamResponse{Error: ctx.Err()}
				return
			default:
			}

			response, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				responseChan <- StreamResponse{Done: true}
				return
			}

			if err != nil {
				responseChan <- StreamResponse{Error: fmt.Errorf("stream error: %w", err)}
				return
			}

			if len(response.Choices) == 0 {
				continue
			}

			delta := response.Choices[0].Delta

			// Handle tool calls
			if len(delta.ToolCalls) > 0 {
				for _, tc := range delta.ToolCalls {
					// Accumulate tool calls
					if tc.Index != nil {
						idx := *tc.Index
						for len(accumulatedToolCalls) <= idx {
							accumulatedToolCalls = append(accumulatedToolCalls, ToolCall{})
						}

						if tc.ID != "" {
							accumulatedToolCalls[idx].ID = tc.ID
						}
						if tc.Type != "" {
							accumulatedToolCalls[idx].Type = string(tc.Type)
						}
						if tc.Function.Name != "" {
							accumulatedToolCalls[idx].Function.Name = tc.Function.Name
						}
						if tc.Function.Arguments != "" {
							accumulatedToolCalls[idx].Function.Arguments += tc.Function.Arguments
						}
					}
				}
			}

			// Handle text content
			if delta.Content != "" {
				responseChan <- StreamResponse{Text: delta.Content}
			}

			// Check finish reason
			if response.Choices[0].FinishReason == "tool_calls" && len(accumulatedToolCalls) > 0 {
				responseChan <- StreamResponse{ToolCalls: accumulatedToolCalls}
			}
		}
	}()

	return responseChan, nil
}
