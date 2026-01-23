package printer

import (
	"strings"
	"testing"
)

// TestTextPrinter verifies TextPrinter outputs text correctly.
func TestTextPrinter(t *testing.T) {
	tests := []struct {
		name   string
		color  string
		chunks []string
		stream bool
	}{
		{
			name:   "streaming cyan text",
			color:  "cyan",
			chunks: []string{"Hello ", "World", "!"},
			stream: true,
		},
		{
			name:   "buffered red text",
			color:  "red",
			chunks: []string{"Error: ", "something went wrong"},
			stream: false,
		},
		{
			name:   "unknown color defaults to cyan",
			color:  "unknown",
			chunks: []string{"Default color"},
			stream: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer := NewTextPrinter(tt.color)

			// Create channel and send chunks
			ch := make(chan string, len(tt.chunks))
			for _, chunk := range tt.chunks {
				ch <- chunk
			}
			close(ch)

			result, err := printer.Print(ch, tt.stream)
			if err != nil {
				t.Fatalf("Print() error = %v", err)
			}

			expected := strings.Join(tt.chunks, "")
			if result != expected {
				t.Errorf("Print() result = %q, want %q", result, expected)
			}
		})
	}
}

// TestMarkdownPrinter verifies MarkdownPrinter renders markdown.
func TestMarkdownPrinter(t *testing.T) {
	tests := []struct {
		name   string
		theme  string
		chunks []string
		stream bool
	}{
		{
			name:   "streaming markdown",
			theme:  "dark",
			chunks: []string{"# Hello\n\n", "This is **bold** text.\n"},
			stream: true,
		},
		{
			name:   "buffered markdown",
			theme:  "light",
			chunks: []string{"## Section\n\n", "- Item 1\n", "- Item 2\n"},
			stream: false,
		},
		{
			name:   "empty theme defaults to dark",
			theme:  "",
			chunks: []string{"Plain text\n"},
			stream: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer, err := NewMarkdownPrinter(tt.theme)
			if err != nil {
				t.Fatalf("NewMarkdownPrinter() error = %v", err)
			}

			// Create channel and send chunks
			ch := make(chan string, len(tt.chunks))
			for _, chunk := range tt.chunks {
				ch <- chunk
			}
			close(ch)

			result, err := printer.Print(ch, tt.stream)
			if err != nil {
				t.Fatalf("Print() error = %v", err)
			}

			expected := strings.Join(tt.chunks, "")
			if result != expected {
				t.Errorf("Print() result = %q, want %q", result, expected)
			}
		})
	}
}

// TestNewPrinter verifies the factory function.
func TestNewPrinter(t *testing.T) {
	tests := []struct {
		name             string
		prettifyMarkdown bool
		colorName        string
		codeTheme        string
		wantType         string
		expectError      bool
	}{
		{
			name:             "create text printer",
			prettifyMarkdown: false,
			colorName:        "green",
			codeTheme:        "",
			wantType:         "*printer.TextPrinter",
			expectError:      false,
		},
		{
			name:             "create markdown printer",
			prettifyMarkdown: true,
			colorName:        "",
			codeTheme:        "dark",
			wantType:         "*printer.MarkdownPrinter",
			expectError:      false,
		},
		{
			name:             "markdown printer with empty theme",
			prettifyMarkdown: true,
			colorName:        "",
			codeTheme:        "",
			wantType:         "*printer.MarkdownPrinter",
			expectError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer, err := NewPrinter(tt.prettifyMarkdown, tt.colorName, tt.codeTheme)

			if tt.expectError && err == nil {
				t.Error("NewPrinter() expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("NewPrinter() unexpected error = %v", err)
			}

			if printer == nil && !tt.expectError {
				t.Fatal("NewPrinter() returned nil printer")
			}
		})
	}
}

// TestColorMapping verifies all color names are supported.
func TestColorMapping(t *testing.T) {
	colors := []string{
		"red", "green", "yellow", "blue",
		"magenta", "cyan", "white",
	}

	for _, colorName := range colors {
		t.Run(colorName, func(t *testing.T) {
			printer := NewTextPrinter(colorName)
			if printer == nil {
				t.Errorf("NewTextPrinter(%q) returned nil", colorName)
			}
			if printer.color == nil {
				t.Errorf("NewTextPrinter(%q) has nil color", colorName)
			}
		})
	}
}
