# DPanel 侧车 + 容器 PRO（A + B）

本目录属于 `my-1panel` 仓库（基于 1Panel **dev-v3** 蓝本），用于把容器管理体验对齐 DPanel。

> **基线是 dev-v3**
> 1Panel 的 dev-v3 是唯一蓝本，dev-v2 已放弃。`my-1panel` 里此前只有 dev-v2，
> 因此**第一步必须先把 dev-v3 基线引入**，再构建。

---

## 零、把 dev-v3 基线引入 my-1panel（先做这一步）

### 一键执行

在 **Git Bash** 中：

```bash
cd /d/GitHub/my-1panel
./deploy/dpanel-lite/apply-dev-v3.sh
```

脚本依次做 6 步：

1. 前置检查：确认蓝本 `D:\GitHub\1panel` 存在，且其中确有 `dev-v3` 分支
2. 把 dev-v2 上对 `zh.ts` / `en.ts` 的手工改动 **stash 保存**（不丢失，`git stash list` 可找回）
3. 把本地蓝本加为 remote `devsrc`，只取 `dev-v3` 一个分支
4. 建并切换到本地分支 **dev-v3**（`dev-v2` 分支原样保留，随时可切回）
5. 落位**已合好 i18n** 的 dev-v3 语言文件（载荷为 `lang/zh.ts`、`lang/en.ts`）
6. 打印补丁文件大小、i18n 键数量、行尾与 `git status`

蓝本路径不同时用 `SRC=` 覆盖：

```bash
SRC=/d/GitHub/1panel ./deploy/dpanel-lite/apply-dev-v3.sh
```

> 未跟踪的文件（`deploy/`、`dpanel.ts`、`container-pro.ts`、两个 views 目录）在切换分支时会被自动保留，
> 因为 dev-v3 里不存在同名路径。

### 行尾（CRLF / LF）——已经处理过，不用管

容易踩的坑：dev-v3 的语言文件**在 git 里存的是 LF**，只是 Windows 的 `autocrlf` 把它检出成 CRLF。
若用 CRLF 的内容去提交，git 归一化后会算出整文件差异（上万行）。

本目录的 `lang/*.ts` 载荷是按 **LF** 生成的，因此无论 `autocrlf` 开或关，diff 都只有真正新增的行：

| 文件 | 合并后大小 | 差异 | 行尾 |
|---|---|---|---|
| `zh.ts` | 469,895 B | **+19 行 / -0 行** | LF |
| `en.ts` | 512,696 B | **+19 行 / -0 行** | LF |

已验证：花括号 829 → 830 对（各加一对）、`CR=0`、重复执行不会再插入。

若日后 dev-v3 更新导致语言文件变化，切换后重跑即可（幂等）：

```bash
python3 deploy/dpanel-lite/patch-i18n.py frontend/src/lang/modules
```

### 已核对的 dev-v3 兼容性

| 核对项 | 结果 |
|---|---|
| `frontend/src/routers/router.ts` 自动挂载 | 仍是 `import.meta.glob('./modules/*.ts', { eager: true })`，新增菜单文件即生效 |
| `ContainerInfo` 字段 | `imageName`、`ports: string[]`、`cpuPercent`、`memoryPercent`、`hasLoad` 全部存在 |
| 补丁落点目录 | `frontend/src/routers/modules/`、`frontend/src/views/` 均在（dev-v3 另新增 `specs/`、`xpack/`） |
| 命名冲突 | dev-v3 中**无** `dpanel.ts`、`container-pro.ts`、`views/dpanel`、`views/container-pro`，纯新增不覆盖 |
| 根目录 `deploy/` | dev-v3 根目录**没有** `deploy/`，不会与未跟踪的 `deploy/` 冲突 |

---

## 一、路线 A：DPanel 侧车（零 Go 改动）

新增文件（均为**纯新增**，不覆盖 1Panel 任何现有源码）：

