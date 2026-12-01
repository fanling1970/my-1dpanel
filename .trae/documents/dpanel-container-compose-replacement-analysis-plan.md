# 计划：dpanel 容器页 / Compose 页整体替换可行性分析报告

## Context

用户希望把本项目（1Panel fork，`dev-v2`）的「容器」页和「容器 → 编排」页整体替换为 dpanel 的对应页面。本轮**只产出分析报告**，不改业务代码、不提交。

用户补充：dpanel 以本地源码 `C:\Users\zghxi\Documents\GitHub\my-panel` 为准（用户实际编译成镜像在用的版本），不要只看 GitHub 上游。

本计划的目标是：基于已完成的只读调研，将结论固化为 `docs/` 下的分析报告，并保证每条关键结论都有可复核证据。

## 交付物

- 新建 `docs/dpanel-container-compose-migration-analysis.md`（唯一新增文件）
- 不改任何代码、不改依赖、不提交 git

## 已核实的关键证据（写入报告时必须保留）

### dpanel 版本与来源
- 本地仓库：分支 `main`，HEAD `41c4607650ccef473298dc7f7786cb0ab8895f12`，提交时间 `2026-10-30 01:36:39 +0800`
- 提交信息：`fix: 占用率回填不再替换单元格内容，修复返回列表时 React removeChild 崩页`
- `git describe --tags --always` → `v1.0.0-39-g41c4607`；存在 tag `v1.0.0`
- remote `origin` → `https://github.com/fanling1970/my-panel.git`；Go module 为 `github.com/donknap/dpanel`，上游为 `donknap/dpanel`
- **本地仓库不含前端源码**：`**/package.json` 无匹配；前端仅为编译产物 `asset/static/*`；`Makefile` 中 `PROJECT_JS_DIR=../app` 且该目录不存在

### dpanel 许可证
- `LICENSE` 第 12–20 行：仅允许**非商业用途**；允许修改源码或界面风格；但「未经官方许可，禁止在 dpanel 的整体或任何部分基础上以发展任何派生版本、修改版本或第三方版本用于重新分发」
- 与 1Panel 的 GPLv3（`LICENSE` 全文）在再分发条款上不兼容

### dpanel 技术栈（编译产物推断，报告中需注明「无源码，属推断」）
- Umi 4（`umi.*.js`、`framework.*.js`、`webpackChunk` 运行时）
- React（产物使用 `t.createElement`、`forwardRef`）
- Ant Design 5 + ProComponents（CSS 含 `.ant-pro-form`、`.ant-pro-layout`）
- `axios`、`ahooks useRequest`、`dayjs`；未发现 Redux/Zustand/react-query
- i18n：Umi locale + react-intl，`asset/static/i18n/*.json` 为扁平 dotted key
- 页面 chunk：`p__console__container.*.async.js`、`p__compose__list.*.async.js.gz`、`p__compose__appstore.*.async.js.gz`、`p__compose__index.*.async.js`

### dpanel 数据来源与实时机制（后端可读源码）
- Docker SDK `github.com/docker/docker v28.5.2+incompatible` + `compose-spec/compose-go/v2 v2.10.1`
- GORM 实体 `common/entity/ims_compose.gen.go`，任务配置 `common/accessor/compose_setting_option.go`
  - 类型：`text` / `remoteUrl` / `storagePath` / `outPath` / `store`
  - 状态：`waiting` / `deploying` / `error`
  - 字段：`Status`、`Dangling`、`Delegate`、`Type`、`Uri[]`、`RemoteUrl`、`Store`、`Environment`、`DockerEnvName`、`DeployServiceName`、`CreatedAt`、`UpdatedAt`、`Message`
- 列表接口 `POST /app/compose/get-list` 返回 `list` + `containerList`；优先读 collector 快照，空则同步采集
- 采集器 `common/service/collector/collector.go` 定时 `time.NewTicker` + `dirty/lastRun/running`；`ComposeSnapshot{List, ContainerList}`
- 实时通道：WebSocket（`common/service/ws`、`ws.NewFdProgressPip`、容器统计/日志/终端/进度）；未发现 SSE
- 后端路由（`app/application/provider.go`）：
  - 容器：`/app/container/get-list|get-detail|status|check-port|update|prune|delete|export|commit|copy|get-stat-info|get-process-info`、`/app/container-upgrade/*`、`/app/container-backup/*`
  - Compose：`/app/compose/create|sync-dir|get-list|get-detail|get-from-uri|get-from-git|download|container-deploy|container-destroy|container-ctrl|container-log`
  - 应用商店：`/app/compose-appstore/*`；Docker 环境：`/app/docker-env/*`

