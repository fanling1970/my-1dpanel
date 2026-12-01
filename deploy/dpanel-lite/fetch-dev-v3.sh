#!/usr/bin/env bash
# ============================================================
# 把 dev-v3 基线引入 my-1panel，并在其上重新落位 A+B 方案
# 在 Windows 的 Git Bash 中运行（右键 Git Bash Here）
#
# 用法（三选一）：
#   1) 本地蓝本（推荐，无需联网认证）：
#        SRC=/d/GitHub/1panel ./fetch-dev-v3.sh
#   2) 用 PAT 直接拉私有仓：
#        GH_TOKEN=ghp_xxxxxxxx ./fetch-dev-v3.sh
#   3) 什么都不给，脚本自动尝试 /d/GitHub/1panel
#
# 可覆盖变量：
#   DEST  目标仓（默认=本脚本所在仓根，即 my-1panel）
#   KIT   方案包 zip（默认=同目录 my-1panel-kit.zip）
# ============================================================
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEST="${DEST:-$(cd "$HERE/../.." && pwd)}"
KIT="${KIT:-$HERE/my-1panel-kit.zip}"
SRC="${SRC:-/d/GitHub/1panel}"

G() { git -c safe.directory="$DEST" -c advice.detachedHead=false -C "$DEST" "$@"; }

[ -d "$DEST/frontend/src" ] || { echo "错误: DEST=$DEST 不是 1Panel 源码根（缺 frontend/src）"; exit 1; }
echo "==> 目标仓: $DEST"

echo "==> 0) 现状检查"
G rev-parse --abbrev-ref HEAD
if [ -n "$(G status --porcelain)" ]; then
  echo "!! 工作区有未提交改动，请先 commit 或 stash 再运行"; G status --porcelain | head -10; exit 3
fi
echo "    工作区干净"

echo "==> 1) 获取 dev-v3"
G remote remove devsrc 2>/dev/null || true
if [ -n "${GH_TOKEN:-}" ]; then
  echo "    通道: PAT（fanling1970/1panel）"
  G remote add devsrc "https://x-access-token:${GH_TOKEN}@github.com/fanling1970/1panel.git"
elif [ -d "$SRC/.git" ]; then
  echo "    通道: 本地蓝本 $SRC"
  G remote add devsrc "$SRC"
else
  echo "错误: 既没有 GH_TOKEN，也找不到本地蓝本 $SRC"
  echo "     请用 SRC=/你的/1panel路径 指定，或 GH_TOKEN=xxx 运行"; exit 2
fi
G fetch --no-tags devsrc '+refs/heads/dev-v3:refs/remotes/devsrc/dev-v3'
BASE=refs/remotes/devsrc/dev-v3
echo "    dev-v3 = $(G rev-parse --short "$BASE")"

echo "==> 2) 建本地 dev-v3 分支（dev-v2 完整保留）"
G checkout -B dev-v3 "$BASE"
echo "    当前分支: $(G rev-parse --abbrev-ref HEAD)"

echo "==> 3) 落位 A+B 方案（只新增文件，不覆盖任何现有源码）"
[ -f "$KIT" ] || { echo "错误: 找不到方案包 $KIT"; exit 4; }
TMP="$(mktemp -d)"; unzip -q -o "$KIT" -d "$TMP"; K="$TMP/my-1panel-kit"
put() { mkdir -p "$(dirname "$DEST/$2")"; cp -f "$1" "$DEST/$2"; echo "    + $2"; }
put "$K/patch/frontend/src/routers/modules/dpanel.ts"        frontend/src/routers/modules/dpanel.ts
put "$K/patch/frontend/src/views/dpanel/index.vue"           frontend/src/views/dpanel/index.vue
put "$K/patch/frontend/src/routers/modules/container-pro.ts" frontend/src/routers/modules/container-pro.ts
put "$K/patch/frontend/src/views/container-pro/index.vue"    frontend/src/views/container-pro/index.vue
put "$K/deploy/deploy.sh"                deploy/dpanel-lite/deploy.sh
put "$K/deploy/docker-compose.dpanel.yml" deploy/dpanel-lite/docker-compose.yml
put "$K/deploy/uninstall.sh"             deploy/dpanel-lite/uninstall.sh
put "$K/README.md"                       deploy/dpanel-lite/README.md
put "$K/lang/zh-snippet.ts"              deploy/dpanel-lite/lang/zh-snippet.ts
put "$K/lang/en-snippet.ts"              deploy/dpanel-lite/lang/en-snippet.ts
chmod +x "$DEST/deploy/dpanel-lite/deploy.sh" "$DEST/deploy/dpanel-lite/uninstall.sh" 2>/dev/null || true

echo "==> 4) 合并 i18n 到 zh.ts / en.ts（幂等，重复运行不会重复插入）"
if [ -f "$DEST/deploy/dpanel-lite/patch-i18n.py" ]; then
  python3 "$DEST/deploy/dpanel-lite/patch-i18n.py" "$DEST/frontend/src/lang/modules"
else
  echo "    !! 缺 patch-i18n.py，请手动按 lang/*-snippet.ts 注释合并"
fi

echo "==> 5) 校验落位结果"
for f in frontend/src/routers/modules/dpanel.ts \
         frontend/src/views/dpanel/index.vue \
         frontend/src/routers/modules/container-pro.ts \
         frontend/src/views/container-pro/index.vue; do
  printf '    %-52s %s bytes\n' "$f" "$(stat -c%s "$DEST/$f" 2>/dev/null || echo MISSING)"
done
echo "    en.ts 中 dpanel 键数量: $(grep -c 'dpanel' "$DEST/frontend/src/lang/modules/en.ts" || true)"
echo "    zh.ts 中 dpanel 键数量: $(grep -c 'dpanel' "$DEST/frontend/src/lang/modules/zh.ts" || true)"

echo
echo "==> 完成。git 状态："
G status --short | head -20
echo
echo "下一步构建前端："
echo "    cd \"$DEST/frontend\" && npm install && npm run build:pro"
