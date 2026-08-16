package repo2ai

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHandleOutputFile(t *testing.T) {
	dir := t.TempDir()
	outputFile := filepath.Join(dir, "subdir", "test.md")
	content := "# Test Markdown\n\nThis is a test."

	if err := HandleOutput(content, outputFile, false, false, ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Fatalf("file content = %q, want %q", string(data), content)
	}
}

func TestDefaultOutputFilename(t *testing.T) {
	got := DefaultOutputFilename(filepath.Join("home", "user", "my-project"))
	if got != "my-project_export.md" {
		t.Fatalf("DefaultOutputFilename = %q, want my-project_export.md", got)
	}
}
