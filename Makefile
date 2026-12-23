# mljr-web Makefile — PROJECT-parameterized.

# --- pinned versions (bump + `make upgrade-deps` to refresh) -------------------
TAILWIND_VERSION ?= v4.1.17
DATASTAR_VERSION ?= 1.0.2
ALTCHA_VERSION   ?= 3.0.11
LEAFLET_VERSION  ?= 1.9.4
LEAFLET_MARKERCLUSTER_VERSION ?= 1.5.3
MERMAID_VERSION  ?= 11.4.0

# --- paths ---------------------------------------------------------------------
PROJECT ?= homepage
PKG      := ./projects/$(PROJECT)
CSS_IN   := projects/$(PROJECT)/assets/css/input.css
CSS_OUT  := projects/$(PROJECT)/assets/static/app.css
PORT     ?= 8090
BUILD_TAGS := $(if $(filter showcase,$(PROJECT)),showcase)
BUILD_TAG_FLAGS := $(if $(BUILD_TAGS),-tags=$(BUILD_TAGS))

TAILWIND := bin/tailwindcss
AIR      := bin/air

# Pretty URL line printed by `make dev` / `make dev-showcase`.
URL_LINE = printf "\n  \033[1;36m▸ http://localhost:%s\033[0m\n\n"

UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)
ifeq ($(UNAME_S),Linux)
  ifeq ($(UNAME_M),x86_64)
    TW_BIN := tailwindcss-linux-x64
  else ifeq ($(UNAME_M),aarch64)
    TW_BIN := tailwindcss-linux-arm64
  endif
endif
ifeq ($(UNAME_S),Darwin)
  ifeq ($(UNAME_M),arm64)
    TW_BIN := tailwindcss-macos-arm64
  else
    TW_BIN := tailwindcss-macos-x64
  endif
endif

.PHONY: help setup tailwind vendor-js air icons dev dev-showcase dev-regex dev-cron dev-codec dev-newsletter build check fmt vet lint test test-showcase vuln guard-classes docker upgrade-deps clean sync-assets data-update data-pull

help:           ## list targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN{FS=":.*?## "}; {printf "  %-22s %s\n", $$1, $$2}'

# --- setup ---------------------------------------------------------------------
setup: tailwind vendor-js air ## fetch tailwind binary + datastar.js + altcha.js + air + go mod tidy
	go mod tidy

air: $(AIR) ## install air for Go hot-reload into ./bin
$(AIR):
	@mkdir -p bin
	GOBIN=$(PWD)/bin go install github.com/air-verse/air@latest

tailwind: $(TAILWIND) ## download tailwind standalone binary
$(TAILWIND):
	@mkdir -p bin
	curl -fsSL https://github.com/tailwindlabs/tailwindcss/releases/download/$(TAILWIND_VERSION)/$(TW_BIN) -o $(TAILWIND)
	chmod +x $(TAILWIND)

