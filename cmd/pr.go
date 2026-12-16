package cmd

import (
	"gfl/utils"
	"gfl/utils/strings"

	"github.com/pkg/browser"
	"github.com/spf13/cobra"
)

// prCmd represents the pr command
var prCmd = &cobra.Command{
	Use:     "pr",
	Aliases: []string{"mr"},
	Short:   "Create pull request (PR/MR)",
	Run: func(cmd *cobra.Command, args []string) {
		// 读取配置文件获取默认分支和仓库
		config := utils.ReadConfig()
		if config == nil {
			return
		}

		repo, _ := utils.GetRepository()

		// 处理同步标志
		isSync, _ := cmd.Flags().GetBool("sync")
		if isSync {
			if !utils.SyncProductionToDev(config.ProductionBranch, config.DevBaseBranch) {
				utils.Errorf(strings.GetPath("pr.sync_failed"))
			}
			return
		}

		// 处理打开列表页面标志
		isOpen, _ := cmd.Flags().GetBool("open")
		if isOpen {
			listUrl := utils.GetPrListUrl(repo)

			err := browser.OpenURL(listUrl)
			if err != nil {
				utils.Errorf(strings.GetPath("pr.browser_error", err))
				return
			}
			return
		}

		// 获取当前分支名称
		currentBranch, err := utils.GetCurrentBranch()
		if err != nil {
			utils.Errorf(strings.GetPath("pr.current_branch_error", err))
			return
		}

		// 确定目标分支
		// 优先级：显式参数 > 根据当前分支自动推断 > 默认开发分支
		var explicitBase string
		if len(args) > 0 {
			explicitBase = args[0]
		}
		baseBranch := resolvePrBaseBranch(currentBranch, explicitBase, config.DevBaseBranch, config.ProductionBranch)

		// 创建 GitHub PR
		utils.CreatePr(baseBranch, currentBranch)
	},
}

// resolvePrBaseBranch determines the PR/MR target branch from the current branch
// and the configured workflow branches.
//
// Resolution order:
//  1. An explicit base branch (positional argument) always wins.
//  2. On the dev branch, target the production branch (dev -> main/master).
//  3. On the production branch, target the dev branch (main/master -> dev).
//  4. Any other branch (feature/fix/hotfix, etc.) targets the dev branch.
func resolvePrBaseBranch(currentBranch, explicitBase, devBranch, productionBranch string) string {
	if explicitBase != "" {
		return explicitBase
	}

	switch currentBranch {
	case devBranch:
		return productionBranch
	case productionBranch:
		return devBranch
	default:
		return devBranch
	}
}

func init() {
	rootCmd.AddCommand(prCmd)

	// 添加命令标志
	prCmd.Flags().BoolP("sync", "s", false, strings.GetPath("pr.sync_flag"))
	prCmd.Flags().BoolP("open", "o", false, strings.GetPath("pr.open_flag"))
}
