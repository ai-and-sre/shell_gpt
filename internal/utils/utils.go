// Package utils provides helper functions for shell execution, editor launching, and system detection.
package utils

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
)

// ExecuteCommand runs a shell command with live output to stdout/stderr.
// It connects stdin, stdout, and stderr to the current process.
func ExecuteCommand(cmd string) error {
	c := exec.Command("sh", "-c", cmd)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// GetEditor returns the user's preferred editor from $EDITOR environment variable,
// or falls back to a commonly available editor (vim, vi, nano, emacs).
// Default is nano if no editor is found.
func GetEditor() string {
	editor := os.Getenv("EDITOR")
	if editor != "" {
		return editor
	}

	// Try to find common editors
	for _, e := range []string{"vim", "vi", "nano", "emacs"} {
		if _, err := exec.LookPath(e); err == nil {
			return e
		}
	}

	return "nano" // Default fallback
}

// EditPrompt opens the user's editor with initialText, allows editing,
// and returns the edited content. Creates a temporary file for editing.
func EditPrompt(initialText string) (string, error) {
	// Create temp file
	tmpFile, err := os.CreateTemp("", "sgpt-*.txt")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpFileName := tmpFile.Name()
	defer os.Remove(tmpFileName)

	// Write initial text
	if _, err := tmpFile.WriteString(initialText); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("failed to write to temp file: %w", err)
	}
	tmpFile.Close()

	// Open editor
	editor := GetEditor()
	cmd := exec.Command(editor, tmpFileName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to run editor: %w", err)
	}

	// Read edited content
	data, err := os.ReadFile(tmpFileName)
	if err != nil {
		return "", fmt.Errorf("failed to read edited file: %w", err)
	}

	return string(data), nil
}

// FormatDuration returns a human-readable duration string.
// Examples: "150ms", "2.5s", "1.5m", "2.3h"
func FormatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.1fm", d.Minutes())
	}
	return fmt.Sprintf("%.1fh", d.Hours())
}

// IsTerminal checks if the given file descriptor is a terminal.
// Works on Unix and Windows (including Cygwin).
func IsTerminal(fd uintptr) bool {
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// GetHomeDir returns the user's home directory.
func GetHomeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return home, nil
}

// ExpandPath expands ~ in paths to the user's home directory.
// Handles "~" and "~/..." patterns.
func ExpandPath(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}

	homeDir, err := GetHomeDir()
	if err != nil {
		return "", err
	}

	if path == "~" {
		return homeDir, nil
	}

	if strings.HasPrefix(path, "~/") {
		return filepath.Join(homeDir, path[2:]), nil
	}

	// Path like ~user/... is not supported, return as-is
	return path, nil
}

// FileExists checks if a file exists at the given path.
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DirExists checks if a directory exists at the given path.
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ReadStdin reads all data from stdin if it's not a terminal (piped input).
// Returns empty string if stdin is a terminal.
func ReadStdin() (string, error) {
	if IsTerminal(os.Stdin.Fd()) {
		return "", nil
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", fmt.Errorf("failed to read stdin: %w", err)
	}

	return string(data), nil
}
