# Renter documents & the two document cultures — Rent Notice, Receipt, and the Renter Account Statement

**Status:** Design proposal (for sign-off). Settles the renter-facing document taxonomy for the francophone/OHADA (FCFA) market the platform targets, fixes an English-terminology problem ("Avis d'échéance" leaking into English surfaces), demotes the invoice to an internal record, and adds the one genuinely missing object: a cumulative **Renter Account Statement**. This is the renter-side counterpart to the owner statement, and the read-layer scope for **Phase 2** of the dashboard-positioning program.

**Relates to:**
- [`financial/invoice/22-invoice-payment-arrears-model.md`](./financial/invoice/22-invoice-payment-arrears-model.md) — the canonical charge/payment/ledger model. This proposal **refines** its loose "statement = avis" terminology (see §3).
- [`dashboard-positioning-implementation-plan.md`](./dashboard-positioning-implementation-plan.md) — Phase 2 (Statements workspace).
- [`templates/TEMPLATES.md`](./templates/TEMPLATES.md) — the PDF template catalog (owner account statement is the structural model for the renter one).
- [`../../implementation/agency/documents/hub/PLAN.md`](../../implementation/agency/documents/hub/PLAN.md), document-naming proposal — the document hub that lists/manages all these artifacts.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-16 | Initial proposal. Two-document-cultures reconciliation (notice-first vs invoice-first as a *presentation* config, single financial object); English term "Rent Notice" replaces "Avis d'échéance"; invoice demoted to internal; new cumulative **Renter Account Statement** (computed live, on-demand, agency + portal). Template strategy: duplicate `renter_statement_*` → `rent_notice_*`, add `renter_account_statement_*` (modeled on `owner_account_statement_modern.hbs`), dev-uploaded not DB-staged. |

---

## 1. Problem

Three things are tangled on the renter side:

1. **Terminology.** The French "Avis d'échéance" has been leaking into English surfaces. In English the document must be called a **"Rent Notice"** (or "Payment Due Notice"). French surfaces keep "Avis d'échéance".
2. **Invoice vs notice overlap.** In practice the per-period invoice and the per-period avis are the *same period, same charge* — they felt redundant because they are. In the francophone/OHADA residential market the **invoice adds little customer value** and should be an **internal** record; the customer-facing artifact is the **Rent Notice**.
3. **No cumulative balance document.** There is no renter equivalent of the owner's *Relevé de Compte*. The recurring complaint — *"there's no place to see the renter's remaining balance"* — is exactly this gap. The per-period notice shows "this period + arrears total", but never the full ledger (opening balance → every charge → every payment → running balance).

### Two document cultures (the platform targets the first)

| | **French / OHADA (FCFA) residential** — *default* | **Anglo / generic PMS** |
|---|---|---|
| Before payment | **Avis d'échéance** (Rent Notice) — a *call for payment*: "rent + charges of X due on Y". Not a fiscal invoice; residential landlords generally need not issue a *facture*. | **Invoice** — the demand, issued in advance, *doubles as* the notice. |
| After payment | **Quittance de loyer** (Rent Receipt) — landlord is legally obliged to provide it free on request; renters need it (housing benefit, proof of address). | **Receipt**. |
| Fiscal invoice (*facture*) | **Exception** — commercial leases / VAT-registered / B2B only. | n/a (the invoice *is* the fiscal document). |

The platform must serve both without forking its data model.

---

## 2. The reconciliation — one financial object, culture is presentation

**Don't fork the data model by culture — fork only the presentation.**

There is **one** underlying per-period financial object: the period's rent + charges. The invoice-first billing engine (now the go-forward default) already produces it internally as a `financial.invoices` record. What differs between cultures is *which rendering of that object is the primary thing sent to the renter*:

- **notice-first** (FR/OHADA default): the **Rent Notice** is the customer-facing document; the invoice is an **internal** AR record; a *facture* is produced only for commercial/VAT leases.
- **invoice-first-presentation** (Anglo): the **Invoice** is the customer-facing document and doubles as the notice; no separate Rent Notice.

Both cultures then produce a **Rent Receipt** on payment, and a **Renter Account Statement** on demand.

> **Not to be confused with invoice-first *billing mode*.** That is the AR engine (invoices as the billing spine vs. payment schedules) — already the default and correct. This proposal adds a **presentation** axis *on top of* it: the invoice always exists internally; the culture flag only decides the customer-facing face.

### Where the culture flag lives

A tenant/country setting, resolved via the existing lease-defaults ladder **L1 country → L2 tenant** (see `first_invoice_country_tenant_resolution`). Default for FCFA/OHADA countries = **notice-first**. This mirrors how payment methods and invoice line-item labels are already treated as customization dimensions, not schema forks.

