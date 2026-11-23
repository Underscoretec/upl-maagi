# Proposal: Bruno-Based API Testing Framework (OpenAPI-Synced)

## Revision History

| Date       | Change                                                                 |
| ---------- | --------------------------------------------------------------------- |
| 2026-08-09 | Initial draft — adopt Bruno for git-versioned API tests, OpenAPI drift gate, `make bruno-test` with automatic bearer-token auth. |
| 2026-08-09 | Target Bruno **v4**: token capture uses `bru.setVar` (not `setEnvVar`, which v4 persists to disk — would leak the JWT into env files); pin CLI to `^4`; added a "Bruno v4 compatibility" section (secrets, `--env`, `.bru` schema, JUnit classname). |
| 2026-08-09 | Base URL is a single runtime knob (`BRUNO_BASE_URL`) — one target-agnostic `environments/default.bru`, no committed hostnames; point at local/staging/prod. Added a "Targeting local/staging/prod" section + `make bruno-smoke` (read-only subset) with a safety rule that the full mutating suite must not run against prod. |

## Status

**Phase 1 + 2 + 3 IMPLEMENTED.** The collection lives at **`bruno/`** (repo root,
not `tests/bruno/`) and the Makefile targets are **`make api-test`** / **`api-smoke`**
/ **`api-drift`** (`api-test-setup` installs the CLI) — see [`bruno/README.md`](../../../bruno/README.md).
Where this doc still says `tests/bruno` or `bruno-test`/`bruno-smoke`, the shipped
names above win.

