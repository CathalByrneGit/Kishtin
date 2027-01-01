GO ?= go
BUN ?= bun
OAPI_CODEGEN ?= $(GO) run github.com/doordash-oss/oapi-codegen-dd/v3/cmd/oapi-codegen@v3.76.3
SQLC ?= sqlc
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build release-snapshot test test-cgo test-wasm demo-wasm demo demo-e2e lint generate migrate dev frontend frontend-deps frontend-test test-pg test-duckdb docs docs-serve site e2e

# The Go build embeds frontend/dist, so build the screens first.
build: frontend
	$(GO) build -ldflags "-X main.version=$(VERSION)" -o bin/ ./cmd/...

# Builds every release download into dist/ without publishing, to try a
# release locally. Needs goreleaser v2.
release-snapshot:
	goreleaser release --snapshot --clean

# The documentation site (docs/ built with Zensical into website/site/).
# Needs uv (https://docs.astral.sh/uv/); published by .github/workflows/docs.yml.
UV ?= uv
docs:
	$(UV) run --project website --frozen zensical build --strict --clean -f zensical.toml

# The documentation site with the browser demo inside it, as published. The
# docs build cleans its folder, so the demo is copied in afterwards.
site: docs demo
	mkdir -p website/site/demo
	cp -R frontend/dist-demo/. website/site/demo/
	cp internal/legal/licenses.txt website/site/demo/licenses.txt

docs-serve:
	$(UV) run --project website --frozen zensical serve -f zensical.toml

# Browser tests of the screens against a real kishtind with a synthetic
# kitchen. Needs the Playwright browser once: cd e2e && bunx playwright install chromium
e2e: build
	cd e2e && $(BUN) install --frozen-lockfile && $(BUN) x playwright test

frontend-deps:
	git submodule update --init frontend/vendor/kit-ui
	cd frontend && $(BUN) install --frozen-lockfile

frontend: frontend-deps
	cd frontend && $(BUN) run build

frontend-test: frontend-deps
	cd frontend && $(BUN) run check && $(BUN) run test && $(BUN) run kit-ui-check

test: frontend
	$(GO) test ./...

# The conformance suite must pass on both SQLite drivers.
test-cgo: frontend
	CGO_ENABLED=1 $(GO) test -tags sqlite_cgo ./...

# The store's conformance suite on the browser demo's SQLite driver. The
# environment is cleared because Go's wasm runner fails on a large one.
test-wasm:
	GOOS=js GOARCH=wasm $(GO) test -c -o bin/sqlite.test.wasm ./internal/store/sqlite
	cd internal/store/sqlite && env -i PATH="$$PATH" HOME="$$HOME" \
	  "$$($(GO) env GOROOT)/lib/wasm/go_js_wasm_exec" $(CURDIR)/bin/sqlite.test.wasm -test.run 'TestConformance' -test.v
	GOOS=js GOARCH=wasm $(GO) test -c -o bin/bridge.test.wasm ./cmd/kishtin-demo
	env -i PATH="$$PATH" HOME="$$HOME" \
	  "$$($(GO) env GOROOT)/lib/wasm/go_js_wasm_exec" bin/bridge.test.wasm -test.v

# The browser demo's Go program, Go's loader for it and the worker script.
# The program is shipped gzipped, so the download is small on any host.
DEMO_DIR = frontend/dist-demo
demo-wasm:
	mkdir -p $(DEMO_DIR) bin
	GOOS=js GOARCH=wasm $(GO) build -trimpath -ldflags "-s -w" -o bin/kishtin.wasm ./cmd/kishtin-demo
	gzip -9 -n -c bin/kishtin.wasm > $(DEMO_DIR)/kishtin.wasm.bin
	install -m 644 "$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js" $(DEMO_DIR)/wasm_exec.js
	install -m 644 frontend/demo/worker.js $(DEMO_DIR)/worker.js

# The whole browser demo, as static files in frontend/dist-demo.
demo: demo-wasm frontend-deps
	cd frontend && VERSION=$(VERSION) $(BUN) run build:demo

# Browser tests of the demo, served from a folder as the docs site serves it.
demo-e2e: demo
	mkdir -p e2e/.demo-root/Kishtin/demo
	cp -R frontend/dist-demo/. e2e/.demo-root/Kishtin/demo/
	cd e2e && $(BUN) install --frozen-lockfile && $(BUN) x playwright test -c playwright.demo.config.ts

lint: frontend
	golangci-lint run

# Regenerate sqlc queries, the OpenAPI spec, the CLI's API client, the
# frontend's API types and the licence notices built into the programs.
generate:
	$(SQLC) generate
	$(GO) run ./cmd/kishtind openapi > api/openapi.json
	$(OAPI_CODEGEN) --config internal/client/cfg.yaml api/openapi.json
	cd frontend && $(BUN) run generate:api
	$(GO) run ./scripts/licenses > internal/legal/licenses.txt

# Migrations run when kishtind starts; this applies them without serving.
migrate:
	$(GO) run ./cmd/kishtind migrate

# Runs the server on :8080 and the Vite dev server with live reload on
# :5173, which proxies /api to the server.
dev: frontend
	$(GO) run ./cmd/kishtind & (cd frontend && $(BUN) run dev); kill %1

test-pg test-duckdb:
	@echo "The Postgres and DuckDB backends are not built yet." >&2; exit 1
