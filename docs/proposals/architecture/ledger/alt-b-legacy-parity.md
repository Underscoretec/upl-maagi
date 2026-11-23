# Alt-B ↔ Legacy Ledger Parity — Recovery Plan

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-05-19 | 1.0     | Initial inventory after KCRA re-import diff exposed six divergences between the Alt-B (event-driven-ledger) path and the pre-Alt-B legacy path. Authored after a wipe-and-reimport produced 21,621 ledger entries with broken commission (=0), unchanged owner balances, orphan transactions, and a different leg shape than the legacy 28,828-entry baseline. |
| 2026-05-19 | 1.1     | Design decisions on the four open questions locked in by the user: **Gap D = match legacy 4-leg shape**, **Gap E = keep legacy vocabulary** (`charge`/`payment`/`credit`) for now so end-state diff against legacy is clean, **Gap F = follow legacy description format**, **Reconciliation deferred** to a future iteration. Effort estimate revised down to ~4 d (everything is now a concrete fix; no design discussion remains). |
| 2026-05-20 | 1.2     | **All six gaps shipped.** B (account balance updates), A (commission computation), C (orphan transaction elimination), D + E (4-leg shape + legacy entry types), F (per-leg pre-localised descriptions via Transaction.Metadata). Awaiting KCRA clear+reimport for parity validation. |
| 2026-05-20 | 1.3     | KCRA validation surfaced three new items: (a) deadlock on concurrent owner/agency balance updates (fixed — `sort` keys before UPDATE), (b) `ledger.sum.amount` 2.6× legacy due to sign convention (fixed — renter payment leg now stored with `Amount.Negate()` matching legacy), (c) NATS publish failures on `account.agency.opened` / `account.agency.status_changed` / `account.owner.reopened` (fixed — added to `financial-events` stream + event_types registry). Disbursement test surfaced an owner-balance doubling (fixed — gated `OwnerAccountService.PostCredit` call in disbursement processor on Alt-B flag, mirroring Gap C). **New §8 added** for two UI-side polish items (category translation, agency entry source visibility) and §9 for the remaining lost-update concern. |

---

## 1. Context — how we got here

The Transactions↔Ledger redesign (Alt-B) shipped in May 2026 as a programme of 20+ writer migrations. Every individual writer migration shipped with unit tests + integration tests that **verified the new code path runs and produces *some* ledger entries**. None of them compared the **end-state ledger of the new path against the end-state ledger of the legacy path on the same input**.

KCRA's re-import (14,005 rent_payment rows, fully event-driven) produced a ledger that diverges from the legacy result in six material ways. This document inventories the gaps, attributes a root cause to each, and proposes a fix plan so the platform can confidently flip the Alt-B flags ON in production without regressing customer-visible balances.

### Diff that motivated this proposal

```
                                      Legacy        Alt-B (current)
ledger.count.total                    28,828        21,621
ledger.count.by_account_type::renter  14,414         7,207   (-7,207, half)
ledger.count.by_account_type::owner    7,207         7,207
ledger.count.by_account_type::agency   7,207         7,207
ledger.count.by_entry_type::charge     7,207             0   (renamed)
ledger.count.by_entry_type::payment    7,207             0   (renamed)
ledger.count.by_entry_type::credit    14,414        14,414
ledger.count.by_entry_type::debit          0         7,207
owner_accounts.sum.balance         2,077,921,540          0   (not updated!)
ledger.sum.amount (|values|)       2,675,081,919  4,374,571,646
tx.count.total                             0        14,414   (half are orphans)
tx.count.by_category::manual_adjustment    0         7,207   (orphans)
tx.count.by_category::rent_collection      0         7,207
```

---

## 2. Gap Inventory

Each gap is independent — they can be fixed in any order, though some compound.

### Gap A — Agency commission is always 0 XOF

**Symptom.** Every agency ledger entry has `amount: {"amount": 0, "currency": "XOF"}`. Legacy entries had non-zero commission per the resolved commission rate.

**Root cause (hypothesis, needs confirmation).** The import call site **does** pass `CommissionRate: doubleEntryReq.CommissionRate` into `CreateTransactionRequest` (`internal/modules/import/application/services/ledger_posting_service.go:440`). One of:

