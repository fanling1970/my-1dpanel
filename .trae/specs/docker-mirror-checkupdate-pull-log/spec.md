# 镜像加速落地宿主机 / 检查更新只读 / 拉取日志可判定 —— 规格说明

## 1. 背景

用户在 OpenWrt aarch64 路由器上以容器方式运行面板（`docker-compose.yml`：`privileged: true`、`pid: host`、`- /:/host` 可写挂载、`/var/run/docker.sock` 挂载），数据目录 `/mnt/mmcblk0p27/my-1panel`，分支 `dev-v2`。新镜像实测出三个问题：

1. 容器-配置-镜像加速：填好后点确认报错；再点一次提示成功，但 Docker 没有重启；宿主 `/etc/docker/daemon.json` 是**目录**，手动重启 Docker 后仍是目录。
2. 容器详情点「检测更新」，提示有更新后容器列表自动刷新，该容器显示「已停止」。
3. 编排创建并部署的日志看不出是否走了加速拉取。

## 2. 根因（已定位）

### 2.1 加速配置写进了面板容器自己的文件系统

`agent/constant/container.go` 中 `DaemonJsonPath = "/etc/docker/daemon.json"`，`agent/app/service/docker.go` 的 `UpdateConf` / `createIfNotExistDaemonJsonFile` / `UpdateLogOption` / `UpdateIpv6Option` / `UpdateConfByFile`、`agent/app/service/image_repo.go`、`agent/app/api/v2/docker.go` 全部直接读写这个常量。面板跑在容器里，所以写入的是**面板容器**的 `/etc/docker/daemon.json`，宿主机 Docker 读的 `/etc/docker/daemon.json` 从未被写入 —— 这就是「加速配置只在面板里」的原因。宿主根目录实际挂在 `/host`（`agent/middleware/file_virtual_root.go` 的 `HostFileRoot`）。

### 2.2 为什么会是目录

面板代码只会 `os.Create`（只能建文件），不会创建同名目录；`os.WriteFile` 写目录会报 `is a directory`。因此该目录不是面板本轮创建的，最可能是历史上某份 compose/host 部署把 `daemon.json` 当**文件**做了 bind mount，而当时宿主机上该文件不存在 —— Docker 在 bind mount 源不存在时会自动创建**目录**；也可能是手工 `mkdir`。手动重启 Docker 不会改变文件系统结构，所以重启后仍是目录。

### 2.3 错误为什么被吞成「操作成功」

`UpdateConf` 中：

```go
if string(newJson) == string(file) { return nil }
```

- 第一次点击：内容变化 → 写文件 → `validateDockerConfig()`（容器内没有 `dockerd`，直接跳过）→ `controller.HandleRestart("docker")`。面板镜像基于 `alpine`，无 systemd/openrc，返回 `not support such manager initialization`，前端弹错。
- 第二次点击：`newJson` 与已写入的 `file` 完全相同 → 命中上面的短路，直接 `return nil`，既不校验也不重启 → 前端提示操作成功，Docker 实际未重启。
- 两条路径写的都是容器内文件，宿主机永远不生效。

### 2.4 检查更新是否导致容器停止

后端 `agent/app/service/container_image_check_update.go` 的 `CheckContainerImageUpdate` / `checkContainerImageUpdate` / `saveContainerImageCheckUpdates` 仅执行 `ContainerInspect`、`ImageInspect`、registry HTTP 请求与 DB upsert；全仓库 `ContainerStop` 只出现在 `container.go` 的 `operate` 路径，检查更新链路不可达。前端 `inspect/index.vue` 的 `handleUpdateMenu('check')` → `refreshImageUpdate(true)` 只调用 `checkContainerImageUpdate` 并 `emit('search')`，父级 `loadContainers` 只调 `loadContainerStatus` / `searchContainer` / `containerListStats`，均为只读。

图六证据：该容器（`moontv-core`，`ghcr.io/moontv/moontv-plus:latest`）重启策略为「失败后重启（默认重试 5 次）」（`on-failure:5`），上一次停止时间 `2026-11-13 21:21:53`，启动时间 `2026-10-24 21:24:11`。`on-failure` 容器在 **dockerd 重启后不会被自动拉起**（只有 `always` / `unless-stopped` 会被 Docker 恢复），与用户修复 daemon.json 时手动重启 Docker 的时间点吻合。因此「检查更新导致停止」不成立：检查更新是只读的，刷新只是如实显示了 Docker 重启后未被拉起的容器状态。

修复方向：在该链路加入**运行状态前后对比日志**作为回归证据，并在代码/前端层面明确保证检查更新只读。

### 2.5 编排拉取日志

`docker.BuildImagePullCandidates` 只对 Docker Hub 官方镜像返回加速候选；`ghcr.io/fanling1970/my-website:latest` 不是 Docker Hub 镜像，按设计不加速。现有日志在这种场景下与「未配置加速」无法区分，需要补两条显式日志。

## 3. 变更清单（精确到文件与函数）

### 3.1 `agent/init/hook/hook.go` — `initDockerConf()`

- 新增宿主路径解析：当 `containerenv.InContainer()` 为真且 `/host/etc` 存在时，把 `constant.DaemonJsonPath` 置为 `/host` + 原路径（即 `/host/etc/docker/daemon.json`）。
- snap 检测改为判断宿主侧 `/host/var/snap/docker/current/config/daemon.json` 是否存在，存在则用该宿主路径；原生（非容器）部署保持原逻辑。
- 启动日志打印最终路径：`global.LOG.Infof("docker daemon.json path: %s", constant.DaemonJsonPath)`，便于用户在日志中确认。
- 由于所有调用点都引用该常量，快照/GPU/API 等读写点会一并切换到宿主真实文件。

