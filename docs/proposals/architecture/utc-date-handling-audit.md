# UTC Date-Handling Audit & Remediation Plan

Audit of MAAGI's date/time handling against the standing convention — **store every
instant in UTC, present it in the user's timezone** (see
[`docs/api/API_GUIDELINES.md` §Dates & Timezones](../../api/API_GUIDELINES.md)). It
inventories the measured drift, records the first cleanup slice already applied, and
lays out a sliced remediation plan plus the anti-drift guard that now protects it.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Initial audit (read-only recon of the live dev DB + source), first cleanup slice, and anti-drift ratchet. |

---

## 0. TL;DR

- The convention was **already the intended norm** (documented in the schema/API
  references) but **unenforced**, so it drifted piecemeal.
- Two concrete drift classes exist:
  1. **Schema:** ~62 live columns are `timestamp without time zone` (naive) instead
     of `timestamptz`, from hand-written migrations that used `TIMESTAMP`.
  2. **Code:** bare `time.Now()` (local-tz) on persistence write paths instead of
     `time.Now().UTC()`.
- The real correctness bug is the **intersection**: bare `time.Now()` written to a
  **naive** column under a non-UTC runtime would store a shifted wall-clock. Writes
  to `timestamptz` are instant-correct today (the runtime is UTC) but still violate
  the convention and are latent if the runtime tz ever changes.
- **This PR (the first slice)** fixes the highest-risk code (Tier-1 `.UTC()` on
  naive-column writers), pins the app process to `TZ=UTC` explicitly, removes a
  stale prod compose file, and adds a **CI ratchet** so no new naive-`TIMESTAMP`
  migration can land. Schema column conversions are deferred to per-module
  follow-ups (they need the prod-TZ checklist in §A confirmed first).

---

## Part A — naive `timestamp` columns (schema drift)

**~62 in-scope app columns** are `timestamp without time zone` (measured against the
live dev DB). Excluded: 4 are VIEW columns that mirror their base tables (fix the base
tables and the views follow) and `public.goose_db_version.tstamp` (Goose tool-owned).
Of the 62, **60 are real domain instants** (`created_at`/`updated_at`/`*_at`) that
should be `timestamptz`; 2 are borderline calendar-ish but still safe to convert
(`owner.renter_payment_status.payment_date`, `tax.tax_declarations.submitted_date`).
There is **no legitimately-naive column** — the conversion target is ≈ all 62.

Per-schema (naive column counts):

| schema | count | notable tables |
|---|---|---|
| user_management | 19 | cross_tenant_access, magic_links, permission_cache, team_invitations, tenant_policy_overrides, cross_tenant_audit_log |
| documents_management | 15 | documents, templates, template_versions, template_variables, document_sequences, brand_settings |
| reporting | 8 | platform_analytics_snapshots, tenant_usage_analytics (+2 views) |
| messaging | 6 | event_inbox, event_outbox |
| health_management | 5 | tenant_health_scores, platform_health_aggregates |
| tenant | 4 | registrations |
| import_management | 4 | import_jobs |
| tax | 2 | tax_declarations (reviewed_at, submitted_date) |
| property | 1 | properties.last_inspection_at |
| owner | 1 | renter_payment_status.payment_date |
| audit_management | 1 | authorization_decisions.created_at |

**Source of the drift:** hand-written migration SQL using `TIMESTAMP` instead of
`TIMESTAMPTZ` — **not** GORM AutoMigrate (its pg dialect emits `timestamptz`). Newer
migrations already use `TIMESTAMPTZ` for the same kind of column, confirming an
inconsistent, piecemeal convention. In the migration *source* there are **40 files**
that declare at least one bare `TIMESTAMP` column (a superset of the 62 live columns,
since some declarations were later altered/dropped or the table recreated). These 40
files are grandfathered by the ratchet in §C.

### A.1 — Prod-TZ checklist (BLOCKING for the `AT TIME ZONE` conversion)

Converting a naive column with `USING col AT TIME ZONE 'UTC'` is only correct if the
existing rows were written by a UTC process. Evidence says yes, but confirm before
running in prod:

- **DB:** session `TimeZone = UTC`; the postgres container `TZ` is unset (image
  default UTC); `now()` on a naive column casts to UTC — so DB-side `DEFAULT NOW()`
  values are UTC.
- **App runtime:** the `x-common-environment` anchor that set `TZ: UTC` in the old
  `docker-compose.production-go-1.25.yml` was **never merged** into the api service
  (dead anchor). This PR removes that stale file and sets `TZ=UTC` **explicitly** on
  `maagi-api` in `docker-compose.production-app.yml` (the compose the deploy workflows
  actually use). Go defaults to UTC when `TZ` is unset and `/etc/localtime` is absent,
  so historical rows are almost certainly UTC — but the config is now explicit rather
  than implicit.

**Confirm before any column conversion in prod:**
1. `docker exec <maagi-api-blue|green> sh -c 'printenv TZ; date'` and `readlink /etc/localtime` — verify UTC.
2. That no historical rows in the naive columns were written by a non-UTC process
   (e.g. a local-dev backfill promoted to prod). Spot-check suspicious tables.
3. Convert per-column with explicit `USING col AT TIME ZONE 'UTC'`, in small
   per-module Goose migrations, off-peak.

---

