# Model B — Trust accounting for the agency account (implementation plan)

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-10-09 | 1.7     | **Phase 3 #2 shipped**: `resolveAccountIDs` now resolves `vendor_payment` (expense accrual/payment/void) — reads the linked expense's `bearer_id`/`vendor_id` and routes the owner/vendor/agency legs to their real accounts, so expense balances actually move and the accrual → payment → void lifecycle runs end to end. **Resolved the deposit-return open decision as (a) — "apply, don't just refund"**: the security deposit is a **payment instrument, not a revenue line — it carries no commission**. The held deposit is **applied against the renter's total amount due** (arrears + end-of-lease charges); only the **net** is returned as cash, or the renter owes the residual. Full generic model (custody vs application decoupling, configurable priority/commission/restoration) in the companion note `deposit-application-final-settlement-statement.md`. Supersedes the 1.6 framing where the full deposit was always cashed out and never touched renter AR. |
| 2026-10-08 | 1.6     | Added **"Phase 3 — projector-authoritative posting"**: the non-rent categories move to a single balance authority (the projector, run in-tx via `ProjectInlineCtx`), replacing the split sync-service/projector writes that caused the wrong signs + missing agency-cash moves. Service becomes a thin transaction creator; `resolveAccountIDs` gains a case per category. Worked examples for the deposit return (re-categorised `deposit_refund`) and agency-borne vendor payment. Owner advances fixed as the first increment. |
| 2026-10-08 | 1.5     | M2 shipped in #1179 (one agency account per tenant; cash/commission/deposit as `agency_bucket` on the leg; balances projected; validated byte-identical on KCRA). Added **"Scenario sign reference"** with expected legs for first invoice (S1), recurring rent partial/full/overpayment (S2a–c), gift to agency (S3), owner advances (S4). **Resolved the renter_refund open decision**: overpayments are **not refunded** — they carry as a renter **credit** (negative AR, applied to the next invoice); genuine refunds are the deposit-return case or a rare explicit credit cash-back (`renter +X`, `agency_cash −X`). Extended the trust identity with a `Σ renter credits` term for held overpayments. |
| 2026-10-08 | 1.4     | Expanded the aggregate-boundary section with the **two middle grounds** — **M1** (one aggregate, buckets as a balance value object; three rows become a persistence detail) and **M2** (one account row + an explicit `agency_bucket` classification on the ledger entry; balances as projections). Added **why it cannot collapse to a single scalar balance** (asset/liability/equity) and a full **M2 domain model**: the `AgencyBucket` type, the `LedgerEntry.AgencyBucket` field, the `AgencyAccount` aggregate + `AgencyBalances` VO, how the three correlate (one account_id → many bucketed legs → per-bucket projections), a worked example, and the migration. Recommendation: M1 now, or M2 before Phase 3 if chosen instead. |
| 2026-10-08 | 1.3     | Added **"Open architecture decision — the agency-account aggregate boundary"**: documents that `EnsureAccountsProvisioned` auto-creates three rows per tenant, the DDD concern (three aggregates = facets of one concept), and the two sub-decisions (A: first-class `AccountType` vs resolver routing; B: one aggregate with sub-balances vs three aggregates) with pros/cons. Recommendation: keep the shipped model for Phase 3; schedule any boundary refactor separately. Decision left open for review. |
| 2026-10-08 | 1.2     | Phase 2 (commissionable base + deposit_liability + B-collect-2 recognition + renter-AR audit + fee KPI) shipped in #1176. Added the **"Reading the ledger" primer** (§ account_id-per-kind, `balanceDelta`, how to read a sign fix, worked examples) ahead of Phase 3, and recorded the **renter_refund sign as an open decision**. Noted the implemented design uses one `AccountType=agency` + three kinds + resolver routing (not new AccountType constants), and that `resolveAccountIDs` does not yet resolve the four Phase 3 categories. |
| 2026-10-07 | 1.1     | **Locked B-collect-2** (receipt + item-type-routed recognition). Corrected the invariant from a (wrong) per-entry zero-sum to the **trust balance-sheet identity**. Folded in the item-type routing table, `deposit`/`other` account types, the shared `commissionableBase()`, and reading the (currently dead) `commission_eligible` flag — per the money-movement map. Added the planned SWAD update. Supersedes the B-collect-1 recommendation. |
| 2026-10-07 | 1.0     | Initial plan. Concrete legs for rent collection + owner payout; account-type + balanceDelta changes; migration; fixes for the sign/self-cancel bugs found in the agency-account audit. |

## Why (summary)

The single `AccountType="agency"` ledger account is used with **inconsistent sign conventions**:
commission income (+) and agency operating expenses (−) are correct P&L movements, but client /
pass-through cash (owner payouts, owner advances, on-behalf vendor payments, renter refunds) is also
posted there — several with inverted signs — and `sales_commission` self-cancels. Audit (all tenants,
agency-account balanceDelta):

| Category | Δ | Verdict |
|---|---|---|
| `commission_income` | +18.98M | ✓ |
| operating expenses (office_rent, legal, marketing, …) | − | ✓ |
| `owner_period_payout` | −508M | ✗ client-money cash-out on the P&L account |
| `vendor_payment` | −108M | ✗ on-behalf cash-out on the P&L account |
| `sales_commission` | 0 | ✗ self-cancels — revenue lost |
| `owner_advance_disbursement` | +100k | ✗ wrong sign (cash out ↑) |
| `owner_advance_recoupment` | −100k | ✗ wrong sign (cash in ↓) |
| `renter_refund` | +100k | ✗ wrong sign (cash out ↑) |

Model B separates **client cash held in trust** from the agency's **commission/P&L**, routes every
money line by its **item type** (see `money-movement-ledger-map-and-gaps.md`), and enforces one
consistent reconciliation identity.

## Target account model

