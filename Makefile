# gonzbd build entry points. CGO is required (GONZBD-ADR-8).
export CGO_ENABLED := 1
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BI := github.com/piwi3910/gonzbd/internal/buildinfo
LDFLAGS := -X $(BI).Version=$(VERSION) -X $(BI).Commit=$(shell git rev-parse HEAD 2>/dev/null) -X $(BI).Date=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)

.PHONY: all web build plugins tagging test test-go test-web lint lint-go lint-web clean

all: web build

web:
	cd web && npm ci && npm run build

build:
	go build -ldflags "$(LDFLAGS)" -o bin/gonzbd ./cmd/gonzbd

plugins:
	go run ./scripts/firstparty build

tagging:
	go build -o bin/gonzbd-tagging ./plugins/tagging

test: test-go test-web

test-go:
	go test -race ./...

test-web:
	cd web && npm test

lint: lint-go lint-web

lint-go:
	go vet ./...
	golangci-lint run ./...

lint-web:
	cd web && npm run lint

clean:
	rm -rf bin
	find internal/web/dist -mindepth 1 ! -name .gitkeep -delete
