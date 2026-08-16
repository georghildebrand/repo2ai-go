package repo2ai

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// HandleOutput writes content to file, clipboard, stdout, or stdout by default.
func HandleOutput(content, outputFile string, toClipboard, toStdout bool, prompt string) error {
	if outputFile == "" && !toClipboard && !toStdout {
		toStdout = true
	}

	clipboardContent := content
	if toClipboard && prompt != "" {
		clipboardContent = prompt + "\n\n---\n\n" + content
	}

	if outputFile != "" {
		if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
			return fmt.Errorf("cannot create output directory: %w", err)
		}
		if err := os.WriteFile(outputFile, []byte(content), 0o644); err != nil {
			return fmt.Errorf("error writing to file %s: %w", outputFile, err)
		}
		fmt.Fprintf(os.Stderr, "✓ Markdown exported to: %s\n", outputFile)
	}

	if toClipboard {
		if err := copyToClipboard(clipboardContent); err != nil {
			return err
		}
		if prompt != "" {
			fmt.Fprintln(os.Stderr, "✓ Markdown + prompt copied to clipboard")
		} else {
			fmt.Fprintln(os.Stderr, "✓ Markdown copied to clipboard")
		}
	}

	if toStdout {
		fmt.Println(content)
	}
	return nil
}

// DefaultOutputFilename returns the default export filename for a repository.
func DefaultOutputFilename(repoPath string) string {
	return filepath.Base(repoPath) + "_export.md"
}

func copyToClipboard(content string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "windows":
		cmd = exec.Command("clip")
	default:
		if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command("wl-copy")
		} else {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		}
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("clipboard command unavailable: %w", err)
	}
	if _, err := stdin.Write([]byte(content)); err != nil {
		return err
	}
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("clipboard copy failed: %w", err)
	}
	return nil
}
