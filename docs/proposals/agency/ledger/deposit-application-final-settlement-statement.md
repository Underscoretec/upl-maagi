# Deposit application at move-out — the final settlement statement (*solde de tout compte*)

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-11-22 | 0.9     | **Owner-held deposits.** New knob `leasing.deposit_custody_default` (held_by_agency \| held_by_owner): platform default the agency, Côte d'Ivoire default the owner, overridable per agency; a new or imported lease with a deposit takes it unless it says otherwise. Collection: an owner-held deposit is credited to the owner (no commission) instead of `deposit_liability`. Move-out: the owner's balance gives the deposit back wherever an agency-held one is released; unpaid rent it covers is credited net of commission; a refund is paid from the owner's available funds only, the rest owed to the renter by the owner. See §"Owner-held deposits". |
| 2026-10-09 | 0.8     | **Configurable dimensions wired (item 1).** New `SettlementPolicy` domain type (commission-on-arrears + deposit-application priority: arrears_first [default] / restoration_first / pro_rata) with an L0 AGIRE default; resolved per-tenant via the shared customizations framework (`SettlementPolicyResolver`: L0 default + L2 `organizations.settings.settlement_policy` override, read by `SettlementPolicySettingsReader`). `processSettlementAltB` now drives the arrears split + commission gate off the resolved policy (fail-open to default). Wired into bootstrap (also fixed: the owner-account reader that drives arrears recognition was only wired in tests — now wired in prod). Tests: `SettlementPolicy` unit tests + `TestDepositApplication_PolicyCommissionOff` (end-to-end commission-off). Restoration bearer stays per-expense (set at expense creation), not a settlement-time policy. |
| 2026-10-09 | 0.7     | **Increment 2 implemented + green.** New `deposit_application` category (projector-authoritative derive + resolver); `processSettlementAltB` rewritten to apply the deposit to the renter AR (no re-charge — the double-charging `manual_adjustment`/`renter_refund` legs removed), with owner+commission recognition on the settled arrears and the net-refund/residual branch. Trust identity verified for residual (ETST) + net-refund cases. Tests: `TestDepositApplication_{Residual,NetRefund,NoDoubleCharge}` + projector unit tests; full financial integration suite + events/domain unit green. |
| 2026-10-09 | 0.6     | **LOCKED.** Final simplification (agency): the deposit is applied to the renter's **total balance due regardless of custody** — the total balance paid is what matters; custody no longer branches the ledger application at all (it is at most a reporting/where-the-cash-sits attribute). Default cash model: the deposit is trust-held (`deposit_liability`), so application posts `renter payment −A` + `deposit_liability −A`, net refund `agency_cash −(D−A)` or residual AR. Corrected the 0.4 "Increment 1 superseded" note: Increment 1's renter-bearer shape is **valid** — restoration is the renter owing while the agency pays the vendor as a renter-funded conduit (`[renter charge, vendor credit]` → `[vendor debit, agency_cash]`), which the deposit then settles. Proceeding to implement Increment 2 (the deposit application) from this locked spec. |
| 2026-10-09 | 0.5     | **Generalized to a multi-agency platform model** (AGIRE is one agency; its behaviour becomes the *default config*, not hard-coded). Headline principle: **decouple deposit *custody* from deposit *application*.** Clarified (agency): the deposit is **always simply deducted from the renter's total amount due**, by a configurable priority, in **every** custody mode — custody only changes the **return-to-owner / refund cash mechanics**, never *what* the deposit covers. Added the **generic engine** (compute total obligation → apply deposit by policy → settle cash per custody → recognise owner/commission per the management agreement → carry residual as renter AR) and the configurable dimensions (application priority, commission-on-arrears, restoration bearer/arranger, write-off). Noted statutory concerns (segregated trust, return-deadline, deposit interest). Reordered this history descending. |
| 2026-10-09 | 0.4     | Added the **deposit-custody dimension** (`rental.leases.deposit_custody`; only `held_by_agency` moves the agency trust ledger) as a branch: **owner-held** deposit applies to unpaid rent (owner's claim); **agency-held** funds restoration + refunds the remainder. Confirmed **commission applies to arrears**; **restoration is a renter-funded pass-through** (agency restores with the renter's money via the `other` bucket, not its own funds); **counter-offer** approval sets the settled total. Flagged that **Increment 1's renter-bearer derive branch (agency-fronts-vendor) is superseded** by this model and must be revised/reverted (the `balanceDelta` vendor fix stays valid). *(Superseded in part by 0.5: custody does not gate application.)* |
| 2026-10-09 | 0.3     | Added the **confirmed business model** (renter AR already reflects arrears continuously; deposit touched only at termination; common 2-month-deposit-settles-arrears case) → the settlement must **apply the deposit, not re-charge**. Flagged a **potential pre-existing double-charge** in `processSettlementAltB` (adds a deductions charge on top of the already-charged AR). Recorded the **implementation insight**: the deposit application is a **payment allocation funded by the deposit** — reuse the invoice-collection recognition, swapping the `PostAgencyCashIn` (+cash) leg for `deposit_liability −A`. **Increment 1 shipped**; Increment 2 scoped concretely. |
| 2026-10-09 | 0.2     | Locked the four open questions with the agency's answers: (1) partial-deposit priority **arrears → utilities → repairs**; (2) residual `C−D` is a **standing renter AR actively pursued** (dunning → court → occasional write-off), write-off a separate later event out of #3 scope; (3) utilities/repairs are **always renter-borne** — owner-borne branch dropped; (4) by the time a line reaches the statement the agency arranges/settles the vendor and recoups from the renter. |
| 2026-10-09 | 0.1     | Initial design note. Grounds Phase 3 #3 (deposit-return settlement, decision (a)) in the real AGIRE *Détail solde de tout compte* (ETST / TCHIMOU example). Establishes the invoice-native model: the statement is a consolidated final charge statement, the deposit is a non-commissionable credit applied against the total, each charge line recognises per its own kind, and only the net is returned as cash (or carried as a residual renter receivable). |

