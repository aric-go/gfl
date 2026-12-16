package cmd

import (
	"fmt"
	"gfl/utils"
	str "gfl/utils/strings"
	"time"

	"github.com/spf13/cobra"
)

var syncTitle string
var syncBody string

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync production branch back to dev branch via PR", // Will be updated after strings load
	Run: func(cmd *cobra.Command, args []string) {
		config := utils.ReadConfig()

		if config == nil {
			return
		}

		// Check if production branch and dev branch are the same
		if config.ProductionBranch == config.DevBaseBranch {
			utils.Errorf(str.GetPath("sync.same_branch_error"))
			return
		}

		// Sync remote branches first to ensure we have latest info
		if err := utils.RunCommandWithSpin("git fetch origin", str.GetPath("sync.syncing")); err != nil {
			utils.Errorf(str.GetPath("sync.sync_error"), err)
			return
		}

		// Check if remote branches exist
		remoteBranches, err := utils.GetRemoteBranches()
		if err != nil {
			utils.Errorf(str.GetPath("sync.sync_error"), err)
			return
		}

		baseBranch := "origin/" + config.DevBaseBranch
		headBranch := "origin/" + config.ProductionBranch

		baseExists := false
		headExists := false
		for _, branch := range remoteBranches {
			if branch == baseBranch {
				baseExists = true
			}
			if branch == headBranch {
				headExists = true
			}
		}

		if !baseExists {
			utils.Errorf(str.GetPath("sync.base_branch_not_exist"), config.DevBaseBranch)
			return
		}

		if !headExists {
			utils.Errorf(str.GetPath("sync.head_branch_not_exist"), config.ProductionBranch)
			return
		}

		// Set default PR title if not provided
		prTitle := syncTitle
		if prTitle == "" {
			now := time.Now()
			prTitle = fmt.Sprintf("chore: sync %s to %s (%s)", config.ProductionBranch, config.DevBaseBranch, now.Format("2006-01-02 Mon 15:04"))
		}

		// Set default PR body if not provided
		prBody := syncBody
		if prBody == "" {
			prBody = fmt.Sprintf("✨ Automated sync from `%s` to `%s`.\n\n_Powered by [gfl](https://github.com/aric-go/gfl) 🚀_", config.ProductionBranch, config.DevBaseBranch)
		}

		// Branch by platform: GitHub creates the PR via gh CLI,
		// GitLab creates the MR via glab CLI (both are automatic).
		if utils.GetPlatform() == "gitlab" {
			if err := utils.RunCommandWithArgs("glab", utils.GlabMrCreateArgs(config.DevBaseBranch, config.ProductionBranch, prTitle, prBody), str.GetPath("sync.creating_mr")); err != nil {
				utils.Errorf(str.GetPath("sync.create_mr_error"), err)
				return
			}
			utils.Successf(str.GetPath("sync.gitlab_success"), config.ProductionBranch, config.DevBaseBranch)
			return
		}

		// Create PR using gh CLI with remote branches
		// GitHub PR automatically uses remote branches for both base and head
		prArgs := []string{
			"pr", "create",
			"--base", config.DevBaseBranch,
			"--head", config.ProductionBranch,
			"--title", prTitle,
			"--body", prBody,
		}

		if err := utils.RunCommandWithArgs("gh", prArgs, str.GetPath("sync.creating_pr")); err != nil {
			utils.Errorf(str.GetPath("sync.create_pr_error"), err)
			return
		}

		utils.Successf(str.GetPath("sync.success"), config.ProductionBranch, config.DevBaseBranch)
	},
}

func init() {
	syncCmd.Flags().StringVarP(&syncTitle, "title", "t", "", "PR title")
	syncCmd.Flags().StringVarP(&syncBody, "body", "b", "", "PR description")
	rootCmd.AddCommand(syncCmd)
}
