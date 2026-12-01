# 编排页二期调整计划

## Context

用户查看已部署的「容器 → 编排」页面后提出 8 项 UI/交互调整，并拍板 3 项功能补齐：

1. 第一列“标识”改名为“名称”（与容器页统一）。
2. 原“名称”列改名为“描述”（与容器页统一，复用 `commons.table.description`）。
3. 删除名称单元格下方的副行内容，只保留主名称（保留缺文件警告与 pin 图标）。
4. 删除容器名称前的展开/折叠箭头（移除 `type="expand"` 列）。
5. 操作列补充“日志”“终端”，保留“详情”与“更多”。
6. 恢复常驻“批量操作”菜单，未勾选时置灰。
7. 创建编排弹窗由全屏改半屏；涉及弹窗/抽屉一律半屏，不做全屏。
8. 功能：创建面板提供“仅保存”和“保存并部署”；新增 docker run 命令导入；批量操作新增“批量删除”（二次确认 + 逐项汇总）。

约束：不为“描述”新增后端字段（映射现有 `configFile` 文件名）；仅“仅保存”需要最小后端改动（文件/.env/记录落库都在后端 `CreateCompose`）。完成后生产构建通过、12 语言 key 对齐、分批提交推送 `origin/dev-v2`。

## 后端改动（仅“仅保存”必需）

### 1. `agent/app/dto/container.go`
`ComposeCreate` 增加：

```go
OnlySave bool `json:"onlySave"`
```

### 2. `agent/app/service/container_compose.go`
`CreateCompose` 在 `saveComposeRecord(recordName, req.Path)` 成功后：

```go
if req.OnlySave {
    return nil
}
```

跳过 `task.NewTaskWithOps` 与 `compose.UpWithTask`。原因：编排 YAML、`.env`、`model.Compose` 记录均由该接口落盘/落库，纯前端无法实现“仅保存”。

## 前端改动

### 3. `frontend/src/api/interface/container.ts`
`ComposeCreate` 增加 `onlySave?: boolean;`。

### 4. `frontend/src/views/container/compose/index.vue`
- 第一列 label 改为 `$t('commons.table.name')`。
- 第二列 label 改为 `$t('commons.table.description')`，内容仍为 `configName(row)`。
- 删除 `el-table-column type="expand"` 整块及 `.compose-expand`、`.compose-port-list` 相关未用样式（名称单元格只保留 `el-link` + 缺文件警告 + pin）。
- 操作列在“详情”旁新增“日志”（`openDetail(row, 'log')`）与“终端”（打开第一个运行中容器的终端，无运行中则取第一个容器；无容器提示 `container.composeNoContainer`）。
- 左侧工具栏新增常驻批量操作下拉：

```vue
<el-dropdown trigger="click" :disabled="selectedRows.length === 0" @command="batchOperate">
  <el-button :disabled="selectedRows.length === 0" v-permission>
    {{ $t('container.composeBatchOperate') }} <el-icon><ArrowDown /></el-icon>
  </el-button>
  ...
</el-dropdown>
```

菜单项：启动、停止、重启、删除。移除原有“选中后才出现的批量条”（勾选数量信息仍保留在表格勾选状态即可）。
- `batchOperate` 支持 `'up' | 'stop' | 'restart' | 'delete'`：
  - 删除使用 `ElMessageBox.confirm($t('container.composeBatchDeleteConfirm', [rows.length]))`，逐项 `composeOperate({operation:'delete', withFile:false, force:false})`。
  - 全部成功后 `MsgSuccess($t('container.composeBatchResult', [success, failures.length]))`；有失败则 `ElMessageBox.alert` 汇总每个失败项，不能静默。
- `TaskLog` 宽度 `70%` → `50%`。
- `ContainerLogDialog` 传 `size="50%"`（组件增加可选 size 参数，默认保持 `60%` 不影响容器页）。

### 5. `frontend/src/views/container/compose/detail/index.vue`
- `DrawerPro size="60%"` → `size="50%"`。
- `TaskLog` 宽度 `70%` → `50%`；`ContainerLogDialog` 传 `size="50%"`。

### 6. `frontend/src/views/container/compose/create/index.vue`
- `DrawerPro size="full"` → `size="50%"`；`.compose-create__form` 宽度由 `420px` 改为 `clamp(220px, 38%, 360px)`，编辑器自适应；容器高度 `calc(100vh - 130px)` 保留。
- 底部按钮：
  - 编辑模式：取消 / 保存（沿用 `composeUpdate` + TaskLog）。
  - 创建模式：取消 / 仅保存 / 保存并部署（主按钮）。
  - “仅保存”：走 `testCompose` 校验后调用 `upCompose({...form, onlySave:true})`，成功提示 `composeOnlySaveSuccess`，不打开 TaskLog。
  - “保存并部署”：现有 `testCompose → upCompose` + TaskLog 流程。
- 表单编辑区头部新增“导入 docker run”按钮（`v-if="!isEdit"`），打开半屏导入弹窗；解析成功后回填 `form.file`。