> **Reading guide.** The **current authoritative model is §"Generic platform model (AGIRE = default
> config)"** below. The sections before it (Context → worked examples → implementation plan) are
> AGIRE-grounded and record how the model evolved; where they differ from the generic model, the generic
> model wins. See the Revision History (newest at top) for the trail.

## Context

`docs/proposals/agency/ledger/model-b-trust-accounting-implementation-plan.md` (rev 1.7) resolved the
deposit-return decision as **(a) — "apply, don't just refund"**: the held security deposit is a
**payment instrument, not a revenue line — no commission is taken on it**. At move-out a final
statement lists the end-of-lease charges; the deposit is applied against their total; only the net is
returned as cash (or, when charges exceed the deposit, the renter owes the residual).

This note grounds that decision in the real artifact the agency issues after a lease ends — AGIRE's
**Détail solde de tout compte** — and turns it into a concrete ledger design.

### The real artifact (ETST / TCHIMOU, Appartement Dokui)

Entrée 01-juin-20 · sortie 11-févr-26 · arrêté 12-avr-26.

| Libellé | Ressources | Dépenses |
|---|---:|---:|
| Dépôt de garantie | 180 000 | |
| Loyer impayé | | 824 000 |
| Solde factures — Facture CIE | | 46 270 |
| Solde factures — Facture SODECI | | 3 505 |
| Travaux de remise en état — Plomberie | | 98 000 |
| Travaux de remise en état — Menuiserie | | 81 000 |
| Travaux de remise en état — Nettoyage | | 70 000 |
| Travaux de remise en état — Electricité | | 35 500 |
| Travaux de remise en état — Peinture intérieure | | 215 500 |
| **Total** | **180 000** | **1 373 775** |
| **Solde de tout compte** | | **1 193 775** (*en notre faveur*) |

The deposit (180 000, a **Ressource**) is applied against total charges (1 373 775, **Dépenses**),
leaving **1 193 775 owed by the renter**. The deposit is fully consumed and **no cash is returned**.

## The model

The *solde de tout compte* **is** a consolidated final invoice:

