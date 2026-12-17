# GFL Setup 命令技术文档

## 概述

`gfl setup` 初始化 `devBaseBranch` / `productionBranch`，并将 `devBaseBranch` 设为仓库的默认分支。别名 `su`。

**默认只预览**：不带 `-y` / `--confirm` 时打印将执行的操作，不写配置、不改 Git；加 `-y` 才真正执行。

与 [`init`](./init.md) 分工不同：`init` 生成配置文件，`setup` 写入分支名并对齐 Git 默认分支。`setup` 不要求配置文件预先存在——无配置时采用 `beta` / `main`。

## 命令定义

```go
var setupCmd = &cobra.Command{
    Use:     "setup",
    Aliases: []string{"su"},
    Short:   "Initialize base branches and set dev as the default branch",
    Run: func(cmd *cobra.Command, args []string) {
        // 前置仓库检查 → 解析分支名 → 预览或执行
    },
}
```

## 参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `--dev` | string | `beta` | 开发基础分支名 |
| `--production` | string | `main` | 生产分支名 |
| `--confirm`, `-y` | bool | `false` | 确认执行；缺省仅预览 |

## 前置检查

仅检查当前目录位于 Git 仓库：

```bash
git rev-parse --is-inside-work-tree
```

不检查配置文件是否存在。

## 分支名解析

优先级：命令行参数 > 现有配置 > 默认值。

```go
// utils.ConfigInfo.FinalConfig 中带 *Set 标记，区分「显式设置」与默认值
dev := flagDev
if dev == "" {
    if info.FinalConfig.DevBaseBranchSet {
        dev = info.FinalConfig.DevBaseBranch
    } else {
        dev = "beta"
    }
}
// production 同理，默认 "main"
```

## 操作清单（预览与执行共用）

`utils.SetupPlan()` 生成操作描述，`-y` 与否都基于同一份清单，避免预览与实际行为不一致。

目标配置文件 `utils.GetSetupConfigPath()`：

1. `GFL_CONFIG_FILE` 指定的文件
2. 优先级最高的现有配置（本地 > 全局）
3. 仓库根目录 `.gfl.config.yml`（仓库外为当前目录）

## 执行流程（带 -y）

### 步骤 1：写入配置

`utils.UpdateYamlKeys()` 按行替换顶层键，保留原有注释；文件不存在时创建：

```yaml
devBaseBranch: beta
productionBranch: main
```

### 步骤 2：将 devBaseBranch 设为默认分支

`utils.SetDefaultBranch()` 依次执行：

```bash
# 1. 本地新建仓库的默认分支名
git config init.defaultBranch beta

# 2. 更新 origin/HEAD
git remote set-head origin beta

# 3. 更新远端默认分支（GitHub，需 gh 与权限）
gh repo edit --default-branch beta

# 3. 更新远端默认分支（GitLab，需 glab 与权限）
glab api -X PUT projects/:id -f default_branch=beta
```

步骤 3 按配置项 `platform` 选择 `gh` 或 `glab`。命令缺失时输出警告并跳过；调用失败时输出警告但不中断，步骤 1、2 的结果仍然保留。

## 完整示例

```bash
# 预览：无配置、无参数
$ gfl setup
Preview mode (nothing executed). Would perform:
  1. Write config /path/to/repo/.gfl.config.yml: devBaseBranch=beta, productionBranch=main
  2. Set beta as the default branch:
     - git config init.defaultBranch beta
     - git remote set-head origin beta
     - gh repo edit --default-branch beta
Add -y / --confirm to execute, e.g. gfl setup -y

# 执行
$ gfl setup -y
 Executing setup...
✅ Config written to /path/to/repo/.gfl.config.yml: devBaseBranch=beta, productionBranch=main
 Setting beta as the default branch...
✅ beta is now the default branch
```

## 注意事项

- 不加 `-y` 永远只预览，适合先确认将修改的配置路径与分支名
- 默认分支设为 `devBaseBranch`（开发分支），而非生产分支
- 远程默认分支设置属于写操作，依赖平台 CLI 与相应权限；失败时请手动在平台设置，或安装并登录 `gh` / `glab` 后重试
- 分支名取自定义值或配置值；无配置时使用 `beta` / `main`，与内置默认 `dev` / `main` 不同

## 相关文件

- **命令定义**：`cmd/setup.go`
- **工具实现**：`utils/setup.go`
- **配置结构**：`utils/config.go`
- **字符串资源**：`utils/strings/strings.yml`

## 相关命令

- [init](./init.md)
- [config](./config.md)
