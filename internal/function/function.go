// Package function provides a plugin system for OpenAI function calling (Tools API).
package function

import (
	"fmt"
	"sort"

	"github.com/ther1d/shell_gpt/internal/client"
)

// Function represents a callable function that can be invoked by the LLM.
type Function interface {
	// Name returns the function name used in OpenAI API calls.
	Name() string

	// Description returns a human-readable description of what the function does.
	Description() string

	// Parameters returns the JSON Schema for function parameters.
	// The schema should follow OpenAI's function calling specification.
	Parameters() map[string]interface{}

	// Execute runs the function with the given arguments and returns the result.
	Execute(args map[string]interface{}) (string, error)
}

// Registry manages a collection of registered functions.
type Registry struct {
	functions map[string]Function
}

// NewRegistry creates a new empty function registry.
func NewRegistry() *Registry {
	return &Registry{
		functions: make(map[string]Function),
	}
}

// Register adds a function to the registry.
// Returns an error if the function name is empty.
func (r *Registry) Register(fn Function) error {
	if fn.Name() == "" {
		return fmt.Errorf("function name cannot be empty")
	}
	r.functions[fn.Name()] = fn
	return nil
}

// Get retrieves a function by name.
// Returns an error if the function is not found.
func (r *Registry) Get(name string) (Function, error) {
	fn, ok := r.functions[name]
	if !ok {
		return nil, fmt.Errorf("function %s not found", name)
	}
	return fn, nil
}

// GetSchemas converts all registered functions to OpenAI tool format.
// This is used to include functions in API requests.
func (r *Registry) GetSchemas() []client.Tool {
	tools := make([]client.Tool, 0, len(r.functions))

	for _, fn := range r.functions {
		tools = append(tools, client.Tool{
			Type: "function",
			Function: client.ToolFunction{
				Name:        fn.Name(),
				Description: fn.Description(),
				Parameters:  fn.Parameters(),
			},
		})
	}

	return tools
}

// List returns all registered function names in alphabetical order.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.functions))
	for name := range r.functions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Execute runs a function by name with the given arguments.
// Returns the function result or an error if the function is not found or execution fails.
func (r *Registry) Execute(name string, args map[string]interface{}) (string, error) {
	fn, err := r.Get(name)
	if err != nil {
		return "", err
	}

	return fn.Execute(args)
}

// LoadFromPath loads function plugins from a directory.
// This is a placeholder for future extensibility (e.g., Go plugins or external scripts).
// Currently returns nil (no-op).
func (r *Registry) LoadFromPath(path string) error {
	// Placeholder for future plugin loading mechanism
	// In Python version, this loads custom functions from ~/.config/shell_gpt/functions
	// Can be implemented later with Go plugins or just left as extensibility point
	return nil
}

// DefaultRegistry is the global registry pre-populated with built-in functions.
var DefaultRegistry = NewRegistry()

func init() {
	// Register default functions
	DefaultRegistry.Register(&ExecuteShell{})
}
