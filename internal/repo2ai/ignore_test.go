package repo2ai

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseGitignore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".gitignore")
	content := "# Comment\n*.pyc\n__pycache__/\n.env\n\n# Another comment\nnode_modules/\ndist/\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got := ParseGitignore(path)
	want := []string{"*.pyc", "__pycache__/", ".env", "node_modules/", "dist/"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseGitignore() = %#v, want %#v", got, want)
	}
}

func TestParseGitignoreMissing(t *testing.T) {
	if got := ParseGitignore(filepath.Join(t.TempDir(), ".gitignore")); len(got) != 0 {
		t.Fatalf("ParseGitignore(missing) = %#v, want empty", got)
	}
}

func TestShouldIgnorePath(t *testing.T) {
	repoRoot := filepath.Join(string(filepath.Separator), "repo")
	if !ShouldIgnorePath(filepath.Join(repoRoot, "test.pyc"), repoRoot, []string{"*.pyc"}) {
		t.Fatal("expected *.pyc to be ignored")
	}
	if !ShouldIgnorePath(filepath.Join(repoRoot, "__pycache__", "test.py"), repoRoot, []string{"__pycache__/"}) {
		t.Fatal("expected __pycache__/ to be ignored")
	}
	if ShouldIgnorePath(filepath.Join(repoRoot, "test.py"), repoRoot, []string{"*.pyc"}) {
		t.Fatal("did not expect test.py to be ignored")
	}
}
