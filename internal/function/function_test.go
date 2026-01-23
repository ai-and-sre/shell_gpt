package function

import (
	"testing"
)

func TestRegister(t *testing.T) {
	r := NewRegistry()
	fn := &ExecuteShell{}

	err := r.Register(fn)
	if err != nil {
		t.Fatalf("failed to register function: %v", err)
	}

	if len(r.functions) != 1 {
		t.Errorf("expected 1 function, got %d", len(r.functions))
	}
}

func TestRegisterEmptyName(t *testing.T) {
	r := NewRegistry()
	// Create a mock function with empty name
	mockFn := &mockFunction{name: ""}

	err := r.Register(mockFn)
	if err == nil {
		t.Error("expected error for empty function name, got nil")
	}
}

func TestGet(t *testing.T) {
	r := NewRegistry()
	fn := &ExecuteShell{}
	r.Register(fn)

	retrieved, err := r.Get("execute_shell_command")
	if err != nil {
		t.Fatalf("failed to get function: %v", err)
	}

	if retrieved.Name() != fn.Name() {
		t.Errorf("expected name %s, got %s", fn.Name(), retrieved.Name())
	}
}

func TestGetNotFound(t *testing.T) {
	r := NewRegistry()

	_, err := r.Get("nonexistent_function")
	if err == nil {
		t.Error("expected error for nonexistent function, got nil")
	}
}

func TestGetSchemas(t *testing.T) {
	r := NewRegistry()
	r.Register(&ExecuteShell{})

	schemas := r.GetSchemas()
	if len(schemas) != 1 {
		t.Errorf("expected 1 schema, got %d", len(schemas))
	}

	if schemas[0].Type != "function" {
		t.Errorf("expected type 'function', got %s", schemas[0].Type)
	}

	if schemas[0].Function.Name != "execute_shell_command" {
		t.Errorf("expected name 'execute_shell_command', got %s", schemas[0].Function.Name)
	}

	if schemas[0].Function.Description == "" {
		t.Error("expected non-empty description")
	}

	if schemas[0].Function.Parameters == nil {
		t.Error("expected non-nil parameters")
	}
}

func TestList(t *testing.T) {
	r := NewRegistry()
	r.Register(&ExecuteShell{})
	r.Register(&mockFunction{name: "another_function"})

	names := r.List()
	if len(names) != 2 {
		t.Errorf("expected 2 functions, got %d", len(names))
	}

	// Verify alphabetical order
	if names[0] != "another_function" {
		t.Errorf("expected first name to be 'another_function', got %s", names[0])
	}
	if names[1] != "execute_shell_command" {
		t.Errorf("expected second name to be 'execute_shell_command', got %s", names[1])
	}
}

func TestExecute(t *testing.T) {
	r := NewRegistry()
	r.Register(&ExecuteShell{})

	args := map[string]interface{}{
		"shell_command": "echo hello",
	}

	result, err := r.Execute("execute_shell_command", args)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if result != "hello\n" {
		t.Errorf("expected 'hello\\n', got %q", result)
	}
}

func TestExecuteFunctionNotFound(t *testing.T) {
	r := NewRegistry()

	_, err := r.Execute("nonexistent", map[string]interface{}{})
	if err == nil {
		t.Error("expected error for nonexistent function, got nil")
	}
}

func TestExecuteShell(t *testing.T) {
	fn := &ExecuteShell{}

	// Test successful execution
	args := map[string]interface{}{
		"shell_command": "echo hello",
	}

	output, err := fn.Execute(args)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if output != "hello\n" {
		t.Errorf("expected 'hello\\n', got %q", output)
	}
}

func TestExecuteShellError(t *testing.T) {
	fn := &ExecuteShell{}

	// Test command that fails
	args := map[string]interface{}{
		"shell_command": "exit 1",
	}

	_, err := fn.Execute(args)
	if err == nil {
		t.Error("expected error for failing command, got nil")
	}
}

func TestExecuteShellInvalidArgs(t *testing.T) {
	fn := &ExecuteShell{}

	// Test with invalid argument type
	args := map[string]interface{}{
		"shell_command": 123,
	}

	_, err := fn.Execute(args)
	if err == nil {
		t.Error("expected error for invalid argument type, got nil")
	}
}

func TestExecuteShellMissingArg(t *testing.T) {
	fn := &ExecuteShell{}

	// Test with missing argument
	args := map[string]interface{}{}

	_, err := fn.Execute(args)
	if err == nil {
		t.Error("expected error for missing argument, got nil")
	}
}

func TestDefaultRegistry(t *testing.T) {
	// Verify default registry has execute_shell registered
	fns := DefaultRegistry.List()
	if len(fns) == 0 {
		t.Error("expected default registry to have functions")
	}

	found := false
	for _, name := range fns {
		if name == "execute_shell_command" {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected execute_shell_command in default registry")
	}
}

func TestExecuteShellName(t *testing.T) {
	fn := &ExecuteShell{}
	if fn.Name() != "execute_shell_command" {
		t.Errorf("expected name 'execute_shell_command', got %s", fn.Name())
	}
}

func TestExecuteShellDescription(t *testing.T) {
	fn := &ExecuteShell{}
	desc := fn.Description()
	if desc == "" {
		t.Error("expected non-empty description")
	}
}

func TestExecuteShellParameters(t *testing.T) {
	fn := &ExecuteShell{}
	params := fn.Parameters()

	if params == nil {
		t.Fatal("expected non-nil parameters")
	}

	// Verify schema structure
	paramType, ok := params["type"].(string)
	if !ok || paramType != "object" {
		t.Error("expected type to be 'object'")
	}

	properties, ok := params["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("expected properties to be a map")
	}

	shellCmd, ok := properties["shell_command"].(map[string]interface{})
	if !ok {
		t.Fatal("expected shell_command property to exist")
	}

	cmdType, ok := shellCmd["type"].(string)
	if !ok || cmdType != "string" {
		t.Error("expected shell_command type to be 'string'")
	}

	required, ok := params["required"].([]string)
	if !ok {
		t.Fatal("expected required to be a string slice")
	}

	if len(required) != 1 || required[0] != "shell_command" {
		t.Error("expected shell_command to be required")
	}
}

func TestLoadFromPath(t *testing.T) {
	r := NewRegistry()
	err := r.LoadFromPath("/some/path")
	if err != nil {
		t.Errorf("LoadFromPath should not return error (placeholder implementation), got: %v", err)
	}
}

// mockFunction is a test helper for testing registry functionality
type mockFunction struct {
	name string
}

func (m *mockFunction) Name() string {
	return m.name
}

func (m *mockFunction) Description() string {
	return "Mock function for testing"
}

func (m *mockFunction) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": map[string]interface{}{},
	}
}

func (m *mockFunction) Execute(args map[string]interface{}) (string, error) {
	return "mock result", nil
}
