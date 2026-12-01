#!/usr/bin/env bash
set -uo pipefail

HOST_ROOT=/hostfs
SOCK="${HOST_ROOT}/etc/1panel/agent.sock"
AGENT_BIN=/usr/local/bin/1panel-agent
CORE_BIN=/usr/local/bin/1panel-core
LOG_DIR=/opt/1panel/log
CORE_PORT=9999

agent_pid=""
core_pid=""

tail_logs() {
    local latest
    latest="$(ls -t "${LOG_DIR}"/*.log 2>/dev/null | head -n 1 || true)"
    if [[ -n "${latest}" ]]; then
        echo "--- last 40 lines of ${latest} ---" >&2
        tail -n 40 "${latest}" >&2 2>/dev/null || true
    fi
}

stop_children() {
    if [[ -n "${core_pid}" ]] && kill -0 "${core_pid}" 2>/dev/null; then
        kill -TERM "${core_pid}" 2>/dev/null || true
    fi
    if [[ -n "${agent_pid}" ]] && kill -0 "${agent_pid}" 2>/dev/null; then
        kill -TERM "${agent_pid}" 2>/dev/null || true
    fi
    wait 2>/dev/null || true
}

on_signal() {
    echo "received termination signal, stopping 1panel" >&2
    stop_children
    exit 143
}
trap on_signal TERM INT

# When /opt/1panel is a bind mount, Docker does not copy the image content into
# it, so the dev config that drives core defaults (including the initial
# SecurityEntrance) would be missing. Restore it once, without touching an
# existing user-provided config.
ensure_panel_conf() {
    mkdir -p /opt/1panel/conf
    if [[ ! -f /opt/1panel/conf/app.yaml && -f /usr/local/share/1panel/app.yaml ]]; then
        cp /usr/local/share/1panel/app.yaml /opt/1panel/conf/app.yaml
        echo "restored /opt/1panel/conf/app.yaml for the bind mounted data directory" >&2
    fi
}

# Make the router root the root of the core/agent processes, while keeping the
# panel data in the container volume. The container root stays reachable at
# /ahost inside the new root.
setup_host_root() {
    if ! mountpoint -q "${HOST_ROOT}"; then
        echo "host root is not mounted at ${HOST_ROOT}." >&2
        echo "update docker-compose.yml so it contains '- /:/hostfs', then run: docker compose up -d --force-recreate" >&2
        return 1
    fi
    if [[ ! -x "${HOST_ROOT}/bin/sh" ]]; then
        echo "host root at ${HOST_ROOT} looks invalid (no /bin/sh)" >&2
        return 1
    fi
    # Keep propagation private so these bind mounts never reach the router.
    mount --make-rprivate "${HOST_ROOT}" 2>/dev/null || true

    # Older images created an empty container-root mountpoint; drop it so the
    # router root stays clean. rmdir only succeeds when it is empty.
    rmdir "${HOST_ROOT}/container-root" 2>/dev/null || true

    mkdir -p "${HOST_ROOT}/ahost" "${HOST_ROOT}/opt/1panel" \
        "${HOST_ROOT}/etc/1panel" "${HOST_ROOT}/usr/local"
    mount --bind / "${HOST_ROOT}/ahost" || return 1
    # Panel data, logs and databases stay in the named volume.
    mount --bind /opt/1panel "${HOST_ROOT}/opt/1panel" || return 1
    mount --bind /etc/1panel "${HOST_ROOT}/etc/1panel" || return 1
    # docker CLI, compose plugin and 1pctl live in the container's /usr/local.
    mount --bind /usr/local "${HOST_ROOT}/usr/local" || return 1
}

run_in_host_root() {
    local bin="$1"
    env PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
        SSL_CERT_FILE=/ahost/etc/ssl/certs/ca-certificates.crt \
        SSL_CERT_DIR=/ahost/etc/ssl/certs \
        chroot "${HOST_ROOT}" /bin/sh -c "cd / && exec ${bin}"
}

ensure_panel_conf

if ! setup_host_root; then
    echo "failed to prepare the host filesystem view; refusing to start 1panel" >&2
    exit 1
fi

# Core must run first: it creates and migrates /opt/1panel/db/core.db and inserts
# the ServerPort setting. The agent migration reads that setting through
# global.CoreDB, and agent/init/db only opens core.db when the file already
# exists, so starting the agent first makes it panic on a nil CoreDB.
run_in_host_root "${CORE_BIN}" &
core_pid=$!

core_ready=""
for i in $(seq 1 180); do
    if ! kill -0 "${core_pid}" 2>/dev/null; then
        wait "${core_pid}"
        code=$?
        echo "1panel-core exited with code ${code} during startup" >&2
        tail_logs
        exit 1
    fi
    if (echo > /dev/tcp/127.0.0.1/"${CORE_PORT}") 2>/dev/null; then
        core_ready=1
        echo "1panel-core is listening on ${CORE_PORT} after ${i}s" >&2
        break
    fi
    sleep 1
done

if [[ -z "${core_ready}" ]]; then
    echo "1panel-core did not open port ${CORE_PORT} within 180s" >&2
    tail_logs
    stop_children
    exit 1
fi

# Backstop: the agent migration reads ServerPort from core.db and panics when
# global.CoreDB is nil, so never start it without the migrated database.
if [[ ! -f /opt/1panel/db/core.db ]]; then
    echo "core.db is missing after core startup; refusing to start the agent" >&2
    tail_logs
    stop_children
    exit 1
fi

# A socket left behind by a previous container run would make the readiness
# check below pass before the agent is actually serving.
rm -f "${SOCK}" /etc/1panel/agent.sock

run_in_host_root "${AGENT_BIN}" &
agent_pid=$!

agent_ready=""
for i in $(seq 1 180); do
    if ! kill -0 "${agent_pid}" 2>/dev/null; then
        wait "${agent_pid}"
        code=$?
        echo "1panel-agent exited with code ${code} before creating ${SOCK}" >&2
        # stdout/stderr of the agent is redirected to its log file by
        # agent/log/dup_write_linux.go, so surface that file here.
        tail_logs
        stop_children
        exit 1
    fi
    if [[ -S "${SOCK}" ]]; then
        agent_ready=1
        echo "1panel-agent is listening on ${SOCK} after ${i}s" >&2
        break
    fi
    sleep 1
done

if [[ -z "${agent_ready}" ]]; then
    echo "1panel-agent did not create ${SOCK} within 180s" >&2
    tail_logs
    stop_children
    exit 1
fi

# If either process dies the container should exit so Docker can restart it.
wait -n
code=$?
echo "a 1panel process exited with code ${code}; stopping the rest" >&2
tail_logs
stop_children
exit "${code}"
