# Payment Method Catalog Phase 2 — Stage C Scoping

**Stage:** C — Mutability (per-tenant + country-pack overrides + admin UI)
**Plan:** `IMPLEMENTATION_PLAN.md` (this folder) · **Depends on:** Stage B (resolver read path) merged
**Status:** Scoping (not started) · **Prepared:** 2026-08-16

## Revision History
| Date | Change |
|------|--------|
| 2026-08-16 | Initial scoping — grounded in the existing fee-catalog write path + regulatory-profile admin endpoints. |

---

## Objective
Let an agency **customize its payment-method catalog** (add / disable / relabel / reorder) and let a platform admin set a country pack's methods — **all through the existing JSONB settings write paths and the customizations resolver from Stage B. No new CRUD table.** `GET /api/v1/payments/methods` continues to return the resolved L0→L1→L2 list, unchanged in shape.

## Key finding — the write paths already exist (mirror them)
Stage C is mostly "copy the fee-catalog pattern," not new infrastructure:

| Layer | Existing precedent (fee catalog) | Stage C (payment methods) |
|---|---|---|
| **L2 tenant** | `PUT /api/v1/tenants/current/lease-defaults/fee-catalog` → `TenantSettingsHandler.ReplaceFeeCatalog` (writes `TenantSettings.LeaseDefaults.FeeCatalog` JSONB); FE `FeeCatalogEditor.vue` in `AccountingSettings.vue` | **new** `PUT /api/v1/tenants/current/payment-method-catalog` → `ReplacePaymentMethodCatalog` (writes `TenantSettings.PaymentMethodCatalog`, the L2 field Stage B adds) |
| **L1 country pack** | `PUT /api/v1/system-admin/regulatory-profiles/:profileId` → `RegulatoryProfileHandler.UpdateRegulatoryProfile` (platform-admin; edits `config` JSONB incl. `defaults`) | **reuse as-is** — the pack's `defaults.payment_methods` is edited via the existing endpoint (Stage B seeds it) |

> **Naming:** the L2 field/endpoint is **`payment-method-catalog`**, deliberately distinct from the tenant's existing `/payment-methods` (billing instruments — a different concept).

---

## Work breakdown

### C1 — L2 write endpoint (BE)
`ReplacePaymentMethodCatalog` on `TenantSettingsHandler` + `PUT /tenants/current/payment-method-catalog`. Body = the tenant's override list (`[]customizations.PaymentMethodDef` from Stage B: code, labels, sort_order, settles_async, requires_fields, `enabled`). Full-replace semantics (like `ReplaceFeeCatalog`) — simplest, matches the editor's "save the whole list" UX. Validates codes are non-empty + unique; unknown codes are allowed (a tenant-specific method). Guard = the same permission the accounting-settings / fee-catalog PATCH uses (confirm + reuse; agency-admin scope).

### C2 — Cache invalidation (BE)
On write, invalidate the Stage-B per-tenant catalog cache — publish `customizations.cache.invalidate.payment_methods` (framework convention) or call the catalog's reload/evict for that tenant.

### C3 — L1 editing (platform admin) — mostly reuse
No new endpoint: `UpdateRegulatoryProfile` already writes `config`. Decide whether a **dedicated L1 payment-methods editor UI** is in scope or whether platform admins edit the raw pack config (recommend: **defer the L1 UI**; agency-facing L2 is the priority).

### C4 — FE editor component
`PaymentMethodCatalogEditor.vue` mirroring `FeeCatalogEditor.vue`: lists the resolved catalog with provenance (L0/L1 inherited vs L2 tenant), lets the agency toggle `enabled`, reorder (`sort_order`), relabel (en/fr), and add a custom method. "Reset to inherited" clears the L2 entry. Calls the C1 endpoint (extend `accountingSettingsApi.ts`).

### C5 — FE settings integration
Mount the editor in `AccountingSettings.vue` (features/settings) — the **Financial** logical group, next to the fee-catalog editor. Live L0→L1→L2 preview consistent with other dimensions.

### C6 — i18n
en + fr for all new labels/help text (`accountingSettings.json` namespace). org≠renter terminology rules apply.

