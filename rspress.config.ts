import * as path from 'node:path';
import { defineConfig } from '@rspress/core';

const BASE = process.env.DOC_BASE || '/';
// 配置文件在仓库根，文档源（mdx / 静态资源）统一放在 __site__/
const SITE_ROOT = path.resolve(process.cwd(), '__site__');

type Command = { text: string; link: string };
type CommandGroup = { text: string; commands: Command[] };

// 命令分组：顶部导航下拉与左侧菜单共用同一份数据，避免两处结构漂移。
const commandGroups: CommandGroup[] = [
  {
    text: '配置与信息',
    commands: [
      { text: 'init · 初始化', link: '/commands/init' },
      { text: 'setup · 基础分支设置', link: '/commands/setup' },
      { text: 'config · 配置', link: '/commands/config' },
      { text: 'info · 仓库信息', link: '/commands/info' },
      { text: 'restore · 恢复文件', link: '/commands/restore' },
    ],
  },
  {
    text: '分支管理',
    commands: [
      { text: 'start · 功能分支', link: '/commands/start' },
      { text: 'bugfix · 修复分支', link: '/commands/bugfix' },
      { text: 'hotfix · 热修复', link: '/commands/hotfix' },
      { text: 'checkout · 切换分支', link: '/commands/checkout' },
      { text: 'copy · 复制分支', link: '/commands/copy' },
      { text: 'rename · 重命名', link: '/commands/rename' },
      { text: 'fetch · 更新引用', link: '/commands/fetch' },
    ],
  },
  {
    text: '提交与审查',
    commands: [
      { text: 'publish · 发布分支', link: '/commands/publish' },
      { text: 'pr · 创建 PR', link: '/commands/pr' },
      { text: 'sync · 同步分支', link: '/commands/sync' },
      { text: 'rebase · 变基', link: '/commands/rebase' },
      { text: 'squash · 压缩提交', link: '/commands/squash' },
      { text: 'delete · 清理分支', link: '/commands/delete' },
    ],
  },
  {
    text: '版本发布',
    commands: [
      { text: 'release · 发布版本', link: '/commands/release' },
      { text: 'tag · 版本标签', link: '/commands/tag' },
      { text: 'bump · 递增版本', link: '/commands/bump' },
    ],
  },
];

export default defineConfig({
  root: SITE_ROOT,
  title: 'gfl',
  description: 'GitHub Flow CLI — 用一条命令简化分支、PR/MR 与版本发布工作流。',
  lang: 'zh',
  base: BASE,
  globalStyles: path.join(SITE_ROOT, 'styles/custom.css'),
  themeConfig: {
    nav: [
      { text: '指南', link: '/' },
      { text: '快速开始', link: '/quick-start' },
      {
        text: '命令',
        items: [
          { text: '命令总览', link: '/commands/' },
          ...commandGroups.map((group) => ({
            text: group.text,
            items: group.commands,
          })),
        ],
      },
      { text: '工作流', link: '/workflows' },
      { text: '配置', link: '/configuration' },
    ],
    // 显式定义 sidebar：一旦配置 nav，Rspress 不再从 _meta.json 自动生成侧边栏。
    // 分组命令放在左侧菜单，点击即可在右侧查看对应文档。
    sidebar: {
      '/': [
        { sectionHeaderText: '开始' },
        { text: '介绍', link: '/' },
        { text: '快速开始', link: '/quick-start' },
        { sectionHeaderText: '命令参考' },
        { text: '总览', link: '/commands/' },
        ...commandGroups.map((group) => ({
          text: group.text,
          collapsible: true,
          collapsed: false,
          items: group.commands,
        })),
        { sectionHeaderText: '指南' },
        { text: '工作流', link: '/workflows' },
        { text: '配置', link: '/configuration' },
        { text: 'PR 与目标分支', link: '/pr' },
        { text: '国际化', link: '/internationalization' },
        { text: '常见问题', link: '/faq' },
      ],
    },
    socialLinks: [
      {
        icon: 'github',
        mode: 'link',
        content: 'https://github.com/aric-go/gfl',
      },
    ],
  },
});
