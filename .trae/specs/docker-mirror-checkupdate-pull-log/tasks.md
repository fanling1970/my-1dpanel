# 任务清单

## T1 daemon.json 指向宿主机真实文件
- [x] `agent/init/hook/hook.go` `initDockerConf()`：容器内解析为 `/host/etc/docker/daemon.json`；snap 路径改为宿主侧检测；打印最终路径。
- [x] 验证 `constant.DaemonJsonPath` 在容器内启动后为宿主路径。

## T2 宿主 Docker 重启与结果校验
- [x] `agent/utils/controller/controller.go` 新增 `RestartDocker()`：容器内 `nsenter -t 1 -m -u -i -n -p` 执行 systemctl / `/etc/init.d/docker` / rc-service；非容器沿用 `HandleRestart`。
- [x] 重启后轮询 Ping 最长 60s，失败返回带命令输出的错误。

## T3 daemon.json 读写健壮性
- [x] `agent/app/service/docker.go` `createIfNotExistDaemonJsonFile()`：空目录删除重建；非空目录返回明确迁移错误。
- [x] `UpdateConf()`：删除同内容短路；`withRestart` 时必重启并校验；失败恢复旧文件。
- [x] `UpdateLogOption` / `UpdateIpv6Option` / `UpdateConfByFile` / `UpdateFirewallBackend` 统一改调 `controller.RestartDocker()`。

## T4 检查更新只读保证
- [x] `agent/app/service/container_image_check_update.go`：加只读注释；检查前后对比 `State.Status` / `RestartCount`，变化时 Warn 日志。
- [x] `frontend/src/views/container/container/inspect/index.vue`：确认 `check` 命令只触达检查接口，阻断任何升级/生命周期调用。

## T5 拉取日志可判定
- [x] `agent/utils/docker/accelerate.go` 新增 `IsDockerHubImage`（已存在，直接复用）。
- [x] `agent/app/service/image_pull_accelerate.go` 补「非 Docker Hub 跳过」「未配置加速直连」两条日志。
- [x] `agent/utils/compose/accelerate.go` 补相同日志。

## T6 构建验证
- [x] agent `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...`
- [x] core 同上
- [x] frontend `vite build --mode production`

## T7 提交与推送
- [x] 仅提交本次相关文件，commit 到 `dev-v2`，`git push origin dev-v2`（不 force push）。
- [x] 向父会话回报验证结果与用户侧判定方法。
