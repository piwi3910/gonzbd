# syntax=docker/dockerfile:1

# Frontend: Vite builds into internal/web/dist (see web/vite.config.ts).
# The bundle is architecture independent, so it is always built natively.
FROM --platform=$BUILDPLATFORM node:26-bookworm-slim AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN mkdir -p /src/internal/web && npm run build

# Backend: cgo is required (GONZBD-ADR-8), hence the C and C++ toolchain.
FROM golang:1.27-bookworm AS build
RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY go.mod go.sum* ./
# A replace in go.mod points here (the stub of the torrent library's SQLite adapter), so it is needed
# before the modules are downloaded.
COPY third_party/llsqlite-stub third_party/llsqlite-stub
RUN go mod download
COPY . .
COPY --from=web /src/internal/web/dist ./internal/web/dist
ARG VERSION=dev
ARG COMMIT=
ARG BUILD_DATE=
RUN CGO_ENABLED=1 go build -trimpath \
    -ldflags "-s -w -X github.com/piwi3910/gonzbd/internal/buildinfo.Version=${VERSION} -X github.com/piwi3910/gonzbd/internal/buildinfo.Commit=${COMMIT} -X github.com/piwi3910/gonzbd/internal/buildinfo.Date=${BUILD_DATE}" \
    -o /out/gonzbd ./cmd/gonzbd

# Mount points, created here so Docker seeds new named volumes owned by the
# image user. Distroless has no shell, hence done in the build stage.
RUN mkdir -p /rootfs/config /rootfs/downloads/tmp

# Runtime: distroless cc ships glibc, libstdc++ and libgcc but no shell, no
# package manager and no Node.js. Runs as the image's "nonroot" user,
# UID/GID 65532 (override with --user, or start as root with PUID and PGID,
# see docs/container.md). Everything written lives under /config and
# /downloads (temp dir included), so --read-only needs no tmpfs.
FROM gcr.io/distroless/cc-debian12:nonroot
COPY --from=build /out/gonzbd /usr/local/bin/gonzbd
COPY THIRD_PARTY_NOTICES.md /usr/share/doc/gonzbd/THIRD_PARTY_NOTICES.md
COPY --from=build --chown=65532:65532 /rootfs/ /
ENV GONZBD_STATE_DIR=/config \
    GONZBD_TEMP_DIR=/downloads/tmp \
    GONZBD_INCOMPLETE_DIR=/downloads/incomplete \
    GONZBD_COMPLETE_DIR=/downloads/complete
USER 65532:65532
EXPOSE 8080
VOLUME ["/config", "/downloads"]
# The distroless image has no shell or curl: gonzbd probes itself.
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
  CMD ["/usr/local/bin/gonzbd", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/gonzbd"]
CMD ["serve"]
