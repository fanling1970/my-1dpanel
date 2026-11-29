#!/bin/bash
# 1Panel container entrypoint: configures 1pctl from env, then runs
# 1panel-agent (master, unix socket) + 1panel (core, http) together.
set -e

PCTL=/usr/local/bin/1pctl

configure_1pctl() {
    # Only (re)configure when the baked-in template still has placeholders,
    # so runtime edits (e.g. UI password/port changes) survive restarts.
    if ! grep -q '^BASE_DIR=directory$' "$PCTL" 2>/dev/null; then
        echo "[entrypoint] 1pctl already configured, skipping"
        return 0
    fi
    local base_dir="${PANEL_BASE_DIR:-/opt}"
    local port="${PANEL_PORT:-9999}"
    local version="${PANEL_VERSION:-v2.0.0}"
    local username="${PANEL_USERNAME:-admin}"
    local password="${PANEL_PASSWORD:-admin123}"
    local entrance="${PANEL_ENTRANCE:-entrance}"
    local language="${PANEL_LANGUAGE:-zh}"
    local edition="${PANEL_EDITION:-cn}"

    sed -i \
        -e "s#^BASE_DIR=.*#BASE_DIR=${base_dir}#" \
        -e "s#^ORIGINAL_PORT=.*#ORIGINAL_PORT=${port}#" \
        -e "s#^ORIGINAL_VERSION=.*#ORIGINAL_VERSION=${version}#" \
        -e "s#^ORIGINAL_USERNAME=.*#ORIGINAL_USERNAME=${username}#" \
        -e "s#^ORIGINAL_PASSWORD=.*#ORIGINAL_PASSWORD=${password}#" \
        -e "s#^ORIGINAL_ENTRANCE=.*#ORIGINAL_ENTRANCE=${entrance}#" \
        -e "s#^LANGUAGE=.*#LANGUAGE=${language}#" \
        -e "s#^PANEL_EDITION=.*#PANEL_EDITION=${edition}#" \
        "$PCTL"
    chmod +x "$PCTL"
    echo "[entrypoint] 1pctl configured: port=${port} entrance=/${entrance} lang=${language}"
}

mkdir -p /opt/1panel /etc/1panel /var/log
configure_1pctl

shutdown() {
    echo "[entrypoint] signal received, stopping services..."
    kill -TERM "$core_pid" "$agent_pid" 2>/dev/null || true
}
trap shutdown SIGTERM SIGINT

# Core MUST start before the agent: the agent's migration reads the core DB
# (global.CoreDB), which is only initialized when core.db already exists. Core
# creates core.db during its own db.Init()/migration.Init(), so we launch it
# first and wait for that file to appear before starting the agent.
echo "[entrypoint] starting 1panel (core)..."
/usr/local/bin/1panel &
core_pid=$!

for i in $(seq 1 90); do
    if [ -f /opt/1panel/db/core.db ]; then
        echo "[entrypoint] core.db exists"
        break
    fi
    if ! kill -0 "$core_pid" 2>/dev/null; then
        echo "[entrypoint] core exited before creating core.db" >&2
        exit 1
    fi
    sleep 1
done
# give core a moment to finish creating the schema before the agent queries it
sleep 3

echo "[entrypoint] starting 1panel-agent (master)..."
/usr/local/bin/1panel-agent &
agent_pid=$!

# wait for the agent to create its unix socket
for i in $(seq 1 40); do
    if [ -S /etc/1panel/agent.sock ]; then
        echo "[entrypoint] agent socket ready"
        break
    fi
    if ! kill -0 "$agent_pid" 2>/dev/null; then
        echo "[entrypoint] agent exited before socket became ready" >&2
        exit 1
    fi
    sleep 1
done

# stop the container if either process exits
wait -n "$core_pid" "$agent_pid"
ec=$?
echo "[entrypoint] a service exited (code=$ec); shutting down"
kill -TERM "$core_pid" "$agent_pid" 2>/dev/null || true
wait 2>/dev/null
exit "$ec"
