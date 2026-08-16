package repo2ai

import (
	"os"
	"path/filepath"
)

// FilesFromRecentCommits returns files changed in the most recent N commits.
func FilesFromRecentCommits(repoRoot string, numCommits int) map[string]struct{} {
	out, err := runGit(repoRoot, "log", "--name-only", "--pretty=format:", "-"+itoa(numCommits))
	if err != nil {
		return map[string]struct{}{}
	}

	files := map[string]struct{}{}
	for _, line := range splitLines(out) {
		p := filepath.Join(repoRoot, line)
		if _, err := os.Stat(p); err == nil {
			files[filepath.Clean(p)] = struct{}{}
		}
	}
	return files
}

// UncommittedFiles returns staged, unstaged, and untracked files.
func UncommittedFiles(repoRoot string) map[string]struct{} {
	files := map[string]struct{}{}
	for _, args := range [][]string{
		{"diff", "--name-only"},
		{"diff", "--name-only", "--cached"},
		{"ls-files", "--others", "--exclude-standard"},
	} {
		out, err := runGit(repoRoot, args...)
		if err != nil {
			return map[string]struct{}{}
		}
		for _, line := range splitLines(out) {
			p := filepath.Join(repoRoot, line)
			if _, err := os.Stat(p); err == nil {
				files[filepath.Clean(p)] = struct{}{}
			}
		}
	}
	return files
}

// FilesFromGlobPatterns returns files matching any include glob.
func FilesFromGlobPatterns(repoRoot string, patterns []string) map[string]struct{} {
	files := map[string]struct{}{}
	_ = filepath.WalkDir(repoRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(repoRoot, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		for _, pattern := range patterns {
			if matchGlob(filepath.ToSlash(pattern), rel) {
				files[filepath.Clean(p)] = struct{}{}
				break
			}
		}
		return nil
	})
	return files
}

// ScopedFiles returns nil for unscoped exports, otherwise a whitelist.
func ScopedFiles(repoRoot string, config ScopeConfig) map[string]struct{} {
	if !config.IsScoped() {
		return nil
	}

	files := map[string]struct{}{}
	if config.Recent > 0 {
		for p := range FilesFromRecentCommits(repoRoot, config.Recent) {
			files[p] = struct{}{}
		}
	}
	if config.Uncommitted {
		for p := range UncommittedFiles(repoRoot) {
			files[p] = struct{}{}
		}
	}
	for p := range FilesFromGlobPatterns(repoRoot, config.IncludePatterns) {
		files[p] = struct{}{}
	}
	return files
}

func itoa(n int) string {
	if n <= 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
