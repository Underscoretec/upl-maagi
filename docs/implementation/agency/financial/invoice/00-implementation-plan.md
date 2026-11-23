# Invoice Module Retirement & Event-Driven Rendering — Implementation Plan

**Status:** In progress — Phases 1–2 shipped (test-first, verified end-to-end); Phases 3–5 planned
**Owner:** Platform engineering
**Design origin:** [`docs/proposals/customizations/05-fee-calculation-engine.md`](../../../../proposals/customizations/05-fee-calculation-engine.md), [`06-invoice-centric-impact.md`](../../../../proposals/customizations/06-invoice-centric-impact.md), [`07-retire-invoice-module.md`](../../../../proposals/customizations/07-retire-invoice-module.md)
**Date:** 2026-08-02

---

## Executive Summary

**Goal:** retire the dead `internal/modules/invoice` module and, in doing so, put invoice PDF rendering on a clean, resilient, **event-driven** footing that is **decoupled from the invoice lifecycle** — so an invoice can be created without rendering, and a lightweight **HTML preview** (proforma) can be produced on demand without persisting anything.

**Why:** the `invoice` module is dead-as-entity (bootstrap wires `nil` repos; nothing constructs its `Invoice`); its only live role was rendering an invoice PDF on `invoice.created` via chromedp — a redundant second path alongside `CreateInvoice`'s own Documents-module render. See `06` for the full four-model analysis. The customizations-aware date/currency formatting it carried is the one capability worth preserving.

**Target architecture — invoice lifecycle ⊥ rendering, two render modes:**

```
Invoice (receivable/data)  ──emits──▶  invoice.created
   created/issued                          │
   independent of rendering    ┌───────────┴───────────────┐
                               ▼ event-driven, resilient    ▼ on-demand, ephemeral
                    PDF DOCUMENT (persisted)        HTML PREVIEW (not persisted)
                    Documents.GenerateDocument       Documents.RenderTemplateToHTML
                    → Document + pdf_path on invoice  → HTML returned inline (proforma / UI)
                               │                             │
                    shared: buildInvoiceTemplateData(invoice, country)  ← country-aware, single source
```

Principles: (1) invoice creation never renders inline; (2) rendering is a separate concern with a `format` mode — `pdf` (persisted Document, async/event) vs `html` (ephemeral preview, synchronous); (3) one country-aware template-data builder feeds both, so preview == issued; (4) different triggers per mode (event handler for PDF, on-demand endpoint for HTML).

The Documents module already exposes `RenderTemplateToHTML` / `RenderTemplateToPDF` and returns `HTMLPreview` from `GenerateDocument` — so this is wiring, not building a renderer.

---

## Phases

### Phase 1 — Port customizations-aware rendering to `financial` ✅ SHIPPED

Move the one capability worth keeping off the dead invoice module.

- `financial.InvoiceService.buildInvoiceTemplateData(invoice, country)` — dates via `sharedDomain.FormatDateForCountry` (CI `DD/MM/YYYY`, US `MM/DD/YYYY`, ISO fallback) instead of hardcoded ISO.
- Nil-safe `TenantCountryReader` port + `SetTenantCountryReader` + `resolveInvoiceCountry`; wired in bootstrap to `GormTenantRepository.GetCountry`.

**Test-first:** `TestBuildInvoiceTemplateData_CountryDrivenDateFormat` (RED: no country param → GREEN).

### Phase 2 — Transition the `invoice.created` consumer to `financial` ✅ SHIPPED

The event is **transitioned, not removed**.

- New `financial.InvoicePDFEventHandler` consumes `invoice.created` → `InvoiceService.EnsureInvoicePDF` (idempotent — skips when `pdf_path` already set).
- Bootstrap: financial subscribes the handler; the invoice module's NATS subscriber is **not started** (constructed + registered for one-line rollback).
- **RLS fix:** `EnsureInvoicePDF` runs inside `RunInBackgroundRLSContext` (event handlers run without tenant context; without this the lookup was RLS-filtered → `invoice_not_found` → NATS redelivery loop).

**Test-first:** `TestInvoicePDFEventHandler_TransitionsInvoiceCreated`, `TestInvoiceHasPDF` (RED → GREEN). Verified end-to-end in dev (`/tmp/app.log`): handler receives `invoice.created` and completes.

### Phase 3 — Event-driven single render path (Option A) ⏳ PLANNED

End-to-end testing revealed a **double-render**: `CreateInvoice`'s async goroutine AND the event handler both render → two Document records per recurring invoice (the goroutine's async write races the handler's idempotency check). Fix by making rendering purely event-driven and single-path.

1. `CreateInvoice`: **remove the async PDF goroutine**; emit `invoice.created` (with `AutoGeneratePDF`) to the outbox in-transaction, for **all** invoices (today only the recurring generator emits it).
2. `RecurringInvoiceGenerationService`: **drop its now-duplicate explicit `invoice.created` emit** — `CreateInvoice` owns emission.
3. The `invoice.created` handler becomes the **sole PDF renderer** — resilient via inbox idempotency + NATS retry + DLQ (replaces fire-and-forget goroutine).