- **Charges (Dépenses)** are line items, each with its own recognition rule.
- **The deposit (Ressource)** is a credit applied against the charge total — exactly like the renter
  paying the invoice, funded from the held deposit rather than fresh cash. It is **non-commissionable**.
- **The net** is either returned to the renter as cash (deposit > charges) or carried as a **residual
  renter receivable** (charges > deposit — the ETST case).

### Charge taxonomy — two recognition kinds

Every Dépense line reduces to one of two kinds:

1. **Rent arrears** (`Loyer impayé`) — unpaid rent. Recognises on collection as a normal rent
   settlement: `owner +ownerPortion`, `agency +commission`. In invoice-mode these are the lease's
   outstanding rent invoices.

2. **Renter-bearer vendor expense** (`Solde factures` CIE/SODECI + `Travaux de remise en état`) — the
   agency fronts a third-party vendor (utility company, plumber, painter) and **recoups the cost from
   the renter**. This is the **`vendor_payment` with `bearer_type = renter`** case that Phase 3 **#2
   explicitly deferred** (`resolveVendorPaymentAccounts` returns `false` when `needRenter`). #3
   finishes it.

> Utilities and repairs are both "agency paid a vendor, renter owes it back." They differ only in
> timing (utilities accrue during tenancy; *travaux de remise en état* are incurred after move-out,
> before re-letting) — not in ledger treatment.

> **Simplification (agency decision):** if the renter resolves an issue with their **own** vendor, that
> line is removed from the (revised) final statement and is **never posted** — it has no agency cash
> flow and no agency receivable, so there is nothing to track. Consequently **every line that remains on
> the statement is an agency-fronted renter-bearer charge** (`[renter charge, vendor credit]` →
> `[vendor debit, agency_cash credit]`). There is no "renter paid their own vendor" ledger path. This
> removes scope without affecting correctness: each posted line maps 1:1 to a real agency outlay + a
> matching renter receivable, so the trust identity has no phantom charges. The only requirement is that
> a line be posted when the agency **commits to paying** that vendor (normal accrual→payment timing).

## Ledger postings

Notation: `D` = deposit held, `C` = total charges, `A = min(D, C)` = deposit applied.
Buckets on the single agency account: `cash`, `commission`, `deposit_liability` (M2).

### Per-charge recognition (when settled)

- **Rent arrears `r`:** `renter payment −r`, `owner +ownerPortion(r)`, `agency(commission) +commission(r)`.
  Funded from the deposit → **no** `agency_cash +r` leg (the cash was already held as deposit).
- **Renter-bearer vendor expense `v`:** the agency already paid the vendor
  (`vendor −v` settled, `agency_cash −v` out) when the work/utility was invoiced; the renter was
  charged (`renter +v`). Settling it from the deposit: `renter payment −v`, `deposit_liability −v`
  (the deposit releases to back the recoup) — net cash neutral for this line because the agency's
  earlier `agency_cash −v` is now offset by consuming held deposit instead of returning it.

### Deposit application + net

- Apply `A` across the charge lines above (highest-priority first; order TBD — see Open questions).
- **Net return (`D > C`):** `deposit_liability −(D−C)`, `agency_cash −(D−C)` (cash out to renter).
- **Residual (`C > D`, the ETST case):** deposit fully applied (`A = D`); the unsettled `C − D` remains
  **renter AR +(C−D)** — a receivable the agency pursues. No cash moves.

### Worked example — ETST (C = 1 373 775, D = 180 000, so A = D = 180 000)

Assume, for illustration, commission 10% on rent arrears and that utilities + repairs
(549 775) are agency-fronted renter-bearer expenses already paid to vendors.

Deposit applied (A = 180 000), consumed by charges in priority order. With the deposit fully absorbed:

