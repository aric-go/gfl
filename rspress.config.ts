import * as path from 'node:path';
import { defineConfig } from '@rspress/core';

const BASE = process.env.DOC_BASE || '/';
// 配置文件在仓库根，文档源（mdx / 静态资源）统一放在 __site__/
const SITE_ROOT = path.resolve(process.cwd(), '__site__');

export default defineConfig({
  root: SITE_ROOT,
  title: 'gfl',
  description: 'GitHub Flow CLI — 用一条命令简化分支、PR/MR 与版本发布工作流。',
  lang: 'zh',
  base: BASE,
  head: [
    ['link', { rel: 'manifest', href: `${BASE}manifest.webmanifest` }],
    ['link', { rel: 'icon', type: 'image/x-icon', href: `${BASE}favicon.ico` }],
    ['link', { rel: 'apple-touch-icon', href: `${BASE}logo-rect.png` }],
    ['meta', { name: 'theme-color', content: '#0b1020' }],
    ['meta', { name: 'apple-mobile-web-app-capable', content: 'yes' }],
    ['meta', { name: 'apple-mobile-web-app-status-bar-style', content: 'black-translucent' }],
    ['meta', { name: 'apple-mobile-web-app-title', content: 'gfl' }],
  ],
  themeConfig: {
    nav: [
      { text: '指南', link: '/' },
      { text: '快速开始', link: '/quick-start' },
      {
        text: '命令',
        items: [
          { text: '命令总览', link: '/commands/' },
          {
            text: '配置与信息',
            items: [
              { text: 'init · 初始化', link: '/commands/init' },
              { text: 'setup · 基础分支设置', link: '/commands/setup' },
              { text: 'config · 配置', link: '/commands/config' },
              { text: 'info · 仓库信息', link: '/commands/info' },
              { text: 'restore · 恢复文件', link: '/commands/restore' },
            ],
          },
          {
            text: '分支管理',
            items: [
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
            items: [
              { text: 'publish · 发布分支', link: '/commands/publish' },
              { text: 'pr · 创建 PR', link: '/commands/pr' },
              { text: 'sync · 同步分支', link: '/commands/sync' },
              { text: 'rebase · 变基', link: '/commands/rebase' },
              { text: 'squash · 压缩提交', link: '/commands/squash' },
              { text: 'sweep · 清理分支', link: '/commands/sweep' },
            ],
          },
          {
            text: '版本发布',
            items: [
              { text: 'release · 发布分支', link: '/commands/release' },
              { text: 'tag · 版本标签', link: '/commands/tag' },
              { text: 'bump · 递增版本', link: '/commands/bump' },
            ],
          },
        ],
      },
      { text: '工作流', link: '/workflows' },
      { text: '配置', link: '/configuration' },
      { text: 'PR 与目标分支', link: '/pr' },
      { text: '平台 CLI 优化', link: '/platform-cli-optimization' },
    ],
    socialLinks: [
      {
        icon: 'github',
        mode: 'link',
        content: 'https://github.com/aric-go/gfl',
      },
    ],
  },
});
