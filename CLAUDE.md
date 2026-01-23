# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ShellGPT is a command-line productivity tool powered by AI large language models (LLM). It provides streamlined generation of shell commands, code snippets, and documentation. This Python project uses OpenAI's API and supports multiple modes: default Q&A, shell command generation, code generation, chat sessions, and interactive REPL.

## Commands

### Development
```bash
# Install dependencies
pip install -e .

# Install with optional LiteLLM support
pip install -e .[litellm]

# Install dev dependencies
pip install -e .[dev,test]
```

### Testing
```bash
# Run all tests
pytest

# Run unit tests only (mock-based)
pytest tests/test_default.py tests/test_code.py tests/test_shell.py tests/test_roles.py

# Run integration tests (requires OPENAI_API_KEY)
pytest tests/_integration.py

# Run specific test
pytest tests/test_default.py::test_default

# Linting
black --check .
isort --check .
mypy sgpt
ruff check .
codespell
```

### Building
```bash
# Build package
python -m build

# Install locally
pip install .
```

### Usage
```bash
# Run the application
sgpt "your prompt here"

# Or with python -m
python -m sgpt "your prompt here"
```

## Architecture

### Design Pattern: Handler-Based Routing with Role-Driven Behavior

The application follows a clean layered architecture:
```
CLI (app.py) → Router → Handlers → LLM API
               ↓
        Orthogonal Concerns:
        - Caching (cache.py)
        - Config (config.py)
        - Roles (role.py)
        - Functions (function.py)
```

### Entry Point Flow
```
__main__.py
  └─> app.py::entry_point()
      └─> typer.run(main)
          └─> main() [CLI argument parser via typer decorators]
              └─> Routes to 3 handler types based on flags:
                  - DefaultHandler: Single-shot Q&A
                  - ChatHandler: Multi-turn conversations with persistence
                  - ReplHandler: Interactive loop (extends ChatHandler)
```

### Handler Architecture

**Base Handler** (`sgpt/handlers/handler.py`):
- Abstract base class with 3 core methods:
  1. `make_messages(prompt)` - Constructs message list (implemented by subclasses)
  2. `get_completion()` - Calls LLM API and handles streaming + function calls
  3. `handle()` - Public API that coordinates everything

**Handler Hierarchy**:
```
Handler (abstract base)
├─ DefaultHandler - Single-shot, no state
├─ ChatHandler - Multi-turn with JSON persistence
└─ ReplHandler - Interactive loop (extends ChatHandler)
```

