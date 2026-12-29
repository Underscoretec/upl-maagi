.PHONY: help test test-unit test-integration test-integration-docker test-integration-ci test-integration-podman test-runtime-detection test-cleanup test-api test-api-coverage build clean lint format swagger swagger-fmt swagger-setup dev-quick dev-opt run-local build-fast deps dev-hot ocr-build ocr-up ocr-logs ocr-test ocr-mock-build ocr-mock-up api-docs api-lint api-bundle api-preview api-test-setup api-test api-smoke api-drift api-route-drift sqlc-gen sqlc-schema

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

# Test targets
test: test-unit ## Run all tests (unit only by default)

test-unit: ## Run ALL unit tests (-short), excluding packages that do not yet compile
	@# Runs every package under -short EXCEPT the ones listed in
	@# internal/architecture/testdata/unit_excluded_packages.txt (pre-existing rot
	@# that does not build, OR packages with pre-existing -short failures — often
	@# DB-dependent tests missing a testing.Short() guard; each is tracked for
	@# fix-or-delete). This replaced the
	@# former hand-maintained ~12-package allowlist, which silently skipped most of
	@# the ~300 packages with unit tests. The TestUnitExclusionListValid guard keeps
	@# the exclusion list honest; new breakage in a non-excluded package fails this
	@# target directly (build failure). Fix/delete a package → remove it from the list.
	@# `-vet=off`: `go test` runs the vet analyzers on every invocation (~17s of the
	@# unit lane here). We run vet separately — `make vet` (below) and golangci-lint
	@# via `make lint` (which includes govet) — so skipping it in the test lane is a
	@# free speedup with no loss of coverage.
	go test -vet=off -short $$(go list ./... 2>/dev/null | grep -vxFf internal/architecture/testdata/unit_excluded_packages.txt)

vet: ## Run `go vet` over the unit package set (kept out of `test-unit` for speed)
	go vet $$(go list ./... 2>/dev/null | grep -vxFf internal/architecture/testdata/unit_excluded_packages.txt)

test-all: ## Run all tests (including problematic modules)
	go test -short -v ./...

# Packages whose integration tests run under `make test-integration*`.
# Add new integration-test packages here so every test-integration* target picks
# them up — single source of truth. The TestIntegrationPackagesComplete guard
# (internal/architecture) fails CI if a package containing integration tests is
# missing from this list, so no suite can be silently excluded again.
# All are run with `-tags integration` (see the run commands below).
INTEGRATION_TEST_PACKAGES := \
	./internal/modules/maintenance/infrastructure/repositories \
	./internal/modules/property/infrastructure/repositories \
	./internal/modules/documents/infrastructure/repositories \
	./internal/modules/financial/infrastructure/repositories \
	./internal/modules/financial/infrastructure/jobs \
	./internal/modules/financial/integration_tests \
	./internal/modules/financial/presentation/handlers \
	./internal/modules/maintenance/integration_tests \
	./internal/modules/sales/integration_tests \
	./internal/modules/owner/integration_tests \
	./internal/modules/tenant/integration_tests \
	./internal/shared/integration_tests/role_parity \
	./internal/shared/integration_tests/sqlc_pilot \
	./internal/shared/integration_tests/authz_reconciliation \
	./internal/shared/integration_tests/financial_rls \
	./internal/shared/integration_tests/scheduling \
	./internal/shared/integration_tests/recurring_billing \
	./internal/shared/integration_tests/entitlement \
	./internal/shared/integration_tests/search \
	./internal/shared/integration_tests/notifications \
	./internal/shared/integration_tests/user \
	./internal/shared/integration_tests/owner \
	./internal/shared/integration_tests/payment_credentials \
	./internal/shared/integration_tests/tenant_activation \
	./internal/shared/integration_tests/maintenance \
	./internal/shared/integration_tests/sales \
	./internal/shared/integration_tests/sharedcfg \
	./internal/shared/integration_tests/rolecatalog \
	./internal/shared/integration_tests/ocr \
	./internal/shared/infrastructure/messaging/outbox \
	./internal/shared/infrastructure/ocr \
	./internal/modules/documents/infrastructure/rendering \
	./internal/shared/numbering \
	./internal/workflows/lease \
	./internal/infrastructure/database/migrations \
	./internal/infrastructure/seed \
	./internal/modules/auth/infrastructure/repositories \
	./internal/modules/audit/infrastructure/repositories \
	./internal/modules/import/infrastructure/repositories \
	./internal/modules/rental/infrastructure/repositories \
	./internal/modules/tax/infrastructure/repositories \
	./internal/modules/tasks/infrastructure/repositories \
	./internal/modules/messaging/infrastructure/repositories \
	./internal/modules/user \
	./internal/modules/property/presentation/handlers \
	./cmd/api/bootstrap/modules

# PKGS is the package set the integration lane actually runs. It defaults to the
# full INTEGRATION_TEST_PACKAGES list (so `make test-integration` locally is
# unchanged), but CI overrides it with a change-scoped subset computed by
# scripts/ci-integration-packages.sh — a PR that only touches one module runs
# just that module's integration suite instead of all of them.
PKGS ?= $(INTEGRATION_TEST_PACKAGES)

.PHONY: print-integration-packages
print-integration-packages: ## Print the full integration package list (one per line) — used by CI scoping
	@printf '%s\n' $(INTEGRATION_TEST_PACKAGES)

pre-push: ## Compile-check ALL test files (unit + integration lanes) WITHOUT running them — the local gate before `git push`
	@# WHY: `go build ./pkg/...` compiles NO test files, so a scoped build never
	@# catches a broken test caller (this bit us on PR #908 — an integration test
	@# still calling an old constructor signature). This gate COMPILES every test
	@# file so such breakage surfaces locally. It does NOT run tests (no DB needed):
	@#  - `-run '^$$'` selects zero tests; `-vet=off` skips analyzers (the repo has
	@#    pre-existing vet findings that are not compile errors — they'd be noise).
	@#  - the integration lane uses `go test -c` (compile the test binary, don't run
	@#    it) so TestMain never executes → no testcontainers/DB spin-up.
	@# Both lanes use the same curated package sets as test-unit / test-integration,
	@# so pre-existing-broken packages don't create false failures.
	@echo "==> pre-push: compile unit-lane test files (non-excluded packages)"
	@go test -vet=off -short -run '^$$' -count=1 $$(go list ./... 2>/dev/null | grep -vxFf internal/architecture/testdata/unit_excluded_packages.txt) >/dev/null
	@echo "==> pre-push: compile integration-lane test binaries (-tags integration, no run)"
	@for pkg in $(INTEGRATION_TEST_PACKAGES); do \
		go test -tags integration -c -o /dev/null "$$pkg" || { echo "integration compile FAILED: $$pkg"; exit 1; }; \
	done
	@echo "✓ pre-push checks passed — safe to push"

