# Show help for all tasks
.PHONY: help
help:
ifeq ($(OS),Windows_NT)
	@echo "Available tasks:"
	@powershell -NoProfile -Command "$$re='^[a-zA-Z_-]+:.*?## '; Get-Content Makefile | Where-Object { $$_ -match $$re } | ForEach-Object { if ($$_ -match '^(?<name>[a-zA-Z_-]+):.*?## (?<desc>.*)') { $$name=$$Matches['name']; $$desc=$$Matches['desc']; $$pad=20; $$cyan=[char]27 + '[36m'; $$reset=[char]27 + '[0m'; $$fmt='  {0,-' + $$pad + '} {1}'; Write-Output ($$fmt -f ($$cyan + $$name + $$reset), $$desc) } }"
else
	@echo "Available tasks:"
	@grep -E '^[a-zA-Z_-]+:.*?## ' Makefile | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
endif

# Build tags
# Devcontainer ships with WebKitGTK 4.1 libraries, so default to that.
WEBKIT_TAG ?= webkit2_41
GO_DEV_TAGS ?= dev $(WEBKIT_TAG)
GO_PROD_TAGS ?= $(WEBKIT_TAG)

GOTESTSUM_VERSION ?= v1.13.0
GOLANGCI_LINT_VERSION ?= v2.10.1
ACT_VERSION ?= v0.2.94
WAILS_VERSION ?= v2.17.1
VITEST_COVERAGE_VERSION ?= 4.1.12

# CGO configuration for go-mupdf (PDF rendering)
CGO_ENABLED ?= 1

# Go backend tasks
.PHONY: build build-prod test test-verbose fmt lint

build: ## Build the Go backend
	@echo "Building Go backend..."
ifeq ($(OS),Windows_NT)
	@powershell -NoProfile -Command "$$env:CGO_ENABLED='$(CGO_ENABLED)'; go build -v -tags \"$(GO_DEV_TAGS)\" -o build/bin/Lyyyra ."
else
	CGO_ENABLED=$(CGO_ENABLED) go build -v -tags "$(GO_DEV_TAGS)" -o build/bin/Lyyyra .
endif

build-prod: ## Build production binary with optimizations
	@echo "Building production binary..."
ifeq ($(OS),Windows_NT)
	@powershell -NoProfile -Command "$$env:CGO_ENABLED='$(CGO_ENABLED)'; go build -v -tags \"$(GO_PROD_TAGS)\" -ldflags=\"-s -w\" -o build/bin/Lyyyra ."
else
	CGO_ENABLED=$(CGO_ENABLED) go build -v -tags "$(GO_PROD_TAGS)" -ldflags="-s -w" -o build/bin/Lyyyra .
endif

test: ## Run Go tests
	@echo "Running Go tests..."
ifeq ($(OS),Windows_NT)
	@powershell -NoProfile -Command "$$env:CGO_ENABLED='$(CGO_ENABLED)'; gotestsum --format testname -- -tags \"$(GO_PROD_TAGS)\" ./internal/..."
else
	@if command -v gotestsum >/dev/null 2>&1; then \
		CGO_ENABLED=$(CGO_ENABLED) gotestsum --format testname -- -tags "$(GO_PROD_TAGS)" ./internal/...; \
	else \
		echo "gotestsum not found; falling back to 'go test' (install with 'make install-tools')"; \
		CGO_ENABLED=$(CGO_ENABLED) go test -tags "$(GO_PROD_TAGS)" ./internal/...; \
	fi
endif

test-verbose: ## Run Go tests with full output
	@echo "Running Go tests (verbose)..."
ifeq ($(OS),Windows_NT)
	@powershell -NoProfile -Command "$$env:CGO_ENABLED='$(CGO_ENABLED)'; gotestsum --format standard-verbose -- -tags \"$(GO_PROD_TAGS)\" ./internal/..."
else
	@if command -v gotestsum >/dev/null 2>&1; then \
		CGO_ENABLED=$(CGO_ENABLED) gotestsum --format standard-verbose -- -tags "$(GO_PROD_TAGS)" ./internal/...; \
	else \
		echo "gotestsum not found; falling back to 'go test -v' (install with 'make install-tools')"; \
		CGO_ENABLED=$(CGO_ENABLED) go test -v -tags "$(GO_PROD_TAGS)" ./internal/...; \
	fi
endif
fmt: ## Format Go code
	go fmt ./...

lint: ## Lint Go code (requires golangci-lint)
	@echo "Linting Go code in ./internal/..."
	golangci-lint run ./internal/... -v --build-tags "$(GO_PROD_TAGS)"
	@echo "Linting TypeScript in frontend/src..."
	npm --prefix frontend run lint

# Node.js/Frontend tasks
.PHONY: frontend-install frontend-build frontend-dev frontend-test frontend-test-watch clean clean-data test-all test-coverage frontend-test-coverage test-all-coverage install-tools

