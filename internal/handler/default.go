package handler

import (
	"context"
	"fmt"

	"github.com/ther1d/shell_gpt/internal/client"
)

// DefaultHandler handles single-shot Q&A requests without state persistence.
type DefaultHandler struct {
	*BaseHandler
}

// NewDefaultHandler creates a new default handler.
func NewDefaultHandler(base *BaseHandler) *DefaultHandler {
	return &DefaultHandler{
		BaseHandler: base,
	}
}

// MakeMessages creates a fresh message list with system role and user prompt.
func (h *DefaultHandler) MakeMessages(prompt string) []client.Message {
	return []client.Message{
		{
			Role:    "system",
			Content: h.role.Role,
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}
}

// Handle processes a single-shot request without state persistence.
func (h *DefaultHandler) Handle(ctx context.Context, req Request) (string, error) {
	// Apply role variables ({{.shell}}, {{.os}})
	if err := h.ApplyRoleVariables(); err != nil {
		return "", fmt.Errorf("failed to apply role variables: %w", err)
	}

	// Build messages
	messages := h.MakeMessages(req.Prompt)

	// Get completion
	return h.GetCompletion(ctx, messages, req)
}
