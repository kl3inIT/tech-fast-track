# The backend's checks, named once for the developer's machine and CI (.github/workflows/backend.yml), adapted from
# second-bite's server/Makefile. Run from server/.

GO ?= go
GOLANGCI_LINT ?= golangci-lint
BASE ?= origin/main

.PHONY: help verify fmt lint test test-race tidy-check sqlc-check migration-check web build

help:
	@echo make verify           the checks CI runs: tidy, sqlc, lint, tests
	@echo make fmt              format the code
	@echo make lint             golangci-lint
	@echo make test             tests, including the boundary, contract and PostgreSQL checks (needs Docker)
	@echo make test-race        the tests with the race detector (needs a C compiler)
	@echo make tidy-check       go.mod and go.sum are tidy
	@echo make sqlc-check       the code sqlc generates is current
	@echo make migration-check  no migration on BASE=$(BASE) is changed, renamed or removed
	@echo make web              build the web app and copy it where the binary embeds it
	@echo make build            the binary with the web app embedded, as bin/fasttrack

verify: tidy-check sqlc-check lint test

fmt:
	$(GOLANGCI_LINT) fmt ./...

lint:
	$(GOLANGCI_LINT) run ./...

test:
	$(GO) test -count=1 ./...

test-race: export CGO_ENABLED = 1
test-race:
	$(GO) test -race -count=1 ./...

tidy-check:
	$(GO) mod tidy -diff

sqlc-check:
	$(GO) tool sqlc diff

migration-check:
	git diff --exit-code --name-status --no-renames --diff-filter=a $(BASE)...HEAD -- "migrations/*.sql"

web:
	cd ../web && pnpm install --frozen-lockfile && pnpm build
	cp -R ../web/dist/. internal/webui/dist/

build: web
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/fasttrack ./cmd/fasttrack
