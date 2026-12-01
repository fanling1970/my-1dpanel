# 容器页 UX 重写方案（B 路线）

> 目标：用 1Panel 自有技术栈（Vue 3 + Element Plus）重写 `frontend/src/views/container`，
> 交互参考 dpanel，后端复用既有 agent handler，不合并 dpanel 的 Go 代码。
>
> 基线：`dev-v3`，HEAD `07038626a`。
> 本文档基于对当前代码的逐处核对；**已修正上一版审计中的一处错误判断**（见 §1.4）。

---

## 1. 现状审计（已核对）

### 1.1 主页面

`frontend/src/views/container/container/index.vue`

| 指标 | 值 |
| --- | --- |
| 行数 | 1368 |
| 字节 | 56974 |
| 换行符 | CRLF |

单文件承担：状态标签筛选、表格视图、卡片视图、批量操作、轮询、分页搜索、权限判断。

### 1.2 状态列（`prop="state"`，min-width 150）

**已实现**每行状态下拉，用 `el-dropdown` + `Status` 组件（`v-permission`、`:operate="true"`）：

| 菜单项 | 禁用判定 | 动作 |
| --- | --- | --- |
| 启动 | `checkStatus('start', row)` | `onOperate('start', row)` |
| 停止 | `checkStatus('stop', row)` | `onOperate('stop', row)` |
| 重启 | `checkStatus('restart', row)` | `onOperate('restart', row)` |
| kill | `checkStatus('kill', row)` | `onOperate('kill', row)` |
| pause | `checkStatus('pause', row)` | `onOperate('pause', row)` |
| unpause | `checkStatus('unpause', row)` | `onOperate('unpause', row)` |

采用惰性渲染：`handleStatusDropdownVisibleChange(containerID, visible)` 控制
`activeDropdownContainerId`，仅展开时才挂载菜单。

### 1.3 操作列与批量

- 操作列：`fu-table-operations`，`buttons` 数组（约 1180 行）当前为 **终端 / 日志 / 升级**
- `onOperate(op, row)` 签名支持传单行；`row` 为空时回落到 `selects`（批量）
- 批量：`batchOp`、`batchNames`，最终统一走
  `containerOperator({ names, operation, taskID })` → `openTaskLog(taskID)` → `search()`

### 1.4 错误更正

上一版本文档写过「高频动作藏在批量下拉里，需先勾选」。**该判断不准确**：
列表每行状态列已有独立下拉，启动/停止/重启在行内即可完成，无需勾选。
真实差距只是**点击深度**：dpanel 为 1 次点击（行内图标），当前为 2 次（展开下拉→选菜单项）。

### 1.5 可复用 API

`api/modules/container.ts` 导出 56 个函数，关键项：
`searchContainer`、`listContainer`、`loadContainerStatus`、`containerListStats`、
`containerItemStats`、`containerStats`、`containerOperator`、`loadContainerInfo`、`inspect`、
`createContainer`、`updateContainer`、`containerRename`、`cleanContainerLog`、
`checkContainerImageUpdate`、`ignoreContainerImageUpdate`、`listContainerFiles`、
`getContainerFileContent`、`downloadContainerFile`、`containerPrune`。

结论：后端能力充足，B 路线工作量集中在前端组织方式。

### 1.6 i18n 现状

- `container.start` / `container.stop` / `container.restart` 在 `lang/modules/zh.ts`(147–149)、`en.ts`(154–156) 已存在
- 模板另用 `commons.operate.start` / `commons.operate.stop` / `commons.button.restart`
- 新增文案必须走 `$t()`，并同步各语言键

### 1.7 真实待改进项

1. **单文件 1368 行**，模板/逻辑/样式高度耦合，无法拆分测试与并行开发
2. **状态动作 2 次点击**（下拉），未达 dpanel 的行内直给
3. **`DockerStatus` 卡片**常驻容器页（`index.vue:3`），配置页 `setting/index.vue:272` 也 import，职责边界不清
4. 表格视图与卡片视图各自维护操作分支，存在重复

