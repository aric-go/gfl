# GFL Setup 命令技术文档

## 概述

`gfl setup` 读取 `devBaseBranch` / `productionBranch`（命令行参数优先，其次配置，最后默认值），并将 `devBaseBranch` 设为仓库的默认分支。别名 `su`。

**默认只预览**：不带 `-y` / `--confirm` 时打印将执行的操作，不改动配置或 Git；加 `-y` 才真正执行。

`setup` **只读取配置，不写入配置文件**——分支名的落盘由 [`init`](./init.md) 等命令负责。`setup` 不要求配置文件预先存在：无配置时采用 `beta` / `main`。

## 命令定义

```go
var setupCmd = &cobra.Command{
    Use:     "setup",
    Aliases: []string{"su"},
    Short:   "Read base branches and set dev as the default branch",
    Run: func(cmd *cobra.Command, args []string) {
        // 前置仓库检查 → 解析分支名（只读取配置）→ 预览或执行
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

## 分支名解析（只读）

优先级：命令行参数 > 现有配置 > 默认值。**此处只读取配置，不写回任何文件。**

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

配置文件仅作为分支名的来源；即使文件不存在，或存在 `.gfl.config.local.yml`，`setup` 都不会创建或修改任何配置文件。

## 执行流程（带 -y）

`utils.SetDefaultBranch(dev, prod)` 依次执行以下步骤：

```bash
# 1. 本地辅助设置：新建仓库的默认分支名（非致命）
git config init.defaultBranch beta

# 2. 建分支并推送（utils.CreateAndPushBranch）：本地不存在 beta 时基于最新生产分支创建，不切换工作区
git fetch origin master                       # 仅本地缺 beta 时执行
git branch beta origin/master                 # 仅本地缺 beta 时执行
git push -u origin beta                       # 推送并建立 upstream

# 3. 更新 origin/HEAD（非致命，推送后远程已存在该分支）
git remote set-head origin beta

# 4. 更新远端项目默认分支（致命：失败即中止并报错）
# GitHub：需 gh 与权限
gh repo edit --default-branch beta
# GitLab：需 glab 与权限
glab api -X PUT projects/:id -f default_branch=beta
```

步骤 2 在本地 `beta` 已存在时跳过创建、直接推送；推送失败（如非快进）会如实报错交由用户处理。步骤 4 按配置项 `platform` 选择 `gh` 或 `glab`，CLI 缺失或调用失败均为**硬错误**——命令报错返回，不再报告"设置成功"却未改动远端。步骤 1、3 的本地辅助设置失败仅告警。

## 完整示例

```bash
# 预览：无配置、无参数
$ gfl setup
预览（未执行）：devBaseBranch=beta, productionBranch=main，默认分支=beta
加 -y 执行

# 执行
$ gfl setup -y
 正在执行 setup...
 正在将 beta 设为默认分支...
✅ 已将 beta 设为远程仓库默认分支
```

## 注意事项

- 不加 `-y` 永远只预览，适合先确认将要使用的分支名
- **不写入任何配置文件**；`devBaseBranch` / `productionBranch` 仅作为读取来源，需要落盘请用 `gfl init` 等方式
- 默认分支设为 `devBaseBranch`（开发分支），而非生产分支
- 若本地尚无 `devBaseBranch`，会基于 `productionBranch` 创建本地分支（不切换当前工作区）再推送到 `origin`，最后设为远端默认分支
- 远程默认分支设置属于写操作，依赖平台 CLI（`gh` / `glab`）登录状态与相应权限；CLI 缺失或调用失败时命令报错返回，不会误报成功
- 分支名取自定义值或配置值；无配置时使用 `beta` / `main`，与内置默认 `dev` / `main` 不同

## 相关文件

- **命令定义**：`cmd/setup.go`
- **工具实现**：`utils/setup.go`
- **配置结构**：`utils/config.go`
- **字符串资源**：`utils/strings/strings.yml`

## 相关命令

- [init](./init.md)
- [config](./config.md)
