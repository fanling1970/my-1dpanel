# 自定义主题风格三处界面修正 实现规格

## 1. 目标与范围

仅修正以下三处，不改动其它菜单、全局悬停样式或其它页面元素：

1. 上传面板背景图后，侧栏底部三处（主节点选择器、admin 用户项、退出按钮）的底色与悬停表现需与未上传背景图（图一）一致。
2. 登录页协议勾选行文字改为「登录即同意《用户协议》」。
3. 删除页脚右下角的「社区版 v2.0.0 更新」文字（即页脚中的 `SystemUpgrade` 区块）。

非目标：不调整侧栏菜单项、顶栏、标签页、页脚其余内容；不改变主题数据模型、上传接口与颜色派生逻辑。

## 2. 问题 1：侧栏底部三处悬停

### 2.1 根因

- `frontend/src/styles/panel-theme.scss` 第 338-346 行在 `html[data-panel-custom-bg]` 下把 `.sidebar-container` 背景强制透明，以便透出全窗口背景图。
- 侧栏菜单项自身有 `background-color: var(--el-menu-item-bg-color)`（`frontend/src/layout/components/Sidebar/index.scss`），所以菜单区仍有底色。
- 底部三处没有对应底色：
  - 主节点：`Collapse.vue` 根节点 `.node-selector` 内的 `.el-dropdown-link` 透明；
  - admin / 退出：`Sidebar/index.vue` 的 `.user-actions` 与 `.user-entry` 默认 `background: transparent`。
- 结果：上传背景图后底部直接透出背景图；悬停 admin/退出时仅悬停半块出现 `--el-menu-item-bg-color` 色块，未悬停的一半仍是背景图，与图一「整条实底侧栏 + 悬停整块变色」不一致。

### 2.2 修改

文件：`frontend/src/styles/panel-theme.scss`，在 `html[data-panel-custom-bg] ... background-color: transparent !important;` 规则块之后新增：

```scss
/* 自定义背景图下，仅侧栏底部三处（主节点、用户、退出按钮）保留侧栏底色，
   使其底色与悬停表现同未上传背景图时一致 */
html[data-panel-custom-bg] .sidebar-container .node-selector,
html[data-panel-custom-bg] .sidebar-container .user-actions {
    background-color: var(--panel-menu-bg-color);
}
```

说明：
- `--panel-menu-bg-color` 即 `.sidebar-container` 自身底色来源（`Sidebar/index.vue` 第 183 行），在自定义颜色模式下为不透明派生色，因此三处会得到与图一相同的实底与悬停叠色效果。
- 选择器仅命中 `.node-selector`（主节点）与 `.user-actions`（admin + 退出按钮），不影响 `.el-menu`、其它菜单项和全局 `:hover` 规则。

### 2.3 验收

- 未上传背景图：行为不变。
- 上传背景图后：主节点、admin、退出按钮整条底部为实底；悬停 admin/退出出现整块高亮，主节点悬停仅图标与文字变主色，视觉与图一一致。
- 侧栏其它菜单项、顶栏与页脚的悬停不变。

## 3. 问题 2：登录页协议文案

### 3.1 修改

文件：`frontend/src/views/login/components/login-form.vue`，两处协议行（密码登录约 316-331 行、Passkey 登录约 133-148 行）把前缀 key 由 `commons.button.agree` 改为新增的 `commons.login.agreePrefix`，协议链接文案继续使用 `commons.login.licenseHelper`（该 key 仅登录页使用）。

目标渲染结果：`登录即同意《用户协议》`（链接部分为《用户协议》，仍指向原许可协议地址，不改变跳转）。

文案文件修改（`frontend/src/lang/modules/`）：
- `zh.ts`：`commons.login.licenseHelper` 值改为 `《用户协议》`；新增 `agreePrefix: '登录即同意'`。
- `zh-Hant.ts`：`licenseHelper` 改为 `《用戶協議》`；新增 `agreePrefix: '登入即同意'`。
- `en.ts`：`licenseHelper` 改为 `User Agreement`；新增 `agreePrefix: 'By logging in, you agree to '`。

其余语言缺失新 key 时按现有 `fallbackLocale`（默认语言）回退，不逐个改动以避免扩大范围。

### 3.2 验收

- 中文界面协议行为「☑ 登录即同意《用户协议》」，点击《用户协议》仍打开原许可协议页面，勾选校验逻辑不变。
- Passkey 登录分支显示同样文案。

## 4. 问题 3：页脚版本文字

### 4.1 修改

文件：`frontend/src/layout/components/AppFooter.vue`
- 删除模板中 `<SystemUpgrade class="footer-upgrade" />`。
- 删除 `import SystemUpgrade from '@/components/system-upgrade/index.vue';`。
- 删除已无引用的 `.footer-upgrade` 样式规则。

保留「mypanel」等自定义页脚链接、版权文案与导航链接。

### 4.2 验收

- 右下角不再显示「社区版 / v2.0.0 / 更新」。
- 页脚其余链接、版权与布局正常。

## 5. 验证与发布

1. 前端构建：`frontend` 目录下 `npm run build:pro`（Node 22，`NODE_OPTIONS=--max-old-space-size=4096`）成功。
2. 对改动文件做类型检查确认无新增错误（仓库既有错误不计）。
3. 提交并推送 `dev-v3` 到 `fanling1970/1panel`。
4. 触发 `build-arm64-image.yml`，等待成功，回报 index digest 与 `linux/arm64` manifest digest。
5. 回报三处验证方式。

## 6. 风险与约束

- 仅新增 2 条 CSS 选择器、2 处模板替换、3 个语言文件文案、1 个组件移除；不触碰主题数据模型与全局悬停变量。
- `commons.button.agree` 全局仍被其它页面使用，因此不改动其值。
