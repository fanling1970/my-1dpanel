#!/usr/bin/env bash
# ============================================================
# 把 D:\GitHub\my-1panel 推送到 GitHub（fanling1970/my-1panel）
#
#     cd /d/GitHub/my-1panel
#     ./deploy/dpanel-lite/push-to-github.sh
#
# 为什么需要它：
#   这个检出是在 dev-v2 目录里新起的基线，remote 只有指向本地蓝本的 devsrc，
#   没有 origin，所以 git push 无处可去。和 C:\Users\...\my-1panel 那个检出无关
#   —— GitHub 仓库不"绑定"到某个文件夹，任意本地克隆都能推。
#
# 可选环境变量：
#   MSG="自定义提交信息"     覆盖默认提交信息
#   BRANCH=dev-v3            要推的分支（默认当前分支）
#   GH_TOKEN=ghp_xxx         私有仓需要凭证时使用（不填则用系统已存凭证）
# ============================================================
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
REPO_OWNER="fanling1970"
REPO_NAME="my-1panel"
HTTPS_URL="https://github.com/${REPO_OWNER}/${REPO_NAME}.git"
BRANCH="${BRANCH:-$(git rev-parse --abbrev-ref HEAD)}"
MSG="${MSG:-feat(container): 基于 dev-v3 引入 DPanel 侧车与容器 PRO，并合并 i18n}"

echo "==> 仓库: $(pwd)"
echo "==> 分支: $BRANCH"
echo "==> 基线提交: $(git rev-parse --short HEAD)"
echo

echo "==> 1) 清理排查时留下的测试配置"
git config --local --remove-section test 2>/dev/null && echo "    已删除 [test] 段" || echo "    无 [test] 段"

echo
echo "==> 2) 配置 origin（关键步骤）"
if [ -n "${GH_TOKEN:-}" ]; then
  PUSH_URL="https://x-access-token:${GH_TOKEN}@github.com/${REPO_OWNER}/${REPO_NAME}.git"
  echo "    使用 GH_TOKEN 推送"
else
  PUSH_URL="$HTTPS_URL"
  echo "    使用系统已保存的凭证（若提示 403，改用 GH_TOKEN=你的PAT 重跑）"
fi
if git remote get-url origin >/dev/null 2>&1; then
  echo "    origin 已存在，更新 URL"
  git remote set-url origin "$PUSH_URL"
else
  echo "    新增 origin"
  git remote add origin "$PUSH_URL"
fi
git remote -v

echo
echo "==> 3) 暂存全部改动"
# 语言文件刚被脚本覆盖过，主动更新 mtime 打破 git 的 stat 缓存，
# 避免"文件内容变了但 git 认为没变"从而漏提交。
for f in frontend/src/lang/modules/zh.ts frontend/src/lang/modules/en.ts; do
  [ -f "$f" ] && touch "$f"
done
git update-index --really-refresh >/dev/null 2>&1 || true
git add -A
echo "    已暂存文件数: $(git diff --cached --name-only | wc -l)"

# 保险：若本次提交的语言文件里没有 dpanel 键，强制重新暂存
if [ -f frontend/src/lang/modules/zh.ts ]; then
  if ! git show :frontend/src/lang/modules/zh.ts 2>/dev/null | grep -q 'dpanel'; then
    echo "    ! 暂存区语言文件缺少 dpanel，强制重新暂存"
    touch frontend/src/lang/modules/zh.ts frontend/src/lang/modules/en.ts
    git add -f frontend/src/lang/modules/zh.ts frontend/src/lang/modules/en.ts
  fi
fi

echo
echo "==> 4) 提交（判断依据是暂存区，不用 status）"
if git diff --cached --quiet; then
  echo "    暂存区为空，无需提交"
else
  git commit -m "$MSG"
  echo "    已提交: $(git rev-parse --short HEAD)"
fi

echo
echo "==> 5) 关键文件是否已进入本次提交"
for f in \
  frontend/src/routers/modules/dpanel.ts \
  frontend/src/routers/modules/container-pro.ts \
  frontend/src/views/dpanel/index.vue \
  frontend/src/views/container-pro/index.vue \
  deploy/dpanel-lite/apply-dev-v3.sh ; do
  if git ls-tree -r --name-only HEAD | grep -qx "$f"; then
    echo "    ok  $f"
  else
    echo "    !! 缺失 $f"
  fi
done
echo "    zh.ts 中 dpanel 键: $(git show HEAD:frontend/src/lang/modules/zh.ts | grep -c 'dpanel' || true)"

echo
echo "==> 6) 推送到 origin/$BRANCH"
git push -u origin "$BRANCH"

echo
echo "==> 7) 校验远端"
git ls-remote --heads origin "$BRANCH"

echo
echo "==> 远端现有分支："
git ls-remote --heads origin | sed 's#refs/heads/#  - #'

cat <<'TIP'

--------------------------------------------------------------------
完成。后续可选：

只要语言文件不再改动，dev-v3 里那些 i18n 键就已在远端。
若之前想推但被拒（403 / Authentication failed）：
    GH_TOKEN=你的PAT ./deploy/dpanel-lite/push-to-github.sh

重要提醒：
  * 不要对 dev-v2 做 force push（远端 dev-v2 有 13 个分支的老历史）
  * dev-v3 是新增分支，推送不会影响远端已有分支
  * 推送后可在 GitHub 仓库 Settings → Branches 决定默认分支
--------------------------------------------------------------------
TIP