- **Phase 1:** collection scaffold, auto-login + bearer injection, configurable base URL, drift gate.
- **Phase 2:** read coverage + a **self-cleaning mutating flow** (expense create → delete). *(Surfaced + fixed a real `500` on `GET /invoices/stats`.)*
- **Phase 3:** broadened read coverage across ~18 domains (auth, invoices, expenses+schedules, owners+advances+groups, properties, rentals+prospects+renter-profiles, payments+stats, reporting+jobs, disbursements+kpis, notifications+templates, engagements, maintenance+work-orders, documents, imports jobs, ledger-adjustments, listings, customizations) **plus get-by-id chains** (list → `bru.setVar` first id → GET `/{id}`) for invoices, properties, owners, leases, expenses. Verified live: `make api-test` → **49 requests, 106/106 assertions PASS**; drift coverage 4 → **49/737**.

  **Bugs the suite caught** (500s, omitted from the collection): `GET /invoices/stats` (fixed, #625) and `GET /dashboards` (open — worth a follow-up). **Not-for-this-user** endpoints pruned rather than tested: `/analytics/*` (401), `/owners/me/*` (owner-portal), `/accounts/*` (401), and a few needing required query params — a natural coverage ceiling for a single agency-admin user.

**Tenant note:** the default user stays **`admin@maagi-demo.com`** — it is
migration-seeded, so the suite runs on any fresh DB. `king@kcra.com` (KCRA Homes)
has far richer legacy data (185 properties / 641 leases / 928 invoices vs demo's
19 / 6 / 12) but is **not** migration-seeded (imported ad-hoc), so it isn't
portable; use it for data-heavy exploration by overriding `MAAGI_TEST_EMAIL`.

**Still pending (Phase 4):** keep broadening toward the full 737; flip the drift
gate to **`--strict`** once coverage is high (currently report-only — 49/737). A
**CI job** is deliberately *not* included yet (not required at this time) — when
wanted, it needs a Postgres+NATS+Redis service stack + API boot (the API
self-seeds via startup migrations).

---

## TL;DR / Recommendation

Adopt **Bruno** (`.bru` files, checked into git, run in CI via `@usebruno/cli`)
as MAAGI's API testing framework, layered **on top of** the existing REST API and
kept honest against `docs/api/openapi.yaml`.

Three concrete deliverables:

1. **`tests/bruno/`** — a Bruno collection whose folder structure mirrors the
   modular OpenAPI path files (`docs/api/paths/*.yaml`). One `.bru` per
   high-value operation, and a single target-agnostic environment file whose
   `baseUrl` comes from `$BRUNO_BASE_URL` (point it at local/staging/prod).
2. **`make bruno-test`** — boots nothing it doesn't have to, waits for the API on
   `:8080`, runs a `login.bru` that captures the JWT from `data.access_token`
   into a run-scoped var (`bru.setVar` — v4-safe, never written to disk) via a
   post-response script, and every other request inherits
   `Authorization: Bearer {{token}}`. **No manual token copying.**
3. **Spec-sync via a CI drift check (recommended mechanism).** A small script
   diffs the operations in `docs/api/dist/openapi-bundled.yaml` (produced by the
   existing `make api-bundle`) against the `meta`-tagged operations in the Bruno
   collection and **fails the build** when a spec operation has no covering
   `.bru` request (or a `.bru` references an operation the spec no longer has).
   This is lower-maintenance than a generator (see
   [Spec-Sync Strategy](#spec-sync-strategy)).

Why the drift check over a generator: generated `.bru` files fight hand-written
assertions and auth wiring on every regen; a drift **gate** lets humans own the
request bodies/assertions while a machine guarantees nothing is forgotten.

---

## Grounding: what the repo actually does today

Everything below is verified in the current tree, not assumed.

### Login endpoint and token shape

- Route: `POST /api/v1/auth/login` — documented at
  `docs/api/paths/auth.yaml:1` (`/auth/login`), served under the `/api/v1`
  prefix (`docs/api/openapi.yaml:237`, `servers: - url: http://localhost:8080/api/v1`).
- Handler: `internal/modules/auth/interfaces/http/handlers/auth_handler.go:89`
  (`func (h *AuthHandler) Login`).
- Response is wrapped by the standard success envelope
  `SendSuccessResponse` (`internal/shared/presentation/errors.go:94`), which
  emits `{ "success": true, "message": ..., "data": {...} }`.
- The token lives at **`data.access_token`** — see the response map built at
  `internal/modules/auth/interfaces/http/handlers/auth_handler.go:155-157`:

  ```go
  "access_token":  result.AccessToken,
  "refresh_token": result.RefreshToken,
  "expires_in":    result.ExpiresIn,
  ```

  Confirmed by the OpenAPI `LoginResponse` schema
  (`docs/api/components/schemas/auth.yaml:15`, with `data.access_token` /
  `data.refresh_token`).

### Smoke-check endpoint (authed GET)

- `GET /api/v1/users/profile` — `docs/api/paths/users.yaml:1`.
- Alias `GET /api/v1/users/me` → forwards to `/users/profile`
  (`cmd/api/bootstrap/modules/user.go:283-285`). Either works for a smoke check.

### Default test users / credentials

Per `CLAUDE.md`, all test users use password `password123`. Per repo convention
(memory: *"Test API behaviour with real-tenant users, not sysadmin"*), the
default Bruno user must be a **real-tenant** user, **not** `sysadmin@maagi.com`
(system-tenant scope gives misleading results for tenant-scoped endpoints).

- Default: **`admin@maagi-demo.com`** (Agency Administrator, tenant
  `550e8400-…-440001`).
- Alternate real-tenant user available: `king@kcra.com`.

Credentials are supplied via env vars, never hardcoded in `.bru`.

### How the API runs locally

- `make run-local` (`Makefile:368`) → `./scripts/run-local-api.sh`, sources
  `.env.local`. `make dev-hot` (`Makefile:595`) for air hot-reload.
- Port: `SERVER_PORT=8080` (`.env.local`), base URL
  `http://localhost:8080/api/v1`.

### OpenAPI spec layout & tooling

- Modular root: `docs/api/openapi.yaml` (title *MAAGI Real Estate Management
  System API*, version `1.25.0`).
- Paths: `docs/api/paths/*.yaml` — `auth.yaml`, `financial.yaml`,
  `properties.yaml`, `rental.yaml`, `users.yaml`, `owners.yaml`,
  `maintenance.yaml`, `tax.yaml`, `disbursements.yaml`, `documents.yaml`,
  `engagements.yaml`, `imports.yaml`, `notifications.yaml`, `reporting.yaml`,
  `sales.yaml`, `search.yaml`, `tenants.yaml`, `units.yaml`, `workflows.yaml`,
  `admin.yaml`, `customizations.yaml`, `outbox.yaml`, `realtime.yaml`.
- Schemas: `docs/api/components/schemas/*.yaml`.
- `make api-lint` (`Makefile:255`) → `npx @redocly/cli lint docs/api/openapi.yaml`.
- `make api-bundle` (`Makefile:258`) → bundles to
  **`docs/api/dist/openapi-bundled.yaml`** — the single machine-readable file our
  drift check consumes.

### Existing API test surface (what Bruno complements)

- `make test-api` (`Makefile:127`) starts `go run ./cmd/api/main.go` in the
  background, sleeps 5s, then runs `go run ./test/run_api_tests.go
  http://localhost:8080`. It is a Go-driven black-box runner.
- `make test-api-e2e` / `test-api-pagination` (`Makefile:157-161`) are Go
  `go test` E2E suites under `internal/testing/e2e/api/`.
- Repo convention (memory: *"Smoke / e2e scripts are API-only, no DB dep"*):
  new HTTP-exercising checks must work from any host, auth via
  `/api/v1/auth/login` then hit `/auth/me`-style GETs — **exactly** the shape
  Bruno gives us, but declaratively and version-controlled.

---

## Why Bruno

| Option | Verdict for MAAGI |
| ------ | ----------------- |
| **Bruno** ✅ | `.bru` files are plain text, diff-friendly, live in the repo next to the spec. CLI (`@usebruno/cli`) runs headless in CI, exits non-zero on failure. **No cloud account, no login, no telemetry.** Post-response scripts (`bru.setVar`) do the token capture we need. Environments are files, secrets come from `process.env`. |
| Postman + newman | Powerful, but the source of truth is a JSON export that's painful to review in PRs and tempts teams into the Postman cloud/workspaces. Newman works in CI but the collection format is verbose and merge-hostile. Bruno was purpose-built to fix exactly this. |
| Raw `curl`/bash smoke scripts (today's `scripts/quick-api-test.sh`) | Zero deps, but no structured assertions, no reusable auth, no coverage story, and token handling is manual (`JWT_TOKEN="your-jwt-token-here"` at `scripts/quick-api-test.sh:17`). Fine as a quick probe, poor as a maintained suite. |
| VS Code REST Client (`.http`) | Editor-only; no first-class CI runner, no assertion framework, weak env/secret story. |

Bruno hits the repo's stated needs: **git-versioned, CLI-runnable in CI, no cloud
account**, and it plugs into the API-only/no-DB convention cleanly.

---

## Directory Layout

Collections mirror the OpenAPI **path files** so the folder-to-spec mapping is
1:1 and obvious to reviewers.

```
tests/bruno/
├── bruno.json                      # collection manifest (name, version, ignore)
├── environments/
│   └── default.bru                 # baseUrl + creds from env ($BRUNO_BASE_URL, $MAAGI_TEST_*)
├── auth/
│   ├── login.bru                   # POST /auth/login — captures token (auth root)
│   └── me.bru                      # GET  /users/profile — smoke check
├── financial/
│   ├── list-payments.bru           # mirrors docs/api/paths/financial.yaml
│   └── ...
├── properties/                     # mirrors docs/api/paths/properties.yaml
├── rental/                         # mirrors docs/api/paths/rental.yaml
├── users/                          # mirrors docs/api/paths/users.yaml
├── owners/                         # mirrors docs/api/paths/owners.yaml
├── maintenance/                    # mirrors docs/api/paths/maintenance.yaml
└── ...                             # one folder per docs/api/paths/*.yaml
```

Conventions:

- One folder per `docs/api/paths/<domain>.yaml`; one `.bru` per operation we
  cover.
- Every `.bru` carries a `meta` block whose `name` encodes the spec operation
  (`METHOD path`, e.g. `GET /users/profile`) so the drift check can match it —
  see [Spec-Sync Strategy](#spec-sync-strategy).
- No secrets in any committed file. `environments/*.bru` read from
  `process.env` at runtime.

---

## Auth Flow (automatic bearer-token injection)

The whole point: a developer or CI runs one command and every authed request
just works. Bruno does this in two pieces — a **login request with a
post-response script** that stashes the JWT, and **collection-level headers**
that reference it.

### 1. Environment file — `tests/bruno/environments/default.bru`

Both the **base URL** and the credentials are pulled from the shell environment
at runtime, never committed. A single env file works for every target (local,
staging, prod) — the URL is a runtime knob, so no environment-specific hostnames
are baked into the repo (per the *no-hardcoded-env-hostnames* convention).

```
vars {
  baseUrl: {{process.env.BRUNO_BASE_URL}}
}
vars:secret [
  authEmail,
  authPassword
]
```

`BRUNO_BASE_URL` is the single knob for where the suite points:

```bash
make bruno-test                                              # localhost (default)
make bruno-test BRUNO_BASE_URL=https://staging.example/api/v1  # staging
make bruno-test BRUNO_BASE_URL=$STAGING_API_URL                # CI-injected
```

The Makefile defaults `BRUNO_BASE_URL` to `http://localhost:8080/api/v1` and
exports it into the run; the reachability probe uses the same variable, so it
waits on whichever target you pointed at.

`bru` resolves `{{process.env.MAAGI_TEST_EMAIL}}` etc. in request bodies, so the
Makefile exports those before invoking the runner (see below). `token` is left
empty here — it is populated at runtime by `login.bru`.

### 2. Login request — `tests/bruno/auth/login.bru`

POSTs credentials, then a **post-response script** reads `data.access_token`
(the exact path proven at `auth_handler.go:155`) and saves it to a **runtime
variable** with `bru.setVar`.

> **Bruno v4 (important):** use `bru.setVar` here, **not** `bru.setEnvVar`. As of
> [Bruno v4](https://www.usebruno.com/v4-release), `bru.setEnvVar`/`setGlobalEnvVar`
> **persist to disk** — the JWT would be written into `environments/*.bru` and
> could be committed. `bru.setVar` keeps the token in run-scoped memory only, so
> it never touches the filesystem. Both are interpolated the same way (`{{token}}`).

```
meta {
  name: POST /auth/login
  type: http
  seq: 1
}

post {
  url: {{baseUrl}}/auth/login
  body: json
}

headers {
  Content-Type: application/json
}

body:json {
  {
    "email": "{{process.env.MAAGI_TEST_EMAIL}}",
    "password": "{{process.env.MAAGI_TEST_PASSWORD}}"
  }
}

script:post-response {
  // Envelope: { success, message, data: { access_token, ... } }
  const token = res.body?.data?.access_token;
  if (!token) {
    throw new Error("login: data.access_token missing from response");
  }
  // setVar (run-scoped, in-memory) NOT setEnvVar — v4 persists setEnvVar to disk,
  // which would write the JWT into environments/*.bru. See the v4 note above.
  bru.setVar("token", token);
}

assert {
  res.status: eq 200
  res.body.success: eq true
  res.body.data.access_token: isDefined
}
```

### 3. Collection-level auth header — `tests/bruno/bruno.json` / folder headers

Rather than repeat the header in every file, set it once at the collection
level (Bruno `collection.bru` `headers` block) so **every** request inherits it:

```
headers {
  Authorization: Bearer {{token}}
}
```

### 4. An authed request — `tests/bruno/auth/me.bru`

Inherits the `Authorization` header; no per-request token handling.

```
meta {
  name: GET /users/profile
  type: http
  seq: 2
}

get {
  url: {{baseUrl}}/users/profile
}

assert {
  res.status: eq 200
  res.body.success: eq true
  res.body.data.email: eq {{process.env.MAAGI_TEST_EMAIL}}
}
```

Because `login.bru` has `seq: 1`, the CLI runs it first, populates `token`, and
all higher-`seq` requests in the run reuse it. (For folders run independently in
CI, a `--env`-scoped pre-run of `auth/login.bru` guarantees the token exists.)

---

## Makefile Targets

Mirrors existing style: `.PHONY`, `@`-prefixed recipes, `## help` comments,
`$(shell go env GOPATH)/bin/...` and `npx` as already used by `api-lint`
(`Makefile:255`). Add these near the API targets, and append the new names to the
top-level `.PHONY` line (`Makefile:1`).

```makefile
# ---- Bruno API tests ---------------------------------------------------------

BRUNO_DIR      := tests/bruno
BRUNO_ENV      ?= default
BRUNO_BASE_URL ?= http://localhost:8080/api/v1
# Real-tenant user per repo convention (NOT sysadmin@maagi.com).
MAAGI_TEST_EMAIL    ?= admin@maagi-demo.com
MAAGI_TEST_PASSWORD ?= password123

BRUNO_CLI_VERSION ?= ^4   # v4+ required — see the Bruno v4 compatibility section

bruno-setup: ## Install the Bruno CLI (@usebruno/cli) locally
	@echo "Installing @usebruno/cli@$(BRUNO_CLI_VERSION)..."
	@npm ls @usebruno/cli >/dev/null 2>&1 || npm install --no-save @usebruno/cli@$(BRUNO_CLI_VERSION)
	@echo "Bruno CLI ready: $$(npx bru --version)"

bruno-test: bruno-setup ## Run Bruno API tests (auto-login, bearer token injected)
	@echo "Checking API is reachable at $(BRUNO_BASE_URL)..."
	@for i in $$(seq 1 30); do \
	  curl -fsS -o /dev/null "$(BRUNO_BASE_URL)/../health" 2>/dev/null && break; \
	  curl -fsS -o /dev/null "$(BRUNO_BASE_URL)/auth/available-tenants" 2>/dev/null && break; \
	  if [ $$i -eq 30 ]; then \
	    echo "API not reachable at $(BRUNO_BASE_URL) — start it with 'make run-local'"; exit 1; \
	  fi; \
	  sleep 1; \
	done
	@echo "Running Bruno collection ($(BRUNO_ENV))..."
	@MAAGI_TEST_EMAIL="$(MAAGI_TEST_EMAIL)" \
	 MAAGI_TEST_PASSWORD="$(MAAGI_TEST_PASSWORD)" \
	 BRUNO_BASE_URL="$(BRUNO_BASE_URL)" \
	 npx bru run --recursive --env $(BRUNO_ENV) --bail --reporter-json /tmp/bruno-report.json $(BRUNO_DIR)

bruno-smoke: bruno-setup ## Read-only subset — safe against any target incl. staging/prod
	@echo "Running Bruno READ-ONLY smoke against $(BRUNO_BASE_URL)..."
	@MAAGI_TEST_EMAIL="$(MAAGI_TEST_EMAIL)" \
	 MAAGI_TEST_PASSWORD="$(MAAGI_TEST_PASSWORD)" \
	 BRUNO_BASE_URL="$(BRUNO_BASE_URL)" \
	 npx bru run --recursive --env $(BRUNO_ENV) --tags read --bail $(BRUNO_DIR)

bruno-drift: bruno-setup api-bundle ## Fail if any spec operation lacks a Bruno request
	@echo "Checking Bruno coverage against docs/api/dist/openapi-bundled.yaml..."
	@node scripts/bruno-drift-check.js \
	  docs/api/dist/openapi-bundled.yaml $(BRUNO_DIR)
```

Notes:

- `bruno-setup` uses `npm install --no-save` so CI caches it without touching
  `package.json`; swap to a devDependency if the team prefers a pinned version.
- `bruno-test` **does not** start the server itself (keeping it API-only and
  host-agnostic per convention). It waits for reachability and fails loudly with
  the fix hint. A convenience `bruno-test-local: run-local bruno-test` wrapper
  can be added if a one-shot boot-and-test is wanted, following the `test-api`
  background-server pattern (`Makefile:127`).
- `--bail` stops on first failure; `--reporter-json` leaves an artifact for CI.

---

## Targeting local / staging / prod

`BRUNO_BASE_URL` is the only thing that changes between targets — no per-env files,
no committed hostnames:

| Target | Command |
|---|---|
| Local | `make bruno-test` (defaults to `http://localhost:8080/api/v1`) |
| Staging | `make bruno-test BRUNO_BASE_URL=$STAGING_API_URL MAAGI_TEST_EMAIL=… MAAGI_TEST_PASSWORD=…` |
| Prod | `make bruno-smoke BRUNO_BASE_URL=$PROD_API_URL …` (read-only subset — see below) |

**Safety — do NOT run the full suite against prod.** The collection contains
mutating requests (`POST`/`PATCH`/`DELETE`); running them against prod would
create/modify/cancel real records. Guard rails:

- Tag each request as `read` or `mutating` (Bruno tags / folder split). Add a
  **`make bruno-smoke`** target that runs only the `read` set (`bru run --tags read`)
  — safe to point at any environment, matching the repo's *API-only smoke*
  convention (`/auth/login` → `/auth/me` → GET reads).
- The full `make bruno-test` (which includes mutating requests) is for **local
  and staging only**. If mutating coverage is ever needed against a shared env,
  run it under a **dedicated throwaway test tenant**, never a real one — mirroring
  the *test-with-a-real-tenant-user-not-sysadmin* convention but isolated.
- Never bake staging/prod hostnames or credentials into committed files;
  `BRUNO_BASE_URL` + `MAAGI_TEST_*` come from the shell / CI secrets at runtime.

## Bruno v4 compatibility

This proposal targets **[Bruno v4](https://www.usebruno.com/v4-release)**. v4's
breaking changes affect exactly the CLI + auth path we rely on, so they're
handled explicitly:

| v4 change | Impact here | How we handle it |
|---|---|---|
| `bru.setEnvVar`/`setGlobalEnvVar` now **persist to disk** | Our token capture would write the JWT into `environments/*.bru` and risk committing it | Use **`bru.setVar`** (run-scoped, in-memory) for the token — see `login.bru` above |
| Secrets: root `secrets.json` deprecated → `externalSecrets` in env files; CLI **does not auto-migrate** | — | We never used `secrets.json`; credentials come from `process.env.MAAGI_TEST_*` at runtime (CI secrets), so nothing to migrate |
| `bru run` requires an explicit **`--env <name>`** | A no-env run would fail | `bruno-test` already passes `--env $(BRUNO_ENV)` |
| v4 `.bru` schema adds annotations (`@description`, `@string`, …); **v4 collections don't load in Bruno ≤3.5** | Mixed-version teams could corrupt collections | Pin the CLI (`BRUNO_CLI_VERSION ?= ^4`) and note in the contributor guide that Bruno Desktop must be ≥4 |
| JUnit reporter `classname` changed from request URL → collection path (`Folder/Request Name`) | Only matters if we emit JUnit for CI dashboards | We default to `--reporter-json`; if `--reporter-junit` is added later, parse `classname` as the collection path |

**Net:** the only substantive change from a naive v4 setup is `setVar` (not
`setEnvVar`) for the token — a security fix, since it keeps the JWT off disk.

---

## Spec-Sync Strategy

**Recommended mechanism: an OpenAPI → Bruno coverage/drift gate in CI** (option
(b) from the brief), with OpenAPI as the source of truth.

### Why not a generator (option a)

A generator that emits `.bru` from the spec has to be re-run on every spec
change and **overwrites** hand-authored request bodies, assertions, and the auth
wiring above. You'd end up either hand-editing generated files (defeating the
generator) or keeping assertions in a side-channel (complex). High maintenance.

### Why not "sync script rewrites both" (option c)

Two-way sync is even more moving parts and creates ambiguity about which side
wins. Rejected.

### The gate (chosen)

`make api-bundle` already produces `docs/api/dist/openapi-bundled.yaml`. A small
Node script (`scripts/bruno-drift-check.js`, ~60 lines) does:

1. Parse the bundled spec → set of `METHOD path` operations (respecting the
   `/api/v1` server prefix so paths line up with `.bru` URLs).
2. Walk `tests/bruno/**/*.bru`, read each `meta.name` (our convention:
   `METHOD path`) → set of covered operations.
3. Compute two diffs and print them:
   - **Uncovered spec operations** → these are the coverage gap.
   - **Bruno requests with no spec operation** → stale/renamed; the API drifted
     or the `.bru` is wrong.
4. Exit non-zero if either set violates policy.

Because the check is data-driven and **humans own the `.bru` content**, day-to-day
maintenance is just "add a `.bru` when you add an endpoint" — enforced by CI
rather than by regenerating files.

### Phased sync policy (avoid a red build on day one)

- **Phase A — report-only.** `bruno-drift` prints gaps but exits 0. A curated
  **allowlist** (`tests/bruno/.coverage-allow.txt`) lists operations we
  knowingly don't cover yet.
- **Phase B — gate new drift.** Exit non-zero only for operations **not** on the
  allowlist. Adding a new endpoint without a `.bru` (and without allowlisting it)
  fails CI. The allowlist can only shrink.
- **Phase C — full gate.** Allowlist emptied for the domains we commit to;
  100% coverage enforced for those path files.

---

## CI Integration

A dedicated job that boots the stack, runs the collection, and enforces drift.
Sketch (GitHub Actions, aligning with the repo's existing service-boot pattern):

```yaml
bruno-api-tests:
  runs-on: ubuntu-latest
  steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v5
      with: { go-version: '1.25' }
    - uses: actions/setup-node@v4
      with: { node-version: '20' }
    # Boot Postgres/Redis/NATS the same way integration jobs do, then:
    - name: Start API
      run: |
        set -a && source .env.ci && set +a
        go run ./cmd/api/main.go &
    - name: Run Bruno API tests
      run: make bruno-test
      env:
        BRUNO_BASE_URL: http://localhost:8080/api/v1
        MAAGI_TEST_EMAIL: admin@maagi-demo.com
        MAAGI_TEST_PASSWORD: ${{ secrets.MAAGI_TEST_PASSWORD }}
    - name: Enforce spec coverage
      run: make bruno-drift        # Phase B/C: fails on un-allowlisted gaps
    - uses: actions/upload-artifact@v4
      if: always()
      with: { name: bruno-report, path: /tmp/bruno-report.json }
```

Credentials come from CI secrets; the collection reads them from env, so nothing
sensitive is committed. `bruno-drift` depends on `api-bundle`, so a spec change
that adds an operation surfaces immediately.

---

## Phased Rollout

- **Phase 1 — minimal, high-value (target: 1 PR).**
  - `tests/bruno/` scaffold, `bruno.json`, `environments/default.bru`.
  - `auth/login.bru` (token capture) + `auth/me.bru` (smoke).
  - `make bruno-setup` + `make bruno-test`.
  - A handful of read-only GETs across `financial`, `properties`, `rental`,
    `users` (mirrors the API-only/no-DB smoke convention).
- **Phase 2 — coverage breadth + drift report.**
  - `scripts/bruno-drift-check.js` + `make bruno-drift` in **report-only** mode
    with an allowlist. Fill out `.bru` files for the core agency domains.
  - Add the CI job (tests run; drift is informational).
- **Phase 3 — enforce.**
  - Flip drift to **gate new drift** (Phase B), then **full gate** (Phase C) for
    committed domains. Add write-path requests (POST/PATCH) with
    setup/teardown chaining where safe.

---

## Risks & Limitations

- **Write-path tests mutate data.** Per repo convention (memory: *"Do not mutate
  data during debugging"*), Phase 1–2 stay read-only. Write requests come later
  with explicit setup/teardown and should target disposable fixtures, never
  shared demo records blindly.
- **`meta.name` discipline.** The drift check keys off `METHOD path` in each
  `.bru`'s `meta`. A lint step (or the drift script itself) should reject `.bru`
  files whose `meta.name` doesn't parse — otherwise a typo silently drops
  coverage.
- **Path-parameter matching.** Spec paths use `{id}`; `.bru` URLs use
  `{{var}}`. The drift script must normalize both to a canonical
  `/resource/{param}` form before comparing.
- **Node/CLI version drift.** Pin `@usebruno/cli` (devDependency or a pinned
  `npm install` version) so CI and laptops agree.
- **Token expiry in long runs.** `expires_in` is returned at login; very long
  collections may need a re-login step. Not a concern at Phase 1 sizes.
- **Multi-tenant login edge case.** Some users trigger `tenant_selection_required`
  (409, `auth_handler.go:101`). The chosen default `admin@maagi-demo.com` is
  single-tenant; if a multi-tenant user is used, `login.bru` needs a follow-up
  `POST /auth/switch-tenant` step.

---

## Relationship to the existing `make test-api`

Bruno **complements**, it does not replace, the Go-based suites:

- `make test-api` / `test-api-e2e` (`Makefile:127`, `:161`) stay as the
  **Go-owned, assertion-heavy** black-box + E2E layer, close to the code and run
  by Go developers.
- **Bruno** becomes the **declarative, contract-facing** layer: human-readable
  `.bru` requests that double as living API examples, are trivially runnable
  ad-hoc (`npx bru run ...`), and are **provably in sync with the OpenAPI spec**
  via `make bruno-drift` — something no current target enforces.

Over time, ad-hoc probes like `scripts/quick-api-test.sh` (manual
`JWT_TOKEN`, `scripts/quick-api-test.sh:17`) can be retired in favor of
`make bruno-test`, which handles auth automatically.

---

## Open Questions / Unverified

- **Health endpoint path.** The `bruno-test` readiness probe guesses
  `/health` then falls back to `/auth/available-tenants` (a public GET at
  `docs/api/paths/auth.yaml:393`). The exact health route wasn't confirmed in
  this pass — confirm and hardcode the real one.
- **`.env.ci`** referenced in the CI sketch is assumed to follow the
  `.env.local` pattern; the CI env file/secret plumbing should be confirmed
  against the existing integration-test workflow before wiring.
- **Pinning policy** for `@usebruno/cli` (devDependency vs `--no-save`) is a team
  call; the Makefile shows `--no-save` for zero `package.json` churn.
