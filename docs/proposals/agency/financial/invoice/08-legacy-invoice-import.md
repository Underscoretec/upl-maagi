# Legacy Invoice Import — Proposal

**Status:** Partially shipped — code-verified 2026-08-08. Phases 0/A/B/C/D shipped (legacy-invoice model, `UpsertLegacyInvoice`, standalone Invoices import, inline invoice block on the renter-payment processor); Phase E (reconciliation) partial. Prior header ("no code written") was stale.
**Branch:** (to be created off `feat/invoice-projection`)
**Builds on:** [`05-invoice-first-target-model.md`](./05-invoice-first-target-model.md) §4 ("Legacy import — two profiles, one target") and §6 Phase 4; [`06-invoice-domain-model.md`](./06-invoice-domain-model.md); [`07-go-forward-generation.md`](./07-go-forward-generation.md) (which deferred the legacy backfill to "a separate phase" — this is that phase, scoped to the *import* path). Rules: `docs/proposals/customizations/`.

---

## Revision History

| Date | Change | Author |
|---|---|---|
| 2026-08-05 | Initial proposal. Scopes legacy-invoice creation during the payment-import phase (Profile 2 from `05` §4) plus a standalone Invoices import activity, with a per-import legacy-invoice-id policy (preserve as-is vs regenerate). Grounded in a full survey of the current import + invoice-first code. | Platform engineering |
| 2026-08-05 | Decision resolved (agency): `invoice_number` uniqueness is **per-tenant** (`UNIQUE (tenant_id, invoice_number)`), not global — a standalone correctness fix that also benefits go-forward. §5.1 + §11 #2 updated. | Platform engineering |
| 2026-08-05 | Added **sample records** for the standalone Invoices activity and the inline payment-file invoice block (§8.1/§8.2). Adopted **tenant-configurable invoice numbering** (framework `numbering_schemes` `document_type='invoice'` + `NumberingSchemeResolver` + `InvoiceFactory`, mirroring lease numbering; supersedes `generateInvoiceNumber()`) — §6.3. | Platform engineering |
| 2026-08-05 | Added **§8.3 field-reference tables** (standalone template, inline invoice block, import-job options) with `M`/`C`/`O`/`D` requirement per field, following `BULK_IMPORT_FIELD_REFERENCE.md`. | Platform engineering |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (said "no code written"). Phases 0/A/B/C/D are shipped; Phase E (reconciliation) partial. Doc relocated from `docs/implementation/agency/financial/invoice/` to `docs/proposals/agency/financial/invoice/` (design → proposals; see the folder README). | Platform engineering |
| 2026-08-05 | **All open questions resolved** (agency answers, §11): regenerate default; per-tenant unique; verbatim legacy numbers; paid state only via accompanying payment/allocation; named-but-missing invoice → hard error (no FIFO); single summary line OK; dual-run until cutover. **Numbering scheme promoted to Phase 0 (hard prerequisite)** per directive "implement the tenant invoice scheme first." | Platform engineering |
| 2026-08-06 | **Phase 0 backend implemented** on `feat/invoice-numbering-scheme`: consolidated `tenant.numbering_schemes`/`numbering_sequence_counters` (RLS, migration 20260806020143), `internal/shared/numbering` package (domain/generator/repo/service, unit + testcontainer tests), invoice creation routed through the tenant scheme via `InvoiceNumberer`, and the `/api/v1/invoice-numbering` settings API. Vue settings UI still pending. | Platform engineering |
| 2026-08-06 | **Phase 0 complete** — added the maagi-ui settings UI: `InvoiceNumberingSettings.vue` (template builder + live preview + history), `InvoiceNumberingCard.vue` on the Agency Configuration page, route `/settings/invoice-numbering`, en/fr i18n. | Platform engineering |
| 2026-08-06 | **Numbering generalized + best-practice default**: `/api/v1/numbering/:documentType`; default `INV-{RENTER_CODE}-{YYYY}-{SEQ}` (entity-aware, single continuous per-year sequence); `{RENTER_CODE}`/`{CLIENT_CODE}` tokens + renter-code resolver. Per-renter-per-month + regeneration deferred to the PDF document name (documents module). | Platform engineering |
| 2026-08-06 | **Phase A done**: `NewImportedInvoice`; `FindByExternalID`/`FindByID`; by-reference correlation (`CorrelatePaymentInput.InvoiceID`, named-but-missing → hard error); per-tenant `invoice_number` unique (migration 20260806050724). | Platform engineering |
| 2026-08-06 | **Phases B, C, D done**: `LegacyInvoiceImportService.UpsertLegacyInvoice` (id policy + collision + idempotency); standalone `EntityTypeInvoices` processor; inline `invoice_*` block + `InvoicePaymentBridge` on the renter-payment processor. All unit-tested; bootstrap-wired. Phase E docs flipped; reconciliation check + live E2E remain as follow-ups. | Platform engineering |
| 2026-08-06 | **Standalone Invoices import exposed in the UI** (maagi-ui bulk-import wizard): `invoices` type card + en/fr strings; template/CSV/job-creation served generically from the registered processor. Advanced options UI (id-mode/collision) is a follow-up (defaults regenerate/error apply). | Platform engineering |
| 2026-08-25 | Three go-forward corrections (code-verified): (1) **client resolution now prefers `lease_id`** — the resolver tries the precise lease link (UUID or lease number via `FindByLeaseNumber`) before `renter_code`, which is ambiguous for multi-unit renters; `client_id` derives as the renter aggregate id (§8.3.1 updated). (2) The invoice-first re-import settles payments through a dedicated **invoice-native `renter_payments_invoice` importer** (`EntityTypeRenterPaymentsInvoice`, IF-11) that correlates to already-imported invoices with **no `rent_payments` shadow** — distinct from the §8.2 inline block (which remains for schedule-mode/dual-run). (3) **Imported invoices now post the renter-AR charge leg** — `UpsertLegacyInvoice` emits `invoice.created` in-tx (`BuildImportedInvoiceCreatedEvent`, `AutoGeneratePDF=false`) → `InvoiceLedgerPostingHandler` (under the Alt-B ledger, via `TransactionService`+`LedgerProjector`), advancing Phase E. | Platform engineering |