| AccountType | Natural-positive balance = | Sign rule (balanceDelta) |
|---|---|---|
| `renter` | what the renter owes (AR — a receivable sub-ledger, see invariant) | charge/debit → +, payment/credit/refund → − |
| `owner` | what the agency owes the owner (payable) | credit → +, debit/payment → − |
| `agency` | commission income − agency **operating** expenses (P&L retained) | credit → +, debit → − |
| **`agency_cash`** (NEW) | client cash the agency **holds** (trust) | in → +, out → − |
| **`deposit_liability`** (NEW) | refundable deposits held (agency_held only) | credit → +, refund/forfeit → − |
| **`other`** (NEW, optional / phase 2) | amounts owed to third parties (statutory, utilities) | credit → +, remit → − |

`agency_cash` reuses the **dormant** `financial.agency_accounts` row of `kind='cash'`;
`AccountType="agency"` stays the `kind='commission_revenue'` row. `deposit_liability` and `other` are
new account kinds. No per-owner/per-deposit explosion is required for the balances — they are folds
over ledger lines.

> Naming: `agency_cash` is **client money held in trust**, not the agency's own equity.

## The invariant (corrected): trust balance-sheet identity

This ledger is **account-per-role running balances**, not a strict debit=credit GL, and it is
**cash-basis** (owner/agency legs post on collection — decision doc 11). So a *per-transaction
zero-sum* is the wrong check (the renter charge at billing has no cash-basis counterpart). The right,
checkable invariant is:

> **`agency_cash` = Σ `owner` payables + Σ `deposit_liability` + Σ `other` payables + `agency` (commission − opex) + Σ `renter` credits**

i.e. the cash the agency physically holds equals everything it owes to others **plus** its own retained
margin. `renter` AR is mostly a **separate receivable sub-ledger** (charge at billing → settle at
payment) and stays outside this identity **while positive** (arrears are uncollected — not yet in cash).
When a renter **overpays**, its balance goes **negative** — that credit is prepaid client cash held in
trust and carried to the next invoice (**not refunded**, see Scenario S2c), so the sum of negative
renter balances (`Σ renter credits`) is a liability included on the right-hand side. Every event below
preserves this identity.

## Reading the ledger — a primer (accounts, `balanceDelta`, and how to read a sign fix)

This section explains how to read the sign tables in the rest of this doc. It answers two questions
that recur during Phase 3 (the sign-bug fixes): *where does a balance actually live?* and *what does
"current `entry_type` → `balanceDelta`" vs "plan target" mean?*

### A. Account **type** vs account **id** — the agency account is **three** rows, not one

A ledger leg (`financial.ledger_entries`) carries an `account_type` — `renter`, `owner`, or `agency`.
That is a **class**, not the account itself. The running balance lives on a specific **account row**
identified by `account_id`:

- **renter** → one row per renter/lease (`financial.renter_accounts`).
- **owner** → one row per owner (`financial.owner_accounts`).
- **agency** → **three rows per tenant** in `financial.agency_accounts`, one per `kind`. For KCRA today:

  | `kind` | `account_id` | balance |
  |---|---|---|
  | `cash` | `6c5ecc65…` | −221,617,500 (trust cash held) |
  | `commission_revenue` | `ce7a24d0…` | 20,305,112 (agency P&L) |
  | `deposit_liability` | `3788a14a…` | 0 (deposits held) |

So a leg stamped `account_type='agency'` is **not** enough to know which balance it moves — `cash`,
`commission_revenue`, and `deposit_liability` are distinct aggregates with distinct ids and balances.
`LedgerProjector.resolveAccountIDs` stamps the real `account_id` by **transaction category**: e.g. an
`owner_period_payout` resolves its agency leg to the `cash` row (`FindByTenantAndKind(kind=cash)`), so a
client-money payout moves **trust cash** and leaves the `commission_revenue` P&L clean. That routing is
exactly the Phase-1 fix for the "−508M payouts dragging the P&L negative" audit row.

> **Implementation note (design divergence).** The "Target account model" table lists `agency_cash` /
> `deposit_liability` / `other` as if they were new `AccountType` constants. The code that shipped took
> the other path: a single `AccountType='agency'` plus the three `agency_accounts.kind` rows, with
> `resolveAccountIDs` choosing the kind. Read every `agency_cash` / `deposit_liability` cell below as
> "the `agency_accounts` row of that kind", selected by `FindByTenantAndKind` — not a separate
> `AccountType`.

### B. `balanceDelta` — from a stored leg to a signed balance movement

An account's balance is a **projection**: `balance ≡ Σ balanceDelta(leg)` over that account's legs.
`balanceDelta(leg)` is a pure function of `(account_type, entry_type, amount)` returning the signed
minor-units the leg adds to its account (`ledger_projector.go:343`). The sign rules (same as the
"Target account model" table):

| account_type | balance up (+) when entry_type is… | balance down (−) when… |
|---|---|---|
| `renter` (AR — what the renter owes) | `charge`, `debit` | `payment`, `credit`, `refund` |
| `owner` (payable — what we owe the owner) | `credit` | `debit`, `payment` |
| `agency` (P&L / cash, per kind) | `credit` | `debit` |

**The `entry_type` a derive function picks *is* the sign.** Choosing `debit` vs `credit` on a leg is
choosing whether the target balance goes down or up. That is the whole mechanism behind the Phase 3
fixes: most are a one-leg `entry_type` change so `balanceDelta` yields the intended sign.

### C. How to read the Phase 3 sign table

- **"current `entry_type` → `balanceDelta`"** — run `balanceDelta` on the leg the *current* derive code
  emits; this is the signed movement it produces **today**.
- **"plan target"** — the signed movement the trust model **requires** for that account (from *Other
  categories* above).
- A mismatch is the bug. The fix = change the leg's `entry_type` so `balanceDelta` matches the target,
  **and** make sure `resolveAccountIDs` routes the agency leg to the right `kind` (see §E).

