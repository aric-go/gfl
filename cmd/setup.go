package cmd

import (
	"fmt"

	"gfl/utils"
	str "gfl/utils/strings"

	"github.com/spf13/cobra"
)

var (
	setupDevBranch        string
	setupProductionBranch string
)

// resolveSetupBranches determines branch names with priority:
// flag > value from config file > default (beta / main when no config exists).
func resolveSetupBranches(info utils.ConfigInfo) (dev, prod string) {
	dev = setupDevBranch
	prod = setupProductionBranch

	if dev == "" {
		if info.FinalConfig.DevBaseBranchSet {
			dev = info.FinalConfig.DevBaseBranch
		} else {
			dev = "beta"
		}
	}
	if prod == "" {
		if info.FinalConfig.ProductionBranchSet {
			prod = info.FinalConfig.ProductionBranch
		} else {
			prod = "main"
		}
	}
	return dev, prod
}

var setupCmd = &cobra.Command{
	Use:     "setup",
	Aliases: []string{"su"},
	Short:   "Initialize base branches and set dev as the default branch (alias: su)", // Updated after strings load
	Run: func(cmd *cobra.Command, args []string) {
		// setup requires a git repository, but a config file is optional.
		if !utils.IsGitRepository() {
			utils.Errorf(str.GetPath("setup.not_git_repo"))
			return
		}

		info := utils.ReadConfigWithSources()
		dev, prod := resolveSetupBranches(info)
		configPath := utils.GetSetupConfigPath()
		ops := utils.SetupPlan(configPath, dev, prod, utils.GetPlatform())

		confirm, _ := cmd.Flags().GetBool("confirm")
		if !confirm {
			// Dry-run: show what would happen, execute nothing.
			fmt.Print(str.GetPath("setup.preview_title"))
			for _, op := range ops {
				fmt.Print(op)
			}
			fmt.Print(str.GetPath("setup.preview_hint"))
			return
		}

		utils.Info(str.GetPath("setup.executing"))
		if err := utils.UpdateYamlKeys(configPath, []utils.YamlKV{
			{Key: "devBaseBranch", Value: dev},
			{Key: "productionBranch", Value: prod},
		}); err != nil {
			utils.Errorf(str.GetPath("setup.config_update_error"), err)
			return
		}
		utils.Successf(str.GetPath("setup.config_updated"), configPath, dev, prod)

		utils.Infof(str.GetPath("setup.setting_default"), dev)
		if err := utils.SetDefaultBranch(dev); err != nil {
			utils.Errorf(str.GetPath("setup.set_default_error"), err)
			return
		}
		utils.Successf(str.GetPath("setup.success"), dev)
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)

	setupCmd.Flags().StringVarP(&setupDevBranch, "dev", "", "", "Development base branch")
	setupCmd.Flags().StringVarP(&setupProductionBranch, "production", "", "", "Production branch")
}
