# Compose, don't couple: leaf targets do one thing (build / fmt / vet / lint /
# test / cover / frontend-* / run / stop); top-level targets (verify /
# verify-all / dev / clean) only declare dependencies. Local and CI share these
# targets so "green locally, red in CI" disputes go away.

.PHONY: \
	help \
	build vet fmt tidy-check lint lint-new cover test \
	ensure-golangci-lint ensure-frontend-deps \
	frontend-lint frontend-typecheck frontend-test frontend-build frontend-verify \
	e2e ensure-playwright loadtest \
	run run-frontend dev stop clean \
	verify verify-new verify-all

.DEFAULT_GOAL := help

# --------------------------------------------------------------------------
# Toolchain / package scoping
# --------------------------------------------------------------------------

# No VCS stamping: this repo may live outside a git work tree during dev.
export GOFLAGS := -buildvcs=false

# Application packages only. Excludes ./scripts/... (tooling) and any stray Go
# under frontend/node_modules; the coverage floor measures product logic.
GO_PKGS  := ./cmd/... ./internal/...
FRONTEND := frontend

# ---- AI harness gate knobs (override on the CLI, e.g. make verify COVER_MIN=80)
# COVER_MIN     : minimum total coverage %; `make cover` fails below it.
# NEW_FROM      : baseline ref for incremental lint on legacy debt (`make lint-new`).
# COVER_PROFILE : coverage profile file consumed by the gate.
# COVER_EXCLUDE : profile lines matching this RE are dropped before the gate
#                 computes total% — so the floor measures logic we unit-test,
#                 not composition roots / live-infra entry points:
#                   cmd/server/**            main() (process wiring)
#                   internal/bdd/**          godog test harness, not product code
#                 Move a file OUT of this list once it grows a real unit seam.
COVER_MIN     ?= 70
NEW_FROM      ?= origin/main
COVER_PROFILE := cover.out
COVER_EXCLUDE ?= /(cmd/server/|internal/bdd/)

# --------------------------------------------------------------------------
# help (default goal) — self-documents targets tagged with `##`
# --------------------------------------------------------------------------

help:
	@printf '%s\n' \
	  "lazy-rabbit-mmuc — multi-user chat (Go + Gin backend, Vue 3 frontend)" \
	  "" \
	  "Backend:" \
	  "  make build            Compile Go packages (kills hallucinated APIs/deps)" \
	  "  make test             Go tests with race detector + coverage profile" \
	  "  make cover            Enforce coverage floor (COVER_MIN=$(COVER_MIN))" \
	  "  make fmt/vet/lint     Individual gate steps" \
	  "  make tidy-check       go.mod/go.sum must not drift" \
	  "  make run              Run the server locally (:8750)" \
	  "" \
	  "Frontend:" \
	  "  make frontend-verify  Lint + typecheck + unit tests (Vitest)" \
	  "  make run-frontend     Vite dev server (:5173)" \
	  "  make e2e              Playwright end-to-end (boots backend + frontend)" \
	  "" \
	  "Gates:" \
	  "  make verify           Backend merge gate (fmt/vet/build/tidy/lint/cover)" \
	  "  make verify-new       Backend gate with incremental lint vs NEW_FROM" \
	  "  make verify-all       Full cross-stack gate (backend + frontend + e2e)" \
	  "" \
	  "Utilities:" \
	  "  make dev              Run backend + frontend together for local dev" \
	  "  make loadtest         MDD load check against a running server" \
	  "  make stop / clean     Stop dev processes / remove build artifacts" \
	  "" \
	  "Knobs: COVER_MIN=$(COVER_MIN)  NEW_FROM=$(NEW_FROM)"

# --------------------------------------------------------------------------
# backend AI harness gate — see https://www.fanyamin.com/golang-ai-harness.html
# "First tighten what the toolchain gives for free, then add the missing half."
# --------------------------------------------------------------------------

## compile all application packages; hallucinated APIs / missing deps die here.
build:
	go build $(GO_PKGS)

## basic, zero-config static analysis (Printf, struct tags, lock copies, ...).
vet:
	go vet $(GO_PKGS)

## check gofmt; fail if any Go file is not formatted.
fmt:
	@u="$$(gofmt -l . 2>/dev/null || true)"; \
	if [ -n "$$u" ]; then echo "not gofmt'd:"; echo "$$u"; exit 1; fi

## go.mod/go.sum must not drift; catches dependencies an agent added silently.
## Skips the diff outside a git work tree (dev may run before `git init`).
tidy-check:
	go mod tidy
	@if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then \
		git diff --exit-code go.mod go.sum || { echo "go.mod/go.sum changed by tidy"; exit 1; }; \
	else \
		echo "tidy-check: no git repo, skipping diff"; \
	fi

## install golangci-lint if missing (version pinned in CI; latest locally).
ensure-golangci-lint:
	@command -v golangci-lint >/dev/null || \
		go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

## full meta-linter gate (errcheck/staticcheck/depguard/noctx/bodyclose/...).
lint: ensure-golangci-lint
	golangci-lint run $(GO_PKGS)

