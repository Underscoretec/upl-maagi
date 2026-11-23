# Payment Method Catalog — Phase 2 (DB-backed)

**Date:** 2026-05-25
**Status:** ⚠️ **SUPERSEDED (2026-08-16) — do not implement as written.** This doc proposed a standalone `financial.payment_methods` DB table (+ RLS + sentinel UUID). The **delivered** design is **Option 2**: payment methods resolve through the customizations framework (L0 YAML → L1 country pack → L2 tenant settings), **no table**. **SHIPPED** — Stage A+B in #633, Stage C in #634. Authoritative design + status: `docs/proposals/customizations/01-framework-proposal.md` §"Payment Method Catalog Phase 2 alignment"; `docs/implementation/agency/payments/payment-method-catalog-phase-2/` (IMPLEMENTATION_PLAN + PROGRESS_TRACKER). Kept below for history only.
**Owner:** Engineering (backend)
**Prior phase:** `docs/implementation/agency/payments/payment-method-catalog/PLAN.md` (Phase 1 — YAML catalog, shipped)
**Original umbrella:** `docs/proposals/bug-fixes/bug-473-add-bank-deposit-payment-method.md` (Phases 1-6)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-25 | Initial draft. Phase 2 carve-out from the bug-473 umbrella, sized at 2.5-3 days. Adopts per-tenant column from day 1 (sentinel UUID for global defaults) so Phase 4 Settings UI becomes a pure UI layer with no schema churn. Caches the catalog in memory with a 5-minute TTL + NATS-driven invalidation hook reserved for Phase 4. |
| 2026-08-16 | **Superseded — this table-based design was NOT built.** Replaced by Option 2 (resolver, no `financial.payment_methods` table). Shipped: Stage A+B (#633), Stage C (#634); Stage D (descriptor-driven FE fields) + B1 (L0 slim) deferred. See the alignment section in `01-framework-proposal.md` and the impl folder. This doc retained for historical context. |

---

## Problem

The payment-method catalog lives in an embedded YAML file (Phase 1). That
shipped the "single source of truth" property but leaves three gaps:

1. **No tenant-specific catalog.** Every tenant sees the same global list.
   Agencies that want to disable a method they don't accept (e.g. "we don't
   take cheques") or rename one ("Mobile Money" → "Wave Plus") can't.
2. **No runtime mutability.** Adding a new method requires a code change,
   YAML edit, rebuild, redeploy. Even the platform admin can't add
   `apple_pay` without a release.
3. **No soft-delete / deprecation.** Historical payment records reference
   codes that may no longer be valid (`mtn_momo`, `other` from the legacy
   import). The catalog can't represent "this method exists for historical
   lookup but isn't in the dropdown anymore."

The Phase 4 Settings UI is the user-visible fix for all three. It cannot be
built until the catalog can take per-tenant + runtime writes — i.e. lives in
the database.

---

## In-scope

1. **Goose migration** creating `financial.payment_methods` table with
   tenant-aware shape (sentinel UUID for global defaults).
2. **Seed migration** populating the table from the existing YAML in a
   single transaction.
3. **Backfill migration** adding legacy enum strings (`mtn_momo`, `other`)
   as `is_active=false` so historical records render correctly.
4. **GORM repository** in the financial module's infrastructure layer.
5. **`PaymentMethodCatalog` refactored** to use the repository as the
   backing store, with an in-memory cache (5-min TTL, manual reload hook).
6. **RLS policy** following the project convention
   (`app.current_tenant()` + `FORCE ROW LEVEL SECURITY`), with a special
   read clause so callers see their tenant's overrides AND the global
   defaults.
7. **`settles_async` column** (matches the YAML field landed by the
   async-clearance proposal). If the async-clearance YAML change hasn't
   shipped by the time Phase 2 runs, this column ships defaulted to
   `false` and the field is populated for cheque/transfer/deposit by the
   seed migration.
8. **RLS table inventory updated**.

## Out of scope (deferred)

- **Admin endpoints to mutate the catalog** (`PATCH /api/v1/payments/methods/:code`,
  `POST /api/v1/payments/methods`). These are the foundation for the
  Phase 4 Settings UI but add ~1 day of work and aren't needed to unblock
  Phase 4 design. Captured as a follow-up "Phase 3" proposal.
- **Settings UI** (Phase 4 in the umbrella).
- **gRPC reconciliation** (Phase 6 in the umbrella).
- **Touching the YAML file**. It stays in the repo as the seed source for
  fresh installs. After Phase 2 ships, edits to the YAML have no runtime
  effect on existing tenants — they only affect what new tenants see at
  first launch. Documented in CHANGELOG.

---

## Data model

### `financial.payment_methods`

```sql
CREATE TABLE financial.payment_methods (
    code                TEXT        NOT NULL,
    tenant_id           UUID        NOT NULL,   -- '00000000-0000-0000-0000-000000000000' for global defaults
    label_en            TEXT        NOT NULL,
    label_fr            TEXT        NOT NULL,
    sort_order          INTEGER     NOT NULL DEFAULT 100,
    regions             JSONB       NOT NULL DEFAULT '[]'::jsonb,
    requires_fields     JSONB       NOT NULL DEFAULT '[]'::jsonb,
    settles_async       BOOLEAN     NOT NULL DEFAULT FALSE,
    is_active           BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, code)
);

CREATE INDEX idx_payment_methods_active ON financial.payment_methods(tenant_id, is_active);
```

**Primary key is `(tenant_id, code)`.** That lets a tenant define a
local override row with the same `code` as a global default. The
repository's read query merges both:

```sql
-- Resolution priority: tenant-specific row WINS over global default
SELECT DISTINCT ON (code) *
FROM financial.payment_methods
WHERE tenant_id IN (:caller_tenant_id, '00000000-0000-0000-0000-000000000000')
  AND is_active = TRUE
ORDER BY code, tenant_id = :caller_tenant_id DESC;
```

The `DISTINCT ON + ORDER BY` collapses to the tenant-specific row when
both exist, else the global default. Hidden behind `repo.ListForTenant`.

### RLS policy

Standard convention (see
`docs/implementation/security/dynamic-credentials/rls-table-inventory.md`
"Policy Convention" section), with one twist — the policy must let a
caller READ the global-default rows (tenant_id = sentinel) without
making them writable:

```sql
ALTER TABLE financial.payment_methods ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_methods FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON financial.payment_methods
    FOR ALL
    USING (
        tenant_id = app.current_tenant()
        OR tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    )
    WITH CHECK (tenant_id = app.current_tenant());
```

`USING` covers reads — caller sees their tenant rows + global defaults.
`WITH CHECK` covers writes — caller can only insert/update rows scoped to
their tenant. Global defaults can only be modified by maintenance
migrations (which run with elevated privileges) or by a future platform-
admin path that explicitly `SET ROLE`s to the table owner.

---

## Migrations

### `20260615000001_create_payment_methods_table.sql`

`CREATE TABLE` + indexes + RLS policy as above.

### `20260615000002_seed_payment_methods_from_yaml.sql`

```sql
-- +goose Up
INSERT INTO financial.payment_methods
  (code, tenant_id, label_en, label_fr, sort_order, regions, requires_fields, settles_async, is_active)
VALUES
  ('cash',          '00000000-0000-0000-0000-000000000000', 'Cash',          'Espèces',          10, '[]'::jsonb, '[]'::jsonb, FALSE, TRUE),
  ('bank_transfer', '00000000-0000-0000-0000-000000000000', 'Bank Transfer', 'Virement Bancaire', 20, '[]'::jsonb, '[]'::jsonb, TRUE,  TRUE),
  ('bank_deposit',  '00000000-0000-0000-0000-000000000000', 'Bank Deposit',  'Versement Bancaire', 30, '[]'::jsonb, '[]'::jsonb, TRUE,  TRUE),
  ('orange_money',  '00000000-0000-0000-0000-000000000000', 'Orange Money',  'Orange Money',     40, '["west_africa"]'::jsonb, '[]'::jsonb, FALSE, TRUE),
  ('moov_money',    '00000000-0000-0000-0000-000000000000', 'Moov Money',    'Moov Money',       50, '["west_africa"]'::jsonb, '[]'::jsonb, FALSE, TRUE),
  ('wave',          '00000000-0000-0000-0000-000000000000', 'Wave',          'Wave',             60, '["west_africa"]'::jsonb, '[]'::jsonb, FALSE, TRUE),
  ('mtn_momo',      '00000000-0000-0000-0000-000000000000', 'MTN MoMo',      'MTN MoMo',         70, '["west_africa"]'::jsonb, '[]'::jsonb, FALSE, TRUE),
  ('check',         '00000000-0000-0000-0000-000000000000', 'Check',         'Chèque',           80, '[]'::jsonb,
     '[{"name":"cheque_bank","type":"text","required":true},{"name":"cheque_number","type":"text","required":true},{"name":"cheque_scan_id","type":"file","required":false}]'::jsonb,
     TRUE,  TRUE),
  ('card',          '00000000-0000-0000-0000-000000000000', 'Card',          'Carte',            90, '[]'::jsonb, '[]'::jsonb, FALSE, TRUE),
  ('other',         '00000000-0000-0000-0000-000000000000', 'Other',         'Autre',           100, '[]'::jsonb, '[]'::jsonb, FALSE, TRUE)
ON CONFLICT (tenant_id, code) DO NOTHING;
```

Idempotent — `ON CONFLICT DO NOTHING` lets the migration re-run safely.

### `20260615000003_backfill_legacy_payment_method_enums.sql`

Adds any code observed in `rental.rent_payments.payment_method` that
isn't in the catalog, as `is_active=false`. Discovered by:

```sql
SELECT DISTINCT payment_method
FROM rental.rent_payments
WHERE payment_method IS NOT NULL
  AND payment_method NOT IN (SELECT code FROM financial.payment_methods);
```

Migration body inserts each discovered code with a placeholder label
(`"<code> (legacy)"` / same in FR) and `is_active=false`. Operators
won't see them in dropdowns; receipt rendering still resolves the label
via `Lookup`.

---

## Catalog refactor

### Interface — unchanged

```go
type PaymentMethodCatalog interface {
    Lookup(code string) (PaymentMethodDescriptor, bool)
    IsValid(code, regulatoryProfile string) bool
    ListForTenant(regulatoryProfile string) []PaymentMethodDescriptor
}
```

No call site needs to change. 10 call sites stay as they are.

### Implementation switch

`payment_method_catalog.go` gains a repository dependency and a cache:

```go
type DBPaymentMethodCatalog struct {
    repo     PaymentMethodRepository
    cache    *catalogCache
    cacheTTL time.Duration
}

func NewDBPaymentMethodCatalog(repo PaymentMethodRepository) *DBPaymentMethodCatalog {
    return &DBPaymentMethodCatalog{
        repo:     repo,
        cache:    newCatalogCache(),
        cacheTTL: 5 * time.Minute,
    }
}

// All three methods read from the cache; cache loads on miss + on
// explicit Reload() call.
```

The YAML-backed `PaymentMethodCatalog` (Phase 1) stays in the codebase
as a test helper — exposed via `NewYAMLPaymentMethodCatalog(yaml []byte)`
— so existing tests don't need a DB.

### Cache invalidation strategy

- **5-minute TTL** for the global default rows.
- **Per-tenant rows** cached keyed by `tenant_id`, same TTL.
- **Manual `Reload()` method** for tests + future admin endpoint
  cache-bust.
- **NATS event hook reserved for Phase 4** — when admin endpoints land,
  they emit `financial.payment_method.updated`; catalog subscribes and
  invalidates the affected tenant's cache entry. Out of scope for Phase 2
  (no admin endpoints yet, so no events to listen for).

Cache hit ratio target: >99% in production. Miss only on first request
per process per tenant per 5 minutes.

### Bootstrap

`cmd/api/bootstrap/modules/financial.go:215` switches from:

```go
m.paymentMethodCatalog, catalogErr = financialServices.NewPaymentMethodCatalog()
```

to:

```go
paymentMethodRepo := repositories.NewPaymentMethodRepository(m.db)
m.paymentMethodCatalog = financialServices.NewDBPaymentMethodCatalog(paymentMethodRepo)
```

The catalog still implements the same interface; all downstream wiring
is untouched.

---

## Migration safety

- **Phase 1 YAML must still load** for tests + fresh installs without DB
  data. The YAML loader is kept as the seed source the migration reads.
- **Bootstrap order**: migrations run before catalog construction
  (existing `GooseStartupCoordinator` guarantee). Cache lazy-loads on
  first call.
- **No downtime**: existing process keeps serving via YAML; the new
  binary swaps in DB-backed catalog on next deploy. The seed migration
  is idempotent.
- **Rollback path**: revert to the YAML-backed `PaymentMethodCatalog`
  constructor + run the migration `Down`. Cache contents are
  process-local so no stale state survives a restart.

---

## API surface

**Unchanged.** `GET /api/v1/payments/methods` (`payment_handler.go:704`
calls `catalog.ListForTenant(regulatoryProfile)`) returns the same DTO
with the same fields. FE store and components don't notice the swap.

The new `settles_async` field becomes visible in the response after the
async-clearance work lands; FE can ignore it until needed.

---

## Implementation plan

| Wave | Scope                                                                                                    | Effort  |
|------|----------------------------------------------------------------------------------------------------------|---------|
| 1    | Goose migrations (table + seed + backfill); RLS policy; inventory update                                  | 0.75 day |
| 2    | GORM model + repository + unit tests                                                                      | 0.5 day  |
| 3    | `DBPaymentMethodCatalog` + cache + `NewYAMLPaymentMethodCatalog` rename for test use                      | 0.75 day |
| 4    | Bootstrap wiring + integration test (catalog reads from real DB)                                          | 0.5 day  |
| 5    | Run full suite, verify no regressions in callers (payment_handler, lease_receipt_assembler, importers); manual smoke on `/payments/methods` | 0.5 day  |

**Total: 2.5-3 days.** Single-developer wave; no parallel fan-out
practical because each wave depends on the prior. Backend-only — zero FE
changes.

---

## Risks

| Risk | Mitigation |
|------|------------|
| Catalog hit on every payment record + every receipt render | 5-min cache, manual reload hook, >99% hit ratio target. Miss path is one SQL query returning ~10 rows. |
| RLS policy doesn't expose global defaults to non-owner caller | Test explicitly: log in as KCRA's `king@kcra.com`, call `/payments/methods`, assert all 10 default methods appear. Tenant + global rows in one query. |
| Sentinel UUID collision with real tenant | `00000000-0000-0000-0000-000000000000` is the all-zero UUID; no tenant could have that ID (UUID v4 generation excludes it; Goose seed for `tenant.tenants` uses real UUIDs). Reserve it in a `CHECK` constraint on `tenant.tenants.id` for extra safety (one-line migration). |
| Per-tenant column without admin endpoints means it can't be exercised end-to-end | Acceptable for Phase 2 — the schema is in place for Phase 4 to consume. Integration test injects a per-tenant override row via SQL fixture to prove the read path. |
| Phase 1 YAML drifts from the table over time | YAML stays as the fresh-install seed; CHANGELOG note tells contributors that runtime changes go through admin endpoints (Phase 3+) not the YAML. CI check (future) can diff the YAML against the seed migration. |

---

## Open questions

1. **Cache TTL of 5 minutes — too long?** Catalog changes are rare
   (platform-admin actions or tenant settings adjustments). 5 minutes is
   the cost of "an operator added a method and waited up to 5 minutes for
   it to show up." Comfortable trade. Reconsider if Phase 3 ships and
   admin edits become common.

2. **Should the seed migration also create per-tenant rows for existing
   tenants?** No — the resolution query already falls back to global
   defaults for any tenant without per-tenant rows. Per-tenant rows only
   appear when a tenant actively overrides a method.

3. **`is_active=false` rendering in receipts.** Today the receipt
   assembler calls `catalog.Lookup(code)` and uses the label. Should it
   visually flag inactive methods ("MTN MoMo (deprecated)")? Recommend
   no — historical receipts shouldn't carry that connotation. The label
   the payment was recorded under is the label that shows. Operators can
   see inactivity in the future Settings UI.

---

## Acceptance criteria

- [ ] `make build && make test-unit && make test-integration` pass.
- [ ] Goose migrations apply cleanly on fresh + existing DB.
- [ ] RLS inventory updated; `financial.payment_methods` policy follows
      the convention (`app.current_tenant()` + `FORCE`).
- [ ] `GET /api/v1/payments/methods` returns identical response for all
      existing tenants pre/post deployment (regression check).
- [ ] Cache hit ratio observable via existing Prometheus metrics
      (`payment_method_catalog_cache_hits_total`,
      `payment_method_catalog_cache_misses_total`).
- [ ] Sentinel UUID `00000000-…` reserved in `tenant.tenants.id`
      `CHECK` constraint.
- [ ] CHANGELOG entry: "Payment method catalog moved to database. YAML
      file remains as fresh-install seed; runtime changes will go through
      admin endpoints in a future release."
- [ ] No FE changes (Phase 4 is the FE work).
