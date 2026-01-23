// Package handler provides the foundation for all handler types (Default, Chat, REPL).
package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ther1d/shell_gpt/internal/cache"
	"github.com/ther1d/shell_gpt/internal/client"
	"github.com/ther1d/shell_gpt/internal/config"
	"github.com/ther1d/shell_gpt/internal/function"
	"github.com/ther1d/shell_gpt/internal/printer"
	"github.com/ther1d/shell_gpt/internal/role"
)

// Handler is the interface for all handler types.
type Handler interface {
	// MakeMessages constructs the message list for the LLM API call.
	MakeMessages(prompt string) []client.Message

	// Handle processes a request and returns the final response.
	Handle(ctx context.Context, req Request) (string, error)
}

// Request represents a request to the handler.
type Request struct {
	Prompt      string
	Model       string
	Temperature float32
	TopP        float32
	Caching     bool
	Functions   bool
}

// BaseHandler provides the core functionality for all handler types.
type BaseHandler struct {
	client   *client.Client
	cache    *cache.Cache
	role     *role.Role
	printer  printer.Printer
	config   *config.Config
	registry *function.Registry
}

// NewBaseHandler creates a new BaseHandler with the given dependencies.
func NewBaseHandler(
	cfg *config.Config,
	client *client.Client,
	cache *cache.Cache,
	role *role.Role,
	printer printer.Printer,
	registry *function.Registry,
) *BaseHandler {
	return &BaseHandler{
		client:   client,
		cache:    cache,
		role:     role,
		printer:  printer,
		config:   cfg,
		registry: registry,
	}
}

// GetCompletion handles the LLM API call with streaming, function calling, and caching.
func (h *BaseHandler) GetCompletion(ctx context.Context, messages []client.Message, req Request) (string, error) {
	// Build client request
	clientReq := client.CompletionRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		TopP:        req.TopP,
	}

	// Add function tools if enabled
	if req.Functions && h.registry != nil {
		clientReq.Tools = h.registry.GetSchemas()
	}

	// Check cache if enabled
	if req.Caching && h.cache != nil {
		cacheKey := h.cache.GenerateKey(clientReq.Model, messages)
		if cached, found := h.cache.Get(cacheKey); found {
			// Print cached result
			textChan := make(chan string, 1)
			textChan <- cached
			close(textChan)
			h.printer.Print(textChan, false)
			return cached, nil
		}
	}

	// Call LLM API
	stream, err := h.client.GetCompletion(ctx, clientReq)
	if err != nil {
		return "", fmt.Errorf("failed to get completion: %w", err)
	}

	// Process stream
	var result strings.Builder
	textChan := make(chan string, 10)
	doneChan := make(chan struct{})
	var printErr error

	// Start printer in goroutine
	go func() {
		_, printErr = h.printer.Print(textChan, !h.config.DisableStreaming)
		close(doneChan)
	}()

	var pendingToolCalls []client.ToolCall

	for response := range stream {
		if response.Error != nil {
			close(textChan)
			<-doneChan
			return "", fmt.Errorf("stream error: %w", response.Error)
		}

		if response.Text != "" {
			result.WriteString(response.Text)
			textChan <- response.Text
		}

		if len(response.ToolCalls) > 0 {
			pendingToolCalls = response.ToolCalls
		}

		if response.Done {
			close(textChan)
			break
		}
	}

	<-doneChan // Wait for printer to finish

	if printErr != nil {
		return "", fmt.Errorf("print error: %w", printErr)
	}

	// Handle function calls
	if len(pendingToolCalls) > 0 {
		return h.handleFunctionCalls(ctx, messages, pendingToolCalls, req)
	}

	finalResult := result.String()

	// Save to cache if enabled and no function calls
	if req.Caching && h.cache != nil && !strings.Contains(finalResult, "@FunctionCall") {
		cacheKey := h.cache.GenerateKey(clientReq.Model, messages)
		h.cache.Set(cacheKey, finalResult)
	}

	return finalResult, nil
}

// handleFunctionCalls executes tool calls and recursively gets completion.
func (h *BaseHandler) handleFunctionCalls(
	ctx context.Context,
	messages []client.Message,
	toolCalls []client.ToolCall,
	req Request,
) (string, error) {
	// Add assistant message with tool calls
	messages = append(messages, client.Message{
		Role:      "assistant",
		Content:   "",
		ToolCalls: toolCalls,
	})

	// Execute each function call
	for _, tc := range toolCalls {
		// Parse arguments
		var args map[string]interface{}
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
			return "", fmt.Errorf("failed to parse function arguments: %w", err)
		}

		// Execute function
		result, err := h.registry.Execute(tc.Function.Name, args)
		if err != nil {
			result = fmt.Sprintf("Error executing function: %v", err)
		}

		// Print function output if enabled
		if h.config.ShowFunctionsOutput {
			fmt.Printf("\n@FunctionCall: %s\n", tc.Function.Name)
			fmt.Printf("Arguments: %s\n", tc.Function.Arguments)
			fmt.Printf("Result: %s\n\n", result)
		}

		// Add function result message
		messages = append(messages, client.Message{
			Role:       "tool",
			Content:    result,
			ToolCallID: tc.ID,
		})
	}

	// Recursively call GetCompletion with updated messages
	// Disable caching for function call results
	recursiveReq := req
	recursiveReq.Caching = false

	return h.GetCompletion(ctx, messages, recursiveReq)
}

// ApplyRoleVariables applies template variables to the role.
func (h *BaseHandler) ApplyRoleVariables() error {
	vars := role.GetDefaultVariables()
	return h.role.ApplyVariables(vars)
}
