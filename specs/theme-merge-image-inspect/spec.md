# 界面设置合并与容器镜像详情

## 目标

按用户真机反馈处理三项需求，顺序为 1 → 2 → 3：

1. 删除「高级功能 → 界面设置」，将其红圈内的设置项合并进「面板设置 → 自定义主题风格」的「风格」抽屉；合并后菜单与路由不再出现「界面设置」，设置项仍由自定义主题风格保存并生效。
2. 容器 → 容器列表：点击「镜像」列中的镜像名称，弹出「镜像详情」窗口，内容与字段按图四。
3. 同一列镜像名称改为链接文本样式（走主题链接文本令牌），点击触发第 2 项弹窗；不改动其它列或全局样式。

## 已核对的事实（来自图一/图二/图四/图五与现有代码）

- 图一（界面设置）红圈条目与提示原文：
  - 标题：单行输入（已有）。
  - 面板描述：单行输入；提示「将显示在用户登录页面（例如：Linux 服务器运维管理面板，建议 8-15 个字符）」。
  - Logo（带文字）：上传；提示「将会显示在菜单展开时管理页面左上方 (建议图片大小为: 185px*55px)」。
  - Logo（不带文字）：上传；提示「将会显示在菜单收缩时管理页面左上方 (建议图片大小为: 82px*82px)」。
  - 网站图标：上传；提示「网站图标 (建议图片大小为: 16px*16px)」。
  - 登录页 Logo：上传；提示「支持 png/jpg/gif，2MB 以内，建议高度 50」。
  - 登录页背景：上传；提示「支持 png/jpg/gif，10MB 以内，作为登录页背景并模糊处理」。
  - 品牌色：主题色开关 + 颜色选择（已有，保留）。
- 图二（自定义主题风格「风格」抽屉）已有：标题、Logo、背景（图片/MP4/远程地址）、底部链接、版权信息、登录页 Logo、登录页背景、皮肤色系、风格。
- 图四（镜像详情）结构：
  - 标题「镜像详情」；「镜像管理」区含「更新」按钮。
  - Tag 列表：镜像名称与仓库备选名（可多个），均带复制图标。
  - 镜像详情：ID（短 id）、ID（digest sha256）、大小、创建时间、构建信息、标签。
  - Dockerfile 详情：CMD、ENTRYPOINT、EXPOSE（tag 列表）、VOLUME（tag 列表）、环境变量（PATH 等，可折叠/展开）。
  - Layers 表格列：Size、Time、Message、Layer。
- 现有实现：
  - `PanelCustomThemeSettings` 已含 `description`、`logoCollapsed`、`favicon` 字段，前端 normalize/default 已完成。
  - `applyPanelFavicon` 已动态创建 `link[rel=icon]` 并指向 `/api/v2/images/{name}`。
  - 链接文本令牌 `--panel-link-text-color` 已在全局样式中用于非语义色 `.el-link`，因此直接使用 `<el-link type="primary">` 即满足任务三，无需新增全局样式。
  - 容器页镜像列为纯文本 `row.imageName`（`frontend/src/views/container/container/index.vue` 约 L270-276）。
  - 后端目前没有镜像 inspect 接口；`agent/app/service/image.go` 已使用 docker client 的 `ImageInspect`。

## 决策（已可执行，无需再猜）

- 合并时保留图二已有且图一没有的内容（背景图/视频/远程地址、底部链接、版权信息、色系、风格）；图一与图二重复的字段一律采用图一的名称、控件与提示。
- 图二的单个「Logo」按图一拆为「Logo（带文字）」与「Logo（不带文字）」，分别绑定 `logo` / `logoCollapsed`；不带文字 Logo 上传后侧栏左上角应显示（上一提交已修正展开态回退逻辑，本次不回退）。
- 「面板描述」绑定 `description`；「网站图标」绑定 `favicon`，上传接受 `.ico`。
- 删除 `frontend/src/xpack/views/setting/index.vue` 与 `frontend/src/xpack/routers/xpack.ts` 中的 `XSetting` 子路由；菜单由 `adjustAndCleanMenu` 自动丢弃，不手工改菜单数据。
- 新增镜像 inspect 接口：`POST /api/v2/containers/image/inspect`，请求 `{ "name": "镜像名或 ID" }`；返回单个镜像的详情 DTO。数据全部来自 `client.ImageInspect`，不造假、不新增假字段。
- 镜像详情弹窗的「更新」按钮行为定义为：按当前镜像名重新请求 inspect 并刷新弹窗内容（不执行拉取/升级）。
- 镜像名称链接使用 `<el-link type="primary">`（或等价 class 走 `--panel-link-text-color`），点击打开弹窗；仅改该列，不改其它列。
- 所有新增文案在 zh / en / zh-Hant 三套语言中补齐。

