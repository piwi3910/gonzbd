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
    -ldflags "-s -w -X github.com/piwi3910/gonzo/internal/buildinfo.Version=${VERSION} -X github.com/piwi3910/gonzo/internal/buildinfo.Commit=${COMMIT} -X github.com/piwi3910/gonzo/internal/buildinfo.Date=${BUILD_DATE}" \
    -o /out/gonzod ./cmd/gonzod

# Mount points, created here so Docker seeds new named volumes owned by the
# image user. Distroless has no shell, hence done in the build stage.
RUN mkdir -p /rootfs/config /rootfs/downloads/tmp

# Country data (GONZBD-332): the DB-IP "IP to Country Lite" database, CC BY 4.0 (credit in
# THIRD_PARTY_NOTICES.md). It is fetched here, at build time, never at run time, in a stage of the
# image the build already pulls. One month is pinned with the SHA-256 of its .mmdb.gz; the build fails
# when the checksum differs. The monthly workflow .github/workflows/geo-data.yml moves both values.
FROM golang:1.27-bookworm AS geo
ARG GEO_MONTH=2026-12
ARG GEO_SHA256=377db6bea7629904eace4bfc84291d1bf9008bc05c71a1b24af2ffa37b10c521
ADD --checksum=sha256:${GEO_SHA256} https://download.db-ip.com/free/dbip-country-lite-${GEO_MONTH}.mmdb.gz /geo/dbip-country-lite.mmdb.gz
RUN gunzip /geo/dbip-country-lite.mmdb.gz && chmod 0444 /geo/dbip-country-lite.mmdb

# Runtime: distroless cc ships glibc, libstdc++ and libgcc but no shell, no
# package manager and no Node.js. Runs as the image's "nonroot" user,
# UID/GID 65532 (override with --user, or start as root with PUID and PGID,
# see docs/container.md). Everything written lives under /config and
# /downloads (temp dir included), so --read-only needs no tmpfs.
FROM gcr.io/distroless/cc-debian12:nonroot
COPY --from=build /out/gonzod /usr/local/bin/gonzod
COPY THIRD_PARTY_NOTICES.md /usr/share/doc/gonzo/THIRD_PARTY_NOTICES.md
COPY --from=geo /geo/dbip-country-lite.mmdb /usr/share/gonzo/geo/dbip-country-lite.mmdb
COPY --from=build --chown=65532:65532 /rootfs/ /
ENV GONZO_STATE_DIR=/config \
    GONZO_TEMP_DIR=/downloads/tmp \
    GONZO_INCOMPLETE_DIR=/downloads/incomplete \
    GONZO_COMPLETE_DIR=/downloads/complete
USER 65532:65532
EXPOSE 8080
VOLUME ["/config", "/downloads"]
# The distroless image has no shell or curl: Gonzo probes itself.
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
  CMD ["/usr/local/bin/gonzod", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/gonzod"]
CMD ["serve"]
