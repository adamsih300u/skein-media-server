# Skein build entry points. Go runs inside Docker so the host needs only
# Docker and Node. Override GO to use a local toolchain: make GO=go test

GO_IMAGE ?= golang:1.26-alpine
UID_GID  := $(shell id -u):$(shell id -g)
GO ?= docker run --rm -u $(UID_GID) \
	-e HOME=/tmp -e CGO_ENABLED=0 \
	-e GOCACHE=/src/.cache/go-build -e GOMODCACHE=/src/.cache/go-mod \
	-v $(CURDIR):/src -w /src $(GO_IMAGE) go

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/adamsih300u/skein/internal/version.Version=$(VERSION)
IMAGE   ?= skein:dev

.PHONY: all gen gen-go gen-web web test vet build image run tidy clean

all: gen web test build

## Codegen: one OpenAPI contract -> Go and TypeScript types
gen: gen-go gen-web

gen-go:
	$(GO) generate ./internal/apitypes/...

gen-web:
	cd web && npm run gen

## Web client (builds into internal/webui/dist for go:embed)
web:
	cd web && npm ci && npm run check && npm run build

vet:
	$(GO) vet ./...

test: vet
	$(GO) test ./...

build:
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/skein ./cmd/skein

tidy:
	$(GO) mod tidy

image:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

run: image
	docker compose up

clean:
	rm -rf bin internal/webui/dist/assets internal/webui/dist/index.html
