package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/georghildebrand/repo2ai-go/internal/repo2ai"
)

type repeatedFlag []string

func (r *repeatedFlag) String() string { return strings.Join(*r, ",") }
func (r *repeatedFlag) Set(v string) error {
	*r = append(*r, v)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	prReview, prTarget, args := extractPROption(args)
	flagArgs, pathArg, err := splitFlagArgs(args)
	if err != nil {
		return err
	}

	var outputFile string
	var clipboard bool
	var stdout bool
	var openChat string
	var chatAll bool
	var prompt string
	var browser string
	var excludes repeatedFlag
	var noMeta bool
	var maxFileSize int64
	var recent int
	var uncommitted bool
	var includes repeatedFlag
	var verbose bool

	fs := flag.NewFlagSet("repo2ai", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: repo2ai [path] [options]")
		fmt.Fprintln(fs.Output(), "\nExport Git repository contents to structured Markdown and optionally open AI chat.")
		fmt.Fprintln(fs.Output(), "\nOptions:")
		fs.PrintDefaults()
	}

	fs.StringVar(&outputFile, "output", "", "Output file path")
	fs.StringVar(&outputFile, "o", "", "Output file path")
	fs.BoolVar(&clipboard, "clipboard", false, "Copy output to clipboard")
	fs.BoolVar(&clipboard, "c", false, "Copy output to clipboard")
	fs.BoolVar(&stdout, "stdout", false, "Output to stdout")
	fs.BoolVar(&stdout, "s", false, "Output to stdout")
	fs.StringVar(&openChat, "open-chat", "", "Open AI chat service (chatgpt, claude, gemini)")
	fs.BoolVar(&chatAll, "chat-all", false, "Try to open all available AI services")
	fs.StringVar(&prompt, "prompt", "", "Initial prompt to send with repository content")
	fs.StringVar(&browser, "browser", "default", "Browser to use (default, chrome, firefox, safari, edge)")
	fs.Var(&excludes, "exclude", "Exclude files matching pattern (repeatable)")
	fs.BoolVar(&noMeta, "no-meta", false, "Exclude meta files")
	fs.Int64Var(&maxFileSize, "max-file-size", 1024*1024, "Maximum file size in bytes")
	fs.IntVar(&recent, "recent", 0, "Only include files changed in the last N commits")
	fs.BoolVar(&uncommitted, "uncommitted", false, "Only include files with uncommitted changes")
	fs.Var(&includes, "include", "Only include files matching glob pattern (repeatable)")
	fs.BoolVar(&verbose, "verbose", false, "Show included and ignored files on stderr")
	fs.BoolVar(&verbose, "v", false, "Show included and ignored files on stderr")

	if err := fs.Parse(flagArgs); err != nil {
		return err
	}

	repoPath := "."
	if pathArg != "" {
		repoPath = pathArg
	}
	repoPath, err = filepath.Abs(repoPath)
	if err != nil {
		return err
	}
	info, err := os.Stat(repoPath)
	if err != nil {
		return fmt.Errorf("repository path does not exist: %s", repoPath)
	}
	if !info.IsDir() {
		return fmt.Errorf("repository path is not a directory: %s", repoPath)
	}
	if maxFileSize <= 0 {
		return fmt.Errorf("max file size must be positive")
	}
	if openChat != "" && !validService(openChat) {
		return fmt.Errorf("unknown AI service: %s", openChat)
	}
	if prompt != "" && openChat == "" && !chatAll {
		fmt.Fprintln(os.Stderr, "Warning: --prompt specified but no chat service selected. Use --open-chat or --chat-all")
	}
	if (openChat != "" || chatAll) && !clipboard {
		fmt.Fprintln(os.Stderr, "Info: Enabling clipboard mode for AI chat integration")
		clipboard = true
	}

	var markdown string
	if prReview {
		if !clipboard && outputFile == "" && !stdout {
			clipboard = true
			fmt.Fprintln(os.Stderr, "Info: Enabling clipboard mode for PR review")
		}
		fmt.Fprintln(os.Stderr, "Generating PR review context...")
		context := repo2ai.GetPRContext(repoPath, prTarget)
		fmt.Fprintf(os.Stderr, "  Branch: %s → %s\n", context.CurrentBranch, context.TargetBranch)
		fmt.Fprintf(os.Stderr, "  Changed files: %d\n", len(context.ChangedFiles))
		fmt.Fprintf(os.Stderr, "  Commits: %d\n", context.CommitCount)
		fileContents := map[string]string{}
		for _, p := range context.ChangedFiles {
			data, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			rel, err := filepath.Rel(repoPath, p)
			if err != nil {
				continue
			}
			fileContents[filepath.ToSlash(rel)] = string(data)
		}
		markdown = repo2ai.GeneratePRMarkdown(context, fileContents)
	} else {
		scope := buildScope(recent, uncommitted, includes)
		if verbose && scope != nil && scope.IsScoped() {
			fmt.Fprintln(os.Stderr, "=== Scope Filtering ===")
			if scope.Recent > 0 {
				fmt.Fprintf(os.Stderr, "  Recent commits: %d\n", scope.Recent)
			}
			if scope.Uncommitted {
				fmt.Fprintln(os.Stderr, "  Uncommitted changes: Yes")
			}
			for _, pattern := range scope.IncludePatterns {
				fmt.Fprintf(os.Stderr, "  Include: %s\n", pattern)
			}
			fmt.Fprintln(os.Stderr, "=======================")
		}
		fmt.Fprintln(os.Stderr, "Scanning repository...")
		scanResult, err := repo2ai.ScanRepository(repoPath, repo2ai.ScanOptions{
			IgnorePatterns: excludes,
			ExcludeMeta:    noMeta,
			MaxFileSize:    maxFileSize,
			Verbose:        verbose,
			Scope:          scope,
		})
		if err != nil {
			return err
		}
		if verbose {
			fmt.Fprintln(os.Stderr, "=== Verbose File Report ===")
			fmt.Fprintln(os.Stderr, "Included files:")
			for _, p := range scanResult.IncludedFiles {
				fmt.Fprintf(os.Stderr, "  %s\n", p)
			}
			fmt.Fprintln(os.Stderr, "\nIgnored files:")
			for _, p := range scanResult.IgnoredFiles {
				fmt.Fprintf(os.Stderr, "  %s\n", p)
			}
			fmt.Fprintln(os.Stderr, "===========================")
		}
		fmt.Fprintln(os.Stderr, "Generating markdown...")
		markdown = repo2ai.GenerateMarkdown(scanResult)
		defer fmt.Fprintf(os.Stderr, "✓ Processed %d files (%.2f MB)\n", len(scanResult.Files), float64(scanResult.TotalSize)/(1024*1024))
	}

	chatPrompt := ""
	if openChat != "" || chatAll {
		chatPrompt = prompt
	}
	if err := repo2ai.HandleOutput(markdown, outputFile, clipboard, stdout, chatPrompt); err != nil {
		return err
	}

	if openChat != "" || chatAll {
		fmt.Fprintln(os.Stderr, "Opening AI chat...")
		services := []string{openChat}
		if chatAll {
			services = []string{"chatgpt", "claude", "gemini"}
		}
		if !repo2ai.OpenAIChat(services, prompt, browser, verbose) {
			fmt.Fprintln(os.Stderr, "Warning: Could not open any AI chat service")
		}
	}
	if prReview {
		fmt.Fprintln(os.Stderr, "✓ PR review context ready")
	}
	return nil
}

