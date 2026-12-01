# 镜像更新检测支持 GHCR 与通用 OCI Registry

## Context

当前容器镜像更新检测只识别 Docker Hub（`agent/utils/dockerhub/client.go` 硬编码 `registry-1.docker.io` / `auth.docker.io`），无法检测 `ghcr.io` 以及 Harbor、ACR 等标准 OCI Distribution v2 仓库。用户主要使用公开的 ghcr 镜像，验收以「匿名 manifest 请求 → 401 → Bearer 匿名令牌 → 重试」路径为主；私有凭据复用仍实现但非验收重点。

目标：在不回归 Docker Hub 现有行为的前提下，将探测客户端泛化为标准 OCI Distribution v2 客户端，并复用 1Panel 已保存的镜像仓库凭据；现有 digest 比对、多架构匹配、缓存、并发合并、429/离线分类保持不变。

## 改动方案

### 1. `agent/utils/dockerhub/client.go`：泛化为标准 OCI v2 客户端

保留对外 API：`Reference`、`New`、`Client.Tags`、`Client.Resolve`、`Platform`、`Target`、`RateLimitError`、`HTTPStatusError`、`Candidates`、`NeedsTags`。

- 新增：
  - `ErrCredentialsRequired` 哨兵错误（匿名返回 401 且本机无凭据时返回）。
  - `RegistryHost(name)`：解析 `ghcr.io/owner/repo`、`localhost:5000/repo`、`library/nginx` 的 registry host（无 host 时归为 `docker.io`）。
  - `ReferenceName(repository, tag)`：生成 `docker.io/library/nginx:tag` 或 `ghcr.io/owner/repo:tag`，保证 Docker Hub 目标镜像名与现状一致。
- `Reference(raw)`：沿用 `reference.ParseNormalizedNamed`；Docker Hub 仍返回 `library/nginx` 形式的 repository；非 Docker Hub 返回 `host/path`；digest 固定与 `sha256:` 前缀继续跳过。
- `Client` 改为惰性认证，`New` 不再预先请求 Docker Hub token：
  - `registry`、`repository`、`username`、`password`、`token`、`basic` 字段。
  - 首次请求不带 `Authorization`；收到 `401` 且带 `WWW-Authenticate` 时解析 `Bearer realm/service/scope`，向 `realm?service=...&scope=...` 请求 token（有凭据则带 Basic Auth），成功后重试原 manifest 请求。
  - 支持 `Basic` challenge；无凭据时返回 `ErrCredentialsRequired`；凭据被拒绝时返回 401/403 的 `HTTPStatusError`。
  - token 为空时回退 `access_token`，沿用现有逻辑。
- `Tags` / `Resolve`：registry 基址由 `registry` 计算（Docker Hub → `https://registry-1.docker.io`，其余 → `https://<host>`）；分页 Link 校验改为同 scheme/host 且路径仍为 `/v2/<repo>/tags/list`；manifest Accept、config blob 校验、多架构匹配逻辑保持原样。
- 429 处理和 `Retry-After` 短期重试保持不变。

### 2. `agent/app/service/container_image_check_update.go`：凭据与状态分类

- `newImageCheckUpdateCache`：
  - 保留 Docker config.json 读取（写入 `credentials["docker.io"]`）。
  - 调用 `imageRepoRepo.List()`，对 `Auth == true && Username != ""` 的条目按 `DownloadUrl` 归一化出 registry host（去掉协议、路径、末尾 `/`，转小写）写入 `credentials`；面板凭据覆盖 Docker config。
  - 新增 `credentialsFor(repository)`，按 `dockerhub.RegistryHost(repository)` 精确匹配；无匹配时返回空凭据。
- `checkContainerImageUpdate` 创建客户端时传入 `credentialsFor` 结果；`TargetImage` 改用 `dockerhub.ReferenceName`。
- `classifyImageCheckError`：
  - `errors.Is(err, dockerhub.ErrCredentialsRequired)` → 新状态 `credentials_required`（跳过，不误报失败）。
  - 401/403 → 新状态 `login_required`（跳过，替代原来的 `skipped` 鉴权分支）。
  - 429、网络/离线、超时、其他失败分类不变。
- `saveContainerImageCheckUpdates` 统计：`credentials_required`、`login_required` 与 `skipped` 一样计入 `Skipped` 并记录跳过日志。
- 缓存键、30 分钟/2 分钟 TTL、并发合并、digest/多架构比较逻辑全部保持不变。

### 3. 前端状态与三语文案

- `frontend/src/views/container/container/inspect/index.vue`：
  - `imageUpdateStatusText` 与 `imageUpdateErrorText` 增加 `credentials_required` → “未配置仓库凭据”，`login_required` → “需要登录镜像仓库”。
  - tooltip 继续展示本地化说明 + 技术详情。
- `frontend/src/lang/modules/en.ts`、`zh.ts`、`zh-Hant.ts` 各新增：
  - `imageCheckUpdateCredentialsRequired`
  - `imageCheckUpdateLoginRequired`

### 4. 构建与提交

- agent：`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...`
- core：同上
- 前端：`npx -y node@22 ./node_modules/vite/bin/vite.js build --mode production`
- 仅提交本次相关 5 个文件，英文 conventional commit，`git push origin dev-v2`，不 force push。

## Verification

1. Go 编译通过（agent、core 交叉编译无错误）。
2. 前端生产构建通过。
3. 静态核对：Docker Hub 路径仍生成 `docker.io/<repo>:<tag>`；GHCR 路径生成 `ghcr.io/<owner>/<repo>:<tag>`；401 首次认证流程与 429/离线分类保持原逻辑。
4. 最终报告：改动文件清单、认证流程要点、构建结果、提交 hash、推送状态，以及面板「容器 → 镜像仓库」配置私有凭据的方法（host 填 `ghcr.io`，用户名 + 具备 `read:packages` 的 PAT）。