1. `doubleEntryReq.CommissionRate` is 0 because `resolveCommissionRate` (the 5-step chain at `ledger_posting_service.go:191`) returns 0 — meaning none of the fallback steps (`payment` / `ownerAccount` / `engagement` / `commissionLookup` / `default`) yielded a non-zero rate.
2. `TransactionService.CreateTransaction` drops the `CommissionRate` from the request when persisting `Transaction.CommissionRate` (need to grep — likely fine).
3. `LedgerProjector.deriveRentCollection` reads `transaction.CommissionRate` and computes the commission leg incorrectly (e.g. integer division zeroing out at low rates).

**Investigation plan.** Pick one of the 7,207 KCRA payments, log every commission-resolution step for it, and trace the value end-to-end.

**Estimated fix.** 0.5 d once the broken step is identified. Likely a one-line fix in the projector or the resolver.

**Acceptance.** `SELECT SUM((amount->>'amount')::numeric) FROM financial.ledger_entries WHERE account_type='agency' AND tenant_id='<kcra>'` returns a value within ±0.1% of the legacy baseline (`97,937,030 XOF` ish — pulled from a legacy snapshot, TBD).

---

### Gap B — Account balances (owner / renter / agency) are never updated

**Symptom.** `owner_accounts.sum.balance_by_currency::XOF` = `0` in the after-snapshot. Legacy was `2,077,921,540`. Every UI surface that displays an owner's balance (statements, dashboards, payouts) shows zero.

**Root cause (confirmed).** The legacy `LedgerService.PostXxx` methods all call `account.UpdateBalance(...)` as a side-effect of writing the ledger entry (8 occurrences in `ledger_service.go`). The new `LedgerProjector` writes `ledger_entries` rows but never touches `owner_accounts.balance`, `renter_accounts.balance`, or `agency_accounts.balance`. The accounts are now de-facto ledger-derived projections — but nothing computes the derivation.

**Two design options.**

**Option B1 — Projector also updates the account balance.** In `deriveRentCollection`, `deriveOwnerPayout`, etc., look up the affected account(s) and call `UpdateBalance` with the new running total. Simple, mirrors legacy. Downside: tighter coupling between the projector and the account aggregates.

**Option B2 — Account balance becomes a read-time computation.** Drop the `balance` column entirely; compute on read from `SUM(ledger_entries.amount)` per account. Architecturally purer. Downside: read-time cost, plus every existing query that reads `account.balance` directly needs updating.

**Recommendation: B1.** Matches legacy semantics, no read-path changes, scope contained to projector code. B2 is a longer-term refactor.

**Estimated fix.** ~1 d. Touch each `derive*` method in the projector to also update the affected account balance(s) inside the same DB transaction.

**Acceptance.** `owner_accounts.sum.balance_by_currency::XOF` within ±0.01% of the legacy baseline after a full clear-and-reimport.

---

### Gap C — 7,207 orphan `manual_adjustment` transactions

**Symptom.** For 7,207 KCRA rent_payments, the system created **two** transactions each:
- One `rent_collection` (source_type=import_job) — produces 3 ledger legs via the projector ✓
- One `manual_adjustment` (source_type=rent_payment) — produces **0 ledger legs** ✗

The manual_adjustment rows are pure waste: storage, audit-trail noise, and they inflate `tx.count.total` to 2× the real transaction count.

**Root cause (confirmed).** The import calls `LedgerService.PostChargeToRenter` with `Category: "rent"`. When the Alt-B flag `EventDrivenLedgerForPostChargeToRenter` is on, `postChargeToRenterAltB` calls `categoryFromString("rent", logger)`. `"rent"` is **not** a valid `FinancialMovementCategory`, so the helper logs a warning (nobody reads dev warnings during bulk imports) and defaults to `CategoryManualAdjustment` (`ledger_service.go:121`). The resulting transaction goes through the projector's `deriveManualAdjustment`, which requires `DebitAccount`/`CreditAccount` hints (`Transaction.DebitAccount`, `Transaction.CreditAccount`) to be stamped — they aren't — so zero ledger entries are derived. The transaction row sits as an orphan.

**Three fix options.**

