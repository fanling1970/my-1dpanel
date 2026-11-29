# syntax=docker/dockerfile:1.7
#
# Multi-arch build for 1Panel (my-1dpanel personal build).
# Frontend + Go cross-compile run natively on BUILDPLATFORM (fast, no qemu);
# only the final runtime stage executes under the target arch (qemu).

########################################
# Stage 1: build frontend (native arch)
########################################
FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend
WORKDIR /src
RUN npm config set registry https://registry.npmmirror.com \
 && npm config set fetch-retries 3
COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN --mount=type=cache,target=/root/.npm \
    cd frontend && npm install --no-audit --no-fund
COPY frontend ./frontend
RUN cd frontend && npm run build:pro
# outputs land in /src/core/cmd/server/web (vite outDir: ../core/cmd/server/web)

########################################
# Stage 2: build core + agent binaries (native arch, cross-compile -> target)
########################################
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
RUN apk add --no-cache bash curl git
WORKDIR /src
COPY . .
# overwrite web assets with the freshly built frontend output
COPY --from=frontend /src/core/cmd/server/web /src/core/cmd/server/web
# download KVM helper binaries that get //go:embed'd into the agent
RUN bash agent/utils/vm/helper/prepare.sh
ARG TARGETARCH
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=$TARGETARCH \
    GOPROXY=https://goproxy.cn,direct \
    GOTOOLCHAIN=auto
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd core && go build -trimpath -ldflags '-s -w' -o /out/1panel ./cmd/server
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd agent && go build -trimpath -ldflags '-s -w' -o /out/1panel-agent ./cmd/server

########################################
# Stage 3: runtime (target arch)
########################################
FROM --platform=$TARGETPLATFORM alpine:3.20
RUN apk add --no-cache \
        bash ca-certificates tzdata curl tar gzip unzip \
        docker-cli docker-cli-compose shadow \
        openssh-keygen \
 && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
 && echo "Asia/Shanghai" > /etc/timezone
COPY --from=builder /out/1panel /usr/local/bin/1panel
COPY --from=builder /out/1panel-agent /usr/local/bin/1panel-agent
RUN ln -sf /usr/local/bin/1panel /usr/local/bin/1panel-core
COPY docker/1pctl /usr/local/bin/1pctl
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /usr/local/bin/1panel /usr/local/bin/1panel-agent /usr/local/bin/1pctl /entrypoint.sh \
 && mkdir -p /opt/1panel /etc/1panel /var/log
ENV PANEL_BASE_DIR=/opt \
    PANEL_PORT=9999 \
    PANEL_USERNAME=admin \
    PANEL_PASSWORD=admin123 \
    PANEL_ENTRANCE=entrance \
    PANEL_LANGUAGE=zh \
    PANEL_EDITION=cn \
    PANEL_VERSION=v2.0.0
EXPOSE 9999
VOLUME ["/opt/1panel"]
ENTRYPOINT ["/entrypoint.sh"]
