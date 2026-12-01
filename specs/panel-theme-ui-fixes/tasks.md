# 任务清单

- [x] T1 侧栏底部三处底色修正
  - 文件：`frontend/src/styles/panel-theme.scss`
  - 在 `html[data-panel-custom-bg]` 透明规则后新增 `.sidebar-container .node-selector` 与 `.sidebar-container .user-actions` 的 `background-color: var(--panel-menu-bg-color)`。
- [x] T2 登录页协议文案
  - 文件：`frontend/src/views/login/components/login-form.vue`（两处协议行）
  - 文件：`frontend/src/lang/modules/zh.ts`、`zh-Hant.ts`、`en.ts`
  - 前缀使用 `commons.login.agreePrefix`，`commons.login.licenseHelper` 改为《用户协议》对应文案。
- [x] T3 删除页脚版本文字
  - 文件：`frontend/src/layout/components/AppFooter.vue`
  - 移除 `SystemUpgrade` 使用、导入与 `.footer-upgrade` 样式。
- [x] T4 构建验证
  - `frontend` 执行 `npm run build:pro` 成功；改动文件类型检查无新增错误。
- [x] T5 提交与发布
  - 提交推送 `dev-v3`；触发 ARM64 镜像构建并等待成功。
- [x] T6 回报
  - 回报 index digest、arm64 manifest digest 与三处验证方式。