---

## 2. dpanel 对标（仅交互参考）

| 维度 | dpanel | 1Panel 现状 | 差距 |
| --- | --- | --- | --- |
| 启动/停止/重启 | 行内图标，1 次点击 | 状态下拉，2 次点击 | 中 |
| 状态下拉内的扩展动作 | 有 | 已有 kill/pause/unpause | 无 |
| 资源占用 | 行内实时 | 需 `loadSize()` 主动触发 | 中 |
| 详情 | 抽屉 + tab | 独立路由页 | 中 |
| 批量 | 顶部浮动条 | 已有 | 小 |

---

## 3. 分阶段实施

### Phase 1 — 组件拆分（行为零变化）

```
views/container/container/
├── index.vue                   # 仅编排：状态、数据加载、事件分发
├── composables/
│   ├── useContainerList.ts      # 列表 / 分页 / 搜索 / 状态标签
│   ├── useContainerStats.ts     # 资源占用轮询（复用 visibilitychange 暂停）
│   └── useContainerActions.ts   # onOperate / checkStatus / containerOperator 封装
└── components/
    ├── ContainerTable.vue
    ├── ContainerCard.vue
    ├── ContainerCardGrid.vue
    ├── ContainerToolbar.vue
    └── ContainerStatusCell.vue  # 现有状态下拉抽出，供表格与卡片共用
```

验收：`npm run build` 通过；接口调用序列与拆分前一致。

### Phase 2 — 行内一键动作（拿回 dpanel 手感）

- 在状态列**保留**现有下拉的前提下，另加 启动/停止 两个行内图标按钮
- 状态驱动显隐：`running` → 显示「停止」；`stopped/exited` → 显示「启动」
- 复用 `onOperate` 与 `checkStatus`，不新增接口
- 危险动作（kill/remove）留在下拉，不放行内
- 保留 `v-permission`

验收：常用启停从 2 次点击降为 1 次；下拉能力不回退。

### Phase 3 — 资源可视化

- 状态色点：running 绿 / exited 灰 / restarting 黄 / unhealthy 红
- 资源占用改为视口内自动轮询，间隔下限 10s，沿用 `visibilitychange` 暂停
- 卡片视图补轻量曲线（基于 `containerStats`）

### Phase 4 — 详情抽屉化

- 容器详情改抽屉 + tab：概览 / 日志 / 终端 / 文件 / 环境变量
- 复用 `loadContainerInfo`、`inspect`、`listContainerFiles`、`DownloadFile`

### Phase 5 — DockerStatus 归位

- 容器页移除常驻卡片，改为 Docker 异常时顶部告警条
- 同步清理 `setting/index.vue` 的 `DockerStatus` 依赖

---

## 4. 技术约束

- 不引入新 UI 框架，沿用 Element Plus
- 不改后端契约，全部走现有 56 个 API
- 新增文案走 `$t()` 并补 i18n
- 写操作保留 `v-permission`
- 不合并 dpanel 代码，仅参考交互（规避再分发风险）
- 文件为 CRLF，改动需保持行尾一致，避免整文件 diff

## 5. 风险

| 风险 | 影响 | 应对 |
| --- | --- | --- |
| 拆分引入回归 | 高 | Phase 1 行为零变化，先单独合并再动交互 |
| 轮询加重面板负载 | 中 | 视口内才轮询 + 间隔下限 10s |
| 多节点路径遗漏 | 中 | 所有 API 保留 `currentNode` 透传，卡片视图同支持 |
| CRLF 被改写 | 低 | 提交前 `git diff --stat` 确认非整文件变更 |

## 6. 验收总标准

- [ ] `npm run build` 无错误、无新增 TS 报错
- [ ] 启停 1 次点击可达，且原下拉能力不回退
- [ ] 批量、置顶、体积加载、镜像更新检查行为不回退
- [ ] 多节点切换指向正确节点
- [ ] 新增文案已补 i18n
- [ ] diff 中无整文件行尾翻转
