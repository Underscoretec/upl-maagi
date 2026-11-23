# Payment Method Catalog — Phase 2 · Implementation Plan

**Proposal:** `docs/proposals/agency/payments/payment-method-catalog-phase-2/README.md`
**Code-verified gaps:** `docs/proposals/agency/payments/payment-method-catalog-phase-2/GAPS.md`
**Progress:** `PROGRESS_TRACKER.md` (this folder)
**Status:** **Stages A + B + C shipped** (merged: A+B in #633, C in #634). B1 (L0 slim) + Stage D deferred. Phase 2 complete for the shipped scope.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-25 | Initial DB-backed plan (Waves 1–5). |
| 2026-08-16 | **Rewrite.** Re-sequenced to Stages A–D per code-verified GAPS; corrected `tenant.tenants`→`tenant.organizations`; refreshed `file:line` refs (`financial.go:242`, catalog `:16/:175`); migration stamps to today's UTC; added Stage A (data correctness) + Stage C (mutability/UI) + Stage D (descriptor fields); noted `settles_async` now populated in YAML but still absent from the DTO. |
| 2026-08-16 | **Option 2 — payment methods folded into the customizations resolver.** Stage B/C re-specced to resolve via `ConfigResolver[T]` (a `PaymentMethodResolver` mirroring `FeeCatalogResolver`; L0 default → L1 country pack `config.payment_methods` → L2 tenant `settings.payment_methods`, merge-by-code + `enabled` flag) — **dropping the standalone `financial.payment_methods` table, RLS, repository, and sentinel UUID**. Regional methods move into the country pack; the per-method `regions:` field is retired. API shape unchanged. Stage A shipped. Framework doc updated: `docs/proposals/customizations/01-framework-proposal.md`. |
| 2026-08-16 | **Stages B + C shipped; Stage D deferred (YAGNI).** B = resolver read path; C = per-tenant/country-pack overrides + editor. D deferred (cheque intentionally specialized for OCR; no non-cheque method has `requires_fields`, so a generic renderer has no data source). Phase 2 complete for the shipped scope. |

---

## Current state (code-verified 2026-08-16)

Phase 1 is live and **read-only, embedded-YAML, per-region** — not DB-backed, not per-tenant, not mutable at runtime.

- Catalog = `//go:embed assets/payment-methods.yaml` singleton — `payment_method_catalog.go:16`; 10 methods (`cash, bank_transfer, bank_deposit, orange_money, moov_money, wave, mtn_momo, check, card, other`).
- Read API only: `GET /api/v1/payments/methods` (`financial:read`); the `POST /payments/methods` in the route manifest (`internal/shared/presentation/middleware/route_config.go:148`) is a **`nil`, unwired stub**.
- `ListForTenant(regulatoryProfile)` filters by region only — `payment_method_catalog.go:175`.
- Bootstrap wires the concrete `*PaymentMethodCatalog` via `NewPaymentMethodCatalog()` — `cmd/api/bootstrap/modules/financial.go:242` (field `:136`, handler `:678`).

**Verified gaps** (full detail in GAPS.md):
1. No DB table / repository / migration.
2. No CRUD / runtime mutability (POST stub is unwired).
3. No per-tenant overrides, no `is_active` / soft-delete (region-only).
4. **Enum ↔ YAML drift:** domain enum has `crypto` (`payment.go:98`, in `ValidPaymentMethods()` `:507`) but not `mtn_momo`/`other`; YAML has `mtn_momo`+`other` but not `crypto`.
5. **`settles_async`:** now **populated** in YAML (`bank_transfer`, `bank_deposit`, `check`) — changed since the Aug-9 GAPS — but still **absent from the response DTO** (`payment_method_response.go` omits it), so the FE never sees it.
6. `requires_fields` is carried in the DTO but the FE **hardcodes** cheque inputs (`ChequePaymentFields.vue` has zero `requires_fields` refs).
7. i18n limited to fixed `label_en`/`label_fr` columns.

---

## Scope & sequencing

Four stages, smallest/cheapest first. Stage A ships value with no schema; B/C/D each build on the prior.

| Stage | Theme | Gaps closed | Schema? | Est. |
|---|---|---|---|---|
| **A** | Data correctness | #4, #5 | No | ~0.5 day |
| **B** | Resolver-backed read path (L0→L1→L2, **no new table**) | #1, #3 (read) | seed-only (country-pack JSONB) | ~2 days |
| **C** | Mutability — per-tenant + country-pack overrides + admin UI | #2, #3 (write), #7 | none (JSONB) | ~3 days |
| **D** | Descriptor-driven FE fields | #6 | No | **deferred (YAGNI)** — see Stage D |

**Non-goals (this plan):** removing the embedded YAML (it stays as the **L0 platform default**); a standalone `financial.payment_methods` table (Option 2 uses the resolver over existing JSONB — see the framework alignment doc); changing the `GET /payments/methods` response contract in Stage B (Stage A adds one field; C/D extend deliberately).

**Conventions to honour** (project memory): RLS via `app.current_tenant()` + `FORCE` (`feedback_rls_policy_convention`); Goose plain-SQL, no `DO $$`, **today's** UTC timestamp, rebuild binary (`feedback_goose_migrations`, `feedback_migration_timestamps_actual_date`); apply via Goose not `psql <` (`feedback_apply_via_goose`); no action-verb URLs — state changes via `PATCH /resource/:id` (`feedback_api_no_action_verbs`); reuse endpoints before adding (`feedback_reuse_endpoints_before_adding`); tenant table is **`tenant.organizations`** (`feedback_tenant_table_is_organizations`).

---

## Stage A — Data correctness (no schema)

Cheap, independently shippable, no DB. Removes the two-sources-of-truth footguns before we DB-back anything.

### A1 — Reconcile the enum ↔ YAML drift (#4)
Decide the canonical set and make the enum + YAML agree. Recommended: **YAML is canonical for the catalog; the enum is validation-only.** Options:
- Add `mtn_momo` + `other` to the domain enum + `ValidPaymentMethods()` (`payment.go:92-100`,`:500-511`); either add `crypto` to the YAML or drop `PaymentMethodCrypto` if unused. Grep every `PaymentMethod*` const consumer before removing.
- Add a source-grep test asserting the enum set == YAML `code:` set (fails loudly on future drift) — mirrors the "pin the contract with a test" pattern.

### A2 — Expose `settles_async` in the response DTO (#5)
`settles_async` is set in YAML + carried on the descriptor (`payment_method_catalog.go:49`) but dropped at the DTO boundary. Add `SettlesAsync bool json:"settles_async"` to `payment_method_response.go` (+ the mapper) and to the FE type/store. Snapshot-test the endpoint so the new field is intentional, not accidental.

**Exit:** enum≡YAML (test-guarded); `GET /payments/methods` returns `settles_async`; FE type updated; `make build && make test-unit`.

---

## Stage B — Resolver-backed read path (Option 2 — no new table)

Payment methods become a customization dimension resolved through
`internal/shared/customizations.Resolve[T]`, exactly like `fee_catalog`. **No
`financial.payment_methods` table, no bespoke RLS, no repository.** Resolution:
**L0** platform default → **L1** country pack (`regulatory_profiles.config.payment_methods`)
→ **L2** tenant (`organizations.settings.payment_methods`), merged by `code`.
`GET /payments/methods` shape unchanged (incl. the Stage-A `settles_async`).
See `docs/proposals/customizations/01-framework-proposal.md §"Payment Method Catalog Phase 2 alignment"`.

### B1 — L0 platform default
Keep the embedded `payment-methods.yaml` as the L0 floor, but reduce it to the
**region-agnostic universal set** (`cash, bank_transfer, bank_deposit, card, check, other`).
Move the regional methods (`orange_money, moov_money, wave, mtn_momo`) out of L0.
**Retire the per-method `regions:` field** — region-specificity now lives in L1.

### B2 — L1 country pack
Add `GetPaymentMethodsForTenant(ctx, tenantID) ([]PaymentMethodDescriptor, error)`
to `CountryPackReader` (`fee_catalog_resolver.go` — the interface already says
"Future PRs add … same shape per method") + its `NoOpCountryPackReader` and
`postgres_country_pack_reader.go` impl (reads `config.payment_methods` JSONB).
**Seed migration** (JSONB `UPDATE`, no schema change): populate
`west_africa` (and `cote_d_ivoire`) `config.payment_methods` with the regional
methods. Timestamp `date -u +%Y%m%d%H%M%S`.

### B3 — L2 tenant override
Read `TenantSettings.payment_methods` (add the field to the `TenantSettings`
struct + `organizations.settings` JSONB — same place `LeaseDefaults.FeeCatalog`
lives). Empty → layer contributes nothing.

### B4 — `PaymentMethodResolver` + merge
New `internal/modules/tenant/application/resolvers/payment_method_resolver.go`,
mirroring `FeeCatalogResolver`: `Initial` = L0 default, `Layers` = [l1FromPack, l2FromTenant],
`Merge` = `MergePaymentMethodsByCode`. Merge is by `code` (replace) **plus an
`Enabled` flag** so a later layer can hide an earlier method (`enabled:false`);
the resolver's consumer returns only enabled entries, sorted by `sort_order`.

### B5 — Catalog service uses the resolver
`ListForTenant` calls the resolver (needs `tenantID`/ctx) instead of region-filtering
the YAML; `Lookup`/`IsValid` use the L0 (+L1 where a pack is in scope) merged set.
Keep the in-memory cache + `payment_method_catalog_cache_{hits,misses}_total` metrics.
`GET /payments/methods` DTO identical.

### B6 — Bootstrap + verify
Wire the resolver at `financial.go:242` (inject the `CountryPackReader` already
built for fee catalog). Integration test: `GET /payments/methods` byte-identical
pre/post for a tenant with no overrides; then a west_africa tenant sees the L1
regional methods. Full suite + caller regression smoke (record payment / receipt / CSV import).

**Exit:** methods resolve L0→L1→L2; region methods come from the country pack (not `regions:`); endpoint unchanged; cache observable; no FE change beyond Stage A.

---

## Stage C — Mutability: per-tenant + country-pack overrides + admin UI

The customizability payoff — all via the **existing JSONB settings write paths**, no new CRUD table.

- **L2 per-tenant overrides:** write `payment_methods` into `organizations.settings` through the existing tenant-settings update path (the same one that persists `LeaseDefaults.FeeCatalog`). An agency can add / disable (`enabled:false`) / relabel / reorder a method for its tenant only. If a dedicated endpoint is wanted, `POST/PATCH /api/v1/payments/methods` (wiring the `route_config.go:148` `nil` stub) is a thin wrapper over tenant settings — **PATCH-on-action** (enable/disable via `enabled` in the payload, no verb URLs); guard with a catalog-admin permission (decide against the authz-engine eval).
- **L1 country-pack methods:** platform-admin edits `regulatory_profiles.config.payment_methods` (regulatory-profile admin path / migration) — same governance as fee catalog.
- **Cache invalidation:** on write, publish `customizations.cache.invalidate.payment_methods` (the framework convention) / `Reload`.
- **Admin UI:** Settings → Payment methods in the **Financial** logical group, next to the fee-catalog editor — resolves L0→L1→L2 with live preview, i18n en+fr, consistent with every other dimension (proposal `04-agency-settings-ux.md`).
- **i18n (#7):** `label_en`/`label_fr` cap locales; a 3rd locale would move labels to a `jsonb` map — flagged, out of scope.

**Exit:** an agency admin can add/disable/relabel a method for their tenant only (L2); other tenants unaffected; country-pack methods (L1) editable by platform admin; `GET` shape unchanged.

---

## Stage D — Descriptor-driven FE fields (#6) — DEFERRED (YAGNI, 2026-08-16)

Original idea: render method inputs from `requires_fields`, replacing the hardcoded `ChequePaymentFields.vue`.

**Deferred**, because two things surfaced on inspection:
1. `ChequePaymentFields.vue` is **intentionally specialized** — OCR cheque-scan (auto-extract bank/number with confidence), a bank dropdown + "Other", not just text/file inputs. A generic `requires_fields` renderer can't express that; "replacing" it would **regress the OCR UX**.
2. **No non-cheque method declares `requires_fields`** today, and the Stage C add-custom editor collects code+labels only — so a generic renderer would have **no data source**. Building it now is speculative.

**When to revisit:** a real second method needs custom fields. Then: build a generic `PaymentMethodFields.vue` (text/number/file/select from `requires_fields`) **plus a method→component registry** so `check` keeps its specialized OCR component (escape hatch); optionally extend the Stage C editor to let agencies define `requires_fields` on custom methods (end-to-end). GAPS #6 remains a known, intentional exception until then.

---

## Risks

| Risk | Mitigation |
|---|---|
| Endpoint shape drifts during the L0→resolver swap | Pre/post byte-identical snapshot of `GET /payments/methods` (B6). |
| L0 slimming (moving regional methods to L1) hides a method during rollout | Land the L1 country-pack seed (B2) **before/with** the L0 slim (B1); a tenant with a west_africa pack must still see orange_money/wave/etc. Integration test covers it. |
| `Lookup`/`IsValid` lack tenant context (used in receipt rendering) | Consult the L0 (+L1 when in scope) set; preserve Phase-1 behavior; document the limitation. Same constraint as the old plan. |
| Merge can't hide an L0 method | Merge carries an `Enabled` flag; consumer filters `enabled:false`. |
| Cache stale after a Stage-C write | `customizations.cache.invalidate.payment_methods` on write + TTL backstop. |
| Enum reconciliation (A1) — **done**; guarded | Drift-guard test asserts every catalog code is a valid domain method. |
| Migration stamp drift | Use `date -u +%Y%m%d%H%M%S` for the B2 seed migration. |

---

## Acceptance criteria

- [x] **A:** enum≡catalog (drift-guard test); `settles_async` in the DTO + FE type. *(shipped)*
- [ ] **B:** payment methods resolve L0→L1→L2 via a `PaymentMethodResolver` (no `financial.payment_methods` table); regional methods sourced from the country pack (`config.payment_methods`), `regions:` retired; cache + metrics; `GET /payments/methods` unchanged (± Stage-A field); no FE change beyond A.
- [ ] **C:** per-tenant overrides via `organizations.settings.payment_methods` (enable/disable/relabel/reorder); country-pack methods (L1) platform-admin editable; admin UI (en+fr) in the Financial group; `GET` shape unchanged.
- [ ] **D:** cheque + future methods render inputs from `requires_fields`.
- [ ] `make build && make test-unit && make test-integration && make lint` green per stage.
