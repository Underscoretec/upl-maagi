# Owner financing implementation plan

Statement-line attributes, the review bucket, partial payouts, the advance register, loans and the sale settlement.

Design: [14-owner-advances-and-loans.md](../../../../proposals/customizations/14-owner-advances-and-loans.md).

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-11-21 | First plan: 11 increments against the current code, December go-live scope (increments 1–7), and the progress tracker. |
| 0.2 | 2026-11-21 | Increment 1 built. Cost type is derived from the category instead of stored; `payment_reference` added; imports never create vendors; the statement template layout moves to increment 2. |
| 0.3 | 2026-11-21 | Increment 3 built. Payments sit under the existing payout lifecycle; the disbursement method stays as the planned method. |
| 0.4 | 2026-11-21 | Increment 4 built. The advance payout now posts inline; agency-funded advances draw on agency earnings; the approval permission is backed in the database catalog; fixed a ×100 money conversion in the advance handler. |
| 0.5 | 2026-11-21 | Increment 5 built on model B (advance held apart from the owner balance); `owner_advances` bucket; fixes increment 4's agency-funded posting. |
| 0.6 | 2026-11-21 | All work combined on one branch (reconcile script, ledger money in/out, owner financing). Increment 2 built: review bucket, decisions through normal paths, trust breakdown rows, statement template. |
| 0.7 | 2026-11-21 | Increment 6 built: statement-line rules (platform, CI, agency), splitter, review and advance imports. Costs funded by an advance are carried on the owner balance for now; posting them to owner_advances is committed next. |
| 0.9 | 2026-12-12 | Review rework (§2): lines come only from imports and are sorted out from Payment Center › Approvals and exceptions (kind `statement_line`, agency queue, unassigned); outcomes add payment to the owner, settled before go-live and duplicate; move, ask and the manual hold are removed, and the Owner advances review tab is gone. |
| 0.8 | 2026-12-12 | The splitter reads the export's expense category first (`source_categories` in the platform rules). Owners don't collect rent: rent lines are the owner's own rent paid for them, an advanced rent payout, or the cost they paid for. A payout is dated by its statement, so it never goes to review for naming an earlier date. |

## Scope for the December 2026 go-live

| Status | Increments |
|---|---|
| In scope | 1–7 |
| Committed immediately after go-live | 8 (settings UI and owner portal), 9 (loans), 10 (sale settlement) |
| Follows 10 | 11 (rule learning) |

Until increment 8, settings resolve from platform defaults through the customizations resolver, with no settings screen.

## Dependencies

- **Increment 2 depends on the trust cash breakdown** (`newAgencyTrustBreakdown`, `TrustTotals`, `TrustCashBreakdown.vue`). That work is on branch `feat/ledger-money-in-out`, which is not merged yet. It ships in the PR together with the import reconcile script, after the January–August re-import. Increment 2 starts after that PR merges.
- **Gate for every increment:** unit and integration lanes pass locally, plus a smoke test on the populated dev DB. Then a KCRA re-import (increment 7) runs before the PR is opened.

## Current code (what each increment builds on)

