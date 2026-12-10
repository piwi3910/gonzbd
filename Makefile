# gonzbd build entry points. CGO is required (GONZBD-ADR-8).
export CGO_ENABLED := 1
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/piwi3910/gonzbd/internal/buildinfo.Version=$(VERSION)

.PHONY: all web build test test-go test-web lint lint-go lint-web clean

all: web build

web:
	cd web && npm ci && npm run build

build:
	go build -ldflags "$(LDFLAGS)" -o bin/gonzbd ./cmd/gonzbd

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