**Option C1 — Pass a valid category from the import.** Change `Category: "rent"` → `Category: string(financialDomain.CategoryRentCollection)` at `ledger_posting_service.go:397`. The transaction would then have the same category as the payment leg.

**Option C2 — Skip the charge call entirely in Alt-B mode.** When `useAltBForRentCollectionImport` is true, don't call `PostChargeToRenter` at all; let the projector's `deriveRentCollection` produce the renter side of the entry (which it already does — see Gap D).

**Option C3 — Extend the enum with `CategoryRentCharge` and route properly.** Adds a new category; the projector gets a `deriveRentCharge` method that produces a single renter-debit entry.

**Recommendation: C2** if the design intent is "rent_collection's 3-leg shape replaces the legacy charge+payment 4-leg shape" (see Gap D). C1 if we want to keep both calls but produce useful output from each. C3 is purest but adds maintenance surface.

**Estimated fix.** 0.5 d. Removal of one if-block at the call site + integration test that asserts only one transaction per payment.

**Acceptance.** `tx.count.total = tx.count.by_category::rent_collection` (the manual_adjustment count drops to 0). No ghost rows in `financial.transactions`.

---

### Gap D — Leg structure: 3 vs 4 legs per payment

**Symptom.** Legacy posted 4 ledger entries per payment: renter `charge` (debit, full amount), renter `payment` (credit, full amount, net effect = 0 on renter balance for fully-paid month), owner `credit` (net), agency `credit` (commission). Alt-B posts 3: renter `debit` (full amount), owner `credit` (net), agency `credit` (commission).

**Decision (v1.1).** **Match legacy: 4 legs per payment.** Audit trail and per-period arrears reporting depend on the discrete charge entry being visible.

**Fix.** Extend the projector's `deriveRentCollection` (`internal/modules/financial/infrastructure/events/ledger_projector.go`) to produce both a renter charge leg AND a renter payment leg, in addition to the owner and agency legs. Each leg gets its own `leg_index` (0 = renter charge, 1 = renter payment, 2 = owner credit, 3 = agency commission — final ordering TBD when implementing).

**Estimated fix.** ~1 d. Projector method extension + 1 integration test that asserts 4 legs per `rent_collection` transaction, indexed by `leg_index`.

**Acceptance.** `ledger.count.by_account_type::renter = 2 × payment_count` (was halved). `ledger.count.total` ≈ legacy baseline (28,828 ish for KCRA, within ±0.01%).

---

### Gap E — `entry_type` rename: `charge`/`payment` → `debit`/`credit`

**Symptom.** Legacy ledger had `entry_type IN ('charge', 'payment', 'credit')`. Alt-B uses `entry_type IN ('debit', 'credit')`. Any query filtering by `entry_type = 'charge'` returns zero rows after migration.

**Root cause.** The new `LedgerProjector.derive*` methods build entries using standard accounting `debit`/`credit` semantics. The legacy `LedgerService.PostXxx` methods used domain-specific labels (`charge` = rent obligation, `payment` = rent receipt).

**Decision (v1.1).** **Keep the legacy vocabulary for now.** The projector emits `charge`/`payment`/`credit` so the post-fix snapshot is byte-comparable to the legacy baseline. Revisit the rename to `debit`/`credit` as a follow-up once everything is stable and we have a confidence baseline that no consumer is broken.

**Fix.** In `deriveRentCollection` (and any other derive method that produces a renter entry), set `EntryType` to:
- `"charge"` for the renter charge leg (new in Gap D)
- `"payment"` for the renter payment leg
- `"credit"` for owner and agency credits

This is a string substitution in the projector. No DB migration needed (the column already accepts arbitrary strings).

**Estimated fix.** 0.2 d. Co-implemented with Gap D since both touch the same `derive*` methods.

---

### Gap F — Description / "comment" format

**Symptom (per user).** "There is also no comment in the ledger as we used to have b4 switching this new approach."

**Decision (v1.1).** **Follow the legacy format.** No structured payload, no new column — just match what `LedgerService.PostXxx` legacy methods write to the `description` field.

