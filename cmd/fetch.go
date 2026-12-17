package cmd

import (
	"gfl/utils"
	"gfl/utils/strings"

	"github.com/spf13/cobra"
)

// fetchCmd represents the fetch command
var fetchCmd = &cobra.Command{
	Use:     "fetch",
	Aliases: []string{"f"},
	Short:   "Fetch remote repository and update all remote references", // Will be updated after strings load
	Run: func(cmd *cobra.Command, args []string) {
		if err := utils.RunCommandWithSpin("git fetch origin", strings.GetPath("fetch.fetching")); err == nil {
			utils.Success(strings.GetPath("fetch.fetch_success"))
		}

		if err := utils.RunCommandWithSpin("git remote update origin --prune", strings.GetPath("fetch.updating")); err == nil {
			utils.Success(strings.GetPath("fetch.sync_success"))
		}
	},
}

func init() {
	rootCmd.AddCommand(fetchCmd)
}
