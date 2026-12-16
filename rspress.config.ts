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
    socialLinks: [
      {
        icon: 'github',
        mode: 'link',
        content: 'https://github.com/aric-go/gfl',
      },
    ],
  },
});