**Fix steps.**
1. Capture a sample of legacy ledger entries (run KCRA with all Alt-B flags OFF and dump `description` for representative rows) — use it as the format spec.
2. Update each `LedgerProjector.derive*` method to construct `description` in the legacy format. Today the projector hardcodes English prefixes (`"Rent charge — "`, `"Rent received (net of commission) — "`, etc.) and concatenates the import's already-localised template. The legacy methods build the whole string via `i18n.T(...)` from a single key per entry type — port the same approach.
3. Drop the job UUID from the renter-facing text (internal leakage). The job ID lives in `transaction.source_id`; UI surfaces can reference it from there.

**Estimated fix.** 0.5 d. Step 1 is a small SELECT; steps 2-3 are string edits in the projector with new i18n keys.

**Acceptance.** A randomly-picked KCRA ledger entry's `description` is byte-identical to what the legacy path would have written for the same input — verified by running a single payment through both paths with the same i18n locale.

---

## 3. Recommended Fix Sequence

Order optimized for fastest restoration of legacy-equivalent UX:

| # | Gap | Priority | Effort | Why this order |
|:-:|---|:-:|:-:|---|
| 1 | **B — Account balance updates** | Critical | 1 d | UI-visible immediately; affects every owner statement / dashboard / payout |
| 2 | **A — Agency commission = 0** | Critical | 0.5 d | Revenue-affecting; agency is currently being shorted on every imported payment |
| 3 | **C — Orphan manual_adjustment transactions** | High | 0.5 d | Pure waste; co-implementable with the Gap D projector edits since both touch nearby code |
| 4 | **D + E — 4-leg shape + legacy entry_type names** | High | 1 d (combined) | Both edit the same `derive*` methods; ship together |
| 5 | **F — Legacy description format** | High | 0.5 d | Same projector files; ship in the same PR as D+E for one restart cycle |

**Total estimated effort: ~3.5 days.** Down from the v1.0 range of 3.8-4.5 d because the design questions are now answered and the open-ended audit on Gap E collapsed into a concrete string substitution.

### Sequencing rationale

- Gaps **B** and **A** are the only two that produce visibly-wrong numbers to agencies/owners. Fix first.
- Gap **C** is silent waste; co-implement with D since the wrong category comes from a call site adjacent to the projector edits.
- Gaps **D + E + F** all live in the projector's `derive*` methods. Bundle into one PR to minimize churn.
- After all five land, run the parity check (§4) before flipping any flag in production.

---

## 4. Validation Strategy — "Golden Record" comparison

The current snapshot script (`scripts/ops/kcra-import-snapshot.sh`) catches the gap dimensions but not row-level shape. Once the fixes are in, we need a stronger check before flipping flags in production:

1. **Capture a legacy baseline** for a representative tenant (KCRA): export all `financial.ledger_entries` to a stable file. Run with all Alt-B flags OFF.
2. **Clear + re-import + capture new state** with all Alt-B flags ON.
3. **Diff at the entry level** — for each (account_id, entry_type, amount, currency), assert presence in both. Tolerance: 0 missing, 0 extra entries; per-account balance match within 0.01%.

Add this as a `scripts/ops/kcra-parity-check.sh` that the operator runs before flipping any flag in prod.

---

## 5. Open Design Questions — RESOLVED (v1.1)

All four questions answered by the user on 2026-05-19. Captured here for context; no decisions remain open.

1. ~~**Gap D — 3 legs vs 4.**~~ → **Match legacy 4-leg shape.** Decision is in §2 Gap D.

2. ~~**Gap E — entry_type vocabulary.**~~ → **Keep the legacy vocabulary** (`charge`/`payment`/`credit`) for now so the post-fix snapshot is byte-comparable to the legacy baseline. Decision is in §2 Gap E. Revisit standardisation as a future follow-up once everything is stable.

3. ~~**Gap F — description format.**~~ → **Follow the legacy format** (free-text, localised, no structured payload). Decision is in §2 Gap F.

4. ~~**Reconciliation strategy.**~~ → **Deferred to a future iteration.** Once Gap B is in, the projector becomes the sole writer of account balances; we accept the operational risk of "what if the projector breaks again" for now. If we later add Phase 2 of the schema check (Reflection-based validator) or a per-tick balance audit, this concern is addressed then.

---

## 6. What this proposal does NOT cover