### C7 — Catalog-based write validation (forced by decision #2)
Because agencies can add custom method codes, every place that validates a stored `payment_method` must accept the tenant's resolved catalog — not the static `domain.ValidPaymentMethods()` enum. Audit + switch enum-based validators to `catalog.IsValid(code, tenantCtx)`:
- `owner_disbursement_import_processor.go:558` (`domain.IsValidPaymentMethod`) — the Stage A bug site; give it the catalog like `renter_payment_import_processor.go` already has.
- `dto/payment_dto.go:259 ParsePaymentMethod` already uses `catalog.IsValid` (region-only today → tenant-aware after Stage B).
- Keep the Stage A drift-guard test (catalog codes ⊆ enum) for the *platform/pack* codes; custom *tenant* codes are validated against the resolved per-tenant set at write time, not the enum.
Write-time validation on the L2 editor: reject empty/duplicate codes; a custom code is allowed but flagged as tenant-specific.

---

## Resolved decisions (2026-08-16)
1. **Disable scope — YES to both.** A tenant may disable a country-pack (L1) method *and* a universal (L0) method (e.g. cash). No "required method" floor. (Implementation: L2 entry with `enabled:false` hides the code; the resolver filters it from `ListForTenant`.)
2. **Custom tenant methods — YES.** An agency may add a brand-new method code not in L0/L1. **This has a real validation consequence** (see C7 + Risks): enum-based validators — `domain.IsValidPaymentMethod`, used by the owner-disbursement CSV import (the Stage A bug) — would reject a tenant-custom code. So Stage C must move payment-method **write validation to the resolved per-tenant catalog** (`catalog.IsValid(code, tenantCtx)`) wherever a payment_method is validated, instead of the static enum. Otherwise a custom method is offered but rejected on use.
3. **L1 editing — existing regulatory-profile admin only.** No dedicated platform-admin payment-methods UI; platform admins edit the pack's `defaults.payment_methods` via the existing `PUT /system-admin/regulatory-profiles/:id`. (Deferred: a dedicated L1 editor.)
4. **Write route — tenant-settings endpoint only.** No financial `/payments/methods` write; the `route_config.go:148` `nil` POST stub is not wired (remove it or leave inert). All L2 writes go through `PUT /tenants/current/payment-method-catalog`.
5. **Authz — reuse.** Gate the L2 write with the **same permission the accounting-settings / fee-catalog write uses** (agency-admin scope) — no new `payment_methods:write` permission.

## Effort (rough)
- C1+C2 (BE L2 write + cache): ~0.75 day
- C7 (catalog-based write validation — audit + switch enum validators): ~0.5 day
- C4+C5+C6 (FE editor + settings + i18n): ~1.5 days
- C3 (L1) = existing admin, no new work; L1 UI deferred
- **Total in-scope: ~2.75 days**

## Risks
| Risk | Mitigation |
|---|---|
| Tenant-custom method code rejected by enum-based validators | **C7** — move payment-method write validation to the resolved per-tenant catalog (`catalog.IsValid(code, tenantCtx)`); the enum drift-guard covers only platform/pack codes. |
| Confusion with the tenant's billing `PaymentMethods` | Distinct naming (`payment-method-catalog`) + editor lives in Financial settings, not billing. |
| Disabling a method already used by historical payments | Disable hides it from the *dropdown* only; historical `rent_payments.payment_method` values still resolve a label from L0/L1 (unaffected). Document. |
| Full-replace L2 write clobbering concurrent edits | Same as fee-catalog today (last-write-wins); acceptable, or add an updated_at check. |
| Custom method with no `settles_async`/`requires_fields` guidance | Editor defaults `settles_async=false`, `requires_fields=[]`; agency can set them. |

## Out of scope (→ Stage D — DEFERRED)
Descriptor-driven FE input fields (`requires_fields` rendering). **Deferred (YAGNI, 2026-08-16):** cheque is intentionally specialized (OCR) and no non-cheque method declares `requires_fields`, so a generic renderer has no data source. See the impl plan's Stage D.

## Dependencies
- **Stage B must be merged** (the resolver, `TenantSettings.PaymentMethodCatalog` field, `customizations.PaymentMethodDef` type, cache).
- Authz decision (#5) touches the pending authz-engine evaluation.
