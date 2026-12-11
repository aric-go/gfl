package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"gfl/utils"
	gflstrings "gfl/utils/strings"

	"github.com/spf13/cobra"
)

var (
	squashMessage string
	squashEdit    bool
	squashNoPush  bool
)

// squashCmd combines all commits from a given commit (inclusive) to HEAD into
// a single commit, then force pushes the current branch with --force-with-lease.
var squashCmd = &cobra.Command{
	Use:     "squash <commit>",
	Aliases: []string{"sq"},
	Short:   "Squash commits into one and force push (alias: sq)",
	Long:    "Squash all commits from <commit> (inclusive) to HEAD into a single commit, then force push with --force-with-lease.",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runSquash(cmd, args[0])
	},
}

func init() {
	rootCmd.AddCommand(squashCmd)

	squashCmd.Flags().StringVarP(&squashMessage, "message", "m", "", "Message for the squashed commit")
	squashCmd.Flags().BoolVar(&squashEdit, "edit", false, "Edit the combined commit message interactively")
	squashCmd.Flags().BoolVar(&squashNoPush, "no-push", false, "Squash locally without force pushing")
}

// gitOutput runs a git command and returns its trimmed stdout.
func gitOutput(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// createSequenceEditor writes a temporary GIT_SEQUENCE_EDITOR script.
// It keeps the first commit as-is and rewrites every following "pick" line to
// "fixup" (or "squash" when the user wants to edit the combined message).
func createSequenceEditor(combineMessages bool) (string, func(), error) {
	replacement := "fixup"
	if combineMessages {
		replacement = "squash"
	}

	content := fmt.Sprintf(`#!/bin/sh
# gfl squash: keep the first commit, rewrite the rest as %s
awk '
  BEGIN { seen = 0 }
  /^(pick|p) / {
    if (seen == 1) { sub(/^(pick|p) /, "%s ") }
    seen = 1
  }
  { print }
' "$1" > "$1.gfl.tmp" && mv "$1.gfl.tmp" "$1"
`, replacement, replacement)

	file, err := os.CreateTemp("", "gfl-squash-seq-*.sh")
	if err != nil {
		return "", nil, err
	}
	path := file.Name()

	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := os.Chmod(path, 0700); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}

	return path, func() { _ = os.Remove(path) }, nil
}

func runSquash(cmd *cobra.Command, revision string) {
	if squashEdit && squashMessage != "" {
		utils.Error(gflstrings.GetPath("squash.edit_message_conflict"))
		return
	}

	// Preflight: must be a git repository with a clean working tree.
	if _, err := gitOutput("rev-parse", "--git-dir"); err != nil {
		utils.Error(gflstrings.GetPath("squash.not_git_repo"))
		return
	}
	status, err := gitOutput("status", "--porcelain")
	if err != nil {
		utils.Error(gflstrings.GetPath("squash.status_failed", err))
		return
	}
	if status != "" {
		utils.Error(gflstrings.GetPath("squash.dirty"))
		return
	}
	if rebaseInProgress() {
		utils.Error(gflstrings.GetPath("squash.rebase_in_progress"))
		return
	}

	// Resolve and validate the target commit.
	commit, err := gitOutput("rev-parse", "--verify", revision+"^{commit}")
	if err != nil {
		utils.Error(gflstrings.GetPath("squash.invalid_commit", revision))
		return
	}
	if err := exec.Command("git", "merge-base", "--is-ancestor", commit, "HEAD").Run(); err != nil {
		utils.Error(gflstrings.GetPath("squash.not_ancestor", revision))
		return
	}

	ahead, err := gitOutput("rev-list", "--count", commit+"..HEAD")
	if err != nil {
		utils.Error(gflstrings.GetPath("squash.count_failed", err))
		return
	}
	n, err := strconv.Atoi(ahead)
	if err != nil {
		utils.Error(gflstrings.GetPath("squash.count_failed", err))
		return
	}
	total := n + 1
	if total <= 1 {
		utils.Warning(gflstrings.GetPath("squash.only_one"))
		return
	}

	branch, err := gitOutput("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		utils.Error(gflstrings.GetPath("squash.current_branch_error", err))
		return
	}
	if branch == "HEAD" {
		utils.Error(gflstrings.GetPath("squash.detached"))
		return
	}

	// A force push needs an upstream; otherwise --force-with-lease has no target.
	if !squashNoPush {
		if _, err := gitOutput("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); err != nil {
			utils.Error(gflstrings.GetPath("squash.no_upstream", branch))
			return
		}
	}

	confirm, _ := cmd.Flags().GetBool("confirm")
	if !confirm {
		fmt.Print(gflstrings.GetPath("squash.confirm", total, branch))
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))
		if answer != "y" && answer != "yes" {
			utils.Info(gflstrings.GetPath("squash.cancelled"))
			return
		}
	}

	// Use --root when the target commit is the initial commit (no parent).
	base := commit + "~"
	if _, err := gitOutput("rev-parse", "--verify", commit+"^"); err != nil {
		base = "--root"
	}

	seqEditor, cleanup, err := createSequenceEditor(squashEdit)
	if err != nil {
		utils.Error(gflstrings.GetPath("squash.editor_error", err))
		return
	}
	defer cleanup()

	utils.Info(gflstrings.GetPath("squash.rebasing", total))
	rebaseErr := utils.RunCommandInteractive("git", []string{"rebase", "-i", base}, "GIT_SEQUENCE_EDITOR="+seqEditor)
	if rebaseFailed(rebaseErr) {
		utils.Error(gflstrings.GetPath("squash.rebase_failed", rebaseErr))
		return
	}

	if squashMessage != "" {
		if err := utils.RunCommandInteractive("git", []string{"commit", "--amend", "-m", squashMessage}); err != nil {
			utils.Error(gflstrings.GetPath("squash.amend_failed", err))
			return
		}
	}

	head, _ := gitOutput("log", "-1", "--oneline")
	utils.Success(gflstrings.GetPath("squash.local_success", head))

	if squashNoPush {
		utils.Info(gflstrings.GetPath("squash.skip_push"))
		return
	}

	utils.Info(gflstrings.GetPath("squash.pushing", branch))
	if err := utils.RunCommandInteractive("git", []string{"push", "--force-with-lease"}); err != nil {
		utils.Error(gflstrings.GetPath("squash.push_failed", err))
		return
	}
	utils.Success(gflstrings.GetPath("squash.success"))
}

// rebaseInProgress detects an existing interactive/apply rebase so this
// command never touches a rebase the user started themselves.
func rebaseInProgress() bool {
	for _, name := range []string{"rebase-merge", "rebase-apply"} {
		dir, err := gitOutput("rev-parse", "--git-path", name)
		if err != nil {
			continue
		}
		if _, statErr := os.Stat(dir); statErr == nil {
			return true
		}
	}
	return false
}

// rebaseFailed aborts a partial rebase so the worktree is never left in a
// confusing intermediate state, and reports whether the command failed.
func rebaseFailed(err error) bool {
	if err == nil {
		return false
	}
	// Best-effort cleanup; harmless when no rebase is in progress.
	_ = exec.Command("git", "rebase", "--abort").Run()
	return true
}