**Test-first:** assert `CreateInvoice` enqueues exactly one `invoice.created` (with `AutoGeneratePDF`); assert recurring generation no longer double-emits; end-to-end: one Document per invoice (no duplicate).

### Phase 4 — Decouple rendering; add HTML preview ⏳ PLANNED

1. Introduce a render `format` mode: `pdf` (persisted Document) vs `html` (ephemeral preview).
2. `GET /api/v1/invoices/:id/preview` — renders **HTML only** via `Documents.RenderTemplateToHTML` + `buildInvoiceTemplateData`; returns inline; no Document, no event, no `pdf_path`. Country-aware.
3. `POST /api/v1/invoices/preview` — renders HTML from a **draft** invoice body **before** persistence (the true proforma primitive; nothing hits the DB).
4. (Optional) `?format=pdf` on the preview endpoint for on-demand PDF without re-issuing.

**Test-first:** preview returns HTML and persists nothing (no Document row, no event, invoice unchanged); draft preview requires no invoice id; HTML uses country-aware dates.

**Open decision:** ship both preview endpoints (recommended — (ii) is the proforma primitive) or only `GET /:id/preview` first.

### Phase 5 — Delete the `invoice` module ⏳ PLANNED (gated on Phases 3–4 verified)

Per `07`. Two-step for safety: **5a soft-delete** (reversible) then **5b hard-remove**.

**5a — soft-delete (this step):** un-wire (`main.go:275,301` + delete `cmd/api/bootstrap/modules/invoice.go`), then `git mv internal/modules/invoice internal/modules/_invoice` so Go excludes the tree (the `_` rule) while the code stays in the repo, one `git mv` from restoration. Keep `invoice.created`/`invoice.sent` events + `event_streams.json` bindings.

**Extensive test pass (all must pass before 5b):**
- `go build ./cmd/api/...` clean; financial + documents + events test suites green.
- App boots (air), health 200; startup logs show no invoice-module registration.
- Full invoice-API smoke (list/get/create/status/send/cancel + both preview endpoints).
- End-to-end (`/tmp/app.log`): `invoice.created` renders exactly one PDF (financial handler); HTML preview returns `text/html`.
- **Lease "Générer une Facture" still produces a PDF** (documents module + `rental_invoice` assembler — verified independent of the invoice module, but re-test the real user flow).
- `grep -rn "modules/invoice" internal cmd` returns nothing.

**5b — hard-remove:** `git rm -r internal/modules/_invoice` once 5a's test pass is green and signed off.

> **Finding (rendering paths):** the lease "Facture" is rendered by the **documents** module (`rental_invoice_assembler` + documents' own chromedp), *not* the `invoice` module — so retirement is safe for it. Separately, that assembler **hardcodes `02/01/2006` (DD/MM/YYYY)** dates (correct for CIV, not country-aware) — a follow-up to route through `FormatDateForCountry`, tracked outside this retirement.

---

## Test strategy

- **Unit (test-first, no DB):** template-data country formatting, handler dispatch/idempotency, emission-on-create, preview-renders-without-persisting. Use the existing testcontainers framework (`SetupTestDatabase`) only where a DB is genuinely needed.
- **End-to-end (dev stack, `/tmp/app.log`):** trigger `invoice.created` (via `POST /api/v1/recurring-schedules/generate-and-schedule`) and confirm exactly one render, handler success, no redelivery loop; hit the preview endpoint and confirm no Document/event side effects.
- **API smoke:** all invoice endpoints respond (list/get/create/status/send/cancel).

---

## Risks & rollback

| Risk | Mitigation |
|---|---|
| Phase 3 changes core invoice creation (removes inline render) | Emission is in-transaction with the invoice; the handler is resilient (retry/DLQ). Verify one-Document end-to-end before Phase 5. |
| HTTP-created invoices lose their PDF when the goroutine is removed | Covered — `CreateInvoice` now emits `invoice.created` for all invoices, so the handler renders them. |
| Event delivery mis-wired | Startup fails loud if `Subscribe` errors; verified handler receipt in `/tmp/app.log`. |
| Rollback | Invoice module subscriber is only *not started* (Phases 1–4) — re-enable its `Start` to restore the old path. Module deletion (Phase 5) is the point of no easy return; do it last. |

---

## Known pre-existing issues surfaced (out of scope; track separately)

- `GET /api/v1/invoices/stats` → 500 `sum(jsonb) does not exist` (`invoice_repository.go:253-255` sums JSONB money columns). Not in this work's diff.
- `p2MinimalOwnerRepo` test stub was missing `LinkUserByEmail` (blocked the financial test package build) — fixed here to unblock testing.

---

## Cross-references

- Design: `docs/proposals/customizations/05`, `06`, `07`.
- Progress: [`01-progress-update.md`](./01-progress-update.md).
