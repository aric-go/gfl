# 平台 CLI 优化评估（GitHub / GitLab 统一用官方命令行）

> 状态：**优化项 1（tag 双平台 Release）已实施（2026-12-17，commit 见 git log）；优化项 2/3 待定**。
> 评估日期：2026-12-17
> 本机版本：gh 2.73.0 / glab 1.126.0

## 一、结论摘要

对全部 20 个命令逐一排查，涉及平台交互的只有 4 处。当前状态：**`sync` 与 `tag` 均已完成双平台官方 CLI 化；`pr` 的两个打开页面操作是手写 URL + 浏览器，能用 CLI 简化，但与 `pr` 现有的"零 CLI 依赖"定位冲突，属于可选项。**

| 命令 / 位置 | 当前实现 | 能否用官方 CLI 简化 | 建议 |
|---|---|---|---|
| `sync`（PR/MR 创建） | gh / glab 双分支自动创建 | ✅ 已实现 | 保持，作为参考范式 |
| `tag`（Release 创建） | ✅ 已改为 gh / glab 双分支；glab 路径用 git log 生成 notes | ✅ 已实施（优化项 1） | 完成 |
| `pr`（打开创建页） | 手写 compare / MR URL + 浏览器 | ✅ `gh pr create --web` / `glab mr create --web` | 可选，需权衡依赖 |
| `pr --open`（打开列表页） | 手写列表 URL + 浏览器 | ⚠️ gh 支持 `--web`，glab **不支持** | 建议保持现状 |
| `info` / `release` / `fetch` 等 | 纯 git 操作 | ❌ 不涉及平台 API | 不改 |

## 二、现状盘点（代码位置）

| # | 交互点 | 代码位置 | 机制 | GitLab 表现 |
|---|---|---|---|---|
| 1 | PR/MR 创建 | `cmd/sync.go:83-107` | `gh pr create`（github）/ `glab mr create`（gitlab） | ✅ 自动创建 MR |
| 2 | Release 创建 | `cmd/tag.go:56-66` | `gh release create <tag> --generate-notes`，仅判断 gh 是否安装 | ❌ 只会 warning「手动创建」；若装了 gh 也会在 GitLab 仓库上失败 |
| 3 | 打开创建页 | `cmd/pr.go:63` → `utils/pr.go:87 CreatePr` | 手写 URL（`compare/...` / `.../merge_requests/new`）+ `browser.OpenURL` | ⚠️ 可用（自托管域名也能解析） |
| 4 | 打开列表页 | `cmd/pr.go:37` → `utils/pr.go:144 GetPrListUrl` | 手写 URL + `browser.OpenURL` | ⚠️ 可用 |

相关工具函数：`utils/pr.go` 中的 `GetPlatform()`、`gitlabMrUrl()` / `gitlabMrUrlWithDetails()`（仅供 `CreatePr` 使用）、`GlabMrCreateArgs()`（供 `sync` 使用）。

> 说明：`utils.GetLatestVersion()` 走的是本地 git tag，不是平台 API，无需 CLI 化。

## 三、官方 CLI 能力对照（已实测查证）

| 能力 | GitHub `gh` | GitLab `glab` | 差异 |
|---|---|---|---|
| 自动创建 PR/MR | `gh pr create --base X --head Y` | `glab mr create --source-branch Y --target-branch X --push=false --yes` | 均支持，`sync` 已用 |
| 浏览器打开创建页 | `gh pr create --web --base X --head Y` | `glab mr create --web --source-branch Y --target-branch X` | 均支持 `--web` |
| 浏览器打开列表页 | `gh pr list --web` | ❌ `glab mr list` **无 `--web`** | **关键差异**：glab 只能 `glab mr view <分支> --web` 打开单个 MR |
| 创建 Release | `gh release create <tag> --generate-notes` | `glab release create <tag> --notes <说明>` | glab **无 `--generate-notes`**，需自行提供 notes |
| 浏览器打开 Release | `gh release view --web` | `glab release view --web` | 均支持 |

## 四、逐项优化建议

### 🟢 优化项 1：`tag` 命令 Release 创建双平台化（✅ 已实施 2026-12-17）

**问题**（已解决）：GitLab 用户执行 `gfl tag` 后，tag 已创建并推送，但 Release 建不起来——原代码只判断 gh 是否安装，不判断平台。

