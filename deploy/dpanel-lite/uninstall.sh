#!/usr/bin/env bash
# 仅移除侧车容器，数据保留在 /home/dpanel
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
docker compose -f "$HERE/docker-compose.dpanel.yml" down
echo "已停止 dpanel。数据目录 /home/dpanel 未删除（如需清理请手动 rm -rf /home/dpanel）"
