package repo2ai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTargetBranchExplicitAndFallback(t *testing.T) {
	repo := initPRRepo(t)
	if got := TargetBranch(repo, "develop"); got != "develop" {
		t.Fatalf("explicit target = %q, want develop", got)
	}
	runGitTest(t, repo, "checkout", "-b", "feature")
	if got := TargetBranch(repo, ""); got != "main" {
		t.Fatalf("fallback target = %q, want main", got)
	}
}

func TestPRContextAndMarkdown(t *testing.T) {
	repo := initPRRepo(t)
	runGitTest(t, repo, "checkout", "-b", "feature")
	mustWrite(t, filepath.Join(repo, "existing.py"), []byte("# existing\n# modified\n"))
	mustWrite(t, filepath.Join(repo, "new_file.py"), []byte("# new file\n"))
	runGitTest(t, repo, "add", ".")
	runGitTest(t, repo, "commit", "-m", "Feature changes")

	context := GetPRContext(repo, "")
	if context.CurrentBranch != "feature" || context.TargetBranch != "main" {
		t.Fatalf("unexpected branches: %#v", context)
	}
	if !strings.Contains(context.Diff, "+# modified") || !strings.Contains(context.Diff, "new_file.py") {
		t.Fatalf("unexpected diff:\n%s", context.Diff)
	}
	if len(context.ChangedFiles) != 2 {
		t.Fatalf("changed files = %d, want 2", len(context.ChangedFiles))
	}

	markdown := GeneratePRMarkdown(context, map[string]string{"existing.py": "# existing\n# modified\n"})
	for _, want := range []string{"# PR Review: feature → main", "## Summary", "```diff", "+# modified", "## Changed Files", "### existing.py"} {
		if !strings.Contains(markdown, want) {
			t.Fatalf("markdown missing %q:\n%s", want, markdown)
		}
	}
}

func initPRRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	runGitTest(t, repo, "init", "-b", "main")
	runGitTest(t, repo, "config", "user.email", "test@test.com")
	runGitTest(t, repo, "config", "user.name", "Test")
	mustWrite(t, filepath.Join(repo, "existing.py"), []byte("# existing\n"))
	mustWrite(t, filepath.Join(repo, "unchanged.py"), []byte("# unchanged\n"))
	runGitTest(t, repo, "add", ".")
	runGitTest(t, repo, "commit", "-m", "Initial commit")
	if _, err := os.Stat(filepath.Join(repo, "existing.py")); err != nil {
		t.Fatal(err)
	}
	return repo
}
