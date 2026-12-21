# Payment Center Architecture

| Version | Date | Change |
|---|---|---|
| 1.2 | 2026-12-12 | A payout ends at Paid (the validate step is removed); mobile money is Paid when sent; owners get the agency's payout notice (2, Payout notice). Imported statement lines to sort out are an item of Approvals and exceptions (2); the Owner advances review tab is gone. |
| 1.1 | 2026-12-11 | Every advance needs the agency owner by default (the built default let advances up to 150,000 through); agency approval settings added to the known gaps. New Disbursement lists every vendor (4.3). Owner advances page gets New advance (2). |
| 1.0 | 2026-12-09 | First version: the Payment Center as built in agency workflows wave 2 (funds read model, batches with a funding plan, approvals and exceptions, recovery plans, vendor payments of approved bills, live updates). |

**Status:** current. This document describes what is built. Design history and the decisions behind it live in the proposals it supersedes or extends:

- `docs/proposals/agency/payments/owner-funds-before-payout.md`: the funds model and the decisions taken (still the decision record).
- `docs/proposals/agency/payments/payment-center-disbursements.md`: the original May 2026 redesign. Its payee types and status machine still hold; its screen layout and its vendor and renter payment endpoints are superseded by this document.
- `docs/architecture/account-ledger-swad.md`: the ledger every payment posts to.
- `docs/architecture/expense-module-architecture.md`: bills (expenses), their approval and their accrual.

---

## 1. Purpose and vocabulary

The Payment Center is where an agency pays money out: to owners (their rent, less commission and costs), to vendors (approved bills), to renters (refunds), to the tax authority, and to anyone else. It answers three questions, one per main tab:

| Tab | Question | Content |
|---|---|---|
| **Funds** | Who can be paid, how much, and who owes the agency? | One line per owner, worked out from the ledger. Nothing has been created yet. Owners only. |
| **Payables** | What is on its way out, and at which step? | Disbursements created and not finished (draft, awaiting signature, sent), and approved bills not paid yet. Every payee type. |
| **Batches** | Which groups of payments were prepared together? | Batches, their rows, funding plan, status, and the sending instructions. |
| **Approvals and exceptions** | What needs a decision or a fix? | Advances and recovery plans to approve, signatures, missing bank details, failed payments, and monitoring items. |
| **History** | What was paid? | Confirmed (and stopped) payments and paid bills, by period. |

Money moves left to right: Funds → (prepare) → Payables → (sign, send, confirm) → History.

Terms used throughout (UI in English and French):

| Term | French | Meaning |
|---|---|---|
| Disbursement | Versement | One payment out, to one payee. |
| Available | Disponible | What an owner can be paid now (section 3). |
| Batch | Lot | Several owner disbursements prepared together under one funding plan. |
| Advance | Avance | Agency money paid to an owner above their Available, recovered from later collections. |
| Recovery plan | Plan de remboursement | Instalments by which an owner who owes the agency repays it. |
| Bill | Facture | An expense to pay to a vendor or another recipient. |

## 2. Domain model

```mermaid
erDiagram
    PAYMENT_BATCH ||--o{ PAYMENT_BATCH_ROW : has
    PAYMENT_BATCH_ROW |o--|| DISBURSEMENT : "pays from funds"
    PAYMENT_BATCH_ROW |o--o| OWNER_ADVANCE : "pays above funds"
    DISBURSEMENT ||--o{ DISBURSEMENT_PAYMENT : "settled by"
    DISBURSEMENT ||--o{ DISBURSEMENT_BILL : "pays (vendor)"
    DISBURSEMENT_BILL }o--|| EXPENSE : bill
    DISBURSEMENT }o--o| PARTY_ACCOUNT : "paid into"
    OWNER_RECOVERY_PLAN ||--|{ RECOVERY_INSTALMENT : schedule
    PAYMENT_EXCEPTION_ASSIGNMENT }o--|| DISBURSEMENT : "about (by key)"
```

### Disbursement (`financial.disbursement`)

One payment to one payee: `payee_type` (owner, vendor, renter, tax_authority, other), `payee_id`, a frozen `payee_snapshot`, `amount` (minor units), `method` (bank_transfer, mobile_money, cash, check, wire_swift, other) and an optional account to pay into (`destination_id` plus a frozen `destination_snapshot`).

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> pending_signature: request_signature
    pending_signature --> deposited: mark_deposited (Sent)
    pending_signature --> confirmed: mark_deposited, mobile money (Paid)
    deposited --> confirmed: confirm (Paid)
    confirmed --> [*]
    draft --> cancelled: cancel
    pending_signature --> cancelled: cancel
    draft --> failed: fail
    pending_signature --> failed: fail
    deposited --> failed: fail