## Part B — bare `time.Now()` on persistence write paths (code drift)

### Tier 1 — HIGH: bare `time.Now()` → **naive** column — **FIXED IN THIS PR**

These write a local-tz wall-clock into a naive column (shifted under a non-UTC
runtime). All changed to `time.Now().UTC()`:

- **documents** (`domain/document.go`, `domain/template.go`, `domain/template_version.go`,
  `domain/brand_settings.go`, `infrastructure/repositories/document_repository.go`)
- **tenant.registrations** (`domain/registration.go`, `infrastructure/repositories/postgres_registration_repository.go`)
- **user_management.cross_tenant_access** (`domain/cross_tenant_access.go`; incl. the
  Tier-3 `Metadata["extended_at"]` RFC3339 string → `.UTC().Format`)
- **health** (`application/services/tenant_health_service.go`)
- **shared messaging** (`shared/infrastructure/messaging/outbox/store.go`,
  `.../inbox/store.go`, `shared/infrastructure/events/postgres_outbox_repository.go`)

Ephemeral uses in these files (duration timers, `IsExpired`/`Before` comparisons,
retention cutoffs, WHERE-clause read filters) were intentionally left as bare
`time.Now()`.

### Tier 2 — MEDIUM: bare `time.Now()` → **timestamptz** column (deferred)

Instant-correct today (UTC runtime), but should still be `.UTC()` for convention
compliance and latent-tz safety. Largest clusters: **rental** (~110 sites), **owner**
(~18), **maintenance** (~15), **tax** (~14), **reporting** (~10), plus small counts in
property/financial/files/user/messaging/documents. Deferred to per-module `.UTC()`
sweeps (§C, PR 7+) to keep this PR reviewable — no schema change, safe.

### Tier 3 — LOW: local-tz strings/JSONB (day-rollover risk near midnight)

`time.Now().Format(...)` in local tz persisted into JSONB or identifier strings
(lease-number date tokens, receipt/case numbers, event-payload timestamps, metadata).
The `cross_tenant_access` one is fixed here; the rest are folded into the per-module
sweeps.

### Explicitly EXCLUDED (considered, not offenders)

Duration/latency timers, cache TTL / presigned-URL expiry, WHERE-clause/read cutoffs,
ID/nonce generation, API-response DTO timestamps (never stored), metrics/circuit
breakers/rate limiters, scheduler next-run calcs, deadlines, log/filename/JWT
formatting, migration progress JSON, stubs/mocks, test fixtures. Schedulers already
use tenant tz correctly via `time.LoadLocation` (e.g. the rental/financial/tax reminder
schedulers).

---

## Part C — remediation plan & anti-drift guard

### C.1 — Sliced cleanup PRs

| PR | Scope | Notes |
|---|---|---|
| **1 (this PR)** | Tier-1 `.UTC()` fixes + explicit `TZ=UTC` + remove stale go-1.25 compose + **migration ratchet** | No schema change; immediate correctness + drift lock |
| 2. documents | Convert 15 naive cols → timestamptz | Highest column drift; Tier-1 code already done here |
| 3. tenant.registrations | Convert 4 cols | Self-registration path |
| 4. user_management | Convert 19 cols | cross_tenant_access code already done here |
| 5. messaging + shared outbox | Convert event_inbox/event_outbox cols | infra-wide event plumbing |
| 6. health | Convert tenant_health_scores / platform_health_aggregates cols | small |
| 7. reporting / tax / property / import / audit | Convert remaining naive cols | schema-only, low churn |
| 8+. Tier-2 `.UTC()` sweeps | Per-module (rental first) | convention compliance; no schema change |

Each schema conversion = a per-module Goose migration with
`USING col AT TIME ZONE 'UTC'`, after the §A.1 prod-TZ checklist is confirmed. Each such
PR removes the converted columns from the live-DB naive set (and, if it retires the
last naive column a grandfathered migration file was responsible for, that file stays
in the ratchet baseline — the baseline tracks *migration source*, which is immutable).

### C.2 — Anti-drift guard (shipped in this PR)

- **Migration ratchet (shipped):** `internal/architecture/naive_timestamp_migration_test.go`
  + `naive_timestamp_migration_baseline.txt`. Runs in the **unit lane** (no DB), fails
  if a **new** migration declares a bare `TIMESTAMP` column. Grandfathers the 40
  existing files; because migrations are append-only this baseline is stable. Catches
  the actual root cause (hand-written `TIMESTAMP`) on every PR in seconds.
- **Recommended follow-up (not in this PR): live-schema baseline check** in the
  integration lane — after migrations run, query `information_schema.columns` for
  `data_type='timestamp without time zone'` in app schemas and diff against a
  checked-in allowlist; fail on any new entry. This is the most robust guard (catches
  every source, ORM or SQL) and shrinks as §C.1 conversions land; deferred because it
  needs the integration DB harness and the conversion PRs to move the baseline.
- **Later (after the Tier-2 sweep):** a narrowly-scoped `golangci-lint` forbidigo rule
  forbidding bare `time.Now()` (require `.UTC()`) in `**/domain` and
  `**/infrastructure/repositories` only — feasible and low-noise *once those packages
  are clean*. A global rule is intentionally avoided: the persisted-vs-ephemeral
  distinction can't be decided syntactically.
