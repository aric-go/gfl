# gfl sync

将生产分支的代码通过创建 Pull Request / Merge Request 的方式同步回开发分支。

> 注意：`gfl sync`（本命令，走 PR/MR）与 `gfl pr --sync`（PR 命令的本地合并标志）是两个不同操作。

行为由配置中的 `platform` 决定：
- `github`（默认）：通过 `gh pr create` 直接创建 PR
- `gitlab`：在浏览器打开预填标题/正文的 MR 创建页，需手动确认提交

## 用法

```bash
gfl sync [flags]
```

## 选项

- `-t, --title string`: PR 标题（可选，默认: `chore: sync <productionBranch> to <devBaseBranch> (时间戳)`）
- `-b, --body string`: PR 描述（可选）

## 功能

该命令会：
1. 基于远程分支创建从 `origin/<productionBranch>` 到 `origin/<devBaseBranch>` 的 Pull Request
2. 使用默认或自定义的 PR 标题和描述
3. 通过 GitHub CLI (gh) 创建 PR

## 前置条件

- GitHub：已安装 [GitHub CLI](https://cli.github.com/) 并通过 `gh auth login` 完成认证
- GitLab：配置 `platform: gitlab`，`origin` 指向 GitLab(含自托管)，浏览器可用
- 配置文件中 `devBaseBranch` 和 `productionBranch` 不能相同
- 两个分支都已存在于远程

## 示例

### 基本用法（使用默认标题和描述）
```bash
gfl sync
```
创建标题为 `chore: sync main to dev (...)` 的 PR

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
# .gfl.config.yml 中设置 platform: gitlab 后
gfl sync
# 打开预填的 MR 创建页，在浏览器中确认提交
```

## 默认值

- **默认标题**: `chore: sync {productionBranch} to {devBaseBranch} (时间戳)`
- **默认描述**: `✨ Automated sync from `{productionBranch}` to `{devBaseBranch}`.` + gfl 链接

## 配置依赖

以下配置项影响 sync 命令的行为：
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

# 2. 创建 sync PR
gfl sync

# 3. 审查并合并 PR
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

### GitHub CLI 未安装或未认证
如果 gh CLI 未安装或未完成认证，PR 创建会失败并显示错误信息。

## 工作流程

```bash
# 典型的 sync 工作流
gfl fetch                    # 1. 更新远程引用
gfl sync                     # 2. 创建同步 PR
# 在 GitHub 上审查并合并 PR
```