**实施方案**：按 `GetPlatform()` 分支，与 `sync` 保持一致，采用推荐方案 B（git log 生成 notes）：

```
github → gh release create <tag> --generate-notes            （行为不变）
gitlab → glab release create <tag> --name <tag> --notes <notes>
         notes = BuildReleaseNotes(tag, CollectCommitsBetween(上一个tag, 新tag))
```

**已落地的细节**：
- `utils/release.go`：新增 `CollectCommitsBetween(from, to)`（`git log <from>..<to> --no-merges`，上一 tag 不存在时回退到最近 30 条）与纯函数 `BuildReleaseNotes()`（空提交回退为 `Release <tag>`）
- `cmd/tag.go`：按平台选 gh/glab，用 `RunCommandWithArgs` 传参（避免 notes 多行/特殊字符被 shell 拆分）；未安装对应 CLI 时提示手动创建
- i18n：新增 `cli_not_installed` / `release_error` / `gitlab_release_success`，移除 `gh_not_installed`
- 测试：`utils/release_test.go`；文档：`tag.mdx` / `docs/commands/tag.md`

**前置条件**：GitLab 下需 `glab auth login`；glab 无 `--generate-notes`，notes 质量与 GitHub 不完全对等（已在文档说明）。

---

### 🟡 优化项 2：`pr` 打开创建页改用 CLI `--web`（中优先级，可选项）

**现状**：手写 compare / MR URL 后用浏览器打开，零 CLI 依赖，自托管域名也能工作。

**方案**：
```
github → gh pr create --web --base <dev> --head <branch>
gitlab → glab mr create --web --source-branch <branch> --target-branch <dev>
```

**收益**：不再手写 URL，URL 规则由官方 CLI 维护。

**风险 / 取舍**：
- 引入 gh/glab 安装 + 认证前置条件（当前无依赖）
- `--web` 仍需人工在浏览器填写提交，本质与现状相同，收益主要是"少维护一段 URL 拼接"
- 会与 `sync` 的"CLI 自动创建"定位更接近，可能造成命令语义进一步重叠

**判断**：**倾向不做**。当前 `pr` 的"打开页面由人填写、不依赖 CLI"是刻意设计，改动收益低于引入依赖的成本。

---

### 🔴 优化项 3：`pr --open` 改用 CLI（不建议）

**原因**：glab 的 `mr list` 不支持 `--web`，无法与 gh 对称。若强行用 `glab mr view <分支> --web`，语义会从"打开 MR 列表页"变成"打开当前分支的 MR 详情页"，是行为变更。**建议保持现状**（手写 URL + 浏览器，双平台都稳定可用）。

---

### ⚪ 优化项 4：`sync` 命令（无需改动）

已是双平台官方 CLI 自动创建，作为其余命令改造的参考范式。唯一可优化的细节：gh 路径目前没有 `--web`/交互式回退，但这属于另一个话题。

## 五、执行记录

- **优化项 1（tag 双平台 Release）**：✅ 已实施（2026-12-17），采用 notes 方案 B（git log 提交列表 + 边界回退）。
- **优化项 2（pr 创建页 CLI 化）/ 优化项 3（pr --open）**：暂不实施，保持现状。

优化项 1 实际改动文件：

| 文件 | 改动 |
|---|---|
| `cmd/tag.go` | Release 创建按 `GetPlatform()` 分支；glab 路径生成 notes；用 `RunCommandWithArgs` 传参 |
| `utils/release.go` | 新增 `CollectCommitsBetween()` 与纯函数 `BuildReleaseNotes()` |
| `utils/strings/strings.yml` | 中英文新增 `cli_not_installed` / `release_error` / `gitlab_release_success`，移除 `gh_not_installed` |
| `utils/release_test.go`（新增） | 测试 notes 生成与回退 |
| `__site__/commands/tag.mdx`、`docs/commands/tag.md` | 补充双平台说明、GitLab 前置条件与差异 |

验证：`go build` / `go test -vet=off ./...` / `pnpm docs:build`（28 页）通过。

## 六、待确认（剩余）

1. 是否要做优化项 2（`pr` 创建页 CLI 化）？倾向不做（引入 CLI 依赖，收益有限）。
2. 是否需要在 `gfl info` 中展示当前平台与对应 CLI（gh/glab）的安装/认证状态，便于用户排查？