---

## 3. The renter document taxonomy (refines doc 22)

Doc `22-invoice-payment-arrears-model.md` established the three-layer model (charge · payment · ledger) and three documents (invoice · statement/avis · receipt). It used **"statement" and "avis" interchangeably** for the per-period "current + arrears" document. This proposal **refines that terminology** so "statement" is reserved for the cumulative object:

| Document | Role | Cadence | Mutability | EN name | FR name |
|---|---|---|---|---|---|
| **Invoice** | The AR charge for one period | per period | issued once, settled by allocations | Invoice / Facture | Facture |
| **Rent Notice** | Customer-facing call for payment: this period's charge **+ arrears total** | per period | snapshot | **Rent Notice** | Avis d'échéance |
| **Rent Receipt** | Proof a payment was applied | per payment | append-only | Rent Receipt | Quittance de loyer |
| **Renter Account Statement** | Cumulative ledger: opening balance → charges → payments → running balance | on demand, any range | **computed live** | **Renter Account Statement** | Relevé de compte (locataire) |

Principles carried over from doc 22 (unchanged, and this proposal depends on them):
- **Arrears is a ledger figure, derived** — never a field on an invoice. Single source: `ArrearsForLeaseBefore`.
- **Overpayment → `renter_credit`**, auto-applied; never a negative invoice.
- The **Rent Notice** is the one per-period surface that composes `current charge + prior balance`.
- The **Renter Account Statement** is the natural target of doc 22 §4's *"Renter account balance → View statement"* link.

---

## 4. The new object — Renter Account Statement

The renter-side counterpart to the owner's *Relevé de Compte*, and the piece that answers "what's the balance".

### Decided characteristics
- **Computed live, on demand** — **not** a persisted/numbered snapshot (unlike the owner statement, which stays its own persisted, reviewable aggregate, and unlike the per-period Rent Notice, which stays a frozen snapshot). It always reflects the current ledger.
- **Range:** default **lease-to-date**; optional custom date range.
- **Audiences, same payload:**
  - **Agency** — generate on demand for any renter (balance tracking, dunning, dispute resolution).
  - **Renter portal** — self-service (the renter pulls their own account statement; analogous to the owner portal).
- **Not numbered** — because it is a live view, not an issued official document. (If a tenant ever needs an *issued* dated statement, that is a future "snapshot & number" follow-up, reusing the shared `numbering` package like the renter statement number does — out of scope here.)

### Data contract (the account-statement ledger)
A bank-statement-style ledger for one renter (one primary lease; multi-lease grouping optional):

| Field | Path | Notes |
|---|---|---|
| Renter | `data.renter.{name, code, phone, email}` | |
| Lease / property | `data.lease.{propertyLocation, propertyType, contractCode, monthlyRent, charges, startDate}` | |
| Range | `data.period`, `data.statementDate`, `data.city`, `data.currency` | |
| Opening balance | `data.openingBalance` | "Report à nouveau" at range start |
| Transactions | `data.transactions[]` = `{date, docType (notice|receipt|adjustment|credit), reference (AV-… / RCPT-…), label, debit, credit, balance}` | `balance` = running balance after the row; `debit` = charge, `credit` = payment/credit |
| Totals | `data.totalCharged`, `data.totalPaid`, `data.closingBalance` | |
| In words | `data.closingBalanceInWords` | |

Backend source: compose from `financial.invoices` (charges), `financial.payment_allocations` / payments (credits), and `renter_credit`, over the lease account — all data the ledger/arrears readers already expose. No new tables.

---

## 5. Templates

Per the agreed approach — **templates are dev-uploaded to the environment's DB, not staged in a seed migration** (the established convention for this repo's `.hbs` work):

1. **`rent_notice_modern.hbs`** — a **duplicate** of the current `renter_statement_modern.hbs` (the per-period Rent Notice / avis). Content stays French ("Avis d'échéance" on the French document); the rename aligns the file vocabulary with "Rent Notice". `renter_statement_modern.hbs` stays in place as the superseded name until the live KCRA template is re-pointed.

   > **Document type caveat.** This template is uploaded with `document_type = renter_statement` **transitionally, not conceptually.** The avis render path hard-codes `TypeRenterStatement` (`invoice_service_render.go:26,188`), template selection is `GetDefault(tenant, documentType)`, and the `AV-` numbering keys off `renter_statement` — so a `notice`-typed template would be an orphan the avis never renders. Conceptually the per-period Rent Notice belongs to the unused `TypeNotice = "notice"` enum value; the existing `renter_statement` type is itself the misnomer (its enum comment conflates "avis d'échéance" with "account statement"). Correcting it is the backend rename in §7, not a template field.
