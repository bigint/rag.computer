# syntax=docker/dockerfile:1
# check=error=true

FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY server/ server/
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    export CGO_ENABLED=0 GOOS=linux GOARCH="$TARGETARCH" \
 && go build -trimpath -ldflags="-s -w" -o /bigrag ./server

FROM --platform=$BUILDPLATFORM docker.io/library/node:26-slim@sha256:a74d637856659a6f5bb7e8e815a0c9c0be1901711ae0d0279c1e8a53e8d0c27e AS web
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
COPY web/patches ./patches
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM docker.io/library/debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0
LABEL org.opencontainers.image.title=bigRAG \
      org.opencontainers.image.source=https://github.com/bigint/rag.computer \
      org.opencontainers.image.licenses=MIT

RUN apt-get update -qq && \
    apt-get install --no-install-recommends -y ca-certificates && \
    rm -rf /var/lib/apt/lists /var/cache/apt/archives

RUN groupadd --system --gid 1000 bigrag && \
    useradd bigrag --uid 1000 --gid 1000 && \
    mkdir -p /bigrag/data/uploads && \
    chown -R 1000:1000 /bigrag/data

WORKDIR /bigrag

COPY --from=build /bigrag /bigrag/bin/bigrag
COPY LICENSE /usr/share/doc/bigrag/LICENSE
COPY --from=web /src/web/dist /bigrag/web

ARG VERSION=dev

ENV PORT=4000 \
    PATH="/bigrag/bin:$PATH" \
    BIGRAG_WEB_DIR=/bigrag/web \
    BIGRAG_UPLOAD_DIR=/bigrag/data/uploads \
    BIGRAG_VERSION=$VERSION
USER 1000:1000

EXPOSE 4000
ENTRYPOINT ["/bigrag/bin/bigrag"]
CMD ["serve"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=1m \
  CMD ["/bigrag/bin/bigrag", "healthcheck"]
