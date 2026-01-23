# ShellGPT (Go Port)

A command-line productivity tool powered by AI large language models (LLM).

This is a Go port of the original Python ShellGPT project, providing:
- **Single binary distribution** (no Python runtime required)
- **Faster startup times** (~100ms vs 200-300ms)
- **Lower memory footprint** (~10-20MB vs 50-100MB)
- **Native cross-platform support** (Linux, macOS, Windows)

## Features

- **Default Mode**: General Q&A assistant
- **Shell Mode** (`--shell`): Generate shell commands
- **Code Mode** (`--code`): Generate code snippets
- **Describe Mode** (`--describe-shell`): Explain shell commands
- **Chat Mode** (`--chat`): Multi-turn conversations with persistence
- **REPL Mode** (`--repl`): Interactive sessions
- **Function Calling**: Execute commands and use external tools
- **Role System**: Customizable AI behavior with templates
- **Request Caching**: MD5-based caching for faster responses
- **Markdown Formatting**: Beautiful terminal output

## Installation

### From Source

```bash
# Install directly
go install github.com/ther1d/shell_gpt/cmd/sgpt@latest

# Or clone and build
git clone https://github.com/ther1d/shell_gpt.git
cd shell_gpt
make build
./bin/sgpt --help
```

### Binary Releases

