# Retire the `invoice` Module — PR-Ready Plan

**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Author:** Platform engineering
**Companion to:** [`06-invoice-centric-impact.md`](./06-invoice-centric-impact.md)
**Date:** 2026-08-01

---

## Revision History

| Date | Change |
|---|---|
| 2026-08-01 | Initial plan. Retire `internal/modules/invoice` — a dead-as-entity PDF-rendering island — by porting its one unique capability (customizations-aware invoice PDF) into the `financial` → Documents render path and removing the module + its `invoice.created` subscription. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Ready to implement (low-risk cleanup; independent of the invoice-centric decision in `06`)"). Evidence: legacy internal/modules/invoice/ removed, commit 75493613. Tracked in docs/BACKLOG.md §B. |

---

## Summary

`internal/modules/invoice` is a **rendering island**: nothing outside it imports it, its `Invoice` entity is never persisted (bootstrap wires `nil` repos), and its only runtime job is to subscribe to `invoice.created` and render a PDF with customizations awareness. `financial.Invoice` — the live invoice — already has its own Documents-module PDF path for HTTP-created invoices. This plan folds the one capability worth keeping into that path and deletes the module.

**Why now:** removes a second `Invoice` entity, a duplicate recurring-invoice stack, and World C from the four-model fragmentation — with no data migration. It is independent of whether MAAGI ever adopts the invoice-centric model (`06`).

---

## Current state (cited)

- **Dead as an entity:** `cmd/api/bootstrap/modules/invoice.go:140-141` sets `m.invoiceRepo = nil`, `m.templateRepo = nil` ("PDF handler can work with mock invoices"). `NewInvoice` (`invoice/domain/invoice.go:149`) has no caller outside the module.
- **Registered at:** `cmd/api/main.go:275` (`NewInvoiceModule()`) and `:301` (`Register(..., Priority: 12, "Invoice PDF Generation")`).
- **Live role only:** subscribes to `invoice.created`; `InvoicePDFEventHandler` builds an in-memory invoice and renders a chromedp PDF.
- **Unique capability:** customizations-aware render — `FormatDateForCountry`, currency, `Country` (`invoice/application/services/pdf_generator.go:46`; ports `invoice_service.go:15-41`).
- **`financial` already renders PDFs via Documents:** `financial/application/services/invoice_service.go:312 → generateInvoicePDF (:323) → documentService.GenerateDocument(DocumentType: documentsDomain.TypeInvoice)`. Used by the HTTP create path.
- **The one dependency to sever:** the recurring generator does **not** call `generateInvoicePDF`; it publishes `invoice.created` with `AutoGeneratePDF=true` (`recurring_invoice_generation_service.go:188-199, 508-519`) and relies on the invoice module to render.
- **No other live consumer of `invoice.created`:** the rental handler for it is commented out (`rental_event_handlers.go:277-282`).
- **Module size:** 25 Go files across `domain/application/infrastructure/presentation/interfaces/templates`.

---

## Plan

### Step 1 — Make the Documents render path customizations-aware

The capability lives in the invoice module; move it, don't rebuild it.

- In `financial/.../invoice_service.go`, extend `buildInvoiceTemplateData` (feeds `generateInvoicePDF`) so the template data carries **country-derived date formatting** (`sharedDomain.FormatDateForCountry`) and the resolved **currency**, matching what `invoice/.../pdf_generator.go:46` produces today.
- Ensure `financial.Invoice` (or its template data) exposes the tenant **country** — resolve it at render time via the same `TenantCountryReader`/`CurrencyResolver` ports the invoice module used (`invoice_service.go:19-41`). `financial.Invoice` has `ContractID`/`TenantID`; country resolves from the tenant.
- Confirm the Documents default invoice template renders the same fields (dates, currency, line items) the chromedp template did. If the Documents template is missing anything the CIV invoice needs, add it there.

**Acceptance:** an HTTP-created financial invoice for a CIV tenant renders with `DD/MM/YYYY` dates and XOF currency — i.e. no regression vs. the chromedp output — with zero involvement from the invoice module.

### Step 2 — Route the recurring path through the Documents render

- In `recurring_invoice_generation_service.go`, replace the reliance on `invoice.created → invoice module` with a direct call to the financial `generateInvoicePDF` (Documents path) after the invoice is persisted — the same path the HTTP create flow already uses.
- Keep emitting `invoice.created` **only if** another subscriber needs it (none today). Otherwise stop emitting it, or downgrade it to an audit-only event with no PDF side effect.

**Acceptance:** a recurring-generated invoice produces its PDF via Documents, verified for a CIV tenant, with the invoice module unregistered.

### Step 3 — Remove the module

- Delete the registration: `cmd/api/main.go:275` (`invoiceModule := ...`) and `:301` (`Register(invoiceModule, ...)`).
- Delete `cmd/api/bootstrap/modules/invoice.go`.
- Delete `internal/modules/invoice/` (25 files).
- Remove the `invoice.created → invoice module` subscription wiring (the `NATSInvoiceEventSubscriber` + `InvoicePDFEventHandler` setup at `bootstrap/modules/invoice.go:237-262`).
- Grep for stragglers: `grep -rn "modules/invoice" internal cmd` should return nothing after deletion. The `shared/events/invoice_events.go` event type stays (financial emits/uses it); only the invoice-module *consumer* goes.

**Acceptance:** `go build ./...` clean; no dangling imports of `modules/invoice`.

### Step 4 — Verify + clean up

- Run `go build ./...` and the financial + documents test suites.
- Manually verify (or add a test): HTTP-created and recurring-generated invoices both produce a correct customizations-aware PDF for a CIV tenant.
- Note the removed duplicate recurring stack: `invoice/.../recurring_invoice_integration_service.go` (uninstantiated) goes with the module — record it in the PR so reviewers know the `financial` recurring generator is now the sole one.

---

## Risk & mitigation

| Risk | Likelihood | Mitigation |
|---|---|---|
| Recurring invoices lose their PDF after the module is removed | Medium | Step 2 must land + be verified **before** Step 3. Gate deletion on the recurring-path PDF working via Documents. |
| CIV date/currency formatting regresses in the PDF | Medium | Step 1 acceptance test pins `DD/MM/YYYY` + XOF; port the exact `FormatDateForCountry` call. |
| A hidden consumer of `invoice.created` exists | Low | Grep confirmed only the invoice module + a commented-out rental handler. Re-grep at implementation time. |
| Documents default invoice template lacks a field the chromedp template had | Low–Medium | Diff the two templates in Step 1; add missing fields to the Documents template. |

**Rollback:** the module is self-contained and event-driven; re-registering it in `main.go` and restoring the subscription reinstates the old render path if a gap is found post-merge. No data implications either way.

---

## Sequencing

- **Independent of `05`/`06`.** Can ship immediately as its own PR.
- Steps 1–2 (port render + reroute recurring) in one PR; Step 3 (delete) can be the same PR once Step 2 is verified, or a fast follow to keep the diff reviewable.
- Recommended: **one PR** — port + reroute + delete, with the acceptance tests in Step 1/2, so the module and its duplicate stack leave the tree together.

---

## Cross-references

- **[`06-invoice-centric-impact.md`](./06-invoice-centric-impact.md)** — why this is the low-risk, separable half of the invoice-centric question.
- **[`05-fee-calculation-engine.md`](./05-fee-calculation-engine.md)** §"Impact A" — flagged porting the customizations-awareness off the dead `invoice.Invoice`; this plan is that port.
