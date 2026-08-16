package main

import "testing"

func TestExtractPROption(t *testing.T) {
	pr, target, args := extractPROption([]string{".", "--pr-review", "develop", "--stdout"})
	if !pr || target != "develop" || len(args) != 2 || args[0] != "." || args[1] != "--stdout" {
		t.Fatalf("unexpected parse: pr=%v target=%q args=%#v", pr, target, args)
	}

	pr, target, args = extractPROption([]string{".", "--pr-review", "--stdout"})
	if !pr || target != "" || len(args) != 2 || args[0] != "." || args[1] != "--stdout" {
		t.Fatalf("unexpected auto parse: pr=%v target=%q args=%#v", pr, target, args)
	}
}

func TestSplitFlagArgsAllowsFlagsAfterPath(t *testing.T) {
	flags, path, err := splitFlagArgs([]string{".", "--output", "docs.md", "--stdout"})
	if err != nil {
		t.Fatal(err)
	}
	if path != "." {
		t.Fatalf("path = %q, want .", path)
	}
	want := []string{"--output", "docs.md", "--stdout"}
	if len(flags) != len(want) {
		t.Fatalf("flags = %#v, want %#v", flags, want)
	}
	for i := range want {
		if flags[i] != want[i] {
			t.Fatalf("flags = %#v, want %#v", flags, want)
		}
	}
}

func TestBuildScope(t *testing.T) {
	if got := buildScope(0, false, nil); got != nil {
		t.Fatalf("empty scope = %#v, want nil", got)
	}
	got := buildScope(2, true, []string{"*.go"})
	if got == nil || got.Recent != 2 || !got.Uncommitted || len(got.IncludePatterns) != 1 {
		t.Fatalf("unexpected scope: %#v", got)
	}
}
