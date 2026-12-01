# Tasks

## A. 任务一：界面设置合并进自定义主题风格

- [x] A1. 修改 `frontend/src/views/setting/panel/theme-custom/index.vue`
  - [x] 面板区新增「面板描述」`form.custom.description`（maxlength 64，提示：将显示在用户登录页面（例如：Linux 服务器运维管理面板，建议 8-15 个字符））。
  - [x] 原 Logo 改为「Logo（带文字）」绑定 `logo`，提示：将会显示在菜单展开时管理页面左上方 (建议图片大小为: 185px*55px)。
  - [x] 新增「Logo（不带文字）」绑定 `logoCollapsed`（kind=`logoCollapsed`），提示：将会显示在菜单收缩时管理页面左上方 (建议图片大小为: 82px*82px)。
  - [x] 新增「网站图标」绑定 `favicon`（kind=`favicon`，accept 含 `.ico`），提示：网站图标 (建议图片大小为: 16px*16px)。
  - [x] 登录页 Logo 提示：支持 png/jpg/gif，2MB 以内，建议高度 50。
  - [x] 登录页背景提示：支持 png/jpg/gif，10MB 以内，作为登录页背景并模糊处理。
  - [x] `preview()` 保留已保存的 `title/description/logo/logoCollapsed/favicon`，背景仍即时预览。
  - [x] 更新 `setting.customThemeHelp` 覆盖新增项。
- [x] A2. 更新 `frontend/src/lang/modules/zh.ts`、`en.ts`、`zh-Hant.ts` 的 `setting` 文案（新增字段与提示、登录页提示、帮助文案）。
- [x] A3. 删除 `frontend/src/xpack/views/setting/index.vue`。
- [x] A4. 移除 `frontend/src/xpack/routers/xpack.ts` 中 `XSetting` 子路由。
- [x] A5. 自查侧栏/登录页读取 `logoCollapsed`、`description`、`favicon` 的链路未被破坏。

## B. 任务二：镜像详情

- [x] B1. `agent/app/dto/image.go` 新增请求/响应 DTO（含 History）。
- [x] B2. `agent/app/service/image.go` 实现 `Inspect`（docker `ImageInspect` 映射，History 时间 RFC3339）。
- [x] B3. `agent/app/api/v2/image.go` 新增 `ImageInspect` handler。
- [x] B4. `agent/router/ro_container.go` 新增 `POST /image/inspect`。
- [x] B5. `frontend/src/api/interface/container.ts` 新增 inspect 类型。
- [x] B6. `frontend/src/api/modules/container.ts` 新增 `inspectContainerImage`。
- [x] B7. 新增 `frontend/src/views/container/container/image-inspect/index.vue`：按图四布局，`acceptParams` 接收镜像名并请求，更新按钮重新请求，空值显示 `-`。
- [x] B8. `frontend/src/views/container/container/index.vue` 引入并接入弹窗。

## C. 任务三：镜像名称链接文本

- [x] C1. 镜像列使用 `<el-link type="primary">` 展示 `row.imageName`，点击打开详情弹窗。
- [x] C2. 确认颜色走 `--panel-link-text-color`，不改其它列/全局样式。

## D. 构建与发布

- [x] D1. 前端 `npm run build:pro` 通过。
- [x] D2. 后端 ARM64 构建通过（GOOS=linux GOARCH=arm64）。
- [x] D3. 提交并推送 fork `dev-v3`。
- [x] D4. 触发 `.github/workflows/build-arm64-image.yml`。
- [x] D5. 回报 arm64 manifest 与 index digest、验证方式。