### 1Panel 现状（本项目）
- 前端：Vue 3.5 + Element Plus 2.14.7 + Pinia 3 + vue-router 5 + vue-i18n 11 + Vite
- 容器页 `frontend/src/views/container/index.vue` 及 `container/container/*`、`image`、`network`、`volume`、`repo`、`template`、`setting`、`dashboard`
- 编排页（上一轮已完成二期改造）：`frontend/src/views/container/compose/index.vue`、`detail/index.vue`、`create/index.vue`、`delete/index.vue`
- 路由 `frontend/src/routers/modules/container.ts`，统一权限码 `container_view`，嵌套 tab 路由
- Agent 接口 `agent/router/ro_container.go`：容器列表/详情/统计/创建/更新/升级/镜像更新检测、日志/终端/文件、compose 搜索/创建/env/test/operate/clean-log/update/pin、模板、镜像/网络/卷/仓库/daemon.json
- DTO `agent/app/dto/container.go`：
  - `ContainerInfo`：`latestVersion/targetImage/hasUpdate/checkedAt/checkStatus/checkError/containerID/name/imageID/imageName/createTime/state/runTime/network[]/ports[]/isFromApp/isFromCompose/appName/appInstallName/websites[]/isPinned/description`
  - `ComposeInfo`：`name/createdAt/createdBy/containerCount/runningCount/configFile/workdir/composeFileExists/isPinned/path/containers[]/env`
  - `ComposeContainer`：`containerID/name/createTime/state/ports[]`
  - `ComposeCreate`：`taskID/name/dirName/from/file/path/template/env/forcePull/onlySave`
- 列表实时：HTTP 轮询 + 批量 `containerListStats`（`container/index.vue`）；日志/终端走 WebSocket
- 耦合证据：
  - 防火墙：`container/operate/index.vue` 使用 `firewall.*` 文案与端口/地址校验；`setting/index.vue`、`setting/ipv6/index.vue`
  - 应用商店：`agent/app/service/app.go` 生成/解析 `docker-compose.yml`、维护 `ContainerName` 与安装记录
  - 计划任务：`agent/app/service/cronjob.go` 的 `ContainerName/ContainerTargetType/ContainerTarget/ContainerOperation`，支持 `container` 与 `compose` 目标
  - 备份：`agent/app/service/backup.go` 的 `ContainerBackup/ContainerRecover`

## 报告结构（必须覆盖用户 6 点）

1. **结论摘要**（放最前，5–8 条）
2. **dpanel 版本、许可证与技术栈证据**
   - 版本/commit/tag/remote 表格
   - 许可证条款原文摘录 + 与 GPLv3 冲突说明
   - 技术栈证据表（证据文件/产物 → 结论），注明「无前端源码、组件级组织为推断」
3. **两页代码组织与数据链路**
   - 页面 chunk 表（container / compose list / appstore / index）
   - dpanel 后端聚合模型（ims_compose、ComposeSettingOption、get-list 响应）
   - 1Panel 页面/Vue 组件结构与 DTO
   - 数据来源对比：dpanel 后端 SDK 聚合 + collector 快照 + WS；1Panel agent HTTP + 轮询 + WS 日志/终端
4. **接口与字段映射表**
   - 逐项列出：容器列表/详情/启停/删除/更新/升级/日志/终端/文件/统计/端口
   - Compose：列表/详情/创建/部署/停止/删除/日志/env/更新/pin
   - 标注 `等价` / `缺失` / `语义不同`，并对用户点名的项目类型、外部任务发现、端口聚合、批量操作、镜像更新检测逐项说明
5. **三方案对比**
   - a 直接拷贝（结论：本地无源码可拷；即便取上游源码也是 React→Vue 重写，且许可证禁止派生分发）
   - b 保留 1Panel 骨架、按 dpanel 交互/视觉重写（推荐用于 Compose 页）
   - c 局部借鉴（推荐用于容器页/首期）
   - 统一维度表：工作量、设计系统冲突、路由/权限冲突、i18n、暗色主题、上游同步维护成本、许可证风险
6. **「整体替换」真实代价与功能退化**
   - 按模块列耦合点：防火墙、应用商店、备份、计划任务、终端、文件、监控、镜像更新、多节点/agent
   - 明确「会打断」与「会退化」清单
7. **推荐方案、分期路径、验收标准**
   - 推荐：不做整体替换；Compose 页走 b（Vue 重写、借鉴 dpanel IA），容器页走 c
   - 分期：P0 补字段/接口 → P1 列表与创建 → P2 详情/日志/批量 → P3 外部任务/Git/远程 URL/应用商店
   - 验收：功能、视觉、i18n（三语）、暗色、权限、构建、回归清单

## 关键结论（报告须明确）

- 方案 a **不可行**：本地 dpanel 无前端源码；技术栈不同需整页重写；许可证禁止未经许可的派生分发，GPLv3 项目再分发风险高。
- 「整体替换」**不建议**：容器模块与防火墙、应用商店、计划任务、备份、终端/文件、镜像更新等存在真实耦合，替换会退化并打断流程。
- 推荐 **Compose 页按 dpanel 的信息架构在 Vue 中重写（方案 b）+ 容器页局部借鉴（方案 c）**；不引入 dpanel 代码或静态资源。
- 视觉/交互可借鉴（不受版权保护的思想与功能），但文案、图标、CSS、组件代码必须自研。

## 执行步骤

1. 创建 `docs/dpanel-container-compose-migration-analysis.md`，按上述结构撰写；所有证据标注路径/命令/行号。
2. 自检：六项要求逐条有对应章节；三方案对比表完整；明确建议与分期/验收。
3. `git status` 确认仅新增该文档，无代码改动；不执行 commit/push。

## 验证方式

- 文档存在且为唯一改动（`git status --short`）
- 抽查证据：`git -C C:\Users\zghxi\Documents\GitHub\my-panel log -1`、`LICENSE` 第 12–20 行、`go.mod`、`app/application/provider.go`、`common/accessor/compose_setting_option.go`
- 回复用户：≤15 行结论摘要，含版本、许可证、技术栈证据
