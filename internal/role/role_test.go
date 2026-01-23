package role

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateDefaults(t *testing.T) {
	tmpDir := t.TempDir()

	if err := CreateDefaults(tmpDir); err != nil {
		t.Fatalf("CreateDefaults failed: %v", err)
	}

	expectedRoles := []string{RoleDefault, RoleShell, RoleDescribeShell, RoleCode}
	for _, name := range expectedRoles {
		filePath := filepath.Join(tmpDir, name+".json")
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Errorf("Expected role file %s does not exist", filePath)
		}
	}
}

func TestSaveAndGet(t *testing.T) {
	tmpDir := t.TempDir()

	role := &Role{
		Name: "TestRole",
		Role: "This is a test role",
		Variables: map[string]string{
			"key": "value",
		},
	}

	if err := role.Save(tmpDir); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loadedRole, err := Get("TestRole", tmpDir)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if loadedRole.Name != role.Name {
		t.Errorf("Expected name %s, got %s", role.Name, loadedRole.Name)
	}

	if loadedRole.Role != role.Role {
		t.Errorf("Expected role %s, got %s", role.Role, loadedRole.Role)
	}

	if loadedRole.Variables["key"] != "value" {
		t.Errorf("Expected variable value 'value', got %s", loadedRole.Variables["key"])
	}
}

func TestApplyVariables(t *testing.T) {
	role := &Role{
		Name: "TestRole",
		Role: "Shell: {{.shell}}, OS: {{.os}}",
	}

	vars := map[string]string{
		"shell": "bash",
		"os":    "Linux",
	}

	if err := role.ApplyVariables(vars); err != nil {
		t.Fatalf("ApplyVariables failed: %v", err)
	}

	expected := "Shell: bash, OS: Linux"
	if role.Role != expected {
		t.Errorf("Expected role %s, got %s", expected, role.Role)
	}
}

func TestList(t *testing.T) {
	tmpDir := t.TempDir()

	if err := CreateDefaults(tmpDir); err != nil {
		t.Fatalf("CreateDefaults failed: %v", err)
	}

	roles, err := List(tmpDir)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(roles) != 4 {
		t.Errorf("Expected 4 roles, got %d", len(roles))
	}

	expectedRoles := map[string]bool{
		RoleDefault:       true,
		RoleShell:         true,
		RoleDescribeShell: true,
		RoleCode:          true,
	}

	for _, name := range roles {
		if !expectedRoles[name] {
			t.Errorf("Unexpected role name: %s", name)
		}
	}
}

func TestGetShellName(t *testing.T) {
	shell := getShellName()
	if shell == "" {
		t.Error("getShellName returned empty string")
	}
}

func TestGetOSName(t *testing.T) {
	osName := getOSName()
	if osName == "" {
		t.Error("getOSName returned empty string")
	}
}

func TestGetDefaultVariables(t *testing.T) {
	vars := GetDefaultVariables()

	if vars["shell"] == "" {
		t.Error("Default variables missing shell")
	}

	if vars["os"] == "" {
		t.Error("Default variables missing os")
	}
}

func TestDefaultRoleTemplates(t *testing.T) {
	tmpDir := t.TempDir()

	if err := CreateDefaults(tmpDir); err != nil {
		t.Fatalf("CreateDefaults failed: %v", err)
	}

	defaultRole, err := Get(RoleDefault, tmpDir)
	if err != nil {
		t.Fatalf("Failed to get default role: %v", err)
	}

	vars := GetDefaultVariables()
	if err := defaultRole.ApplyVariables(vars); err != nil {
		t.Fatalf("Failed to apply variables: %v", err)
	}

	if defaultRole.Role == "" {
		t.Error("Default role template is empty after variable substitution")
	}
}