2. **`renter_account_statement_modern.hbs`** — **new**, modeled on `owner_account_statement_modern.hbs` (same modern styling: accent bar, info card, running-balance ledger table, summary card, signatures). Renders the §4 data contract. A4 portrait, French locale currency.

Both are added to [`templates/TEMPLATES.md`](./templates/TEMPLATES.md). Note the catalog currently omits `renter_statement_*` entirely — this proposal also back-fills that gap.

---

## 6. Phase 2 scope — the Statements workspace

This sharpens the Phase 2 "Statements workspace" from the dashboard-positioning plan:

- **"Statements" = cumulative Account Statements** — **Renter** (new, §4) + **Owner** (existing persisted aggregate). The per-period Rent Notices / Invoices / Receipts are *billing documents* and belong to the billing/documents-hub area, not here.
- **Shared read seam** (safe to build now, independent of the renter object): a read-only `StatementReader` port + a party-agnostic `Statement` DTO in `internal/shared/statements/` (mirrors `internal/shared/numbering/`), plus `GET /api/v1/statements` (+ `GET /api/v1/statements/:party_type/:id`). It wraps the **existing** repo reads — owner `FinancialRepository.GetStatementsByOwner/GetStatementByID` (persisted) and, for renters, the **new computed** account-statement reader.
- **Permission:** `agency_financials:view` (the grant provisioned in Phase 1 for exactly this surface).
- **Write/lifecycle actions stay on the existing module routes** — the workspace deep-links into them. Self-scoped `/me/statements` endpoints are untouched; the renter portal gains the computed account statement.

### Build order
1. **Owner side + infra seam** — shared port/DTO/endpoint over the existing owner reads. Lowest risk, no new compute. *(Safe now.)*
2. **Renter Account Statement reader** — the computed ledger (§4) over invoices/payments/credits; wire `GET /api/v1/statements` (renter) + renter-portal self-service; `renter_account_statement_modern.hbs` for PDF.
3. **FE Statements workspace** — list with a party-type filter (Renters / Owners), deep-linking to per-statement views and actions.
4. **Terminology pass** — rename renter-facing "statement"/"avis" EN labels to "Rent Notice"; re-point the live KCRA template to `rent_notice_*`.

---

## 7. Follow-ups

### Committed — the immediate next increment (do not let it hang)
- **Document-type rename** — retire the misnamed `renter_statement` enum value: map the per-period Rent Notice to `notice` (the existing `TypeNotice`) and the cumulative statement to `statement`. Touches the render path (`invoice_service_render.go:26,188`), the `numbering` scheme (the `AV-` sequence keys off `renter_statement`), the `financial.renter_statements` reader, and a migration of existing `documents` rows off `renter_statement`. Backend increment, integration-tested.
  - **Sequencing (decided 2026-10-16):** deferred out of the first template/read-layer drop *only* to keep that drop non-disruptive — **not** shelved. It is the **next** backend increment, landing **right after the templates + read layer and before any new Statements-workspace feature work**. A `notice`-typed template with a `renter_statement`-typed render path would break the avis, so the template upload stays `renter_statement` until this increment flips render path + numbering + rows together. Tracked in `docs/BACKLOG.md`.

### Later / out of scope
- **Facture for commercial/VAT leases** — the *facture* path in notice-first tenants (a tax-compliant invoice variant) is a separate item.
- **Issued (numbered) renter account statement** — if a dated, numbered account statement is ever required, snapshot + number via the shared `numbering` package.
- **Owner statement numbering** — owner statements use a module-local `STMT-…` generator (not gap-free, not the shared service); unifying it onto `numbering` is a separate write-path increment.
- **Endpoint rename** `renter-statements` → `rent-notices` — a later API-naming cleanup (behind alias), to match the terminology. Pairs naturally with the document-type rename above.

---

## 8. Verification & rollout
- **Templates:** upload `rent_notice_modern.hbs` and `renter_account_statement_modern.hbs` to the Dev KCRA DB; render-verify via the Generate Document flow / preview against a real renter (e.g. a KCRA lease with arrears + partial payments), per `feedback_test_with_real_tenant_user` and `feedback_smoke_on_populated_db_not_testcontainer`.
- **Account statement correctness:** opening + Σ debits − Σ credits = closing, and closing = the lease's live outstanding from `ArrearsForLeaseBefore` + current. Cross-check against the Rent Notice's arrears total and the lease Payment Summary (doc 22's single-source guarantee).
- **Read seam:** unit tests for the two adapters; integration test that `GET /api/v1/statements` returns owner + renter rows under `agency_financials:view` and is denied without it.
- **Lanes:** `make test-unit` + targeted `make test-integration` for the financial/owner packages; branch `feat/renter-account-statements`, no push until green and "push it".