- Other Alt-B writer migrations (owner payout, disbursement, vendor payment, etc.) — they may have similar gaps but haven't been validated against legacy yet. **Recommend the same diff exercise for each.**
- Multi-currency tests — KCRA is single-currency (XOF, exponent 0). Tenants with mixed-currency leases may surface additional bugs.
- Performance — projector inline-update of account balances (Gap B fix) adds 2-3 row updates per transaction. Bulk imports may slow down.

---

## 7. Cross-References

- `docs/architecture/transactions-ledger-event-driven-architecture.md` — the original Alt-B design
- `docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md` — original proposal
- `docs/proposals/architecture/ledger/event-driven-ledger-followups.md` — sibling proposal (orphan drain, schema check, etc.)
- `docs/architecture/account-ledger-swad.md` — the ledger domain doc that should be updated with Gap D's decision
- `internal/modules/financial/infrastructure/events/ledger_projector.go` — where Gap A, B, D fixes will land
- `internal/modules/import/application/services/ledger_posting_service.go:397` — where Gap C fix lands
- `internal/modules/financial/domain/movement_category.go` — extend if going with Gap C option C3
- `scripts/ops/kcra-import-snapshot.sh` — current diff tool; will be extended to a parity checker per §4

---

## 8. Post-Launch UX Follow-ups (filed 2026-05-20)

Two ledger UX items surfaced during the KCRA disbursement validation. They are **independent of data correctness** — the financial integrity work is complete — but degrade operator/agency experience when reviewing entries in the UI. Both belong to the frontend.

### 8.1 — Translate `FinancialMovementCategory` values in the ledger view

**Symptom.** The Account Ledger detail page (`localhost:5173/financial/accounts/owner/<id>` and the Compte agence tab) shows raw enum values in the `CATÉGORIE` column: `rent_collection`, `owner_period_payout`, `manual_adjustment`, etc. For a French-locale tenant, the rest of the UI is properly localised but the category label is English snake_case.

**Where it lives.** The category strings come from the backend's `FinancialMovementCategory` enum (`internal/modules/financial/domain/movement_category.go`). Each ledger entry carries the raw category string in its `category` column; the frontend renders it as-is in the table cell.

**Fix.**
1. Add a `financial.category.*` namespace to both `src/locales/enhanced/en/financial.json` and `src/locales/enhanced/fr/financial.json` with one key per category value:
   ```json
   {
     "category": {
       "rent_collection": "Collecte de loyer",
       "owner_period_payout": "Versement au propriétaire",
       "owner_advance_disbursement": "Avance au propriétaire",
       "owner_advance_recoupment": "Récupération d'avance",
       "agency_commission_earned": "Commission encaissée",
       "vendor_payment": "Paiement fournisseur",
       "sales_commission": "Commission de vente",
       "renter_refund": "Remboursement au locataire",
       "manual_adjustment": "Ajustement manuel",
       "unknown": "Catégorie inconnue"
     }
   }
   ```
   English mirror with US-English labels.
2. Wire the table cell: `{{ t('financial.category.' + entry.category, entry.category) }}` — the third arg falls back to the raw value if a translation is missing (defensive against future enum additions).
3. Add the same translation map to any other view that surfaces the category string (transaction list, reports, etc.) — `grep -rn 'rent_collection\|owner_period_payout' frontend/maagi-ui/src/` to find them all.

**Effort.** ~0.5 d (10-line JSON × 2 locales + ~3-5 component edits + 1 Vitest test asserting the key resolves).

**Files in scope.**
- `frontend/maagi-ui/src/locales/enhanced/en/financial.json` (new keys)
- `frontend/maagi-ui/src/locales/enhanced/fr/financial.json` (new keys)
- Probably `frontend/maagi-ui/src/features/financial/components/AccountDetail.vue` (or similar — the ledger detail table)
- Per `memory/feedback_proposal_revision_history`-adjacent guidance: every key added to `en/` must also exist in `fr/`. Run `diff <(jq -S 'paths' en/financial.json) <(jq -S 'paths' fr/financial.json)` to verify parity.

### 8.2 — Surface entry source on agency ledger rows

**Symptom.** The Compte agence (agency account) view shows every commission row with the same generic description:

