// Package handler provides the foundation for all handler types (Default, Chat, REPL).
package handler

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/chzyer/readline"
)

// ReplHandler extends ChatHandler with an interactive REPL loop.
type ReplHandler struct {
	*ChatHandler
	rl *readline.Instance
}

// NewReplHandler creates a new ReplHandler with the given ChatHandler.
func NewReplHandler(chat *ChatHandler) (*ReplHandler, error) {
	// Create readline instance
	rl, err := readline.New("> ")
	if err != nil {
		return nil, fmt.Errorf("failed to create readline: %w", err)
	}

	return &ReplHandler{
		ChatHandler: chat,
		rl:          rl,
	}, nil
}

// Run starts the interactive REPL loop.
func (h *ReplHandler) Run(ctx context.Context, req Request) error {
	defer h.rl.Close()

	fmt.Println("Entering REPL mode. Type 'exit' or press Ctrl+D to quit.")
	fmt.Println("Use triple quotes (\"\"\") for multi-line input.")
	fmt.Println()

	for {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Read input
		line, err := h.rl.Readline()
		if err != nil {
			// EOF or Ctrl+D
			if err == io.EOF || err == readline.ErrInterrupt {
				fmt.Println("\nExiting REPL.")
				return nil
			}
			return fmt.Errorf("readline error: %w", err)
		}

		line = strings.TrimSpace(line)

		// Check for exit commands
		if line == "exit" || line == "quit" || line == "exit()" {
			fmt.Println("Exiting REPL.")
			return nil
		}

		// Skip empty lines
		if line == "" {
			continue
		}

		// Check for special commands
		if strings.HasPrefix(line, "/") {
			h.handleCommand(line)
			continue
		}

		// Check for multi-line input (starts with """)
		if strings.HasPrefix(line, "\"\"\"") {
			line = strings.TrimPrefix(line, "\"\"\"")
			line = strings.TrimSpace(line)

			// Read until closing """
			var multiline strings.Builder
			if line != "" {
				multiline.WriteString(line)
				multiline.WriteString("\n")
			}

			for {
				nextLine, err := h.rl.Readline()
				if err != nil {
					if err == io.EOF || err == readline.ErrInterrupt {
						break
					}
					return fmt.Errorf("readline error during multiline: %w", err)
				}

				if strings.Contains(nextLine, "\"\"\"") {
					// Found closing marker
					parts := strings.SplitN(nextLine, "\"\"\"", 2)
					if parts[0] != "" {
						multiline.WriteString(parts[0])
					}
					break
				}

				multiline.WriteString(nextLine)
				multiline.WriteString("\n")
			}

			line = strings.TrimSpace(multiline.String())
		}

		// Process the prompt
		req.Prompt = line
		_, err = h.Handle(ctx, req)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}

		fmt.Println() // Empty line after response
	}
}

// handleCommand processes special REPL commands.
func (h *ReplHandler) handleCommand(cmd string) {
	cmd = strings.TrimSpace(cmd)

	switch {
	case cmd == "/help":
		fmt.Println("REPL Commands:")
		fmt.Println("  exit, quit, exit()  - Exit the REPL")
		fmt.Println("  /help              - Show this help")
		fmt.Println("  /clear             - Clear conversation history")
		fmt.Println("  /history           - Show conversation history")
		fmt.Println("  \"\"\"               - Start multi-line input (end with \"\"\")")

	case cmd == "/clear":
		h.ClearHistory()
		fmt.Println("Conversation history cleared.")

	case cmd == "/history":
		messages := h.GetMessages()
		fmt.Printf("Conversation history (%d messages):\n", len(messages))
		for i, msg := range messages {
			fmt.Printf("%d. [%s]: %s\n", i+1, msg.Role, truncate(msg.Content, 100))
		}

	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		fmt.Println("Type /help for available commands.")
	}
}

// truncate limits string length for display.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
