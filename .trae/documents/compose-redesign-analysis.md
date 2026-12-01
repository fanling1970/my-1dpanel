# 容器 → 编排 页面改造分析与实施方案

## Context

用户认为 1Panel 现有「容器 → 编排」页（图一、图二）可用性差：左侧窄列表信息密度低、操作藏在 hover、缺少勾选与批量入口、端口/类型/更新时间等关键信息缺失，详情编辑区局促。目标是参照 dpanel 的 Compose 页面（图三～图六）重做，优先复用现有后端 API，后端尽量不改；本轮只产出分析报告，不改业务代码、不提交。

## 交付物

- `docs/container-compose-redesign.md`：完整中文分析报告（逐图拆解、现状盘点、差距、方案、分期、风险、验收）。
- 本轮不修改 `frontend/`、`agent/`、`core/` 业务代码，不 git commit / push。

## 1. dpanel 页面拆解（逐图）

### 图三 `899cf0a5…`：任务列表

- 信息架构：`Compose → 任务列表`；页面标题 + 右上「创建任务」主按钮；下方筛选行（`标识` 输入 + 重置/查询）；再下方批量条（`取消选择`、`批量操作`，右侧 `批量解绑`），未选中时批量项置灰。
- 表格结构：勾选列；`标识`（编排项目名，等宽/加粗）；`名称`（展示名，空为 `-`）；`对外访问`（蓝色描边「端口 N」徽标，聚合已发布端口）；`类型`（`本地任务`/`外部任务`/`挂载目录` 彩色标签）；`状态`（`运行中(n)` 绿色播放图标 / `等待部署` 橙色铃铛）；`更新时间`；`操作`（行尾纯图标：详情、编辑、关联/日志、删除，带 tooltip）。
- 表格工具条：右上刷新/重启/停止等图标；底部右侧分页。
- 交互特征：始终可见的行级操作列（非 hover 才出现）；状态、类型、端口一行内可读；批量选择驱动批量操作；列表本身不加载详情，点行才打开任务管理弹窗。
- 数据含义：`本地任务`=dpanel 管理的本地 YAML；`外部任务`=从 Docker compose 标签发现、无本地编排文件；`挂载目录`=从挂载目录扫描的编排；`等待部署`=有项目记录但无容器。

### 图四 `9e4d2c22…`：创建/编辑任务

- 全屏级抽屉/弹窗：顶部 `Compose 任务`，左侧表单、右侧 YAML 编辑器。
- 左表单：`任务标识`（必填，命名规则提示/校验）、`任务名称`；`任务类型` 单选：本地任务/远程地址/Git 仓库/挂载目录/应用商店/外部任务（带「查看帮助」）；三枚导入按钮：导入本地 YAML、导入远程 YAML、通过 docker run 命令；醒目提示「有环境变量时必须先在 YAML 声明」；`环境变量` 区（导入 env 文件、代码模式、`添加环境变量`）。
- 右编辑器：`挂载 YAML 文件` / `覆盖 YAML 文件` 两个 tab；深色等宽代码区、行号、占位提示，编辑即实时反馈。
- 底部：`取消` / `仅保存`（不部署）/ `保存`（保存并部署）；必填/非法时按钮置灰或内联报错。
- 校验与反馈：必填星号、字段级错误、YAML 内容为空/格式错误提示、保存前 compose config 校验、env 与 YAML 引用一致性。

### 图五 `d40e7134…`：docker run 命令导入

- 弹窗内深色代码编辑器，粘贴 `docker run …` 命令，底部 `取消`/`确定`，将命令解析为 compose 服务定义。属于创建流程的辅助入口。

### 图六 `3833ef2e…`：任务管理弹窗

- 覆盖在列表之上的居中弹窗，标题 `任务管理 <项目名>`。
- `容器管理` 分组：`更新镜像`（主色）、`删除容器`｜`重启`、`停止`、`暂停`、`日志`、`控制台`｜`删除`（分组式排布，危险操作靠右）。
- `任务管理` 分组：`编辑任务`（主色）、`目录`、`刷新`；右侧「自定义部署容器服务」入口。
- `容器列表`：`标识`、`端口`（徽标）、`状态`、`操作`（详情/日志/终端图标）；底部 `环境变量` 折叠区。
- 特征：所有项目级与容器级操作集中在一个弹窗，不跳页；操作对象与列表上下文不丢失。

