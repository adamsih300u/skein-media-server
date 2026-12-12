# Skein build entry points. Go runs inside Docker so the host needs only
# Docker and Node. Override GO to use a local toolchain: make GO=go test

GO_IMAGE ?= golang:1.26-alpine
SQLC_IMAGE ?= sqlc/sqlc:1.31.1
UID_GID  := $(shell id -u):$(shell id -g)
GO_RUN = docker run --rm -u $(UID_GID) \
	-e HOME=/tmp -e CGO_ENABLED=0 \
	-e GOCACHE=/src/.cache/go-build -e GOMODCACHE=/src/.cache/go-mod \
	-v $(CURDIR):/src -w /src
GO ?= $(GO_RUN) $(GO_IMAGE) go

# Explicit roots: ./... would walk data/, which Postgres owns at runtime.
PKGS := ./cmd/... ./internal/...

# ADR 0062: a server/vX.Y.Z tag sets the version. Untagged builds read X.Y.Z-N-gHASH.
VERSION ?= $(shell sh scripts/version.sh)
LDFLAGS := -s -w -X github.com/adamsih300u/skein/internal/version.Version=$(VERSION)
IMAGE   ?= skein:dev
DOCKER_BUILD ?= docker build

.PHONY: all gen gen-level gen-sql gen-go gen-web gen-roku roku roku-release web test test-db vet build image run tidy clean sample-media smoke

all: gen web test build

## Codegen: OpenAPI -> Go + TS types and server; SQL -> typed Go queries
gen: gen-sql gen-go gen-level gen-web gen-roku

gen-level:
	sh scripts/gen-api-level.sh

gen-sql:
	docker run --rm -u $(UID_GID) -v $(CURDIR):/src -w /src $(SQLC_IMAGE) generate

gen-go:
	$(GO) generate ./internal/apitypes/...

gen-web:
	cd web && npm run gen

gen-roku:
	cd roku && npm ci --silent && npm run gen

## Roku app: build and sideload onto ROKU_HOST (docs/roku.md)
roku: gen-roku
	cd roku && npm run build && npm run install-app

## Roku app for packaging: no default server address (docs/roku.md, Publish)
roku-release: gen-roku
	cd roku && npm run build:release && npm run install-app

## Web client (builds into internal/webui/dist for go:embed)
web:
	cd web && npm ci && npm run check && VITE_SKEIN_VERSION=$(VERSION) npm run build

vet:
	$(GO) vet $(PKGS)

test: vet
	$(GO) test $(PKGS)

## Database tests (RLS, migrations) against a throwaway Postgres
TESTDB := skein-testdb
PGIMAGE ?= postgres:18-alpine
test-db:
	docker network create $(TESTDB) >/dev/null 2>&1 || true
	docker run -d --rm --name $(TESTDB) --network $(TESTDB) -e POSTGRES_USER=skein \
		-e POSTGRES_PASSWORD=test -e POSTGRES_DB=skein $(PGIMAGE) >/dev/null
	until docker exec $(TESTDB) pg_isready -U skein -d skein >/dev/null 2>&1; do sleep 1; done; sleep 1
	$(GO_RUN) --network $(TESTDB) -e SKEIN_TEST_DATABASE_URL=postgres://skein:test@$(TESTDB):5432/skein?sslmode=disable \
		$(GO_IMAGE) go test -count=1 -p 1 $(TESTFLAGS) $(PKGS); s=$$?; docker stop $(TESTDB) >/dev/null; exit $$s

build:
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/skein ./cmd/skein

tidy:
	$(GO) mod tidy

# Built-in provider keys come from SKEIN_BUILD_* in the gitignored .env and
# are passed as BuildKit secrets. NOKEYS=1 builds an image without them.
# CI uses this target too, adding BUILD_FLAGS; IMAGE= builds without a tag.
image:
	@set -a; [ ! -f .env ] || . ./.env; set +a; S=""; \
	if [ -z "$(NOKEYS)" ]; then \
	  [ -z "$$SKEIN_BUILD_TMDB_KEY" ] || S="$$S --secret id=tmdb_key,env=SKEIN_BUILD_TMDB_KEY"; \
	  [ -z "$$SKEIN_BUILD_FANART_KEY" ] || S="$$S --secret id=fanart_key,env=SKEIN_BUILD_FANART_KEY"; \
	fi; \
	ID=none; [ -z "$$S" ] || ID=$$(printf '%s|%s' "$$SKEIN_BUILD_TMDB_KEY" "$$SKEIN_BUILD_FANART_KEY" | sha256sum | cut -c1-12); \
	echo "$(DOCKER_BUILD)$$(echo $$S | sed 's/,env=[A-Z_]*//g') --build-arg KEYS_ID=$$ID $(if $(IMAGE),-t $(IMAGE)) ."; \
	$(DOCKER_BUILD) --build-arg VERSION=$(VERSION) --build-arg KEYS_ID=$$ID $$S $(if $(IMAGE),-t $(IMAGE)) $(BUILD_FLAGS) .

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