## legacy-friendly lint: only block NEW violations vs NEW_FROM (freeze old debt).
lint-new: ensure-golangci-lint
	golangci-lint run --new-from-rev=$(NEW_FROM) $(GO_PKGS)

## Go tests with the race detector and an atomic coverage profile.
test:
	go test -race -coverprofile=$(COVER_PROFILE) -covermode=atomic $(GO_PKGS)

## fail when total coverage drops below COVER_MIN. The gate is computed on a
## COVER_EXCLUDE-filtered copy so composition roots / test harnesses don't drag
## the floor down; the full profile is kept intact for per-file inspection.
cover: test
	@gated=$(COVER_PROFILE).gated; \
	head -n1 $(COVER_PROFILE) > $$gated; \
	tail -n +2 $(COVER_PROFILE) | grep -vE '$(COVER_EXCLUDE)' >> $$gated || true; \
	raw=$$(go tool cover -func=$(COVER_PROFILE) | awk '/^total:/{gsub(/%/,"",$$3);print $$3}'); \
	t=$$(go tool cover -func=$$gated | awk '/^total:/{gsub(/%/,"",$$3);print $$3}'); \
	echo "coverage: $$t% gated (raw $$raw%, min $(COVER_MIN)%)"; \
	awk -v t="$$t" -v m="$(COVER_MIN)" 'BEGIN{exit (t+0 < m+0)}' || \
		{ echo "coverage $$t% is below $(COVER_MIN)%"; exit 1; }

# --------------------------------------------------------------------------
# frontend gate (Vue 3 + Vite + Vitest + Playwright)
# --------------------------------------------------------------------------

## install frontend deps only when node_modules is missing (idempotent).
ensure-frontend-deps:
	@[ -d $(FRONTEND)/node_modules ] || (cd $(FRONTEND) && npm install)

frontend-lint: ensure-frontend-deps       ## eslint + prettier check
	cd $(FRONTEND) && npm run lint && npm run format:check

frontend-typecheck: ensure-frontend-deps  ## vue-tsc type check
	cd $(FRONTEND) && npm run typecheck

frontend-test: ensure-frontend-deps        ## Vitest unit/component tests
	cd $(FRONTEND) && npm run test:unit

frontend-build: ensure-frontend-deps       ## production build
	cd $(FRONTEND) && npm run build

## frontend merge gate (lint + typecheck + unit tests).
frontend-verify: ensure-frontend-deps
	cd $(FRONTEND) && npm run verify

## install the Playwright browser if missing, then run E2E (boots both servers).
ensure-playwright: ensure-frontend-deps
	@cd $(FRONTEND) && npx playwright install chromium >/dev/null 2>&1 || true

e2e: ensure-playwright
	cd $(FRONTEND) && npm run e2e

# --------------------------------------------------------------------------
# run / dev — leaf run targets
# --------------------------------------------------------------------------

## run the Go server locally (:8750).
run:
	@go version
	go run ./cmd/server

## run the Vite dev server (:5173, proxies /ws and /metrics to :8750).
run-frontend: ensure-frontend-deps
	cd $(FRONTEND) && npm run dev

## run backend + frontend together for local development.
dev:
	@echo "Starting backend (:8750) and frontend (:5173). Ctrl-C to stop."
	@$(MAKE) -j2 run run-frontend

## MDD load check: drives messages through a running server and prints the
## achieved throughput + p95 latency against docs/mdd-targets.md.
loadtest:
	go run ./scripts/loadtest -addr localhost:8750 -room load1 -n 10 -rate 200 -dur 10s

# --------------------------------------------------------------------------
# stop / clean
# --------------------------------------------------------------------------

## stop stray local dev processes (server + Vite).
stop:
	@echo "Stopping local dev processes..."
	-@pkill -f 'go run ./cmd/server' >/dev/null 2>&1 || true
	-@pkill -f 'lazy-rabbit-mmuc' >/dev/null 2>&1 || true
	-@pkill -f 'vite' >/dev/null 2>&1 || true

## stop dev processes and remove build/coverage artifacts.
clean: stop
	@echo "Removing build and coverage artifacts..."
	-@rm -f $(COVER_PROFILE) $(COVER_PROFILE).gated coverage.html
	-@rm -rf $(FRONTEND)/dist $(FRONTEND)/playwright-report $(FRONTEND)/test-results

# --------------------------------------------------------------------------
# composed merge gates — any red blocks the merge
# --------------------------------------------------------------------------

## full backend merge gate: any red blocks the merge. CI and pre-push run this.
verify: fmt vet build tidy-check lint cover
	@echo "verify: backend checks passed"

## legacy-friendly backend gate: lint only blocks new violations vs NEW_FROM.
verify-new: fmt vet build tidy-check lint-new cover
	@echo "verify-new: backend checks passed (legacy debt frozen at $(NEW_FROM))"

## full cross-stack gate: backend + frontend + end-to-end.
verify-all: verify frontend-verify e2e
	@echo "verify-all: all checks passed"
