package repo2ai

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// ParseGitignore reads non-empty, non-comment patterns from a .gitignore file.
func ParseGitignore(gitignorePath string) []string {
	file, err := os.Open(gitignorePath)
	if err != nil {
		return nil
	}
	defer file.Close()

	var patterns []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			patterns = append(patterns, line)
		}
	}
	return patterns
}

// ShouldIgnorePath checks a path against repo2ai ignore patterns.
func ShouldIgnorePath(filePath, repoRoot string, patterns []string) bool {
	rel, err := filepath.Rel(repoRoot, filePath)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	name := path.Base(rel)

	for _, pattern := range patterns {
		pattern = strings.TrimSpace(filepath.ToSlash(pattern))
		if pattern == "" {
			continue
		}

		if strings.HasSuffix(pattern, "/") {
			dir := strings.TrimSuffix(pattern, "/")
			if rel == dir || strings.HasPrefix(rel, dir+"/") || strings.Contains(rel, "/"+dir+"/") {
				return true
			}
			continue
		}

		if matchGlob(pattern, rel) || matchFnmatch(pattern, rel) || matchGlob(pattern, name) {
			return true
		}
	}

	return false
}

func matchFnmatch(pattern, value string) bool {
	re := regexp.QuoteMeta(pattern)
	re = strings.ReplaceAll(re, `\*`, `.*`)
	re = strings.ReplaceAll(re, `\?`, `.`)
	ok, _ := regexp.MatchString("^"+re+"$", value)
	return ok
}

func matchGlob(pattern, value string) bool {
	if pattern == value {
		return true
	}
	if ok, _ := path.Match(pattern, value); ok {
		return true
	}
	if !strings.Contains(pattern, "**") {
		return false
	}

	re := regexp.QuoteMeta(pattern)
	re = strings.ReplaceAll(re, `\*\*/`, `(?:.*/)?`)
	re = strings.ReplaceAll(re, `\*\*`, `.*`)
	re = strings.ReplaceAll(re, `\*`, `[^/]*`)
	re = strings.ReplaceAll(re, `\?`, `[^/]`)
	ok, _ := regexp.MatchString("^"+re+"$", value)
	return ok
}
