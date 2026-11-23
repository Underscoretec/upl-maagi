# Payment Method Catalog — Phase 2 · Progress Tracker

**Plan:** `IMPLEMENTATION_PLAN.md` (this folder)
**Proposal / GAPS:** `docs/proposals/agency/payments/payment-method-catalog-phase-2/{README,GAPS}.md`
**Status:** **Stages A + B + C shipped & merged (A+B #633, C #634). Phase 2 complete for the shipped scope.** B1 (L0 slim) deferred (cosmetic); Stage D (descriptor-driven FE fields) deferred (YAGNI — see Stage D).
**Last code-verified:** 2026-08-16

## Revision History

| Date | Change |
|------|--------|
| 2026-05-25 | Initial tracker (Waves 1–5, all ⬜). |
| 2026-08-16 | **Rewrite** to Stages A–D; re-verified against code (nothing merged; `settles_async` now set in YAML but absent from DTO; enum↔YAML drift persists; FE cheque still hardcoded). |
| 2026-08-16 | **Stage A shipped** (enum↔catalog reconcile + `settles_async` DTO/FE). **Option 2** adopted — Stage B/C re-specced to the customizations resolver (no `financial.payment_methods` table); tables below updated. |
| 2026-08-16 | **Stage B done** — resolver-backed read path (L0 region-filtered YAML → L1 country pack `config.defaults.payment_methods` → L2 `TenantSettings.PaymentMethodCatalog`, merge-by-code + `Enabled`), shared `customizations.PaymentMethodDef`, seed migration, per-tenant cache + metrics, bootstrap adapter (no tenant→financial dep). Resolver kept in the financial module (plan B4 said tenant — corrected; see B4 note). Build/unit/integration re-verified independently. B1 (L0 slim) deferred. |
| 2026-08-16 | **Stage C done** — BE: L2 write endpoint + provenance read + cache invalidation + C7 catalog-based validation (build/unit/integration re-verified). FE: `PaymentMethodCatalogEditor.vue` (self-loading, toggle/relabel/reorder/add-custom/reset, save-diff) in `AccountingSettings.vue`; `paymentMethodCatalog` i18n (43/43 en/fr); 41 vitest tests; type-check + lint clean. L1 edited via existing regulatory-profile admin (decision #3). Only Stage D remains. |
| 2026-08-16 | **Stage D deferred (YAGNI)** — cheque fields are intentionally specialized (OCR); no non-cheque method has `requires_fields` today, so a generic renderer has no data source and "replacing" cheque would regress OCR. Phase 2 considered complete for the shipped scope (A, B, C). B1 (L0 slim) also deferred (cosmetic). |

## Status legend
⬜ Not started · 🟡 In progress · ✅ Done (merged, tests green) · ⚠️ Blocked · ➖ Skipped (justified)

---

## Code-verified snapshot (2026-08-16)

| Aspect | State | Evidence |
|---|---|---|
| Catalog source | Embedded YAML singleton, 10 methods | `payment_method_catalog.go:16`; `assets/payment-methods.yaml` |
| API | Read-only `GET /payments/methods`; `POST` is a `nil` route stub | `route_config.go:148` |
| Per-tenant | Region-only filter | `payment_method_catalog.go:175` |
| Bootstrap | Concrete `*PaymentMethodCatalog` via `NewPaymentMethodCatalog()` | `financial.go:242` |
| DB backing | None (no table/repo/migration) | — |
| enum↔YAML | Drift: enum has `crypto`, not `mtn_momo`/`other`; YAML has `mtn_momo`+`other`, not `crypto` | `payment.go:98/:507`; YAML |
| `settles_async` | Set in YAML (3 methods); **not in DTO** | YAML `:17/:24/:55`; `payment_method_response.go` (absent) |
| `requires_fields` | In DTO; FE hardcodes cheque inputs | `ChequePaymentFields.vue` (0 refs) |

---

## Stage A — Data correctness (no schema)

| # | Task | Status | Notes |
|---|------|--------|-------|
| A0 | `settles_async` populated in YAML (`bank_transfer`/`bank_deposit`/`check`) | ✅ | Already in data (post-Aug-9); not the result of this plan |
| A1 | Reconcile enum ↔ YAML drift + drift-guard test | ✅ | Added `mtn_momo`+`other` to enum + `ValidPaymentMethods()` (`payment.go`); kept `crypto` (FE renter-instruments feature). Fixes owner-disbursement import rejecting offered methods (`owner_disbursement_import_processor.go:558` uses `IsValidPaymentMethod`). Drift guard: `payment_method_catalog_drift_test.go` asserts every catalog code is a valid domain method; updated `payment_method_test.go` (count 9→11, `other` now valid). |
| A2 | Expose `settles_async` in the response DTO + FE type | ✅ | `PaymentMethodResponse.SettlesAsync` + `FromDescriptor` mapper; endpoint test asserts the field; FE `PaymentMethodDescriptor.settles_async` + store-test fixture. |

---

## Stage B — Resolver-backed read path (Option 2 — no new table)

| # | Task | Status | Notes |
|---|------|--------|-------|
| B1 | Slim L0 `payment-methods.yaml` to the universal set; retire the per-method `regions:` field | ⬜ | **deferred by design** — L0 kept full; L1 merges by code (dedup). Follow-up. |
| B2 | `CountryPackReader.GetPaymentMethodsForTenant` (+ NoOp + `postgres_country_pack_reader.go` reading `config.defaults.payment_methods`); **seed migration** `20260816140018_seed_payment_methods_country_pack.sql` (west_africa_default + cote_d_ivoire; nested `jsonb_set` for the missing-`defaults` case) | ✅ | verified in dev DB |
| B3 | `TenantSettings.PaymentMethodCatalog` (L2) on the `organizations.settings` JSONB struct | ✅ | distinct from the billing `PaymentMethods` |
| B4 | Merge + resolver — `MergePaymentMethodsByCode` (replace-by-code + `Enabled *bool`) + `customizations.PaymentMethodDef/Set` shared type; unit tests | ✅ | **resolver lives in `financial/application/services`** (not tenant) — financial owns the descriptor + defines its own ports; no tenant→financial dep |
| B5 | Catalog `ListForTenant(ctx, tenantID, regulatoryProfile)`→resolver; per-tenant TTL cache + `payment_method_catalog_cache_{hits,misses}_total`; DTO identical; `Lookup`/`IsValid` left L0-only (documented) | ✅ | |
| B6 | Bootstrap wire at `financial.go:242` (local adapter, no tenant import); integration tests — byte-identical no-override + L1 country-pack + L2 override; live smoke + `/metrics` | ✅ | build (incl. `cmd/api`) + unit + integration green (re-verified) |

---

## Stage C — Mutability: per-tenant + country-pack overrides + admin UI (no CRUD table) — DONE

| # | Task | Status | Notes |
|---|------|--------|-------|
| C1 | L2 write: `PUT /tenants/current/payment-method-catalog` → `ReplacePaymentMethodCatalog` (full-replace `TenantSettings.PaymentMethodCatalog`; rejects empty/dup codes; custom codes allowed) | ✅ | mirrors `ReplaceFeeCatalog`; reused authz guard (decision #5) |
| C1b | Provenance read: `GET /tenants/current/payment-method-catalog` → `ResolveWithProvenance` (full catalog incl. disabled; `source: default\|override\|custom`) — the editor's read | ✅ | new; distinct from `GET /payments/methods` (enabled-only) |
| C2 | Cache invalidation `InvalidateCacheForTenant` on successful write | ✅ | |
| C3 | L1 edited via existing `PUT /system-admin/regulatory-profiles/:id` | ✅ | decision #3 — no new endpoint/UI |
| C4 | FE `PaymentMethodCatalogEditor.vue` (self-loading; toggle/relabel/reorder/add-custom/reset-to-inherited; source badges; save-diff so untouched inherited methods keep inheriting) | ✅ | + `PaymentMethodAddForm.vue`, `paymentMethodCatalogApi.ts`, `paymentMethodCatalogDiff.ts`; 41 vitest tests |
| C5 | Mounted in `AccountingSettings.vue` (Financial group) | ✅ | |
| C6 | i18n `paymentMethodCatalog` namespace en+fr (43/43 parity); backend error codes → FE messages | ✅ | org≠renter respected |
| C7 | Catalog-based write validation — `owner_disbursement_import_processor` uses `catalog.IsValidForTenant` (L0→L1→L2), not the enum (decision #2 — custom codes accepted) | ✅ | closes the Stage-A validator-drift class |

---

## Stage D — Descriptor-driven FE fields — DEFERRED (YAGNI, 2026-08-16)

| # | Task | Status | Notes |
|---|------|--------|-------|
| D1 | Generic `requires_fields` renderer | ➖ | **Deferred.** `ChequePaymentFields.vue` is intentionally specialized (OCR cheque-scan + bank dropdown + confidence) — a generic renderer would regress it. And no non-cheque method declares `requires_fields` today (the Stage C add-custom editor collects code+labels only), so a generic renderer would have **no data source**. Revisit when a real 2nd method needs custom fields; then build `PaymentMethodFields.vue` + a method→component registry so cheque keeps its OCR escape hatch, and (if agencies should define fields) extend the Stage C editor to collect `requires_fields`. GAPS #6 stands as a known, intentional exception. |

---

## Agent coordination log

| # | Date | Wave/Stage | Status | Files touched | Tests | Result |
|---|------|-----------|--------|---------------|-------|--------|
| — | — | — | — | — | — | — |

## Open issues encountered during implementation

| # | Date | Stage | Issue | Resolution |
|---|------|-------|-------|------------|
| — | — | — | — | — |
