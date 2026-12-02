# Minimal multi-stage image build for 1Panel (core + agent).
# Upstream 1Panel does not ship a Dockerfile, so this follows the upstream
# Makefile steps: frontend `npm run build:pro`, then `go build` for core and
# agent, including the embedded VM helper binaries.

FROM --platform=$BUILDPLATFORM node:22-bookworm-slim AS web

WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN cd frontend && npm ci --include=optional --no-audit --no-fund
COPY frontend/ ./frontend/
# vite outDir is ../core/cmd/server/web (relative to /src/frontend)
RUN cd frontend && npm run build:pro

FROM --platform=$BUILDPLATFORM golang:1.27.3-bookworm AS build

ARG TARGETOS
ARG TARGETARCH
# Empty by default (Go uses proxy.golang.org). Override locally when needed, e.g.
# --build-arg GOPROXY=https://mirrors.aliyun.com/goproxy/,direct
ARG GOPROXY
ENV GOPROXY=${GOPROXY}

WORKDIR /src
COPY core/go.mod core/go.sum ./core/
COPY agent/go.mod agent/go.sum ./agent/
RUN cd core && go mod download && cd ../agent && go mod download

# Only copy what the Go build needs; frontend assets come from the web stage.
COPY core ./core
COPY agent ./agent
COPY --from=web /src/core/cmd/server/web/assets ./core/cmd/server/web/assets
COPY --from=web /src/core/cmd/server/web/index.html ./core/cmd/server/web/index.html

# Embedded KVM helper binaries required by agent/utils/vm/helper.
# Normalize CRLF so the script also works when the build context comes from a
# Windows checkout.
RUN sed -i 's/\r$//' agent/utils/vm/helper/prepare.sh \
    && bash agent/utils/vm/helper/prepare.sh

RUN cd core && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags '-s -w' -o /out/1panel-core ./cmd/server
RUN cd agent && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags '-s -w' -o /out/1panel-agent ./cmd/server

FROM debian:bookworm-slim

# docker CLI + compose plugin are required by the agent:
# - agent/app/service/docker.go uses cmd.Which("docker") before pinging the
#   daemon, so the container page reports Docker as missing without it.
# - agent/utils/common/common.go probes `docker compose version` and every
#   compose operation runs through that CLI.
ARG TARGETARCH
ARG DOCKER_CLI_VERSION=27.5.1
ARG DOCKER_COMPOSE_VERSION=v2.36.1

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl util-linux \
    && rm -rf /var/lib/apt/lists/*

RUN set -eux; \
    case "${TARGETARCH}" in \
        amd64) cli_arch=x86_64 ;; \
        arm64) cli_arch=aarch64 ;; \
        *) echo "unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl -fsSL -o /tmp/docker.tgz \
        "https://download.docker.com/linux/static/stable/${cli_arch}/docker-${DOCKER_CLI_VERSION}.tgz"; \
    tar -xzf /tmp/docker.tgz -C /tmp; \
    install -m 0755 /tmp/docker/docker /usr/local/bin/docker; \
    rm -rf /tmp/docker /tmp/docker.tgz; \
    mkdir -p /usr/local/lib/docker/cli-plugins; \
    curl -fsSL -o /usr/local/lib/docker/cli-plugins/docker-compose \
        "https://github.com/docker/compose/releases/download/${DOCKER_COMPOSE_VERSION}/docker-compose-linux-${cli_arch}"; \
    chmod 0755 /usr/local/lib/docker/cli-plugins/docker-compose; \
    docker --version; \
    docker compose version

COPY --from=build /out/1panel-core /usr/local/bin/1panel-core
COPY --from=build /out/1panel-agent /usr/local/bin/1panel-agent

COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh
# 1pctl is both the config file read by core/agent (BASE_DIR, ORIGINAL_VERSION,
# ...) and the CLI used inside the container, so it stays a real shell script.
COPY docker/1pctl.sh /usr/local/bin/1pctl
# 兼容旧部署：部分 compose/运行命令把入口点写成 /entrypoint.sh。
# 同时把 Windows 检出可能带入的 CRLF 归一化，避免 shebang 失效。
RUN sed -i 's/\r$//' /usr/local/bin/entrypoint.sh /usr/local/bin/1pctl \
    && chmod 0755 /usr/local/bin/entrypoint.sh /usr/local/bin/1pctl \
    && ln -sfn /usr/local/bin/entrypoint.sh /entrypoint.sh \
    && mkdir -p /opt/1panel/conf /opt/1panel/db /opt/1panel/log /opt/1panel/tmp \
    /opt/1panel/apps /opt/1panel/resource /opt/1panel/runtime \
    /opt/1panel/firewall /opt/1panel/docker/compose /opt/1panel/mcp \
    /etc/1panel /hostfs /usr/local/share/1panel
# The core looks for this config file to run in "dev" mode; it is the same
# file upstream embeds into the binary. Keep a template outside of /opt/1panel
# so the entrypoint can restore it when the data directory is a bind mount
# (bind mounts start empty and hide the image content).
COPY --from=build /src/core/cmd/server/conf/app.yaml /usr/local/share/1panel/app.yaml
RUN cp /usr/local/share/1panel/app.yaml /opt/1panel/conf/app.yaml

EXPOSE 9999
VOLUME ["/opt/1panel"]

# Agent socket + core web port must both be up.
HEALTHCHECK --interval=30s --timeout=5s --start-period=120s --retries=3 \
    CMD ["bash", "-c", "test -S /etc/1panel/agent.sock && (echo > /dev/tcp/127.0.0.1/9999)"]

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