func extractPROption(args []string) (bool, string, []string) {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--pr-review" {
			target := "auto"
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				target = args[i+1]
				i++
			}
			if target == "auto" {
				target = ""
			}
			return true, target, append(out, args[i+1:]...)
		}
		if strings.HasPrefix(arg, "--pr-review=") {
			target := strings.TrimPrefix(arg, "--pr-review=")
			if target == "auto" {
				target = ""
			}
			return true, target, append(out, args[i+1:]...)
		}
		out = append(out, arg)
	}
	return false, "", out
}

func splitFlagArgs(args []string) ([]string, string, error) {
	valueFlags := map[string]struct{}{
		"--output":        {},
		"-o":              {},
		"--open-chat":     {},
		"--prompt":        {},
		"--browser":       {},
		"--exclude":       {},
		"--max-file-size": {},
		"--recent":        {},
		"--include":       {},
	}

	var flagArgs []string
	var pathArg string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if i+1 < len(args) {
				if pathArg != "" {
					return nil, "", fmt.Errorf("unexpected extra argument: %s", args[i+1])
				}
				pathArg = args[i+1]
			}
			if i+2 < len(args) {
				return nil, "", fmt.Errorf("unexpected extra argument: %s", args[i+2])
			}
			break
		}
		if strings.HasPrefix(arg, "-") {
			flagArgs = append(flagArgs, arg)
			name := arg
			if idx := strings.Index(arg, "="); idx >= 0 {
				name = arg[:idx]
			}
			if _, needsValue := valueFlags[name]; needsValue && !strings.Contains(arg, "=") {
				if i+1 >= len(args) {
					return nil, "", fmt.Errorf("flag needs an argument: %s", arg)
				}
				flagArgs = append(flagArgs, args[i+1])
				i++
			}
			continue
		}
		if pathArg != "" {
			return nil, "", fmt.Errorf("unexpected extra argument: %s", arg)
		}
		pathArg = arg
	}
	return flagArgs, pathArg, nil
}

func buildScope(recent int, uncommitted bool, includes []string) *repo2ai.ScopeConfig {
	if recent <= 0 && !uncommitted && len(includes) == 0 {
		return nil
	}
	return &repo2ai.ScopeConfig{
		Recent:          recent,
		Uncommitted:     uncommitted,
		IncludePatterns: includes,
	}
}

func validService(service string) bool {
	_, ok := repo2ai.AIServices[service]
	return ok
}