- `deposit_liability −180 000` (deposit released to back the applied charges)
- `renter payment −180 000` (180 000 of the renter's 1 373 775 AR settled)
- owner/agency/vendor recognition **of the 180 000 actually settled**, split by which lines the
  180 000 covers (per the priority order).
- **No `agency_cash` movement** — the deposit, not cash, funded the settlement, and nothing is returned.
- **Residual renter AR: +1 193 775** remains (the *solde de tout compte*).

Trust identity holds: `Δagency_cash = 0`, and the `deposit_liability −180 000` is exactly offset by the
owner/agency/vendor recognition of the 180 000 settled (which are liabilities/claims the deposit was
always backing).

### Worked example — net cash return (inverse: D = 180 000, C = 50 000)

- Apply `A = 50 000`: `deposit_liability −50 000`, `renter payment −50 000`, + per-line recognition.
- Return net `D − C = 130 000`: `deposit_liability −130 000`, `agency_cash −130 000`.
- Renter AR → 0; renter receives 130 000 cash. `Δagency_cash = −130 000`.

## Implementation plan (invoice-native)

1. **Finish the renter-bearer `vendor_payment` leg (#2's deferral) — needs a new derive shape.**
   Extend `resolveVendorPaymentAccounts` to resolve `needRenter`: route the `renter` leg to the renter
   account (via `renterAccountRepo.GetByRenterID(bearer_id)` — the renter balance tx-writer path
   already exists). **Caveat found during scoping:** the *current* `bearer="renter"` accrual derive
   (`inferExpenseAccrualLegs`, `ledger_projector_derive.go:543`) produces `[renter charge, owner
   credit]` — a *renter-reimburses-owner* shape, **not** the move-out recoup. The recoup needs
   `[renter charge, vendor credit]` at accrual and `[vendor debit, agency_cash credit]` at payment (the
   agency fronts the vendor, recoups from the renter; the owner is not involved). Also note
   `expense_category.go` defaults repairs/utilities to **owner**-bearer, so the move-out charges must be
   created with an explicit `bearer_type = renter`. Decision needed: add a distinct derive branch
   (e.g. `bearer=renter + has_vendor → [renter charge, vendor credit]`) rather than overloading the
   existing renter shape.

2. **Make the final-settlement posting projector-authoritative.** Today `processSettlementAltB`
   (`renter_account_service_alt_b.go`) posts `manual_adjustment` + `renter_refund` transactions that
   fall through `resolveAccountIDs`' default branch → placeholder legs, no balance movement except the
   renter in-memory. Replace with a settlement posting whose legs the projector resolves:
   deposit application (`deposit_liability −A`, `renter payment −A`), per-line recognition, and the net
   cash-return / residual-AR branch.

3. **Charge lines as recognisable items.** The settlement must carry each charge's *kind* (rent arrears
   vs renter-bearer vendor expense) and, for arrears, the owner/commission split — so recognition is
   line-driven, not a flat commission on `A`. Source: the lease's outstanding **rent invoices**
   (arrears) + the **expenses** (`financial.expenses`, `bearer_type = renter`) for utilities/repairs.

4. **Settlement event flow.** `SettlementService.CalculateSettlement` →
   `LeaseSettlementCalculatedEvent` → `settlement_event_handler` → `ProcessSettlement`. The calc must
   enumerate the charge lines by kind (it already reads invoice outstanding via
   `InvoiceOutstandingReader`); add the renter-bearer expense lines.

5. **Schedule-mode vs invoice-mode.** Invoice-mode (go-forward, KCRA) sources arrears from invoices.
   Schedule-mode sources from `rent_payments`. Both feed the same charge-line abstraction.

## Confirmed business model (agency)

- The renter's running balance **already reflects arrears continuously** — every renter statement
  includes arrears if any (invoices charge `renter_accounts.balance` via `InvoiceLedgerPoster.PostCharge`
  at issue; renter-bearer vendor expenses charge it at accrual, Increment 1). So at move-out the renter
  AR **already equals the outstanding balance** — the settlement must **apply the deposit, not re-charge**.
- The **security deposit is touched only at lease termination**, to settle the remaining balance.
- Common (if not the "normal") case: the last ~2 months go unpaid and the renter asks the agency to use
  the ~2-month deposit to settle them. `A = min(D, outstandingAR)` covers this directly.

> **Implication for the current code:** `processSettlementAltB` today *adds* a deductions charge sourced
> from the same outstanding invoices (`runningBalance.Add(deductionsTotal)`) on top of the
> already-charged AR — a **double-charge** in invoice-mode. Increment 2 replaces this with an
> apply-deposit-only posting. (If the current path is reachable for invoice-mode leases in production,
> this is a pre-existing bug to flag separately.)

### Implementation insight — deposit application = payment allocation funded by the deposit

The normal invoice-collection path (`InvoiceLedgerPoster.postPaymentAllocation`) already posts, per
settled allocation: `PostPaymentToRenter` (AR down) + `PostAgencyCashIn` (cash in) +
`postOwnerAgencyLegsForAllocation` (owner payable + agency commission, **rent portion only**) +
`postItemTypeRecognitionForAllocation` (deposit/fee/other). The deposit application is the **same event
funded by the deposit instead of fresh cash** — identical renter + owner/agency + item-recognition legs,
except the **`PostAgencyCashIn` (+cash) leg is replaced by `deposit_liability −A`**. This gives correct
per-line recognition (no commission on the deposit; owner+commission only on the rent portion) for free,
with priority arrears → utilities → repairs decided by the allocation order.

## Generic platform model (AGIRE = default config)

AGIRE is one agency; the platform must serve many. So the engine is **policy-driven with sane
defaults**, and AGIRE's behaviour falls out as the default configuration. The engine:

> **compute the renter's total end-of-lease obligation → apply the deposit by a configurable priority →
> settle the cash per custody → recognise owner + commission per the management agreement → carry any
> residual as renter AR.**

### Headline principle — decouple deposit *custody* from deposit *application*

These are independent and were conflated in the early AGIRE framing:

- **Application** = *what the deposit covers and in what order.* **Uniform in all custody modes:** the
  deposit is **simply deducted from the renter's total amount due** (arrears + restoration + fees), by a
  configurable **priority**. It is **never** gated by custody. (Clarified by the agency: "in the end it
  would just be deducted from the total due by the renter.")
- **Custody** (`rental.leases.deposit_custody` ∈ {`held_by_agency`, `held_by_owner`,
  `previously_satisfied`, `no_deposit_required`}) = *where the cash sits and which ledger moves* — it
  only changes the **cash mechanics**, especially the **return-to-owner / refund** side:
  - **`held_by_agency`** — the agency holds the funds in trust (`deposit_liability`). Applying the
    deposit moves `deposit_liability −A`; any net refund to the renter is `agency_cash −(D−A)`; the
    owner's collected share is remitted from trust cash as usual. This is the only custody that is
    "refundable by the agency at settlement."
  - **`held_by_owner`** — the agency never held the funds, so there is **no `deposit_liability`** to
    move. The same deduction still happens against the renter's total due, but the cash effect is
    **owner-side**: the owner's receivable from the renter is reduced (the owner already holds the
    deposit), and there is nothing for the agency to refund from trust. If money must come **back to the
    owner**, custody determines whether it flows through agency trust cash (`held_by_agency`) or is
    settled directly owner↔renter (`held_by_owner`).
  - **`previously_satisfied` / `no_deposit_required`** — no deposit; settlement is arrears + restoration
    against the renter (residual AR).

So the **ledger legs for "deduct the deposit from the total due" are the same**; only the counter-cash
leg (trust `deposit_liability`/`agency_cash` vs an owner-side reduction) differs by custody.

### Configurable dimensions (defaults = AGIRE)

| Dimension | Default (AGIRE) | Why configurable |
|---|---|---|
| Application priority | arrears → utilities → repairs | statutory order differs by jurisdiction; some apply to damages first |
| Commission on arrears | **yes**, at the management-agreement rate (reuse per-property rate, #1171) | a contract term; some agencies waive it on recovery |
| Restoration bearer / arranger | renter-borne, **agency-arranged** (renter-funded pass-through via the `other` bucket) | others do owner-borne or owner-arranged |
| Residual handling | standing renter AR, actively pursued | dunning/recovery/write-off policy varies |
| Write-off / counter-offer | explicit, authorised, separate event | must be auditable everywhere |

### Charge recognition (confirmed)

- **Unpaid rent (arrears):** owner receives it **net of agency commission** — commission applies to the
  arrears exactly as to normal rent (`owner +net`, `agency(commission) +commission`), recognised on
  collection (the deposit application and/or renter payment).
- **Restoration (utilities + repairs):** the renter is legally bound to restore the property to the
  move-in condition; the charges are **renter-borne**. Default: the agency arranges restoration using the
  **renter's money, not its own** ("not paid by the agency" = not from agency funds) — a **pass-through**
  (renter funds → agency holds in the M2 **`other`** bucket → agency pays the restoration vendor),
  net-neutral to agency P&L, no commission.
- **Counter-offer:** the renter may negotiate the balance due; once approved the agreed figure becomes
  the settled total; any concession is a renter credit / write-off — a separate authorised event, out of
  #3 scope.

### Statutory / trust-compliance concerns (design for, mostly post-#3)

- **Segregated trust** for client money — already have (`deposit_liability` + trust cash); deposits are
  never commingled with agency operating funds. Keep.
- **Return-deadline** — many jurisdictions mandate returning the deposit / itemised deductions within N
  days; the *solde de tout compte* is the itemised statement — attach a due-by.
- **Deposit interest** — some jurisdictions require it; flag as a config dimension (out of #3 scope).

> **Impact on Increment 1:** the renter-bearer derive branch shipped in Increment 1 assumed the agency
> *fronts* a vendor and recoups (`[renter charge, vendor credit]` → `[vendor debit, agency_cash
> debit]`). The confirmed model is different — restoration is a renter-funded **pass-through via the
> `other` bucket**, and arrears go **renter → owner (net of commission)**. The Increment-1 derive branch
> must be revised to match (or reverted); the `balanceDelta` vendor-case fix remains valid regardless.

## Owner-held deposits

Most Côte d'Ivoire agencies pass the deposit on to the owner with the next payment; some keep it in
trust. Who holds a lease's deposit is `rental.leases.deposit_custody`; its default for new leases is
the knob `leasing.deposit_custody_default` (platform: `held_by_agency`; CI country pack:
`held_by_owner`; the agency can override it, and each lease can still say otherwise). The legacy
import applies the same default and accepts an optional `deposit_custody` column.

**Collection.** The deposit portion of a payment is credited to the owner's balance with no
commission (a deposit is not rent) and is paid out on the next statement. Nothing goes into
`deposit_liability`. Advances are not recovered from it, since it may have to be refunded. A deposit
paid before the agency was engaged gets no ledger entry; the lease keeps the amount for move-out.

**Move-out** (D = deposit, A = min(D, amount owed), R = unpaid rent settled, c = its commission):

| Leg | Agency-held | Owner-held |
|---|---|---|
| Renter | −A | −A |
| Deposit given back | `deposit_liability` −A | owner −A |
| Unpaid rent recognised | owner +(R − c), commission +c | owner +(R − c), commission +c |
| Refund (D − A) | `deposit_liability` −refund, cash −refund | owner −paid, cash −paid |

For an owner-held deposit, *paid* = min(refund, owner's funds after the settlement); the remainder is
recorded on the settlement transaction as `refund_owed_by_owner` and is the owner's to pay the renter.
Example: D = 400,000 covering the last two unpaid months at 10% → owner −400,000 + 360,000 = −40,000,
commission +40,000, renter 0, no cash moves. The move-out screen says when the owner holds the deposit
and asks for confirmation before finalizing.

## Resolved decisions (were open questions)

1. **Charge priority (partial deposit `A < C`):** fixed order **rent arrears → utilities → repairs**.
2. **Residual AR (`C > D`):** recorded as a standing **renter AR +(C−D)** and **actively pursued** by
   the agency (dunning → court → occasional small write-off). The write-off is a **separate later
   event** (a renter credit / write-off posting), **out of #3 scope** — #3 only records the residual.
3. **Bearer:** utilities/repairs are **always renter-borne**. No owner-borne-at-move-out branch.
4. **Vendor payment:** by the time a line is on the statement the **agency pays the vendor** (the renter
   didn't, or the repair needs resolving before re-letting) and recoups from the renter. Utilities
   (CIE/SODECI) and repairs (*travaux*) are therefore treated **uniformly as renter-bearer
   `vendor_payment`** the agency fronts. The vendor payment may post **at or after** the statement — it
   is **not** assumed pre-paid — so #3 both *posts* the renter-bearer vendor payment (agency fronts:
   `agency_cash −v`, `renter +v`) and later *recoups* it via the deposit application / residual AR.

## Implementation status

- **Increment 1 — DONE** (renter-bearer vendor expense; finishes #2's deferral). New derive branch
  `bearer=renter + has_vendor → [renter charge, vendor credit]` (accrual) / `[renter payment, vendor
  debit]` (void); `resolveVendorPaymentAccounts` resolves the renter leg via
  `renterAccountRepo.GetByRenterID(bearer_id)`; **latent bug fixed** — `balanceDelta` had no `vendor`
  case (returned 0), so vendor balances never moved via the projector (masked in #2 because owner-bearer
  accrual+payment nets vendor to 0); added the vendor case (credit → up, debit/payment → down). Covered
  by `TestWave6_RenterBearerExpense_AltB` (accrual → payment, asserts renter AR + vendor + real
  account-id resolution). Full financial integration suite + events unit tests green.
- **Increment 1 — DONE and VALID** (rev 0.6 confirmed it is not superseded). Renter-bearer vendor
  expense: `[renter charge, vendor credit]` (accrual) / `[vendor debit, agency_cash]` (payment) — the
  renter owes, the agency pays the vendor as a renter-funded conduit; plus the `balanceDelta` vendor-case
  fix. This is exactly the restoration charge the deposit later settles.
- **Increment 2 — DONE** (deposit application, custody-agnostic). New `deposit_application` category +
  projector-authoritative derive/resolver; `processSettlementAltB` rewritten to read the renter's
  outstanding AR (source of truth; **no re-charge** — the old double-charging `manual_adjustment` +
  `renter_refund` legs are gone), apply `A = min(D, AR)` as `renter payment −A` + agency
  `deposit_liability −A`, recognise owner `+(R−comm)` + agency `commission +comm` on the settled arrears
  `R = min(A, arrears)` (commission from the owner account's management rate, fail-open to no
  recognition if unresolved), then **net refund** (`D > AR`: `deposit_liability −(D−AR)` +
  `agency_cash −(D−AR)`) or **residual AR** (`AR > D`: renter AR left at `AR − A`). Trust identity
  verified in both cases. Covered by `TestDepositApplication_{Residual,NetRefund,NoDoubleCharge}` +
  projector unit tests; full financial integration suite + events/domain unit green. The transaction
  carries `Amount = D` with the applied/arrears/refund split in metadata (the transaction service
  rejects `Amount ≤ 0`, so the `A == 0` full-refund case still posts a valid row).

### (superseded) earlier Increment-2 sketch
- **(superseded)** replace `processSettlementAltB`'s
  re-charging deductions leg with an **apply-deposit-only** posting modelled as a payment allocation
  funded by the deposit: `A = min(D, outstandingAR)` allocated across the outstanding invoices by
  priority (arrears → utilities → repairs), reusing the invoice-collection recognition
  (`PostPaymentToRenter` + `postOwnerAgencyLegsForAllocation` + item recognition) but swapping the
  `PostAgencyCashIn` (+cash) leg for `deposit_liability −A`; then the net-return (`D > AR`:
  `deposit_liability −(D−AR)`, `agency_cash −(D−AR)`) or residual-AR (`AR > D`: leave `AR − D`) branch.
  Must not double-charge (AR already reflects the charges). Tests mirror the ETST statement (residual)
  and the inverse (net cash-out); live KCRA smoke.

## Verification

- Unit: projector `resolveVendorPaymentAccounts` renter-bearer branch; settlement posting leg shapes
  for both directions (net return / residual).
- Integration: a move-out fixture mirroring ETST (arrears + utilities + repairs, deposit < charges)
  asserting deposit fully applied, residual renter AR, zero cash movement, and the trust identity; plus
  the inverse (deposit > charges → net cash out).
- Live smoke: reproduce the ETST *solde de tout compte* on the Dev KCRA DB and confirm the ledger
  balances match the statement's net.
