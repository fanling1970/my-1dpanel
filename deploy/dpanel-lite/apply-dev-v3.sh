#!/usr/bin/env bash
# ============================================================
# 在 Windows 的 Git Bash 中运行（仓库根目录下）：
#     cd /d/GitHub/my-1panel
#     ./deploy/dpanel-lite/apply-dev-v3.sh
#
# 作用：
#   1) 保存 dev-v2 上对语言文件的手工改动（git stash，不丢）
#   2) 从本地蓝本 D:\GitHub\1panel 取 dev-v3
#   3) 在 my-1panel 内建本地分支 dev-v3（dev-v2 分支原样保留）
#   4) 把已合好 i18n 的 dev-v3 语言文件落位
#   5) 输出校验结果
#
# 可覆盖：SRC=/其他/1panel路径   ./deploy/dpanel-lite/apply-dev-v3.sh
# ============================================================
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST="$(cd "$HERE/../.." && pwd)"
SRC="${SRC:-/d/GitHub/1panel}"

cd "$DEST"
echo "==> 仓库: $DEST"
echo "==> 蓝本: $SRC"
echo

echo "==> 0) 前置检查"
[ -d "$SRC/.git" ] || { echo "错误: 找不到蓝本仓 $SRC（可用 SRC=路径 指定）"; exit 2; }
SRC_BRANCH="$(git -C "$SRC" rev-parse --abbrev-ref HEAD 2>/dev/null || echo '?')"
echo "    蓝本当前分支: $SRC_BRANCH"
if [ "$SRC_BRANCH" != "dev-v3" ]; then
  echo "    !! 注意: 蓝本不在 dev-v3 分支，但下面按 refs/heads/dev-v3 取，不受影响"
fi
V3_SHA="$(git -C "$SRC" rev-parse --short refs/heads/dev-v3 2>/dev/null || echo '')"
[ -n "$V3_SHA" ] || { echo "错误: 蓝本里没有 dev-v3 分支"; exit 2; }
echo "    dev-v3 提交: $V3_SHA"
echo "    当前分支: $(git rev-parse --abbrev-ref HEAD)"

echo
echo "==> 1) 保存 dev-v2 上语言文件的手工改动（用 stash，可随时找回）"
if [ -n "$(git status --porcelain --untracked-files=no -- frontend/src/lang/modules/zh.ts frontend/src/lang/modules/en.ts)" ]; then
  git stash push -m "dev-v2 i18n wip (auto by apply-dev-v3.sh)" -- frontend/src/lang/modules/zh.ts frontend/src/lang/modules/en.ts
  echo "    已 stash；查看: git stash list"
else
  echo "    无跟踪改动，跳过"
fi

echo
echo "==> 2) 把本地蓝本加为 remote 并取 dev-v3"
git remote remove devsrc 2>/dev/null || true
git remote add devsrc "$SRC"
git fetch --no-tags devsrc '+refs/heads/dev-v3:refs/remotes/devsrc/dev-v3'
echo "    取到: $(git rev-parse --short refs/remotes/devsrc/dev-v3)"

echo
echo "==> 3) 建并切到本地 dev-v3（未跟踪的补丁文件会自动保留）"
git checkout -B dev-v3 refs/remotes/devsrc/dev-v3
echo "    当前分支: $(git rev-parse --abbrev-ref HEAD)"

echo
echo "==> 4) 落位已合好 i18n 的 dev-v3 语言文件"
for f in zh en; do
  if [ -f "$HERE/lang/$f.ts" ]; then
    cp -f "$HERE/lang/$f.ts" "frontend/src/lang/modules/$f.ts"
    echo "    + frontend/src/lang/modules/$f.ts ($(wc -c < "frontend/src/lang/modules/$f.ts") bytes)"
  else
    echo "    !! 缺少载荷 $HERE/lang/$f.ts"
  fi
done

echo
echo "==> 5) 校验"
for f in frontend/src/routers/modules/dpanel.ts \
         frontend/src/routers/modules/container-pro.ts \
         frontend/src/views/dpanel/index.vue \
         frontend/src/views/container-pro/index.vue; do
  if [ -f "$f" ]; then printf '    %-50s %s bytes\n' "$f" "$(wc -c < "$f")"; else printf '    %-50s MISSING\n' "$f"; fi
done
echo "    zh.ts 中 dpanel 键: $(grep -c 'dpanel' frontend/src/lang/modules/zh.ts || true)"
echo "    en.ts 中 dpanel 键: $(grep -c 'dpanel' frontend/src/lang/modules/en.ts || true)"
echo "    containerPro 菜单键: $(grep -c "containerPro: '" frontend/src/lang/modules/zh.ts || true)"

echo
echo "==> 6) git 状态"
git status --short | head -30

cat <<'TIP'

--------------------------------------------------------------------
完成。接下来构建前端（必须用 build:pro）：

    cd /d/GitHub/my-1panel/frontend
    npm install
    npm run build:pro

回滚方法：
    git checkout dev-v2                  # 回到 dev-v2
    git stash list                       # 之前 stash 的语言改动
    git clean -fd deploy frontend/src/views/dpanel frontend/src/views/container-pro
    git rm -f frontend/src/routers/modules/dpanel.ts frontend/src/routers/modules/container-pro.ts

顺带清理：仓库根有个误建的 __w.tmp（5 字节），可直接删。
--------------------------------------------------------------------
TIP
