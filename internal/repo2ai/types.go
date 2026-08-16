package repo2ai

// RepoFile represents one repository file included in the export.
type RepoFile struct {
	Path     string
	Content  string
	Size     int64
	Language string
}

// ScanResult contains all files selected for export plus optional verbose lists.
type ScanResult struct {
	Files         []RepoFile
	RepoRoot      string
	TotalSize     int64
	IgnoredFiles  []string
	IncludedFiles []string
}

// ScopeConfig limits exports to recent commits, uncommitted changes, or globs.
type ScopeConfig struct {
	Recent          int
	Uncommitted     bool
	IncludePatterns []string
}

// IsScoped reports whether any scope option is active.
func (c ScopeConfig) IsScoped() bool {
	return c.Recent > 0 || c.Uncommitted || len(c.IncludePatterns) > 0
}

// ScanOptions configures repository scanning.
type ScanOptions struct {
	IgnorePatterns []string
	ExcludeMeta    bool
	MaxFileSize    int64
	Verbose        bool
	Scope          *ScopeConfig
}

// PRContext is the Git context needed for AI code review.
type PRContext struct {
	CurrentBranch string
	TargetBranch  string
	Diff          string
	ChangedFiles  []string
	CommitCount   int
}