### 3.2 `agent/utils/controller/controller.go` — 新增 `RestartDocker() error`

- 非容器环境：沿用 `HandleRestart("docker")`。
- 容器环境：`nsenter -t 1 -m -u -i -n -p -- /bin/sh -c "<脚本>"` 进入宿主 mount/pid 命名空间，脚本依次尝试：
  1. `systemctl restart docker`
  2. `/etc/init.d/docker restart`（OpenWrt）
  3. `rc-service docker restart`
  4. 全部不可用则输出错误并 `exit 127`
- 命令超时 120s，失败时返回包含**宿主命令输出**的 error。
- 重启后轮询 `docker.NewDockerClient()` + `Ping`（1s 间隔，最长 60s）确认 Docker 已恢复；未恢复返回明确错误，不再静默成功。

### 3.3 `agent/app/service/docker.go`

- `createIfNotExistDaemonJsonFile()`：`os.Stat` 命中目录时：
  - 空目录 → `os.Remove` 删除后创建文件；
  - 非空目录 → 返回明确错误：`/etc/docker/daemon.json 在宿主机上是目录且非空，请先备份并移走其中内容后重试`（提示实际路径与备份建议）。
- `UpdateConf()`：
  - 删除 `if string(newJson) == string(file) { return nil }` 短路，仅在内容变化时写文件；
  - `withRestart == true` 时**无论内容是否变化都执行重启**，并如实返回重启/恢复校验结果；
  - 重启失败时恢复旧内容并再次尝试重启，错误包含失败原因与命令输出。
- `UpdateLogOption()` / `UpdateIpv6Option()` / `UpdateConfByFile()` / `UpdateFirewallBackend()`：`controller.HandleRestart("docker")` 全部替换为 `controller.RestartDocker()`。
- 写文件前统一 `os.MkdirAll(path.Dir(...))`，兼容 OpenWrt 宿主默认没有 `/etc/docker` 的情况。

### 3.4 `agent/app/service/container_image_check_update.go`

- `CheckContainerImageUpdate` 增加注释：该链路必须保持只读，禁止调用任何容器生命周期接口。
- 在检查前后各取一次 `ContainerInspect`，比较 `State.Status` 与 `RestartCount`；发生变化时记录 `global.LOG.Warnf("image update check changed container state: %s -> %s", before, after)`，为后续复现提供证据。

### 3.5 `frontend/src/views/container/container/inspect/index.vue`

- 审计并保证 `handleUpdateMenu('check')` 只调用 `refreshImageUpdate(true)`，不触发 `handleUpgrade` / `handleOperate`。
- 检查完成后的 `emit('search')` 仅刷新列表；容器详情只重新拉取 inspect，不调用任何生命周期接口。
- 若发现误触（例如下拉项点击冒泡到「更新」按钮），以事件阻断修正。

### 3.6 拉取日志可判定（问题 3）

- `agent/utils/docker/accelerate.go`：新增 `IsDockerHubImage(imageName string) bool`（复用现有 registry 判定逻辑）。
- `agent/app/service/image_pull_accelerate.go` 的 `pullImageWithAccelerate`：
  - 非 Docker Hub：`logPullAccelerate(t, fmt.Sprintf("image %s is not from Docker Hub, skip accelerate", imageName))`；
  - Docker Hub 但未配置加速地址：`logPullAccelerate(t, fmt.Sprintf("no accelerate url configured, pull image %s directly", imageName))`；
  - 保留现有 `pull image %s via accelerate %s` 成功/失败行。
- `agent/utils/compose/accelerate.go`：同一 compose 拉取入口补相同两条日志（函数名以实际文件为准）。
- 最终用户可见判定方法：日志出现 `via accelerate <加速地址>/<镜像>` 即走了加速；只有 `Starting pull / Pull complete / Download complete` 而没有该行，说明未走加速（非 Docker Hub 镜像或未配置加速地址）。

## 4. 验证步骤

1. `cd agent && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...`
2. `cd core && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...`
3. `cd frontend && npx -y node@20 node_modules/vite/bin/vite.js build --mode production`
4. 路由器手工验证：
   - 文件管理器确认 `/etc/docker/daemon.json` 变为**文件**且内容包含 `registry-mirrors`；
   - 面板保存加速后返回成功且 Docker 确实重启（`docker info` 可访问、容器按重启策略恢复）；
   - 保存失败时（如非空同名目录）前端显示明确错误，不再提示成功；
   - 详情页检测更新前后容器 `State.Status` 不变；
   - 编排拉取 Docker Hub 镜像时日志出现 `via accelerate`，ghcr.io 镜像出现 `not from Docker Hub, skip accelerate`。

## 5. 风险与约束

- 依赖 `privileged: true` + `pid: host` + `/:/host` 可写挂载（当前 `docker-compose.yml` 已满足）；任一缺失时返回明确错误，而不是假成功。
- `nsenter -t 1` 假设面板与宿主共享 PID 命名空间（compose 已配置 `pid: host`）；否则回退到容器内 `HandleRestart` 并如实报错。
- 仅改动本次相关文件，不 force push，提交到 `origin/dev-v2`。