## 2. 1Panel 现有实现盘点

### 前端

- 页面：[frontend/src/views/container/compose/index.vue](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/frontend/src/views/container/compose/index.vue)
  - `DockerStatus` 守卫 + `LayoutContent`；左栏（`el-col md:8`）卡片列表：名称、来源、创建时间、`runningCount/containerCount`、状态下拉（启动/停止/重启/重建）、目录/备份/删除；hover 才显示操作。
  - 右栏（`md:16`）：项目头部、容器表格（名称/状态/资源/终端/日志）、`编排/日志/环境变量` 三 tab、CodeMirror 编辑 + 保存（forcePull 确认）；多编排文件用下拉切换。
  - 新建时右栏切换为表单：来源 `编辑/路径选择/编排模板`、名称、目录名、路径、YAML、env、forcePull；提交先 `testCompose` 再 `upCompose`。
  - 复用弹窗：`TaskLog`、`FileList`、`DeleteDialog`、`ContainerInspectDialog`、`TerminalDialog`、`ContainerLogDialog`、`Backups`、`Uploads`。
- API：[frontend/src/api/modules/container.ts](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/frontend/src/api/modules/container.ts) 已有 `searchCompose`、`upCompose/createCompose`、`testCompose`、`composeOperate`、`composeUpdate`、`composePin`、`cleanComposeLog`、`loadComposeEnv`、`inspect`、`containerListStats`、`containerItemStats`、`containerOperator`、`upgradeContainer`、`imagePull`、镜像检查更新相关 API。
- 类型：[frontend/src/api/interface/container.ts](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/frontend/src/api/interface/container.ts#L349-L400)
  - `ComposeInfo` 含 `createdBy/containerCount/runningCount/configFile/workdir/composeFileExists/isPinned/path/containers/env`。
  - **缺口**：`ComposeContainer` 仅声明 `name/createTime/containerID/state`，但后端实际返回 `ports`；后端 `ComposeInfo` 无 `updatedAt`、无项目级聚合 `ports`、无显式 `type`。

### 后端（agent）

- 路由：[agent/router/ro_container.go](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/agent/router/ro_container.go#L55-L62)
  - `/compose/search`、`/compose`（创建）、`/compose/env`、`/compose/test`、`/compose/operate`、`/compose/clean/log`、`/compose/update`、`/compose/pin`。
- API：[agent/app/api/v2/container.go](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/agent/app/api/v2/container.go#L271-L353) 对应 handler；`Inspect`、`ContainerOperation`、`ImagePull`、`ContainerUpgrade`、容器日志/终端等路由同文件组内。
- Service：[agent/app/service/container_compose.go](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/agent/app/service/container_compose.go#L39-L189)
  - `PageCompose`：Docker `com.docker.compose.project` 标签聚合 + 本地 `model.Compose` 记录合并；解析 compose 文件路径、存在性、pin、容器/运行数；容器含 `containerID/name/state/createTime/ports`（`transPortToStr` → `docker.SimplifyPorts`）。
  - `TestCompose`：校验名称、重复、命令注入、项目名解析；不校验 YAML 语义。
  - `CreateCompose`：安全路径、env 落盘、记录落库，异步 task `compose.UpWithTask`。
  - `ComposeOperation`：`up/start/restart/stop/down/delete/rebuild`；删除可带文件并清记录。
  - `ComposeUpdate`：异步任务写 YAML → env → `compose up`，失败回滚旧文件。
  - `ComposePin`、`ComposeLogClean`、`LoadComposeEnv`。
- DTO：[agent/app/dto/container.go](file:///c:/Users/zghxi/Documents/GitHub/my-1panel/agent/app/dto/container.go#L306-L362)。
- core：仅通用转发/常量与文档引用，无 compose 专用逻辑，前端走 core 代理即可。

### 已可直接复用

列表/分页/搜索/pin、运行计数与状态、容器端口、容器详情、容器终端/日志/资源、项目启停/重启/重建/删除、YAML+env 保存与回滚、任务日志、新建（编辑/路径/模板）、备份、目录跳转、镜像拉取/升级/检查更新。

### 需要补的能力

1. 前端 `ComposeContainer.ports` 类型与展示（后端已有，零接口改动）。
2. 项目 `type` 与 `updatedAt`（前端可由 `createdBy + composeFileExists + path` 推导类型；更新时间暂只能近似或后端补字段）。
3. 「仅保存不部署」、项目重命名、批量操作、保存前 `compose config` 校验、远程/Git 导入、docker run 导入（均为可选增强，需后端）。
4. 后端排序固定为 pin + createdAt，前端表格列排序只对当前页有效。

## 3. 差距清单与改造方案（后端优先不动）

### 现有痛点 → 目标

| 现状 | dpanel 目标 | 方案 |
| --- | --- | --- |
| 左窄卡列表，hover 才出操作 | 全宽表格 + 常驻图标操作列 | 改为 `ComplexTable`/`el-table` 全宽列表 |
| 无勾选/批量 | 勾选 + 批量操作条 | 复用 `ComplexTable` selection，前端顺序调用现有 `composeOperate` |
| 无端口/类型/更新时间 | 对外访问徽标、类型标签、更新时间 | 聚合 `containers[].ports`；类型按 `createdBy` 推导；更新时间先展示 `createdAt` 或后端补 |
| 状态藏在 Dropdown | 状态列 + 行尾操作 | 状态列保留 `Status` 组件，操作独立成图标列 |
| 右侧编辑区局促 | 全屏创建/编辑 | 新建改全屏 `DialogPro`：左表单 + 右 CodeMirror；编辑改右侧抽屉 |
| 打开页即全量拉 stats | 按需加载 | 仅展开/选中项目时加载 `containerListStats` |
| 项目级操作与容器级操作分散 | 任务管理弹窗集中 | 详情抽屉/弹窗内分组：容器管理、任务管理、容器列表、环境变量 |

### 新页面结构

1. **列表页** `views/container/compose/index.vue`
   - 顶部：`创建编排`、`导入`、`批量操作`（选中后可用）、搜索、显示应用商店、刷新、列设置。
   - 表格列：勾选、标识、名称、对外访问、类型、状态、更新时间、操作（启动/停止/重启/重建/更新镜像/删除/备份/目录/日志/终端/详情）。
   - 行展开（`type="expand"`）显示容器迷你表（名称/端口/状态/操作）与环境变量摘要；点击标识打开详情抽屉。
2. **详情抽屉** `compose/components/compose-detail-drawer.vue`
   - 头部：名称/类型/pin/状态；操作条：启动、停止、重启、重建、更新镜像、删除、备份、目录、刷新。
   - Tabs：编排文件（多文件下拉 + CodeMirrorPro + 保存/forcePull）、日志（ContainerLog）、环境变量、容器（表格 + 终端/日志/详情/暂停/删除）。
3. **创建抽屉** `compose/components/compose-create-drawer.vue`
   - 左：名称/目录名/来源（编辑/路径/模板）/env/forcePull；右：YAML 编辑器；底部保存。保留现有 `testCompose → upCompose → TaskLog` 流程。
4. **任务管理弹窗** `compose/components/compose-task-dialog.vue`（可选）
   - 对齐图六的按钮分组；容器表格与 env 折叠区。若与详情抽屉重复，可作为抽屉内的操作分组实现。
5. **辅助组件**：`compose-ports.vue`（端口徽标/点击跳转）、`compose-type-tag.vue`、`compose-actions.vue`（图标下拉）。

### 接口与字段

- 一期零后端改动：
  - 前端补 `ComposeContainer.ports: string[]`。
  - 类型推导：`createdBy === 'Apps'` → 应用商店；`createdBy === '1Panel' && path` → 本地编排；其余 → 外部编排；`containerCount === 0` → 等待部署。
  - 更新时间：先用 `createdAt`，或取容器 `createTime` 最大值近似（标注非精确）。
  - 更新镜像：读取当前 `composeContent` 后调用 `composeUpdate`（`forcePull: true`，内容不变）；或对容器调用 `upgradeContainer`。
- 二期可选后端接口：
  - `POST /containers/compose/rename`（重命名项目/记录）。
  - `POST /containers/compose/pull`（forcePull + 重建，避免前端传整份 YAML）。
  - `POST /containers/compose/batch`（批量 start/stop/restart/delete，返回逐项结果）。
  - `POST /containers/compose/validate`（`docker compose config` 校验）。
  - `ComposeInfo` 增 `type`、`updatedAt`、`ports`（聚合）。
  - `POST /containers/compose/save`（仅保存不部署）。

### i18n 范围

- 复用现有：`commons.button.*`、`commons.operate.*`、`container.compose/composeFileMissing/includeAppstore/*`。
- 新增约 25–35 个 key：列表列（类型/对外访问/更新时间/等待部署/批量操作/取消选择）、创建抽屉（任务标识/任务名称/任务类型/导入本地 YAML/导入远程 YAML/docker run/仅保存）、任务管理（容器管理/任务管理/更新镜像/删除容器/编辑任务/目录/自定义部署）、校验提示。
- 文件：`zh.ts`、`en.ts`、`zh-Hant.ts` 必改；`ja/ko/es-es/pt-br/ru/tr/fa/ms/lo` 同步以保持 key 对齐（缺失会回退显示 key）。

## 4. 分期建议与工作量

| 阶段 | 内容 | 估算 |
| --- | --- | --- |
| P0 | 字段映射、类型补 `ports`、i18n key、页面骨架 | 0.5–1 人日 |
| P1 | 全宽列表、筛选、勾选/批量、常驻操作列、行展开 | 2–3 人日 |
| P2 | 详情抽屉（容器表/操作条/编排/日志/env）、创建抽屉 | 2–3 人日 |
| P3 | 任务管理弹窗、容器级操作、更新镜像、状态刷新 | 1–2 人日 |
| P4 | i18n 全量、移动端/窄屏、回归与自测 | 1 人日 |
| 合计 | 纯前端 | 约 6.5–10 人日 |

后端增强（可选，若做「仅保存/重命名/批量/校验/精确更新时间」）：+1–2 人日。

### 风险点

- **compose 解析**：多文件 `path` 为逗号拼接、`include`/`extends`、env 插值、相对路径；保存只写单文件，需保留多文件选择与缺失文件保护。
- **项目状态同步**：列表由 Docker 标签 + 本地记录合并；启停/更新为异步任务，操作后列表可能短暂陈旧；需任务完成后刷新/轮询，并处理部分运行、容器被重建/删除。
- **编辑冲突**：无版本号/ETag，多标签并发编辑为后写覆盖；后端仅在上行失败时回滚文件。建议二期加文件 mtime/hash 乐观锁。
- **权限**：`v-permission`、`host_file_view`、终端管理员限制必须沿用；批量删除/删除项目需二次确认。
- **App 商店编排**：`createdBy=Apps` 的 YAML/env 只读逻辑必须保留，避免误改应用商店配置。
- **性能**：`containerListStats` 全量拉取较重，改按需；批量操作是 N 次请求，需限流与逐项失败提示。
- **交互一致性**：页面属于容器模块子标签，抽屉/弹窗需不破坏路由与滚动；窄屏表格密集，需保留卡片/横向滚动降级。

## 5. 验收要点

- 列表：所有编排项目可见；勾选、搜索、显示/隐藏应用商店、pin、刷新正常；列含类型、端口徽标、状态（运行中(n)/部分运行/已停止/等待部署）、更新时间。
- 行操作：启动/停止/重启/重建/更新镜像/删除/备份/目录/日志/终端/详情均可用；危险操作二次确认；无权限时隐藏/禁用。
- 详情：容器列表状态/端口/资源正确；编排文件可切换、编辑保存、forcePull、失败回滚与任务日志；env 可改；App 商店只读。
- 创建：编辑/路径/模板三种来源、校验、任务日志、创建后列表刷新；YAML 为空/非法有提示。
- 批量：选中后批量启停/重启/删除可用或明确置灰原因；部分失败有汇总提示。
- 回归：容器页、Docker 状态、文件管理器目录跳转、终端、备份不受影响。
- 构建：前端构建脚本通过；后端无改动时 `agent`/`core` 编译通过。i18n 无硬编码文案。

## 执行步骤（本轮）

1. 按上述结构生成 `docs/container-compose-redesign.md`。
2. 不修改业务代码，不 commit/push。
3. 回复给出结论摘要与文档链接。

## Verification

- 确认 `docs/container-compose-redesign.md` 存在且覆盖 5 个要求章节。
- 确认 `git status` 仅新增该文档（无业务代码改动）。
- 文档中的文件/行号引用与实际仓库一致。
