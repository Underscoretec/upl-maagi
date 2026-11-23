# Phase B — Bundles 5b-4 & 5b-5: Ledger-Entangled Write Flip (GORM → pgx) — Implementation Design

## Revision History

| Date | Change |
| --- | --- |
| YYYY-MM-DD | Initial draft — implementation design for the two remaining, ledger-entangled Phase B bundles (5b-4, 5b-5). Basis for human go/no-go before any code is written. |

---

## 0. Scope, context, and the one finding that reshapes both bundles

Phase B migrates the financial module's write side from GORM to pgx (`database.RunInTenantTx` over the dedicated pilot pool + `*OnTx` writer ports + `outbox.SaveEventOnTx`). Bundles 5b-1/5b-2/5b-3 already flipped the **self-contained (single-aggregate)** writes:

- 5b-1 — `TransactionService.CreateTransaction` (async write path) → pgx (`transaction_service.go:325`).
- 5b-2 — self-contained account writes (owner `OpenAccount`/`UpdateAccountStatus`/`ReopenAccount`; renter `CreateRenterAccount` and the state transitions; agency `GetOrCreateAccount`/`EnsureAccountsProvisioned`).
- 5b-3 — owner-advance `Request`/`Approve`/`Reject`; ledger-adjustment `Create`/`Update`/`AttachDocument`/`Submit`/`Approve`/`SecondApprove`/`Reject`.

What remains are the two **ledger-entangled** bundles: writes that, in one transaction, touch `financial.ledger_entries` **and** one or more account-balance rows (and sometimes create a `financial.transactions` row and run the projector inline).

### 0.1 Two composition shapes exist for the same business operations

Every ledger-entangled service method exists in **two bodies**, selected by a feature flag:

- **Tier-B "legacy"** — writes ledger entries directly via `ledgerRepo.PostEntry`/`PostEntries` and mutates account balances via `accountRepo.Update`, all inside one `database.RunInTransaction` (GORM). This is what **5b-4** targets.
- **Tier-C "Alt-B"** — creates a `Transaction` via `TransactionService.CreateTransactionInTx` and runs `LedgerProjector.ProjectInline` **inside the same GORM tx**; the projector derives + inserts the ledger legs and updates account balances. This is what **5b-5** targets, alongside the projector's own pgx path and the async `Handle`.

### 0.2 THE FINDING: all `event_driven_ledger_*` flags are `true` in the committed config

`configs/features/feature_flags.json:28-47` ships **every** `event_driven_ledger_*` flag as `true`, and `cmd/api/bootstrap/modules/financial.go:1568-1647` wires each flag into its service. Consequences that a reviewer must weigh before approving the sequence:

- For the flagged methods, the **live production write path is Tier-C (Alt-B)**. The Tier-B "legacy" bodies still compile and remain reachable only if a tenant/env flips a flag OFF; for go-forward they are **effectively dormant**.
- Therefore **5b-5 (Tier-C + projector) is the bundle that touches live traffic** and carries the real risk. **5b-4 (Tier-B legacy) is largely migrating dormant code** — with three genuine exceptions that have **no Alt-B twin and are always live regardless of flags**:
  1. `OwnerAdvanceService.WriteOff` (`owner_advance_service.go:569`) — owner account + ledger entry + advance, always GORM.
  2. `LedgerAdjustmentService.Reverse` (`ledger_adjustment_service.go:591`) — up to 2 accounts (incl. vendor) + ledger entries, always GORM.
  3. `LedgerService.PostRentCollectionSplit` / `applyRentCollectionSplit` (`ledger_service.go:935` / `:962`) — owner + agency + ledger; live via `InvoiceLedgerPoster` (invoice-first path; note `financial.invoice_generation_enabled` is `false` in prod, so this is only live where invoice generation is enabled).

  Also note `OwnerAdvanceService.ApproveAndDisburse`'s live body `approveAndDisburseAltB` (`owner_advance_service.go:324`) is a **hybrid**: it creates a Transaction + updates the advance + writes outbox, but does **not** call `ProjectInline` — the disbursement ledger legs and account balances are materialised **asynchronously** by the projector `Handle` path. It composes cleanly onto pgx (no inline projector).

