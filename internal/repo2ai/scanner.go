package repo2ai

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

var defaultPatterns = []string{
	".git/*",
	".git/**/*",
	"__pycache__/*",
	"__pycache__/**/*",
	"*.pyc",
	"*.pyo",
	".DS_Store",
	"Thumbs.db",
	"*.log",
	"*.tmp",
	"*.temp",
	"node_modules/*",
	"node_modules/**/*",
	".venv/*",
	".venv/**/*",
	"venv/*",
	"venv/**/*",
	".env",
	".env.*",
}

var metaPatterns = []string{
	".gitignore",
	".gitattributes",
	"README*",
	"readme*",
	"LICENSE*",
	"license*",
	"CHANGELOG*",
	"changelog*",
	"CONTRIBUTING*",
	"contributing*",
	".github/*",
	".github/**/*",
}

// GitFiles returns tracked files for a Git repository. An empty map means unavailable.
func GitFiles(repoRoot string) map[string]struct{} {
	out, err := runGit(repoRoot, "ls-files")
	if err != nil {
		return map[string]struct{}{}
	}

	files := map[string]struct{}{}
	for _, line := range splitLines(out) {
		files[filepath.Clean(filepath.Join(repoRoot, line))] = struct{}{}
	}
	return files
}

// IsBinaryFile checks the first 1024 bytes for NUL bytes.
func IsBinaryFile(filePath string) bool {
	file, err := os.Open(filePath)
	if err != nil {
		return true
	}
	defer file.Close()

	buf := make([]byte, 1024)
	n, err := file.Read(buf)
	if err != nil && n == 0 {
		return false
	}
	for _, b := range buf[:n] {
		if b == 0 {
			return true
		}
	}
	return false
}

// ScanRepository scans repoPath and returns the files selected for Markdown export.
func ScanRepository(repoPath string, options ScanOptions) (ScanResult, error) {
	repoRoot, err := filepath.Abs(repoPath)
	if err != nil {
		return ScanResult{}, err
	}
	if info, err := os.Stat(repoRoot); err != nil {
		return ScanResult{}, fmt.Errorf("repository path does not exist: %s", repoRoot)
	} else if !info.IsDir() {
		return ScanResult{}, fmt.Errorf("repository path is not a directory: %s", repoRoot)
	}
	if options.MaxFileSize <= 0 {
		options.MaxFileSize = 1024 * 1024
	}

	patterns := append([]string{}, ParseGitignore(filepath.Join(repoRoot, ".gitignore"))...)
	patterns = append(patterns, options.IgnorePatterns...)
	if options.ExcludeMeta {
		patterns = append(patterns, metaPatterns...)
	}
	patterns = append(patterns, defaultPatterns...)

	gitFiles := GitFiles(repoRoot)
	var scopeWhitelist map[string]struct{}
	if options.Scope != nil {
		scopeWhitelist = ScopedFiles(repoRoot, *options.Scope)
	}

	result := ScanResult{RepoRoot: repoRoot}
	err = filepath.WalkDir(repoRoot, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if options.Verbose {
				result.IgnoredFiles = append(result.IgnoredFiles, p)
			}
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		cleanPath := filepath.Clean(p)
		if cleanPath == repoRoot {
			return nil
		}

		if ShouldIgnorePath(cleanPath, repoRoot, patterns) {
			if options.Verbose {
				result.IgnoredFiles = append(result.IgnoredFiles, cleanPath)
			}
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}

		if len(gitFiles) > 0 {
			if _, ok := gitFiles[cleanPath]; !ok {
				if options.Verbose {
					result.IgnoredFiles = append(result.IgnoredFiles, cleanPath)
				}
				return nil
			}
		}
		if scopeWhitelist != nil {
			if _, ok := scopeWhitelist[cleanPath]; !ok {
				if options.Verbose {
					result.IgnoredFiles = append(result.IgnoredFiles, cleanPath)
				}
				return nil
			}
		}

		info, err := d.Info()
		if err != nil {
			if options.Verbose {
				result.IgnoredFiles = append(result.IgnoredFiles, cleanPath)
			}
			return nil
		}
		if info.Size() > options.MaxFileSize || IsBinaryFile(cleanPath) {
			if options.Verbose {
				result.IgnoredFiles = append(result.IgnoredFiles, cleanPath)
			}
			return nil
		}

		data, err := os.ReadFile(cleanPath)
		if err != nil || !utf8.Valid(data) {
			if options.Verbose {
				result.IgnoredFiles = append(result.IgnoredFiles, cleanPath)
			}
			return nil
		}

		result.Files = append(result.Files, RepoFile{
			Path:     cleanPath,
			Content:  string(data),
			Size:     info.Size(),
			Language: LanguageFromPath(cleanPath),
		})
		result.TotalSize += info.Size()
		if options.Verbose {
			result.IncludedFiles = append(result.IncludedFiles, cleanPath)
		}
		return nil
	})
	if err != nil {
		return ScanResult{}, err
	}

	return result, nil
}

// GenerateMarkdown renders scan results in the same structure as the Python repo2ai.
func GenerateMarkdown(scanResult ScanResult) string {
	var lines []string
	repoName := filepath.Base(scanResult.RepoRoot)

	lines = append(lines, "# "+repoName, "")
	lines = append(lines, "## Repository Summary", "")
	lines = append(lines, fmt.Sprintf("- **Files:** %d", len(scanResult.Files)))
	lines = append(lines, fmt.Sprintf("- **Total Size:** %.2f MB", float64(scanResult.TotalSize)/(1024*1024)))
	lines = append(lines, fmt.Sprintf("- **Repository Root:** `%s`", scanResult.RepoRoot), "")
	lines = append(lines, "## File Structure", "")

	dirs := map[string][]string{}
	for _, file := range scanResult.Files {
		rel, _ := filepath.Rel(scanResult.RepoRoot, file.Path)
		dir := filepath.ToSlash(filepath.Dir(rel))
		dirs[dir] = append(dirs[dir], filepath.Base(rel))
	}
	dirNames := make([]string, 0, len(dirs))
	for dir := range dirs {
		dirNames = append(dirNames, dir)
	}
	sort.Strings(dirNames)
	for _, dir := range dirNames {
		if dir == "." {
			lines = append(lines, "### Root Directory")
		} else {
			lines = append(lines, "### "+dir+"/")
		}
		lines = append(lines, "")
		sort.Strings(dirs[dir])
		for _, filename := range dirs[dir] {
			lines = append(lines, "- "+filename)
		}
		lines = append(lines, "")
	}

	lines = append(lines, "## File Contents", "")
	sort.Slice(scanResult.Files, func(i, j int) bool {
		return scanResult.Files[i].Path < scanResult.Files[j].Path
	})
	for _, file := range scanResult.Files {
		rel, _ := filepath.Rel(scanResult.RepoRoot, file.Path)
		rel = filepath.ToSlash(rel)
		lines = append(lines, "### "+rel, "")
		lines = append(lines, fmt.Sprintf("**Size:** %d bytes", file.Size))
		if file.Language != "" {
			lines = append(lines, "**Language:** "+file.Language)
		}
		lines = append(lines, "")
		if file.Language != "" {
			lines = append(lines, "```"+file.Language)
		} else {
			lines = append(lines, "```")
		}
		lines = append(lines, file.Content)
		lines = append(lines, "```", "")
	}

	return strings.Join(lines, "\n")
}
