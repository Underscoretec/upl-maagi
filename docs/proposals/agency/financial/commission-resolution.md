# Commission Resolution — Proposal

> Status: **draft for alignment.** Scope: how agency commission is defined, resolved, applied, and reported —
> unified across the live payment path, the legacy import, and owner statements, with first-class support for
> **percentage and fixed** and for **per-unit / per-lease** overrides.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-11-12 | Initial holistic model (single resolver, precedence hierarchy, fixed/%) |
| 0.2 | 2026-11-12 | Per-**kind** resolution (management vs placement); dedicated **commission-rule** structure (not on the lease); hierarchy lease→unit→property→engagement→tenant; owner-level folded; §11 decisions resolved |
| 0.3 | 2026-11-12 | Drop placement fee (agency handles it within agency fees); table `commission_rules` (plural); property scope reserved but collapsed to engagement for v1; structure accommodates future tiered |
| 0.4 | 2026-11-12 | **Phase 1 shipped** (table + resolver + tests, migration applied). Added §14 Definition of Done: authoritative computation-site inventory (~20 sites, audited), the 5 completeness gates, scope decisions (sales out, `owner/commission_service.go` dead), and the fallback-reader strangler sequencing |
| 0.5 | 2026-11-17 | Import writes a **lease** rule per row (engagement rule only when all its rows agree); re-import clears non-tenant rules; rate changes are **dated** (a new rule closes the earlier one); same-scope tie-break = later start; agency staff author lease/unit/property/engagement rules, the agency default stays admin-only |

---

## 1. Reframing: the ledger records, it is not the source

The ledger transaction (`financial.transactions.commission_*`) is where a commission is **applied and
recorded** — an immutable fact of what was charged. It is not the source. The source is a **resolution** that
answers, for a given lease (⊂ unit ⊂ property ⊂ engagement ⊂ tenant), a given **commission kind**, and a given
date: *what rule applies — percentage or fixed?*

Today that logic is duplicated and inconsistent (import 5-step chain; live payment path reads
`OwnerAccount.CommissionRate`; the statement re-computes), so the numbers can disagree. The fix is **one
resolver, called by every consumer.**

## 2. Commission is resolved per **kind** (future-proofing)

The structure resolves a commission **per kind**, even though only one kind is live now:

| Kind | Status | Lifecycle | Basis (typical) |
|---|---|---|---|
| `management` | **live** | recurring, each period on collected rent | % of rent, or fixed per period |
| `renewal` | future | one-time, on renewal | % / fixed |

**Out of scope — placement/finding-renter fee.** The agency manages the renter-placement fee internally, within
the **agency fees** it already collects on the first invoice (`agency_fee` / `application_fee`); it is **not** a
commission kind here. (That keeps the commission model about the ongoing owner↔agency management commission.)

Keeping `kind` in the structure now — with `management` the only live value — is the cheap future-proofing for
`renewal` (and avoids a schema change later). **Resolution is always per kind.**

## 3. The dedicated structure — `commission_rules` (NOT on the lease)

Rather than scattering commission fields across owner / engagement / unit / lease, keep commission rules in one
dedicated structure. A rule binds a **scope** to a **kind** and the computation, with an effective window:

```
commission_rules
  id, tenant_id
  scope        enum: tenant | engagement | property | unit | lease   -- property reserved (see §5)
  scope_id     uuid (null for tenant)
  kind         enum: management | renewal          -- resolved independently; management is live
  calc_type    enum: percentage | fixed | tiered   -- tiered reserved for the future (see §13)
  rate_bp      int     -- basis points, when percentage (1000 = 10%)
  amount_json  money   -- when fixed
  tiers_json   jsonb   -- when tiered (future): [{ up_to, rate_bp | amount }]; unused for now
  basis        enum: monthly_rent | annual_rent | per_period | flat
  trigger      enum: per_period | on_renewal       -- recurring vs one-time
  effective_from, effective_to   -- nullable; grandfathering, time-boxed overrides, and legacy snapshots
  notes, audit
```

Why a dedicated structure rather than columns on the lease/unit:

- **Multiple kinds / effective windows** per scope — a lease can carry a `management` override with an effective
  window (grandfathering "existing renter keeps 6%"; a time-boxed "5% for this lease, back to 8% after") and a
  legacy snapshot is just another windowed row (§9). Columns-on-entity can't express this.
- **Uniform resolution** — the resolver queries one table by scope + kind + date; adding a scope, kind, or
  `tiered` support doesn't touch the lease/unit schema.
