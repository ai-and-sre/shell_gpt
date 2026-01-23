package handler

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ther1d/shell_gpt/internal/client"
	"github.com/ther1d/shell_gpt/internal/role"
)

func TestChatHandler_SaveAndLoadSession(t *testing.T) {
	// Create temporary directory for test
	tmpDir := t.TempDir()

	// Create a base handler with minimal dependencies
	testRole := &role.Role{
		Name: "test",
		Role: "You are a test assistant",
	}

	base := &BaseHandler{
		role: testRole,
	}

	// Create chat handler
	chatID := "test-chat"
	handler, err := NewChatHandler(base, chatID, tmpDir)
	if err != nil {
		t.Fatalf("Failed to create chat handler: %v", err)
	}

	// Verify initial state (should have system message)
	if len(handler.messages) != 1 {
		t.Errorf("Expected 1 message (system), got %d", len(handler.messages))
	}

	if handler.messages[0].Role != "system" {
		t.Errorf("Expected system message, got role: %s", handler.messages[0].Role)
	}

	// Add user and assistant messages
	handler.messages = append(handler.messages, client.Message{
		Role:    "user",
		Content: "Hello",
	})
	handler.messages = append(handler.messages, client.Message{
		Role:    "assistant",
		Content: "Hi there!",
	})

	// Save session
	if err := handler.SaveSession(); err != nil {
		t.Fatalf("Failed to save session: %v", err)
	}

	// Verify file exists
	sessionPath := filepath.Join(tmpDir, chatID+".json")
	if _, err := os.Stat(sessionPath); os.IsNotExist(err) {
		t.Fatalf("Session file not created at %s", sessionPath)
	}

	// Create new handler to load the session
	handler2, err := NewChatHandler(base, chatID, tmpDir)
	if err != nil {
		t.Fatalf("Failed to create second chat handler: %v", err)
	}

	// Verify loaded messages
	if len(handler2.messages) != 3 {
		t.Errorf("Expected 3 messages after load, got %d", len(handler2.messages))
	}

	// Verify message contents
	if handler2.messages[1].Role != "user" || handler2.messages[1].Content != "Hello" {
		t.Errorf("User message not loaded correctly")
	}

	if handler2.messages[2].Role != "assistant" || handler2.messages[2].Content != "Hi there!" {
		t.Errorf("Assistant message not loaded correctly")
	}
}

func TestChatHandler_MakeMessages(t *testing.T) {
	tmpDir := t.TempDir()

	testRole := &role.Role{
		Name: "test",
		Role: "You are a test assistant",
	}

	base := &BaseHandler{
		role: testRole,
	}

	handler, err := NewChatHandler(base, "test-chat", tmpDir)
	if err != nil {
		t.Fatalf("Failed to create chat handler: %v", err)
	}

	// Make messages with a prompt
	prompt := "What is Go?"
	messages := handler.MakeMessages(prompt)

	// Should have system message + user message
	if len(messages) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(messages))
	}

	// Verify last message is the user prompt
	lastMsg := messages[len(messages)-1]
	if lastMsg.Role != "user" || lastMsg.Content != prompt {
		t.Errorf("User message not added correctly. Got role=%s, content=%s", lastMsg.Role, lastMsg.Content)
	}
}

func TestChatHandler_ClearHistory(t *testing.T) {
	tmpDir := t.TempDir()

	testRole := &role.Role{
		Name: "test",
		Role: "You are a test assistant",
	}

	base := &BaseHandler{
		role: testRole,
	}

	handler, err := NewChatHandler(base, "test-chat", tmpDir)
	if err != nil {
		t.Fatalf("Failed to create chat handler: %v", err)
	}

	// Add some messages
	handler.messages = append(handler.messages, client.Message{
		Role:    "user",
		Content: "Hello",
	})
	handler.messages = append(handler.messages, client.Message{
		Role:    "assistant",
		Content: "Hi there!",
	})

	// Clear history
	handler.ClearHistory()

	// Should only have system message
	if len(handler.messages) != 1 {
		t.Errorf("Expected 1 message after clear, got %d", len(handler.messages))
	}

	if handler.messages[0].Role != "system" {
		t.Errorf("Expected system message after clear, got role: %s", handler.messages[0].Role)
	}
}

func TestChatHandler_GetMessages(t *testing.T) {
	tmpDir := t.TempDir()

	testRole := &role.Role{
		Name: "test",
		Role: "You are a test assistant",
	}

	base := &BaseHandler{
		role: testRole,
	}

	handler, err := NewChatHandler(base, "test-chat", tmpDir)
	if err != nil {
		t.Fatalf("Failed to create chat handler: %v", err)
	}

	// Get messages
	messages := handler.GetMessages()

	// Should have system message
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}

	// Verify it's a copy (not direct reference)
	messages = append(messages, client.Message{Role: "user", Content: "test"})
	if len(handler.messages) != 1 {
		t.Errorf("GetMessages should return a copy, not a reference")
	}
}