### D. Worked examples (these lock the signs)

**`owner_advance_disbursement`** — agency fronts cash to the owner against future rent:
- *agency_cash*: cash goes **out** → target **−X**. Current leg is `agency` **credit** → `balanceDelta`
  **+X**. ❌ Fix: `credit → debit`. (Audit row: `+100k`, "cash out ↑" — wrong.)
- *owner*: the agency pre-paid the owner, so the owner's payable goes **down** → target **−X**. Current
  leg is `owner` **debit** → **−X**. ✅ Already correct.

**`owner_advance_recoupment`** — later rent collected repays the advance:
- *agency_cash*: cash comes **in** → target **+X**. Current leg is `agency` **debit** → **−X**.
  ❌ Fix: `debit → credit`. (Audit row: `−100k` — wrong.)
- *owner*: the advance is repaid, payable restored → target **+X**. Current `owner` **credit** → **+X**. ✅

**`renter_refund`** — *resolved: the overpayment case does not occur.* Overpayments are **not refunded**;
the renter keeps a **credit** (negative AR) applied to the next invoice (see Scenario **S2c**). So the
earlier "overpayment refund" tension is moot — there is no leg to post for an overpayment beyond the
receipt that drives the renter balance negative.

Genuine refunds are rarer, explicit events, and they are **not** AR-overpayment returns:
- *Deposit return at move-out* — **decision (a), "apply, don't just refund"**. The deposit is a
  **payment instrument, not a revenue line — no commission is taken on it.** At move-out a **final
  invoice** is produced (remaining rent arrears + end-of-lease charges, e.g. repairs); each line
  recognises per its own rules through the normal invoice-settlement path, and the **total balance
  due** is the sum of those lines. The held deposit `D` is then **applied against that balance** like a
  renter payment funded from the deposit — apply `A = min(D, balanceDue)`:
  - apply portion: `deposit_liability −A`, `renter payment −A` (settles `A` of the outstanding
    invoice). Owner/agency **recognition is whatever those settled line items drive** (rent arrears →
    `owner +`, `agency +commission`; repairs → per how they're borne) — *not* a flat commission on `A`,
    and *none* on the deposit. The deposit (not fresh cash) funds the payment, so there is **no**
    `agency_cash +A` leg.
  - net return: `deposit_liability −(D−A)`, `agency_cash −(D−A)`.
  When nothing is owed (`A = 0`) this collapses to the full cash-out (`deposit_liability −D`,
  `agency_cash −D`). The trust identity holds because the applied `A` settles real invoice lines whose
  owner/agency recognition exactly offsets the `deposit_liability`/`renter`/`cash` movement.
- An *approved cash-back of a standing renter credit* (uncommon): `agency_cash −X` (cash out) and the
  renter leg **+X** — consuming the credit moves the negative AR back **toward zero** (a debit-direction
  move in AR terms), not further negative. The convention table's generic "`refund → −`" therefore does
  **not** apply to returning a renter credit; keep this event out of the hot path until it is actually
  needed.

  The `agency_cash` leg is **−X** under either option, so that half of the fix is safe to make now.

### E. Phase 3 is more than `entry_type` flips

Two structural facts make this a careful, staged change, not a search-and-replace:

1. **`resolveAccountIDs` does not yet handle these categories.** It resolves only `rent_collection`,
   `owner_period_payout`, and the renter audit legs (`ledger_projector.go:197-208`); `vendor_payment`,
   `renter_refund`, and `owner_advance_*` fall through to `default → false`, so the **async projector
   writes placeholder ids and skips the balance update**. Phase 3 must therefore (a) confirm the
   *actual* posting path per category (async projector vs a synchronous `LedgerService` write that
   stamps real ids), and (b) extend `resolveAccountIDs` to route each fixed agency leg to `kind=cash` —
   otherwise an `entry_type` fix never reaches a balance.
2. **Dropping the `balanceDelta` Path-1 (`amt < 0`) special case** depends on auditing every writer that
   currently **pre-signs** its amount (e.g. `PostPaymentToRenter` passes `Amount.Negate()`). Storing
   legs unsigned must land in lockstep with those writers, or already-correct legs double-flip. So the
   Path-1 removal is the **last** step, after the four derive functions are unsigned-consistent.

## Open architecture decision — the agency-account aggregate boundary

> **Status: OPEN — awaiting review.** This records a design concern raised during Phase 3 planning. It
> does **not** block the Phase 3 sign fixes (those are identical either way); it is about whether the
> agency account's *shape* should change before or independently of them.

### Current behaviour

`AgencyAccountService.EnsureAccountsProvisioned` provisions **three rows per tenant** —
`commission_revenue`, `cash`, and `deposit_liability` (`agency_account_service.go:181-196`) — each a
separate `AgencyAccount` aggregate instance (one `Kind` + one `Balance` + its own `account_id`), unique
per `(tenant_id, kind)`. This multi-row model predates Model B: the single agency row (2026-02-23)
was split into one-row-per-kind on 2026-05-17 (`commission_revenue` + a dormant `cash`), and Phase 2
(#1176) added `deposit_liability`.

### The concern (DDD)

Three aggregate instances that are really **facets of one concept** — the agency's financial position
(what it has earned, what cash it holds in trust, what deposits it is liable for) — is an awkward
aggregate boundary. "The agency account" is not one object you can load and reason about; it is three
rows a caller must fetch and compose, with a cross-row invariant (the trust identity) that no single
aggregate owns. Auto-provisioning all three on tenant setup reinforces that they are not independent
accounts so much as sub-ledgers of one account.

### Two independent sub-decisions

**A. How a ledger leg names its bucket** — first-class `AccountType` (the plan's original "Target
account model") vs a single `AccountType='agency'` routed to a `kind` row by `resolveAccountIDs` (what
shipped):

| | First-class `AccountType` (plan) | Kind + resolver routing (shipped) |
|---|---|---|
| Pros | Leg self-describes its bucket; `balanceDelta` sign rules explicit per type; reconciliation reads `account_type` directly | Small surface; one `agency` type; historical legs keep `account_type='agency'`; routing centralised |
| Cons | Bigger change (enum + `balanceDelta` + every derive fn + historical-leg migration) | `account_type` alone can't tell cash from commission; the resolver must cover **every** category (the Phase-3 gap); a missing case silently pollutes the P&L (the original −3B bug) |

**B. The aggregate boundary** — one `AgencyAccount` with sub-balances vs three aggregates (one per
kind, what shipped):

| | One aggregate, kinds underneath | Three aggregates (shipped) |
|---|---|---|
| Pros | "The agency account" is one object; the trust identity lives in one place; one provisioning step | Uniform with `owner`/`renter` (one row each); `FindByTenantAndKind` + `UNIQUE(tenant,kind)`; each balance independently queryable/lockable |
| Cons | Aggregate holds multiple balances (multi-column or child entities); non-uniform with the other account types; a real refactor | "The agency account" is really three; `GetStats` must compose them; the cross-kind trust identity spans rows; three provisioning steps |

### Clarification: this is not a change to the *ledger* model

Either shape preserves the ledger invariant: `balance ≡ SUM(balanceDelta(lines))`, account-per-role.
The three `agency_accounts` rows are filtered folds of the same journal; whether that fold lives in one
aggregate or three is a storage/boundary choice, not a journal change.

### Why it cannot collapse to a single scalar balance

The three kinds are not arbitrary partitions — they are **economically distinct** facets of the same
entity: `cash` is an **asset** (trust money physically held), `deposit_liability` is a **liability**
(owed back to depositors), and `commission_revenue` is **equity/P&L** (the agency's own retained
margin). The trust identity is a balance sheet — `cash = owner payables + deposit_liability + other +
commission` (Assets = Liabilities + Equity) — so a single undifferentiated agency balance re-commits
the −3B "Net Balance" bug (it added an asset outflow to an equity balance). The distinction **must**
survive somewhere. The design question is only *where*: on separate account rows (today), inside one
aggregate (M1), or on the ledger entry (M2).

### Two middle-ground options

**M1 — one aggregate, buckets as its balance breakdown (domain-only, cheap).**
`AgencyAccount` becomes **one aggregate per tenant** whose balance is a value object
`{cash, commission, deposit_liability, other}` with a `TrustImbalance()` method. The three
`agency_accounts` rows stay as a *persistence detail* behind the aggregate (loaded/saved together).
No ledger, projector, schema, or `resolveAccountIDs` change — callers just load one object
(`GetAgencyAccount(tenant)`) instead of three. Removes the "it's really three aggregates" smell with
near-zero risk.

**M2 — one account row + an explicit `agency_bucket` on the leg (entry-level, fuller).**
Collapse to a single `agency_accounts` row per tenant and move the kind classification **onto the
ledger entry** as `agency_bucket`. Per-bucket balances become projections over the journal. This is
the most faithful to the observation that "kind" is really an entry-level classification, not a
separate account. Expanded below.

### M2 domain model (expanded)

**The classification (new value type).** `AgencyBucket` replaces `AgencyAccountKind`, but lives on the
entry rather than the account row:

```
type AgencyBucket string
const (
    AgencyBucketCash             AgencyBucket = "cash"              // asset: trust cash held
    AgencyBucketCommission       AgencyBucket = "commission"       // equity/P&L: commission + fees − opex
    AgencyBucketDepositLiability AgencyBucket = "deposit_liability"// liability: refundable deposits held
    AgencyBucketOther            AgencyBucket = "other"            // liability: statutory/utility pass-through
)
```

**`LedgerEntry` — carries the bucket, only for agency legs.** Add one nullable field:

```
type LedgerEntry struct {
    AccountID    sharedDomain.ID   // for an agency leg: the ONE per-tenant AgencyAccount id
    AccountType  AccountType       // "agency" (unchanged — the class / whose ledger)
    AgencyBucket *AgencyBucket     // NEW: set iff AccountType == agency; nil for renter/owner/vendor
    EntryType    LedgerEntryType   // charge/payment/credit/debit/refund — still the sign source
    Amount       Money
    // …
}
```

`AccountType` answers *whose ledger* (renter / owner / **agency** / vendor); `AgencyBucket` answers
*which sub-account of the agency*. They are orthogonal: `account_type='agency'` + `agency_bucket='cash'`
means "the cash sub-account of this tenant's agency." Renter/owner/vendor legs leave `agency_bucket`
nil — those account types are single-purpose and need no sub-classification.

**`AgencyAccount` — one aggregate per tenant, bucketed balance.**

```
type AgencyBalances struct {   // value object owned by the aggregate
    Cash, Commission, DepositLiability, Other sharedDomain.Money
}
type AgencyAccount struct {
    ID       sharedDomain.ID     // ONE per tenant (the single account_id all agency legs point to)
    TenantID sharedDomain.ID
    Currency string
    Balances AgencyBalances
}
func (a *AgencyAccount) Apply(bucket AgencyBucket, delta int64) // fold one leg into the right bucket
func (a *AgencyAccount) TrustImbalance(ownerPayables, other int64) int64 // reconciliation helper
```

**How the three correlate (the key relationship).**

- **One-to-one:** a tenant has exactly one `AgencyAccount` (one `account_id`).
- **One-to-many:** that account has many `LedgerEntry` rows with `account_type='agency'`, each tagged
  with an `agency_bucket`.
- **Projection:** each sub-balance is a fold of the entries in its bucket —
  `AgencyAccount.Balances[b] ≡ Σ balanceDelta(leg) WHERE leg.account_id = a.ID AND leg.agency_bucket = b`.
  The aggregate's materialized `Balances` is a cache of that fold (updated as legs post), exactly as the
  single `balance` column is a cache today.
- **Sign is unaffected:** `balanceDelta` still derives sign from `(account_type, entry_type)` only; the
  bucket decides *which* sub-balance receives the delta, never its sign. So the Phase 3 sign fixes are
  unchanged — they additionally stamp `agency_bucket='cash'` on the cash-affecting legs.
- **Routing moves from "which row" to "which column":** `resolveAccountIDs` stops calling
  `FindByTenantAndKind` per leg; it stamps the single agency `account_id` on every agency leg and sets
  `agency_bucket` from the recognition routing (the same `category`/`LineKind → bucket` map that picks
  the kind today). This is why M2, if chosen, must land **before** Phase 3 — it subsumes the resolver
  work the sign fixes otherwise need.

**Worked example** — payment 500k = rent 400k (10% comm) + penalty 50k + deposit 50k (agency_held):

| leg | account_type | agency_bucket | entry_type | balanceDelta |
|---|---|---|---|---|
| cash received | agency | `cash` | credit (in) | +500k |
| rent commission | agency | `commission` | credit | +40k |
| penalty → agency revenue | agency | `commission` | credit | +50k |
| deposit held | agency | `deposit_liability` | credit | +50k |
| owner net | owner | — (nil) | credit | +360k (on the owner account) |

One `AgencyAccount` now reads `Cash +500k`, `Commission +90k`, `DepositLiability +50k`. Trust check:
`cash 500k == owner 360k + deposit_liability 50k + commission 90k` = **500k** ✓ — the same identity, now
expressed as buckets of a single aggregate rather than three separate accounts.

**Migration (M2).** Add nullable `agency_bucket` to `financial.ledger_entries`; backfill existing agency
legs from the current `account_id → agency_accounts.kind` join; repoint those legs to the single agency
`account_id`; collapse the three rows to one (carry the per-kind balances into `Balances`); update
`resolveAccountIDs`, `GetStats`, and the reconciliation view to read buckets. Balances are projections,
so re-import tenants self-heal; live tenants use the flag-gated re-projection already planned for
Phase 5.

### Recommendation

- **M1 now** (before Phase 3): directly addresses the DDD concern, is a safe domain-only refactor, and
  gives the trust-identity invariant a home — without touching the sign-fix surface.
- **M2 later** (fold into Phase 5's reconciliation/backfill) — or, if we want M2 *instead* of M1, do it
  **before** Phase 3 so the resolver/bucket work is done once. Sub-decision A (first-class
  `AccountType`s) is the largest, lowest-priority move and can wait for Phase 5/6.
- Keep the shipped three-row model only if neither refactor is scheduled; the Phase 3 sign fixes work
  against it unchanged. **Decision owner: pick M1-now vs M2-before-Phase-3 (vs defer).**

## B-collect-2 — rent collection (LOCKED)

A single renter payment is received into trust, then **recognised across the settled invoice lines by
`LineKind`**. One atomic transaction, two leg-groups:

**(1) Receipt** — for the full amount paid:
| Account | Entry type | balanceDelta |
|---|---|---|
| `renter` | payment | −paid (AR settled) |
| `agency_cash` | in | +paid (cash held) |

**(2) Recognition** — per settled line, routed by `LineKind` (× commission rate from the shared base):
| LineKind | Legs (balanceDelta) |
|---|---|
| `rent`, `prepaid_rent` (commissionable) | `owner` +(amt − comm), `agency` +comm |
| `penalty`, `fee`→agency (agency_fee/application/renewal) | `agency` +amt (agency revenue) |
| `deposit` (custody = agency_held) | `deposit_liability` +amt |
| `deposit` (custody = owner_held / previously_satisfied) | **no ledger leg** — informational only |
| statutory / utility pass-through | `other` +amt (phase 2; until then → agency revenue flagged) |
| `discount` / `credit` | reduce the corresponding claim |

**Worked example** — payment 500k = rent 400k (10% comm) + penalty 50k + deposit 50k (agency_held):
- Receipt: `renter −500k`, `agency_cash +500k`
- Recognition: `owner +360k`, `agency +40k` (rent comm), `agency +50k` (penalty), `deposit_liability +50k`
- Identity check: Δ`agency_cash` +500k == `owner` +360k + `deposit_liability` +50k + `agency` +90k = **+500k** ✓

**Why B-collect-2, not B-collect-1:** B-collect-1 (one entry, commission on the whole payment) is the
reference model's *rejected* payment-level scoping — it cannot represent this mixed payment, over-
commissions penalty/deposit, and would **regress** the invoice path (which already scopes to the rent
portion). B-collect-2 makes commission scoping, deposit custody, penalty/fee routing, and pass-throughs
all fall out of the one item-type table.

> We do **not** need to persist item-type on `payment_allocations` first — the recognition legs read
> `LineKind` from the settled invoice's items at posting time, exactly as `invoice_ledger_poster`
> already does for the rent portion. Persisting item-type on allocations is a later optimisation.

## Owner payout — reversement of 450,000 (net to owner)

| Account | Entry type | balanceDelta |
|---|---|---|
| `owner` | payment | −450,000 (payable down) |
| `agency_cash` | out | −450,000 (cash out) |

Identity: Δ`agency_cash` (−450k) == Δ`owner` (−450k). The **commission account is never touched**.
Uses `NetAmount` (the #3 fix, merged #1165). Store unsigned and let `balanceDelta` derive the sign from
entry_type (removes the pre-signed `Negate()` special case).

## Other categories (same trust pattern — folds in the audit fixes)

- `deposit refund` (**decision (a), apply-then-return** — deposit is non-commissionable): a final
  invoice carries the end-of-lease charges (arrears + repairs, each recognised per its own line rules);
  apply `A = min(D, balanceDue)` of the deposit against it — `deposit_liability −A`, `renter payment −A`
  (owner/agency recognition is driven by the settled line items, *not* a flat commission on `A`; no
  `agency_cash +A`, the deposit funds the payment) — then return the net: `deposit_liability −(D−A)`,
  `agency_cash −(D−A)`. With `balanceDue = 0` this is the plain full cash-out (`deposit_liability −D`,
  `agency_cash −D`). `deposit forfeit → owner`: `deposit_liability −X`, `owner +X` (recognised as owner
  income at the forfeit event).
- `vendor_payment` (owner-borne, incl. **property tax** via the owner-expense path): `owner −X`
  (owner funds used) + `agency_cash −X` (cash out). Agency-borne opex: `agency −X` + `agency_cash −X`.
- `renter_refund` (rare — an explicit cash-back of a standing renter credit; **not** an overpayment
  return, which carries as a credit per S2c): `renter +X` (credit consumed, AR → 0) + `agency_cash −X`.
- `owner_advance_disbursement`: `owner −X` (receivable from owner) + `agency_cash −X`. Fixes sign.
- `owner_advance_recoupment`: `owner +X` (advance repaid) + `agency_cash +X`. Fixes sign.
- `sales_commission`: `agency_cash +X` + `agency +X` (revenue). Fixes the self-cancel.
- `owner_gift` (NEW): `agency +X` (agency revenue) + `agency_cash +X`.

## Scenario sign reference (expected legs)

The expected ledger legs for the real scenarios, in the shipped **M2** model (one agency account per
tenant; `cash` / `commission` / `deposit_liability` are **buckets** on the agency legs). Sign reminder:
`renter` AR — charge `+`, payment `−`; `owner` payable — credit `+`, debit/payment `−`; agency `cash` —
in `+`, out `−`; agency `commission` — credit `+`, debit `−`; agency `deposit_liability` — credit `+`,
refund `−`. Cash-basis: owner/agency/deposit legs post **on collection**, not at billing. Worked with
rent **100,000**, commission **10%**, deposit **100,000**.

### S1 — First invoice (full CIV composition)

The first invoice (`Première Facture`) can carry many line items — see
`docs/proposals/customizations/03-civ-agency-validation.md` §"Canonical composition matrix". Each line
item recognises to a bucket by its **type** (B-collect-2 / `commissionableBase`), so the first invoice
is just S2a applied line-by-line. Worked with a professional lease, rent 10% commission, key money 10%:

| Line item (code) | Amount | Recognises to | balanceDelta |
|---|---|---|---|
| rent, month 1 (`rent`) | 200,000 | `owner` +180,000 · `agency · commission` +20,000 | commissionable |
| advance rent (`prepaid_rent`) | 200,000 | `owner` +180,000 · `agency · commission` +20,000 | commissionable |
| security deposit (`security_deposit`) | 400,000 | `agency · deposit_liability` +400,000 | trust liability |
| key money / pas-de-porte (`key_money`) | 1,000,000 | `owner` +900,000 · `agency · commission` +100,000 | commission discretionary (10/5/0) |
| registration fee (`registration_fee`) | 150,000 | `agency · other` +150,000 | statutory pass-through¹ |
| stamp duty (`stamp_duty`) | 10,000 | `agency · other` +10,000 | statutory pass-through¹ |
| application fee (`application_fee`) | 50,000 | `agency · commission` +50,000 | agency revenue |
| recurring charges (`recurring_fees`) | 25,000 | `agency · other` +25,000 | pass-through — HOA / utilities¹ |

**Issue** — one renter-AR charge for the whole invoice: `renter` charge **+2,035,000** (AR).

**Pay 2,035,000 — receipt:** `renter` payment **−2,035,000** (AR → 0) · `agency · cash` in **+2,035,000**.

**Recognition** (per the table above, on collection):

| bucket / account | total |
|---|---|
| `owner` | +1,260,000 (180 + 180 + 900) |
| `agency · deposit_liability` | +400,000 |
| `agency · other` | +185,000 (150 + 10 + 25) |
| `agency · commission` | +190,000 (20 + 20 + 100 + 50) |

Identity: Δ`cash` **+2,035,000** == owner 1,260,000 + deposit_liability 400,000 + other 185,000 + commission 190,000 = **+2,035,000** ✓. Renter AR = 0.

¹ `registration_fee` / `stamp_duty` (statutory, remitted to government) and `recurring_fees` (charges
locatives — HOA / utilities) are all **pass-throughs** collected from the renter for third parties → the
`other` bucket (Phase 4). None are owner income or agency revenue. Until the `other` bucket ships they
route to `agency · commission` with a flag (per "Other categories"), which would overstate commission by
185,000 here — the reason Phase 4 matters for CIV.

> Partial / overpayment on the first invoice behave exactly as **S2b / S2c** (recognise only the
> collected amount pro-rata; any excess carries as a renter credit — not refunded).

### Where renter AR (arrears / credit) is recorded

The renter's positive-or-negative balance lives in **`financial.renter_accounts.balance`** — a single
running `Money` per renter account, updated after each renter leg posts (`UpdateBalance`):

- **positive** = **arrears** (renter owes); `CheckArrearsStatus()` flips the account status to
  `in_arrears`.
- **negative** = **credit** (overpayment / prepayment), carried to the next invoice (S2c).
- **zero** = square.

It is also fully reconstructable from the renter **ledger legs** — the `renter_charge` (on issue) and
`renter_payment` (on settlement) audit entries (#1168) — so `balance ≡ Σ balanceDelta(renter legs)`.
The materialised `balance` is the cache; the legs are the journal. Arrears/credit are therefore **not** a
separate table — they are the sign of this one balance.

### S2 — Recurring rent payment (rent 100,000, 10% comm; deposit already held)

Issue (every period): `renter` charge **+100,000** (AR).

**S2a — Full payment (100,000)**

| Leg | entry_type | balanceDelta |
|---|---|---|
| `renter` | payment | **−100,000** (AR → 0) |
| `agency · cash` | in | **+100,000** |
| `owner` | credit | **+90,000** |
| `agency · commission` | credit | **+10,000** |

Identity: Δcash +100,000 == owner +90,000 + commission +10,000 ✓.

**S2b — Partial payment (60,000 of 100,000)** — recognise only what was collected:

| Leg | entry_type | balanceDelta |
|---|---|---|
| `renter` | payment | **−60,000** (AR **+40,000** arrears remain) |
| `agency · cash` | in | **+60,000** |
| `owner` | credit | **+54,000** |
| `agency · commission` | credit | **+6,000** |

Identity: Δcash +60,000 == owner +54,000 + commission +6,000 ✓. Renter still owes 40,000.

**S2c — Overpayment (120,000 of 100,000)** — **not refunded**; the extra carries as a renter credit:

| Leg | entry_type | balanceDelta |
|---|---|---|
| `renter` | payment | **−120,000** (AR: +100,000 − 120,000 = **−20,000 credit**) |
| `agency · cash` | in | **+120,000** |
| `owner` | credit | **+90,000** |
| `agency · commission` | credit | **+10,000** |

Only the 100,000 that settles the invoice is recognised; the extra 20,000 stays as cash held against the
renter's **−20,000 credit** (consumed by the next invoice's charge — no refund). Identity (extended):
Δcash +120,000 == owner +90,000 + commission +10,000 + **renter credit 20,000** = **+120,000** ✓.

### S3 — Gift to the agency

The agency receives a gift of X as its own revenue (new cash in):

| Leg | entry_type | balanceDelta |
|---|---|---|
| `agency · cash` | in | **+X** |
| `agency · commission` | credit (revenue) | **+X** |

Identity: Δcash +X == commission +X ✓ (asset = equity; no owner/deposit leg).

### S4 — Owner advances

**S4a — Disbursement** (agency fronts X to the owner against future rent):

| Leg | entry_type | balanceDelta |
|---|---|---|
| `agency · cash` | out | **−X** |
| `owner` | debit | **−X** (payable down / receivable from owner) |

Identity: Δcash −X == owner −X ✓.

**S4b — Recoupment** (future rent collected repays the advance):

| Leg | entry_type | balanceDelta |
|---|---|---|
| `agency · cash` | in | **+X** |
| `owner` | credit | **+X** (advance repaid, payable restored) |

Identity: Δcash +X == owner +X ✓.

> The owner-advance agency legs are **wrong-signed in the current code** (audit: disburse +100k, recoup
> −100k on the P&L); **Phase 3** implements the S4 target signs above and routes them to the `cash`
> bucket.

## Commission scoping (one shared base)

- Introduce **`commissionableBase(ownerID, period)`** as the single commission computation, consumed by
  the ledger recognition legs, the **owner statement aggregator**, and the **disbursement** — killing
  the three divergent computations (schedule whole-amount, invoice rent-portion, statement whole-
  recovered) documented in the money-movement map.
- Base = Σ cleared amounts allocated to **commissionable** lines. Drive "commissionable" off the
  **`commission_eligible`** flag already persisted on `financial.invoice_items` (currently a dead flag),
  defaulting by `LineKind` (rent/prepaid_rent = true; penalty/deposit/fee/tax = false).
- One **rate source** (resolve the drift between `owner.DefaultCommissionValue` and
  `ownerAccount.CommissionRate`; prefer the historical per-owner/period rate via `CommissionLookup`).

## Phase 3 — projector-authoritative posting (approach)

Phase 3 fixes the sign/trust bugs on the non-rent categories (`vendor_payment`, `renter_refund`,
owner advances, `sales_commission`). The audit confirmed these were posted with **split balance
authority**: the synchronous service did its own `Balance.Add/Subtract` + `UpdateBalance` + posted a leg,
*and* the projector derived its own (unresolved — `resolveAccountIDs` had no case) dead legs. That split
is the source of the wrong signs, the missing agency-cash movements, and the double-write risk.

**Decision: make the projector the single balance authority for these categories**, the same pattern
`rent_collection` / `owner_period_payout` already use. The projector runs **synchronously in the
service's own tx** via `ProjectInlineCtx` (already used by payment-center, rent, rebuild) — so this is
*not* eventual consistency.

- The service becomes a **thin transaction creator**: `CreateTransactionCtx({Category, Amount, ClientID,
  metadata})` → `ProjectInlineCtx(tx)`. It **deletes** its own lock + `Balance` math + `UpdateBalance` +
  manual leg.
- The projector owns it: `deriveXxx` (correct signs/buckets) → `resolveAccountIDs` (a new case per
  category, routing legs to real account ids + the `agency_bucket`) → `computeAndApplyBalancesOnTx`
  applies every balance. `balance ≡ Σ balanceDelta(legs)`, one writer.
- Idempotency is already handled by the `(transaction_id, leg_index)` unique index.

```
// BEFORE (split authority)                    // AFTER (projector-authoritative)
acct = GetByIDForUpdate(...)                    tx = CreateTransactionCtx({Category, Amount, …})
newBal = acct.Balance.Subtract(amt)             ProjectInlineCtx(tx)   // resolves + applies ALL balances
PostEntriesCtx([NewLedgerEntry(...)])           // lock / Balance math / UpdateBalance / manual leg: DELETED
acct.UpdateBalance(newBal)
```

**Worked — renter security-deposit return, 100,000** (re-categorised `deposit_refund`, not `renter_refund`
— a deposit return lives in `deposit_liability`, not renter AR):

| leg | account · bucket | entry_type | balanceDelta |
|---|---|---|---|
| 0 | `agency · deposit_liability` | debit | −100,000 |
| 1 | `agency · cash` | debit | −100,000 |

Identity: Δcash −100,000 == Δdeposit_liability −100,000 ✓. **Renter AR untouched.** (A move-out with
arrears composes this with a `deposit_liability −arrears` + `renter payment −arrears` offset.)

**Worked — agency-borne vendor payment, 100,000** (commission moved at *accrual*, never on payment):

| leg | account · bucket | entry_type | balanceDelta |
|---|---|---|---|
| 0 | `vendor` | debit | −100,000 (payable down) |
| 1 | `agency · cash` | debit | −100,000 (cash out) |

Identity: Δcash −100,000 == Δvendor −100,000 ✓ — fixes the "−108M on the P&L" bug (payment no longer
touches `commission`).

**Order:** owner advances (done — projector-authoritative, #Phase-3 branch) → `vendor_payment` →
`renter_refund` / `deposit_refund` → `sales_commission` → `balanceDelta` unsigned cleanup (safe once each
category has a single writer) → KCRA trust-identity validation.

## Code changes

1. `ledger_entry.go` — add `AccountTypeAgencyCash`, `AccountTypeDepositLiability`, `AccountTypeOther`.
2. `ledger_projector.go` `balanceDelta` — add the new account cases; drop the Path-1 pre-signed
   special case once legs are stored unsigned.
3. `ledger_projector_derive.go` — `deriveRentCollection` → B-collect-2 (receipt + item-type recognition,
   reading `LineKind` + `commission_eligible`); `deriveOwnerPayout` (owner + agency_cash, NetAmount);
   deposit/refund/forfeit; `deriveVendorPayment`/`deriveRenterRefund`/`deriveOwnerAdvance*`/
   `deriveSalesCommission`/`owner_gift` per the tables.
4. `ledger_projector_pgx.go` `resolveAccountIDs` — resolve `agency_cash`/`deposit_liability`/`other`
   to their account rows (`FindByTenantAndKind`), auto-create if missing.
5. `AgencyAccountService.GetStats` — expose `CommissionRevenue` (`agency`) **and** `TrustCash`
   (`agency_cash`) separately; the dashboard must read one explicitly, never the old commingled number.
6. **`commissionableBase()`** shared function + switch the owner statement + disbursement onto it.
7. `transaction_reconciliation` view — replace with the **trust-identity** check (below).

## Reconciliation view

Replace the raw-amount `SUM=0` view (valid only for pre-signed rent legs; false signals elsewhere) with
the **trust identity**: per tenant, assert `agency_cash == Σ owner payables + Σ deposit_liability +
Σ other + agency`. Expose a `GetTrustImbalance(tenantID)` for monitoring; a non-zero imbalance is the
real "unbalanced" signal.

## Migration / backfill

Balances are projections (`balance ≡ SUM(lines)`), so:
- **Dev / re-import tenants:** the re-import wipes + re-projects → corrected on next re-import.
- **Live tenants:** flag-gated one-shot **re-projection** (re-derive from `transactions` /
  `transaction.created`) OR an append-only corrective migration that re-routes the historical
  payout/advance/refund/sales legs to the new accounts and recomputes balances. Never edit balances.

## Verification
- **Unit (projector):** each event preserves the trust identity; rent collection posts receipt +
  item-typed recognition; payout touches `owner` + `agency_cash` only (never `agency`); deposit →
  `deposit_liability`; penalty/fee/gift → `agency`; sign-bug categories corrected; `sales_commission`
  records revenue; `commissionableBase` excludes penalty/deposit/fee.
- **Integration:** project collection + payout + deposit + refund → `agency` == Σ commission − opex,
  `agency_cash` == received − disbursed, trust identity == 0; re-projection idempotent; owner statement
  commission == ledger commission == disbursement commission (one base).
- **Live KCRA smoke (after re-import on this build):** `agency` (commission) ≈ +18.98M (positive),
  `agency_cash` reflects collections − payouts, trust imbalance 0.

## Rollout
- Flag-gate; land behind the re-import flow first (dev), then the live re-projection.
- `#3 NetAmount` fix already shipped (#1165) — correct under both the current model and Model B.
- Sequence after the legacy-Dashboard retirement (#1160) so no surface shows the commingled number
  during the transition.

## Planned SWAD update (after the new model is in place)

> **DONE (2026-10-18) — `account-ledger-swad.md` → v4.0.** Aligned to the implemented
> `agency_bucket` model (Model B via per-leg buckets, not separate account types):
> documented the 5 buckets + the 4-leg invoice-first rent flow, added `vendor` +
> `agency_bucket` to the domain model and sign conventions, marked the SUM=0
> reconciliation view obsolete and documented the (unenforced) `TrustImbalance`
> identity, and re-scored the "Known Divergences" against current code/DB — most
> fixed/superseded, with the owner `owner_accounts.balance` double-count recorded as
> the one confirmed live defect (ledger +145.4M vs cache −268.6M, reproduced by the
> 2026-10-18 re-import). The checklist below is the original intent; the as-shipped
> model uses buckets rather than new account types.

Once implemented, revise `docs/architecture/account-ledger-swad.md` (→ v4.0) to make Model B the
**documented design**, not a divergence note:
- Domain Model: add `agency_cash` (trust), `deposit_liability`, `other` aggregates/account types;
  reclassify `agency` as commission/P&L only.
- Double-Entry Accounting: replace the triple-entry rent example with the **B-collect-2** receipt +
  item-type recognition; document the **item-type → routing + commissionable** table as the source of
  truth; document `commissionableBase()`.
- Balance Sign Conventions: add rows for `agency`, `agency_cash`, `deposit_liability`, `other`.
- Reconciliation: replace the `SUM=0` view with the **trust-identity** check.
- Resolve the "Known Divergences & Latent Bugs (2026-10)" section — move each item to "fixed in vN"
  with the PR reference, leaving the section as historical context.

## Out of scope
- Full general-ledger / chart-of-accounts migration (keeps the account-per-role model).
- Accrual revenue recognition (owner/agency stay cash-basis per decision doc 11).
- Referral/broker payout (owner-neutral agency payable) — later phase.
