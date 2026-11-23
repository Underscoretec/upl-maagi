# Contributing to MAAGI

MAAGI manages real estate agencies: owners and their properties, leases and renters, rent notices, invoices, payments (including mobile money), owner payouts and the accounting behind them. Agencies are the tenants of the platform; each one sees only its own data.

This guide gets you from a fresh clone to your first pull request.

## 1. Set up your machine

Follow [docs/operations/dev-environment-setup.md](docs/operations/dev-environment-setup.md). It takes you from a fresh clone to a running API and frontend, a signed-in platform administrator and a first agency, and covers what to do when something does not start.

Then install the git hooks once per clone:

```bash
make install-hooks   # git push now compile-checks every test file first (make pre-push)
```

## 2. How the repository is organised

| Path | What is there |
|---|---|
| `cmd/api/` | The API entry point and its wiring (`cmd/api/bootstrap/modules/`: one file per module, where services, adapters and event handlers are connected) |
| `internal/modules/<module>/` | One business module each (tenant, user, auth, rental, financial, import, documents, notifications, …), layered as `domain/` (entities and rules), `application/` (services), `infrastructure/` (database, gateways, event handlers) and `presentation/` or `interfaces/` (HTTP handlers and routes) |
| `internal/shared/` | What modules share: domain building blocks, the event bus and outbox, database helpers, customizations (configuration knobs), integration test setup |
| `internal/infrastructure/database/migrations/` | Database migrations (Goose), applied when the API starts |
| `configs/` | Application configuration, reference data seeded at startup (`configs/reference/`), role templates (`configs/roles/`), deployment configuration |
| `frontend/maagi-ui/` | The web application (Vue 3, TypeScript, Tailwind) |
| `frontend/maagi-ui-final/` | An older frontend still served in production at `/v2/`; do not change it unless you are asked to |
| `docs/` | Proposals (`docs/proposals/`), implementation notes (`docs/implementation/`), architecture, operations runbooks, API guidelines; `docs/archive/` is history |

[CLAUDE.md](CLAUDE.md) gives a fuller tour of the architecture: modules, the role-based frontend, events, testing.

## 3. Daily workflow

1. Branch from an up-to-date `main`: `git checkout -b <type>/<short-name> origin/main` (types: `feat`, `fix`, `chore`, `docs`, `test`).
2. Make the change with its tests (see section 5).
3. Run what you touched, then the lanes:
   ```bash
   make test-unit           # every unit test
   make test-integration    # integration tests on a real database (testcontainers); heavy: run it alone
   ```
4. Push and open a pull request against `main`. A draft pull request skips the integration tests in CI; mark it ready for review when it should run them.
5. Keep commits focused, with a message that says what changed and why.

### What CI checks on a pull request

| Check | What it does |
|---|---|
| Integration Tests | Go tests (`make test`) and the integration lane, scoped to the changed packages (not on drafts) |
| API Guard | Lints the OpenAPI spec (structure and MAAGI conventions) when a pull request changes it |
| Security Scan | Trivy vulnerability scan |
| PR Frontend Build Check | Builds the frontends when a pull request changes them |

Merging to `main` deploys to **staging** automatically, unless the change only touches `docs/` or Markdown files. Production is deployed manually, after the change has been checked on staging.

## 4. Conventions reviewers look for

**API** (details in [docs/api/API_GUIDELINES.md](docs/api/API_GUIDELINES.md)):
- Responses use `presentation.SendSuccessResponse` / `SendErrorResponse`, with **snake_case** JSON.
- No action verbs in URLs: state changes are `PATCH /resource/:id` with `{"action": "..."}`.
- Reuse an existing endpoint before adding one.
- The backend returns **error codes**; the frontend turns them into messages in the user's language.

**Database:**
- Every change is a new migration in `internal/infrastructure/database/migrations/`, named `YYYYMMDDHHMMSS_description.sql` with the actual local date and time.
- Migrations are idempotent and must run as `migration_role` (not as a superuser).
- Tenant tables use row-level security keyed on `app.current_tenant()`, with `FORCE ROW LEVEL SECURITY`.
- After changing the schema or a query: `make sqlc-schema` then `make sqlc-gen`.
- Never fix data by hand in a database: fix the code path (or replay through the admin APIs) instead.

**Money and dates:** amounts are integers in **minor units** of their currency (never hard-code `× 100`); dates are stored in UTC and shown in the user's time zone.

**Frontend:**
- Every user-facing string is translated in both `src/locales/enhanced/en/` and `src/locales/enhanced/fr/`.
- Guard features by permission (`PermissionGuard`, `useRolePermissions`) and test the roles that should and should not see them.
- Format dates with `src/utils/date.ts` and money with `src/utils/currency.ts`.

**Events:** cross-module work goes through domain events saved to the outbox and delivered by NATS JetStream. A new event type must be bound to a stream, and handlers must be safe to run twice (a failed handler is retried).

## 5. Tests

| Kind | Where | Run |
|---|---|---|
| Go unit tests | `*_test.go` next to the code | `go test ./internal/modules/<module>/...` or `make test-unit` |
| Go integration tests | files tagged `//go:build integration`; shared setup in `internal/shared/integration_tests/` (a migrated database cloned per test) | `make test-integration PKGS=./path/to/package` |
| Frontend unit tests | `__tests__/` next to components | `cd frontend/maagi-ui && npx vitest run <path>` |
| End-to-end (live) | `frontend/maagi-ui/tests/e2e/live/` against your running dev environment | `npx playwright test --project=live <spec>` |

A new integration test package must be added to the integration list in the `Makefile` (an architecture test fails otherwise).

## 6. Where to find things

- **Is it already planned or decided?** Check `docs/proposals/` and `docs/implementation/` before proposing a design; `docs/BACKLOG.md` lists known open work.
- **Production operations:** `docs/operations/` (runbooks mark which server each command runs on).
- **Configuration knobs** (per country, per agency): `internal/shared/customizations/registry.go`, edited in the app under Configuration.

## 7. Getting help

Open a draft pull request early and ask in it: a concrete diff gets the fastest, most useful review.
