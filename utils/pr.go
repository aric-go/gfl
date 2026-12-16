package utils

import (
	"fmt"
	"net/url"
	"os/exec"
	"strings"

	"github.com/afeiship/go-gitinfo"
	"github.com/pkg/browser"
)

// gitlabMrUrl builds the GitLab "new merge request" URL using net/url to
// properly encode params (brackets become %5B/%5D, branch "/" becomes %2F).
func gitlabMrUrl(host, repo, base, head string) string {
	return gitlabMrUrlWithDetails(host, repo, base, head, "", "")
}

// gitlabMrUrlWithDetails builds a GitLab "new merge request" URL with optional
// prefilled title and description, used by the pr command's GitLab MR link.
func gitlabMrUrlWithDetails(host, repo, base, head, title, body string) string {
	u := url.URL{
		Scheme: "https",
		Host:   host,
		Path:   fmt.Sprintf("/%s/-/merge_requests/new", repo),
	}
	q := url.Values{}
	q.Set("merge_request[source_branch]", head)
	q.Set("merge_request[target_branch]", base)
	if title != "" {
		q.Set("merge_request[title]", title)
	}
	if body != "" {
		q.Set("merge_request[description]", body)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// GlabMrCreateArgs builds the argument list for `glab mr create`.
//
//   - head (production branch) is the MR source: the branch being merged from
//   - base (dev branch) is the MR target: the branch being merged into
//   - --push=false makes glab use the already-fetched remote source branch
//     instead of pushing the current local branch
//   - --yes skips the interactive confirmation so the MR is created directly,
//     mirroring the GitHub `gh pr create` path used by the sync command
//
// Empty title/description flags are omitted so glab falls back to its defaults
// rather than receiving an empty string.
func GlabMrCreateArgs(base, head, title, body string) []string {
	args := []string{
		"mr", "create",
		"--source-branch", head,
		"--target-branch", base,
	}
	if title != "" {
		args = append(args, "--title", title)
	}
	if body != "" {
		args = append(args, "--description", body)
	}
	args = append(args, "--push=false", "--yes")
	return args
}

// CreatePr creates a Pull Request / Merge Request by opening the creation
// page in the default browser, based on the configured platform.
//
// GitHub URL pattern:
//
//	https://github.com/{owner}/{repo}/compare/{base}...{head}?expand=1
//
// GitLab URL pattern (host taken from the remote URL, so self-hosted
// instances are supported):
//
//	https://{host}/{owner}/{repo}/-/merge_requests/new?merge_request[source_branch]={head}&merge_request[target_branch]={base}
//
// Parameters:
//   - base: The target branch to merge into (e.g., "main", "develop")
//   - head: The source branch containing changes (e.g., "feature/aric/user-auth")
//
// Side Effects:
//   - Opens the default browser with the PR/MR creation URL
//   - Logs success or error messages
//   - Does not create the PR automatically (user must complete manually)
func CreatePr(base string, head string) {
	parsed, err := getRemoteInfo()
	if err != nil {
		Errorf("Failed to get repository information: %v", err)
		return
	}

	var prUrl string
	switch GetPlatform() {
	case "gitlab":
		prUrl = gitlabMrUrl(parsed.Hostname, parsed.RepoName, base, head)
	default:
		// Example: https://github.com/owner/repo/compare/base...head?expand=1
		prUrl = fmt.Sprintf("https://%s/%s/compare/%s...%s?expand=1",
			parsed.Hostname, parsed.RepoName, base, head)
	}

	// Open the URL in the default browser
	err = browser.OpenURL(prUrl)
	if err != nil {
		Errorf("Failed to open browser: %v", err)
		Infof("Please manually open this URL: %s", prUrl)
	} else {
		Infof("Opened PR creation page: %s", prUrl)
	}
}

// getRemoteInfo parses the remote origin URL using go-gitinfo, returning
// the normalized hostname and "owner/repo" identifier.
func getRemoteInfo() (*gitinfo.GitUrl, error) {
	cmd := exec.Command("git", "config", "--get", "remote.origin.url")
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get repository URL: %w", err)
	}
	return gitinfo.ParseGitUrl(strings.TrimSpace(string(raw)))
}

// GetPlatform returns the configured remote hosting platform.
// Valid values are "github" and "gitlab". Any other value (including an
// empty one, though config defaults to "github") falls back to "github"
// with a warning.
func GetPlatform() string {
	platform := "github"
	if config := ReadConfig(); config != nil && config.Platform != "" {
		platform = config.Platform
	}
	if platform != "github" && platform != "gitlab" {
		Warningf("Invalid platform '%s', falling back to 'github' (supported: github, gitlab)", platform)
		return "github"
	}
	return platform
}

// GetPrListUrl returns the URL of the pull request / merge request list page
// for the current repository, based on the configured platform. For GitLab
// the host is taken from the remote URL (supports self-hosted instances).
func GetPrListUrl(repo string) string {
	if GetPlatform() == "gitlab" {
		if parsed, err := getRemoteInfo(); err == nil {
			return fmt.Sprintf("https://%s/%s/-/merge_requests", parsed.Hostname, repo)
		}
	}
	return fmt.Sprintf("https://github.com/%s/pulls", repo)
}

// SyncProductionToDev synchronizes the production branch with the development branch.
// This function performs a complete sync operation to ensure the development branch
// contains all changes from the production branch, typically done before starting
// new development cycles.
//
// Process Overview:
//  1. Verify working directory is clean
//  2. Save current branch for later restoration
//  3. Fetch latest changes from remote
//  4. Switch to development branch
//  5. Update development branch with remote changes
//  6. Merge production branch into development branch
//  7. Push synchronized development branch to remote
//  8. Restore original branch
//
// Parameters:
//   - productionBranch: The production branch name (e.g., "main", "master")
//   - devBranch: The development branch name (e.g., "develop", "dev")
//
// Returns:
//   - bool: true if synchronization succeeded, false otherwise
//
// Safety Features:
//   - Checks for clean working directory before starting
//   - Automatically rolls back to original branch on failure
//   - Provides detailed error reporting
//   - Only shows important command output to reduce noise
func SyncProductionToDev(productionBranch, devBranch string) bool {
	Infof("Syncing production branch '%s' to development branch '%s'...", productionBranch, devBranch)

	// Step 1: Ensure working directory is clean before starting sync
	if !isWorkingDirectoryClean() {
		Errorf("Working directory is not clean. Please commit or stash your changes first.")
		return false
	}

	// Step 2: Save current branch for restoration after sync
	currentBranch, err := GetCurrentBranch()
	if err != nil {
		Errorf("Failed to get current branch: %v", err)
		return false
	}

	// Step 3: Define the sequence of Git commands for synchronization
	commands := [][]string{
		{"git", "fetch", "origin"},                     // Fetch latest remote changes
		{"git", "checkout", devBranch},                 // Switch to development branch
		{"git", "pull", "origin", devBranch},           // Update development branch
		{"git", "merge", "origin/" + productionBranch}, // Merge production into development
		{"git", "push", "origin", devBranch},           // Push synchronized development branch
	}

	// Step 4: Execute each command with error handling and rollback capability
	for i, cmd := range commands {
		Infof("Executing: %s", strings.Join(cmd, " "))
		output, err := exec.Command(cmd[0], cmd[1:]...).CombinedOutput()

		if err != nil {
			Errorf("Command execution failed: %v", err)
			Errorf("Error output: %s", string(output))

			// Attempt to rollback to original branch on failure
			Warningf("Attempting to rollback to original branch '%s'...", currentBranch)
			if i > 0 { // Only rollback if we've already switched branches
				rollbackCmd := exec.Command("git", "checkout", currentBranch)
				rollbackCmd.CombinedOutput() // Ignore rollback errors to avoid masking original error
			}
			return false
		}

		// Display important output only (filter out noise)
		if len(output) > 0 {
			outputStr := string(output)
			if containsImportantOutput(outputStr) {
				Infof("Output: %s", outputStr)
			}
		}
	}

	Successf("Successfully synchronized %s to %s", productionBranch, devBranch)
	return true
}

// isWorkingDirectoryClean checks if the Git working directory has no uncommitted changes.
// This function uses 'git status --porcelain' to determine if there are any pending changes.
//
// Returns:
//   - bool: true if working directory is clean, false otherwise
//
// Method:
//   - Uses --porcelain format for machine-readable output
//   - Empty output indicates no pending changes
//   - Any output (staged or unstaged) indicates a dirty working directory
//
// This check ensures safe branch switching and synchronization operations.
func isWorkingDirectoryClean() bool {
	output, err := exec.Command("git", "status", "--porcelain").CombinedOutput()
	if err != nil {
		// If git command fails, assume working directory is not clean
		return false
	}

	// Trim whitespace and check if output is empty
	return len(strings.TrimSpace(string(output))) == 0
}

// containsImportantOutput filters Git command output to show only relevant information.
// This function reduces noise by filtering out verbose Git messages that don't
// require user attention.
//
// Parameters:
//   - output: The Git command output string
//
// Returns:
//   - bool: true if output contains important information worth displaying
//
// Important output includes:
//   - Merge messages
//   - File change notifications
//   - Fast-forward updates
//   - "Already up to date" messages
func containsImportantOutput(output string) bool {
	return strings.Contains(output, "Already up to date") ||
		strings.Contains(output, "Fast-forward") ||
		strings.Contains(output, "Merge") ||
		strings.Contains(output, "file changed") ||
		strings.Contains(output, "insertion") ||
		strings.Contains(output, "deletion")
}