| Area | Where | State |
|---|---|---|
| Advance record | `financial/domain/owner_advance.go`; tables `financial.owner_advances` and `financial.owner_advance_recoupments` | The lifecycle is complete. Recovery modes: full, percentage, fixed amount. There is only a `FeeAmount`; it is not posted. No kind, interest, due date, drawdowns or funding source. |
| Advance service | `owner_advance_service.go` (Request, Approve, ApproveAndDisburse, WriteOff, RecoupFromPayment L541) | Disbursement posts the principal only. |
| Advance routes | `financial_routes.go` L422–457 (agency and portal) | Live, but no screen uses them. |
| Recovery hook | `payment_service.go` L916 (legacy path only) | The invoice-first path (`invoice_ledger_poster.go` `postOwnerAgencyLegsForAllocation` L419 → `LedgerService.PostRentCollectionSplit`) never recovers. |
| Advances screen | `features/owners/views/OwnerAdvancesView.vue` | Not routed. It calls the portal API with raw `fetch`. |
| Owner expenses | `financial/domain/expense.go`, `expense_service.go` | Has a category and a bearer. No channel, recipient or funding source. MarkPaid carries only the payment date. |
| Payouts | `financial/domain/disbursement.go` | One amount and one method per disbursement. The method is a hardcoded enum, not the payment-method catalog. |
| Payment methods | `shared/customizations/payment_method.go` | Country pack catalog with tenant override. |
| Owner statement | `owner/application/services/aggregator/owner_statement_aggregator.go`; template `owner_account_statement_modern.hbs` | No advance, review or payment-split lines. |
| Expense import | `expense_import_processor.go`; `expenses-mapping-proprietaires.json` | Every line gets category `other`. The `modepaiement` and `deduire` columns are never read. |
| Sales | `sales_offer_service.go` AcceptOffer; `financial_adapter.go` `PostSaleCommissionEntry` | Commission only. `Complete()` is never called, and the net-proceeds adapter has no callers. |
| Settings | `shared/customizations/registry.go` | Example: `statements.owner.attribution_basis`. A new setting needs entries in the registry, `scope.go`, `key_aliases.go`, `config_knob_apply.go`, `tenant_l2_store.go` and doc 09. |
| Permissions | `financial_routes.go` | Only `financial:read/create/update/delete`. `finance_manager` holds `financial:*`. |

## Increments

### 1. Statement-line attributes

- **Domain:** value types `LinePurpose` (with owner-cost type), `FundedBy`, `PaymentChannel` and `Recipient`, in `financial/domain/statement_line_attributes.go`. `PaymentChannel` validates against the tenant's payment-method catalog. Mobile money provider names are channel details.
- **Schema:** migration `20261121181140_expense_statement_line_attributes.sql` adds `purpose`, `funded_by`, `channel`, `channel_detail`, `payment_reference`, `recipient_type` and `recipient_name` to `financial.expenses`, with CHECK constraints.
  - Existing rows are filled from `bearer_type` and the vendor fields: owner and passthrough rows become `owner_cost` funded by the owner, agency rows `agency_cost`, renter rows `renter_charge`; a vendor becomes the recipient. `purpose` is then NOT NULL.
  - The cost type is not stored: `ExpenseCategory.CostType()` derives it (utilities, tax, legal, works, service, other).
  - Purposes also cover non-owner lines (`agency_cost`, `renter_charge`). Payouts, agency charges and advance recovery are not expense purposes: payouts are disbursements (increment 3), commission is computed, recovery lives on the advance (increment 5).
- **Service:** `expense_service.go` Create, Update and MarkPaid accept the attributes. `MarkExpensePaidRequest` gains a channel, a channel detail and a reference. Channels are checked against the tenant's payment-method catalog through `SetChannelValidator`, wired in `financial_routes.go`. If no validator is wired, any expense with a channel is refused rather than stored unchecked.
- **Import:** the expense import maps the seven columns (and `transform.py` passes them through). It **never creates vendors**:
  - a `vendor_name` is linked only to an existing vendor with exactly that name;
  - otherwise the name is kept as the recipient name, with `vendor_unmatched` in the row metadata;
  - a third-party recipient is never looked up as a vendor.
- **API:** the expense create and update payloads gain the attributes (snake_case). Error codes, not messages.
- **UI:** the expense form adds purpose, cost type, channel and recipient. The owner Expenses tab shows them.
- **Statement:** aggregator lines and the template data carry purpose, cost type, funding, channel and recipient. The template layout that groups lines by purpose is part of increment 2, which also adds the "under review" note to the same template.
- **Tests:**
  - domain validation and defaults;
  - service channel checks and mark-paid;
  - import never creating vendors;
  - pgx round-trip of the new columns (sqlc pilot);
  - the migration fill and rollback, checked on a throwaway database with rows for each bearer.

### 2. Review bucket