**Key Implementation Details**:
- **DefaultHandler**: Creates fresh message list `[{system_role}, {user_prompt}]` for each request
- **ChatHandler**: Uses ChatSession decorator to persist messages to JSON files (one file per chat_id). Stores in `~/.config/shell_gpt/` or `/tmp/chat_cache/`
- **ReplHandler**: Adds interactive loop with special commands (e for execute, d for describe, multiline input with """)

### Caching System

**Two-Layer Caching**:

1. **Request Cache** (`sgpt/cache.py`):
   - MD5-based decorator pattern
   - Cache key: MD5 hash of (args[1:], kwargs) - excludes `self`
   - Location: `/tmp/cache` (configurable via `CACHE_PATH`)
   - LRU eviction when limit exceeded (default: 100 files)
   - Skips caching if function calls occurred

2. **Chat Session Cache** (in ChatHandler):
   - JSON files storing message history
   - Retains system message (index 0) + last N messages
   - Location: `/tmp/chat_cache` (configurable via `CHAT_CACHE_PATH`)

### Function Calling Mechanism

OpenAI function calling (Tools API) with dynamic plugin loading:

**Schema Generation** (`sgpt/function.py`):
- Dynamically imports .py files from `~/.config/shell_gpt/functions`
- Functions must be Pydantic models with OpenAISchema
- Transforms schemas into OpenAI tool format

**Function Template**:
```python
from instructor import OpenAISchema
from pydantic import Field

class Function(OpenAISchema):
    """Description for OpenAI"""
    param: str = Field(..., example="value", descriptions="...")

    class Config:
        title = "function_name"  # Function name for API

    @classmethod
    def execute(cls, param: str) -> str:
        # Execute and return result
        return "result"
```

**Execution Flow**:
1. Handler.get_completion() detects `tool_calls` in response delta
2. Extracts function name and arguments
3. Calls handle_function_call() which:
   - Appends function call to message history
   - Executes get_function(name)(**dict_args)
   - Appends function result to messages
   - Recursively calls get_completion() again

### Role System

**SystemRole Class** (`sgpt/role.py`):
- Defines system prompts for different modes
- Stores roles as JSON files in `~/.config/shell_gpt/roles`
- Supports template substitution with variables (e.g., {shell}, {os})
- Special marker: "APPLY MARKDOWN" triggers MarkdownPrinter

**Default Roles**:
1. **ShellGPT** (DEFAULT) - General assistant
2. **Shell Command Generator** (SHELL) - Generates shell commands
3. **Shell Command Descriptor** (DESCRIBE_SHELL) - Explains commands
4. **Code Generator** (CODE) - Generates code without description

**Role Routing**:
```python
role_class = (
    DefaultRoles.check_get(shell, describe_shell, code)  # Check flags
    if not role
    else SystemRole.get(role)  # Or load custom role by name
)
```

### Configuration System

**Location**: `~/.config/shell_gpt/.sgptrc` (Key=Value format)

**Environment Variables Override**: All config keys can be set via env vars

**Key Configuration Variables**:
- `OPENAI_API_KEY` - API key (env only, never in file)
- `API_BASE_URL` - Custom LLM endpoint (default: OpenAI)
- `USE_LITELLM` - Enable LiteLLM for local models
- `DEFAULT_MODEL` - Default LLM model (e.g., "gpt-4o")
- `REQUEST_TIMEOUT` - HTTP timeout in seconds
- `CACHE_PATH`, `CHAT_CACHE_PATH` - Cache directories
- `CACHE_LENGTH`, `CHAT_CACHE_LENGTH` - Max cache files
- `OPENAI_USE_FUNCTIONS` - Enable function calling
- `OPENAI_FUNCTIONS_PATH` - Functions directory
- `DISABLE_STREAMING` - Disable streaming responses
- `PRETTIFY_MARKDOWN` - Enable markdown formatting

**Config Class** (`sgpt/config.py`):
- Extends dict
- Lazy initialization (creates on first read if missing)
- Prompts for API key if not found
- Merges new defaults on updates
- Environment variables have priority over config file

## Testing Strategy

**Test Organization**:
- `tests/conftest.py` - Pytest fixtures
- `tests/test_default.py` - Unit tests with mocks (20+ tests)
- `tests/_integration.py` - Integration tests with real API calls
- `tests/utils.py` - Test helpers
- `tests/test_code.py`, `tests/test_roles.py`, `tests/test_shell.py` - Feature-specific tests

**Unit Testing Approach**:
- Mock OpenAI API: `@patch("sgpt.handlers.handler.completion")`
- Mock Printer: `@patch("sgpt.printer.TextPrinter.live_print")`
- Use CliRunner from typer.testing
- Verify correct messages/args sent to API
- Check output formatting

**Integration Testing**:
- Real OpenAI API calls (requires OPENAI_API_KEY)
- Tests all modes: default, shell, code, chat, REPL, describe
- ~40 tests covering edge cases

## Key Dependencies

**Core**:
- openai >= 1.34.0, < 2.0.0 - OpenAI Python SDK
- typer >= 0.7.0, < 1.0.0 - CLI framework with decorators
- click >= 7.1.1, < 9.0.0 - CLI toolkit (typer dependency)
- rich >= 13.1.0, < 14.0.0 - Terminal formatting
- distro >= 1.8.0, < 2.0.0 - OS detection
- instructor >= 1.0.0, < 2.0.0 - Pydantic models for OpenAI
- prompt_toolkit >= 3.0.51 - Interactive prompts

**Optional**:
- litellm == 1.42.5 - Local LLM support

**Testing**:
- pytest >= 7.2.2, < 8.0.0
- requests-mock[fixture] >= 1.10.0, < 2.0.0
- black, mypy, isort, ruff, codespell - Linting/formatting

## Code Style

- Uses black for formatting (default config)
- isort for import sorting (profile = "black", skip `__init__.py`)
- mypy with strict mode (excludes `llm_functions`)
- ruff for linting (E, W, F, C, B rules)

## Important File Locations

| File | Purpose |
|------|---------|
| `sgpt/app.py` | CLI parsing, handler routing (main entry point) |
| `sgpt/handlers/handler.py` | Base handler, API calls, streaming |
| `sgpt/handlers/chat_handler.py` | Chat persistence, session management |
| `sgpt/handlers/repl_handler.py` | Interactive loop |
| `sgpt/handlers/default_handler.py` | Single-shot handler |
| `sgpt/cache.py` | MD5-based request caching |
| `sgpt/config.py` | Config loading & management |
| `sgpt/role.py` | Role definitions, storage |
| `sgpt/function.py` | Function loading & schemas |
| `sgpt/printer.py` | Markdown/text output formatting |
| `sgpt/utils.py` | Helpers (editor, shell exec, integration) |

## Data Flow

```
User Input (CLI)
  ↓
app.py::main() - Parse arguments with typer
  ↓
Load SystemRole (system prompt from JSON)
  ↓
Instantiate Handler (Default/Chat/Repl)
  ↓
handler.handle()
  ├─ make_messages() - Build message list
  ├─ get_completion() - Call LLM API
  │   ├─ Check cache (MD5 key)
  │   ├─ Stream response
  │   ├─ Detect tool_calls
  │   └─ Execute functions (if needed)
  └─ Print result
      ├─ Save to chat session (if chat mode)
      └─ Save to request cache (if enabled)
```

## OpenAI Integration

**Client Initialization** (in `sgpt/handlers/handler.py`):
```python
if use_litellm:
    import litellm
    completion = litellm.completion
else:
    from openai import OpenAI
    client = OpenAI(
        api_key=cfg.get("OPENAI_API_KEY"),
        base_url=None if base_url == "default" else base_url,
        timeout=int(cfg.get("REQUEST_TIMEOUT"))
    )
    completion = client.chat.completions.create
```

**Request Structure**:
```python
response = completion(
    model=model,
    temperature=temperature,
    top_p=top_p,
    messages=messages,
    stream=True,
    tool_choice="auto" if functions else None,
    tools=functions if functions else None,
    parallel_tool_calls=False,
)
```

**Response Handling**:
- Streams responses chunk-by-chunk
- Detects tool_calls (function calls) in delta
- Handles finish_reason == "tool_calls" by invoking functions
- Supports both OpenAI SDK and LiteLLM backends

## Shell Integration

The `--install-integration` command adds shell completion to `.bashrc` or `.zshrc`:
- Default hotkey: Ctrl+l
- Invokes ShellGPT for current input line
- Replaces input with suggested command (editable before execution)

**Interactive Mode** (`--shell` with `--interaction`):
- [E]xecute - Run the command
- [M]odify - Edit the command
- [D]escribe - Explain what the command does
- [A]bort - Cancel
