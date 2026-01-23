// Package role manages AI system roles with JSON persistence and template substitution.
package role

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"text/template"
)

// Role represents an AI system role with a name, prompt, and optional variables.
type Role struct {
	Name      string            `json:"name"`
	Role      string            `json:"role"`
	Variables map[string]string `json:"variables,omitempty"`
}

// Default role names
const (
	RoleDefault       = "ShellGPT"
	RoleShell         = "Shell Command Generator"
	RoleDescribeShell = "Shell Command Descriptor"
	RoleCode          = "Code Generator"
)

// Default role templates
var (
	shellRoleTemplate = "Provide only {{.shell}} commands for {{.os}} without any description.\n" +
		"If there is a lack of details, provide most logical solution.\n" +
		"Ensure the output is a valid shell command.\n" +
		"If multiple steps required try to combine them together using &&.\n" +
		"Provide only plain text without Markdown formatting.\n" +
		"Do not provide markdown formatting such as ```."

	describeShellRoleTemplate = "Provide a terse, single sentence description of the given shell command.\n" +
		"Describe each argument and option of the command.\n" +
		"Provide short responses in about 80 words.\n" +
		"APPLY MARKDOWN formatting when possible."

	codeRoleTemplate = "Provide only code as output without any description.\n" +
		"Provide only code in plain text format without Markdown formatting.\n" +
		"Do not include symbols such as ``` or ```python.\n" +
		"If there is a lack of details, provide most logical solution.\n" +
		"You are not allowed to ask for more details.\n" +
		"For example if the prompt is \"Hello world Python\", you should return \"print('Hello world')\"."

	defaultRoleTemplate = "You are programming and system administration assistant.\n" +
		"You are managing {{.os}} operating system with {{.shell}} shell.\n" +
		"Provide short responses in about 100 words, unless you are specifically asked for more details.\n" +
		"If you need to store any data, assume it will be stored in the conversation.\n" +
		"APPLY MARKDOWN formatting when possible."
)

// CreateDefaults creates the 4 default roles as JSON files in the storage path.
func CreateDefaults(storagePath string) error {
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	roles := []Role{
		{Name: RoleDefault, Role: defaultRoleTemplate},
		{Name: RoleShell, Role: shellRoleTemplate},
		{Name: RoleDescribeShell, Role: describeShellRoleTemplate},
		{Name: RoleCode, Role: codeRoleTemplate},
	}

	for _, role := range roles {
		if err := role.Save(storagePath); err != nil {
			return fmt.Errorf("failed to save role %s: %w", role.Name, err)
		}
	}

	return nil
}

// Get loads a role from a JSON file by name.
func Get(name string, storagePath string) (*Role, error) {
	filePath := filepath.Join(storagePath, name+".json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read role file: %w", err)
	}

	var role Role
	if err := json.Unmarshal(data, &role); err != nil {
		return nil, fmt.Errorf("failed to unmarshal role: %w", err)
	}

	return &role, nil
}

// Save writes the role to a JSON file in the storage path.
func (r *Role) Save(storagePath string) error {
	filePath := filepath.Join(storagePath, r.Name+".json")
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal role: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write role file: %w", err)
	}

	return nil
}

// ApplyVariables performs template substitution on the role text using the provided variables.
func (r *Role) ApplyVariables(vars map[string]string) error {
	tmpl, err := template.New("role").Parse(r.Role)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vars); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	r.Role = buf.String()
	return nil
}

// List returns a list of all role names in the storage path.
func List(storagePath string) ([]string, error) {
	entries, err := os.ReadDir(storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read storage directory: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".json") {
			names = append(names, strings.TrimSuffix(name, ".json"))
		}
	}

	return names, nil
}

// getShellName detects the user's shell from the SHELL environment variable.
func getShellName() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		return "sh"
	}
	return filepath.Base(shell)
}

// getOSName detects the OS with version information when available.
func getOSName() string {
	osName := runtime.GOOS

	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("sw_vers", "-productVersion").Output()
		if err == nil {
			return "macOS " + strings.TrimSpace(string(out))
		}
		return "macOS"
	case "linux":
		data, err := os.ReadFile("/etc/os-release")
		if err == nil {
			lines := strings.Split(string(data), "\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "PRETTY_NAME=") {
					name := strings.TrimPrefix(line, "PRETTY_NAME=")
					name = strings.Trim(name, "\"")
					return name
				}
			}
		}
		return "Linux"
	default:
		return osName
	}
}

// GetDefaultVariables returns the default template variables for shell and OS.
func GetDefaultVariables() map[string]string {
	return map[string]string{
		"shell": getShellName(),
		"os":    getOSName(),
	}
}