- **Ledger:** new agency bucket `under_review` and categories `review_hold` / `review_release` (migration `20261121201140_review_bucket.sql`).
  - Trust identity: cash + owner advances + under review = owner payables + deposits + other + renter credit + commission.
  - A hold credits `under_review` and debits cash (the line was paid, charged to no one). A release reverses it.
  - Both are dated as the original line, projected inline and keyed per item.
- **Decisions create the real record through its normal path**, dated as the line, then reverse the hold:
  - owner cost: an owner-borne expense, approved and paid;
  - agency cost: an agency-borne expense;
  - advance to the owner: `OwnerAdvanceService.RecordPaidAdvance`, a trust-funded advance posting cash into `owner_advances`.
  - payment to the owner: a completed payout (`owner_period_payout` transaction plus a Paid disbursement, shown in Payment Center History);
  - settled before go-live, or duplicate: nothing is recorded, only the hold is released.
  - So owner balances, statements and expense reports need no special handling.
- **Domain:** `ReviewItem` in `financial.review_items` (FORCE RLS). It records:
  - the reason (`no_rule`, `purpose_conflict`, `outside_period`, `statement_total_mismatch`) and its detail. `party_mismatch` and `manual` remain valid for older rows but nothing produces them;
  - the source (`import` with a unique source ref, so an import re-run never holds a line twice);
  - the suspected owner, proposed classification, decision, decided by and at, and the hold and release transactions.
- **Workflow:** an import holds the lines it cannot place. They appear in Payment Center › Approvals and exceptions as `statement_line` items, in the agency queue with no assignee (anyone with access can take one or add a note). **Sort out** is the only action, and it is final: it names the owner (the suggested one by default) and what the line was. A statement line cannot be resolved or dismissed. Who sorts out: `financial:review_decide`.
- **API:**
  - `GET /api/v1/financial/review-items` (items, total and the open summary per reason; `financial:read`);
  - `GET /api/v1/payment-exceptions` lists the open lines (kind `statement_line`, with the reason, text and suggested category);
  - `PATCH /:id` with `action: decide` (`financial:review_decide`).
- **Permission:** `financial:review_decide`, backed like `financial:advance_approve`:
  - tenant roles (`agency_owner`, `agency_admin`);
  - the DB role-template catalog;
  - `permissions.json` and `role_catalog.json`;
  - the plan YAMLs.
  - `finance_manager` holds it through `financial:*`.
  - The seed tests pin 183 permissions and 765 template grants.
- **Trust breakdown:** rows "Lent to owners (advances)" (`owner_advances`) and "Paid, under review" (`under_review`). Both reduce what the cash must cover, so the difference stays at zero.
- **Statements:**
  - The PDF snapshot path now takes its expense lines from the aggregator, which covers owner costs and advance recoveries, instead of re-reading owner-borne expenses only.
  - The template (`docs/proposals/agency/templates/owner_account_statement_modern.hbs`) shows:
    - advance recoveries in their own rows ("Remboursement d'avance");
    - a tag on costs funded by an agency advance, and the channel detail;
    - a note for the owner's lines still under review.
  - The template lives in `documents.templates`. Upload it with `scripts/upload_owner_statement_template.sh` in each environment.
- **UI:** the Sort out dialog in Payment Center › Approvals and exceptions (the line, why it is held, the owner, what it was, a category or a payment method, a note) and the two trust breakdown rows. The old Under review tab on Owner advances is removed; its address opens Approvals and exceptions.
- **Tests:**
  - trust breakdown with lent and under-review amounts, agreeing with the domain identity;
  - integration: hold → buckets; duplicate source refused; decide as an owner cost for a named owner, dated as the line, with the owner now bearing it and the hold released; decide as an advance with cash leaving once; owner required; payment to the owner (a Paid disbursement in History) and lines that record nothing; the queue lists open lines and drops sorted ones;
  - template render with recoveries, the cost tag and the under-review note.

### 3. Partial payouts

