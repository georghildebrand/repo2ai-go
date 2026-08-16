# Repo2AI Go

Export Git repositories to structured Markdown with AI chat integration.

This is a Go port of the Python `repo2ai` tool. It keeps the same core workflow:
scan a repository, respect ignore rules, filter scope when requested, render an
AI-friendly Markdown bundle, optionally copy it to the clipboard, and open a chat
service.

## Quick Start

```bash
go install github.com/georghildebrand/repo2ai-go/cmd/repo2ai@latest

# Basic export to stdout
repo2ai .

# Write to a file
repo2ai . --output docs.md

# Copy to clipboard and open ChatGPT
repo2ai . --open-chat chatgpt
```

## Features

- Repository scanning with `.gitignore` support
- Git-tracked file filtering when run inside a Git repository
- Binary file and max-size filtering
- Scope filtering by recent commits, uncommitted files, and glob includes
- PR review mode with branch metadata, diff, and changed-file context
- Output to stdout, file, clipboard, or combinations
- Browser opening for ChatGPT, Claude, and Gemini
- Standard-library-only implementation

## Usage Examples

```bash
repo2ai .
repo2ai ./project --output docs.md
repo2ai . --clipboard
repo2ai . -s
```

### AI Chat Integration

```bash
repo2ai . --open-chat chatgpt
repo2ai . --open-chat claude --prompt "Review this codebase"
repo2ai . --chat-all --prompt "Explain this repository"
repo2ai . --open-chat chatgpt --browser firefox
```

Supported services: `chatgpt`, `claude`, `gemini`.

### PR Review Mode

```bash
repo2ai . --pr-review
repo2ai . --pr-review develop
repo2ai . --pr-review --open-chat claude --prompt "Analyze for logic errors"
```

The PR report includes summary metadata, the unified diff, and the current full
content of every changed file that still exists.

### Scope Filtering

```bash
repo2ai . --recent 3
repo2ai . --uncommitted
repo2ai . --include "**/*.go"
repo2ai . --recent 1 --include "internal/**/*.go"
repo2ai . --include "**/*.go" --exclude "**/*_test.go"
```

### Advanced Filtering

```bash
repo2ai . --exclude "*.env" --exclude "secrets/*"
repo2ai . --max-file-size 50000 --no-meta
repo2ai . --exclude "*.log" --exclude "temp/*"
```

## CLI Options

| Option | Description |
|--------|-------------|
| `--output`, `-o` | Save to file |
| `--clipboard`, `-c` | Copy output to clipboard |
| `--stdout`, `-s` | Output to stdout |
| `--open-chat SERVICE` | Open AI service (`chatgpt`, `claude`, `gemini`) |
| `--chat-all` | Open all AI services |
| `--prompt TEXT` | Initial prompt for AI service clipboard content |
| `--browser BROWSER` | Browser to use (`default`, `chrome`, `firefox`, `safari`, `edge`) |
| `--exclude PATTERN` | Exclude files matching pattern, repeatable |
| `--no-meta` | Exclude README, LICENSE, changelog, contributing, GitHub metadata |
| `--max-file-size BYTES` | Maximum file size, default 1 MiB |
| `--recent N` | Only files changed in the last N commits |
| `--uncommitted` | Only uncommitted changed files |
| `--include PATTERN` | Only include files matching glob pattern, repeatable |
| `--pr-review [TARGET]` | Generate PR review context |
| `-v`, `--verbose` | Print included and ignored files to stderr |

## Development

```bash
make check
make test
make build
```

## License

MIT License. See [LICENSE](LICENSE).
