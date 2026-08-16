package repo2ai

import "testing"

func TestLanguageFromPath(t *testing.T) {
	cases := map[string]string{
		"test.py":      "python",
		"test.js":      "javascript",
		"test.ts":      "typescript",
		"test.jsx":     "jsx",
		"test.tsx":     "tsx",
		"test.md":      "markdown",
		"test.html":    "html",
		"test.xml":     "xml",
		"test.json":    "json",
		"test.yaml":    "yaml",
		"test.yml":     "yaml",
		"test.toml":    "toml",
		"Dockerfile":   "dockerfile",
		"Makefile":     "makefile",
		"README.md":    "markdown",
		"readme.txt":   "markdown",
		"test.unknown": "",
		"test":         "",
	}
	for path, want := range cases {
		if got := LanguageFromPath(path); got != want {
			t.Fatalf("LanguageFromPath(%q) = %q, want %q", path, got, want)
		}
	}
}