- The **lease/unit stay clean** — a rule *references* them; it isn't a property of them.
- **`tiered` is reserved, not built** — `calc_type` admits it and `tiers_json` holds the brackets, but no live
  code reads it yet (there is no existing tiered implementation to reuse — §13).

## 4. `CommissionResolver` — one seam, every consumer

```
Resolve(ctx, tenant, lease, unit, property, engagement, kind, asOf) -> CommissionRule (or none)
```

Every consumer calls it — the payment-time ledger poster, the import poster, and the statement aggregator — so
the result is computed once and never diverges. The resolver returns the single most-specific in-effect rule
for the kind.

## 5. Precedence (per kind, most specific wins)

1. **Lease** override — this contract + renter (grandfathering, a one-off deal).
2. **Unit** override — persists across successive leases of that unit (a building's per-apartment rate).
3. **Property** override — all units of a property. *(Collapsed into Engagement today — see §6 — so in the
   first cut: lease → unit → engagement → tenant; the property level is reserved for when it's needed.)*
4. **Engagement** default — the negotiated owner↔agency mandate.
5. **Tenant (agency) default** — the fallback policy (e.g. CI 10%).
6. Unresolved → 0 with a loud signal (keep today's `FellBackToZeroCommission` counter).

A level wins only if it has a rule **for that kind** whose effective window covers `asOf`; otherwise fall
through.

### Scenario mapping (your building example)

| Scenario | Scope · kind |
|---|---|
| 8% commission for the whole building | Engagement · management |
| 5% for Apartment A regardless of renter | **Unit** · management |
| 5% for one lease, back to 8% when the renter leaves | **Lease** · management (effective for that lease) |
| 50% of the first month's rent for finding a renter | *Out of scope — handled in agency fees, not commission* |
| Existing renter grandfathered at 6% | **Lease** · management (effective window) |
| 7% for all the owner's properties under one engagement | Engagement · management |

Every row lands cleanly — which is the test that the scope + kind model is right.

## 6. On "owner default" (your question)

You're right to find owner-level commission odd. `owner.DefaultCommissionType/Value` **predates the Engagement**
and is a per-owner fallback used when there is no engagement (the owner-account comment literally says "no active
engagement at the legacy-import snapshot date"). For an owner with multiple properties it is too coarse — each
property's engagement (and now unit/lease) should decide.

**Proposal: drop the owner level from the live hierarchy.** The owner↔agency agreement is exactly the
**Engagement**; the final fallback is the **tenant/agency default**. `owner.DefaultCommission*` becomes a
**migration source** only — backfilled into an `engagement`-scope (or `tenant`-scope, if uniform) `management`
rule — and is then read-only/deprecated. No live path keeps reading it.

## 7. Fixed-vs-percentage semantics — **prorate-capped** (decided)

- **Percentage**: `commission = commissionable_recovered × rate / 100` (commissionable excludes deposits/fees —
  the existing "2c" rule).
- **Fixed (per period)**: the flat amount is the *period's* commission, recognised **in proportion to the
  recovered share of that period's rent, capped at the fixed amount** — i.e. `min(fixed, fixed × recovered/rentDue)`
  ≡ prorate-and-cap. Partial recovery accrues a proportional slice; full recovery reaches the fixed amount; it
  never exceeds it.

## 8. The ledger records; the statement **sums posted** (decided)

- At posting, the transaction stores the **resolved** `commission_type` + `rate`/`amount` + the computed money —
  the immutable record.
- The owner statement **sums the posted ledger commission** for the period rather than re-deriving it (strongest
  consistency; also fixes historical drift). Where a period has no posted ledger (pure schedule-mode projection),
  it calls the **same** resolver, so it still cannot diverge.

## 9. Legacy import

- `financial.historical_commission_rates` (owner + period + optional property) is exactly the "entity-level
  override" — the effective rate each legacy statement implied. In the unified model it is an
  **effective-windowed `commission_rules`** at property/engagement scope, `kind=management`, so the one resolver
  reproduces legacy statements for their periods with no special-case step.
- **Support both** percentage and fixed in historical (decided): add `calc_type` + `amount` so a legacy fixed
  commission is preserved, not coerced to a rate (today a fixed owner silently posts 0%).
- Go-forward: legacy owner defaults migrate to engagement-scope rules (§6).

## 10. One source, no cache (decided)

Drop the `OwnerAccount` commission denormalisation. Commission is **resolved live** from `commission_rules` at
posting/statement time — one source of truth, no sync drift. (`OwnerAccount.commission_*` becomes vestigial /
removed.)

## 11. Decisions (resolved)

- Fixed-per-period allocation → **prorate-capped** (§7).
- Statement → **sum posted ledger commission** (§8).
- Override levels → **lease + unit both**, precedence **lease → unit → property(≈engagement today) → engagement →
  tenant** (§5).
- Approved per-lease commission → a **lease-scope rule** (not a lease column) (§3, §5).
- Legacy historical → **support % and fixed** (§9).
- Denormalisation → **one source, resolve live** (§10).
- Owner-level commission → **folded into engagement + tenant**, deprecated (§6).
- Placement fee → **out of scope** (agency handles it within agency fees) (§2, §13).
- Property scope → **reserved, collapsed to engagement for v1** (§13).
- Tiered → **reserved in the structure, not built** (§13).

## 12. Phasing (once this is agreed)

1. `commission_rules` table + `CommissionResolver` (per-kind, effective-windowed precedence); unit-test precedence
   + prorate-capped fixed.
2. Point the **import** and **statement** paths at the resolver (behaviour-preserving for %); statement switches
   to summing posted ledger commission.
3. Fixed support in the live payment-time posting (management, prorate-capped).
4. Migrate: owner defaults → engagement rules; `historical_commission_rates` → effective-windowed rules (+ type).
5. Surface **unit** and **lease** overrides in the UI (lease override ties into the create-lease commission field;
   it writes a lease-scope rule). **SHIPPED** — the authoring API (`CommissionRuleService` +
   `/api/v1/commission-rules` CRUD + `/effective` preview; agency staff with lease or commission rights, the agency default admin-only) **and** the FE editor
   (`CommissionRulesEditor.vue` under Settings → Configuration → Billing → Commissions, en/fr). The create-lease
   commission field (a lease-scope rule from the wizard) remains a follow-up tie-in.
6. Retire `OwnerAccount` commission denormalisation.

### Authoring API (Phase 5 backend — shipped)

Agency staff manage the commission of leases, units, properties and engagements through `financial.commission_rules` (reading needs `leases:read` or `commissions:read`, writing `leases:write` or `commissions:write`); only the agency administrator sets the agency default (scope `tenant`). Tenant-scoped. Setting a rule for a target that already has one starting earlier closes that one just before the new start, so rate changes keep the past:

- `POST /api/v1/commission-rules` — create an override (scope `unit`|`lease`|`property`|`engagement`|`tenant`,
  `calc_type` `percentage` (`rate_percent`) or `fixed` (`amount`), optional effective window + notes). Validated
  against the domain rules (stable error codes the FE localizes) and the DB CHECK constraints.
- `GET /api/v1/commission-rules` — list (filters: `scope`, `scope_id`, `kind`, `include_expired`).
- `GET /api/v1/commission-rules/effective?lease_id=…&unit_id=…` — preview the single rule the posting path would
  resolve for a chain (`data:null` → falls back to the engagement/owner-account rate).
- `GET` / `PATCH` / `DELETE /api/v1/commission-rules/:id` — get, update mutable fields (scope/kind immutable;
  expire via `effective_to`), delete.

Covered by: `CommissionRuleService` unit tests (validation, update/expire/delete) + a repo CRUD integration test and
the G3 resolution e2e.

## 13. Resolved follow-ups (were open questions)

- **Placement / finding-renter fee** → **out of scope.** The agency handles it internally within the agency fees
  it already collects on the first invoice; it is not a commission kind (§2).
- **Property vs engagement scope** → **collapsed for v1.** Most engagements are populated and no property-level
  override is expected, so the resolver treats property ≈ engagement now. `property` stays in the `scope` enum as
  a reserved level so it can be split out later without a schema change, when a real case needs a property rule
  distinct from its engagement.
- **Tiered commission** → **reserved, not built.** There is no existing tiered implementation to reuse, so the
  structure future-proofs it (`calc_type = tiered` + `tiers_json` brackets) but no live code reads it yet. When a
  tiered requirement lands, it's an additive change (resolver branch), not a migration.

## 14. Definition of Done (the completeness contract)

Phase 1 (§12.1) is **shipped**: `financial.commission_rules` + `CommissionResolver` + tests, migration applied.
But the resolver is **not wired into any live path** — a code audit (2026-11-12) found the raw `amount × rate/100`
formula duplicated across **~20 sites in 4 modules**, none of which call the resolver yet. "Complete, no more
issues" is reached only when **every in-scope site resolves through the one seam, the stored data matches, and no
path can diverge.** That is these five gates:

- **G1 — Single source (no divergence).** Every in-scope site (below) calls `CommissionResolver`; the inline
  `× rate/100` math is **deleted**, not left alongside. *Proof:* a repo grep for `* .*Rate */ 100` /
  `CommissionRate` arithmetic returns only the resolver + its repo.
- **G2 — Both calc types at posting time.** Fixed works where commission is *stamped* (not only in `Compute`).
  *Proof:* an integration test posts a payment on a lease with a **fixed** rule; the prorate-capped figure lands in
  `financial.transactions.commission_*` and the owner statement — same number both places.
- **G3 — Override scenarios closed.** Per-unit rule beats property/engagement for that unit's lease; lease rule
  beats all; the import's entity-level override becomes a `commission_rules` row (not a dropped field). *Proof:* the
  all-branches e2e — one case per precedence level + fixed + effective-window expiry.
- **G4 — Data migrated, old source retired.** `owner_accounts.commission_*`, `owners.default_commission_*`, and
  `historical_commission_rates` backfilled into `commission_rules`; those columns stop being read. *Proof:*
  statement totals from `commission_rules` reconcile 1:1 (to the franc) against pre-migration totals for a real
  tenant (KCRA) **before** the old reads are deleted.
- **G5 — Live reconciliation.** Regenerate an owner statement on the populated dev DB (KCRA + demo); zero drift vs
  known-good prior values.

### Scope decisions

- **IN SCOPE** — rental **management/renewal** commission (all sites in the checklist below).
- **OUT OF SCOPE** — **property-sale** commission (`sales/.../financial_adapter.go` `PostSaleCommissionEntry`,
  `sales.listings`/`property.sales_listings` rate columns). A sale is a different business event, not a resolver
  kind. Left as-is.
- **DEAD / MOCK** — `owner/application/services/commission_service.go` (`getCommissionRate` hardcodes 0.08 +
  volume/loyalty discounts). Confirmed **no routes and no bootstrap wiring** (its `CommissionHandler` is never
  registered). Delete in cleanup; do not convert.
- **ALREADY CONSISTENT (no change)** — `owner_statement_assembler.go`'s inline commission recompute (~:705) is a
  **legacy fallback**: in production both wiring sites call `SetAggregator`, so the PDF assembler delegates to the
  §8 aggregator (sum-posted). The inline loop runs only for un-wired callers (tests).
- **FOLLOW-UP (lower priority, not a payout divergence)** — `owner_portal_repo_analytics.go:579` computes the owner
  **portal dashboard** commission estimate as `monthlyCollections × management_agreements.management_fee_percentage`
  (a different source) and feeds "balance to remit". It is a dashboard estimate, not the authoritative statement
  (which §8 fixed). Making it §14-consistent means summing the **posted** agency commission per owner per month — a
  new ledger aggregation (agency legs → allocations → invoices → lease → property → owner). Tracked for G4.

### Sequencing — the fallback-reader strangler

The resolver reads only `commission_rules`, which is empty, so converting a consumer naively would return nil and
change behaviour. Instead, back the resolver with a **composite `CommissionRuleReader`** that synthesises a rule from
the legacy columns (engagement rate → owner default) when no `commission_rules` row matches the chain. Then **every
consumer conversion is behaviour-preserving with no data migration first.** G4 later populates `commission_rules`
and removes the fallback. Order: (a) composite fallback reader + wiring; (b) convert consumers site-by-site, each
asserting identical output; (c) all-branches e2e (G3); (d) migrate data + reconcile + delete legacy reads (G4/G5).

> Data note (dev DB, 2026-11-12): 1011 engagements, **all `percent`, none fixed**; `historical_commission_rates`
> empty. So today's live numbers are 100% percentage — fixed is exercised only by new rules/tests until real fixed
> engagements exist.

### Conversion checklist (the ~20 in-scope sites — G1)

**financial module**
- [x] `payment_service.go` + `ledger_service_rent.go` — **legacy schedule-mode rent-payment** posting. **Converted** (authored-first shim): payment_service resolves over the lease+property chain and, when a rule applies, computes the commission (% or fixed) and passes it as `CommissionAmountOverride` on `PostRentPaymentDoubleEntryRequest`; the ledger posts the override verbatim, else the legacy `CommissionRate × PaymentAmount` computation. Resolver shared from the module. Integration test proves the override posts (30_000 over 10%). Legacy rate path unchanged when no rule.
- [x] `invoice_ledger_poster.go:499` — invoice→ledger owner/agency split (**go-forward invoice-first path**). **Converted** (authored-first shim): authored rule wins (unit/lease overrides + fixed via `Compute`), else legacy rate unchanged. Resolver wired in `financial_startup.go`; unit tests cover authored %, fixed-at-posting (G2), and wired-but-empty = legacy. *Deleting the legacy inline branch here is G4, once rules are authored/backfilled.*
- [x] `invoice_ledger_reconciliation_service.go` — recomputes *expected* commission. **Converted + lockstep**: the poster's commission math is extracted into a shared `resolveRentCommission` (new `rent_commission_resolution.go`) that BOTH the poster and the reconciliation call, so expected and posted can never diverge (authored rule → engagement rate → owner-account rate). The engagement lookup now goes through a consumer-owned `ActiveRentalEngagementReader` port (no engagement-domain import — the cross-module coupling baseline *shrank*). Unit test proves a 15%-rule posting reconciles to a match.
- [x] `renter_account_service_alt_b.go` — arrears-from-deposit settlement. **Converted** (authored-first shim): authored rule (lease+property chain) drives the arrears commission (% or fixed), else legacy owner-account rate. Deposit-settlement integration tests green.
- [x] `renter_credit_application_service.go` — renter-credit application. **Converted** (authored-first shim): authored rule (lease+property chain) over the owner-account rate; unit tests cover override + wired-but-empty fallback.
- [ ] `transaction_service.go:286` and `:474` — two `CreateTransaction` paths (duplicated formula)
- [ ] `domain/transaction.go:352-355` (`calculateCommission`) and `:512` (`NewCommission`) — domain lifecycle math
- [ ] `domain/commission.go:86`/`:114` — commissionable/deposit proration feeding the splitters

**owner module** (statement sites: prefer **sum posted ledger** per §8 over re-resolve; forward *projections* resolve)
- [x] `aggregator/owner_statement_aggregator.go` **invoice-mode branch** — **Converted to §8**: sums the posted agency-commission legs (new sqlc `OwnerStatementPostedCommissionForLease` / `…Monthly…`, joined to the period's allocations) and falls back to `commissionFor` only when **no** leg was posted (`HasPostedCommission=false` → legacy/pre-conversion). So the payout equals what was booked (% or fixed, incl. overrides). Unit test `TestAggregation_InvoiceMode_SumsPostedCommission` + sqlc_pilot integration (seeded leg → sums 6000, batched==per-period). *Schedule-mode branch (line ~1082, rent_payments path) still uses `commissionFor` — that's the legacy tail.*
- [x] `documentgen/owner_statement_assembler.go:705` — **no change needed**: delegates to the §8 aggregator in prod (`SetAggregator`); the inline recompute is a legacy fallback for un-wired callers only.
- [ ] *(G4 follow-up)* `owner_portal_repo_analytics.go:579` — portal **dashboard estimate** (`collections × management_fee_percentage`), not the authoritative statement. §14-consistent fix = sum posted agency commission per owner per month (new ledger aggregation). Lower priority.
- [x] `financial_integration_service.go` / owner `commission_service.go` — **dead** (no routes, no bootstrap wiring). Delete in cleanup; do not convert.
- [x] `engagement_commission_adapter.go` — the per-engagement rate is now read through the shared `resolveRentCommission` via the `ActiveRentalEngagementReader` port; the aggregator's own `EngagementCommissionReader` stays for its schedule-mode fallback.

**import module**
- [x] `ledger_posting_service.go` (`resolveCommissionRate`, the 5-step fallback) — **Converted**: authored `commission_rules` are consulted first (step 0) over the lease+property+engagement chain; a percentage rule returns its rate, a fixed/tiered authored rule posts at 0% (the import's percentage-only gap, counted as fixed-fee). Covers both import posting sites (installment + PostToLedger) via the one seam. Unit tests cover the authored %-override + fixed-at-import. Legacy chain unchanged when no rule.
- [ ] *(write side, G4)* `owner_disbursement_import_processor_process.go:295` auto-calc; `:545-593` persists `HistoricalCommissionRate` → persist as effective-windowed `commission_rules` rows instead
- [ ] *(write side, G4)* `legacy_combo_*` processors — `rental_commission_rate` CSV override → write an engagement/lease-scope `commission_rules` row

**Gates:** [ ] G1 grep-clean (legacy fallbacks remain until G4) · [x] G2 fixed-at-posting test (poster unit + rent double-entry override integration) · [x] G3 all-branches e2e (`commission_rule_resolution_e2e_test.go` — precedence lease>unit>property>engagement>tenant + off-chain + fixed prorate-cap + effective-window exclusion, full stack vs real Postgres) · [ ] G4 migrate+reconcile · [ ] G5 live KCRA/demo zero-drift
