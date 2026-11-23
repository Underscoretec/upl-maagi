# Payment-method catalog — code-verified gaps

**Status:** Reference (code-verified 2026-08-09). Companion to [`README.md`](./README.md) (the Phase 2 proposal).
**Why this exists:** the catalog is often assumed "implemented". It is — but only **Phase 1 (embedded YAML, read-only)**. This records exactly what ships vs. what is still a gap, grounded in `file:line`.

## Revision History

| Date | Change |
|------|--------|
| 2026-08-09 | Initial code-verified gaps writeup (Phase 1 live; Phase 2 unstarted; plus 3 drift/data gaps). |
| 2026-08-16 | Phase 2 shipped via **Option 2** (resolver, not table): Stage A (enum/DTO), Stage B (L0→L1→L2 resolver read path), Stage C (per-tenant/country-pack overrides + editor). Gaps #1–#5 closed; #4 by Stage A; #5 (settles_async) exposed in the DTO. **#6 deferred (YAGNI)** — see the annotation on #6. B1 (L0 slim) deferred (cosmetic). |

## What EXISTS today (Phase 1 — embedded YAML, read-only)

- **Source is a static embedded YAML**, loaded once into an in-memory singleton — not a DB, not per-tenant.
  - `configs/financial/payment-methods.yaml` (10 methods) + embedded copy via `//go:embed` at `internal/modules/financial/application/services/payment_method_catalog.go:16-17`; parsed in `LoadFromYAML` (`:114-135`).
- **Read API only:** `GET /api/v1/payments/methods` → `ListPaymentMethods` (`payment_handler.go:666-714`), route `financial_routes.go:137` (`financial:read`). DTO `payment_method_response.go:16-43`.
- **"Per-tenant" is really per-region:** `ListForTenant(regulatoryProfile)` filters by `tenant.Settings.RegulatoryProfile` (`payment_method_catalog.go:68-83`) — every tenant in the same profile sees an identical list.
- **FE consumes it data-driven:** Pinia store `stores/paymentMethods.ts` → dropdowns in `RecordPaymentModal.vue` / `RecordDisbursementModal.vue`; label util `utils/paymentMethod.ts`.

## GAPS vs. a DB-backed / customizable Phase 2

1. **No DB backing** — no `financial.payment_methods` table/migration, no repository, no `DBPaymentMethodCatalog`. The migrations named in the proposal do not exist. Catalog is YAML/in-memory only.
2. **No runtime mutability / no CRUD** — only `GET /methods` exists. The `POST /payments/methods` at `route_config.go:148` is a **nil, unwired stub** (no backing route). No create/update/disable handlers, no admin UI. (`RenterPaymentMethodsView.vue` is a renter's saved-instruments screen, not catalog management.)
3. **No true per-tenant overrides / no soft-delete** — region-only filtering; a tenant cannot rename or disable a method for itself; no `is_active`.
4. **Two sources of truth that have drifted** — the Go domain enum `PaymentMethod` (`payment.go:92-100`, `ValidPaymentMethods()` `:500-511`) duplicates the method set as compile-time constants and disagrees with the YAML: `crypto` is in the enum only; `mtn_momo` + `other` are in the YAML only. (The FE fallback map also lists `crypto`, which the endpoint never returns.)

## Other gaps found (not strictly "Phase 2")

5. **`settles_async` coded but never set in data** — the field + `IsSynchronousMethod` exist (`payment_method_catalog.go:49,:161`), but no YAML entry sets `settles_async: true`, so **every method resolves synchronous**; also absent from the response DTO.
6. **`requires_fields` shipped but ignored by the FE** — defined (`payment-methods.yaml:53-56`) and carried in the DTO/type, but `ChequePaymentFields.vue` **hardcodes** the cheque inputs instead of rendering from the descriptor. **Status (2026-08-16): known, intentional exception — Stage D DEFERRED (YAGNI).** `ChequePaymentFields` is deliberately specialized (OCR cheque-scan + bank dropdown), which a generic renderer can't express, and no non-cheque method declares `requires_fields`, so a generic renderer has no data source. Revisit when a real 2nd method needs custom fields (generic `PaymentMethodFields.vue` + method→component registry so cheque keeps its OCR escape hatch). See the impl plan's Stage D.
7. **i18n limited to fixed `label_en`/`label_fr` columns** — adding a locale requires a schema change.

## Suggested sequencing

- **Phase 2a (data correctness, cheap, no schema):** reconcile the domain enum ↔ YAML drift (#4); populate `settles_async` in the YAML + expose it in the DTO (#5).
- **Phase 2b (DB-backed, the proposal):** table + repository + `DBPaymentMethodCatalog` behind the existing interface (#1); per-tenant `is_active`/overrides (#3); CRUD + admin UI (#2).
- **Phase 4 (descriptor-driven fields):** render method-specific inputs from `requires_fields` (#6).
