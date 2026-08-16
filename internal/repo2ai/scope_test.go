package repo2ai

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFilesFromGlobPatterns(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "src", "module"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(repo, "tests"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(repo, "src", "main.py"), []byte("# main"))
	mustWrite(t, filepath.Join(repo, "src", "module", "core.py"), []byte("# core"))
	mustWrite(t, filepath.Join(repo, "src", "module", "utils.py"), []byte("# utils"))
	mustWrite(t, filepath.Join(repo, "tests", "test_main.py"), []byte("# test"))
	mustWrite(t, filepath.Join(repo, "README.md"), []byte("# readme"))

	if got := FilesFromGlobPatterns(repo, []string{"**/*.py"}); len(got) != 4 {
		t.Fatalf("**/*.py matched %d files, want 4", len(got))
	}
	if got := FilesFromGlobPatterns(repo, []string{"src/**/*.py"}); len(got) != 3 {
		t.Fatalf("src/**/*.py matched %d files, want 3", len(got))
	}
	if got := FilesFromGlobPatterns(repo, []string{"src/module/*.py", "*.md"}); len(got) != 3 {
		t.Fatalf("combined patterns matched %d files, want 3", len(got))
	}
	if got := FilesFromGlobPatterns(repo, []string{"tests/*"}); len(got) != 1 {
		t.Fatalf("tests/* matched %d files, want 1", len(got))
	}
}

func TestScopedFilesNoScope(t *testing.T) {
	if got := ScopedFiles(t.TempDir(), ScopeConfig{}); got != nil {
		t.Fatalf("ScopedFiles without scope = %#v, want nil", got)
	}
}

func TestScopedFilesIncludePatterns(t *testing.T) {
	repo := t.TempDir()
	mustWrite(t, filepath.Join(repo, "a.py"), []byte("# a"))
	mustWrite(t, filepath.Join(repo, "b.py"), []byte("# b"))
	mustWrite(t, filepath.Join(repo, "c.txt"), []byte("# c"))

	got := ScopedFiles(repo, ScopeConfig{IncludePatterns: []string{"*.py"}})
	if len(got) != 2 {
		t.Fatalf("ScopedFiles include matched %d files, want 2", len(got))
	}
}

func TestRecentAndUncommittedFiles(t *testing.T) {
	repo := t.TempDir()
	runGitTest(t, repo, "init", "-b", "main")
	runGitTest(t, repo, "config", "user.email", "test@test.com")
	runGitTest(t, repo, "config", "user.name", "Test")
	mustWrite(t, filepath.Join(repo, "old_file.py"), []byte("# old"))
	runGitTest(t, repo, "add", ".")
	runGitTest(t, repo, "commit", "-m", "Initial commit")
	mustWrite(t, filepath.Join(repo, "recent_file.py"), []byte("# recent"))
	runGitTest(t, repo, "add", ".")
	runGitTest(t, repo, "commit", "-m", "Recent commit")

	recent := FilesFromRecentCommits(repo, 1)
	if _, ok := recent[filepath.Join(repo, "recent_file.py")]; !ok {
		t.Fatal("recent_file.py missing from recent files")
	}
	if _, ok := recent[filepath.Join(repo, "old_file.py")]; ok {
		t.Fatal("old_file.py should not be in last commit")
	}

	mustWrite(t, filepath.Join(repo, "old_file.py"), []byte("# modified"))
	mustWrite(t, filepath.Join(repo, "new_file.py"), []byte("# new"))
	uncommitted := UncommittedFiles(repo)
	if _, ok := uncommitted[filepath.Join(repo, "old_file.py")]; !ok {
		t.Fatal("modified file missing from uncommitted files")
	}
	if _, ok := uncommitted[filepath.Join(repo, "new_file.py")]; !ok {
		t.Fatal("untracked file missing from uncommitted files")
	}
}

func runGitTest(t *testing.T, repo string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}
