package utils

import (
	"strings"
	"testing"
)

func TestBuildReleaseNotes(t *testing.T) {
	t.Run("formats commits into markdown", func(t *testing.T) {
		commits := []string{"feat: add login", "fix: patch header", "chore: bump deps"}
		got := BuildReleaseNotes("v1.2.3", commits)

		if !strings.Contains(got, "## v1.2.3") {
			t.Errorf("missing version heading: %q", got)
		}
		for _, c := range commits {
			if !strings.Contains(got, "- "+c) {
				t.Errorf("missing commit %q in notes: %q", c, got)
			}
		}
		if !strings.Contains(got, "gfl") {
			t.Errorf("missing gfl footer: %q", got)
		}
	})

	t.Run("falls back when no commits", func(t *testing.T) {
		got := BuildReleaseNotes("v1.2.3", nil)
		want := "Release v1.2.3"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("falls back with empty slice", func(t *testing.T) {
		got := BuildReleaseNotes("v2.0.0", []string{})
		if got != "Release v2.0.0" {
			t.Errorf("got %q, want fallback", got)
		}
	})
}
