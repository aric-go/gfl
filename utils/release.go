package utils

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// CollectCommitsBetween returns the subject lines of commits in the range
// <from>..<to> (exclusive of from, inclusive of to), excluding merge commits.
// If fromTag is empty or the range cannot be resolved (e.g. the previous tag
// does not exist locally), it falls back to the most recent commits reachable
// from <to>. Returns nil if git is unavailable or the command fails.
func CollectCommitsBetween(fromTag, toTag string) []string {
	var cmd *exec.Cmd
	if fromTag != "" {
		cmd = exec.Command("git", "log", fromTag+".."+toTag, "--pretty=format:%s", "--no-merges")
	} else {
		cmd = exec.Command("git", "log", toTag, "--pretty=format:%s", "--no-merges", "-n", "30")
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil && fromTag != "" {
		// Previous tag missing locally — fall back to recent commits up to toTag
		cmd = exec.Command("git", "log", toTag, "--pretty=format:%s", "--no-merges", "-n", "30")
		out.Reset()
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil {
			return nil
		}
	} else if err != nil {
		return nil
	}

	var commits []string
	for _, line := range strings.Split(out.String(), "\n") {
		if subject := strings.TrimSpace(line); subject != "" {
			commits = append(commits, subject)
		}
	}
	return commits
}

// BuildReleaseNotes formats commit subjects into Markdown release notes.
// It mirrors the spirit of `gh release create --generate-notes` for platforms
// (GitLab) whose CLI lacks an equivalent flag. When there are no commits, it
// falls back to a minimal "Release <version>" note.
func BuildReleaseNotes(version string, commits []string) string {
	if len(commits) == 0 {
		return fmt.Sprintf("Release %s", version)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", version)
	for _, subject := range commits {
		fmt.Fprintf(&b, "- %s\n", subject)
	}
	b.WriteString("\n_Powered by [gfl](https://github.com/aric-go/gfl) 🚀_")
	return b.String()
}

// GetLatestReleaseBranch generates the latest release branch name based on the current version.
// This function follows the GFL convention where release branches are named in the format
// "releases/release-{version}" where {version} is the latest semantic version tag.
//
// Returns:
//   - string: The release branch name in format "releases/release-vX.Y.Z"
//
// Examples:
//   - If latest version is "v1.2.3" → returns "releases/release-v1.2.3"
//   - If latest version is "v2.0.0" → returns "releases/release-v2.0.0"
//
// Usage:
//   - Used by release command to determine the target release branch
//   - Used by tag command to locate the appropriate release branch
func GetLatestReleaseBranch() string {
	version := GetLatestVersion()
	return "releases/release-" + version
}
