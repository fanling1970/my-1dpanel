#!/usr/bin/env bash
# 1pctl for the container image.
#
# The core and agent binaries read these KEY=VALUE lines directly from this
# file (see ctl_conf.Load), so they must stay at the top level of the script.
# The commands below reuse the same implementation as the 1panel-core binary
# instead of duplicating DB logic in shell.
set -uo pipefail

BASE_DIR=/opt
ORIGINAL_PORT=9999
ORIGINAL_VERSION=v2.0.0
ORIGINAL_USERNAME=admin
ORIGINAL_PASSWORD=admin123
ORIGINAL_ENTRANCE=1panel
LANGUAGE=zh
PANEL_EDITION=cn

CORE_BIN=/usr/local/bin/1panel-core

usage() {
    cat <<'EOF'
Usage: 1pctl <command>

Commands:
  user-info                        Show panel URL, user name and password
  reset entrance                   Disable the security entrance
  reset mfa|https|ips|domain|passkey
                                   Reset the matching panel setting
EOF
}

if [[ ! -x "${CORE_BIN}" ]]; then
    echo "1panel-core not found at ${CORE_BIN}" >&2
    exit 1
fi

case "${1:-}" in
    user-info)
        exec "${CORE_BIN}" -l "${LANGUAGE}" user-info
        ;;
    reset)
        shift || true
        case "${1:-}" in
            entrance|mfa|https|ips|domain|passkey)
                exec "${CORE_BIN}" -l "${LANGUAGE}" reset "$@"
                ;;
            *)
                usage
                exit 1
                ;;
        esac
        ;;
    *)
        usage
        exit 1
        ;;
esac
