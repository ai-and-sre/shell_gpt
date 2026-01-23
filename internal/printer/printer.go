// Package printer provides terminal output formatting with markdown rendering support.
package printer

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/fatih/color"
)

// Printer is the interface for formatting and displaying text output.
type Printer interface {
	// Print formats and displays text from the channel.
	// If stream is true, text is printed as chunks arrive.
	// Returns the complete text and any error encountered.
	Print(text <-chan string, stream bool) (string, error)
}

// TextPrinter prints colored plain text to the terminal.
type TextPrinter struct {
	color *color.Color
}

// NewTextPrinter creates a TextPrinter with the specified color.
// Supported colors: red, green, yellow, blue, magenta, cyan, white.
// Defaults to cyan if colorName is not recognized.
func NewTextPrinter(colorName string) *TextPrinter {
	c := getColor(colorName)
	return &TextPrinter{color: c}
}

// Print outputs text with color. If stream is true, chunks are printed
// immediately as they arrive. Otherwise, text is accumulated and printed once.
func (p *TextPrinter) Print(text <-chan string, stream bool) (string, error) {
	var result strings.Builder

	for chunk := range text {
		if stream {
			// Print immediately with color
			p.color.Print(chunk)
		}
		result.WriteString(chunk)
	}

	if !stream {
		// Print all at once
		p.color.Print(result.String())
	}

	return result.String(), nil
}

// getColor maps color names to color.Color instances.
func getColor(colorName string) *color.Color {
	switch strings.ToLower(colorName) {
	case "red":
		return color.New(color.FgRed)
	case "green":
		return color.New(color.FgGreen)
	case "yellow":
		return color.New(color.FgYellow)
	case "blue":
		return color.New(color.FgBlue)
	case "magenta":
		return color.New(color.FgMagenta)
	case "cyan":
		return color.New(color.FgCyan)
	case "white":
		return color.New(color.FgWhite)
	default:
		return color.New(color.FgCyan) // Default to cyan
	}
}

// MarkdownPrinter renders markdown text using glamour.
type MarkdownPrinter struct {
	renderer *glamour.TermRenderer
}

// NewMarkdownPrinter creates a MarkdownPrinter with the specified theme.
// Supported themes: dark, light, dracula, monokai, notty, etc.
// Defaults to "dark" if theme is empty or not recognized.
func NewMarkdownPrinter(theme string) (*MarkdownPrinter, error) {
	// Default to dark theme if empty
	if theme == "" {
		theme = "dark"
	}

	// Create glamour renderer with specified theme
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(theme),
		glamour.WithWordWrap(80),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create markdown renderer: %w", err)
	}

	return &MarkdownPrinter{renderer: r}, nil
}

// Print renders and displays markdown text. When streaming, plain text chunks
// are printed as they arrive, with markdown rendering applied at the end.
// When not streaming, text is accumulated and rendered before printing.
func (p *MarkdownPrinter) Print(text <-chan string, stream bool) (string, error) {
	var result strings.Builder

	// Accumulate text chunks
	for chunk := range text {
		if stream {
			// For markdown, print plain text chunks during streaming
			// (markdown rendering requires complete text)
			fmt.Print(chunk)
		}
		result.WriteString(chunk)
	}

	markdown := result.String()

	if !stream {
		// Render markdown only when not streaming to avoid double printing
		rendered, err := p.renderer.Render(markdown)
		if err != nil {
			// Fall back to plain text if rendering fails
			fmt.Print(markdown)
			return markdown, nil
		}
		fmt.Print(rendered)
	} else {
		// For streaming, we already printed plain text, add newline
		fmt.Println()
	}

	return markdown, nil
}

// NewPrinter creates the appropriate printer based on the prettifyMarkdown flag.
// If prettifyMarkdown is true, returns a MarkdownPrinter with the specified codeTheme.
// Otherwise, returns a TextPrinter with the specified colorName.
func NewPrinter(prettifyMarkdown bool, colorName string, codeTheme string) (Printer, error) {
	if prettifyMarkdown {
		return NewMarkdownPrinter(codeTheme)
	}
	return NewTextPrinter(colorName), nil
}