```

| Status | UI | Meaning | Who moves it on |
|---|---|---|---|
| `draft` | Draft | Prepared, editable. | Staff send it for signature. |
| `pending_signature` | Awaiting signature | Waiting for the signatory. | Staff record it as sent once signed, alone or with its batch. |
| `deposited` | Sent | Money left the agency; the ledger is posted. | Staff mark it paid when the bank confirms the money arrived (a reference or document). |
| `confirmed` | Paid | The payee has the money. Final. | Nobody: the payout is done, and an owner gets the payout notice. |
| `cancelled` / `failed` | Cancelled / Failed | Stopped. Final. | Cancel only before sending; fail any time before Paid, and never once a payment is recorded. |

All transitions go through `PATCH /disbursements/{id}` with an `action`. Each runs in one transaction that locks the row (`GetByIDForUpdate`), applies the domain transition, posts the ledger when money leaves, and saves.

- **Sent** (`mark_deposited`) is the moment money leaves: the ledger is posted then, with the deposit reference or document as proof. A disbursement can also be settled by several partial payments (`POST /disbursements/{id}/payments`, table `financial.disbursement_payments`); each posts its share.
- Cancel and fail are refused once a payment is recorded (`disbursement_has_payments`), so money that left is never undone by a status change; a reversal goes through the ledger.
- **Paid** (`confirmed`) records that the payee received it, and ends the payout. Mobile money clears when sent: marking a mobile money payout sent (on its own, by its last partial payment or with its batch) also marks it paid, the send reference standing as proof. A bank transfer or a cheque stays Sent until someone marks it paid.
- There used to be a last step, `validated`, after `confirmed`. It checked and posted nothing, so it was removed (migration `20261212102609`): validated payouts became `confirmed`, keeping `validated_at`. Imported payouts are created `confirmed`.
- **Payout notice.** Reaching Paid raises `disbursement.paid`, written to the outbox in the transition's transaction (stream `financial-events`). `DisbursementPaidNoticeHandler` (inbox-idempotent) runs `PayoutNoticeService`: for an owner, it renders the agency's `payout_notice` template (documents module, Handlebars; variants `email`, `sms`, `whatsapp`, English and French; an agency rewords it by cloning the platform's) and sends it on every channel the owner has an address for, greeting them with their salutation ("Mme Christelle Flora Adjo"). The email's `<title>` is its subject; SMS and WhatsApp are plain text. The template gets the amount, any agency advance paid with it, the method, the reference, the day and the agency's name. Each notice, sent or failed, is recorded in `financial.payout_notices`: one row per payout and channel, with where it went, the text (the subject for an email) and the error when it failed. A failed channel is not retried, so a redelivered event never sends the others twice. Imported payouts announce nothing.
- A bank transfer or mobile money disbursement with no account gets the payee's primary payout account of that kind when created, sent for signature or sent. With none, it appears under missing bank details.

### Batch (`financial.payment_batches`, `financial.payment_batch_rows`)

Prepared from the Funds tab for several owners at once. Each row carries the owner, the amount, the method, and the **funding plan**: how much comes from the owner's Available and how much is an agency advance.

- The part within Available becomes a draft disbursement, created under the owner's lock (section 5).
- The part above it becomes an owner advance request (agency funds), waiting for the agency owner's approval.
- The server never decides an advance. If the owner's funds changed since the plan was shown, the batch is refused (`batch_funds_changed`) and the screen asks again.
- Status is derived from the rows: awaiting_approval, ready, sending, completed, cancelled, failed.
- `PATCH /payment-batches/{id}` actions: `request_signature`, `mark_sent` (one reference for all rows), `retry_failed`, `complete`.
- A disbursement whose batch advance is not paid yet cannot be sent on its own (`disbursement_sent_with_batch`): the advance and the funds part leave together, as one payment to the owner.
- Each row exposes `destination_label`; the Batches tab turns the batch into sending instructions (a list or CSV for the bank or the mobile money operator).

### Owner advance (`financial.owner_advances`)

Agency money paid to an owner. Every advance needs the agency owner's approval (`financial:advance_approve`). Approval is refused when it would take the agency funds available below zero (`agency_funds_insufficient`, checked under a per-agency lock). A batch advance is approved without being paid and is paid when its batch is sent. Recovery from later collections is recorded in `financial.owner_advance_recoupments`.

Staff start an advance on its own in two places, both using the same advance dialog: the owner's page (Advances tab), and New advance on the Owner advances page. New advance first lists the owners with what each has available and any advance still to recover; an owner who owes the agency cannot be chosen. Paying an owner more than they have available goes through New Disbursement instead, which turns the extra into a batch advance (4.2).

### Recovery plan (`financial.owner_recovery_plans`, `financial.owner_recovery_plan_instalments`)

An owner whose costs exceed their collections owes the agency. A recovery plan spreads that debt over instalments set in an agreement:

- Statuses: `requested` → `approved` | `rejected` | `cancelled`. `completed` is derived: every instalment has fallen due.
- Approve and reject need `financial:advance_approve`. A requested plan can be withdrawn by its proposer or the approver; an approved plan only by the approver.
- One open plan per owner, enforced under the owner's lock. Approval re-checks the debt (`recovery_plan_exceeds_debt` when the owner now owes less than the plan).
- Once approved, instalments not yet due are left out of what the owner owes now (section 3).

### Bill (`financial.expenses`)

Bills are expenses: created by hand, from a recurring schedule or from a closed maintenance work order; submitted; approved. **Approval posts the accrual**: the cost is charged to whoever bears it (owner, agency or renter) and owed to the vendor. An owner-borne bill therefore lowers the owner's Available from the moment it is approved, so the same money cannot also be paid to the owner. See `expense-module-architecture.md`.

A bill is paid in one of two ways, both from Payables › Bills › **Pay**:

1. **Prepare payment** (vendor bills): a vendor disbursement naming the bill (section 4.3). It goes through signature, an account, sending and proof like any other payment.
2. **Already paid** (cash, paid outside the app, or a bill with no vendor): `PATCH /expenses/{id}` `mark-paid` with the day, method and reference. The payment is posted at once.

### Vendor payment (`financial.disbursement_bills`)

A vendor disbursement must name the approved bills it pays (`bill_ids`); its amount is their total. The link table keeps `(disbursement_id, expense_id, amount, currency, released_at)` with a unique index on `expense_id` where `released_at IS NULL`: a bill is in at most one payment under way. Cancelling or failing the disbursement sets `released_at`, which frees the bills.

While a payment is under way, the bill carries `payment_in_progress` (disbursement id and status), shows "Payment in progress" in Payables, and cannot be marked paid or voided by hand (`expense_payment_in_progress`).

### Payment accounts (`financial.party_accounts`)

One table holds every account money is paid into or collected on: agency collection accounts and the payout accounts of owners, vendors, renters and the tax authority (`holder_type`, `holder_id`, `purposes`, `kind`, details with account numbers encrypted, `is_primary`, `is_verified`). Owners manage theirs on the owner page; vendors on the vendor page (Payment accounts tab); the New Disbursement dialog can add one for any payee.

### Approvals and exceptions (`GET /payment-exceptions`, `financial.payment_exception_assignments`)

The queue is a read model (a UNION over the tables above), not a table of its own. Each item has a `key` (`<kind>:<entity_id>`), a `group` and a payee:

| Kind | Group | When |
|---|---|---|
| `advance_approval` | approval | An advance waits for the agency owner. |
| `recovery_plan` | approval | A recovery plan waits for the agency owner. |
| `signature` | approval | A disbursement waits for a signature. |
| `missing_bank` | exception | A bank transfer or mobile money payment whose payee has no account for payouts. |
| `failed_payment` | exception | A payment failed in the last 60 days. |
| `owes_agency` | monitoring | An owner owes the agency (instalments of an approved plan not yet due are left out). |
| `waiting_clearance` | monitoring | An owner's collections are not cleared yet. |
| `statement_line` | exception | An imported owner-statement line the import could not place (`financial.review_items`): see below. |

`payment_exception_assignments` stores what people add to an item: assignee, note, resolution (resolved or dismissed, with who and when). `PATCH /payment-exceptions/{key}` actions: `assign`, `unassign`, `note`, `resolve`, `dismiss`, `reopen`. A closed item opens again by itself when its amount changes. Assigned items appear in the assignee's My Work; monitoring items only when assigned.

**Statement lines to sort out.** When importing an agency's old owner statements, a line the rules cannot place (no rule matches, two meanings, a date before the import period, a statement that does not add up) is held: the money is taken out of agency cash into `under_review`, charged to no one. It appears in the agency queue, unassigned, with its text and why it was held. **Sort out** (`PATCH /financial/review-items/{id}`, `decide`, final) names the owner and what the line was, each recorded dated as the line, and releases the hold:

| Outcome | Records |
|---|---|
| Expense charged to the owner | An owner expense (category chosen). |
| Expense the agency pays | An agency expense. |
| Advance to the owner | A trust-funded advance, recovered from rent. |
| Payment to the owner | A completed payout (owner_period_payout), shown in History. |
| Settled before go-live / Duplicate | Nothing: the opening balances already include it, or it was imported twice. |

A statement line cannot be resolved or dismissed (`statement_line_needs_sorting`): that would leave the money charged to no one. Lines come only from imports; there is no manual hold.

## 3. The owner funds read model

`GET /accounts/owners/funds` (all owners) and `GET /accounts/owners/funds/{owner_id}` (one owner, with the lines behind each figure) are computed from the ledger on each read, as of a date (`as_of`, default today). There is no stored balance to drift.

| Figure | Definition |
|---|---|
| `balance` | Sum of the owner's ledger legs up to `as_of`: carried over + collected − commission − deductions (approved owner-borne bills, advance recoveries) ± adjustments − payouts. |
| `in_progress` | Owner disbursements in draft or awaiting signature (reserved, not posted yet). |
| `not_cleared` | Renter payments received but not cleared yet (cheques, transfers waiting for the bank). Shown, not deducted twice. |
| `deferred` | Instalments of approved recovery plans falling due after `as_of` (plan decided by then and not cancelled). |
| `available` | `balance + deferred − in_progress` |

Status per owner: `owes_agency` when `balance + deferred < 0`; otherwise `in_progress`, `waiting_clearance`, `ready` or `nothing_to_pay`.

The same read model is the gate. An owner disbursement (single or batch row) may not exceed `available`. More than that is either refused (`409 INSUFFICIENT_CLEARED_FUNDS`) or, from the screens, turned into a one-owner batch with an agency advance for the difference.

## 4. Money flow and ledger postings

Every movement is a transaction in `financial.transactions` projected inline (same database transaction) into ledger legs by the ledger projector. The legs below are the economic effect; see `account-ledger-swad.md` for buckets and account types.

### 4.1 Owner payout from funds

```mermaid
sequenceDiagram
    participant U as Agency staff
    participant API as Payment Center API
    participant DB as Database
    U->>API: POST /payment-batches (rows with funding plan)
    API->>DB: lock owner, read Available, create draft disbursement
    U->>API: PATCH batch request_signature
    U->>API: PATCH batch mark_sent with reference
    API->>DB: disbursement deposited, ledger owner payout posted
    U->>API: PATCH disbursement confirm