**Design consequence.** We still migrate the Tier-B bodies (Phase B's end state is "GORM removal is a file delete"), but the reviewer should decide whether dormant Tier-B bodies are (a) migrated for parity or (b) **deleted** as dead code once 5b-5 lands and the flags are confirmed permanently ON. This doc assumes **migrate-then-consider-deletion**; it flags every place where deletion is the cleaner option.

### 0.3 pgx primitives available in the current base (verified)

`grep` over `internal/modules/financial/infrastructure/repositories/*.go` confirms these `*OnTx` methods exist today:

- Ledger: `PostEntryOnTx`, `PostEntriesOnTx` (per-leg SAVEPOINT; idempotent skip on the `(transaction_id, leg_index)` unique violation).
- Owner/Renter/Agency account: `CreateOnTx`, `GetByIDForUpdateOnTx` (SELECT … FOR UPDATE), `UpdateOnTx`. Agency also `GetOrCreateOnTx`.
- Transaction: `CreateTransactionOnTx`, `FindByIdempotencyKeyOnTx`, `UpdateTransactionOnTx`.
- Owner-advance: `CreateOnTx`, `UpdateOnTx`. Ledger-adjustment: `CreateOnTx`, `UpdateOnTx`. Commission, payment-allocation, renter-credit, renter-statement: various `*OnTx`.

The projector's pgx twin `ledger_projector_pgx.go` (`ProjectInlineOnTx` + `WithPgxTxWriters`) is built and **wired** (`financial.go:1550`) but **has no caller** — `ProjectInline` (GORM) stays the live path.

### 0.4 Missing primitives (must land before the dependent PRs)

- **VendorAccount `*OnTx`** — `VendorAccountRepository` has **no** `OnTx` methods in the current base (no locked read, no `UpdateOnTx`). Required by: `LedgerService` expense legacy (Tier-B) and `LedgerAdjustmentService.Post`/`Reverse` vendor legs. The prompt states these are being added on `chore/phaseb-5a5-vendor-recoupment-ontx`; they are **not** in this base — treat 5a-5 as a hard prerequisite for any vendor-touching PR.
- **AdvanceRecoupmentEntry `CreateOnTx`** — no `OnTx` in base; needed by `OwnerAdvanceService.RecoupFromPayment`. Also on 5a-5 per the prompt. (`RecoupFromPayment` runs inside `PaymentService.RecordRentPayment`'s tx — its flip is coupled to that caller's migration, out of scope here but noted.)
- **`OwnerAdvanceRepository.GetByIDForUpdateOnTx`** and **`LedgerAdjustmentRepository.GetByIDForUpdateOnTx`** — do not exist (only `Create`/`Update` `OnTx`). Optional but recommended: `WriteOff`/`ApproveAndDisburse` and `Post`/`Reverse` currently do **unlocked** reads; introducing a locked in-tx re-fetch is a strengthening (see §5b-4.2).
- **Projector vendor support** — neither the GORM projector (`fetchAccountBalance`/`persistAccountBalances`, `ledger_projector.go:495`/`:531`) nor the pgx twin handles `AccountTypeVendor`; vendor legs get placeholder IDs and no balance update. This is **pre-existing behaviour**, not a new gap — but it means Tier-C paths never write vendor balances, so no vendor primitive is needed for 5b-5.

### 0.5 The lock order every multi-account writer must obey (the KCRA lesson)

The 2026-05-20 KCRA re-import surfaced two failure modes the projector already fixed and every flipped writer must preserve:

1. **Lost update** — read a balance, add a delta, write it back; a concurrent worker on the same account reads the stale base and stomps the first commit. Fix: read each balance with **SELECT … FOR UPDATE** and write it back on the **same tx** (`GetByIDForUpdateOnTx`).
2. **Deadlock** — two workers lock account A→B vs B→A. Fix: lock/update accounts in a **single global order**: `account_type` ascending, then `account_id` ascending. The `AccountType` string values are `"agency" < "owner" < "renter" < "vendor"` (`domain/ledger_entry.go:73-76`), so the canonical order is **agency, owner, renter, vendor**, then by id. The projector enforces this in `persistAccountBalances` (`ledger_projector.go:556`) and the pgx twin mirrors it (`ledger_projector_pgx.go:272`).

The legacy Tier-B `LedgerService` bodies today use **plain unlocked `GetByID`** and update accounts in **code order** (not globally sorted). Flipping them to pgx with `GetByIDForUpdateOnTx` is a **strengthening** but introduces row locks where there were none — so it **must** adopt the global sort order to avoid manufacturing new deadlocks.

---

# Bundle 5b-4 — LedgerService + Tier-B ledger-entangled account/advance/adjustment writes

## 5b-4.1 Ordered method inventory

### LedgerService — 14 `RunInTransaction` sites (`ledger_service.go`)

The 14 sites split into **legacy Tier-B** (this bundle) and **Alt-B Tier-C** (deferred to 5b-5, listed here for completeness because they live in the same file):

| # | Method (line) | Tables / accounts written | Current tx | Target pgx composition (ordered) | Locks / ordering invariants | Tier / Risk |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `PostChargeToRenter` legacy (`:165`) | ledger_entries (1); renter_account (1) | GORM `RunInTransaction` | `RunInTenantTx` → `renterAcct.GetByIDForUpdateOnTx` → `PostEntryOnTx` → `CheckArrearsStatus` → `renterAcct.UpdateOnTx` → `SaveEventOnTx` | 1 account; add FOR-UPDATE lock (strengthening); preserve `ErrDuplicateSourcePosting` idempotent no-op | B / Med (dormant, flag ON) |
| 2 | `PostPaymentToRenter` legacy (`:359`) | ledger_entries (1); renter_account (1) | GORM | as #1 (payment sign) | 1 account; arrears check after `UpdateBalance` | B / Med (dormant) |
| 3 | `PostRentPaymentDoubleEntry` legacy (`:590`) | ledger_entries (3: renter + owner + agency); renter + owner + agency accounts | GORM | `RunInTenantTx`; lock renter+owner+agency in global order; build 3 legs; `PostEntriesOnTx`; `UpdateOnTx` each in agency→owner→renter order; `SaveEventOnTx` | **3 accounts** → global sort mandatory; delegates owner/agency legs to `applyRentCollectionSplit` | B / **High** (dormant) |
| 4 | `PostRentCollectionSplit` (`:935`) → `applyRentCollectionSplit` (`:962`) | ledger_entries (owner + optional agency); owner + agency accounts | GORM | `RunInTenantTx`; lock owner+agency (global order); `PostEntriesOnTx`; `UpdateOnTx` each; `SaveEventOnTx`; agency via `GetOrCreateOnTx` | **2 accounts**; `agencyAccountRepo.GetOrCreate` → `GetOrCreateOnTx`; `ErrDuplicateSourcePosting` no-op | **B / High — LIVE** (invoice-first) |
| 5 | `PostChargeToOwner` legacy (`:1121`) | ledger_entries (1); owner_account (1) | GORM | `RunInTenantTx` → `ownerAcct.GetByIDForUpdateOnTx` → `PostEntryOnTx` → `UpdateOnTx` → `SaveEventOnTx` | 1 account | B / Med (dormant) |
| 6 | `PostPaymentToOwner` legacy (`:1270`) | ledger_entries (1); owner_account (1) | GORM | as #5 | 1 account | B / Med (dormant) |
| 7 | `postExpenseAccrualLegacy` (`:1706`) | ledger_entries (≤2); **owner/renter/agency/vendor** account (bearer-routed) | GORM | `RunInTenantTx`; lock affected accounts in global order; `PostEntriesOnTx`; `UpdateOnTx` each; `SaveEventOnTx`; source-idempotency via `ExistsBySource` pre-check | **≤2 accounts incl. vendor** → needs vendor `*OnTx` (5a-5); global sort | **B / High** (dormant) |
| 8 | `postExpensePaymentLegacy` (`:2222`) | ledger_entries (≤2); vendor + agency accounts | GORM | `RunInTenantTx`; lock vendor+agency (global order → agency then vendor); `PostEntriesOnTx`; `UpdateOnTx`; `SaveEventOnTx` | **vendor + agency**; needs vendor `*OnTx`; `GetOrCreateOnTx` for agency | **B / High** (dormant) |
| 9 | `postExpenseVoidLegacy` (`:2400`) + `mirrorEntriesForVoid` (`:2492`) + `applyReverseBalance` (`:2548`) | ledger_entries (mirror of accrual+payment); **any of owner/renter/agency/vendor** | GORM | `RunInTenantTx`; fetch originals via `GetEntriesByTransactionID`; mirror; lock every distinct affected account in global order; `PostEntriesOnTx`; `UpdateOnTx` each; `SaveEventOnTx` | **N accounts, dynamic set incl. vendor**; `applyReverseBalance` currently updates each account in mirror-entry order — MUST be re-sorted globally under locks; needs vendor `*OnTx` | **B / Highest** (dormant) |
| — | AltB bodies (#`:263`,`:454`,`:731`,`:1190`,`:1332` + expense AltB file) | via projector | GORM | **deferred to 5b-5** | — | C |
| — | `PostBatchRenterEntries` (`:1428`), `PostBatchOwnerEntries` (`:1496`) | none directly | — | no own tx; loop-delegate to #1/#2/#5/#6 — migrate automatically | partial-success semantics preserved | — |

### Tier-B methods in the account / advance / adjustment services

| Method (file:line) | Tables / accounts written | Current tx | Target pgx composition (ordered) | Locks / ordering invariants | Live? / Risk |
| --- | --- | --- | --- | --- | --- |
| owner `postPayoutLegacy` (`owner_account_service.go:862`) | ledger_entries (owner + optional agency cash leg); owner + agency accounts | GORM | `RunInTenantTx`; lock owner+agency (global order); `PostEntryOnTx` × legs; `UpdateOnTx` each; `SaveEventOnTx`; agency cash via `FindByTenantAndKind` (needs a locked/`OnTx` read) | **2 accounts** (owner + agency cash) | dormant (payout flag ON) / High |
| owner `PostCredit`/`PostDebit` legacy (`:366`/`:565`) | ledger_entries (1); owner_account (1) | GORM | `RunInTenantTx` → `GetByIDForUpdateOnTx` → `PostEntryOnTx` → `UpdateOnTx` → `SaveEventOnTx` | 1 account | dormant (credit/debit flags ON) / Med |
| agency `PostIncome`/`PostExpense` legacy (`agency_account_service.go:250`/`:358`) | ledger_entries (1); agency_account (1); PostExpense projects vendor leg only in AltB | GORM | `RunInTenantTx`; `GetOrCreateOnTx`; `PostEntryOnTx`; `UpdateOnTx`; `SaveEventOnTx` | 1 account | dormant (income/expense flags ON) / Med |
| renter `ProcessSettlement` legacy (`renter_account_service.go:608`) | ledger_entries (deduction legs + deposit credit); renter_account (1) | GORM | `RunInTenantTx`; `GetByLeaseID` then lock via `GetByIDForUpdateOnTx`; loop `PostEntryOnTx`; `CheckArrearsStatus` (see §5b-4.3); `UpdateOnTx`; `SaveEventOnTx` | 1 account, N entries; `CheckArrearsStatus` placement | dormant (settlement flag ON) / Med |
| owner-advance `approveAndDisburseLegacy` (`owner_advance_service.go:413`) | ledger_entries (2: owner + agency); owner + agency accounts; advance | GORM | `RunInTenantTx`; lock owner+agency (global order); `PostEntriesOnTx`; `UpdateOnTx` each; advance `UpdateOnTx`; `SaveEventOnTx` (advance + owner + agency events) | **2 accounts + advance** | dormant (advances flag ON) / High |
| owner-advance `WriteOff` (`:569`) | ledger_entries (1, if outstanding); owner_account (1); advance | GORM | `RunInTenantTx`; advance read (add `GetByIDForUpdateOnTx` — missing primitive) + owner `GetByIDForUpdateOnTx`; `PostEntriesOnTx`; owner `UpdateOnTx`; advance `UpdateOnTx`; `SaveEventOnTx` | owner + advance; recoupment can race the advance | **ALWAYS LIVE** (no AltB) / High |
| ledger-adjustment `Post` legacy (`ledger_adjustment_service.go:455`) | ledger_entries (2: target + counterparty); **2 of owner/renter/agency/vendor** | GORM | `RunInTenantTx`; resolve+lock target & counterparty accounts (global order) via typed `GetByIDForUpdateOnTx`; `PostEntriesOnTx`; `UpdateOnTx` each; adjustment `UpdateOnTx`; `SaveEventOnTx` | **2 accounts, any type incl. vendor**; `buildEntryForAccount` (`:781`) fans out per type; needs vendor `*OnTx` | dormant (adjustment flag ON) / High |
| ledger-adjustment `Reverse` (`:591`) | ledger_entries (mirror); 2 accounts; creates reversal adjustment + updates original | GORM | `RunInTenantTx`; `adjustmentRepo.CreateOnTx` (reversal); resolve+lock 2 accounts (global order); `PostEntriesOnTx`; `UpdateOnTx` each; reversal + original `UpdateOnTx`; `SaveEventOnTx` | **2 accounts incl. vendor** + 2 adjustment rows | **ALWAYS LIVE** (no AltB) / High |

## 5b-4.2 Deadlock / atomicity analysis

**Every method touching ≥2 accounts must lock them in the global order (agency → owner → renter → vendor, then id asc) and update them in that same order.** Concretely:

- `PostRentPaymentDoubleEntry` legacy (#3): renter + owner + agency → lock/update **agency, owner, renter**.
- `applyRentCollectionSplit` (#4): owner + agency → **agency, owner**.
- `postExpenseAccrualLegacy` (#7): bearer-routed pairs — owner+vendor, owner+agency, agency+vendor, renter+owner → sort whichever two are live.
- `postExpensePaymentLegacy` (#8): vendor + agency → **agency, vendor**.
- `postExpenseVoidLegacy` (#9): **dynamic set** — the accounts are whatever the mirrored originals touched. `applyReverseBalance` today loads + updates one account per mirror entry in **entry order**. Under pgx locks this becomes a deadlock generator unless the void first collects the **distinct** affected accounts, sorts them globally, and locks/updates in that order (mirror the projector's `finalBalances` map + `sort.Slice`).
- owner `postPayoutLegacy`: owner + agency cash → **agency, owner**. The agency cash leg is fetched via `FindByTenantAndKind` (kind = cash), which has **no `OnTx`/locked variant today** — a new locked read or a `GetByKindForUpdateOnTx` is required, else the owner leg locks but the agency cash leg does not (partial locking re-opens the lost-update window).
- owner-advance `approveAndDisburseLegacy` / `WriteOff`: owner + agency (+ advance). Advance and owner-account are independent rows; lock owner via `GetByIDForUpdateOnTx`, and give advance a locked read too (`GetByIDForUpdateOnTx` — missing primitive) because `RecoupFromPayment` mutates the same advances concurrently.
- ledger-adjustment `Post` / `Reverse`: target + counterparty, any of the four types. `buildEntryForAccount` currently resolves each account with an unlocked `GetByID`, computes a new balance, and returns an updater closure. The pgx version must **lock both accounts up front in global order**, then apply — not resolve-then-lock lazily, which can invert the order.

**Atomicity.** Today each legacy body is one GORM tx (all-or-nothing). The pgx version keeps a single `RunInTenantTx` unit-of-work: ledger inserts (`PostEntriesOnTx`), all account `UpdateOnTx`, and `SaveEventOnTx` share one pgx tx and commit/rollback together — no regression. `PostEntriesOnTx`' per-leg SAVEPOINT preserves the `ErrDuplicateSourcePosting` idempotent skip that the legacy paths rely on for IF-14.

**`CheckArrearsStatus()` placement (renter).** Wherever a renter balance changes (`PostChargeToRenter`, `PostPaymentToRenter`, `PostRentPaymentDoubleEntry`, `ProcessSettlement`, void reversal on a renter leg), the sequence is: `UpdateBalance(newBalance)` → `CheckArrearsStatus()` → `UpdateOnTx`. The check must run **after** the balance mutation and **before** the write, exactly as the GORM bodies do (`ledger_service.go:224`, `:418`; and as the projector twin does at `ledger_projector_pgx.go:301`). It may emit an arrears/cured domain event that must be captured into the same `SaveEventOnTx` loop.

## 5b-4.3 The `CreateTransactionInTx` pgx problem

5b-4's Tier-B legacy bodies do **not** call `CreateTransactionInTx` (they write ledger entries directly) — so this problem is **5b-5's**, not 5b-4's. The one exception is owner-advance `approveAndDisburseAltB` (the live advance body), which is a 5b-5 concern. See §5b-5.3.

## 5b-4.4 Missing primitives for 5b-4

- **VendorAccount `GetByIDForUpdateOnTx`, `GetByVendorIDForUpdateOnTx` (or `GetByVendorID` + lock), `UpdateOnTx`** — required by #7, #8, #9, adjustment `Post`/`Reverse`. Pending 5a-5.
- **AgencyAccount cash-account locked read** — owner `postPayoutLegacy` fetches the cash account by kind (`FindByTenantAndKind`); needs a `*OnTx`/locked variant.
- **OwnerAdvance `GetByIDForUpdateOnTx`** — recommended for `WriteOff`/`ApproveAndDisburse`.
- **LedgerAdjustment `GetByIDForUpdateOnTx`** — recommended for `Post`/`Reverse`.

## 5b-4.5 Sequencing + PR breakdown (least → most risky)

Because the Tier-B bodies are dormant (flags ON), the safest ordering is **single-account first, then the always-live no-AltB methods, then the multi-account/vendor ones last** — but a reviewer may legitimately choose to **delete** dormant bodies instead of migrating them once 5b-5 is merged.

- **5b-4a — single-account LedgerService legacy writers.** `PostChargeToRenter`, `PostPaymentToRenter`, `PostChargeToOwner`, `PostPaymentToOwner`. Each touches one account; introduces a FOR-UPDATE lock (strengthening); independently testable.
- **5b-4b — single-account service legacy writers.** owner `PostCredit`/`PostDebit`; agency `PostIncome`/`PostExpense`; renter `ProcessSettlement` (one account, N legs, arrears check).
- **5b-4c — always-live, no-AltB writers (highest value in 5b-4).** `LedgerService.PostRentCollectionSplit`/`applyRentCollectionSplit` (owner+agency; live via invoice-first); `OwnerAdvanceService.WriteOff` (owner+advance); `LedgerAdjustmentService.Reverse` (2 accounts incl. vendor). **Depends on 5a-5** for the vendor + advance-lock primitives. These carry real traffic — put behind the strongest test gate.
- **5b-4d — multi-account dormant LedgerService/service writers.** `PostRentPaymentDoubleEntry` legacy, `postPayoutLegacy`, `postExpenseAccrualLegacy`, `postExpensePaymentLegacy`, `postExpenseVoidLegacy`, owner-advance `approveAndDisburseLegacy`, ledger-adjustment `Post` legacy. All dormant; **candidate for deletion** rather than migration if the flags are confirmed permanently ON. Depends on 5a-5 (vendor) for the expense/adjustment ones.

Each PR builds `cmd/api` and passes its module tests independently; none flips a live path except 5b-4c.

---

# Bundle 5b-5 — projector inline-on-pgx + Tier-C Alt-B + async `Handle`

This is the bundle that moves **live** traffic. All Tier-C bodies currently run: `RunInTransaction` (GORM) → `CreateTransactionInTx` (GORM tx) → `ProjectInline` (GORM tx) → account `Update` (GORM). The flip is: `RunInTenantTx` (pgx) → `CreateTransactionOnTx` (pgx tx) → `ProjectInlineOnTx` (pgx tx) → account `UpdateOnTx` (pgx tx), all on **one** pilot-pool tx.

## 5b-5.1 Ordered method inventory

### The projector

| Method (file:line) | Writes | Current tx | Target pgx composition | Invariants | Risk |
| --- | --- | --- | --- | --- | --- |
| `ProjectInline` (`ledger_projector.go:183`) | ledger_entries (N); owner/renter/agency balances | caller's `*gorm.DB` | callers switch to `ProjectInlineOnTx` (`ledger_projector_pgx.go:103`) on the caller's `pgx.Tx` | already built + wired (`financial.go:1550`); no code change to the projector itself — only its callers flip | Low (twin exists, parity-tested) |
| `Handle` async (`:127`) | ledger_entries (N); balances | `ProcessIdempotent` → `RunInBackgroundRLSContext` → `insertEntries(ctx, nil, …)` (fresh GORM tx) | wrap the body in `RunInTenantTx` over the pilot pool and call `insertEntriesOnTx(rlsCtx, tx, …)`; keep `ProcessIdempotent` for handler dedup | inbox dedup + RLS tenant fence must survive; FOR-UPDATE + sorted persist already in the pgx twin | **High** (only truly async writer; the most-guarded step) |

Note: `insertEntries` (`:213`), `computeAndApplyBalances` (`:442`), `fetchAccountBalance` (`:495`, FOR UPDATE via GORM `clause.Locking`), and `persistAccountBalances` (`:531`, sorted) have pgx twins already: `insertEntriesOnTx`, `computeAndApplyBalancesOnTx`, `fetchAccountBalanceOnTx`, `persistAccountBalancesOnTx` (`ledger_projector_pgx.go:122/175/215/250`). The pgx twin preserves the FOR-UPDATE read, the global sort order, the per-key single-fetch cache, and the renter `CheckArrearsStatus` placement.

### Tier-C Alt-B methods (each = create Transaction + project inline + update balances, all one tx)

| Method (file:line) | Accounts written by the method itself | Projector-derived legs | Post-create stamping on the returned `createdTx` | Risk |
| --- | --- | --- | --- | --- |
| owner `postCreditAltB` (`owner_account_service.go:456`) | owner_account (`Update`) | manual_adjustment (owner ↔ agency_cash) | `DebitAccount`/`CreditAccount` | Med |
| owner `postDebitAltB` (`:649`) | owner_account | manual_adjustment | `DebitAccount`/`CreditAccount` | Med |
| owner `postPayoutAltB` (`:772`) | owner_account (+ status transition) | owner_period_payout (owner + agency cash) | none | High (status transitions + payout) |
| renter `processSettlementAltB` (`renter_account_service_alt_b.go:23`) | renter_account (`Update`) | **two** Transactions (manual_adjustment + renter_refund), each projected | `DebitAccount`/`CreditAccount` on leg 1 | High (2 tx + 2 projections in one uow) |
| renter `recordRefundAltB` (`:150`) | renter_account (+ close) | renter_refund | none | Med |
| agency `postIncomeAltB` (`agency_account_service_alt_b.go:23`) | agency_account | agency_commission_earned (cash + revenue) | none | Med |
| agency `postExpenseAltB` (`:121`) | agency_account | vendor_payment default (agency debit / vendor credit — vendor leg gets placeholder id, no vendor balance write) | none | Med |
| adjustment `postAltB` (`ledger_adjustment_service_alt_b.go:29`) | target + counterparty (via `buildEntryForAccount` updaters) | manual_adjustment | `DebitAccount`/`CreditAccount` | High (2 accounts incl. vendor) |
| LedgerService `postChargeToRenterAltB` (`ledger_service.go:257`) | renter_account | derived by category | none (IF-14 duplicate no-op) | Med |
| LedgerService `postPaymentToRenterAltB` (`:449`) | renter_account | category-derived | none | Med |
| LedgerService `postRentPaymentDoubleEntryAltB` (`:728`) | renter + owner accounts | rent_collection (3 legs) | `CommissionAmount` + `Metadata` (renter/owner acct ids, rent_charge_amount, rent_legs) | **High** (3 legs + metadata resolution) |
| LedgerService `postChargeToOwnerAltB` (`:1185`) | owner_account | category-derived | none | Med |
| LedgerService `postPaymentToOwnerAltB` (`:1329`) | owner_account | category-derived | none | Med |
| LedgerService `postExpenseAccrualAltB` / `postExpensePaymentAltB` / `postExpenseVoidAltB` (`ledger_service_expense_alt_b.go:55`/`:168`/`:255`) | none directly (projector does balances) | bearer/vendor/void shapes | bearer-routing hints | High (void reads originals) |

**Double-write nuance to preserve.** Several Alt-B bodies both (a) let the projector update the account balance via `ProjectInlineOnTx` **and** (b) separately `account.UpdateBalance(...)` + `accountRepo.Update(...)` on the *same* account (e.g. `postCreditAltB` `:510`, `postRentPaymentDoubleEntryAltB` `:821`/`:838`). Under pgx both writes must land on the **same** locked row and the **same** tx, in a consistent order relative to the projector's own `persistAccountBalancesOnTx`, or the two writers race the balance. This is the subtlest correctness point of 5b-5 — see §5b-5.2.

## 5b-5.2 Deadlock / atomicity analysis

- **`ProjectInlineOnTx` already encodes the KCRA fix**: FOR-UPDATE reads (`fetchAccountBalanceOnTx`) and sorted writes (`persistAccountBalancesOnTx`, agency→owner→renter) on the caller's single tx. The risk moves to the **caller's own** extra account writes.
- **Caller + projector double-write ordering.** When an Alt-B body calls `ProjectInlineOnTx` **and** then does its own `renterAcct.UpdateOnTx`/`ownerAcct.UpdateOnTx` on an account the projector also touched, both must operate on the row **already locked** by the projector's FOR-UPDATE (same tx → same connection → re-entrant, safe) and must not lock a *second* account in an order that conflicts with the projector's sort. Recommendation: have the caller acquire its locks via `GetByIDForUpdateOnTx` in the **same global order the projector uses**, ideally **before** `ProjectInlineOnTx`, so the whole uow locks monotonically. Alternatively, drop the caller's redundant balance write entirely and let the projector be the sole balance authority (cleaner, but changes which code computes the balance — must be parity-tested).
- **`processSettlementAltB`** runs **two** `CreateTransactionOnTx` + `ProjectInlineOnTx` cycles in one uow, both touching the renter account; the second projection re-locks the same renter row (safe, same tx) and the running balance must be threaded exactly as today.
- **`Handle` async** is the highest-concurrency writer (many workers, redelivery). It must keep `ProcessIdempotent` (handler-level dedup) **outside** `RunInTenantTx`, and rely on `PostEntriesOnTx`' SAVEPOINT idempotency for leg-level redelivery. The RLS tenant fence currently comes from `RunInBackgroundRLSContext`; on pgx it comes from `RunInTenantTx(ctx, pool, tenantID, "", …)` — confirm the pilot pool's RLS fencing (`app.current_tenant()` / `SET ROLE`) matches what `RunInBackgroundRLSContext` provided, or the async path silently reads/writes cross-tenant.

**`CheckArrearsStatus` placement** is inside `persistAccountBalancesOnTx` for renter rows (`ledger_projector_pgx.go:301`), matching the GORM path — so Tier-C renter paths get it for free from the projector. The caller's own extra renter `UpdateBalance` (e.g. `postRentPaymentDoubleEntryAltB`) still calls `CheckArrearsStatus` explicitly before its `UpdateOnTx`; keep it.

## 5b-5.3 The `CreateTransactionInTx` pgx problem (the core 5b-5 enabler)

The Tier-C bodies compose `s.transactionService.CreateTransactionInTx(txCtx, tx *gorm.DB, …)`. To run on pgx they need an equivalent taking a `pgx.Tx`.

**Recommendation: reuse the existing `CreateTransactionOnTx` — do not add a new method.** `TransactionService.CreateTransactionOnTx` (`transaction_service.go:529`) already exists (Bundle 5a-1) and is documented as *"the pgx twin of `CreateTransactionInTx`"*: it mirrors that method's body **exactly** — same idempotency probe (`FindByIdempotencyKeyOnTx`), same category/request validation, same narrow aggregate construction, same commission/tax computation, `s.pgxWriter.CreateTransactionOnTx`, then `outbox.SaveEventOnTx` for `TransactionCreatedEvent`. Its `pgxWriter` is **already wired** at bootstrap (`financial.go:478`).

The flip is therefore a **type change on the four narrow interfaces**, plus swapping `ProjectInline` → `ProjectInlineOnTx`:

- `PayoutTransactionCreator` (`owner_account_service.go:45`), `AgencyTransactionCreator` (`agency_account_service.go:40`), `RenterTransactionCreator` (`renter_account_service.go:35`), `AdjustmentTransactionCreator` (`ledger_adjustment_service.go:81`), and `AdvanceTransactionCreator` (`owner_advance_service.go:89`): change the method from `CreateTransactionInTx(ctx, tx *gorm.DB, …)` to `CreateTransactionOnTx(ctx, tx pgx.Tx, …)`. `*TransactionService` already satisfies the new shape.
- `LedgerInlineProjector` (`owner_account_service.go:38`): change `ProjectInline(ctx, tx *gorm.DB, …)` to `ProjectInlineOnTx(ctx, tx pgx.Tx, …)`. `*LedgerProjector` already has it.
- The service bodies swap `database.RunInTransaction(ctx, s.db, func(txCtx, tx *gorm.DB))` for `database.RunInTenantTx(ctx, s.pilotPool, tenantID.String(), "", func(txCtx, tx pgx.Tx))`, and their account `Update`/outbox calls for `UpdateOnTx`/`SaveEventOnTx`.

**The wide-vs-narrow field trap (must not be reintroduced).** 5b-1 deliberately did **not** delegate the async `CreateTransaction` to `CreateTransactionOnTx`, because async `CreateTransaction` builds a **wider** aggregate (InvoiceID, PaymentID, TransactionDate, EffectiveDate, Tags, Metadata, Source, commission-rate default) than the sync `CreateTransactionInTx`/`CreateTransactionOnTx` twins (which set only ContractID + Notes + commission/tax) — see the comment at `transaction_service.go:311-324`. For 5b-5 this trap is **benign** because the eight-plus Tier-C callers use the **narrow** `CreateTransactionInTx` today and set only the narrow field subset in their `CreateTransactionRequest`; `CreateTransactionOnTx` is a field-parity substitute for them. **Verified**: none of the Tier-C bodies populate Metadata/TransactionDate/InvoiceID/PaymentID/Tags/Source in the *request*. The rent-collection body **does** set `createdTx.Metadata` and `createdTx.CommissionAmount` — but it does so by stamping the **returned in-memory object** (transient/`gorm:"-"` fields), *after* creation, purely so `ProjectInlineOnTx`'s `buildPayloadFromTransaction` can read them; those are not persisted and behave identically under pgx. The reviewer should still add a guard test (see §5b-5.6) proving no Tier-C path silently drops a field by switching twins.

## 5b-5.4 Missing primitives for 5b-5

- **None on the critical path** — `CreateTransactionOnTx`, `ProjectInlineOnTx`, `WithPgxTxWriters`, and owner/renter/agency `*OnTx` all exist and are wired.
- **Vendor**: the projector does not write vendor balances (pre-existing), so `postExpenseAltB` and adjustment `postAltB` do **not** need vendor `*OnTx` for their **projector** legs. (Adjustment `postAltB` *does* call `buildEntryForAccount` updaters for target+counterparty — which for a vendor counterparty uses `vendorAccountRepo.Update` — so if a vendor counterparty is in play, adjustment `postAltB` **does** need vendor `*OnTx` from 5a-5, same as its legacy body.)
- **`TransactionService` must expose `CreateTransactionOnTx` on the narrow interfaces** — trivial, method already public.

## 5b-5.5 Sequencing + PR breakdown (least → most risky)

- **5b-5a — single-account Tier-C account writers.** owner `postCreditAltB`/`postDebitAltB`; agency `postIncomeAltB`; renter `recordRefundAltB`; LedgerService `postChargeToRenterAltB`/`postPaymentToRenterAltB`/`postChargeToOwnerAltB`/`postPaymentToOwnerAltB`. Each: `RunInTenantTx` + `CreateTransactionOnTx` + `ProjectInlineOnTx` + one `UpdateOnTx`. LIVE but low-fan-out.
- **5b-5b — agency expense + adjustment Tier-C.** `postExpenseAltB`; adjustment `postAltB` (2 accounts; vendor counterparty needs 5a-5). LedgerService `postExpenseAccrualAltB`/`postExpensePaymentAltB`/`postExpenseVoidAltB`.
- **5b-5c — multi-account / multi-tx Tier-C.** owner `postPayoutAltB` (status transitions); `postRentPaymentDoubleEntryAltB` (3 legs + metadata); renter `processSettlementAltB` (two projections). Highest inline risk.
- **5b-5d — owner-advance `approveAndDisburseAltB`.** `RunInTenantTx` + `CreateTransactionOnTx` + advance `UpdateOnTx` + `SaveEventOnTx`; **no inline projector** (disbursement legs materialise async via `Handle`). Independent, medium risk.
- **5b-5e — the projector async `Handle` flip (LAST, most guarded).** Wrap the idempotent body in `RunInTenantTx` and call `insertEntriesOnTx`. This is the single async writer and the highest-blast-radius change; ship it only after every inline Tier-C path is green in prod, so a regression is isolated to the async projection and can be reasoned about alone.

Rationale for ordering the LedgerService/account Tier-C **before** `Handle`: the inline paths and the async path share the same `insertEntriesOnTx`/balance machinery, so proving the inline paths in production de-risks the async flip.

## 5b-5.6 Test strategy (per PR)

Reuse the guard patterns established in 5b-1/5b-2/5b-3, on the shared testcontainers harness (`internal/shared/integration_tests`, `SetupTestDatabase`/`BaseIntegrationTestSuite` — with FK parent seeding per the financial module pattern), **not** SQLite and **not** a parallel `services:` harness.

- **Byte-parity vs the GORM path.** For each flipped method, post an identical operation through the pre-flip GORM body and the post-flip pgx body and assert **identical** `financial.ledger_entries` rows (leg count, amounts, signs, entry types, `balance` running values, source/counterparty, leg_index) and identical final account balances. `ledger_projector_inline_ontx_parity_test.go` (present on 5a-5) is the template for the projector; extend the same table-driven parity approach to each Tier-C caller.
- **Concurrency (KCRA).** Two workers posting to the **same** accounts concurrently — assert (a) no lost update (final balance == serial sum), (b) no deadlock (both commit or one retries cleanly), (c) balances match a serialized baseline. Cover every ≥2-account method (rent double-entry, split, payout, expense accrual/payment/void, adjustment Post/Reverse, advance disburse) and the async `Handle` under redelivery + concurrency.
- **Idempotency / re-delivery.** Re-run the same operation (same source key / same event) and assert the `(transaction_id, leg_index)` and `uq_transactions_tenant_source_idempotent` unique violations are absorbed as no-ops (no duplicate legs, no double balance movement, `ErrDuplicateSourcePosting` surfaced/handled as today). Especially: replay a `transaction.created` event through `Handle` after the inline path already projected it — assert zero net effect.
- **Wide-field round-trip guard.** Assert that switching `CreateTransactionInTx` → `CreateTransactionOnTx` for each Tier-C caller persists the **same** transaction columns as before (construct via both, diff the persisted row), catching any silent field drop — the guard 5b-1 established for the async-vs-sync twin divergence.
- **RLS fence (async `Handle`).** A cross-tenant negative test: an event for tenant A must not read/write tenant B rows when projected via the pilot-pool `RunInTenantTx`, matching the `RunInBackgroundRLSContext` guarantee.
- **Arrears events.** Assert renter arrears/cured events fire on the same balance thresholds and land in the outbox on the same tx.

## 5b-5.7 Rollback posture

- **Direct flip, no new flag.** Consistent with Phase B to date: the pgx path replaces the GORM path in-place; there is no per-method kill switch beyond the existing `event_driven_ledger_*` flags (which select Tier-B vs Tier-C, not GORM vs pgx). Rollback = revert the PR.
- **"Green before merge"** means: `make build` (cmd/api) clean; the module's integration suite green on the shared testcontainers harness (parity + concurrency + idempotency + RLS); and a **live smoke on the populated dev DB** (not a testcontainer — testcontainers miss GRANT/RLS/role and pilot-pool `SET ROLE` bugs) exercising each flipped path end-to-end (post a charge/payment/payout/settlement/adjustment and read the ledger + balance back via the API). The pilot pool uses NOINHERIT Vault creds in prod, so also confirm no `permission denied` under the app role.
- **Post-merge watch.** ledger balance reconciliation (`GetUnbalancedTransactions` should stay empty), owner/renter/agency balance drift vs ledger sums, projector DLQ / `ProcessIdempotent` error rate, pilot-pool connection saturation and `deadlock detected` / `could not serialize` counts, and `ErrDuplicateSourcePosting` rates (a spike means the idempotency skip regressed). The async `Handle` flip (5b-5e) is the one to watch hardest: monitor projection lag and any divergence between inline-projected and async-projected balances.

---

## Appendix A — Files touched

- `internal/modules/financial/application/services/ledger_service.go` (14 tx sites), `ledger_service_expense_alt_b.go`
- `internal/modules/financial/application/services/owner_account_service.go`, `agency_account_service.go`, `agency_account_service_alt_b.go`, `renter_account_service.go`, `renter_account_service_alt_b.go`, `owner_advance_service.go`, `ledger_adjustment_service.go`, `ledger_adjustment_service_alt_b.go`, `transaction_service.go`
- `internal/modules/financial/infrastructure/events/ledger_projector.go`, `ledger_projector_pgx.go`
- `internal/modules/financial/infrastructure/repositories/vendor_account_*` (vendor `*OnTx`, from 5a-5), advance-recoupment `*OnTx` (from 5a-5)
- `cmd/api/bootstrap/modules/financial.go` (interface-shape wiring; the projector `WithPgxTxWriters` is already wired at `:1550`)

## Appendix B — Open questions for go/no-go

1. **Migrate or delete the dormant Tier-B bodies?** With all `event_driven_ledger_*` flags ON, the Tier-B legacy bodies in 5b-4d are dead for go-forward. Deleting them (and their legacy tests) is less code than migrating them — but forfeits the flag-OFF fallback. Decide before 5b-4d.
2. **Caller double-write vs projector-as-sole-authority.** In the Alt-B bodies that both project and separately update the same account balance, do we keep both writes (parity, but two writers on one row) or make the projector the sole balance authority (cleaner, but a behavioural change to re-parity-test)?
3. **owner `postPayoutLegacy` / expense cash legs** need a locked read for the agency **cash** account (fetched by kind, not id) — confirm the 5a-5 / agency writer surface provides one, else 5b-4c/5b-4d partial-lock the payout.
4. **Async `Handle` RLS parity** — confirm the pilot-pool `RunInTenantTx` fence is identical to `RunInBackgroundRLSContext` before flipping 5b-5e.
