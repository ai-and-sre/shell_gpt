package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/ther1d/shell_gpt/internal/cache"
	"github.com/ther1d/shell_gpt/internal/client"
	"github.com/ther1d/shell_gpt/internal/config"
	"github.com/ther1d/shell_gpt/internal/function"
	"github.com/ther1d/shell_gpt/internal/handler"
	"github.com/ther1d/shell_gpt/internal/printer"
	"github.com/ther1d/shell_gpt/internal/role"
	"github.com/ther1d/shell_gpt/internal/utils"
)

var rootCmd = &cobra.Command{
	Use:   "sgpt [prompt]",
	Short: "A command-line productivity tool powered by AI large language models",
	Long: `ShellGPT is a CLI tool that helps with:
- General Q&A (default mode)
- Shell command generation (--shell)
- Code generation (--code)
- Multi-turn conversations (--chat)
- Interactive REPL sessions (--repl)`,
	RunE: run,
	Args: cobra.ArbitraryArgs,
}

func init() {
	// Model parameters
	rootCmd.Flags().StringP("model", "m", "", "Large language model to use")
	rootCmd.Flags().Float32P("temperature", "t", 0.0, "Randomness of generated output (0.0-2.0)")
	rootCmd.Flags().Float32P("top-p", "p", 1.0, "Limits highest probable tokens (0.0-1.0)")

	// Mode flags
	rootCmd.Flags().BoolP("shell", "s", false, "Generate shell commands")
	rootCmd.Flags().BoolP("code", "c", false, "Generate code")
	rootCmd.Flags().Bool("describe-shell", false, "Describe shell commands")

	// Conversation flags
	rootCmd.Flags().String("chat", "", "Chat session ID")
	rootCmd.Flags().String("repl", "", "REPL session ID")

	// Role flags
	rootCmd.Flags().String("role", "", "System role name")
	rootCmd.Flags().Bool("list-roles", false, "List available roles")
	rootCmd.Flags().Bool("show-role", false, "Show role content")
	rootCmd.Flags().Bool("create-role", false, "Create new role")

	// Chat management
	rootCmd.Flags().Bool("list-chats", false, "List all chat sessions")
	rootCmd.Flags().String("show-chat", "", "Show chat history")

	// Feature flags
	rootCmd.Flags().Bool("cache", true, "Enable caching")
	rootCmd.Flags().Bool("functions", true, "Enable function calling")
	rootCmd.Flags().Bool("md", true, "Enable markdown formatting")
	rootCmd.Flags().Bool("stream", true, "Enable streaming")

	// Editor
	rootCmd.Flags().Bool("editor", false, "Open editor for prompt")

	// Shell integration
	rootCmd.Flags().Bool("install-integration", false, "Install shell integration")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Handle special commands
	if listRoles, _ := cmd.Flags().GetBool("list-roles"); listRoles {
		return listRolesCommand(cfg)
	}

	if listChats, _ := cmd.Flags().GetBool("list-chats"); listChats {
		return listChatsCommand(cfg)
	}

	if showChat, _ := cmd.Flags().GetString("show-chat"); showChat != "" {
		return showChatCommand(cfg, showChat)
	}

	if installIntegration, _ := cmd.Flags().GetBool("install-integration"); installIntegration {
		return installShellIntegration()
	}

	// Build prompt from args and stdin
	prompt, err := buildPrompt(cmd, args)
	if err != nil {
		return err
	}

	if prompt == "" {
		return fmt.Errorf("no prompt provided")
	}

	// Handle editor mode
	if editor, _ := cmd.Flags().GetBool("editor"); editor {
		prompt, err = utils.EditPrompt(prompt)
		if err != nil {
			return fmt.Errorf("editor failed: %w", err)
		}
	}

	// Determine role
	roleObj, err := determineRole(cmd, cfg)
	if err != nil {
		return err
	}

	// Create components
	clientObj := client.New(cfg)
	cacheObj := cache.New(cfg.CacheLength, cfg.CachePath)
	printerObj, err := createPrinter(cmd, cfg)
	if err != nil {
		return err
	}
	registry := function.DefaultRegistry

	// Build request
	req := buildRequest(cmd, cfg, prompt)

	// Create base handler
	baseHandler := handler.NewBaseHandler(cfg, clientObj, cacheObj, roleObj, printerObj, registry)

	// Apply role variables
	if err := baseHandler.ApplyRoleVariables(); err != nil {
		return fmt.Errorf("failed to apply role variables: %w", err)
	}

	// Route to appropriate handler
	ctx := context.Background()

	// REPL mode
	if replID, _ := cmd.Flags().GetString("repl"); replID != "" {
		chatHandler, err := handler.NewChatHandler(baseHandler, replID, cfg.ChatCachePath)
		if err != nil {
			return err
		}

		replHandler, err := handler.NewReplHandler(chatHandler)
		if err != nil {
			return err
		}

		return replHandler.Run(ctx, req)
	}

	// Chat mode
	if chatID, _ := cmd.Flags().GetString("chat"); chatID != "" {
		chatHandler, err := handler.NewChatHandler(baseHandler, chatID, cfg.ChatCachePath)
		if err != nil {
			return err
		}

		_, err = chatHandler.Handle(ctx, req)
		return err
	}

	// Default mode
	defaultHandler := handler.NewDefaultHandler(baseHandler)
	_, err = defaultHandler.Handle(ctx, req)
	return err
}