```
20 mai 2026  Commission sur paiement de loyer (5.0%)  rent_collection  +12 500 F CFA
```

The agency operator can see the commission was earned but cannot tell **which renter payment** generated it — no link to the source `rent_payment` row or the parent `transaction`. For ~7,000 commission entries per import, this is unusable for any "where did this come from?" investigation.

**What's available on the entry.** Each `ledger_entries` row has:
- `transaction_id` (UUID) — the parent transaction
- `source_type` (e.g. `"rent_payment"`) and `source_id` (UUID of the originating rent_payment row)
- `property_id` (when the entry was about a specific property)

All three are populated by the projector today (see `deriveRentCollection` setting `SourceType: "rent_payment"`, `SourceID: &payment.ID`). The frontend just doesn't render them.

**Fix.**
1. Extend the agency ledger row in the table to include:
   - A "Source" column showing `{source_type}` (or its translation per 8.1's pattern).
   - The row becomes clickable / shows a chevron — click opens a detail drawer with: source payment ID, renter name (resolved by joining on rent_payments → renter_account), property address, payment date, full transaction breakdown (charge, payment, commission per leg).
2. **Or simpler** — add an expandable "i" icon on each row that pops a tooltip / modal with the linked context. Less invasive UI, same value.
3. Backend hook (if not already there): an endpoint like `GET /api/v1/financial/ledger-entries/{id}/context` that returns the resolved source detail (renter, property, transaction sibling legs). Keeps the frontend simple.

**Effort.** ~1 d (frontend modal/drawer component + backend resolver endpoint + Vitest + Playwright smoke).

**Why not just do it now.** It needs a UX decision (column vs. drawer vs. tooltip) and probably a small Figma/Excalidraw sketch first. Better filed than rushed.

**Files in scope (likely).**
- `frontend/maagi-ui/src/features/financial/components/AccountDetail.vue` (or whichever component renders the agency table)
- New `frontend/maagi-ui/src/features/financial/components/LedgerEntryContextModal.vue`
- `internal/modules/financial/presentation/handlers/account_handler.go` (extend with the context endpoint)
- API spec entry in `docs/api/paths/financial.yaml`

---

## 9. Known Remaining Concerns (filed 2026-05-20)

### 9.1 — Concurrent lost-update on account balances (~2% deficit) — ✅ Shipped 2026-05-20

**Symptom.** After clear+reimport, `owner_accounts.sum.balance` lands at ~98% of the legacy baseline (~2,032M vs 2,078M — a ~46M XOF deficit). All ledger entries are exact (count + sum match legacy); only the derived `owner_accounts.balance` column drifts.

**Cause.** Gap B's `computeAndApplyBalances` was reading each affected account with a plain `GetByID` (no row lock), then `persistAccountBalances` wrote the new balance. Two concurrent projector workers processing transactions for the same owner raced:

```
Tx1 reads balance = 100k
Tx2 reads balance = 100k  (Tx1 not committed yet)
Tx1 writes 100k + delta1
Tx2 writes 100k + delta2  ← stomps Tx1's update
Final = 100k + delta2 (lost delta1)
```

Distinct from the deadlock fix (which was about inconsistent lock order); this is a lost-update problem that needs explicit row locking.

**Fix (inline GORM approach, ~20 min).** Replaced `fetchAccountBalance` body to query gorm directly with `Clauses(clause.Locking{Strength: "UPDATE"})` instead of going through the typed account repos. The second concurrent worker now blocks until the first commits, reads the post-commit value, and applies its delta cleanly. The lock releases automatically on the enclosing DB transaction's commit/rollback.

Long-term cleanup: add `GetByIDForUpdate` methods to each account repo so the projector goes through the abstraction; not blocking, tracked separately.

**Acceptance criteria** (to verify on next reimport): `owner_accounts.sum.balance` matches legacy within ±0.01%.

### 9.2 — `agency_accounts.sum.balance` not in snapshot script

The `kcra-import-snapshot.sh` captures `agency_accounts.count.total` but not the balance sum. After disbursements ship (which affect agency balance via the cash-outflow leg), we'll want to track this too. Single-line addition to the script — see §4 follow-up.