- **Domain:** a signed disbursement (`pending_signature`) can be paid in several payments (`domain/disbursement_payment.go`). Each payment has an amount, a channel (a payment-method code checked against the tenant's catalog), a recipient (default: the payee; `third_party` for someone the owner designated), a date and a reference.
  - A payment can't exceed what is still owed.
  - The payment that completes the amount marks the disbursement deposited, with its own date and reference.
  - Payments are append-only.
  - Once a payout has payments, it can't be cancelled or failed.
- **Schema:** `financial.disbursement_payments` (migration `20261121183527`): FORCE RLS `tenant_isolation`, `SELECT, INSERT` for `app_user`, FK to the disbursement.
  - Every payout already posted to the ledger got one payment row, linked to its transaction.
- **Ledger:** each payment posts its own `owner_period_payout` (or the payee's category) transaction, keyed `disbursement:{tenant}:{id}:payment:{payment}`, inside the same unit of work as the payment row and the disbursement update.
  - `mark_deposited` is unchanged when nothing has been paid yet: one transaction keyed on the disbursement, plus one payment row.
  - When payments exist, `mark_deposited` pays the remaining amount as one more payment.
  - Statements and ledgers read transactions, so each payment shows as its own line.
- **Compatibility:**
  - `DisbursementMethod` stays: it is the planned method and the channel `mark_deposited` uses.
  - Imported payouts get their single payment through the import's payout mirror.
- **API:**
  - `GET /api/v1/disbursements/:id/payments` (payments, paid, remaining);
  - `POST /api/v1/disbursements/:id/payments` (`financial:update`, the same permission as `mark_deposited`).
  - Conflicts return 409 with `DISBURSEMENT_NOT_PAYABLE`, `DISBURSEMENT_HAS_PAYMENTS` or `PAYMENT_EXCEEDS_REMAINING`.
- **UI:** the payout detail lists its payments with paid and remaining amounts, and has an "Add payment" action.
- **Tests:**
  - domain rules;
  - handler mapping;
  - import mirror;
  - integration:
    - split across channels;
    - refusals post nothing;
    - `mark_deposited` pays the rest;
    - paying in one go records one payment;
  - the migration backfill and rollback on a throwaway database.

### 4. Advance register: request, funds check, payout

- **Schema:** migration `20261121185519_owner_advance_register.sql` adds `kind` (advance; loan comes in increment 9), `funding_source` (`agency_funds` | `trust`), `recovery_start` (first month rent may recover it; NULL = next settlement) and `agreement_note` to `financial.owner_advances`.
  - Existing advances posted their payout to trust cash, so they are marked `trust`. New ones default to `agency_funds`.
- **Permission:** the same migration adds `financial:advance_approve`, backed in the database as well as the files:
  - `identity.permissions`;
  - grants on every tenant's `agency_owner` and `agency_admin` roles;
  - the DB role-template catalog (`config.role_template_role_permissions`, all three plans);
  - `configs/reference/permissions.json` and `role_catalog.json` (fresh environments);
  - the plan YAMLs.
  - `finance_manager` already holds `financial:*`.
- **Policy:** `domain.AdvancePolicy`. Until increment 8 every agency gets `DefaultAdvancePolicy()`:
  - funding defaults to agency funds;
  - trust funding is off;
  - the approval threshold is 150,000.
  - The service takes a resolver (`WithAdvancePolicy`), so the settings screen plugs in without code changes.
- **Funds check:** `GET /owners/:id/advances/funds-check?amount=` and `GET /owners/me/financial/advances/funds-check`.
  - The reserve is the owner's cleared funds (rent collected less paid out), capped by their account balance, less payouts already prepared.
  - Only the shortfall (`to_advance`) is advanced. The covered part is an ordinary payout.
- **Approval:** above the threshold, approving needs `financial:advance_approve`. The handler decides it with the same check as the route middleware (`AuthMiddleware.HasPermission`) and passes it on the context. Without that, the service refuses (`advance_approval_required`, 403).
- **Trust funding:** refused at request and at approval unless the policy allows it (`trust_funding_not_allowed`, 409). The trust cap is in the policy type, but it is not enforced until the settings screen sets one.
- **Ledger:**
  - The payout is now projected inline, in the same unit of work; it used to be async only, and that path drops events while its consumer is down.
  - The transaction carries `funding_source`.
  - The projector stamps the agency leg on the commission bucket for agency funds, so trust cash is untouched; on the cash bucket for trust.
  - The trust cash breakdown rows ("Owed by owners (agency funds)", "Lent from trust") come with the breakdown branch, together with increment 2.
- **Owner costs funded by an advance:** approving an expense with `funded_by = agency_advance` records an advance:
  - already disbursed, linked to the expense's posting, posting nothing itself;
  - recovered like any other advance.
  - If recording fails, the expense stays approved and the failure is logged as an error.
- **Fix:** the advance request handler converted amounts with a fixed ×100, so 150,000 XOF was stored as 15,000,000. It now uses the currency-aware conversion.
- **UI:**
  - an Advances tab on the owner page, with the record form and its live funds check, plus approve and reject;
  - a Finance › Owner advances page;
  - `OwnerAdvancesView.vue` is routed.
- **Tests:**
  - domain (terms, funds check, policy, cost advance);
  - integration (term round-trip and defaults; trust refused; approval threshold; agency funds → commission bucket and trust → cash, posted inline; funds check);
  - migration fill and rollback on a throwaway database.
- **Not in this increment:**
  - the advance limit (months of rent share);
  - the trust cap;
  - fee and interest terms.
  - All three come with the settings screen and loans (increments 8 and 9).

### 5. Advance recovery on the invoice-first path

Decided 2026-11-21: an advance is a **separate amount owed** (model B). Paying it out leaves the owner's balance alone; recovery is an explicit posting.

- **Ledger:**
  - New agency bucket `owner_advances` (migration `20261121192718`, CHECK extended). It holds trust cash lent to owners. The trust identity is now cash + owner advances = owner payables + deposits + other + renter credit + commission (`AgencyBalances.TrustImbalance`).
  - **Payout, trust-funded:** credit `owner_advances` +X and debit cash −X. The owner leg is gone.
  - **Payout, agency funds:** nothing posts, because trust cash does not move (`OwnerAdvance.DisburseFromAgencyFunds`).
  - **Recovery** (`owner_advance_recoupment`): debit the owner −r. Then debit `owner_advances` −r (trust), or credit commission +r (agency funds: the agency is repaid out of trust).
  - This also fixes increment 4's agency-funded posting, which debited the agency's earnings alongside the owner and broke the trust by twice the amount.
  - **Guard:** the migration refuses to run where advances were already posted against owner balances. Dev has none.
- **Recovery:** `OwnerAdvanceService.RecoverFromCollection`, called by `InvoiceLedgerPoster.postOwnerAgencyLegsForAllocation` once the owner's share is credited, and by the legacy `PaymentService` path.
  - The legacy path used to shrink the posted payment instead, which also shifted commission and the renter leg. `RecoupFromPayment` is removed.
  - Order: the owner's share after commission, capped by the owner's balance, so the period's owner costs come first.
  - Advances are taken oldest first, each from its agreed start month, following its plan (all, a percentage or a fixed amount of the share). Whatever isn't recovered carries over.
  - Idempotent per collection: an advance already recovered from an allocation is skipped. The recovery transaction is keyed `advance_recovery:{tenant}:{advance}:{allocation}`.
  - The payout, recovery and recoupment entry share one unit of work; the recoupment entry write now joins it.
- **Statements:** the owner expense read behind the statement aggregator now returns the period's advance recoveries as lines (purpose `advance_recovery`), so every aggregator-based payable (statement, owner portal) subtracts them.
  - The PDF assembler's own expense read and the template lines ("Advance recovered", "Carried to next settlement") are part of increment 2's template work.
- **Not changed:** the write-off rule (settings, increment 8).
- **Tests:**
  - leg shapes for both funding sources;
  - poster calls recovery on the net share, once per allocation;
  - integration: carry-over capped by the balance; a repeated collection recovers nothing more; full recovery; the start month is respected; agency funds repay commission; payouts leave the owner's balance untouched;
  - the statement read includes recoveries in date order;
  - the migration up and down on a throwaway database.

### 6. Import rules

- **Rule files** in `configs/reference/statement_line_rules/`:
  - `platform.json`: purposes, cost categories in precedence order (utilities > tax > legal > works > service), funding, channels, third-party words;
  - `country/CI.json`: CIE, SODECI, mobile money brands (Orange Money, Wave, MTN MoMo, Moov), Ivorian banks;
  - an agency file, for KCRA `scripts/legacy-migrate/examples/kcra/statement-line-rules.json` (its own wording, e.g. "Remboursement AGIRE", "Commission Agire").
  - Agency, then country, then platform; earlier entries win.
  - `source_categories` map the export's own expense category to a purpose: Commission → agency charge, Impôt → owner cost (tax), Travaux → owner cost (repair), Facture and Paiement prestataire → owner cost, Procédure → owner cost (legal), Provision → reserve held, Loyer → paid for the owner, Versement → payout, Avance facture → owner cost funded by an agency advance. "autre", blank and unknown categories fall back to the description.
- **Splitter:** `scripts/legacy-migrate/split_statement_lines.py`. Each line lands in exactly one file:
  - `expenses.csv`: owner costs, renter refunds, payments made for the owner (including the owner's own rent), money kept back for future repairs and charges. Each has a purpose, category, funding (`agency_advance` for "Avance (…)" costs), channel and recipient. Names never become vendors.
  - `owner_payouts.csv`: payouts to the owner or a designated person (Orange Money, Wave, transfers, cash), including cash advances settled on the statement. These go through the existing owner-disbursement import, which now keeps the real channel on the payout and its payment.
  - `advances.csv`: paybacks of loans made outside a statement (`owner_advances` import).
  - `review_items.csv`: lines held in the review bucket (`review_items` import). Reasons: no rule matches; rules disagree; dated before the import period (not for payouts, which are dated by their statement); the statement's lines don't add up to its total (checked against the payouts file).
  - `skipped.csv`: agency charges (MAAGI computes commission) and zero amounts.
- **Server:**
  - new import types `review_items` (→ `ReviewService.Hold`, idempotent per source line) and `owner_advances` (→ `OwnerAdvanceService.ImportLoanPayback`);
  - migration `…_import_jobs_review_and_advances.sql` for the job type check.
  - A historical loan is recorded as a trust-funded advance on its date (named in the line, else the payback date), then recovered on the payback's statement, once per source line.
- **Costs funded by an advance** are carried on the owner's balance: the expense charges the owner, and the advance record is settled at once ("carried on the owner balance"), so rent never recovers it a second time. Cash advances stay held apart (model B).
  - **Committed next:** post agency-funded costs to `owner_advances` instead of the owner's balance, so they follow the same recovery plan as cash advances. Tracked in `docs/BACKLOG.md`.
- **`reimport.sh --with-expenses --statement-lines`** runs the splitter and imports all four outputs after the payouts.
- **KCRA January–August v2 file** (1,464 lines):
  - 7 lines in review: 2 with no rule, 1 conflict (rent kept for plumbing), 1 dated in 2025, 3 on statements that don't add up;
  - the rest classified:

    | Output | Lines | Amount |
    |---|---|---|
    | Expenses | 518 | 53,998,477 |
    | Payouts | 36 | 16,011,300 |
    | Loan paybacks | 4 | 1,551,200 |
    | Skipped | 897 | 42,529,378 |

    Skipped covers commission and zero-amount lines.
- **Tests:**
  - splitter unit tests (categories and precedence, agency wording, payouts and channels, third parties, a transfer that pays a vendor, advances, refunds and reserves, review reasons, one place per line, outside period, statement totals);
  - processor unit tests;
  - integration: a loan and its payback, imported twice.

### 7. KCRA re-import and reconciliation

- **Re-import January–August** with increments 1–6, in invoice-first mode.
- **Reconcile script:** extend it to check:
  - review bucket total = sum of review items;
  - advances outstanding at the end date;
  - payouts = the sum of disbursement payments.
- **Live smoke:** the Ledger Under review page, the owner Advances tab, a split payout and the trust breakdown (zero difference).
- **Report:** the remaining review items go to KCRA.

### 8. Agency settings UI and owner portal (committed next after go-live)

- **Settings:** the knobs from design §7 in the registry (GroupFinancial, MinRole agency admin), with country defaults, on the Configuration screen. Labels use Platform and Country, never internal level codes.
- **Owner portal:** an Advances page with:
  - the funds in reserve and the amount the owner can ask for;
  - the request form;
  - the list of advances and their status.

  It uses the existing `/owners/me/financial/advances` routes, extended for the funds check, and is added to the owner portal router and `ownerPortalService.ts`. Owners receive an SMS when an advance is paid.

### 9. Loans (committed next after go-live)

- **Domain:** `Kind = loan`, with:
  - the repayment source (sale proceeds, schedule, rent, mix);
  - a maturity date or trigger event (sales listing);
  - a ceiling with drawdowns;
  - an attached signed agreement (documents module);
  - approval by agency admin (setting).
- **Drawdowns:** each is an expense or payment with `funded_by = agency_loan`, linked to the loan.
- **Repayment schedule** with due dates and overdue status. The owner's own repayment is recorded as a receipt against the loan.
- **Fees and interest:**
  - a flat or percentage fee, posted at payout or repayment;
  - interest per month or per year on the outstanding amount, accrued daily (per-country convention, actual/365 by default) and charged at each repayment and at maturity;
  - both posted as agency income (commission/fee revenue bucket), never trust;
  - advances can use the same terms.
- **Tests:** accrual over partial repayments; fee and interest never reach trust cash; overdue at maturity.

### 10. Sale settlement (committed next after go-live)

- **Wire sale completion:** call `SalesTransaction.Complete()` from the closing flow, and replace the logging-only `sale_completed_handler.go` with a settlement.
- **Path chosen per loan or per sale:**
  - **Agency receives the proceeds:** settlement = price − sales commission − loan outstanding (with interest and fee) − other costs. The owner is paid the rest through disbursement payments (increment 3). This revives `PostSaleCommissionEntry` net-proceeds logic, or replaces it.
  - **Notary pays the owner:** the loan falls due at closing, a repayment request goes to the owner, and overdue tracking applies.
  - **Notary pays the agency directly:** a receipt against the loan from the notary.
- **Sale falls through:** apply the agreement's fallback (maturity date or recovery from rent).
- **Tests:** each of the three paths reconciles. The sales commission is posted once.

### 11. Rule learning (after 10)

A reviewer's decision can be saved as an agency rule. The rule is applied on the next import and shown in a rules list on the Configuration screen.

## Progress

| # | Increment | Status | PR |
|---|---|---|---|
| 1 | Statement-line attributes | Built on `feat/owner-advances-and-loans` (unpushed) | |
| 2 | Review bucket | Built on `feat/owner-advances-and-loans` (unpushed) | |
| 3 | Partial payouts | Built on `feat/owner-advances-and-loans` (unpushed) | |
| 4 | Advance register: request, funds check, payout | Built on `feat/owner-advances-and-loans` (unpushed) | |
| 5 | Advance recovery on the invoice-first path | Built on `feat/owner-advances-and-loans` (unpushed) | |
| 6 | Import rules | Built on `feat/owner-advances-and-loans` (unpushed) | |
| 7 | KCRA re-import and reconciliation | Not started | |
| 8 | Agency settings UI and owner portal | Committed next after go-live | |
| 9 | Loans | Committed next after go-live | |
| 10 | Sale settlement | Committed next after go-live | |
| 11 | Rule learning | After 10 | |