vendor-js: ## vendor datastar.js + altcha.js (ESM browser bundle) into every project's assets/static
	@mkdir -p projects/homepage/assets/static/altcha-workers projects/showcase/assets/static \
	  projects/regex/assets/static projects/cron/assets/static projects/codec/assets/static projects/newsletter/assets/static
	curl -fsSL https://cdn.jsdelivr.net/gh/starfederation/datastar@v$(DATASTAR_VERSION)/bundles/datastar.js \
		-o projects/homepage/assets/static/datastar.js
	cp projects/homepage/assets/static/datastar.js projects/showcase/assets/static/datastar.js
	cp projects/homepage/assets/static/datastar.js projects/regex/assets/static/datastar.js
	cp projects/homepage/assets/static/datastar.js projects/cron/assets/static/datastar.js
	cp projects/homepage/assets/static/datastar.js projects/codec/assets/static/datastar.js
	cp projects/homepage/assets/static/datastar.js projects/newsletter/assets/static/datastar.js
	# altcha: external ESM bundle plus the local SHA worker used by altcha-loader.js
	curl -fsSL https://cdn.jsdelivr.net/npm/altcha@$(ALTCHA_VERSION)/dist/external/altcha.min.js \
		-o projects/homepage/assets/static/altcha.js
	curl -fsSL https://cdn.jsdelivr.net/npm/altcha@$(ALTCHA_VERSION)/dist/workers/sha.js \
		-o projects/homepage/assets/static/altcha-workers/sha.js
	cp projects/homepage/assets/static/altcha.js projects/showcase/assets/static/altcha.js
	mkdir -p projects/showcase/assets/static/altcha-workers
	cp -R projects/homepage/assets/static/altcha-workers/. projects/showcase/assets/static/altcha-workers/
	# leaflet + markercluster: vendored map JS/CSS for the open-map component
	curl -fsSL https://unpkg.com/leaflet@$(LEAFLET_VERSION)/dist/leaflet.js -o projects/homepage/assets/static/leaflet.js
	curl -fsSL https://unpkg.com/leaflet@$(LEAFLET_VERSION)/dist/leaflet.css -o projects/homepage/assets/static/leaflet.css
	curl -fsSL https://unpkg.com/leaflet.markercluster@$(LEAFLET_MARKERCLUSTER_VERSION)/dist/leaflet.markercluster.js -o projects/homepage/assets/static/leaflet.markercluster.js
	curl -fsSL https://unpkg.com/leaflet.markercluster@$(LEAFLET_MARKERCLUSTER_VERSION)/dist/MarkerCluster.css -o projects/homepage/assets/static/MarkerCluster.css
	curl -fsSL https://unpkg.com/leaflet.markercluster@$(LEAFLET_MARKERCLUSTER_VERSION)/dist/MarkerCluster.Default.css -o projects/homepage/assets/static/MarkerCluster.Default.css
	for f in leaflet.js leaflet.css leaflet.markercluster.js MarkerCluster.css MarkerCluster.Default.css; do \
	  cp projects/homepage/assets/static/$$f projects/showcase/assets/static/$$f; \
	done
	# strip sourceMappingURL comments: we don't ship .map files, and the
	# resulting browser devtools 404s are just noise
	for f in projects/homepage/assets/static/datastar.js projects/showcase/assets/static/datastar.js \
	         projects/homepage/assets/static/leaflet.js projects/showcase/assets/static/leaflet.js \
	         projects/homepage/assets/static/leaflet.markercluster.js projects/showcase/assets/static/leaflet.markercluster.js; do \
	  sed -i -e '/sourceMappingURL/d' $$f; \
	done
	# mermaid: vendored UMD bundle (globalThis.mermaid) for project-detail arch diagrams
	curl -fsSL https://cdn.jsdelivr.net/npm/mermaid@$(MERMAID_VERSION)/dist/mermaid.min.js \
		-o projects/homepage/assets/static/mermaid.min.js
	# brand logo: shared by the tool navbar (ToolNavbar) on regex/cron/codec, same asset homepage uses
	@mkdir -p projects/regex/assets/static/img/logo projects/cron/assets/static/img/logo projects/codec/assets/static/img/logo
	cp projects/homepage/assets/static/img/logo/Logo-h.png projects/regex/assets/static/img/logo/Logo-h.png
	cp projects/homepage/assets/static/img/logo/Logo-h.png projects/cron/assets/static/img/logo/Logo-h.png
	cp projects/homepage/assets/static/img/logo/Logo-h.png projects/codec/assets/static/img/logo/Logo-h.png

upgrade-deps: ## re-fetch tailwind + datastar + altcha at the version pins
	rm -f $(TAILWIND)
	$(MAKE) tailwind vendor-js

# --- code-gen ------------------------------------------------------------------
icons: ## regenerate ui/icon/icons_gen.go from tools/icongen/icons.txt
	go run ./tools/icongen

# --- dev / build ---------------------------------------------------------------
# Files a fresh clone lacks (gitignored / submodule). `make dev|build` fetch them on demand,
# so `make setup` is only needed for the first-time tool installs (tailwind, air).
VENDORED_SENTINEL  := projects/homepage/assets/static/datastar.js
SUBMODULE_SENTINEL := mljr-data/README.md

$(VENDORED_SENTINEL):
	$(MAKE) vendor-js