frontend-install: ## Install frontend dependencies
	cd frontend && npm ci

frontend-build: ## Build frontend for production
	cd frontend && npm run build

frontend-dev: ## Start frontend development server
	cd frontend && npm run dev

frontend-test: ## Run frontend tests (non-watch)
	cd frontend && npm run test:run

frontend-test-watch: ## Run frontend tests in watch mode
	cd frontend && npm test


clean: ## Clean Go and frontend build artifacts
	go clean
	rm -rf frontend/dist build/bin build/tmp coverage.out coverage.html 2>/dev/null || powershell -Command "Remove-Item -Recurse -Force -ErrorAction Ignore 'frontend/dist','build/bin','build/tmp','coverage.out','coverage.html'" 2>/dev/null || true

clean-data: ## Delete local app data (database, songs, status, logs)
	@echo "Deleting app data in ~/Lyyyra..."
	rm -rf ~/Lyyyra 2>/dev/null || powershell -Command "Remove-Item -Recurse -Force -ErrorAction Ignore '$$HOME/Lyyyra'" 2>/dev/null || true
	@echo "App data deleted. Next run will start fresh."

test-all: test frontend-test ## Run all tests (Go + frontend)

test-coverage: ## Run Go tests with coverage
	@echo "Running Go tests with coverage..."
	CGO_ENABLED=$(CGO_ENABLED) go test -tags "$(GO_PROD_TAGS)" -coverprofile=coverage.out ./internal/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

frontend-test-coverage: ## Run frontend tests with coverage
	@echo "Running frontend tests with coverage..."
	cd frontend && npm run test:coverage -- --run

test-all-coverage: test-coverage frontend-test-coverage ## Run all tests with coverage

install-tools: ## Install Go test, lint tools, and act for CI testing
	@echo "Installing system dependencies..."
	sudo apt-get update && sudo apt-get install -y libmupdf-dev gcc
	@echo "Installing Go tools..."
	go install gotest.tools/gotestsum@$(GOTESTSUM_VERSION)
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	@echo "Installing frontend coverage tool..."
	cd frontend && npm install -D --save-exact @vitest/coverage-v8@$(VITEST_COVERAGE_VERSION)
	@echo "Installing act for local CI testing..."
	@curl -fsSL https://github.com/nektos/act/releases/download/$(ACT_VERSION)/act_Linux_x86_64.tar.gz | sudo tar -xz -C /usr/local/bin act
# Wails tasks
.PHONY: wails-dev wails-build wails-build-windows wails-build-windows-skip-frontend wails-install

wails-dev: ## Start Wails development server (with devtools enabled)
ifeq ($(OS),Windows_NT)
	wails dev -tags "$(GO_DEV_TAGS)"
else
	@if [ -z "$$DISPLAY" ] && command -v xvfb-run >/dev/null 2>&1; then \
		echo "[wails-dev] DISPLAY not set, starting via xvfb-run"; \
		xvfb-run -a wails dev -tags "$(GO_DEV_TAGS)" -devtools; \
	else \
		wails dev -tags "$(GO_DEV_TAGS)"; \
	fi
endif

wails-build: ## Build Wails application for production
	wails build -tags "$(GO_PROD_TAGS)"

wails-build-windows-skip-frontend: ## Build Windows app (skip frontend rebuild, devcontainer cross-compile)
ifeq ($(OS),Windows_NT)
	@powershell -NoProfile -Command "$$env:CGO_ENABLED='1'; $$env:CC='x86_64-w64-mingw32-gcc'; $$env:CXX='x86_64-w64-mingw32-g++'; wails build -platform windows/amd64 -tags \"$(GO_PROD_TAGS)\" -skipbindings -s"
else
	CGO_ENABLED=1 CGO_LDFLAGS="-lssp -lssp_nonshared" CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ wails build -platform windows/amd64 -tags "$(GO_PROD_TAGS)" -skipbindings -s
endif

wails-build-windows: frontend-build wails-build-windows-skip-frontend ## Build Wails for Windows (cross-compile in devcontainer)



wails-install: ## Install Wails CLI
	go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION)
	
# CI/CD testing
.PHONY: ci-test

ci-test: ## Test GitHub Actions workflow locally (requires act and sudo access)
	@if ! command -v act >/dev/null 2>&1; then \
		echo "Installing act locally..."; \
		curl -fsSL https://github.com/nektos/act/releases/download/$(ACT_VERSION)/act_Linux_x86_64.tar.gz | tar -xz -C /tmp act && sudo mv /tmp/act /usr/local/bin/act; \
	fi
	@echo "Running GitHub Actions workflow locally..."
	sudo -E $(shell command -v act) workflow_dispatch -j test --artifact-server-path /tmp/artifacts