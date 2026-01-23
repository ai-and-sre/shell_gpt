package function

import (
	"fmt"
	"os/exec"
)

// ExecuteShell implements the Function interface for executing shell commands.
type ExecuteShell struct{}

// Name returns the function name for API registration.
func (f *ExecuteShell) Name() string {
	return "execute_shell_command"
}

// Description returns the function description for the LLM.
func (f *ExecuteShell) Description() string {
	return "Executes a shell command and returns the output (result). " +
		"Use this when you need to execute a system command or script."
}

// Parameters returns the JSON Schema for function parameters.
func (f *ExecuteShell) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"shell_command": map[string]interface{}{
				"type":        "string",
				"description": "Shell command to execute.",
				"examples":    []string{"ls -la", "whoami", "git status"},
			},
		},
		"required": []string{"shell_command"},
	}
}

// Execute runs the shell command and returns its output.
// Returns an error if the command argument is invalid or execution fails.
func (f *ExecuteShell) Execute(args map[string]interface{}) (string, error) {
	cmd, ok := args["shell_command"].(string)
	if !ok {
		return "", fmt.Errorf("shell_command must be a string")
	}

	out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("command failed: %w", err)
	}

	return string(out), nil
}
