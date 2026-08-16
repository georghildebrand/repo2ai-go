# Architecture

The Go port mirrors the Python project's module boundaries with small internal
packages rather than external dependencies.

## Flow

1. `cmd/repo2ai` parses CLI flags and validates arguments.
2. `internal/repo2ai` scans the repository, combining `.gitignore`, default
   excludes, meta-file excludes, Git tracked files, size checks, binary checks,
   and optional scope filters.
3. The scanner returns `ScanResult`, which is rendered by `GenerateMarkdown`.
4. PR review mode uses Git commands to detect the target branch, diff, changed
   files, and commit count, then renders `GeneratePRMarkdown`.
5. `HandleOutput` writes to file, clipboard, stdout, or stdout by default.
6. `OpenAIChat` opens ChatGPT, Claude, or Gemini and prints paste instructions.

## Packages

- `cmd/repo2ai`: executable CLI
- `internal/repo2ai`: scanner, ignore matching, scope filters, PR review,
  Markdown generation, output handling, and browser integration

## Compatibility Notes

The CLI intentionally stays close to Python `repo2ai`. The main implementation
difference is that clipboard and browser integration call platform tools
directly (`pbcopy`, `open`, `wl-copy`, `xclip`, `xdg-open`, `clip`) instead of
using Python libraries.
