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

func TestUnixClipboardCommand(t *testing.T) {
	tests := []struct {
		name      string
		available []string
		want      string
	}{
		{"termux wins", []string{"termux-clipboard-set", "wl-copy", "xclip"}, "termux-clipboard-set"},
		{"wayland without termux", []string{"wl-copy", "xclip"}, "wl-copy"},
		{"x11 fallback", []string{"xclip"}, "xclip"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range tt.available {
				mustWrite(t, filepath.Join(dir, name), []byte("#!/bin/sh\n"))
				if err := os.Chmod(filepath.Join(dir, name), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", dir)

			if got := filepath.Base(unixClipboardCommand().Path); got != tt.want {
				t.Fatalf("clipboard command = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultOutputFilename(t *testing.T) {
	got := DefaultOutputFilename(filepath.Join("home", "user", "my-project"))
	if got != "my-project_export.md" {
		t.Fatalf("DefaultOutputFilename = %q, want my-project_export.md", got)
	}
}
