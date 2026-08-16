package repo2ai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsBinaryFile(t *testing.T) {
	dir := t.TempDir()
	textPath := filepath.Join(dir, "text.txt")
	binaryPath := filepath.Join(dir, "binary.bin")
	if err := os.WriteFile(textPath, []byte("This is a text file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binaryPath, []byte{0, 1, 2, 3}, 0o644); err != nil {
		t.Fatal(err)
	}

	if IsBinaryFile(textPath) {
		t.Fatal("text file detected as binary")
	}
	if !IsBinaryFile(binaryPath) {
		t.Fatal("binary file not detected")
	}
}

func TestScanRepository(t *testing.T) {
	repo := t.TempDir()
	mustWrite(t, filepath.Join(repo, "test.py"), []byte(`print("Hello")`))
	mustWrite(t, filepath.Join(repo, "test.js"), []byte(`console.log("Hello")`))
	mustWrite(t, filepath.Join(repo, "README.md"), []byte("# Test Repository"))
	mustWrite(t, filepath.Join(repo, ".gitignore"), []byte("*.pyc\n__pycache__/\n"))
	if err := os.Mkdir(filepath.Join(repo, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(repo, "subdir", "test.txt"), []byte("Test content"))
	mustWrite(t, filepath.Join(repo, "binary.bin"), []byte{0, 1, 2, 3})

	result, err := ScanRepository(repo, ScanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.RepoRoot == "" || len(result.Files) == 0 {
		t.Fatalf("unexpected empty scan result: %#v", result)
	}
	if hasBase(result.Files, "binary.bin") {
		t.Fatal("binary.bin should be excluded")
	}
}

func TestScanRepositoryExcludeMetaAndSizeAndIgnore(t *testing.T) {
	repo := t.TempDir()
	mustWrite(t, filepath.Join(repo, "test.py"), []byte("# test"))
	mustWrite(t, filepath.Join(repo, "test.js"), []byte("# test"))
	mustWrite(t, filepath.Join(repo, "README.md"), []byte("# readme"))
	mustWrite(t, filepath.Join(repo, ".gitignore"), []byte(""))
	mustWrite(t, filepath.Join(repo, "large.txt"), []byte(strings.Repeat("x", 1000)))

	result, err := ScanRepository(repo, ScanOptions{
		IgnorePatterns: []string{"*.js"},
		ExcludeMeta:    true,
		MaxFileSize:    500,
		Verbose:        true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hasBase(result.Files, "test.js") || hasBase(result.Files, "README.md") || hasBase(result.Files, ".gitignore") || hasBase(result.Files, "large.txt") {
		t.Fatalf("filtered file leaked into result: %#v", result.Files)
	}
	if len(result.IncludedFiles) == 0 || len(result.IgnoredFiles) == 0 {
		t.Fatal("verbose scan should track included and ignored files")
	}
}

func TestScanRepositoryScopeWhitelist(t *testing.T) {
	repo := t.TempDir()
	mustWrite(t, filepath.Join(repo, "included.py"), []byte("# included"))
	mustWrite(t, filepath.Join(repo, "excluded.py"), []byte("# excluded"))

	result, err := ScanRepository(repo, ScanOptions{
		Scope: &ScopeConfig{IncludePatterns: []string{"included.py"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasBase(result.Files, "included.py") {
		t.Fatal("included.py missing")
	}
	if hasBase(result.Files, "excluded.py") {
		t.Fatal("excluded.py should not be included")
	}
}

func TestGenerateMarkdown(t *testing.T) {
	repo := filepath.Join(string(filepath.Separator), "test", "repo")
	result := ScanResult{
		RepoRoot:  repo,
		TotalSize: 15,
		Files: []RepoFile{{
			Path:     filepath.Join(repo, "test.py"),
			Content:  `print("Hello")`,
			Size:     15,
			Language: "python",
		}},
	}
	markdown := GenerateMarkdown(result)
	for _, want := range []string{
		"# repo",
		"## Repository Summary",
		"## File Structure",
		"## File Contents",
		"### test.py",
		"```python",
		`print("Hello")`,
	} {
		if !strings.Contains(markdown, want) {
			t.Fatalf("markdown missing %q:\n%s", want, markdown)
		}
	}
}

func mustWrite(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func hasBase(files []RepoFile, name string) bool {
	for _, file := range files {
		if filepath.Base(file.Path) == name {
			return true
		}
	}
	return false
}