$(SUBMODULE_SENTINEL):
	git submodule update --init mljr-data

dev: $(TAILWIND) $(AIR) $(VENDORED_SENTINEL) sync-assets data-update ## hot-reload a project:  make dev PROJECT=homepage
	$(TAILWIND) -i $(CSS_IN) -o $(CSS_OUT)
	@$(URL_LINE) $(PORT)
	@$(TAILWIND) -i $(CSS_IN) -o $(CSS_OUT) --watch & TW=$$!; \
	  trap "kill $$TW 2>/dev/null" EXIT INT TERM; \
	  if [ -f projects/$(PROJECT)/.env ]; then set -a; . projects/$(PROJECT)/.env; set +a; fi; \
	  MLJR_ENV=dev PORT=$(PORT) AIR_MAIN_PKG=$(PKG) AIR_BUILD_TAGS= \
	    $(AIR) -c .air.toml

dev-showcase: $(TAILWIND) $(AIR) $(VENDORED_SENTINEL) ## run the catalogue (build tag: showcase)
	$(TAILWIND) -i projects/showcase/assets/css/input.css -o projects/showcase/assets/static/app.css
	@$(URL_LINE) 8091
	@$(TAILWIND) -i projects/showcase/assets/css/input.css -o projects/showcase/assets/static/app.css --watch & TW=$$!; \
	  trap "kill $$TW 2>/dev/null" EXIT INT TERM; \
	  if [ -f projects/showcase/.env ]; then set -a; . projects/showcase/.env; set +a; fi; \
	  MLJR_ENV=dev PORT=8091 AIR_MAIN_PKG=./projects/showcase AIR_BUILD_TAGS=showcase \
	    $(AIR) -c .air.toml

dev-regex: $(TAILWIND) $(AIR) $(VENDORED_SENTINEL) ## run the regex lab (port 8092)
	$(TAILWIND) -i projects/regex/assets/css/input.css -o projects/regex/assets/static/app.css
	@$(URL_LINE) 8092
	@$(TAILWIND) -i projects/regex/assets/css/input.css -o projects/regex/assets/static/app.css --watch & TW=$$!; \
	  trap "kill $$TW 2>/dev/null" EXIT INT TERM; \
	  MLJR_ENV=dev PORT=8092 AIR_MAIN_PKG=./projects/regex AIR_BUILD_TAGS= \
	    $(AIR) -c .air.toml

dev-cron: $(TAILWIND) $(AIR) $(VENDORED_SENTINEL) ## run the cron explorer (port 8093)
	$(TAILWIND) -i projects/cron/assets/css/input.css -o projects/cron/assets/static/app.css
	@$(URL_LINE) 8093
	@$(TAILWIND) -i projects/cron/assets/css/input.css -o projects/cron/assets/static/app.css --watch & TW=$$!; \
	  trap "kill $$TW 2>/dev/null" EXIT INT TERM; \
	  MLJR_ENV=dev PORT=8093 AIR_MAIN_PKG=./projects/cron AIR_BUILD_TAGS= \
	    $(AIR) -c .air.toml

dev-codec: $(TAILWIND) $(AIR) $(VENDORED_SENTINEL) ## run the codec tool (port 8094)
	$(TAILWIND) -i projects/codec/assets/css/input.css -o projects/codec/assets/static/app.css
	@$(URL_LINE) 8094
	@$(TAILWIND) -i projects/codec/assets/css/input.css -o projects/codec/assets/static/app.css --watch & TW=$$!; \
	  trap "kill $$TW 2>/dev/null" EXIT INT TERM; \
	  MLJR_ENV=dev PORT=8094 AIR_MAIN_PKG=./projects/codec AIR_BUILD_TAGS= \
	    $(AIR) -c .air.toml

