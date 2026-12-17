package cmd

import (
	"gfl/utils"

	"github.com/spf13/cobra"
)

// checkoutCmd represents the co command
var checkoutCmd = &cobra.Command{
	Use:     "checkout [filter]",
	Aliases: []string{"co"},
	Short:   "Interactive git branch switching (alias: co)", // Will be updated after strings load
	Run: func(cmd *cobra.Command, args []string) {
		// Get branches with optional filter
		var branches []string
		if len(args) > 0 {
			branches = utils.GetLocalBranches(args[0])
		} else {
			branches = utils.GetLocalBranches()
		}

		// Prioritize devBaseBranch, then productionBranch, then the remaining branches.
		if config := utils.ReadConfig(); config != nil {
			branches = utils.SortBranchesForCheckout(branches, config.DevBaseBranch, config.ProductionBranch)
		}

		utils.BuildCommandList(branches)
	},
}

func init() {
	rootCmd.AddCommand(checkoutCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// coCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// coCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
