// Package handler provides the foundation for all handler types (Default, Chat, REPL).
package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ther1d/shell_gpt/internal/client"
)

// ChatHandler extends BaseHandler with conversation history persistence via JSON files.
// It maintains multi-turn conversations by storing messages in a session file.
type ChatHandler struct {
	*BaseHandler
	chatID      string
	storagePath string
	messages    []client.Message
}

// ChatSession represents the JSON structure for persisting chat history.
type ChatSession struct {
	Messages []client.Message `json:"messages"`
}

// NewChatHandler creates a new ChatHandler with the given chat ID and storage path.
// It loads existing session history if available, or creates a new session with just the system message.
func NewChatHandler(base *BaseHandler, chatID string, storagePath string) (*ChatHandler, error) {
	h := &ChatHandler{
		BaseHandler: base,
		chatID:      chatID,
		storagePath: storagePath,
		messages:    []client.Message{},
	}

	// Apply role variables before loading
	if err := h.ApplyRoleVariables(); err != nil {
		return nil, fmt.Errorf("failed to apply role variables: %w", err)
	}

	// Add system message
	h.messages = append(h.messages, client.Message{
		Role:    "system",
		Content: h.role.Role,
	})

	// Try to load existing session
	if err := h.LoadSession(); err != nil {
		// If session doesn't exist, that's okay - we'll create it on first save
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load session: %w", err)
		}
	}

	return h, nil
}

// LoadSession loads chat history from JSON file.
// If the file doesn't exist, returns os.ErrNotExist (which is handled gracefully in constructor).
func (h *ChatHandler) LoadSession() error {
	// Create directory if needed
	if err := os.MkdirAll(h.storagePath, 0755); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	filePath := filepath.Join(h.storagePath, h.chatID+".json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var session ChatSession
	if err := json.Unmarshal(data, &session); err != nil {
		return fmt.Errorf("failed to parse session: %w", err)
	}

	// Merge loaded messages (skip system message at index 0)
	if len(session.Messages) > 1 {
		h.messages = append(h.messages[:1], session.Messages[1:]...)
	}

	return nil
}

// SaveSession saves chat history to JSON file.
func (h *ChatHandler) SaveSession() error {
	// Create directory if needed
	if err := os.MkdirAll(h.storagePath, 0755); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	filePath := filepath.Join(h.storagePath, h.chatID+".json")

	session := ChatSession{
		Messages: h.messages,
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize session: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write session: %w", err)
	}

	return nil
}

// MakeMessages appends the new user prompt to existing conversation history.
func (h *ChatHandler) MakeMessages(prompt string) []client.Message {
	// Append user message to history
	h.messages = append(h.messages, client.Message{
		Role:    "user",
		Content: prompt,
	})

	return h.messages
}

// Handle processes a request with conversation history persistence.
// It appends the user prompt, gets the completion, appends the assistant response, and saves the session.
func (h *ChatHandler) Handle(ctx context.Context, req Request) (string, error) {
	// Build messages (appends to history)
	messages := h.MakeMessages(req.Prompt)

	// Get completion
	result, err := h.GetCompletion(ctx, messages, req)
	if err != nil {
		return "", err
	}

	// Append assistant response to history
	h.messages = append(h.messages, client.Message{
		Role:    "assistant",
		Content: result,
	})

	// Save session
	if err := h.SaveSession(); err != nil {
		return result, fmt.Errorf("failed to save session: %w", err)
	}

	return result, nil
}

// GetMessages returns the current message history.
func (h *ChatHandler) GetMessages() []client.Message {
	return h.messages
}

// ClearHistory resets the conversation to just the system message.
func (h *ChatHandler) ClearHistory() {
	h.messages = []client.Message{
		{
			Role:    "system",
			Content: h.role.Role,
		},
	}
}
