package utils

import (
	"fmt"
	"os/exec"
	"strings"

	str "gfl/utils/strings"
)

// IsGitRepository reports whether the current directory is inside a Git work tree.
func IsGitRepository() bool {
	out, err := exec.Command("git", "rev-parse", "--is-inside-work-tree").Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// CreateAndPushBranch makes the dev branch exist both locally and on the
// remote, without switching the working tree. If the local branch is missing
// it is created from the latest origin/<production>; then the local branch is
// pushed to origin with upstream tracking. Failures are returned to the caller.
func CreateAndPushBranch(branch, production string) error {
	_, err := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+branch).Output()
	localExists := err == nil

	if !localExists {
		// Refresh the production ref so the new branch is based on the latest
		// remote production state.
		if err := RunCommandWithArgs("git", []string{"fetch", "origin", production}, str.GetPath("setup.fetching_production")); err != nil {
			return fmt.Errorf(str.GetPath("setup.fetch_production_error"), production, err)
		}
		base := "refs/remotes/origin/" + production
		if err := RunCommandWithArgs("git", []string{"branch", branch, base}, fmt.Sprintf(str.GetPath("setup.creating_local_branch"), branch, production)); err != nil {
			return fmt.Errorf(str.GetPath("setup.create_local_branch_error"), branch, err)
		}
	}

	if err := RunCommandWithArgs("git", []string{"push", "-u", "origin", branch}, fmt.Sprintf(str.GetPath("setup.pushing_branch"), branch)); err != nil {
		return fmt.Errorf(str.GetPath("setup.push_branch_error"), branch, err)
	}
	return nil
}

// SetDefaultBranch configures the given branch as the remote repository's
// default branch via the platform CLI. Sequence:
//  1. local helper: init.defaultBranch
//  2. create the local branch from production (if missing) and push it to origin
//  3. update origin/HEAD to point at the now-existing remote branch
//  4. set the remote default branch via the platform CLI
//
// A platform cannot default to a branch that does not exist, so steps 2-3 must
// precede step 4. A missing CLI or failed platform call is a hard error, so
// setup never reports success when the remote was left unchanged.
func SetDefaultBranch(branch, production string) error {
	if err := RunCommandWithArgs("git", []string{"config", "init.defaultBranch", branch}, str.GetPath("setup.setting_default_local")); err != nil {
		return err
	}

	if err := CreateAndPushBranch(branch, production); err != nil {
		return err
	}

	if err := RunCommandWithArgs("git", []string{"remote", "set-head", "origin", branch}, str.GetPath("setup.setting_default_head")); err != nil {
		Warningf(str.GetPath("setup.set_default_head_warning"), err)
	}

	platform := GetPlatform()
	switch platform {
	case "github":
		if !IsCommandAvailable("gh") {
			return fmt.Errorf("%s", str.GetPath("setup.gh_not_available"))
		}
		if err := RunCommandWithArgs("gh", []string{"repo", "edit", "--default-branch", branch}, str.GetPath("setup.setting_default_remote")); err != nil {
			return fmt.Errorf(str.GetPath("setup.set_default_remote_error"), err)
		}
	case "gitlab":
		if !IsCommandAvailable("glab") {
			return fmt.Errorf("%s", str.GetPath("setup.glab_not_available"))
		}
		if err := RunCommandWithArgs("glab", []string{"api", "-X", "PUT", "projects/:id", "-f", "default_branch=" + branch}, str.GetPath("setup.setting_default_remote")); err != nil {
			return fmt.Errorf(str.GetPath("setup.set_default_remote_error"), err)
		}
	default:
		return fmt.Errorf("%s", str.GetPath("setup.unsupported_platform"), platform)
	}

	return nil
}