---

## 1. Summary

The agency can supply **legacy invoice details** in two shapes:

1. **Inline with the payment record file** — each payment row can also carry the invoice it settles (number, date, amount…). During payment import we materialize the legacy invoice *first*, then the payment, then correlate them deterministically.
2. **Standalone** — a dedicated **Invoices** import activity that lands historical invoices as first-class obligations, run *before* payments so the payments can correlate.

For both, the agency chooses how to treat the **legacy invoice id**:

- **`preserve`** — import the legacy invoice number *as-is* (it becomes the invoice's number); the same value is also stored as the external reference.
- **`regenerate`** — the system assigns a fresh invoice number; the legacy id is retained as the **external reference** for correlation and traceability.

This is exactly **Profile 2** from [`05` §4](./05-invoice-first-target-model.md) ("invoices + payments → import invoices as first-class obligations, then correlate"), made concrete, plus the inline-with-payments ingestion the agency described. It converges legacy data onto the same **invoice + allocation + credit** model the go-forward flow uses, so downstream reads (Facture, arrears, statements) are uniform across old and new leases.

> This proposal deliberately does **not** cover Profile 1 (payments-only → *projection* backfill, the reconstruct-invoices-from-`rent_payments` path). That remains the fallback for agencies that have no real invoices; see [`04-option-a-implementation-plan.md`](./04-option-a-implementation-plan.md). This doc is only for agencies that *have* legacy invoices to give us.

---

## 2. Current state (what exists, what's missing)

Grounded in a full code survey (file:line references in §12).

**What already exists and helps:**
- The invoice-first domain model — `financial.Invoice` with `ExternalID` (already backed by a partial index `idx_invoices_external_id`), `InvoiceNumber`, `BillingRole`, `Items`, status machine, `Metadata`, `RuleSetSnapshot` (`domain/invoice.go`, `invoice_composition.go`).
- Allocations + credit — `payment_allocation.go` (`AllocatePayment` FIFO waterfall), `renter_credit.go`, and the `PaymentCorrelationService` that ties a payment to open invoices and routes overpayment to credit.
- A mature import framework — pluggable processors keyed by an `EntityType` enum, a registry, an orchestrator with dry-run/preview and per-row results, and a payment processor (`renter_payment_import_processor.go`) that already parses rich payment rows (incl. `line_items`, `coverage_periods`, `bundle_id`, `opening_balance`).
- Legacy-id plumbing precedent — the combo processor already persists `legacy_lease_id` / `legacy_renter_id` etc. into entity `metadata` JSONB.

**What's missing (the gap this proposal closes):**
1. **No importer creates `financial.invoices`.** Payment import writes `rental.rent_payments` only.
2. **No standalone invoice import** — no `EntityType`, processor, template, or route for invoices.
3. **No import columns for an invoice reference** on the payment template — `transaction_reference` is a receipt/txn ref, not an invoice id.
4. **`NewInvoice` can't represent a historical invoice** — it hardcodes `IssueDate = now` and generates its own random number (`generateInvoiceNumber()` = timestamp+random); there's no constructor accepting an original date, a legacy number, or a pre-settled status, and **no tenant-configurable numbering scheme** (leases already have one; invoices don't — see §6.3).
5. **No deterministic correlation by invoice reference** — `PaymentCorrelationService` matches by *client + open invoices (FIFO)*; `CorrelatePaymentInput` has no `InvoiceID`, and the repo has no `FindByExternalID`.
6. **`invoice_number` is globally UNIQUE** (`VARCHAR(100) UNIQUE`, not per-tenant) — preserving legacy numbers risks cross-tenant and system-vs-legacy collisions.

---

## 3. Goals / non-goals

**Goals**
- Create legacy invoices during **payment import** when the payment file carries invoice details (inline mode).
- Support **standalone** invoice import (the "Invoices" activity from `05` §4).
- Per-import **legacy-invoice-id policy**: `preserve` (as-is) or `regenerate` (system number + legacy id as external ref).
- **Deterministic correlation** of imported payments to the specific legacy invoice they settle, with FIFO as fallback.
- Idempotent, re-runnable imports (re-import ⇒ no duplicate invoices/allocations).
- Historical fidelity — original issue/due dates, amounts, and (already-)paid/partial status preserved.

**Non-goals (this phase)**
- Profile 1 projection backfill from `rent_payments` (separate, existing plan).
- Re-pointing read surfaces onto invoices (that's `05` Phase 2) — imported invoices coexist with `rent_payments` under the strangler (dual-run).
- A per-tenant **monotonic** invoice-numbering service (flagged as a dependency for `regenerate`; see §6.3).
- Go-forward generation (covered by `07`).

---

## 4. Two ingestion modes

Both modes converge on the same writer (`LegacyInvoiceImportService.UpsertLegacyInvoice`, §7) so behavior is identical regardless of entry point.

### 4.1 Standalone "Invoices" activity (Profile 2, canonical)

A new import entity type `EntityTypeInvoices` with its own processor + template. Taxonomy/order (from `05` §4):

> Legacy System Import → **Invoices** → Renter Payments → Owner Disbursements → Expenses

Invoices are imported **before** payments, so when payments arrive the target invoices already exist and correlate by reference. One invoice per row; line items either as a single summary line (if only a total is given) or structured (reusing the `line_items` JSON convention already parsed by the payment processor).

### 4.2 Inline with the payment file (the agency's new input)

The payment template gains an **optional invoice block** of columns. When a payment row carries an invoice reference:

1. **Upsert the invoice** (create if absent, keyed on `(tenant, external_id)`), honoring the id policy.
2. Write the payment (existing path).
3. **Correlate deterministically** to that invoice (allocate; overpay → credit).

When the invoice block is empty, the row behaves exactly as today (payment-only). This keeps a single file workflow for agencies whose export couples the two, without forcing a separate Invoices pass.

> **Idempotency across modes.** Because both modes upsert on `(tenant, external_id)`, running standalone Invoices *and then* an inline payment file that repeats the same invoice details is safe — the second sighting finds the existing invoice and only adds the allocation.

---

## 5. Legacy invoice ID policy (the core requirement)

A per-import option — an import-job option `legacy_invoice_id_mode` ∈ `{preserve, regenerate}` (default **`regenerate`**, see §5.3).

| | `preserve` (import as-is) | `regenerate` (system number) |
|---|---|---|
| `invoice_number` | = legacy id (verbatim) | = new system-generated number |
| `external_id` | = legacy id | = legacy id |
| Correlation key | legacy id (matches both fields) | legacy id (matches `external_id`) |
| Agency sees on Facture | their familiar legacy number | new number (+ "was: legacy" if surfaced) |

**In both modes the legacy id is always stored in `external_id`** — that is the stable correlation and traceability key. `preserve` additionally copies it into `invoice_number`.

### 5.1 The `invoice_number` uniqueness problem — per-tenant uniqueness (CONFIRMED)

`financial.invoices.invoice_number` is **globally** `UNIQUE` today. That is wrong independently of import — two agencies can never share a number (e.g. both having `"2024-001"`) — and it also blocks `preserve`, which additionally risks a legacy number colliding with a future system `INV_…`.

**Confirmed decision (2026-08-05):** invoice-number uniqueness is **per-tenant** — replace the global unique constraint with `UNIQUE (tenant_id, invoice_number)`. This is a standalone correctness fix (it also benefits go-forward) and a prerequisite for `preserve`.

- **Migration:** Goose; drop the global unique, add `UNIQUE (tenant_id, invoice_number)`. Existing rows already satisfy it (global-unique ⟹ no dupes), so it applies cleanly with no data migration.
- **Model:** change the `InvoiceNumber` gorm tag from a bare `uniqueIndex` to a composite unique index on `(tenant_id, invoice_number)`.

Legacy numbers are imported **verbatim** (no namespacing/prefix — decision in §5.2).

### 5.2 Collision handling within a tenant (`preserve`)

Within one tenant a legacy id could still collide (bad legacy data, or overlap with an existing system invoice). Policy, in preference order, chosen per import:
- **`error`** (default) — fail the row, report it (dry-run surfaces collisions before commit).
- **`skip`** — treat as already-imported (idempotent re-run).
- **`suffix`** — append a deterministic suffix (`<legacy>-2`); `external_id` still holds the raw legacy id for correlation.

**Decision (2026-08-05): preserved numbers are kept verbatim** — no `LEG-`/other prefix. The legacy number is imported exactly as supplied (per-tenant uniqueness from §5.1 makes this safe; the `on_number_collision` policy handles the rare intra-tenant clash).

### 5.3 Why default to `regenerate`

`regenerate` sidesteps every uniqueness hazard, keeps a clean single numbering space, and still preserves the legacy id (as `external_id`) for correlation and for display. `preserve` is offered because some agencies need their historical numbers to remain authoritative (audits, tenant statements) — but it carries the constraint change and collision policy above. The default is safe; `preserve` is opt-in.

---

## 6. Domain / model changes

### 6.1 Import-aware invoice construction

`NewInvoice` can't represent history (issue date = now, number auto-generated, starts `draft`). Add a construction path for imports — a builder/constructor that accepts:
- `ExternalID` (legacy id), and `InvoiceNumber` override (for `preserve`);
- original `IssueDate`, `DueDate`, `PeriodStart/End`, `LeaseID`, `BillingRole`, `LeaseType`, `Country`;
- line items (as-given amounts — no `feecalc` composition for legacy; `RuleSetSnapshot`/`Metadata` marked `source=import`, `legacy_id=…`);
- a target **status** (see §6.2).

Prefer a dedicated `NewImportedInvoice(...)` (mirrors the existing `NewImportedDisbursement` precedent in the disbursement importer) over mutating `NewInvoice`, so the go-forward invariants stay untouched.

### 6.2 Representing already-settled legacy invoices

The status machine allows item mutation only in `draft` and only `draft → sent|cancelled`; `ApplySettlement` rejects `draft`. A legacy invoice that was fully/partially paid must therefore be reconstructed as:

1. build items while `draft` → 2. `Send` (→ `sent`) → 3. apply the imported payment(s) as **allocations** (which drive `partial`/`paid` and `paid_amount`), overpay → credit.

This keeps invariants intact and makes `paid_amount = Σ allocations` true by construction — the same rule the go-forward flow uses. Fully-paid legacy invoices simply receive allocation(s) that sum to the total. **Opening/carried-forward balances** import as a single carried-forward invoice (per `05` §3) so arrears are seeded correctly.

**Decision (2026-08-05): an imported invoice's paid/partial state is only ever set by an accompanying payment + allocation** — the importer never writes `status`/`paid_amount` directly. A settled legacy invoice therefore requires its payment row(s) (inline or in the payments file). An invoice imported with no corresponding payment lands as an open obligation (`sent`, outstanding = total); the row's `status` column is informational only. This keeps `paid_amount = Σ allocations` an invariant with no back-door.

### 6.3 Numbering — tenant-configurable scheme (like leases)

Invoice numbering must be **configurable at the tenant level, exactly as lease numbering already is.** This is the framework's numbering-scheme contract from [`docs/proposals/customizations/01-framework-proposal.md`](../../../../proposals/customizations/01-framework-proposal.md):

- **Config lives in the consolidated `tenant.numbering_schemes` table, keyed by `document_type = 'invoice'`** (the same table/UI that serves `lease`, and later `receipt`/`disbursement`/etc.). `01` §"Opérations — numbering schemes" shows the agency-facing editor: a template (e.g. `INV-{YYYY}{MM}-{SEQ}`), a live preview (`INV-202607-0001, 0002, …`), a **sequence-reset** knob (never / annual / monthly), and a **padding** width. Token vocabulary: `{YYYY} {YY} {MM} {DD} {SEQ} {SEQ:N} {RAND} {TENANT_CODE} {LEASE_CODE} {OWNER_CODE}`.
- **Resolution + reservation via the framework's `NumberingSchemeResolver`** (4-layer L0–L3) and `scheme.NextNumber(ctx)`, which reserves the next value atomically through per-tenant **sequence counters** (mirroring the existing `tenant.lease_sequence_counters` / `tenant.lease_numbering_schemes`). Enforced through an **`InvoiceFactory`** (`01` §"Factory pattern with resolver injection") so every invoice-creation path — go-forward *and* import `regenerate` — goes through one resolver and never hardcodes a format.
- **This supersedes the current `generateInvoiceNumber()`** (timestamp+random, `invoice.go:751`), which is a placeholder. The per-tenant monotonic sequence the earlier draft called "out of scope" is in fact **part of this scheme** (the `{SEQ}` token + counters), not a separate follow-up.

How the two id modes use it:
- **`regenerate`** → `invoiceNumber = InvoiceFactory / NumberingSchemeResolver` for the tenant (respecting their template, reset cadence, padding). Legacy id → `external_id`.
- **`preserve`** → the legacy number is used verbatim as `invoice_number` and the **tenant sequence is not advanced** (preserved history must not consume live sequence numbers). Legacy id → both `invoice_number` and `external_id`.

**Dependency:** the framework's invoice numbering scheme (`numbering_schemes` row for `document_type='invoice'` + `NumberingSchemeResolver` + `InvoiceFactory`) is a prerequisite for `regenerate` and for go-forward parity. If it is not yet built when this import work starts, it must be built first (or as part of Phase A) — it is small, mirrors the shipped lease-numbering implementation, and is independently valuable. A default seed scheme (e.g. `INV-{YYYY}{MM}-{SEQ:4}`, annual reset) applies until an agency customizes it, and — per `01` — a scheme change applies to **new** invoices only; existing invoices keep their numbering.

**Numbering follow-ups (tracked, not blocking):**
- **Migrate lease numbering onto the consolidated system** — retire `tenant.lease_numbering_schemes`/`lease_sequence_counters` + `/tenants/current/lease-numbering` in favour of `document_type='lease'` on `numbering_schemes` + `/api/v1/numbering/lease` (needs a data migration of active schemes + counters, re-point `NewLease`, add `lease` to `managedDocumentTypes`). Deferred per the agency (option 1).
- **PDF document name** — apply the per-renter-per-month + `-002` regeneration convention to the generated PDF filename in the documents module (`document-naming-and-identification-proposal.md`), reading the business number from `financial.invoices.invoice_number`.

### 6.4 Correlation by invoice reference

Add a deterministic path so a payment attaches to the *specific* invoice it names:

- **Repo:** `InvoiceRepository.FindByExternalID(ctx, tenantID, externalID)` — cheap; `idx_invoices_external_id` already exists. (Optionally `FindByNumber` already exists as `GetByNumber` for `preserve`.)
- **Correlation input:** extend `CorrelatePaymentInput` with an optional `InvoiceID` (or `InvoiceRef`). When set, allocate directly to that invoice (still via `ApplySettlement`, still overpay→credit); when absent (payment-only row), fall back to the existing client-FIFO matcher.
- **Order of resolution** for an imported payment row:
  1. **Row carries an inline invoice block** → upsert that invoice (§4.2), then allocate to it.
  2. **Row names an invoice by ref only** (`invoice_legacy_id`, no inline details) → `FindByExternalID` → (preserve) `GetByNumber`. If found, allocate. **If not found → hard error** (the row references an invoice that was never imported). **Decision (2026-08-05): no FIFO fallback for a named-but-missing invoice** — surfaced as a per-row error (visible in dry-run) so the operator fixes the data rather than silently mis-allocating.
  3. **Row names no invoice at all** (payment-only) → client-FIFO matcher (existing behavior).

---

## 7. New service + processors

- **`LegacyInvoiceImportService.UpsertLegacyInvoice(ctx, tenant, spec, idPolicy)`** — the single writer both modes call. Resolves id policy, upserts on `(tenant, external_id)` (idempotent), builds items, `Send`s, and returns the invoice. Nil-safe/opt-in wiring like other importer→domain bridges.
- **`InvoiceImportProcessor`** (standalone mode) — new `EntityTypeInvoices`; `GetTemplate` defines the invoice columns (§8); `ProcessRecord` → `UpsertLegacyInvoice`. Registered in `cmd/api/bootstrap/modules/import.go` with the `financial` `InvoiceRepository`/service injected.
- **`renter_payment_import_processor` extension** (inline mode) — when the invoice block is present, call `UpsertLegacyInvoice` before writing the payment, then correlate by the resolved invoice id. Behind a processor option so payment-only imports are unaffected.

---

## 8. Import schema changes

**Entity type:** add `EntityTypeInvoices` to the enum + `IsValid`/`ValidEntityTypes` (`import/domain/value_objects.go`).

**Standalone Invoices template columns** (proposed):
`legacy_invoice_id` (→ external_id / number per policy), `lease_id` (or `renter_code`), `client_id`/`renter_code`, `invoice_type`, `billing_role`, `issue_date`, `due_date`, `period_start`, `period_end`, `currency`, `total_amount` **or** `line_items` (JSON), `tax_amount`, `discount_amount`, `status` (optional recorded legacy status), `notes`, `attachment_files`.

**Inline invoice block on the payment template** (all optional; presence triggers invoice upsert):
`invoice_legacy_id`, `invoice_issue_date`, `invoice_due_date`, `invoice_period_start`, `invoice_period_end`, `invoice_total`, `invoice_line_items`, `invoice_billing_role`. The existing `amount_paid` / `paid_date` / `payment_method` / `transaction_reference` become the payment that allocates to it.

**Import-job options:** `legacy_invoice_id_mode` (`preserve`|`regenerate`), `on_number_collision` (`error`|`skip`|`suffix`), `write_rent_payments` (dual-run toggle, §9).

> The bullet lists above are an overview; **§8.3 is the authoritative field reference** (types, `M`/`C`/`O`/`D` requirement, examples).

**Migration:** `UNIQUE (tenant_id, invoice_number)` replacing the global unique (§5.1); keep the existing `external_id` partial index.

### 8.1 Sample records — standalone Invoices activity

CIV example (XOF), one lease `L-KCRA-1042` / renter `RNT-0042`. `line_items` is a JSON string (doubled quotes are CSV escaping); when omitted, `total_amount` seeds a single summary line. Rows are imported **before** the payment file so payments correlate.

```csv
legacy_invoice_id,lease_id,renter_code,billing_role,issue_date,due_date,period_start,period_end,currency,total_amount,line_items,status,notes
FAC-2025-0001,L-KCRA-1042,RNT-0042,first,2025-01-03,2025-01-03,2025-01-01,,XOF,925000,"[{""kind"":""prepaid_rent"",""label"":""Loyer d'avance (2 mois)"",""amount"":400000},{""kind"":""deposit"",""label"":""Caution (2 mois)"",""amount"":400000},{""kind"":""fee"",""code"":""agency_fee"",""label"":""Frais d'agence"",""amount"":100000},{""kind"":""fee"",""code"":""registration_fee"",""label"":""Frais d'enregistrement"",""amount"":25000}]",paid,First invoice at move-in
FAC-2025-0002,L-KCRA-1042,RNT-0042,recurring,2025-02-15,2025-03-01,2025-03-01,2025-03-31,XOF,200000,,paid,March rent
FAC-2025-0003,L-KCRA-1042,RNT-0042,recurring,2025-03-15,2025-04-01,2025-04-01,2025-04-30,XOF,200000,,partial,April rent — 120k received
OB-2025-RNT0042,L-KCRA-1042,RNT-0042,adjustment,2025-01-01,2025-01-01,,,XOF,60000,"[{""kind"":""credit"",""label"":""Solde reporté (arriérés 2024)"",""amount"":60000}]",overdue,Opening balance carried forward
```

- **FAC-2025-0001** — a reconstructed *first* invoice with explicit line items; dedupes on `(lease_id, billing_role='first', period_start)` (`FirstInvoiceExists`).
- **FAC-2025-0002 / 0003** — recurring invoices given only a `total_amount` → single summary rent line. `status` is the recorded legacy state; the authoritative paid/partial state is set when the payments allocate (§6.2). `0003` is expected to end `partial` after its 120k payment lands.
- **OB-…** — a carried-forward opening balance (arrears seed, per `05` §3).
- With `legacy_invoice_id_mode=preserve`, `invoice_number = FAC-2025-0001` and `external_id = FAC-2025-0001`. With `regenerate`, `invoice_number` comes from the tenant scheme (e.g. `INV-202501-0001`) and `external_id = FAC-2025-0001`.

### 8.2 Sample records — inline invoice block on the payment file

The payment template gains the optional `invoice_*` columns. When present, the row **upserts the invoice** (on `(tenant, external_id)` — idempotent with §8.1 if both files are run) then records the payment and allocates it. When the block is empty, the row is payment-only and correlates via FIFO — nothing changes for existing files.

```csv
lease_id,renter_code,amount_paid,currency,paid_date,payment_method,transaction_reference,invoice_legacy_id,invoice_issue_date,invoice_due_date,invoice_period_start,invoice_period_end,invoice_total,invoice_billing_role
L-KCRA-1042,RNT-0042,200000,XOF,2025-03-01,mobile_money,MOMO-88213,FAC-2025-0002,2025-02-15,2025-03-01,2025-03-01,2025-03-31,200000,recurring
L-KCRA-1042,RNT-0042,120000,XOF,2025-04-02,cash,REC-00417,FAC-2025-0003,2025-03-15,2025-04-01,2025-04-01,2025-04-30,200000,recurring
L-KCRA-1042,RNT-0042,200000,XOF,2025-05-02,bank_transfer,VIR-99120,,,,,,,
```

- **Row 1** — upserts `FAC-2025-0002` (or matches it if 8.1 already created it), records a 200,000 payment, allocates in full → invoice `paid`.
- **Row 2** — upserts `FAC-2025-0003`, records 120,000, allocates → invoice `partial`, outstanding 80,000.
- **Row 3** — empty invoice block → payment-only; correlates to the renter's oldest open invoice via FIFO (existing behavior).

### 8.3 Field reference

Requirement legend (matches [`BULK_IMPORT_FIELD_REFERENCE.md`](../../../../proposals/agency/bulk-import/general/BULK_IMPORT_FIELD_REFERENCE.md)): **M** = Mandatory · **C** = Conditional (required based on other fields) · **O** = Optional · **D** = Derived (auto-populated if omitted).

#### 8.3.1 Standalone Invoices template

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `legacy_invoice_id` | Legacy Invoice ID | M | string | The invoice number from the legacy system. Becomes `invoice_number` (mode `preserve`) or is stored as `external_id` (mode `regenerate`). Correlation key for payments. | `FAC-2025-0001` |
| `lease_id` | Lease ID | C | string | Lease this invoice belongs to — a lease **UUID** or human **lease number** (resolved via `FindByLeaseNumber`). **At least one of `lease_id` / `renter_code` is required.** **Preferred when present:** the resolver tries `lease_id` first and takes the renter from that lease; `renter_code` alone is ambiguous for a multi-unit renter (several leases), so the transform emits the precise `lease_id` per row and it must win. | `L-KCRA-1042` |
| `renter_code` | Renter Code | C | string | Renter identifier. **At least one of `lease_id` / `renter_code` is required.** Used as the **fallback** when no `lease_id` link resolves (then: one lease → use it; several → the single active one; else client-only). | `RNT-0042` |
| `client_id` | Client ID | D | uuid | The billed party. Derived when omitted as the **renter aggregate id** (`renter.ID`), matching the go-forward runtime (which keys the client on `RenterID`, not the linked user id) and working for combo-imported renters that have no linked user account. | `` |
| `invoice_type` | Invoice Type | O | string | Default `rental`. | `rental` |
| `billing_role` | Billing Role | O | enum | `first` \| `recurring` \| `renewal` \| `penalty` \| `adjustment` \| `ad_hoc`. Default `recurring`. `first`/`adjustment` used for move-in / opening-balance rows. | `first` |
| `issue_date` | Issue Date | M | date | Original issue date (historical fidelity; ordering). `YYYY-MM-DD`. | `2025-01-03` |
| `due_date` | Due Date | O | date | Payment due date. Drives arrears/overdue and FIFO ordering; defaults to `issue_date` if omitted. | `2025-03-01` |
| `period_start` | Period Start | C | date | Billed period start. Required for `first`/`recurring` (part of the idempotency key). | `2025-03-01` |
| `period_end` | Period End | O | date | Billed period end. | `2025-03-31` |
| `currency` | Currency | M | string(3) | ISO 4217 code. | `XOF` |
| `total_amount` | Total Amount | C | integer | Invoice total in minor units. **Required unless `line_items` is provided**; seeds a single summary line. | `200000` |
| `line_items` | Line Items | C | json | JSON array of `{kind, code?, label, amount}`. **Required unless `total_amount` is provided.** | `[{"kind":"rent","label":"Loyer","amount":200000}]` |
| `tax_amount` | Tax Amount | O | integer | Tax portion (minor units). | `0` |
| `discount_amount` | Discount Amount | O | integer | Discount portion (minor units). | `0` |
| `status` | Recorded Status | O | enum | Legacy-recorded status (informational). Authoritative paid/partial state is set by allocations (§6.2). | `paid` |
| `notes` | Notes | O | string | Free text. | `First invoice at move-in` |
| `attachment_files` | Attachment Files | O | string | Semicolon-separated file references (e.g. scanned Facture). | `fac-0001.pdf` |

#### 8.3.2 Inline invoice block (payment template add-on)

Added to the existing renter-payment template. The **whole block is optional**; when any `invoice_*` field is populated the row upserts the invoice before recording the payment. Existing payment fields (`lease_id`, `renter_code`, `amount_paid`, `currency`, `paid_date`, `payment_method`, `transaction_reference`, …) are unchanged and documented in the renter-payment reference.

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `invoice_legacy_id` | Invoice Legacy ID | C | string | Legacy invoice this payment settles. **Required when the invoice block is used**; also the deterministic correlation key. | `FAC-2025-0002` |
| `invoice_total` | Invoice Total | C | integer | Invoice total (minor units). **Required when the block is used unless `invoice_line_items` is provided.** | `200000` |
| `invoice_line_items` | Invoice Line Items | O | json | Structured lines; alternative to `invoice_total`. | `[{"kind":"rent","label":"Loyer","amount":200000}]` |
| `invoice_issue_date` | Invoice Issue Date | O | date | Original issue date; defaults to the payment's `paid_date` if omitted. | `2025-02-15` |
| `invoice_due_date` | Invoice Due Date | O | date | Due date (arrears/ordering). | `2025-03-01` |
| `invoice_period_start` | Invoice Period Start | O | date | Billed period start. | `2025-03-01` |
| `invoice_period_end` | Invoice Period End | O | date | Billed period end. | `2025-03-31` |
| `invoice_billing_role` | Invoice Billing Role | O | enum | Same enum as standalone; default `recurring`. | `recurring` |

> When the block is empty the row is payment-only and correlates via FIFO — no `invoice_*` field is required.

#### 8.3.3 Import-job options (both modes)

| Option | Req | Type | Values / Default | Description |
|--------|-----|------|------------------|-------------|
| `legacy_invoice_id_mode` | O | enum | `preserve` \| `regenerate` (default **`regenerate`**) | Preserve the legacy number as `invoice_number`, or assign a system number via the tenant numbering scheme and keep the legacy id as `external_id` (§5, §6.3). |
| `on_number_collision` | O | enum | `error` \| `skip` \| `suffix` (default **`error`**) | Behavior when a `preserve` number collides within the tenant (§5.2). |
| `write_rent_payments` | O | boolean | default **`true`** | Dual-run toggle — keep writing `rental.rent_payments` alongside invoices until read surfaces are re-pointed (§9). |

---

## 9. Coexistence with `rent_payments` (strangler)

Per `05` §5, reads still consume `rent_payments` until Phase 2 re-points them. So during this phase:
- Inline mode continues to write `rent_payments` as today **and** additionally writes the invoice + allocation (dual-run), gated by `write_rent_payments` (default on until reads move).
- Standalone Invoices mode writes only invoices (no payment schedule implied).
- A reconciliation check (invoice vs `rent_payments` for the same lease/period) is recommended, mirroring the go-forward dual-run concern.

---

## 10. Validation, dry-run, idempotency

- **Dry-run/preview** (existing orchestrator capability) reports: invoices to be created vs matched-existing, id-policy resolution, **collision warnings**, and correlation outcomes (which payment → which invoice, unmatched payments, overpay→credit) — before any commit.
- **Idempotency:** upsert on `(tenant, external_id)`; allocations are append-only and dedupe on `(payment_id, invoice_id)` (already enforced by `uq_payment_allocation`). Re-import ⇒ no dupes. Reconstructed *first* invoices also dedupe on the existing `(lease_id, billing_role, period_start)` key (`FirstInvoiceExists`).
- **Per-row errors** surface via the existing report endpoint (see event-driven-ledger follow-up #2, already shipped).

---

## 11. Decisions — resolved (2026-08-05)

All open questions were answered by the agency; the design above reflects them.

| # | Question | Decision |
|---|----------|----------|
| 1 | Default id mode | ✅ **`regenerate` is the default**; `preserve` is opt-in (§5.3). |
| 2 | `invoice_number` uniqueness | ✅ **Per-tenant** `UNIQUE (tenant_id, invoice_number)` (§5.1). Standalone correctness fix; lands ahead of the rest. |
| 3 | Namespace preserved numbers? | ✅ **Leave verbatim** — no prefix (§5.2). |
| 4 | Invoice-only history (no payment rows) | ✅ **Requires an accompanying payment/allocation** — the importer never sets `status`/`paid_amount` directly; unpaid invoices land open (§6.2). |
| 5 | Payment names an invoice not present | ✅ **Hard error** (per-row, surfaced in dry-run) — no FIFO fallback for a named-but-missing invoice (§6.4). FIFO still applies to payment-only rows. |
| 6 | Line-item fidelity | ✅ **A single summary line is acceptable** when legacy data has only a total (§6.1, §8.1). |
| 7 | Dual-run | ✅ **Keep writing `rent_payments` until cutover** (`write_rent_payments` default `true` through Phase 2; §9). |

---

## 12. Phased, test-first plan

Test-first throughout (RED→GREEN), testcontainers via `SetupTestDatabase` (per the just-migrated financial integration-test harness), end-to-end on KCRA-style fixtures, **no push without explicit instruction**.

> **Phase 0 must land first.** Per the agency directive, the **tenant invoice numbering scheme is a hard prerequisite** — it is built and shipped before any import work. It is independently valuable (it also gives go-forward invoices real, tenant-configurable numbers, replacing `generateInvoiceNumber()`), so it is not gated on the rest of this proposal.

| Phase | Scope |
|---|---|
| **0 — Tenant invoice numbering scheme (FIRST)** | Adopt the framework numbering scheme for invoices: `numbering_schemes` row for `document_type='invoice'` (+ per-tenant sequence counters), `NumberingSchemeResolver.Resolve(tenant, "invoice")` + `scheme.NextNumber`, and an `InvoiceFactory` all invoice creation routes through (go-forward + import `regenerate`). Mirrors the shipped lease numbering (`lease_numbering_schemes`/`lease_sequence_counters`). Default seed scheme (`INV-{YYYY}{MM}-{SEQ:4}`, annual reset); Settings UI entry (the `01` "Numérotation" editor). Replaces `generateInvoiceNumber()`. **Prerequisite for everything below.** — ✅ **Backend done** (branch `feat/invoice-numbering-scheme`): consolidated `tenant.numbering_schemes` + `tenant.numbering_sequence_counters` (migration `20260806020143`), `internal/shared/numbering` (domain + `TemplateGenerator` + `GormRepository` + `Service`), `InvoiceNumberer` routed into `InvoiceService.CreateInvoice` + `FirstInvoiceGenerator`, settings API `/api/v1/invoice-numbering`, and the maagi-ui settings UI (`InvoiceNumberingSettings.vue` + config card + en/fr i18n, route `/settings/invoice-numbering`). **Phase 0 complete.** |
| **A — Model + repo** | `NewImportedInvoice` builder; `FindByExternalID`; `CorrelatePaymentInput.InvoiceID` + direct-allocation path; `UNIQUE (tenant_id, invoice_number)` migration. Unit + RLS-isolation tests. — ✅ **Done**: `domain.NewImportedInvoice` (+ tests); `InvoiceRepository.FindByExternalID`/`FindByID`; correlation by-reference (`InvoiceID`, named-but-missing → hard error) + `OpenInvoiceRepository.FindByID`; migration `20260806050724` (per-tenant unique). |
| **B — Writer service** | `LegacyInvoiceImportService.UpsertLegacyInvoice` (id policy via Phase 0 factory, upsert-on-external_id, draft→send→allocate, collision policy). Integration tests for preserve/regenerate/collision/idempotency. — ✅ **Done**: writer with regenerate/preserve + error/skip/suffix collision, idempotent on `(tenant, external_id)`, single-summary-line or explicit lines; `InvoiceNumberer.Next`; `FindByNumber`; narrow ports + compile-time guards; unit-tested. (Payments are correlated separately in D.) |
| **C — Standalone Invoices activity** | `EntityTypeInvoices` + processor + template + bootstrap wiring + route. Dry-run + commit tests; runs before payments. — ✅ **Done**: `EntityTypeInvoices` + `InvoiceImportProcessor` (template, validate, process, dry-run, PreProcess reads id/collision options); financial-module writer getter + rental-backed `InvoiceClientResolver`; registered in bootstrap. Unit-tested (validation, create, dry-run, resolver/writer errors, skip, line_items, options). |
| **D — Inline with payments** | Payment-template invoice block; upsert-then-correlate in `renter_payment_import_processor`; deterministic-by-ref correlation (named-but-missing → error; payment-only → FIFO). E2E: one file → invoices + payments + allocations + credit. — ✅ **Done**: `invoice_*` template columns + nil-safe `maybeSettleInlineInvoice` hook + `InvoicePaymentBridge` (upsert → correlate by ref); bootstrap-wired; unit-tested. Non-fatal (dual-run). |
| **E — Reconciliation + docs** | invoice↔rent_payments reconciliation check (dual-run); operator guide; API/template docs; update `renter-payments-import.md`. — 🔶 **Docs done** (`renter-payments-import.md` §1.1 flipped PLANNED→shipped). **Follow-up:** the automated invoice↔rent_payments reconciliation check + a live KCRA end-to-end run. |

---

## 13. Grounding (file references)

- Invoice model: `internal/modules/financial/domain/invoice.go` (`ExternalID` :31, `InvoiceNumber` :30 global-unique, `NewInvoice` :282, status machine :665, `generateInvoiceNumber` :751); `invoice_composition.go` (`BillingRole`, `AddComposedItem`).
- Allocations/credit/correlation: `domain/payment_allocation.go` (`AllocatePayment`), `domain/renter_credit.go`, `application/services/payment_correlation_service.go` (`CorrelatePayment` :81, `CorrelatePaymentInput` :59 — no `InvoiceID` today), `invoice_payment_service.go`.
- Invoice repo: `infrastructure/repositories/invoice_repository.go` (`FindOpenByClient`, `GetByNumber`, `Save`, `FirstInvoiceExists`; **no `FindByExternalID`**). `external_id` partial index: migration `20251102000003_invoices_essential_columns.sql:74`. Global unique: `financial.invoices.invoice_number VARCHAR(100) UNIQUE`.
- Import framework: entity enum `import/domain/value_objects.go:11-25` (no invoice type); registry `application/services/import_registry.go`; orchestrator `application/services/import_orchestrator.go`; bootstrap `cmd/api/bootstrap/modules/import.go`.
- Payment import: `import/infrastructure/processors/renter_payment_import_processor.go` (writes `rental.rent_payments`; template :296-546; `InstallmentPoster` for ledger). Combo legacy-id-to-metadata precedent: `legacy_combo_import_processor.go` (`persistLeaseMetadata` :230). Disbursement importer precedent for an `NewImported…` constructor: owner-disbursement processor + `NewImportedDisbursement`.
- Target-model framing: `05-invoice-first-target-model.md` §4 (two profiles), §5 (strangler), §6 Phase 4; go-forward deferral: `07-go-forward-generation.md:248`.
- Numbering scheme (tenant-configurable, like leases): `docs/proposals/customizations/01-framework-proposal.md` §"Opérations — numbering schemes" (invoice editor mockup, token vocabulary, reset/padding), §"Factory pattern with resolver injection" (`InvoiceFactory` + `NumberingSchemeResolver.Resolve(tenant, "invoice")` + `scheme.NextNumber`), and the row `Numbering schemes — invoice, statement | L1 / L2`. Existing implemented lease numbering to mirror: `tenant.lease_numbering_schemes` / `tenant.lease_sequence_counters` / `tenant.organizations.lease_numbering_confirmed` (migration `20260417000003_seed_default_lease_numbering.sql`). Current placeholder to replace: `generateInvoiceNumber()` (`internal/modules/financial/domain/invoice.go:751`).