| 文件 | 作用 |
|---|---|
| `frontend/src/routers/modules/dpanel.ts` | 侧边栏「DPanel 容器」菜单，由 `router.ts` 的 `import.meta.glob('./modules/*.ts')` 自动挂载 |
| `frontend/src/views/dpanel/index.vue` | iframe 内嵌页，含刷新 / 新窗口打开，地址支持 `localStorage.dpanelUrl` 覆盖 |
| `deploy/dpanel-lite/docker-compose.yml` | dpanel:lite 侧车，共用 `/var/run/docker.sock`，仅监听 `127.0.0.1:8807` |
| `deploy/dpanel-lite/deploy.sh` | 一键部署 / 升级 |
| `deploy/dpanel-lite/uninstall.sh` | 停止侧车（保留 `/home/dpanel` 数据） |

### 部署

```bash
cd deploy/dpanel-lite
sudo bash deploy.sh
```

首次访问 `http://127.0.0.1:8807/` 需设置 DPanel 管理员账号（与 1Panel 账号体系**独立**）。

### 内嵌地址覆盖（HTTPS 混合内容）

若通过 HTTPS 域名访问 1Panel，浏览器会拦截 HTTP iframe。推荐把 dpanel 反代到独立子域并上证书，然后：

```js
localStorage.setItem('dpanelUrl', 'https://dpanel.yourdomain.com/')
```

或在 1Panel「网站 → 反向代理」新建站点指向 `127.0.0.1:8807`。

---

## 二、路线 B：容器 PRO 列表（原型已验证接口）

| 文件 | 作用 |
|---|---|
| `frontend/src/routers/modules/container-pro.ts` | 菜单入口 |
| `frontend/src/views/container-pro/index.vue` | 列表页：状态统计条、紧凑表格、关键字 / 状态筛选、行内启停重启 |

复用 1Panel 现有接口（已核对该仓库真实导出名）：`searchContainer`、`loadContainerStatus`、`containerOperator`、`MsgSuccess`。
字段对齐 `ContainerInfo`：`imageName`、`ports: string[]`、`cpuPercent`、`memoryPercent`、`hasLoad`。

---

## 三、i18n 落点（dev-v3 实际行号）

`menu.dpanel`、`menu.containerPro` 与顶层 `containerPro` 已合并：

- `zh.ts`：菜单键第 **457 / 458** 行，`containerPro` 块起于第 **2407** 行
- `en.ts`：菜单键第 **476 / 477** 行，`containerPro` 块起于第 **2568** 行

菜单键插在 `menu` 段内 `container` 之后，与 `cronjob` 相邻；`containerPro` 块插在顶层 `container` 段之前。

---

## 四、构建

```bash
cd frontend
npm install
npm run build:pro      # 注意是 build:pro，不是 build
```

---

## 五、回滚

```bash
git checkout dev-v2                                   # 切回原分支
git stash list                                        # 找回之前保存的语言改动
git clean -fd deploy frontend/src/views/dpanel frontend/src/views/container-pro
git rm -f frontend/src/routers/modules/dpanel.ts frontend/src/routers/modules/container-pro.ts
bash deploy/dpanel-lite/uninstall.sh                  # 停掉侧车（如需）
```

> 仓库根的 `__w.tmp`（5 字节空文件）为误建，可直接删除：`rm -f __w.tmp`

---

## 六、目录内文件说明

| 文件 | 用途 |
|---|---|
| `apply-dev-v3.sh` | **主入口**：引入 dev-v3 基线 + 落位 i18n 载荷（含 stash 保护） |
| `fetch-dev-v3.sh` | 早期版本，切换分支后改跑 `patch-i18n.py`（不落位载荷），保留备查 |
| `patch-i18n.py` | 行尾自适应（CRLF / LF 自动识别）、幂等的 i18n 合并脚本 |
| `lang/zh.ts`、`lang/en.ts` | 已合好 i18n 的 dev-v3 语言文件载荷（LF） |
| `my-1panel-kit.zip` | 完整方案包（便于拷到其他机器） |
| `deploy.sh` / `uninstall.sh` / `docker-compose.yml` | DPanel 侧车部署与卸载 |

---

## 七、许可证

- 1Panel：GPLv3
- DPanel：自定义协议，禁止未授权基于其整体或部分派生再分发，商用需授权

路线 A 原样运行官方镜像合规；路线 B 为自写 Vue 代码，仅借鉴交互。**仓库建议保持私有。**
