# Phase 1 brief — shared by every backend audit agent (read fully before starting)

Repository: `/Users/ankita/Documents/Projects/ethosCloud/maagi` (MAAGI: multi-tenant real-estate agency SaaS; tenant = agency; the person renting is a "renter"). Go modular monolith (Gin, DDD layers, PostgreSQL 17 + RLS, Goose, NATS JetStream outbox, River jobs, Temporal, Redis, Garage/S3). Read `.audit/00-map.md` first: it has the architecture, route inventory, RLS coverage, leads L1–L14 and doc/code mismatches already established. Don't re-derive what is there; build on it, and correct it if you find it wrong.

## Hard rules (non-negotiable)
- **Static audit only.** Do NOT start containers, run the app, run migrations, run `go`/`make`/`npm`, or make network calls. Read-only shell commands (`grep`, `rg`, `find`, `sed -n`, `cat`, `git log`, `git show`, `git grep`, `python3` scripts that only read files) are fine.
- **Do not modify, create or delete any file** except your own output file `.audit/10-backend-<slice>.md` (and scratch files under `.audit/scratch/<slice>/` if you really need them). Never touch git state (no add/commit/stash/checkout/reset/clean).
- **Never print secret values.** If you find a secret/credential/key, show only the first 4 characters followed by `…` and its location.
- **Code is the source of truth.** Docs disagree with each other. If a doc claims something the code contradicts, record it as a finding (Area = Docs) — don't trust the doc.
- Stay inside your slice. If you see something important outside it, put it under "Cross-module leads" in one line; don't audit it.

## What to check for every handler, service and repository in your slice
1. **Tenant isolation**: `tenant_id` comes from the auth context (never body/query/path/header); every query is tenant-scoped (RLS via `RunInTenantTx`/`InTenantTx`/`PgxUoW`, plus explicit `tenant_id` predicates where the code relies on them); which pool is used (PilotPgxPool = RLS-fenced; **SuperPgxPool bypasses RLS** — any tenant data read on it is a red flag); SECURITY DEFINER functions called with user-supplied IDs; any session-level (`SET` without `LOCAL`, `set_config(..., false)`) GUC/role that could leak across pooled connections; background jobs/event handlers: where does their tenant come from (event payload? trusted?).
2. **AuthZ**: per-endpoint permission check (route middleware OR handler/service check) vs role templates (`configs/roles/*.yaml`, DB catalog `config.role_template_*`, `internal/infrastructure/seed/*`); renter / property_owner / vendor roles must not reach agency-staff data or actions; **IDOR on every `:id` route** (is the object checked to belong to the caller's tenant AND, for persona roles, to the caller — e.g. a renter can only see their own lease/invoice); "me" endpoints resolve the persona from the token, not from a parameter.
3. **Input validation**: binding/validation tags, enum checks, size limits, pagination limits (unbounded lists), file uploads (type sniffing vs extension, size, path), pre-signed URL scope/expiry, `ValidateTenantAccess` (incl. path traversal), SQL built by string concatenation, sort/filter field allow-lists.
4. **Error handling**: raw `err.Error()` text returned to clients (DB errors, internal paths); DomainError → HTTP status mapping; error codes vs translated strings; 500s for client errors.
5. **Money**: integer minor units everywhere; no `float64` money math; no hard-coded `*100` / `/100` (currencies like XOF have exponent 0); currency carried with every amount and checked when combining; rounding rules in penalties, arrears, pro-rata, commissions, payouts; sum-of-parts = total.
6. **Dates**: stored UTC; period/due-date boundaries (month end, Feb 29, DST, agency time zone vs UTC midnight); `time.Now()` vs injected clock.
7. **Events**: every published event type is bound to a stream (three definitions exist: `configs/events/event_streams.json`, `internal/shared/infrastructure/events/event_type_registrar.go`, `nats_event_bus_streams.go`); outbox row written in the **same transaction** as the state change; handlers idempotent (inbox dedup or natural idempotency) — what happens if a handler runs twice or out of order.
8. **Payments / mobile money** (where relevant): webhook signature verification and its ordering, replay protection/idempotency keys, amount + currency checked against the invoice/link, double-payment and partial-payment handling, status transitions guarded.
9. **API conventions**: `docs/api/API_GUIDELINES.md`, `CLAUDE-API-GUIDELINES.md`, `CONTRIBUTING.md` — `presentation.SendSuccessResponse`/`SendErrorResponse`, snake_case JSON tags, no action verbs in URLs, versioning. Only report convention issues that carry real risk or are systematic (don't list every instance — give a count and 2–3 examples).
10. **Concurrency**: races on balances, allocations, invoice/receipt numbering, payouts, status transitions; missing `SELECT … FOR UPDATE`, optimistic version checks, or unique constraints (check the migrations: baseline `internal/infrastructure/database/migrations/20261103201816_baseline_schema.sql` + later files).

## Reference personas (use them when reasoning about authZ)
Seeded/test tenant: MAAGI Demo Company `550e8400-e29b-41d4-a716-446655440001`; system tenant `00000000-0000-0000-0000-000000000001`. Role slugs (professional template): agency_owner, agency_admin, agency_manager, property_agent, leasing_agent, maintenance_coordinator, finance_manager, property_owner, vendor, renter, property_manager, agency_staff, collections_agent, accountant. For each unguarded or weakly guarded endpoint, reason explicitly about what a **renter**, a **property_owner** and a **vendor** token of the same agency can do, and whether a token from **another agency** can reach the object (IDOR across tenants).

## Finding format (every finding, no exceptions)
```
### <PREFIX>-NN | <Critical|High|Medium|Low|Info> | <Area> | <Title>
**Evidence:** `path/file.go:LINE` (or route) — minimal code excerpt (≤10 lines)
**Impact:** what can go wrong, for whom (which role/tenant)
**Confidence:** Confirmed (proven from code) / Likely / Needs verification (say what would verify it)
**Suggested direction:** one or two sentences. No patches.
```
Severity guide: **Critical** = cross-tenant data access, auth bypass, money corruption, secret exposure. **High** = privilege escalation within a tenant, data loss, broken core flow. **Medium** = convention/consistency issue with real risk. **Low** = maintainability. **Info** = observation.
"Confirmed" requires that you traced the actual call path (route → middleware → handler → service → repo/SQL). If a check might exist somewhere you didn't trace, use Likely or Needs verification.

## Output file structure (`.audit/10-backend-<slice>.md`)
1. Scope covered (files/dirs, route groups) and anything you skipped and why.
2. Summary table: ID | Severity | Area | Title | Confidence (sorted by severity).
3. Findings (format above), sorted by severity.
4. AuthZ matrix for your route groups: route group | route-level gate | handler/service-level check | renter | owner | vendor | other-tenant (✅ blocked / ❌ reachable / ⚠️ partial) with file:line.
5. Cross-module leads (one line each).
6. Doc vs code mismatches found.
7. Not verified statically and why.

## What to return to the orchestrator (your final message — keep it under 350 words)
- Counts by severity.
- Every Critical and High: ID, one-line title, `file:line`, confidence.
- Cross-module leads (≤8 lines).
- Path of your output file.
Do not paste the full report back; it's in the file.
