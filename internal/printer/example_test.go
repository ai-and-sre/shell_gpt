package printer_test

import (
	"fmt"

	"github.com/ther1d/shell_gpt/internal/printer"
)

// ExampleTextPrinter demonstrates using TextPrinter for colored output.
func ExampleTextPrinter() {
	// Create a cyan text printer
	textPrinter := printer.NewTextPrinter("cyan")

	// Create a channel and send text
	ch := make(chan string, 3)
	ch <- "Hello "
	ch <- "from "
	ch <- "ShellGPT!"
	close(ch)

	// Print with streaming enabled
	result, _ := textPrinter.Print(ch, true)
	fmt.Printf("\nReturned: %s\n", result)
}

// ExampleMarkdownPrinter demonstrates using MarkdownPrinter for formatted output.
func ExampleMarkdownPrinter() {
	// Create a markdown printer with dark theme
	mdPrinter, _ := printer.NewMarkdownPrinter("dark")

	// Create markdown content
	ch := make(chan string, 5)
	ch <- "# ShellGPT\n\n"
	ch <- "A **command-line** tool powered by AI.\n\n"
	ch <- "## Features\n\n"
	ch <- "- Shell command generation\n"
	ch <- "- Code generation\n"
	close(ch)

	// Print without streaming (renders markdown)
	result, _ := mdPrinter.Print(ch, false)
	fmt.Printf("\nOriginal markdown length: %d bytes\n", len(result))
}

// ExampleNewPrinter demonstrates the factory function.
func ExampleNewPrinter() {
	// Create a text printer
	textPrinter, _ := printer.NewPrinter(false, "green", "")
	ch1 := make(chan string, 1)
	ch1 <- "Success!"
	close(ch1)
	textPrinter.Print(ch1, false)

	// Create a markdown printer
	mdPrinter, _ := printer.NewPrinter(true, "", "dark")
	ch2 := make(chan string, 1)
	ch2 <- "**Bold** text\n"
	close(ch2)
	mdPrinter.Print(ch2, false)
}
