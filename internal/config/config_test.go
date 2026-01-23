package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetDefaultConfig(t *testing.T) {
	cfg := getDefaultConfig()

	if cfg.DefaultModel != "gpt-4o" {
		t.Errorf("expected default model 'gpt-4o', got '%s'", cfg.DefaultModel)
	}

	if cfg.RequestTimeout != 60 {
		t.Errorf("expected timeout 60, got %d", cfg.RequestTimeout)
	}

	if cfg.UseFunctions != true {
		t.Errorf("expected UseFunctions true, got false")
	}
}

func TestGetConfigPath(t *testing.T) {
	path, err := getConfigPath()
	if err != nil {
		t.Fatalf("failed to get config path: %v", err)
	}

	homeDir, _ := os.UserHomeDir()
	expected := filepath.Join(homeDir, ".config", "shell_gpt", ".sgptrc")

	if path != expected {
		t.Errorf("expected path '%s', got '%s'", expected, path)
	}
}

func TestConfigGet(t *testing.T) {
	cfg := getDefaultConfig()

	// Test getting a value from config
	val, err := cfg.Get("DEFAULT_MODEL")
	if err != nil {
		t.Fatalf("failed to get DEFAULT_MODEL: %v", err)
	}

	if val != "gpt-4o" {
		t.Errorf("expected 'gpt-4o', got '%s'", val)
	}

	// Test environment variable priority
	os.Setenv("DEFAULT_MODEL", "gpt-3.5-turbo")
	defer os.Unsetenv("DEFAULT_MODEL")

	val, err = cfg.Get("DEFAULT_MODEL")
	if err != nil {
		t.Fatalf("failed to get DEFAULT_MODEL from env: %v", err)
	}

	if val != "gpt-3.5-turbo" {
		t.Errorf("expected 'gpt-3.5-turbo' from env, got '%s'", val)
	}
}

func TestConfigSave(t *testing.T) {
	// Skip this test for now - would require refactoring to make getConfigPath mockable
	t.Skip("Skipping save test - requires refactoring for testability")
}