.PHONY: pre-push-frontend
pre-push-frontend: ## Run the maagi-ui unit tests as CI does; warns when local Node differs from .nvmrc
	@WANT=$$(cat .nvmrc); HAVE=$$(node -p 'process.versions.node.split(".")[0]'); \
	 if [ "$$WANT" != "$$HAVE" ]; then \
	   echo "pre-push: local Node $$HAVE differs from CI's Node $$WANT (.nvmrc) — results may differ from CI"; \
	 fi
	@cd frontend/maagi-ui && npx vitest run --reporter=dot || { echo "frontend unit tests FAILED — fix before pushing (or git push --no-verify in an emergency)"; exit 1; }
	@echo "✓ frontend unit tests passed"

install-hooks: ## Install repo git hooks (pre-push → `make pre-push`); run once per clone (also done by `make deps`)
	@git config core.hooksPath scripts/hooks
	@chmod +x scripts/hooks/* 2>/dev/null || true
	@echo "✓ git hooks installed (core.hooksPath=scripts/hooks) — 'git push' now runs 'make pre-push' (bypass: git push --no-verify)"

test-integration: ## Run integration tests (auto-detects Docker or Podman)
	@# Resolve DOCKER_HOST for testcontainers: an already-set DOCKER_HOST (CI) or
	@# native /var/run/docker.sock win; otherwise ensure the durable Podman
	@# socket (macOS — survives temp-reaping of gvproxy's socket). See
	@# scripts/podman-docker-socket.sh and docs/testing-with-podman.md.
	@set -e; \
	envf="$$(mktemp -t maagi-it-shared.XXXXXX)"; \
	trap 'c=$$(command -v podman || command -v docker); id=$$(sed -n "s/^MAAGI_IT_SHARED_CONTAINER_ID=//p" "$$envf" 2>/dev/null); if [ -n "$$c" ] && [ -n "$$id" ]; then $$c rm -f "$$id" >/dev/null 2>&1; fi; rm -f "$$envf"; true' EXIT; \
	if [ -n "$$DOCKER_HOST" ]; then \
		dh="$$DOCKER_HOST"; \
	elif [ -S /var/run/docker.sock ]; then \
		dh="unix:///var/run/docker.sock"; \
	elif command -v podman >/dev/null 2>&1 && podman machine list --format '{{.Running}}' 2>/dev/null | grep -qiE 'true|running'; then \
		dh="unix://$$(bash ./scripts/podman-docker-socket.sh)"; \
	else \
		echo "test-integration: no container runtime found — set DOCKER_HOST, start Docker, or run 'podman machine start'" >&2; exit 1; \
	fi; \
	echo "test-integration: DOCKER_HOST=$$dh"; \
	echo "test-integration: building shared migrated template (Move 1)…"; \
	DOCKER_HOST="$$dh" TESTCONTAINERS_RYUK_DISABLED=true go run ./cmd/ittemplate -out "$$envf"; \
	set -a; . "$$envf"; set +a; \
	echo "test-integration: shared container $$MAAGI_IT_SHARED_HOST:$$MAAGI_IT_SHARED_PORT — running $$(printf '%s ' $(PKGS) | wc -w | tr -d ' ') package(s) against it"; \
	DOCKER_HOST="$$dh" TESTCONTAINERS_RYUK_DISABLED=true \
		go test -v -tags integration -timeout 15m $(PKGS)

test-integration-docker: ## Run integration tests with Docker (CI-compatible)
	@echo "Running integration tests with Docker (CI-compatible)..."
	@set -e; \
	envf="$$(mktemp -t maagi-it-shared.XXXXXX)"; \
	trap 'id=$$(sed -n "s/^MAAGI_IT_SHARED_CONTAINER_ID=//p" "$$envf" 2>/dev/null); [ -n "$$id" ] && docker rm -f "$$id" >/dev/null 2>&1; rm -f "$$envf"; true' EXIT; \
	export DOCKER_HOST=unix:///var/run/docker.sock TESTCONTAINERS_RYUK_DISABLED=true; \
	echo "test-integration-docker: building shared migrated template (Move 1)…"; \
	go run ./cmd/ittemplate -out "$$envf"; \
	set -a; . "$$envf"; set +a; \
	go test -v -tags integration -timeout 15m $(PKGS)

test-integration-ci: ## Run integration tests with auto-detection (Podman first, then Docker)
	@echo "Auto-detecting container runtime for integration tests..."
	@if command -v podman >/dev/null 2>&1; then \
		echo "Using Podman for integration tests..."; \
		PODMAN_SOCKET=""; \
		for socket_path in \
			"/var/folders/r9/z0fvp1nx3wz0sjwx1mmtt4gr0000gn/T/podman/podman-machine-default-api.sock" \
			"/tmp/podman/podman-machine-default-api.sock" \
			"/run/user/$$(id -u)/podman/podman.sock" \
			"/run/podman/podman.sock" \
			$$(find /tmp /var/folders -name "podman-machine-*-api.sock" 2>/dev/null) \
			$$(find /run/user -name "podman.sock" 2>/dev/null); \
		do \
			if [ -S "$$socket_path" ]; then \
				PODMAN_SOCKET="$$socket_path"; \
				break; \
			fi; \
		done; \
		if [ -n "$$PODMAN_SOCKET" ]; then \
			echo "Found Podman socket at: $$PODMAN_SOCKET"; \
			DOCKER_HOST="unix://$$PODMAN_SOCKET" \
			TESTCONTAINERS_RYUK_DISABLED=true \
			go test -v -tags integration -timeout 15m $(PKGS); \
		else \
			echo "Podman found but no socket detected, checking if Podman is running..."; \
			if podman version >/dev/null 2>&1; then \
				echo "Podman is accessible, using default configuration..."; \
				TESTCONTAINERS_RYUK_DISABLED=true \
				go test -v -tags integration -timeout 15m $(PKGS); \
			else \
				echo "Podman not accessible, trying to start Podman machine..."; \
				podman machine start 2>/dev/null || true; \
				sleep 3; \
				if podman version >/dev/null 2>&1; then \
					echo "Podman machine started successfully..."; \
					TESTCONTAINERS_RYUK_DISABLED=true \
					go test -v -tags integration -timeout 15m $(PKGS); \
				else \
					echo "Failed to start Podman, falling back to Docker..."; \
					if command -v docker >/dev/null 2>&1; then \
						echo "Using Docker for integration tests..."; \
						DOCKER_HOST=unix:///var/run/docker.sock \
						TESTCONTAINERS_RYUK_DISABLED=true \
						go test -v -tags integration -timeout 15m $(PKGS); \
					else \
						echo "Error: Neither Podman nor Docker is accessible."; \
						exit 1; \
					fi; \
				fi; \
			fi; \
		fi \
	elif command -v docker >/dev/null 2>&1; then \
		echo "Using Docker for integration tests..."; \
		if docker version >/dev/null 2>&1; then \
			DOCKER_HOST=unix:///var/run/docker.sock \
			TESTCONTAINERS_RYUK_DISABLED=true \
			go test -v -tags integration -timeout 15m $(PKGS); \
		else \
			echo "Docker found but not accessible. Please start Docker daemon."; \
			exit 1; \
		fi \
	else \
		echo "Error: Neither Podman nor Docker found. Please install one of them."; \
		echo "For Podman: https://podman.io/getting-started/installation"; \
		echo "For Docker: https://docs.docker.com/get-docker/"; \
		exit 1; \
	fi

test-runtime-detection: ## Test container runtime detection logic
	@./scripts/test-container-detection.sh

test-cleanup: ## Clean up orphaned test containers (testcontainers-labeled ONLY)
	@# Scope STRICTLY by the org.testcontainers label testcontainers-go stamps on
	@# every container it creates. NEVER filter by image (ancestor=postgres:...) —
	@# that also matches the dev DB (maagi-postgres-dev) and any other stack's
	@# postgres on the same Podman machine. The old ancestor+compose-label-exclusion
	@# form force-removed the dev DB (its label is maagi-customizations-framework,
	@# not maggi, so the exclusion never matched). See CleanupAllTestContainers.
	@echo "Cleaning up orphaned test containers (org.testcontainers=true only)..."
	@c=$$(command -v podman || command -v docker); \
	if [ -n "$$c" ]; then \
		ids=$$($$c ps -aq --filter "label=org.testcontainers=true"); \
		if [ -n "$$ids" ]; then $$c rm -f $$ids; else echo "  none found"; fi; \
	else \
		echo "Neither Docker nor Podman found"; \
	fi
	@echo "Test container cleanup completed"

test-integration-podman: ## Run integration tests with Podman (experimental)
	@echo "Running integration tests with Podman..."
	@echo "Note: This is experimental. See docs/testing-with-podman.md for details."
	@./scripts/test-integration-podman.sh


test-podman-only: ## Run Podman-specific integration tests
	@echo "Running Podman-specific integration tests..."
	@DOCKER_HOST="unix://$(HOME)/.podman/podman.sock" \
	 TESTCONTAINERS_RYUK_DISABLED=true \
	 TESTCONTAINERS_CHECKS_DISABLE=true \
	 go test -v -run "TestPodman" -timeout 10m ./internal/modules/property/infrastructure/repositories

test-api: ## Run comprehensive API endpoint tests
	@echo "Running comprehensive API endpoint tests..."
	@echo "Starting API server in background..."
	@DB_HOST=localhost DB_PORT=5432 DB_USER=maagi_user DB_PASSWORD=maagi_password DB_NAME=maagi_db \
	 REDIS_HOST=localhost REDIS_PORT=6379 NATS_URL=nats://localhost:4222 \
	 go run ./cmd/api/main.go &
	@sleep 5
	@echo "Running API tests..."
	@go run ./test/run_api_tests.go http://localhost:8080
	@echo "Stopping API server..."
	@pkill -f "go run ./cmd/api/main.go" || true

test-api-with-auth: ## Run API tests with authentication token
	@echo "Running API tests with authentication..."
	@echo "Starting API server in background..."
	@DB_HOST=localhost DB_PORT=5432 DB_USER=maagi_user DB_PASSWORD=maagi_password DB_NAME=maagi_db \
	 REDIS_HOST=localhost REDIS_PORT=6379 NATS_URL=nats://localhost:4222 \
	 go run ./cmd/api/main.go &
	@sleep 5
	@echo "Running authenticated API tests..."
	@API_TEST_TOKEN="test-token-123" go run ./test/run_api_tests.go http://localhost:8080
	@echo "Stopping API server..."
	@pkill -f "go run ./cmd/api/main.go" || true

test-api-with-auth-podman: ## Run API tests with authentication token
	@echo "Running API tests with authentication with Podman running..."
	@sleep 5
	@echo "Running authenticated API tests..."
	@API_TEST_TOKEN="test-token-123" go run ./test/run_api_tests.go http://localhost:8080

test-api-pagination: ## Run pagination E2E tests (requires running API server)
	@echo "Running pagination E2E tests against localhost:8080..."
	@go test -v -timeout 5m -count=1 ./internal/testing/e2e/api/ -run TestPagination

test-api-e2e: ## Run all E2E API tests (requires running API server)
	@echo "Running all E2E API tests against localhost:8080..."
	@go test -v -timeout 5m -count=1 ./internal/testing/e2e/api/

test-api-coverage: ## Run API coverage tests (integration test suite)
	@echo "Running API coverage integration tests..."
	@go test -v -timeout 10m ./test/integration/...

# Build targets
build: ## Build the application
	go build -o bin/maagi ./cmd/api

build-optimized: ## Build with Go 1.25 performance optimizations
	@echo "🚀 Building with Go 1.25 optimizations..."
	@mkdir -p bin
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build \
		-a \
		-installsuffix cgo \
		-ldflags='-w -s -extldflags "-static" -X main.version=1.0.0 -X main.buildTime='$$(date -u +%Y-%m-%dT%H:%M:%SZ) \
		-gcflags='-m=2 -l=4' \
		-asmflags='-trimpath=$$(pwd)' \
		-trimpath \
		-buildmode=exe \
		-buildvcs=false \
		-o bin/maagi \
		./cmd/api
	@echo "✅ Optimized binary built: bin/maagi"
	@ls -lh bin/maagi

build-debug: ## Build with debug information for development
	@echo "🔍 Building debug version..."
	@mkdir -p bin
	@go build \
		-gcflags="-N -l" \
		-ldflags="-X main.version=debug -X main.buildTime=$$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
		-o bin/maagi-debug \
		./cmd/api
	@echo "✅ Debug binary built: bin/maagi-debug"

build-docker: ## Build the API image (same Dockerfile as CI)
	docker build -f docker/backend/Dockerfile -t maagi:latest .

build-podman: ## Build the API image with Podman (same Dockerfile as CI)
	podman build -f docker/backend/Dockerfile -t maagi:latest .

# Development targets
lint: ## Run linter
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with: brew install golangci-lint"; \
	fi

format: ## Format code
	go fmt ./...
	go mod tidy

# Cleanup targets
clean: ## Clean build artifacts
	rm -rf bin/
	go clean -cache
	go clean -testcache

# Swagger Documentation
swagger-setup: ## Initial setup for Swagger documentation
	@echo "Setting up Swagger..."
	@./scripts/setup-swagger.sh

swagger: ## Generate/update Swagger documentation
	@echo "Generating Swagger documentation..."
	@$(shell go env GOPATH)/bin/swag init -g cmd/api/main.go --output docs/swagger --parseDependency --parseInternal
	@echo "Swagger docs generated in docs/swagger/"

swagger-fmt: ## Format Swagger annotations in code
	@echo "Formatting Swagger annotations..."
	@$(shell go env GOPATH)/bin/swag fmt

api-docs: ## Generate Redoc HTML documentation from OpenAPI spec
	@echo "Building API documentation..."
	@npx @redocly/cli build-docs docs/api/openapi.yaml -o docs/api/dist/index.html
	@echo "API docs generated at docs/api/dist/index.html"
	@echo "Open with: open docs/api/dist/index.html"

api-lint: ## Lint the OpenAPI spec for errors
	@npx @redocly/cli lint docs/api/openapi.yaml

api-bundle: ## Bundle modular OpenAPI spec into a single file
	@npx @redocly/cli bundle docs/api/openapi.yaml -o docs/api/dist/openapi-bundled.yaml
	@echo "Bundled spec at docs/api/dist/openapi-bundled.yaml"

api-embed: ## Bundle docs/api/openapi.yaml into internal/apidocs (embedded + served at /api-docs in non-production)
	@npx @redocly/cli bundle docs/api/openapi.yaml -o internal/apidocs/openapi.yaml
	@echo "Embedded spec updated at internal/apidocs/openapi.yaml (commit it)"

api-preview: ## Preview API docs with live reload (dev server)
	@echo "Starting Redoc preview server..."
	@npx @redocly/cli preview docs/api/openapi.yaml

# ---- Bruno API tests (git-versioned .bru collection under ./bruno) -----------
BRUNO_DIR           ?= bruno
BRUNO_ENV           ?= default
BRUNO_BASE_URL      ?= http://localhost:8080/api/v1
BRUNO_CLI_VERSION   ?= ^4
# Real-tenant user per repo convention (NOT sysadmin@maagi.com). Override in CI.
MAAGI_TEST_EMAIL    ?= admin@maagi-demo.com
MAAGI_TEST_PASSWORD ?= password123

api-test-setup: ## Install the Bruno CLI (@usebruno/cli, v4+)
	@npm ls @usebruno/cli >/dev/null 2>&1 || npm install --no-save @usebruno/cli@$(BRUNO_CLI_VERSION)
	@echo "Bruno CLI ready: $$(npx bru --version)"

define _bruno_wait_for_api
	@echo "Waiting for API at $(BRUNO_BASE_URL) ..."
	@for i in $$(seq 1 30); do \
	  curl -sS -o /dev/null "$(BRUNO_BASE_URL)/auth/available-tenants" 2>/dev/null && break; \
	  if [ $$i -eq 30 ]; then \
	    echo "API not reachable at $(BRUNO_BASE_URL) — start it with 'make run-local'"; exit 1; \
	  fi; sleep 1; \
	done
endef

api-test: api-test-setup ## Run the full Bruno API suite (auto-login, bearer injected) — local/staging only
	$(_bruno_wait_for_api)
	@echo "Running Bruno suite ($(BRUNO_ENV)) against $(BRUNO_BASE_URL) ..."
	@cd $(BRUNO_DIR) && MAAGI_TEST_EMAIL="$(MAAGI_TEST_EMAIL)" MAAGI_TEST_PASSWORD="$(MAAGI_TEST_PASSWORD)" \
	 BRUNO_BASE_URL="$(BRUNO_BASE_URL)" \
	 npx bru run . -r --env $(BRUNO_ENV) --reporter-json /tmp/bruno-report.json

api-smoke: api-test-setup ## Run the READ-ONLY subset — safe against any target incl. staging/prod
	$(_bruno_wait_for_api)
	@echo "Running Bruno READ-ONLY smoke against $(BRUNO_BASE_URL) ..."
	@cd $(BRUNO_DIR) && MAAGI_TEST_EMAIL="$(MAAGI_TEST_EMAIL)" MAAGI_TEST_PASSWORD="$(MAAGI_TEST_PASSWORD)" \
	 BRUNO_BASE_URL="$(BRUNO_BASE_URL)" \
	 npx bru run . -r --env $(BRUNO_ENV) --tags read

api-drift: ## Report OpenAPI operations that have no covering Bruno request (report-only)
	@npx @redocly/cli bundle docs/api/openapi.yaml -o docs/api/dist/openapi-bundled.json >/dev/null
	@node scripts/bruno-drift-check.js docs/api/dist/openapi-bundled.json $(BRUNO_DIR)

API_LOG ?= /tmp/app.log
api-route-drift: ## Report spec operations vs the routes the running dev API registered at its last start (report-only)
	@test -f $(API_LOG) || { echo "api-route-drift: $(API_LOG) not found — start the dev API (air) first, or pass API_LOG=<log>"; exit 1; }
	@L=$$(grep -n "GIN-debug\] GET    /api/v1/reporting/health" $(API_LOG) | tail -1 | cut -d: -f1); \
	 test -n "$$L" || { echo "api-route-drift: no gin route table in $(API_LOG) (GIN_MODE must be debug)"; exit 1; }; \
	 tail -n +$$L $(API_LOG) | grep -E "^\[GIN-debug\] (GET|POST|PUT|PATCH|DELETE) " | awk '{print $$2, $$3}' | sort -u > /tmp/maagi-routes.txt; \
	 node scripts/api/spec-route-drift.cjs . /tmp/maagi-routes.txt -v

run-with-swagger: swagger ## Run API server with Swagger UI enabled
	@echo "Starting API with Swagger UI..."
	@echo "📚 Swagger UI will be available at: http://localhost:8080/swagger/index.html"
	@DB_HOST=localhost DB_PORT=5432 DB_USER=maagi_user DB_PASSWORD=maagi_password DB_NAME=maagi_db \
	 REDIS_HOST=localhost REDIS_PORT=6379 NATS_URL=nats://localhost:4222 \
	 go run ./cmd/api/main.go

# Database targets
db-start-podman: ## Start PostgreSQL with Podman
	@./scripts/start-postgres.sh

db-stop-podman: ## Stop PostgreSQL Podman container
	@podman stop postgres-maagi || true
	@podman rm postgres-maagi || true

# gRPC and Protobuf targets with Buf
buf-setup: ## Install Go protobuf plugins for buf
	@echo "Installing Go protobuf plugins..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Buf setup complete!"

proto-gen: ## Generate Go code from protobuf definitions using buf
	@echo "Generating protobuf code with buf..."
	@mkdir -p internal/grpc/generated
	@export PATH="$(shell go env GOPATH)/bin:$$PATH" && $(shell go env GOPATH)/bin/buf generate
	@echo "✅ Protobuf code generated"

sqlc-schema: ## Regenerate the sqlc schema input from the Goose migrations (real Postgres → pg_dump)
	@bash scripts/gen-sqlc-schema.sh

sqlc-gen: ## Generate Go code from SQL (sqlc — Track C). Run `make sqlc-schema` first if migrations changed.
	@echo "Generating sqlc code..."
	@export PATH="$(shell go env GOPATH)/bin:$$PATH" && \
		(command -v sqlc >/dev/null 2>&1 || go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest) && \
		sqlc generate
	@echo "✅ sqlc code generated"

proto-lint: ## Lint protobuf files
	@echo "Linting protobuf files..."
	@buf lint
	@echo "✅ Protobuf files linted"

proto-format: ## Format protobuf files
	@echo "Formatting protobuf files..."
	@buf format -w
	@echo "✅ Protobuf files formatted"

proto-clean: ## Clean generated protobuf code
	@echo "Cleaning generated protobuf code..."
	@rm -rf internal/grpc/generated
	@echo "✅ Generated code cleaned"

# Development setup
setup-dev: ## Setup development environment
	@echo "Setting up development environment..."
	@if ! command -v podman >/dev/null 2>&1; then \
		echo "Installing Podman..."; \
		brew install podman; \
	fi
	@if ! podman machine list | grep -q "Currently running"; then \
		echo "Starting Podman machine..."; \
		podman machine start; \
	fi
	@echo "Development environment ready!"

# Help with Podman setup
help-podman: ## Show help for Podman setup
	@echo "Podman Integration Setup:"
	@echo ""
	@echo "1. Install Podman:"
	@echo "   brew install podman"
	@echo ""
	@echo "2. Initialize Podman machine:"
	@echo "   podman machine init"
	@echo "   podman machine start"
	@echo ""
	@echo "3. Run integration tests:"
	@echo "   make test-integration-podman"
	@echo ""
	@echo "4. Run only Podman-specific tests:"
	@echo "   make test-podman-only"

help-env: ## Show help for environment configuration
	@echo "Environment Configuration:"
	@echo ""
	@echo "📁 Environment Files:"
	@echo "   .env        - Production/Docker environment (container hostnames)"
	@echo "   .env.local  - Local development environment (localhost hostnames)"
	@echo ""
	@echo "🚀 Local Development:"
	@echo "   make run-local  - Uses .env.local for localhost connections"
	@echo "   ./scripts/run-local-api.sh  - Direct script execution"
	@echo ""
	@echo "🔧 Configuration:"
	@echo "   - Edit .env.local to customize local development settings"
	@echo "   - Script automatically loads all variables from .env.local"
	@echo "   - No need to manually set environment variables"

# === DEVELOPMENT OPTIMIZATIONS ===

dev-quick: ## Quick development setup (infrastructure only)
	@echo "🚀 Starting quick development environment..."
	@./scripts/dev-quick.sh

dev-opt: ## Start optimized development environment
	@echo "🚀 Starting optimized development environment..."
	@podman-compose -f docker-compose.dev.yml up -d
	@echo "Infrastructure ready. Run 'make run-local' to start the API"

# === LOCAL DEVELOPMENT WITH PODMAN INTEGRATION ===

run-local: dev-services ## Run API locally with Podman services (uses .env.local configuration)
	@echo "🏃 Running MAAGI API with configuration from .env.local..."
	@echo "📊 Metrics available at: http://localhost:8080/metrics"
	@echo "📈 Grafana dashboard: http://localhost:3001 (admin/admin123)"
	@echo "🔍 Prometheus: http://localhost:9091"
	@echo ""
	@./scripts/run-local-api.sh

run-local-webhooks: dev-services ## Run API locally and listen for Stripe webhooks (signature verified)
	@echo "🏃 Running API + Stripe webhooks (local)"
	@echo "   - Webhooks forwarded to /api/v1/payments/webhooks/stripe"
	@echo "   - Signature verified using STRIPE_SIGNING_SECRET"
	@./scripts/run-local-with-stripe-webhooks.sh

restart-local: stop-local run-local ## Restart API and services

stop-local: ## Stop local API and keep services running
	@echo "🛑 Stopping local API..."
	@pkill -f "go run ./cmd/api" || true
	@pkill -f "run-local-api.sh" || true
	@echo "✅ API stopped (services still running)"

dev-services: ## Start/ensure Podman development services are running
	@echo "🔧 Starting development services..."
	@# Source .env.local (gitignored, per-machine overrides like HOST_GATEWAY_IP)
	@# so compose variable substitutions in docker-compose.dev.yml resolve. .env
	@# is read by podman-compose automatically; .env.local is not. Joining with
	@# `\` keeps everything in one shell so sourced vars persist across blocks.
	@# Garage's RPC secret is per machine, not committed: generate it once.
	@if [ -f .env.local ] && ! grep -q '^GARAGE_RPC_SECRET=' .env.local; then \
		echo "GARAGE_RPC_SECRET=$$(openssl rand -hex 32)" >> .env.local; \
		echo "🔑 Generated GARAGE_RPC_SECRET in .env.local"; \
	fi
	@if [ -f .env.local ]; then set -a; . ./.env.local; set +a; fi; \
	if ! podman ps | grep -q maagi-postgres-dev; then \
		echo "🐘 Starting PostgreSQL..."; \
		podman-compose -f docker-compose.dev.yml up -d postgres; \
		sleep 3; \
	fi; \
	if ! podman ps | grep -q maagi-nats-dev; then \
		echo "📨 Starting NATS..."; \
		podman-compose -f docker-compose.dev.yml up -d nats; \
		sleep 2; \
	fi; \
	if ! podman ps | grep -q maagi-redis-dev; then \
		echo "🔑 Starting Redis..."; \
		podman-compose -f docker-compose.dev.yml up -d redis; \
		sleep 2; \
	fi; \
	if ! podman ps | grep -q maagi-mailhog-dev; then \
		echo "📧 Starting MailHog..."; \
		podman-compose -f docker-compose.dev.yml up -d mailhog; \
		sleep 2; \
	fi; \
	if ! podman ps | grep -q maagi-garage-dev; then \
		echo "📦 Starting Garage..."; \
		podman-compose -f docker-compose.dev.yml up -d garage; \
		sleep 2; \
	fi; \
	if ! podman ps | grep -q maagi-observability-dev; then \
		echo "📈 Starting LGTM..."; \
		podman-compose -f docker-compose.dev.yml up -d observability; \
		sleep 2; \
	fi; \
	if ! podman ps | grep -q maagi-otel-collector-dev; then \
		echo "📡 Starting OTEL Collector..."; \
		podman-compose -f docker-compose.dev.yml up -d otel-collector; \
		sleep 2; \
	fi; \
	if ! podman ps | grep -q maagi-vault-dev; then \
		echo "🔐 Starting Vault + unseal sidecar..."; \
		podman-compose -f docker-compose.dev.yml up -d vault vault-unseal; \
		sleep 3; \
	fi; \
	if ! podman ps | grep -q maagi-temporal-dev; then \
		echo "⏰ Starting Temporal (schema bootstrap + server + UI)..."; \
		podman-compose -f docker-compose.dev.yml up -d temporal-schema; \
		sleep 2; \
		podman-compose -f docker-compose.dev.yml up -d temporal; \
		sleep 3; \
		podman-compose -f docker-compose.dev.yml up -d temporal-ui; \
		sleep 2; \
	fi
	@$(MAKE) --no-print-directory vault-bootstrap
	@$(MAKE) --no-print-directory temporal-bootstrap
	@echo "✅ Development services ready!"

# Temporal's schema is created by the temporal-schema container, but the
# namespace the API uses is not: on a fresh volume the API fails at startup with
# "Namespace default is not found". Same steps as scripts/ops/temporal-prod.sh
# bootstrap; idempotent (an existing namespace / attribute is fine).
TEMPORAL_DEV_NAMESPACE ?= default
TEMPORAL_ADMIN_IMAGE   ?= docker.io/temporalio/admin-tools:1.31.0
temporal-bootstrap: ## Register the dev Temporal namespace + TenantId search attribute (idempotent; run by dev-services)
	@for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do \
		if podman run --rm --network maagi-network-dev $(TEMPORAL_ADMIN_IMAGE) \
			temporal operator cluster health --address maagi-temporal-dev:7233 >/dev/null 2>&1; then break; fi; \
		sleep 2; \
	done
	@if podman run --rm --network maagi-network-dev $(TEMPORAL_ADMIN_IMAGE) \
		temporal operator namespace describe -n $(TEMPORAL_DEV_NAMESPACE) --address maagi-temporal-dev:7233 >/dev/null 2>&1; then \
		echo "⏰ Temporal namespace '$(TEMPORAL_DEV_NAMESPACE)' ready"; \
	else \
		echo "⏰ Registering Temporal namespace '$(TEMPORAL_DEV_NAMESPACE)'..."; \
		podman run --rm --network maagi-network-dev $(TEMPORAL_ADMIN_IMAGE) \
			temporal operator namespace create -n $(TEMPORAL_DEV_NAMESPACE) --address maagi-temporal-dev:7233 --retention 72h; \
	fi
	@# A just-created namespace takes a few seconds to accept search attributes.
	@for i in 1 2 3 4 5 6 7 8 9 10; do \
		if podman run --rm --network maagi-network-dev $(TEMPORAL_ADMIN_IMAGE) \
			temporal operator search-attribute list --namespace $(TEMPORAL_DEV_NAMESPACE) --address maagi-temporal-dev:7233 2>/dev/null | grep -q TenantId; then \
			echo "⏰ Temporal search attribute TenantId ready"; exit 0; fi; \
		podman run --rm --network maagi-network-dev $(TEMPORAL_ADMIN_IMAGE) \
			temporal operator search-attribute create --name TenantId --type Keyword \
			--namespace $(TEMPORAL_DEV_NAMESPACE) --address maagi-temporal-dev:7233 >/dev/null 2>&1 || sleep 3; \
	done; \
	echo "❌ Could not register the TenantId search attribute on Temporal namespace '$(TEMPORAL_DEV_NAMESPACE)'"; exit 1

stop-services: ## Stop all Podman development services
	@echo "🛑 Stopping development services..."
	@podman-compose -f docker-compose.dev.yml down
	@echo "✅ All services stopped"

# === DEV/PROD ROLE PARITY BOOTSTRAP ===
# Phase 3 of dev/prod role parity: engage Phase 2's migration-credential
# plumbing in dev by giving migration_role a real password and printing
# the env vars the operator should add to .env.local. Idempotent — safe
# to re-run; just overwrites the role's password.
#
# Default password: maagi_migration_dev (so the dev experience matches
# the rest of the maagi_*_dev pattern). Override with DEV_MIGRATION_PASSWORD
# in the environment if you need something different (e.g. for CI parity).
#
# After running, append the printed lines to .env.local and bounce the API.

DEV_MIGRATION_USER     ?= migration_role
DEV_MIGRATION_PASSWORD ?= maagi_migration_dev

dev-bootstrap-db: ## Fresh dev DB only: create the roles, grants and extensions the migrations expect
	@bash scripts/dev-bootstrap-db.sh

dev-bootstrap-roles: ## Set dev passwords on migration_role; print env vars for .env.local
	@echo "🔧 Bootstrapping migration_role for dev/prod parity..."
	@if ! podman ps --format '{{.Names}}' | grep -q '^maagi-postgres-dev$$'; then \
	  echo "❌ maagi-postgres-dev is not running. Run 'make dev-services' first."; \
	  exit 1; \
	fi
	@if ! podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -tAc \
	  "SELECT 1 FROM pg_roles WHERE rolname='$(DEV_MIGRATION_USER)'" | grep -q '^1$$'; then \
	  echo "❌ Role $(DEV_MIGRATION_USER) does not exist. Phase 1 migration must be applied first."; \
	  exit 1; \
	fi
	@podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
	  "ALTER ROLE $(DEV_MIGRATION_USER) PASSWORD '$(DEV_MIGRATION_PASSWORD)';" >/dev/null
	@echo "✅ migration_role password set"
	@# CREATE on the database lets migration_role create NEW (self-owned) schemas,
	@# e.g. the `jobs` schema in 20260907022422. Without it, any schema-creating
	@# migration fails with "permission denied for database" once dev runs Goose
	@# as migration_role. Mirrors the parity grant applied to staging/prod in
	@# docs/implementation/security/dev-prod-role-parity/PHASE5-RUNBOOK.md.
	@podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
	  "GRANT CREATE ON DATABASE maagi_db TO $(DEV_MIGRATION_USER);" >/dev/null
	@echo "✅ migration_role granted CREATE on database (new-schema migrations)"
	@# Align dev attributes to the canonical Phase 1 definition (LOGIN NOINHERIT
	@# BYPASSRLS). Dev's role was created by the older 20260312000006 migration
	@# with CREATEDB/CREATEROLE; prod (per 20260614231327) has neither. migration_role
	@# creates SCHEMAS (via the DB-level CREATE grant above), never databases or roles.
	@podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
	  "ALTER ROLE $(DEV_MIGRATION_USER) NOCREATEDB NOCREATEROLE;" >/dev/null
	@echo "✅ migration_role attributes aligned to prod (NOCREATEDB NOCREATEROLE)"
	@echo ""
	@echo "📋 Add these to your .env.local (or copy from .env.example):"
	@echo ""
	@echo "      DB_MIGRATION_USER=$(DEV_MIGRATION_USER)"
	@echo "      DB_MIGRATION_PASSWORD=$(DEV_MIGRATION_PASSWORD)"
	@echo ""
	@echo "🔄 Then restart the API (kill + 'make run-local') so Goose connects"
	@echo "   as migration_role. Look for the startup line:"
	@echo "       ✅ Connected to PostgreSQL (migration runner)"
	@echo "   and verify migrations still apply cleanly."

# === VAULT SECRETS MANAGEMENT ===
# Dev Vault runs in sealed mode with file storage (mirrors production).
# State lives in podman volume `maagi_vault_data_dev` + ./tmp/vault-dev/.
# To fully reset: `make stop-services && podman volume rm maagi_vault_data_dev && rm -rf tmp/vault-dev`

VAULT_DEV_CONTAINER       := maagi-vault-dev
VAULT_DEV_UNSEAL_CONTAINER:= maagi-vault-unseal-dev
VAULT_DEV_KEYS_DIR        := $(CURDIR)/tmp/vault-dev
VAULT_DEV_KEYS_FILE       := $(VAULT_DEV_KEYS_DIR)/unseal-keys
VAULT_DEV_ROOT_TOKEN_FILE := $(VAULT_DEV_KEYS_DIR)/root-token
VAULT_DEV_ENV := \
  VAULT_ADDR=http://localhost:8200 \
  VAULT_CONTAINER=$(VAULT_DEV_CONTAINER) \
  UNSEAL_KEYS_FILE=$(VAULT_DEV_KEYS_FILE) \
  ROOT_TOKEN_FILE=$(VAULT_DEV_ROOT_TOKEN_FILE) \
  CONTAINER_RUNTIME=podman

vault-start: ## Start Vault + unseal sidecar (does not initialize)
	@echo "🔐 Starting Vault + unseal sidecar..."
	@mkdir -p $(VAULT_DEV_KEYS_DIR)
	@podman-compose -f docker-compose.dev.yml up -d vault vault-unseal
	@echo "⏳ Waiting for Vault to respond..."
	@for i in $$(seq 1 30); do \
	  curl -sf "http://localhost:8200/v1/sys/health?sealedcode=200&uninitcode=200" >/dev/null 2>&1 && break; \
	  sleep 1; \
	done
	@echo "✅ Vault started at http://localhost:8200"

# Internal: detect uninit Vault on first boot and auto-initialize.
# Idempotent — does nothing if Vault is already initialized.
# NOTE: every step chained with && so a failed init kills the recipe loudly
# instead of printing a fake success banner.
vault-bootstrap:
	@set -e; \
	INITIALIZED=$$(curl -s "http://localhost:8200/v1/sys/health?sealedcode=200&uninitcode=200" 2>/dev/null | grep -o '"initialized":[a-z]*' | cut -d: -f2); \
	if [ "$$INITIALIZED" = "false" ]; then \
	  echo "🔧 Vault is uninitialized — running first-boot init..." && \
	  mkdir -p $(VAULT_DEV_KEYS_DIR) && \
	  $(VAULT_DEV_ENV) ./scripts/vault-init.sh init && \
	  echo "🔑 Unseal keys: $(VAULT_DEV_KEYS_FILE)" && \
	  echo "🔑 Root token:  $(VAULT_DEV_ROOT_TOKEN_FILE)" && \
	  echo "ℹ️  Source dev creds into .env.local:" && \
	  echo "      USE_VAULT_ENCRYPTION=true" && \
	  echo "      VAULT_ADDR=http://localhost:8200" && \
	  echo "      VAULT_TOKEN=\$$(cat $(VAULT_DEV_ROOT_TOKEN_FILE))"; \
	else \
	  echo "🔐 Vault already initialized — sidecar will unseal within ~30s if needed"; \
	fi

vault-init: vault-start vault-bootstrap ## Initialize Vault (first time) or no-op if already initialized
	@echo "✅ Vault ready"

vault-reset: ## Nuke dev Vault state (containers + pods + volume + keys file) — next vault-start re-inits
	@echo "💣 Resetting dev Vault state..."
	@# Find pods containing vault containers and remove them (pulls down the
	@# whole pod incl. sidecar + infra container). podman-compose names pods
	@# after the project, not the service, so a name-prefix filter on pods
	@# misses them — discover via container membership instead.
	@VAULT_PODS=$$(podman ps -a --filter name=maagi-vault --format '{{.PodName}}' 2>/dev/null | sort -u | grep -v '^$$'); \
	if [ -n "$$VAULT_PODS" ]; then \
	  echo "$$VAULT_PODS" | xargs podman pod rm -f; \
	fi
	@# Belt: kill any leftover standalone containers not in a pod
	@podman rm -f $(VAULT_DEV_CONTAINER) $(VAULT_DEV_UNSEAL_CONTAINER) 2>/dev/null || true
	@# Volume removal — let errors surface so we don't silently mount a stale volume
	@if podman volume exists maagi_vault_data_dev 2>/dev/null; then \
	  podman volume rm maagi_vault_data_dev || { echo "❌ volume removal failed — something still has it open"; exit 1; }; \
	fi
	@rm -rf $(VAULT_DEV_KEYS_DIR)
	@echo "✅ Vault state wiped — run 'make vault-start' to re-init"

vault-status: ## Check Vault status and key information
	@echo "📊 Checking Vault status..."
	@$(VAULT_DEV_ENV) ./scripts/vault-init.sh status

vault-rotate: ## Rotate encryption key in Vault
	@echo "🔄 Rotating encryption key..."
	@$(VAULT_DEV_ENV) ./scripts/vault-init.sh rotate
	@echo "✅ Key rotation complete!"

vault-generate-key: ## Generate a new encryption key (not stored)
	@echo "🔑 Generating new encryption key..."
	@$(VAULT_DEV_ENV) ./scripts/vault-init.sh generate-key

restart-services: stop-services dev-services ## Restart all Podman services

status-services: ## Show status of development services
	@echo "📋 Development Services Status:"
	@echo "================================"
	@podman ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" --filter "name=maagi-" || echo "No services running"

build-fast: ## Fast build (local binary)
	@echo "⚡ Building binary..."
	@./scripts/build-fast.sh

deps: install-hooks ## Download dependencies with cache (also installs git hooks)
	@echo "📦 Downloading dependencies..."
	@go mod download
	@go mod tidy
	@go mod verify

dev-hot: dev-services ## Hot reload development (requires air)
	@echo "🔥 Starting hot reload development..."
	@if [ ! -f "$(shell go env GOPATH)/bin/air" ]; then \
		echo "Installing air..."; \
		go install github.com/air-verse/air@latest; \
	fi
	@if [ ! -f ".env.local" ]; then \
		echo "❌ .env.local file not found. Please create it or copy from .env"; \
		exit 1; \
	fi
	@echo "📋 Loading environment from .env.local..."
	@set -a && source .env.local && set +a && $(shell go env GOPATH)/bin/air

# === PERFORMANCE OPTIMIZATION TARGETS (Go 1.25) ===

benchmark: ## Run performance benchmarks
	@echo "📊 Running performance benchmarks..."
	@go test -bench=. -benchmem -run=^$$ ./internal/performance/... || echo "No benchmarks found"
	@go test -bench=. -benchmem -run=^$$ ./internal/modules/... || echo "No module benchmarks found"

benchmark-cpu: ## Run CPU profiling benchmarks
	@echo "🔥 Running CPU profiling benchmarks..."
	@mkdir -p tmp/benchmarks
	@go test -bench=. -benchmem -cpuprofile=tmp/benchmarks/cpu.prof -run=^$$ ./internal/performance/...
	@echo "CPU profile saved to tmp/benchmarks/cpu.prof"
	@echo "View with: go tool pprof tmp/benchmarks/cpu.prof"

benchmark-mem: ## Run memory profiling benchmarks
	@echo "🧠 Running memory profiling benchmarks..."
	@mkdir -p tmp/benchmarks
	@go test -bench=. -benchmem -memprofile=tmp/benchmarks/mem.prof -run=^$$ ./internal/performance/...
	@echo "Memory profile saved to tmp/benchmarks/mem.prof"
	@echo "View with: go tool pprof tmp/benchmarks/mem.prof"

benchmark-compare: ## Compare benchmark results (requires benchstat)
	@echo "📈 Comparing benchmark results..."
	@if ! command -v benchstat &> /dev/null; then \
		echo "Installing benchstat..."; \
		go install golang.org/x/perf/cmd/benchstat@latest; \
	fi
	@mkdir -p tmp/benchmarks
	@echo "Run 'make benchmark > tmp/benchmarks/new.txt' after changes"
	@echo "Then run 'benchstat tmp/benchmarks/old.txt tmp/benchmarks/new.txt'"

perf-test: ## Run performance tests with Go 1.25 optimizations
	@echo "⚡ Running performance tests with Go 1.25 optimizations..."
	@GOGC=50 GOMAXPROCS=auto go test -v ./internal/performance/...

perf-monitor: ## Start performance monitoring dashboard
	@echo "📊 Starting performance monitoring..."
	@echo "Grafana: http://localhost:3001 (admin/admin123)"
	@echo "Prometheus: http://localhost:9091"
	@echo "Jaeger: http://localhost:16686"
	@make dev-services

perf-profile: ## Start API with profiling enabled
	@echo "🔬 Starting API with profiling enabled..."
	@echo "pprof endpoints available at http://localhost:6060/debug/pprof/"
	@ENVIRONMENT=development ENABLE_PROFILING=true make run-local

perf-analyze: ## Analyze performance profiles
	@echo "🔍 Analyzing performance profiles..."
	@if [ -f "tmp/benchmarks/cpu.prof" ]; then \
		echo "CPU Profile Analysis:"; \
		go tool pprof -top tmp/benchmarks/cpu.prof; \
	fi
	@if [ -f "tmp/benchmarks/mem.prof" ]; then \
		echo "Memory Profile Analysis:"; \
		go tool pprof -top tmp/benchmarks/mem.prof; \
	fi

perf-report: ## Generate performance report
	@echo "📋 Generating performance report..."
	@mkdir -p docs/performance
	@echo "Performance report would be generated here"
	@echo "Performance artifacts available in tmp/benchmarks/"

perf-clean: ## Clean performance artifacts
	@echo "🧹 Cleaning performance artifacts..."
	@rm -rf tmp/benchmarks
	@rm -f *.prof
	@rm -f cpu.out mem.out
	@echo "Performance artifacts cleaned"


# === OCR SIDECAR TARGETS (Phase 10) ===

ocr-build: ## Build the OCR sidecar image
	podman build -t maagi/ocr-service:latest docker/ocr/

ocr-up: ## Start the OCR sidecar alongside dev services
	podman-compose -f docker-compose.dev.yml -f docker/ocr/docker-compose.ocr.yml up -d maagi-ocr-dev

ocr-logs: ## Tail OCR sidecar logs
	podman logs -f maagi-ocr-dev

ocr-test: ## Run OCR unit + integration tests (integration requires OCR_SIDECAR_URL to be set)
	go test ./internal/shared/infrastructure/ocr/... -count=1

ocr-mock-build: ## Build the lightweight mock OCR image (for ARM dev machines)
	podman build -t maagi/ocr-mock:latest -f docker/ocr/Dockerfile.dev-mock docker/ocr/

ocr-mock-up: ## Start the mock OCR sidecar (no PaddleOCR, returns hardcoded data)
	podman run -d --name maagi-ocr-dev --network maagi-network-dev \
		-p 127.0.0.1:9100:8000 --restart=unless-stopped \
		maagi/ocr-mock:latest
