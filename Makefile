# Skein build entry points. Go runs inside Docker so the host needs only
# Docker and Node. Override GO to use a local toolchain: make GO=go test

GO_IMAGE ?= golang:1.26-alpine
SQLC_IMAGE ?= sqlc/sqlc:1.31.1
UID_GID  := $(shell id -u):$(shell id -g)
GO ?= docker run --rm -u $(UID_GID) \
	-e HOME=/tmp -e CGO_ENABLED=0 \
	-e GOCACHE=/src/.cache/go-build -e GOMODCACHE=/src/.cache/go-mod \
	-v $(CURDIR):/src -w /src $(GO_IMAGE) go

# Explicit roots: ./... would walk data/, which Postgres owns at runtime.
PKGS := ./cmd/... ./internal/...

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/adamsih300u/skein/internal/version.Version=$(VERSION)
IMAGE   ?= skein:dev

.PHONY: all gen gen-sql gen-go gen-web web test vet build image run tidy clean sample-media smoke

all: gen web test build

## Codegen: OpenAPI -> Go + TS types and server; SQL -> typed Go queries
gen: gen-sql gen-go gen-web

gen-sql:
	docker run --rm -u $(UID_GID) -v $(CURDIR):/src -w /src $(SQLC_IMAGE) generate

gen-go:
	$(GO) generate ./internal/apitypes/...

gen-web:
	cd web && npm run gen

## Web client (builds into internal/webui/dist for go:embed)
web:
	cd web && npm ci && npm run check && npm run build

vet:
	$(GO) vet $(PKGS)

test: vet
	$(GO) test $(PKGS)

build:
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/skein ./cmd/skein

tidy:
	$(GO) mod tidy

image:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

run: image
	docker compose up

## Test media and an end-to-end smoke run on :18096 in a throwaway project
sample-media: image
	./scripts/sample-media.sh data/media

smoke: image
	mkdir -p data/smoke/config
	SKEIN_DATA=./data/smoke SKEIN_PORT=18096 docker compose -p skein-smoke up -d --wait
	BASE=http://localhost:18096 ./scripts/smoke.sh; \
	SKEIN_DATA=./data/smoke SKEIN_PORT=18096 docker compose -p skein-smoke down

clean:
	rm -rf bin internal/webui/dist/assets internal/webui/dist/index.html