```

| Event | Posting |
|---|---|
| Disbursement created | None. It counts in `in_progress`. |
| Sent | Owner account debit (payout), agency cash out. Category `owner_period_payout`. |
| Partial payment | The same, for the part paid. |
| Cancelled or failed before sending | None. |

### 4.2 Owner payout with an agency advance

| Event | Posting |
|---|---|
| Advance approved (batch) | None; approved, not paid. Shown in agency funds as approved and unpaid. |
| Batch sent | The funds part as in 4.1, plus the advance: agency owner-advances bucket up, agency cash out (`owner_advance_disbursement`). |
| Later collections | Recoupment: the owner's collections first repay the advance (`owner_advance_recoupments`). |

### 4.3 Vendor payment of approved bills

```mermaid
sequenceDiagram
    participant U as Agency staff
    participant API as Payment Center API
    participant DB as Database
    U->>API: PATCH /expenses/{id} approve
    API->>DB: accrual posted, owed to the vendor
    U->>API: POST /disbursements vendor with bill_ids
    API->>DB: lock bills, check them, create draft and links
    U->>API: PATCH disbursement request_signature
    U->>API: PATCH disbursement mark_deposited with reference
    API->>DB: each bill marked paid, each bill payment posted
    U->>API: PATCH disbursement confirm