### 7. 新增 `frontend/src/views/container/compose/create/docker-run.ts`
纯函数 `parseDockerRun(command: string): { yaml: string; warnings: string[] }`：
- Shell 分词：单/双引号、反斜杠续行、`--flag=value`、组合短参数（`-it`、`-dit`）。
- 支持：`--name`（服务名 + `container_name`）、镜像、`-p/--publish` → `ports`、`-v/--volume` → `volumes`（命名卷自动补顶层 `volumes`）、`--mount`（bind/volume）、`-e/--env` → `environment`、`--restart`、`--network/--net`（host/none/bridge 用 `network_mode`；自定义网络写顶层 `networks` + `external: true`）、`-w/--workdir`、`-u/--user`、`--hostname`、`--privileged`、`--cap-add/--cap-drop`、`--entrypoint`、`--label`、`--platform`、`-m/--memory` → `mem_limit`、`--cpus`、`--read-only`、`--tmpfs`、`--device`、`--sysctl`、`--ulimit`、`--dns`、`--add-host`、`-i/-t` → `stdin_open`/`tty`、`-d` 忽略、镜像之后的 token → `command` 数组。
- 明确不支持并写入 warnings（不静默）：`--env-file`、`--rm`、`--pull`、`--link`、`-P/--publish-all`、`--network-alias`、`--health-*`、`--gpus`、`--secret`、`--config` 等未知参数。
- 校验：无镜像时返回错误提示 `composeDockerRunNoImage`；引用未知值同样列入 warnings。
- YAML 生成用 `JSON.stringify` 双引号转义，保证合法 YAML；服务字段顺序固定。

### 8. 新增 `frontend/src/views/container/compose/create/docker-run-dialog.vue`
- `el-dialog width="50%"`（半屏），粘贴 textarea + 示例占位符。
- 底部：取消 / 解析并导入。
- 解析结果：有 error 显示 `ElAlert`；有 warnings 用列表展示“以下参数未支持或已忽略”，并提供“仍然导入”按钮；无 warnings 直接 emit `import`。
- emit `import(yaml)` 回填 `create/index.vue` 的 `form.file` 并切换 `form.from='edit'`。

### 9. `frontend/src/components/log/container-drawer/index.vue`
- `acceptParams` 增加可选 `size?: '50%' | '60%'`，`DrawerPro :size` 使用传入值，默认 `60%`；compose 两处调用传 `50%`。

## i18n（12 个文件同步 key）

新增到 `container` 模块（zh/en/zh-Hant 本地化，其余 9 语言英文值）：
- `composeBatchOperate` 批量操作
- `composeBatchDelete` 批量删除
- `composeBatchDeleteConfirm` 将删除已选择的 {0} 个编排（保留编排文件），是否继续？
- `composeOnlySave` 仅保存
- `composeSaveAndDeploy` 保存并部署
- `composeOnlySaveSuccess` 编排已保存，未部署
- `composeImportDockerRun` 导入 docker run 命令
- `composeDockerRunPlaceholder` 粘贴 docker run 命令，例如 docker run -d -p 8080:80 nginx:latest
- `composeDockerRunParse` 解析并导入
- `composeDockerRunInvalid` 无法解析该命令
- `composeDockerRunNoImage` 未识别到镜像名称
- `composeDockerRunUnsupported` 以下参数暂不支持或已忽略
- `composeDockerRunSuccess` 已根据 docker run 命令生成编排文件

（“描述”复用现有 `commons.table.description`。）

## 验证

1. 后端：`cd agent && go build ./...`（确认 DTO/service 编译通过）。
2. 前端生产构建：`cd frontend && npx -y node@20 node_modules/vite/bin/vite.js build --mode production`。
3. 类型检查新增文件：`npx -y node@20 node_modules/vue-tsc/bin/vue-tsc.js --noEmit`（忽略仓库既有无关错误，确认编排页新增文件无新增错误）。
4. 人工核对：
   - 列名与副行、展开箭头、日志/终端。
   - 未勾选批量操作置灰；勾选后启动/停止/重启/删除可用；批量删除逐项结果。
   - 创建抽屉为 50% 宽；仅保存不产生任务日志且列表状态为等待部署；保存并部署打开任务日志。
   - docker run 粘贴 `docker run -d --name web -p 8080:80 -v data:/data -e A=B --restart unless-stopped nginx:latest` 生成正确 YAML；含 `--env-file` 时出现警告提示。
5. 三语 key 对齐：脚本或 grep 比对 12 个语言文件的 `container` 模块新增 key。

## 提交与推送

分 3 批提交，推送到 `origin/dev-v2`（不 force push）：
1. `feat(compose): support save-only compose creation`（后端 DTO/service + API 类型 + 仅保存按钮）。
2. `feat(compose): refine compose list and batch actions`（列表列名/展开列/日志终端/批量菜单/批量删除/半屏抽屉 + i18n）。
3. `feat(compose): import docker run command`（解析工具 + 弹窗 + i18n）。

最后清理仓库根目录临时截图 `.tmp_name_crop.png`、`.tmp_target_crop.png`、`.tmp_current_crop.png`。
