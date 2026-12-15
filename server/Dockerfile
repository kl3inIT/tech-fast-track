# syntax=docker/dockerfile:1.7
# Build from the repository root: docker build -f server/Dockerfile -t fasttrack-server .
# One image: the web app is built first and embedded in the Go binary (server/internal/webui), so nothing runs Node.

FROM node:24-slim AS web

RUN npm install --global pnpm@12.14.0

WORKDIR /workspace/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile

# The generated API client is committed, so the build does not read api/.
COPY web/ ./
RUN pnpm build

FROM golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d AS build

WORKDIR /workspace/server
COPY server/go.mod server/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY server/ ./
COPY --from=web /workspace/web/dist/ ./internal/webui/dist/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fasttrack ./cmd/fasttrack

# Distroless: no shell and no package manager; the health check is the binary's own command.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931

ARG VCS_REF=unknown
LABEL org.opencontainers.image.title="Technology Fast Track Server" \
      org.opencontainers.image.source="https://github.com/kl3inIT/tech-fast-track" \
      org.opencontainers.image.revision="${VCS_REF}"

COPY --from=build /out/fasttrack /usr/local/bin/fasttrack

# The database URL and secrets are set where the image runs; secrets are files under /run/secrets.
ENV FASTTRACK_HTTP_ADDR=:8080 \
    FASTTRACK_LOG_FORMAT=json

USER nonroot
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=5s --start-period=60s --retries=3 CMD ["fasttrack", "health"]
ENTRYPOINT ["fasttrack"]
CMD ["serve"]
