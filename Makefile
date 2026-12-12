# aurora-junkies: common tasks. `make` or `make help` lists them.

IMAGE ?= aurora-junkies:dev
BUMP  ?= patch
PY    ?= python3

.DEFAULT_GOAL := help
.PHONY: help test test-go test-web lint web web-dev build serve demo fetch docker docs release

help: ## show this list
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

test: test-go test-web ## every test suite

test-go: ## Go tests with the race detector
	go vet ./...
	go test -race -count=1 ./...

test-web: ## typecheck and test the UI
	cd web && npm ci && npm run typecheck && npm test

lint: ## gofmt
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

web: ## build the UI into public/dist (commit the result)
	cd web && npm ci && npm run build

web-dev: ## UI dev server with hot reload; run `make serve` or `make demo` next to it
	cd web && npm run dev

build: ## the aurora binary
	go build -trimpath -ldflags "-X main.version=$$(git describe --tags --always 2>/dev/null || echo dev)" -o aurora .

serve: build ## live data on :8080, history in ./storage
	./aurora serve

demo: build ## made-up data on :8080, no network needed
	AURORA_DEMO=true ./aurora serve

fetch: build ## fetch every source once (connectivity check)
	./aurora fetch

docker: ## build the image as aurora-junkies:dev
	docker build -t $(IMAGE) .

docs: ## preview the docs site on :8000
	$(PY) -m venv .venv && .venv/bin/pip install -q -r requirements-docs.txt && .venv/bin/zensical serve

release: ## start the release workflow on GitHub (BUMP=patch|minor|major)
	gh workflow run release.yml -f bump=$(BUMP)