func buildPrompt(cmd *cobra.Command, args []string) (string, error) {
	// Get prompt from args
	prompt := strings.Join(args, " ")

	// Check for stdin
	stdin, err := utils.ReadStdin()
	if err != nil {
		return "", fmt.Errorf("failed to read stdin: %w", err)
	}

	// Combine stdin and args
	if stdin != "" {
		if prompt != "" {
			prompt = stdin + "\n\n" + prompt
		} else {
			prompt = stdin
		}
	}

	return strings.TrimSpace(prompt), nil
}

func determineRole(cmd *cobra.Command, cfg *config.Config) (*role.Role, error) {
	roleName, _ := cfg.Get("DEFAULT_ROLE")
	if roleName == "" {
		roleName = role.RoleDefault
	}

	// Check flags
	if roleFlag, _ := cmd.Flags().GetString("role"); roleFlag != "" {
		roleName = roleFlag
	}

	if shell, _ := cmd.Flags().GetBool("shell"); shell {
		roleName = role.RoleShell
	}

	if code, _ := cmd.Flags().GetBool("code"); code {
		roleName = role.RoleCode
	}

	if describeShell, _ := cmd.Flags().GetBool("describe-shell"); describeShell {
		roleName = role.RoleDescribeShell
	}

	// Load role
	r, err := role.Get(roleName, cfg.RoleStoragePath)
	if err != nil {
		// Role doesn't exist, create defaults
		if err := role.CreateDefaults(cfg.RoleStoragePath); err != nil {
			return nil, fmt.Errorf("failed to create default roles: %w", err)
		}

		// Try again
		r, err = role.Get(roleName, cfg.RoleStoragePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load role: %w", err)
		}
	}

	return r, nil
}

func createPrinter(cmd *cobra.Command, cfg *config.Config) (printer.Printer, error) {
	prettifyMd, _ := cmd.Flags().GetBool("md")
	prettifyMd = prettifyMd && cfg.PrettifyMarkdown

	return printer.NewPrinter(prettifyMd, cfg.DefaultColor, cfg.CodeTheme)
}

func buildRequest(cmd *cobra.Command, cfg *config.Config, prompt string) handler.Request {
	model, _ := cmd.Flags().GetString("model")
	if model == "" {
		model = cfg.DefaultModel
	}

	temperature, _ := cmd.Flags().GetFloat32("temperature")
	topP, _ := cmd.Flags().GetFloat32("top-p")
	if topP == 0 {
		topP = 1.0
	}

	caching, _ := cmd.Flags().GetBool("cache")
	functions, _ := cmd.Flags().GetBool("functions")
	functions = functions && cfg.UseFunctions

	// Update config streaming setting
	stream, _ := cmd.Flags().GetBool("stream")
	cfg.DisableStreaming = !stream

	return handler.Request{
		Prompt:      prompt,
		Model:       model,
		Temperature: temperature,
		TopP:        topP,
		Caching:     caching,
		Functions:   functions,
	}
}

func listRolesCommand(cfg *config.Config) error {
	roles, err := role.List(cfg.RoleStoragePath)
	if err != nil {
		return fmt.Errorf("failed to list roles: %w", err)
	}

	fmt.Println("Available roles:")
	for _, r := range roles {
		fmt.Printf("  - %s\n", r)
	}

	return nil
}

func listChatsCommand(cfg *config.Config) error {
	entries, err := os.ReadDir(cfg.ChatCachePath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No chat sessions found.")
			return nil
		}
		return fmt.Errorf("failed to list chats: %w", err)
	}

	fmt.Println("Chat sessions:")
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			chatID := strings.TrimSuffix(entry.Name(), ".json")
			fmt.Printf("  - %s\n", chatID)
		}
	}

	return nil
}

func showChatCommand(cfg *config.Config, chatID string) error {
	filePath := filepath.Join(cfg.ChatCachePath, chatID+".json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read chat: %w", err)
	}

	fmt.Printf("Chat session: %s\n", chatID)
	fmt.Println(string(data))

	return nil
}

func installShellIntegration() error {
	fmt.Println("Shell integration installation not yet implemented.")
	fmt.Println("See https://github.com/ther1d/shell_gpt for instructions.")
	return nil
}