Download pre-built binaries from the [releases page](https://github.com/ther1d/shell_gpt/releases).

## Configuration

### API Key Setup

Set your OpenAI API key (required):

```bash
export OPENAI_API_KEY="sk-..."
```

Or add it to your shell profile (`~/.bashrc`, `~/.zshrc`):

```bash
echo 'export OPENAI_API_KEY="sk-..."' >> ~/.zshrc
```

### Configuration File

ShellGPT uses `~/.config/shell_gpt/.sgptrc` for configuration:

```ini
DEFAULT_MODEL=gpt-4o
REQUEST_TIMEOUT=60
CACHE_LENGTH=100
DEFAULT_COLOR=cyan
PRETTIFY_MARKDOWN=true
```

All config values can be overridden via environment variables.

## Usage

### Basic Examples

```bash
# General question
sgpt "what is the capital of France?"

# Generate shell command
sgpt -s "find all json files in current directory"

# Generate code
sgpt -c "fibonacci function in python"

# Explain a command
sgpt --describe-shell "ls -la | grep json"

# Pipe stdin
git diff | sgpt "summarize these changes"
echo "data.csv" | sgpt -s "convert to json"
```

### Chat Sessions

```bash
# Start a chat
sgpt --chat work "Hello, I'm working on a Go project"

# Continue the conversation
sgpt --chat work "Can you help me debug this?"

# List all chats
sgpt --list-chats

# Show chat history
sgpt --show-chat work
```

### REPL Mode

```bash
# Start interactive session
sgpt --repl debug

# Inside REPL:
> what is 2+2?
> /history         # Show conversation
> /clear          # Clear history
> /help           # Show commands
> """             # Multi-line input
... code here
... """
> exit            # Quit
```

### Roles

```bash
# Use custom role
sgpt --role json_generator "create user object"

# List available roles
sgpt --list-roles

# Show role content
sgpt --show-role ShellGPT
```

### Advanced Options

```bash
# Custom model and temperature
sgpt --model gpt-4o-mini --temperature 0.7 "creative story"

# Disable caching
sgpt --cache=false "always fresh response"

# Disable markdown formatting
sgpt --md=false "plain text output"

# Disable streaming
sgpt --stream=false "complete response at once"

# Open editor for prompt
sgpt --editor
```

## CLI Flags Reference

| Flag | Description | Default |
|------|-------------|---------|
| `-s, --shell` | Generate shell commands | false |
| `-c, --code` | Generate code | false |
| `--describe-shell` | Describe shell commands | false |
| `--chat ID` | Chat session ID | - |
| `--repl ID` | REPL session ID | - |
| `--role NAME` | System role name | ShellGPT |
| `-m, --model` | LLM model to use | gpt-4o |
| `-t, --temperature` | Randomness (0.0-2.0) | 0.0 |
| `-p, --top-p` | Nucleus sampling (0.0-1.0) | 1.0 |
| `--cache` | Enable caching | true |
| `--functions` | Enable function calling | true |
| `--md` | Enable markdown formatting | true |
| `--stream` | Enable streaming | true |
| `--editor` | Open editor for prompt | false |
| `--list-roles` | List available roles | - |
| `--list-chats` | List chat sessions | - |
| `--show-chat ID` | Show chat history | - |

## Development

### Prerequisites

- Go 1.21 or later
- OpenAI API key

### Building

```bash
# Build binary
make build

# Run tests
make test

# Run with coverage
make test-coverage

# Format code
make fmt

# Lint
make lint

# Clean artifacts
make clean
```

### Project Structure

```
shell_gpt/
├── cmd/sgpt/           # CLI entry point
├── internal/
│   ├── cache/          # Request caching
│   ├── client/         # OpenAI API client
│   ├── config/         # Configuration management
│   ├── function/       # Function calling system
│   ├── handler/        # Request handlers (default, chat, REPL)
│   ├── printer/        # Output formatting
│   ├── role/           # Role system
│   └── utils/          # Helper utilities
├── Makefile            # Build targets
├── go.mod              # Go dependencies
└── README_GO.md        # This file
```

### Running Tests

```bash
# All tests
make test

# Specific package
go test ./internal/cache -v

# With race detector
go test -race ./...

# Integration tests (requires API key)
OPENAI_API_KEY="sk-..." go test ./internal/client -v
```

## Architecture

ShellGPT follows a clean layered architecture:

```
CLI (Cobra) → Handlers → Client → OpenAI API
                ↓
      Orthogonal Concerns:
      - Caching (MD5-based)
      - Config (Viper)
      - Roles (JSON templates)
      - Functions (Plugin system)
```

**Handler Types:**
- **DefaultHandler**: Single-shot Q&A, no state
- **ChatHandler**: Multi-turn with JSON persistence
- **ReplHandler**: Interactive loop (extends ChatHandler)

## Performance

Compared to Python version:

| Metric | Go Port | Python | Improvement |
|--------|---------|--------|-------------|
| Startup time | ~17ms | ~420ms | **24.7x faster** |
| Memory usage | ~10-20MB | ~50-100MB | **5x less** |
| Binary size | ~22MB | N/A (+ Python runtime) | Self-contained |

### Benchmarking

We provide two benchmarking scripts to compare performance:

**Quick Startup Benchmark** (no API calls needed):
```bash
./startup_benchmark.sh
```

**Full Benchmark Suite** (requires Python version + API key):
```bash
./benchmark.sh
```

See [BENCHMARKING.md](BENCHMARKING.md) for detailed instructions and results interpretation.

## Feature Parity

| Feature | Status |
|---------|--------|
| Default mode | ✅ Complete |
| Shell mode | ✅ Complete |
| Code mode | ✅ Complete |
| Describe-shell mode | ✅ Complete |
| Chat mode | ✅ Complete |
| REPL mode | ✅ Complete |
| Function calling | ✅ Complete |
| Role system | ✅ Complete |
| Request caching | ✅ Complete |
| Markdown formatting | ✅ Complete |
| Stdin support | ✅ Complete |
| Editor mode | ✅ Complete |
| Shell integration | 🚧 Not yet implemented |

## Troubleshooting

### API Key Not Found

```bash
Error: failed to load config: OPENAI_API_KEY not set
```

**Solution**: Set the environment variable:
```bash
export OPENAI_API_KEY="sk-..."
```

### Command Not Found

```bash
sgpt: command not found
```

**Solution**: Install to PATH or use full path:
```bash
make install  # Installs to $GOPATH/bin
# OR
./bin/sgpt --help  # Use local binary
```

### Rate Limits

If you hit OpenAI rate limits, use a lower-tier model or add delays between requests:

```bash
sgpt --model gpt-4o-mini "your prompt"
```

## Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `make test`
5. Format code: `make fmt`
6. Submit a pull request

## License

MIT License - see LICENSE file for details

## Credits

Go port by: [Your Name]
Original Python version: https://github.com/TheR1D/shell_gpt

## Links

- **GitHub**: https://github.com/ther1d/shell_gpt
- **Original (Python)**: https://github.com/TheR1D/shell_gpt
- **OpenAI API**: https://platform.openai.com/docs/api-reference
