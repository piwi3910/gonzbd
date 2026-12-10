# syntax=docker/dockerfile:1

# Frontend: Vite builds into internal/web/dist (see web/vite.config.ts).
FROM node:26-bookworm-slim AS web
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
RUN go mod download
COPY . .
COPY --from=web /src/internal/web/dist ./internal/web/dist
ARG VERSION=dev
RUN CGO_ENABLED=1 go build -trimpath \
    -ldflags "-s -w -X github.com/piwi3910/gonzbd/internal/buildinfo.Version=${VERSION}" \
    -o /out/gonzbd ./cmd/gonzbd

# Runtime: distroless cc ships glibc, libstdc++ and libgcc but no shell, no
# package manager and no Node.js. Runs as the image's "nonroot" user,
# UID/GID 65532. Mounted volumes must be writable by that UID.
FROM gcr.io/distroless/cc-debian12:nonroot
COPY --from=build /out/gonzbd /usr/local/bin/gonzbd
USER 65532:65532
EXPOSE 8080
VOLUME ["/config", "/downloads"]
ENTRYPOINT ["/usr/local/bin/gonzbd"]
CMD ["serve"]
