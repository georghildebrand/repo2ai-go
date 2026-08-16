package repo2ai

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// TargetBranch determines the best PR comparison target.
func TargetBranch(repoRoot, explicitTarget string) string {
	if explicitTarget != "" {
		return explicitTarget
	}

	current := CurrentBranch(repoRoot)
	if out, err := runGit(repoRoot, "rev-parse", "--abbrev-ref", "origin/HEAD"); err == nil {
		target := strings.TrimSpace(out)
		target = strings.TrimPrefix(target, "origin/")
		if target != "" && target != current {
			if _, err := runGit(repoRoot, "rev-parse", "--verify", target); err == nil {
				return target
			}
		}
	}

	for _, candidate := range []string{"main", "master", "develop", "dev"} {
		if candidate == current {
			continue
		}
		if _, err := runGit(repoRoot, "rev-parse", "--verify", candidate); err == nil {
			return candidate
		}
		if _, err := runGit(repoRoot, "rev-parse", "--verify", "origin/"+candidate); err == nil {
			return candidate
		}
	}

	if out, err := runGit(repoRoot, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}"); err == nil {
		upstream := strings.TrimSpace(out)
		if upstream != "" {
			upstreamName := upstream
			if strings.Contains(upstream, "/") {
				parts := strings.SplitN(upstream, "/", 2)
				upstreamName = parts[1]
			}
			if upstreamName != current {
				return upstreamName
			}
		}
	}

	return "main"
}

// BranchDiff returns the unified diff between targetBranch and HEAD.
func BranchDiff(repoRoot, targetBranch string) string {
	out, err := runGit(repoRoot, "diff", targetBranch+"...HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// ChangedFiles returns existing files changed between targetBranch and HEAD.
func ChangedFiles(repoRoot, targetBranch string) []string {
	out, err := runGit(repoRoot, "diff", "--name-only", targetBranch+"...HEAD")
	if err != nil {
		return nil
	}
	var files []string
	for _, line := range splitLines(out) {
		p := filepath.Clean(filepath.Join(repoRoot, line))
		if _, err := os.Stat(p); err == nil {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	return files
}

// CurrentBranch returns the current Git branch name.
func CurrentBranch(repoRoot string) string {
	out, err := runGit(repoRoot, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(out)
}

// CommitCount returns the symmetric commit count between targetBranch and HEAD.
func CommitCount(repoRoot, targetBranch string) int {
	out, err := runGit(repoRoot, "rev-list", "--count", targetBranch+"...HEAD")
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0
	}
	return n
}

// GetPRContext gathers all PR-review Git metadata.
func GetPRContext(repoRoot, targetBranch string) PRContext {
	target := TargetBranch(repoRoot, targetBranch)
	return PRContext{
		CurrentBranch: CurrentBranch(repoRoot),
		TargetBranch:  target,
		Diff:          BranchDiff(repoRoot, target),
		ChangedFiles:  ChangedFiles(repoRoot, target),
		CommitCount:   CommitCount(repoRoot, target),
	}
}

// GeneratePRMarkdown renders PR review Markdown.
func GeneratePRMarkdown(context PRContext, fileContents map[string]string) string {
	var lines []string
	lines = append(lines, "# PR Review: "+context.CurrentBranch+" → "+context.TargetBranch, "")
	lines = append(lines, "## Summary", "")
	lines = append(lines, "- **Branch:** `"+context.CurrentBranch+"`")
	lines = append(lines, "- **Target:** `"+context.TargetBranch+"`")
	lines = append(lines, "- **Changed files:** "+itoa(len(context.ChangedFiles)))
	lines = append(lines, "- **Commits:** "+itoa(context.CommitCount), "")
	lines = append(lines, "## Diff", "")
	lines = append(lines, "*This shows exactly what changed. Review for correctness, style, and potential issues.*", "")
	lines = append(lines, "```diff", context.Diff, "```", "")
	lines = append(lines, "## Changed Files (Full Context)", "")
	lines = append(lines, "*Full content of changed files for understanding the broader context.*", "")

	paths := make([]string, 0, len(fileContents))
	for rel := range fileContents {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	for _, rel := range paths {
		lines = append(lines, "### "+filepath.ToSlash(rel), "")
		lang := prLanguage(filepath.Ext(rel))
		lines = append(lines, "```"+lang)
		lines = append(lines, fileContents[rel])
		lines = append(lines, "```", "")
	}
	return strings.Join(lines, "\n")
}

func prLanguage(ext string) string {
	switch strings.ToLower(ext) {
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".md":
		return "markdown"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	default:
		return ""
	}
}
