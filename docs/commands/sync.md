# gfl sync

将生产分支的代码通过创建 Pull Request / Merge Request 的方式同步回开发分支。

> 注意：`gfl sync`（本命令，走 PR/MR）与 `gfl pr --sync`（PR 命令的本地合并标志）是两个不同操作。

行为由配置中的 `platform` 决定，两个平台都是自动创建合并请求：
- `github`（默认）：通过 `gh pr create` 直接创建 PR
- `gitlab`：通过 `glab mr create` 直接创建 MR

## 用法

```bash
gfl sync [flags]
```

## 选项

- `-t, --title string`: PR / MR 标题（可选，默认: `chore: sync <productionBranch> to <devBaseBranch> (时间戳)`）
- `-b, --body string`: PR / MR 描述（可选）

## 功能

该命令会：
1. 校验 `productionBranch` 与 `devBaseBranch` 不同
2. `git fetch origin` 并检查两个远程分支存在
3. 根据 `platform` 自动创建合并请求：
   - `github`：`gh pr create --base <dev> --head <production>`
   - `gitlab`：`glab mr create --source-branch <production> --target-branch <dev> --title ... --description ... --push=false --yes`
4. 使用默认或自定义的标题和描述

## 前置条件

- GitHub：已安装 [GitHub CLI](https://cli.github.com/) 并通过 `gh auth login` 完成认证
- GitLab：已安装 [glab](https://gitlab.com/gitlab-org/cli) 并通过 `glab auth login` 完成认证；配置 `platform: gitlab`，`origin` 指向 GitLab(含自托管)
- 配置文件中 `devBaseBranch` 和 `productionBranch` 不能相同
- 两个分支都已存在于远程

## 示例

### 基本用法（使用默认标题和描述）
```bash
gfl sync
```
创建标题为 `chore: sync main to dev (...)` 的 PR / MR

### 自定义 PR 标题
```bash
gfl sync --title "Sync hotfix to dev"
```

### 自定义标题和描述
```bash
gfl sync --title "Sync release changes" --body "Sync release branch changes to dev"
```

### GitLab 环境
```bash
# 1. 安装并认证 glab
glab auth login

# 2. .gfl.config.yml 中设置 platform: gitlab 后
gfl sync
# 通过 glab 自动创建 MR（无需浏览器手动确认）
```

## 默认值

- **默认标题**: `chore: sync {productionBranch} to {devBaseBranch} (时间戳)`
- **默认描述**: `✨ Automated sync from `{productionBranch}` to `{devBaseBranch}`.` + gfl 链接

## 配置依赖

以下配置项影响 sync 命令的行为：
- `platform`: 托管平台（`github` / `gitlab`，默认 `github`）
- `devBaseBranch`: 目标开发分支（默认: `dev`）
- `productionBranch`: 源生产分支（默认: `main`）

## 相关命令

- `gfl fetch`: 更新远程引用
- `gfl pr`: 创建 Pull Request
- `gfl release`: 创建 Release

## 使用场景

### 将已发布的代码同步到开发分支
当生产分支的代码已经发布并打上 tag 后，需要将这些更改同步回开发分支：

```bash
# 1. 确保远程引用已更新
gfl fetch

# 2. 创建 sync PR / MR
gfl sync

# 3. 审查并合并
```

### 将热修复同步到开发分支
当使用 `gfl hotfix` 修复生产环境问题后，需要将修复内容同步到开发分支：

```bash
# 完成热修复并合并到生产分支后
gfl sync --title "Sync hotfix to dev"
```

## 错误处理

### 开发分支和生产分支相同
如果配置文件中 `devBaseBranch` 和 `productionBranch` 相同，会提示：
```
ERROR: 开发分支和发布分支不能相同，请检查配置文件
```

### CLI 未安装或未认证
GitHub 场景依赖 `gh`、GitLab 场景依赖 `glab`；对应 CLI 未安装或未完成认证时，创建会失败并显示错误信息（glab 场景会额外提示执行 `glab auth login`）。

## 工作流程

```bash
# 典型的 sync 工作流
gfl fetch                    # 1. 更新远程引用
gfl sync                     # 2. 创建同步 PR / MR
# 在 GitHub / GitLab 上审查并合并
```
