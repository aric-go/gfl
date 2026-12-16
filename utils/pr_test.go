package utils

import (
	"net/url"
	"testing"
)

func TestGitlabMrUrlWithDetails(t *testing.T) {
	t.Run("encodes source target title and body", func(t *testing.T) {
		got := gitlabMrUrlWithDetails(
			"gitlab.example.com", "group/project", "dev", "release/1.0",
			"chore: sync main to dev", "line one\nline two",
		)

		u, err := url.Parse(got)
		if err != nil {
			t.Fatalf("parse url: %v", err)
		}
		if u.Scheme != "https" {
			t.Errorf("scheme = %q, want https", u.Scheme)
		}
		if u.Host != "gitlab.example.com" {
			t.Errorf("host = %q, want gitlab.example.com", u.Host)
		}
		if u.Path != "/group/project/-/merge_requests/new" {
			t.Errorf("path = %q, want /group/project/-/merge_requests/new", u.Path)
		}

		q := u.Query()
		want := map[string]string{
			"merge_request[source_branch]": "release/1.0",
			"merge_request[target_branch]": "dev",
			"merge_request[title]":         "chore: sync main to dev",
			"merge_request[description]":   "line one\nline two",
		}
		for key, val := range want {
			if q.Get(key) != val {
				t.Errorf("query %q = %q, want %q", key, q.Get(key), val)
			}
		}
	})

	t.Run("omits title and body when empty", func(t *testing.T) {
		got := gitlabMrUrlWithDetails("gitlab.com", "a/b", "dev", "main", "", "")

		u, err := url.Parse(got)
		if err != nil {
			t.Fatalf("parse url: %v", err)
		}
		q := u.Query()
		if _, ok := q["merge_request[title]"]; ok {
			t.Error("title should be omitted when empty")
		}
		if _, ok := q["merge_request[description]"]; ok {
			t.Error("description should be omitted when empty")
		}
		if q.Get("merge_request[source_branch]") != "main" {
			t.Errorf("source = %q, want main", q.Get("merge_request[source_branch]"))
		}
		if q.Get("merge_request[target_branch]") != "dev" {
			t.Errorf("target = %q, want dev", q.Get("merge_request[target_branch]"))
		}
	})

	t.Run("gitlabMrUrl has no title or body", func(t *testing.T) {
		got := gitlabMrUrl("gitlab.com", "a/b", "dev", "main")
		u, err := url.Parse(got)
		if err != nil {
			t.Fatalf("parse url: %v", err)
		}
		q := u.Query()
		if _, ok := q["merge_request[title]"]; ok {
			t.Error("legacy gitlabMrUrl should not set title")
		}
		if _, ok := q["merge_request[description]"]; ok {
			t.Error("legacy gitlabMrUrl should not set description")
		}
	})
}

func TestGlabMrCreateArgs(t *testing.T) {
	t.Run("builds full glab mr create args", func(t *testing.T) {
		got := GlabMrCreateArgs("dev", "main", "chore: sync main to dev", "sync body")
		want := []string{
			"mr", "create",
			"--source-branch", "main",
			"--target-branch", "dev",
			"--title", "chore: sync main to dev",
			"--description", "sync body",
			"--push=false", "--yes",
		}
		assertArgsEqual(t, got, want)
	})

	t.Run("omits title and description when empty", func(t *testing.T) {
		got := GlabMrCreateArgs("develop", "release/1.0", "", "")
		want := []string{
			"mr", "create",
			"--source-branch", "release/1.0",
			"--target-branch", "develop",
			"--push=false", "--yes",
		}
		assertArgsEqual(t, got, want)
	})
}

func assertArgsEqual(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("args length = %d, want %d; got %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("args[%d] = %q, want %q (full: %v)", i, got[i], want[i], got)
		}
	}
}
