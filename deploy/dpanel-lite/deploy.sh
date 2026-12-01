#!/usr/bin/env bash
# DPanel lite 侧车一键部署 / 升级
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="$HERE/docker-compose.dpanel.yml"

echo "==> 检查 docker"
command -v docker >/dev/null || { echo "docker 未安装"; exit 1; }
docker info >/dev/null 2>&1 || { echo "docker daemon 未运行或无权限"; exit 1; }

if [ ! -S /var/run/docker.sock ]; then
  echo "警告: /var/run/docker.sock 不存在，请确认 Docker 安装方式"
fi

mkdir -p /home/dpanel

echo "==> 部署 dpanel:lite"
docker compose -f "$COMPOSE_FILE" up -d

echo "==> 等待就绪"
for i in $(seq 1 30); do
  if curl -fsS -o /dev/null "http://127.0.0.1:8807/" 2>/dev/null; then
    echo "dpanel 已就绪: http://127.0.0.1:8807/"
    echo "首次访问需设置 dpanel 管理员账号（与 1Panel 账号体系独立）"
    exit 0
  fi
  sleep 2
done

echo "dpanel 未在 60s 内就绪，查看日志："
docker logs --tail 50 dpanel || true
exit 1
