# 计划：计划任务容器操作（阶段一）+ 1Panel 镜像 Compose（阶段二）

## Context

需求二是让 1Panel 的“计划任务”支持按 cron 对 Docker 容器 / Compose 项目执行 start、stop、restart、update。现有 cron 已有完整的调度、任务记录、日志、告警链路，但缺少容器目标字段、同步执行入口和前端目标选择。`ContainerOperation` 目前异步执行并立即返回，计划任务直接调用会导致记录提前写成成功，因此必须抽出同步执行路径。阶段一完成并推送后，阶段二再用仓库内 Dockerfile + docker-compose 构建并启动本项目的镜像，供用户直接打开界面验收。本轮不处理私有仓库适配，也不清理 `backend/__debug_bin` 历史文件。

## 阶段一：需求二后端

### 1. 模型 / 迁移 / DTO

- `agent/app/model/cronjob.go`：`Cronjob` 增加
  - `ContainerTargetType string`（container | compose）
  - `ContainerTarget string`（容器名 / Compose 项目名）
  - `ContainerOperation string`（start | stop | restart | update）
- 新增 `agent/init/migration/migrations/cronjob_container_operation.go`：`AutoMigrate(&model.Cronjob{})`，ID 形如 `20261107-cronjob-container-operation`。
- `agent/init/migration/migrate.go`：迁移列表末尾注册。
- `agent/app/dto/cronjob.go`：`CronjobOperate`、`CronjobInfo`、`CronjobTrans` 增加 3 字段；`CronjobOperate` 增加可选 `Status string`（创建时是否启用）。

### 2. 容器同步执行能力（复用而非重写）

- `agent/app/service/container.go`：
  - 保留 `ContainerOperation` 的 API 异步行为。
  - 新增 `ContainerOperationSync(ctx context.Context, t *task.Task, names []string, operation string) error`：直接创建 Docker client，沿用 `containerOperationLock` 逐项加锁执行 start/stop/restart 等操作，失败即返回，日志写进传入的 `*task.Task`。
- `agent/app/service/container_update.go`：
  - 从 `ContainerUpgrade` 的单项执行体抽出 `upgradeContainerByClient(ctx, t, cli, name, image)`（加锁、inspect、配置克隆、网络恢复、`switchContainerWithRecovery`、缓存刷新、清理告警）。
  - 新增 `UpgradeContainerSync(ctx, t, name, image string, forcePull bool) error`：建 client、按需拉镜像、调用上述单项逻辑；API `ContainerUpgrade` 改为复用同一单项逻辑，行为不变。

### 3. 计划任务执行

- `agent/app/service/cronjob_helper.go`：
  - `loadTask` 增加 `case "container": err = u.handleContainer(*cronjob, taskItem)`。
  - 新增 `handleContainer(cronjob, taskItem)`，用 `taskItem.AddSubTaskWithOps(...)` 包一层同步执行；目标/操作非法时返回明确错误。
  - container：
    - start/stop/restart → `ContainerOperationSync`。
    - update → inspect 取当前 `Config.Image`，调用 `UpgradeContainerSync(ctx, t, name, image, true)`（强制拉最新）。
    - 若容器带 1Panel 应用商店标签，记录警告并跳过（避免绕过应用升级流程）。
  - compose：
    - 按项目名 `composeRepo.GetRecord(repo.WithByName(target))` 取 `model.Compose.Path`；不存在返回错误。
    - start/stop/restart → `ComposeOperation`（同步）。
    - update → `compose.UpWithTask(path, t, true, target)`（内部先拉镜像再 `up -d`）。
  - 所有失败返回 error，交给 `HandleJob` 写失败记录并告警。

### 4. 创建/更新/导入导出/告警

- `agent/app/service/cronjob.go`：
  - `Create`：三个容器字段随 `copier` 自动透传；按 `req.Status` 决定是否 `StartJob`（默认启用，禁用则 `EntryIDs` 为空）。
  - `Update`：`upMap` 写入三个字段。
  - `Export`：`CronjobTrans` 填充三个字段。
  - `Import`：构造时写入三字段，旧文件默认 `container` / `restart`；新增 `case "container"` 校验容器存在或 Compose 记录存在，不存在置 `StatusPending`。
- `agent/utils/alert/alert.go`：`cronJobAlertTypes` 加 `"container"`，`GetCronJobTypeName` 加显示名。
- `agent/i18n/lang/{en,zh,zh-Hant}.yaml`：补充容器任务相关任务名/错误文案（沿用现有 key 风格）。

## 阶段一：前端

- `frontend/src/views/cronjob/cronjob/helper.ts`：`cronjobTypes` 增加 `container`；`loadDefaultSpec`/`loadDefaultSpecCustom` 默认每天 02:30（`30 2 * * *`）。
- `frontend/src/views/cronjob/cronjob/operate/index.vue`：
  - 新增 `v-if="form.type === 'container'"` 卡片：目标类型 radio（容器 / Compose）、目标可搜索 select、操作 radio（启动/停止/重启/更新）。
  - 目标选项：容器复用 `listContainer()`；Compose 复用 `searchCompose({ page:1, pageSize:1000, info:'' })`；切换类型清空目标并重载。
  - `form` 增加 `containerTargetType: 'container'`、`containerTarget: ''`、`containerOperation: 'restart'`，编辑时从 `loadCronjobInfo` 回填。
  - 创建卡片增加“启用”开关（默认开启），提交 `status`。
  - `onSubmit` 直接提交三字段（`copier` 后端回填）。
- `frontend/src/api/interface/cronjob.ts`：`CronjobInfo`/`CronjobOperate`/`CronjobTrans` 增加三字段；`CronjobOperate` 增加 `status?: string`。
- `frontend/src/views/cronjob/cronjob/import/index.vue`：导入白名单加 `container`。
- `frontend/src/lang/modules/{en,zh,zh-Hant}.ts`：补充 `cronjob.container`、`containerTargetType`、`containerTarget`、`containerOperation`、启用开关文案。

## 阶段一：验证与提交

1. `agent/`：`$env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build ./...`
2. `core/`：同上。
3. `frontend/`：Node 22 执行 `npx -y node@22 ./node_modules/vite/bin/vite.js build --mode production`。
4. 仅 stage 本次相关文件，提交英文 conventional commit，`git push origin dev-v2`（不 force）。
5. 终端报告：改动清单、构建结果、提交 hash、推送状态、待决问题。

## 阶段二：Docker Compose 构建并启动

- 新增 `Dockerfile`（多阶段）：
  - Node 22 构建 `frontend`，产物落到 `core/cmd/server/web`。
  - Go 交叉编译 `agent` 与 `core`（linux/amd64，CGO_ENABLED=0）。
  - 运行阶段基于精简 Linux 镜像，包含必要工具（docker CLI、compose 插件可选说明），暴露端口，时区默认 `Asia/Shanghai`。
- 新增 `docker-compose.yml`：
  - 服务名 `1panel`，镜像名 `my-1panel:local`。
  - 端口映射（按 1Panel 默认端口，宿主端口可配）。
  - 数据卷：`/opt/1panel` 持久化。
  - 环境变量：时区、运行目录等。
- 构建并启动：
  - `docker compose -f docker-compose.yml build`
  - `docker compose -f docker-compose.yml up -d`
- 报告 compose 路径、镜像名/标签、启动命令、访问地址、首次登录方式（初始用户名/密码获取方式）。
- 若 Docker daemon 不可用或缺构建链路，如实说明卡点及替代方案，不伪造结果。
