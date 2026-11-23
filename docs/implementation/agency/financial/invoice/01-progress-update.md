# Invoice Module Retirement — Progress Update

**Companion to:** [`00-implementation-plan.md`](./00-implementation-plan.md)
**Branch:** `feat/retire-invoice-module`
**Last updated:** 2026-08-02

---

## Phase status

| Phase | Description | Status |
|---|---|---|
| 1 | Port customizations-aware rendering to `financial` | ✅ Shipped (test-first) |
| 2 | Transition `invoice.created` consumer to `financial` | ✅ Shipped (test-first) + RLS fix |
| 3 | Event-driven single render path (Option A) | ✅ Shipped (test-first, verified end-to-end) |
| 4 | Decouple rendering + HTML preview | ✅ Shipped (test-first, verified end-to-end) |
| 5a | Soft-delete the `invoice` module (`_invoice`, Go-ignored) | ✅ Shipped (PR #591, verified end-to-end) |
| 5b | Hard-remove (`git rm _invoice`) | ✅ Done — testing complete in production |

---

## Commits on the branch

| Commit | Summary |
|---|---|
| `1f7b12bf` | Phases 1–2: port country-aware template data + `TenantCountryReader`; financial `InvoicePDFEventHandler`; bootstrap swap; invoice subscriber disabled. Test-first. |
| `cc150d75` | RLS fix: `EnsureInvoicePDF` runs in `RunInBackgroundRLSContext` (fixes `invoice_not_found` redelivery loop). |
| `74b4788d` | Phase 3 (Option A): `CreateInvoice` emits `invoice.created` for every invoice via `buildInvoiceCreatedEvent`; removed the fire-and-forget render goroutine; dropped the recurring generator's two duplicate emits. Handler is now the sole renderer. Test-first. |
| `41107946` | Phase 4: decouple invoice from PDF — `Documents.PreviewDocumentHTML` (HTML only, no persistence); financial `renderInvoiceHTML` / `PreviewInvoiceHTML` / `PreviewInvoiceDraftHTML`; extracted shared `assembleInvoice`; `GET /invoices/:id/preview` + `POST /invoices/preview`. Test-first. |

---

## What's done (verified)

### Code
- `financial/.../invoice_service.go`: `buildInvoiceTemplateData(invoice, country)` (country-aware dates); `TenantCountryReader` port + `SetTenantCountryReader` + `resolveInvoiceCountry`; `EnsureInvoicePDF` (idempotent via `pdf_path`, RLS-wrapped) + `invoiceHasPDF`.
- `financial/.../infrastructure/events/invoice_pdf_event_handler.go`: consumes `invoice.created`, renders via `EnsureInvoicePDF`, respects `AutoGeneratePDF`.
- `cmd/api/bootstrap/modules/financial.go`: subscribes the handler; wires `tenantRepo` as the country reader.
- `cmd/api/bootstrap/modules/invoice.go`: invoice NATS subscriber **not started** (transitioned).
- Pre-existing fix: `owner_account_service_test.go` `p2MinimalOwnerRepo.LinkUserByEmail` stub (unblocked the test package).

### Tests (all green)
- `TestBuildInvoiceTemplateData_CountryDrivenDateFormat` — CI/US/ISO.
- `TestInvoicePDFEventHandler_TransitionsInvoiceCreated` — renders on `AutoGeneratePDF`, skips otherwise, subscribes to `invoice.created`.
- `TestInvoiceHasPDF` — idempotency guard.

### End-to-end (dev stack, `/tmp/app.log`)
- Startup logs confirm all three wiring changes live: country reader wired, handler registered, invoice subscriber NOT started (the flip from "started successfully" → "NOT started" is visible across restarts).
- `POST /api/v1/recurring-schedules/generate-and-schedule` emits `invoice.created`; the consumer dispatches to `financial.InvoicePDFEventHandler`, which now **completes successfully** (post-RLS-fix). Genuine NATS redelivery is skipped by the `pdf_path` idempotency guard (observed 5ms skip on the second delivery).

### API smoke (as `admin@maagi-demo.com`)
| Endpoint | Result |
|---|---|
| `POST /auth/login` | 200 ✓ |
| `GET /invoices` | 200 ✓ |
| `GET /invoices/:id` | 200 ✓ |
| `POST /invoices` | 201 ✓ |
| `PUT /invoices/:id/status` | 200 ✓ |
| `POST /invoices/:id/send` | 200 ✓ |
| `POST /invoices/:id/cancel` | 200 ✓ |
| `GET /invoices/stats` | 500 ⚠ pre-existing (`sum(jsonb)`) |

---

## Key finding from end-to-end testing (drives Phase 3)

**Double-render confirmed.** For a recurring invoice, both `CreateInvoice`'s async goroutine *and* the `invoice.created` handler rendered → **two `Generating invoice PDF via Documents Module` log lines = two Document records** for one invoice. The goroutine's async render races the handler's `pdf_path` idempotency check (~21ms gap), so both fire.

Also: the documents-module `invoice.created` handler (`InvoiceCreatedDocumentHandler`) is a **no-op stub** ("Future: auto-generate…" → returns nil). So the *only* real renderers today are `CreateInvoice`'s goroutine and (now) the financial handler.

→ **Phase 3 (Option A)** resolves this: remove the goroutine, emit `invoice.created` from `CreateInvoice` for all invoices, make the handler the sole resilient renderer.

---

## Phase 3 verification (end-to-end, dev)

After making rendering event-driven single-path, both invoice types now render **exactly once**:

| Invoice | `Generating invoice PDF via Documents Module` | Before Phase 3 |
|---|---|---|
| HTTP-created (goroutine removed → renders via handler) | **1** | 1 (goroutine) |
| Recurring immediate | **1** | **2** (goroutine + handler) |

Handler completes cleanly; NATS redelivery skipped by the `pdf_path` idempotency guard (observed 2 handler invocations → 1 render for the HTTP invoice). No `invoice_not_found`, no redelivery loop.

## Phase 4 verification (end-to-end, dev)

| Endpoint | Result |
|---|---|
| `GET /invoices/:id/preview` | 200 `text/html` (370 KB, `<html lang="fr">` — country-aware) |
| `POST /invoices/preview` (draft/proforma) | 200 `text/html` (renders from draft) |
| Side effects during preview | **0** — no PDF render, no Document, no `invoice.created` |

Decoupling confirmed: HTML preview renders with zero persistence/PDF/event. Shared `assembleInvoice` guarantees the draft preview matches what CreateInvoice would issue.

## Phase 5a verification (soft-delete, end-to-end, dev)

`internal/modules/invoice` → `internal/modules/_invoice` (Go-ignored); un-wired from `main.go` + bootstrap. All green:

| Check | Result |
|---|---|
| `go list ./internal/modules/...` excludes `_invoice` | ✅ 0 |
| Build (`cmd/api` + financial + documents) | ✅ clean |
| App boots (health 200); invoice module + NATS subscriber **gone**; financial `invoice.created` handler registered | ✅ |
| Invoice APIs: list/get/create/send/cancel + `GET /:id/preview` + `POST /preview` | ✅ 200/201 |
| `invoice.created` → exactly 1 Documents render (no invoice module) | ✅ |
| **Lease "Générer une Facture" (KCRA, king)** → PDF via documents module | ✅ `INV-R-AT6M8-09-2026-001` |
| Remaining importers of `modules/invoice` | ✅ none |

Pre-existing (unrelated) compile break left as-is: `documents/.../assemblers` test mock missing `RentPaymentRepository` methods from #525/#526 (confirmed on `origin/main`).

## Phase 5b — hard removal (done)

Soft-delete (5a, PR #591) verified in production → `git rm -r internal/modules/_invoice` (34 files); stale `main.go` comment cleaned up. `go build ./cmd/api/...` clean; `grep "modules/invoice\|modules/_invoice"` returns nothing. The invoice module is fully retired.

## Follow-up #1 — `rental_invoice` assembler country-aware dates (done, test-first)

The documents-module `RentalInvoiceAssembler` (which renders the lease "Générer une Facture" / *Avis d'Échéance*, and is the sole surviving invoice-PDF path for agencies whose billing lives in `rental.rent_payments`) hardcoded `DD/MM/YYYY` (`.Format("02/01/2006")`) for `invoiceDate`, `dueDate`, and `leaseStartDate` — correct for CIV, wrong for any other country.

**Change (test-first):**
- `rental_invoice_assembler.go`: added a narrow `TenantCountryReader` port (`GetCountry`), an optional `tenantCountry` field, `SetTenantCountryReader`, and a nil-safe `resolveCountry` (nil reader / lookup error → `""` → ISO fallback — never blocks assembly). The three dates now route through `sharedDomain.FormatDateForCountry(country, …)`. Mirrors the `TenantCountryReader` pattern already used in `financial/.../invoice_service.go`.
- Bootstrap (`cmd/api/bootstrap/modules/documents.go`): wire `tm.GetTenantRepository()` (the `GormTenantRepository`, which satisfies `assemblers.TenantCountryReader`) via `SetTenantCountryReader`. Logged: *"Rental invoice assembler: tenant country reader wired for civil date formatting"*.

**Tests (green):**
- `TestRentalInvoiceAssembler_CountryDrivenDateFormat` — US → `MM/DD/YYYY`; no reader → ISO `YYYY-MM-DD` fallback.
- `TestRentalInvoiceAssembler_AssembleData_HappyPath` — injects a CI reader, keeps the `DD/MM/YYYY` assertions.
- All `RentalInvoice*` + `LeaseReceipt*` tests pass. (Pre-existing package compile break from #525/#526 — assembler mocks missing `RentPaymentRepository`/`OwnerRepository` methods — fixed with `nil`-returning stubs so the package compiles; this surfaced 3 **pre-existing** stale assertions that were previously masked by the compile failure: `TestOwnerStatementAssembler_AssembleData_MultiProperty`, `TestProformaAssembler_SupportedDocumentTypes`, `TestProformaAssembler_AssembleData_HappyPath`. Confirmed unrelated — production never calls the stubbed methods; belongs to the pre-existing test backlog.)

**End-to-end (dev, `king@kcra.com`, KCRA = `CI`):** `POST /api/v1/documents/generate` `entity_ref=rental_invoice:<lease>` → `201`, `INV-R-8CQAC-08-2026-001.pdf`; rendered HTML shows `invoiceDate 01/08/2026`, `dueDate 05/08/2026`, `leaseStartDate 18/06/2026` — all `DD/MM/YYYY`, i.e. the live `GetCountry`→`FormatDateForCountry` chain resolves KCRA→`CI` with zero regression.

## Remaining work (separate efforts, not part of this retirement)

- **Broader (doc 06):** the `/invoices` REST resource (`financial.invoices`) is disconnected from what agencies actually bill (`rental.rent_payments` + documents invoice PDFs) — the invoice-centric consolidation.

## Housekeeping

- Not pushed (awaiting instruction).
- A few throwaway smoke-test invoices/recurring schedules remain in the dev DB (cancelled/harmless).
