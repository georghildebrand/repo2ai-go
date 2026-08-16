package repo2ai

import (
	"path/filepath"
	"strings"
)

var extensionLanguages = map[string]string{
	".py":            "python",
	".js":            "javascript",
	".ts":            "typescript",
	".jsx":           "jsx",
	".tsx":           "tsx",
	".html":          "html",
	".css":           "css",
	".scss":          "scss",
	".sass":          "sass",
	".less":          "less",
	".java":          "java",
	".cpp":           "cpp",
	".c":             "c",
	".h":             "c",
	".hpp":           "cpp",
	".cs":            "csharp",
	".php":           "php",
	".rb":            "ruby",
	".go":            "go",
	".rs":            "rust",
	".kt":            "kotlin",
	".swift":         "swift",
	".scala":         "scala",
	".sh":            "bash",
	".bash":          "bash",
	".zsh":           "zsh",
	".fish":          "fish",
	".ps1":           "powershell",
	".sql":           "sql",
	".json":          "json",
	".xml":           "xml",
	".yaml":          "yaml",
	".yml":           "yaml",
	".toml":          "toml",
	".ini":           "ini",
	".cfg":           "ini",
	".conf":          "ini",
	".md":            "markdown",
	".txt":           "text",
	".log":           "text",
	".dockerfile":    "dockerfile",
	".gitignore":     "gitignore",
	".gitattributes": "gitattributes",
}

// LanguageFromPath determines Markdown code fence language from a file path.
func LanguageFromPath(filePath string) string {
	name := strings.ToLower(filepath.Base(filePath))
	switch {
	case name == "dockerfile":
		return "dockerfile"
	case name == "makefile":
		return "makefile"
	case strings.HasPrefix(name, "readme"):
		return "markdown"
	}

	return extensionLanguages[suffix(name)]
}

// suffix mirrors Python's Path.suffix: a leading dot is part of the stem,
// so dotfiles like .gitignore have no suffix.
func suffix(name string) string {
	i := strings.LastIndex(name, ".")
	if i <= 0 || i == len(name)-1 {
		return ""
	}
	return name[i:]
}