## 实施范围

### 任务一：界面设置合并

1. `frontend/src/views/setting/panel/theme-custom/index.vue`
   - 面板区新增「面板描述」输入（`form.custom.description`，maxlength 64，提示按图一）。
   - 将原「Logo」表单项改为「Logo（带文字）」（`logo`，提示按图一），并在其后新增「Logo（不带文字）」（`logoCollapsed`，kind=`logoCollapsed`，提示按图一）。
   - 新增「网站图标」（`favicon`，kind=`favicon`，accept 含 `.ico`，提示按图一）。
   - 登录页 Logo / 登录页背景覆盖为图一提示文案。
   - `preview()` 保留已保存的 `title/description/logo/logoCollapsed/favicon`，避免预览时提前应用未保存的文本/图标设置；背景仍即时预览。
   - 更新 `customThemeHelp` 文案，覆盖面板描述、两个 Logo、网站图标。
2. `frontend/src/lang/modules/zh.ts`、`en.ts`、`zh-Hant.ts`
   - `setting` 下新增 `panelDescription`、`logoWithText`、`logoCollapsed`、`favicon` 及对应 hint；更新 `loginLogoHint`、`loginBackgroundHint`、`customThemeHelp`。
3. 删除 `frontend/src/xpack/views/setting/index.vue`，并移除 `frontend/src/xpack/routers/xpack.ts` 的 `XSetting` 子路由。
4. 不回退既有主题/侧栏/登录页读取逻辑；确认 `description`、`logoCollapsed`、`favicon` 仍由 `applyPanelTheme`/侧栏/登录页消费。

### 任务二：镜像详情

后端：
1. `agent/app/dto/image.go`：新增
   - `ImageInspectReq { Name string `json:"name" validate:"required"` }`
   - `ImageInspectInfo { ID, RepoTags, RepoDigests, Size, Created, Architecture, Os, Cmd, Entrypoint, ExposedPorts, Volumes, Env, Labels, History }`
   - `ImageInspectHistory { Size int64, Time string, Message string, Layer string }`
2. `agent/app/service/image.go`：`IImageService` 增加 `Inspect(req dto.ImageInspectReq) (dto.ImageInspectInfo, error)`；实现用 `client.ImageInspect(ctx, req.Name)` 映射字段；History 的 `Created` 用 RFC3339 输出。
3. `agent/app/api/v2/image.go`：新增 `ImageInspect` handler，`CheckBindAndValidate` 后调用 service，`helper.SuccessWithData`。
4. `agent/router/ro_container.go`：新增 `baRouter.POST("/image/inspect", baseApi.ImageInspect)`。

前端：
1. `frontend/src/api/interface/container.ts`：新增 `ImageInspectReq` 与 `ImageInspectInfo`（含 History 类型）。
2. `frontend/src/api/modules/container.ts`：新增 `inspectContainerImage(name)` → `POST /containers/image/inspect`。
3. 新增 `frontend/src/views/container/container/image-inspect/index.vue`：`el-dialog`（宽约 60%，最小 900px，可滚动）按图四布局；暴露 `acceptParams(name)`；内部请求接口并渲染；无数据时按图四结构留空并显示 `-` 或空态提示；「更新」重新请求。
4. `frontend/src/views/container/container/index.vue`：引入组件与 API；镜像列改为模板列，链接点击调用 `openImageInspect(row.imageName)`。

### 任务三：镜像名称链接样式

- 在第 2 步的镜像列模板中使用 `<el-link type="primary">`，依赖现有 `--panel-link-text-color` 全局映射；不新增全局样式，不改其它列。

## 验收与验证

- 菜单中不再出现「高级功能 → 界面设置」；直接访问旧路径不命中页面。
- 自定义主题风格中可见：面板描述、Logo（带文字）、Logo（不带文字）、网站图标、登录页 Logo、登录页背景，提示文字与图一一致；保存后侧栏/登录页/浏览器标签图标生效。
- 容器列表镜像名称显示为链接色；点击弹出「镜像详情」，字段与图四一致；后端接口返回真实 inspect 数据。
- 本地构建：`frontend` 执行 `npm run build:pro`；`agent` 执行 ARM64 GOOS/GOARCH 构建（与发布工作流一致）。
- 提交推 `dev-v3`，触发 `.github/workflows/build-arm64-image.yml`，回报 arm64 manifest 与 index digest。

## 非目标

- 不实现镜像拉取/升级行为（「更新」仅刷新详情）。
- 不新增短信告警、APP/API、集群等无关能力。
- 不复制任何闭源代码或品牌素材，不引入许可证/付费/联网校验。
