// Package config manages configuration from files and environment variables.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration.
type Config struct {
	OpenAIAPIKey        string `mapstructure:"OPENAI_API_KEY"`
	APIBaseURL          string `mapstructure:"API_BASE_URL"`
	ChatCachePath       string `mapstructure:"CHAT_CACHE_PATH"`
	CachePath           string `mapstructure:"CACHE_PATH"`
	ChatCacheLength     int    `mapstructure:"CHAT_CACHE_LENGTH"`
	CacheLength         int    `mapstructure:"CACHE_LENGTH"`
	RequestTimeout      int    `mapstructure:"REQUEST_TIMEOUT"`
	DefaultModel        string `mapstructure:"DEFAULT_MODEL"`
	DefaultColor        string `mapstructure:"DEFAULT_COLOR"`
	RoleStoragePath     string `mapstructure:"ROLE_STORAGE_PATH"`
	DefaultExecuteShell bool   `mapstructure:"DEFAULT_EXECUTE_SHELL_CMD"`
	DisableStreaming    bool   `mapstructure:"DISABLE_STREAMING"`
	CodeTheme           string `mapstructure:"CODE_THEME"`
	FunctionsPath       string `mapstructure:"OPENAI_FUNCTIONS_PATH"`
	UseFunctions        bool   `mapstructure:"OPENAI_USE_FUNCTIONS"`
	ShowFunctionsOutput bool   `mapstructure:"SHOW_FUNCTIONS_OUTPUT"`
	PrettifyMarkdown    bool   `mapstructure:"PRETTIFY_MARKDOWN"`
	ShellInteraction    bool   `mapstructure:"SHELL_INTERACTION"`
	OSName              string `mapstructure:"OS_NAME"`
	ShellName           string `mapstructure:"SHELL_NAME"`
}

// getDefaultConfig returns a Config with default values.
func getDefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	configDir := filepath.Join(homeDir, ".config", "shell_gpt")

	return &Config{
		APIBaseURL:          "default",
		ChatCachePath:       filepath.Join(configDir, "chat_cache"),
		CachePath:           filepath.Join(configDir, "cache"),
		ChatCacheLength:     100,
		CacheLength:         100,
		RequestTimeout:      60,
		DefaultModel:        "gpt-4o",
		DefaultColor:        "cyan",
		RoleStoragePath:     filepath.Join(configDir, "roles"),
		DefaultExecuteShell: false,
		DisableStreaming:    false,
		CodeTheme:           "dracula",
		FunctionsPath:       filepath.Join(configDir, "functions"),
		UseFunctions:        true,
		ShowFunctionsOutput: false,
		PrettifyMarkdown:    true,
		ShellInteraction:    false,
		OSName:              "",
		ShellName:           "",
	}
}

// getConfigPath returns the path to the configuration file.
func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "shell_gpt")
	configPath := filepath.Join(configDir, ".sgptrc")

	return configPath, nil
}

// promptForAPIKey prompts the user to enter their OpenAI API key.
func promptForAPIKey() (string, error) {
	fmt.Print("Please enter your OpenAI API key: ")
	reader := bufio.NewReader(os.Stdin)
	apiKey, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read API key: %w", err)
	}
	return strings.TrimSpace(apiKey), nil
}

// LoadConfig loads configuration from file and environment variables.
// Environment variables take priority over config file values.
func LoadConfig() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Dir(configPath)

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Initialize viper
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("env") // Key=Value format
	v.AutomaticEnv()       // Read environment variables

	// Get default config
	defaults := getDefaultConfig()

	// Set defaults in viper using reflection
	val := reflect.ValueOf(defaults).Elem()
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("mapstructure")
		if tag != "" {
			v.SetDefault(tag, val.Field(i).Interface())
		}
	}

	// Try to read config file (don't error if it doesn't exist)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Unmarshal into Config struct
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// If API key is missing, prompt for it
	if cfg.OpenAIAPIKey == "" {
		apiKey, err := promptForAPIKey()
		if err != nil {
			return nil, err
		}
		cfg.OpenAIAPIKey = apiKey

		// Save the config with the new API key
		if err := cfg.Save(); err != nil {
			return nil, fmt.Errorf("failed to save API key: %w", err)
		}
	}

	return cfg, nil
}

// Save writes the configuration to the config file.
func (c *Config) Save() error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	configDir := filepath.Dir(configPath)

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Open file for writing
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	// Write config in Key=Value format using reflection
	val := reflect.ValueOf(c).Elem()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("mapstructure")
		if tag == "" {
			continue
		}

		value := val.Field(i).Interface()
		line := fmt.Sprintf("%s=%v\n", tag, value)
		if _, err := file.WriteString(line); err != nil {
			return fmt.Errorf("failed to write config: %w", err)
		}
	}

	return nil
}

// Get retrieves a configuration value by key.
// Environment variables take priority over config file values.
func (c *Config) Get(key string) (string, error) {
	// Check environment variable first
	if envVal := os.Getenv(key); envVal != "" {
		return envVal, nil
	}

	// Use reflection to find the field
	val := reflect.ValueOf(c).Elem()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("mapstructure")
		if tag == key {
			return fmt.Sprintf("%v", val.Field(i).Interface()), nil
		}
	}

	return "", fmt.Errorf("config key not found: %s", key)
}