```

| Event | Posting |
|---|---|
| Bill approved | Accrual, by bearer: owner (or agency, or renter) debited, vendor account credited (owed to the vendor). |
| Vendor disbursement created | None. The bills are linked and shown in progress. |
| Sent | For each bill, the bill's payment: vendor account debited (no longer owed), agency cash out (source `expense_payment`, idempotent per bill). The bill is marked paid with the day, the method (when it is one of the agency's payment methods) and the reference. The disbursement keeps the first payment's transaction id; it posts nothing of its own. |
| Cancelled or failed | None. The bills are released. |

A vendor disbursement is paid in one go: partial payments are refused (`DISBURSEMENT_PAYS_BILLS_IN_FULL`).

In New Disbursement, the Vendor list shows every active vendor. Vendors with approved bills to pay come first, with the total to pay. A vendor with no approved bill is listed after them but cannot be chosen; its row links to the bill form with the vendor filled in. The dialog reads every approved bill, page by page.

Before wave 2, a vendor disbursement posted under category `vendor_payment` with source `disbursement`, which the projector read as a new accrual (agency debited, vendor credited) instead of a payment. Requiring bills and posting each bill's payment removes that path.

### 4.4 Other payees

| Payee | Where the money comes from | Posting when sent |
|---|---|---|
| Renter | The deposit held for the renter (funding source `deposit`) | Category `renter_refund`. |
| Tax authority | Tax withheld from owners (`tax_withheld`) | Category `tax_payment`. |
| Other | Agency funds (`agency_funds`); a reason is required | Category `manual_adjustment`. |

These three still take a typed amount (section 11).

## 5. Concurrency and consistency

| Guard | Key | Protects |
|---|---|---|
| Owner lock | `pg_advisory_xact_lock(hashtextextended(tenant:owner, 0))` | Reading Available and creating a disbursement, batch row or recovery plan for that owner happen one at a time, so two screens cannot both spend the same funds. |
| Agency funds lock | per agency | Approving agency-funded advances one at a time against the agency funds available. |
| Disbursement row lock | `SELECT … FOR UPDATE` | One transition at a time per disbursement; the ledger post and the status change commit together. |
| Bill row locks | `SELECT … FOR UPDATE` on the expenses, plus the unique open-link index | A bill cannot be put in two payments under way, nor approved, voided or paid while being added. |
| Idempotency keys | `disbursement:<tenant>:<id>`, `expense_payment:<expense>` | A retried send never posts twice. |

Writes that must agree run in one tenant transaction (`TxManager.WithinTenantTx`). Repositories enlist in the transaction carried by the context (`InTenantTx`), so a nested write joins it in a savepoint rather than opening a new connection. Every Payment Center table has row-level security keyed on `app.current_tenant()` with `FORCE`.

## 6. Approvals and permissions

| Action | Permission |
|---|---|
| View funds, payables, batches, history, the queue | `financial:read` |
| Prepare a disbursement, a batch or a recovery plan | `disbursements:prepare` |
| Transition a disbursement, record a partial payment | `financial:update` |
| Act on a batch (signature, sent, retry, complete) | `financial:create` |
| Assign, note, resolve, dismiss, reopen an exception | `financial:update` |
| Approve or reject an advance or a recovery plan | `financial:advance_approve` (agency owner), checked in the handler |
| Approve a bill, mark it paid, void it | `financial:update` |

All advances need the agency owner's approval, whatever their size.

## 7. Live updates

Any successful write under the Payment Center's paths (`/disbursements`, `/payment-batches`, `/payment-exceptions`, `/owner-recovery-plans`, `/payment-destinations`, `/expenses`, `/payments`, `/invoices`, `/accounts/`, owner advances and owner bank accounts) publishes `payment_center.changed` on the financial SSE stream (`GET /sse/financial`, event `financial_update`, no data). Open Payment Center screens refetch the tab they show. The page shows a "Live" badge while connected.

## 8. API surface

| Area | Endpoints |
|---|---|
| Funds | `GET /accounts/owners/funds`, `GET /accounts/owners/funds/{owner_id}`, `GET /accounts/agency/funds` |
| Disbursements | `POST/GET /disbursements`, `GET/PATCH /disbursements/{id}`, `GET/POST /disbursements/{id}/payments`, `GET /disbursements/kpis` |
| Batches | `POST/GET /payment-batches`, `GET/PATCH /payment-batches/{id}` |
| Approvals and exceptions | `GET /payment-exceptions`, `PATCH /payment-exceptions/{key}` |
| Recovery plans | `GET/POST /owner-recovery-plans`, `GET/PATCH /owner-recovery-plans/{id}` |
| Advances | `GET/POST /owners/{id}/advances`, `PATCH /owners/{id}/advances/{advance_id}` |
| Bills | `GET /expenses` (with `payment_in_progress`, `paid_from`/`paid_to`, `amount_total`), `PATCH /expenses/{id}` |
| Accounts | `GET/POST /payment-destinations`, `GET/PATCH/DELETE /payment-destinations/{id}` |
| Removed | `POST /payments/vendor` answers 410 (use a vendor disbursement) |

Errors are returned as codes; the screens translate them. The OpenAPI spec (`docs/api/openapi.yaml`) and `docs/api/CHANGELOG.md` are the reference for shapes and codes.

## 9. Code map

| Layer | Where |
|---|---|
| Domain | `internal/modules/financial/domain`: `disbursement.go`, `disbursement_payment.go`, `expense*.go`, `party_account.go`, owner advance types |
| Services | `application/services`: `disbursement_service.go`, `disbursement_bills.go`, `disbursement_batch_service.go`, `owner_funds_service.go`, `payment_exception_service.go`, `owner_recovery_plan_service.go`, `expense_service.go`, `owner_advance_service.go` |
| Queries (sqlc) | `infrastructure/sqlc/queries`: `owner_funds.sql`, `disbursement_batches.sql`, `payment_exceptions.sql`, `owner_recovery_plans.sql`, `disbursement_bills.sql` |
| Ledger | `infrastructure/events/ledger_projector*.go` |
| HTTP | `presentation/handlers`: `disbursement_handler.go`, `payment_batch_handler*.go`, `expense_handler.go`; routes in `presentation/routes` |
| Live updates | `internal/modules/realtime/signals/payment_center.go` |
| Screens | `frontend/maagi-ui/src/features/financial`: `views/PaymentCenterView.vue`, `components/funds`, `components/payables`, `components/batches`, `components/approvals`, `components/recovery`, `components/disbursements/RecordDisbursementModal.vue`; vendor accounts in `features/expenses/components/VendorPaymentAccounts.vue` |

## 10. Testing

| Level | What | Where |
|---|---|---|
| Unit (Go) | Funds summary and status, batch planning, recovery plan rules, bill checks (`checkBills`), handler error mapping | `*_test.go` next to each service and handler |
| Integration (Go, Postgres) | Batches under the owner lock, recovery plans, the vendor bill payment lifecycle (in progress, cancel releases, send pays each bill and posts its payment), disbursement lifecycle | `internal/modules/financial/integration_tests` |
| Unit (Vue) | Every tab, the New Disbursement dialog per payee type, bills Pay menu, recovery plan dialog and panel, vendor payment accounts | `__tests__` next to each component |
| API smoke | 15 steps on a test agency, from a funds credit to a confirmed batch, supplier and vendor bills, recovery plan, other payees, missing bank details, failed payment, exception lifecycle | `scripts/ops/smoke-e2e-payment-center.sh` |
| Browser (live) | Every tab opens; the dialog for an owner, a vendor's bills and another payee; Pay → Prepare payment from Payables; a vendor payment account | `frontend/maagi-ui/tests/e2e/live/payment-center.live.ts` |

The smoke and the live browser suite run against a real API on a test agency (never a production agency) and undo or label what they create.

## 11. Known gaps and next increments

| Gap | Today | Next increment |
|---|---|---|
| Tax withheld has no running balance | Tax withheld appears on owner statements only; paying the tax authority takes a typed amount. | A tax-withheld liability in the ledger, filled when owner statements withhold tax, so the dialog offers "periods to pay" and the amount comes from it. |
| Renter refunds are not tied to credit | A renter payment takes a typed amount described as paid from the deposit held. Renter credit lives in its own bucket (`renter_credit`) but no refund consumes it. | A refund that consumes renter credit or the deposit held, with its own posting. Move-out settlement remains the main source of deposit returns. |
| Approval amounts are not agency settings | Every advance needs the agency owner (the default of `AdvancePolicy`); the policy is not stored per agency. | Agency settings in Settings › Approvals: approve advances always or above an amount (one rule for every advance, payout or not), pay advances from trust cash on or off. |
| "Other" payments are not approved | A reason is required; there is no approval step. | An approval kind for other payments, like advances, before they can be signed. |
| Vendors in batches | Vendor payments are prepared one vendor at a time. | Add vendor payments to a batch so one sending file covers owners and vendors. |
| Renter refund endpoint | `POST /payments/renter-refund` still posts its own transaction outside disbursements. | Retire it once renter refunds are tied to credit. |