dev-newsletter: $(TAILWIND) $(AIR) $(VENDORED_SENTINEL) ## run the newsletter app (port 8096)
	$(TAILWIND) -i projects/newsletter/assets/css/input.css -o projects/newsletter/assets/static/app.css
	@$(URL_LINE) 8096
	@$(TAILWIND) -i projects/newsletter/assets/css/input.css -o projects/newsletter/assets/static/app.css --watch & TW=$$!; \
	  trap "kill $$TW 2>/dev/null" EXIT INT TERM; \
	  if [ -f projects/newsletter/.env ]; then set -a; . projects/newsletter/.env; set +a; fi; \
	  MLJR_ENV=dev PORT=8096 AIR_MAIN_PKG=./projects/newsletter AIR_BUILD_TAGS= \
	    $(AIR) -c .air.toml

build: $(TAILWIND) $(VENDORED_SENTINEL) sync-assets ## static binary -> bin/$(PROJECT)
	$(TAILWIND) -i $(CSS_IN) -o $(CSS_OUT) --minify
	CGO_ENABLED=0 go build $(BUILD_TAG_FLAGS) -buildvcs=false -trimpath -ldflags="-s -w -X mljr-web/internal/version.Tag=$$(cat VERSION 2>/dev/null || echo dev)" -o bin/$(PROJECT) $(PKG)

docker: ## per-project image:  make docker PROJECT=homepage TAG=v1
	docker build -f projects/$(PROJECT)/Dockerfile -t mljr/$(PROJECT):$(TAG) .

# --- data ------------------------------------------------------------------
data-update: ## regenerate mljr-data/generated/site-data.json + update seed-cache (needs GITHUB_TOKEN)
	@if [ -f projects/homepage/.env ]; then set -a; . projects/homepage/.env; set +a; fi; \
	  if [ -z "$$GITHUB_TOKEN" ]; then \
	    echo "data-update: GITHUB_TOKEN is not set. Put it in projects/homepage/.env or run: GITHUB_TOKEN=\$$(gh auth token) make dev"; exit 1; \
	  fi; \
	  cd mljr-data/generator && \
	  GITHUB_TOKEN="$$GITHUB_TOKEN" GITHUB_USER="$${GITHUB_USERNAME:-MrCodeEU}" \
	  INTERVALS_API_KEY="$$INTERVALS_API_KEY" INTERVALS_ATHLETE_ID="$$INTERVALS_ATHLETE_ID" \
	  go run ./cmd/generate
	@cp mljr-data/generated/site-data.json projects/homepage/data/seed-cache.json
	@echo "seed-cache.json updated"

data-pull: ## fetch latest mljr-data submodule from origin
	git submodule update --remote --merge mljr-data

sync-assets: $(SUBMODULE_SENTINEL) ## copy mljr-data portfolio images into projects/homepage/assets/static/portfolio
	@rm -rf projects/homepage/assets/static/portfolio
	@mkdir -p projects/homepage/assets/static/portfolio
	@cp -r mljr-data/assets/portfolio/. projects/homepage/assets/static/portfolio/

# --- quality -------------------------------------------------------------------
check: fmt vet lint guard-classes test test-showcase vuln ## full local gate
fmt:
	gofmt -w .
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	elif [ -x bin/goimports ]; then \
		bin/goimports -w .; \
	fi
vet:  ; go vet ./...
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping"; \
	fi
vuln:
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	elif [ -x bin/govulncheck ]; then \
		bin/govulncheck ./...; \
	else \
		echo "govulncheck not installed, skipping"; \
	fi
test: ; go test ./... -race -cover
test-showcase: ; go test -tags showcase ./... -race -cover

test-newsletter-e2e: ## build the newsletter binary and run its e2e smoke test (needs jq, curl)
	@if [ -f projects/newsletter/.env ]; then set -a; . projects/newsletter/.env; set +a; fi; \
	  CGO_ENABLED=0 go build -buildvcs=false -trimpath -o bin/newsletter ./projects/newsletter && \
	  projects/newsletter/e2e/run.sh

guard-classes: ## enforce data-* contract: no class= / Class( in ui/**.go
	@! grep -rnE '(Class\(|h\.Class|[^-]class=)' ui --include='*.go' --exclude-dir=basecoat \
	   || (echo "✗ ui components must not use classes — use data-* + CSS" && exit 1)
	@echo "✓ guard-classes ok"

clean:
	rm -rf bin/*.css bin/$(PROJECT)
