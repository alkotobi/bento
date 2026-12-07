# bento — open-source, Bento-inspired visual database application.
#
#   make            build + full check
#   make check      fmt-check + vet + lint + check-size + check-imports +
#                   scan-secrets + test-race
#   make format     gofmt/fumpt in place
#   make test       go test ./...
#   make test-race  go test -race ./...
#   make cover      coverage report
#   make clean      remove build/coverage artifacts
#
# Hard rules from AGENTS.md are enforced by check: file cap 1000 (target 400),
# downward-only imports, no secrets.

GO       ?= go
BIN      := bin
LINE_CAP     ?= 1000
LINE_TARGET  ?= 400
FORMATTER  := $(shell command -v gofumpt 2>/dev/null || command -v gofmt)

.PHONY: all check build test test-race vet fmt fmt-check lint \
        check-size check-imports scan-secrets vuln cover clean \
        frontend-test frontend-build desktop

all: check build

build:
	@mkdir -p $(BIN)
	$(GO) build ./...

desktop:
	bash scripts/run_nativeview.sh

# check is the gate the AGENTS.md mandates. It must be green before continuing.
check: fmt-check vet lint check-size check-imports scan-secrets test-race frontend-test frontend-build vuln
	@echo "bento: all checks passed"

frontend-test:
	npm --prefix web test

frontend-build:
	npm --prefix web run build

fmt:
	$(FORMATTER) -w .

fmt-check:
	@out=$$($(FORMATTER) -l .); \
	if [ -n "$$out" ]; then echo "unformatted:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed; skipped (see .golangci.yml)"; \
	fi

check-size:
	LINE_CAP=$(LINE_CAP) LINE_TARGET=$(LINE_TARGET) bash scripts/check_size.sh

check-imports:
	bash scripts/check_imports.sh

scan-secrets:
	bash scripts/scan_secrets.sh

vuln:
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	else \
		echo "govulncheck not installed; skipped"; \
	fi

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

cover:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out || true

clean:
	rm -rf $(BIN) coverage.out coverage.*.out
