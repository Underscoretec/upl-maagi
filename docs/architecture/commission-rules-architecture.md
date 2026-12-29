# Agency Commission Rules — Architecture

## Revision History

| Version | Date | Change |
|---|---|---|
| 1.1 | 2026-12-22 | The resolver completes every chain from the lease (unit, engagement, property), so all consumers match the same rules; fixed and tiered commission is prorated on the rent the invoice bills and never exceeds the rent collected (§3.2, §4.2, §8, §12) |
| 1.0 | 2026-12-22 | First version: domain model, scope chain and precedence, calculation, legacy fallbacks, posting and reconciliation, consumers, authoring, invariants, examples, tests, known gaps |

---

## 1. Purpose and scope

This document describes how MAAGI decides **how much management commission the agency takes** from rent it collects for an owner, and where that number is recorded. It describes the code as it is, and points out where the code differs from the design proposal.

In scope:

- the `financial.commission_rules` table and its domain model;
- resolution: which rule applies to a rent allocation, and how its amount is computed;
- the legacy fallbacks that are still live (engagement rate, owner-account rate);
- posting to the ledger, the reconciliation that re-derives it, and owner statements;
- authoring: API, UI, the legacy combo import, and engagement-page sync.

Out of scope: placement or finding-renter fees (charged as agency fees on the first invoice), and the `renewal` kind (reserved, nothing produces or consumes it). The sales module uses the same resolver for sales-engagement commission, but it is listed here only as a consumer.

Related documents:

| Document | Role |
|---|---|
| `docs/proposals/agency/financial/commission-resolution.md` | Design proposal (draft, v0.5): precedence, kinds, calc types, the fallback-reader strangler, gates G1-G5 |
| `docs/proposals/agency/bulk-import/legacy-combo-commission-capture.md` | Typed commission cells in the legacy combo import |
| `docs/architecture/engagement-module-design.md` | Engagements (engagements) and `rental.leases.engagement_id` |
| `docs/api/paths/commission-rules.yaml` | OpenAPI for the authoring endpoints |

---

## 2. Domain model

Code: `internal/modules/financial/domain/commission_rule.go`. Table: `financial.commission_rules`, created in `internal/infrastructure/database/migrations/20261112150456_commission_rules.sql`, with `tier_mode` added in `20261127103502_commission_rule_tier_mode.sql`. The table has FORCE row-level security (`tenant_id = app.current_tenant()`).

A rule is **referenced by** a lease, unit, property or engagement. It is not stored on them.

### 2.1 Fields

| Field | Type | Meaning |
|---|---|---|
| `id`, `tenant_id` | uuid | Identity and agency (tenant) |
| `scope` | `tenant` \| `engagement` \| `property` \| `unit` \| `lease` | The level the rule binds to |
| `scope_id` | uuid, nullable | The bound entity. Must be NULL for `tenant`, required otherwise (domain check and DB CHECK) |
| `kind` | `management` \| `renewal` | Purpose. Resolution is always per kind. Only `management` is live |
| `calc_type` | `percentage` \| `fixed` \| `tiered` | How the amount is computed |
| `rate_bp` | int | Basis points for `percentage` (1000 = 10%) |
| `amount_json` | Money | Per-period amount for `fixed` |
| `tiers_json` | `[{up_to, rate_bp}]` | Bands for `tiered`, ascending, with exactly one open top band (`up_to` = 0) |
| `tier_mode` | `flat_by_band` (default) \| `progressive` | Tiered semantics, see §5.3 |
| `basis` | `monthly_rent` \| `annual_rent` \| `per_period` \| `flat` | Stored and defaulted to `monthly_rent`. **No code reads it yet** |
| `trigger` | `per_period` \| `on_renewal` | Stored and defaulted to `per_period`. **No code reads it yet** |
| `effective_from`, `effective_to` | timestamptz, nullable | Inclusive window. NULL means open-ended |
| `notes` | text | Free text |
| `created_*`, `updated_*`, `version` | audit | `version` is bumped on every update |

### 2.2 Scopes and rank

`CommissionRule.Rank()` orders scopes by specificity. Higher wins.

| Scope | Rank | Typical use |
|---|---|---|
| `lease` | 5 | A deal for one contract: grandfathering, a one-off rate |
| `unit` | 4 | One apartment's rate, kept across successive leases |
| `property` | 3 | Every unit of a building |
| `engagement` | 2 | The owner-agency engagement's negotiated rate |
| `tenant` | 1 | The agency default |
| unknown | 0 | Never wins |

The proposal (§13) says the property scope is "reserved, collapsed to engagement for v1". The code does not collapse it. Property is a real level in `CommissionScopeChain.Matches`, in the repository query, and in the UI (property override card).

### 2.3 Effective windows and versioning

- `InEffect(asOf)`: `effective_from <= asOf <= effective_to`, open bounds always match.
- **A rate change is a new rule, not an edit.** `CommissionRuleService.Create` (`internal/modules/financial/application/services/commission_rule_service.go`):
  - a rule for the same target (scope, scope_id, kind) with the **same start** is updated in place (no duplicates);
  - otherwise the new rule is inserted first. Then any earlier rule of that target still running at the new start gets `effective_to = new start − 1 µs`. Earlier periods keep the old rate;
  - a rule for the target that starts later is left alone.
- `Update` changes only calc type, value, tiers, basis, trigger, window and notes. Scope, scope_id and kind cannot change: delete and recreate to retarget.
- `Expire` sets `effective_to` and keeps the row for the audit trail.

### 2.4 Validation

`CommissionRule.Validate()` mirrors the DB CHECK constraints and returns stable error codes that the frontend localizes:

| Check | Code |
|---|---|
| Tenant scope carries an id | `COMMISSION_RULE_TENANT_SCOPE_NO_ID` |
| Non-tenant scope without id | `COMMISSION_RULE_SCOPE_ID_REQUIRED` |
| Unknown scope / kind / calc type | `COMMISSION_RULE_INVALID_SCOPE` / `_INVALID_KIND` / `_INVALID_CALC_TYPE` |
| Percentage < 0 or > 100% | `COMMISSION_RULE_RATE_REQUIRED` / `_RATE_TOO_HIGH` |
| Fixed without amount, or amount < 0 | `COMMISSION_RULE_AMOUNT_REQUIRED` |
| Tiered: no bands, bad rate, not ascending, open band not last, not exactly one open band, bad mode | `COMMISSION_RULE_TIERS_REQUIRED`, `_TIER_RATE_INVALID`, `_TIERS_NOT_ASCENDING`, `_TIER_OPEN_NOT_LAST`, `_TIER_OPEN_REQUIRED`, `_TIER_MODE_INVALID` |
| `effective_to` before `effective_from` | `COMMISSION_RULE_WINDOW_INVERTED` |

0% and a fixed amount of 0 are valid. They mean "no commission on this scope", for example an engagement managed for free that overrides the agency default.

---

## 3. Resolution

### 3.1 Components

```mermaid
flowchart LR
  Poster[InvoiceLedgerPoster] --> RRC[resolveRentCommission]
  Recon[InvoiceLedgerReconciliationService] --> RRC
  RRC --> ER[ActiveRentalEngagementReader and LeaseScopeReader]
  RRC --> Res[CommissionResolver]
  Res --> Repo[CommissionRuleRepository]
  Res --> LR[LeaseRentReader]
  Credit[RenterCreditApplicationService] --> Res
  Deposit[RenterAccountService deposit settlement] --> Res
  Pay[PaymentService schedule mode] --> Res
  Sales[SalesOfferService] --> Res
  Repo --> DB[(financial.commission_rules)]
  ER --> Leases[(rental.leases and engagements)]
  LR --> Leases
```

| Component | File | Role |
|---|---|---|
| `CommissionResolver` | `internal/modules/financial/application/services/commission_resolver.go` | `Resolve` picks the rule. `Commission` computes the amount. `ResolveAmount` does both |
| `CommissionRuleReader` port | same file | `InEffectRules(tenant, chain, kind, asOf)` |
| `CommissionRuleRepository` | `internal/modules/financial/infrastructure/repositories/commission_rule_repository.go` | pgx reader and CRUD store |
| `LeaseRentReader` port, `leaseMonthlyRentAdapter` | resolver file, `cmd/api/bootstrap/modules/engagement_commission_adapter.go` | Lease monthly rent (`rental.leases.monthly_rent`), the base for fixed and tiered |
| `resolveRentCommission` | `internal/modules/financial/application/services/rent_commission_resolution.go` | The one rent-commission computation shared by the poster and the reconciliation, including the legacy steps |
| `rentalEngagementReaderAdapter` | `cmd/api/bootstrap/modules/engagement_commission_adapter.go` | `ActiveRentalEngagement(property)` and `LeaseScope(lease)` |
| `CompositeCommissionRuleReader` | `internal/modules/financial/application/services/commission_composite_reader.go` | The proposal's fallback-reader strangler. **Implemented and unit-tested, but not wired** (see §6.3) |

Wiring: `cmd/api/bootstrap/modules/financial_startup.go` builds one resolver over the pgx repository with `WithLeaseRent`. It is shared with the poster, payment service, deposit settlement, credit applier (`financial_events.go`), reconciliation and authoring service (`financial_routes.go`), and the sales offer service (`sales.go`).

### 3.2 Building the scope chain for a rent allocation

`CommissionScopeChain` holds up to four ids: lease, unit, property, engagement. `CommissionResolver.Resolve` completes any chain that carries a lease (`completeChain`, wired with `WithLeaseScope`): a missing unit and engagement come from `LeaseScope(lease)`, a missing property from the lease (`LeasePropertyReader`). Levels the caller set are kept. Every consumer therefore matches the same unit, engagement and property rules for a lease. `resolveRentCommission` fills the chain like this before calling it:

| Chain level | Source | Notes |
|---|---|---|
| Lease | `invoice.LeaseID` | |
| Property | `invoice.PropertyID`, else the lease's property (resolver) | Every rent invoice carries it since §12 |
| Engagement (first pass) | `ActiveRentalEngagement(invoice.PropertyID)`, the property's **active** rental engagement | Only when the invoice has a property |
| Unit | `LeaseScope(lease)` → `rental.leases.unit_id` | |
| Engagement (override) | `LeaseScope(lease)` → `rental.leases.engagement_id` | When set, it replaces the first pass. A lease keeps matching its own engagement's rule after that engagement closes |
| Tenant | always | Tenant-scope rules match every chain |

The repository query is: `tenant_id`, `kind`, in effect at `asOf`, and `scope = 'tenant' OR scope_id = ANY(chain ids)`. The resolver then re-checks `chain.Matches` for each rule, because entity ids are matched without their scope in SQL. A reader may return extra rules. The chain filter is an optimisation, not the correctness boundary.

`asOf` depends on the consumer:

| Consumer | `asOf` |
|---|---|
| Invoice poster and reconciliation | `alloc.AppliedAt`, the payment allocation date |
| Credit application | the credit apply date |
| Deposit settlement | the lease termination date |
| Schedule-mode payment service | `time.Now()` |

So a rate change applies by **collection date**, not by the invoice period.

### 3.3 Precedence and tie-breaking

`CommissionResolver.Resolve` keeps the rule with the highest `Rank()`, in effect and on the chain. Precedence: **lease > unit > property > engagement > tenant**.

Within one scope, `startsLater` breaks ties: the rule with the later `effective_from` wins, and an open start counts as the earliest. This makes a newly added rate take over from its date, even if closing the previous rule failed.

```mermaid
flowchart TD
  A[Rent allocation] --> B{Lease rule in effect}
  B -- yes --> W[Use it]
  B -- no --> C{Unit rule}
  C -- yes --> W
  C -- no --> D{Property rule}
  D -- yes --> W
  D -- no --> E{Engagement rule}
  E -- yes --> W
  E -- no --> F{Tenant rule}
  F -- yes --> W
  F -- no --> G{Active engagement has commission_rate}
  G -- yes --> L1[Legacy engagement rate]
  G -- no --> L2[Owner-account rate]
```

The last two steps exist only in `resolveRentCommission`. Other consumers go straight from "no rule" to the owner-account rate (see §8).

---

## 4. Calculation

### 4.1 Commission base

1. `Invoice.CommissionablePortion(amount, appliedBefore)` (`internal/modules/financial/domain/commission.go`) takes the **rent share** of an allocation, rent lines first. Deposit and fees are excluded. If the invoice is not a rental invoice or the allocation covers no rent, there is no owner/agency split.
2. `Invoice.RentCommissionBase(rentPortion)` grosses the portion up when the renter withholds the owner's tax (`rent_withholding` lines). Cash then covers rent net of withholding, but commission is on the **full** rent:
   - portion ≥ net rent → gross rent plus any excess;
   - otherwise portion × gross / net, rounded half up with big integers.

   The owner is still credited the **cash** portion minus commission.

### 4.2 Calc types

`CommissionResolver.CommissionForInvoice(rule, invoice, recovered)` takes as `rentDue`, for fixed and tiered rules, the rent the invoice bills per month (`Invoice.MonthlyRentBilled`: its rent lines, key money excluded, divided by the months of its billing period, else by the rent lines' quantity, else one). Only when the invoice bills no rent does it fall back to `Commission(rule, leaseID, recovered)`, which uses the lease's current monthly rent, and the recovered amount when that is unknown too. Both call `CommissionRule.Compute(recovered, rentDue)` and cap the result at `recovered`; `resolveRentCommission` also caps it at the cash rent portion, so the owner's share is never negative:

| Calc type | Formula (minor units, truncated) |
|---|---|
| `percentage` | `recovered × rate_bp / 10000` |
| `fixed` | `amount × recovered / rentDue` |
| `tiered`, `flat_by_band` | monthly = `rentDue × rate of the band containing rentDue`, then `monthly × recovered / rentDue` |
| `tiered`, `progressive` | monthly = each slice of `rentDue` at its own band's rate, then `monthly × recovered / rentDue` |

Fixed and tiered are prorated on the invoice's monthly rent. A payment is split per invoice and only counts that invoice's rent, so an invoice earns at most the fee times the months it bills: half a month earns half the fee, a quarter paid in full three fees, and two monthly invoices paid at once two fees. The proposal's §7 cap `min(fixed, fixed × recovered / rentDue)` per payment is not used: it would earn one fee on a quarterly invoice. The commission never exceeds the rent collected.

`recovered ≤ 0` always gives 0. `rentDue ≤ 0` gives 0 for fixed and tiered.

### 4.3 Legacy branches

When no rule applies, `resolveRentCommission` computes `int64(base × rate / 100)`. The rate is the active engagement's `commission_rate`, or else `OwnerAccount.CommissionRate`. These are percentage only: an engagement whose `commission_type` is fixed is not honoured on this path unless a rule exists. The engagement-page sync creates that rule (§9.3).

---

## 5. Data examples

### 5.1 A building at 8% with one unit at 5%

Setup: the rental engagement for property P has an engagement-scope rule of 8%. Unit A in P has a unit-scope rule of 5%. Monthly rent is 500 000 XOF.

| Lease | Chain matches | Winner | Full month | Half month (250 000) |
|---|---|---|---|---|
| Unit A | unit A (5%), engagement (8%), tenant (10%) | unit, 5% | 25 000 | 12 500 |
| Unit B | engagement (8%), tenant (10%) | engagement, 8% | 40 000 | 20 000 |

### 5.2 A grandfathered lease

The lease on unit B keeps 6%: a lease-scope rule, open-ended. On 2027-01-01 the agency raises the building to 9% on the engagement page. The sync (§9.3) creates a 9% engagement rule from that date and closes the 8% rule at 2026-12-31 23:59:59.999999.

| Collection date | Unit B lease (grandfathered) | Another unit-B-like lease |
|---|---|---|
| 2026-12-15 | lease rule 6% → 30 000 | engagement 8% → 40 000 |
| 2027-01-15 | lease rule 6% → 30 000 | engagement 9% → 45 000 |

### 5.3 Fixed, tiered, withholding

| Case | Inputs | Commission |
|---|---|---|
| Fixed, half paid | fixed 40 000, rent 500 000, recovered 250 000 | 20 000 |
| Fixed, quarterly invoice paid in full | fixed 40 000, invoice 1 500 000 for Jan–Mar, recovered 1 500 000 | 120 000 (three months billed) |
| Fixed above the rent | fixed 40 000, invoice rent 30 000, recovered 30 000 | 30 000 (capped at the rent collected) |
| Tiered flat-by-band | `500000@5; 1000000@3; *@2`, rent 750 000, full month | 3% × 750 000 = 22 500 |
| Tiered progressive | `500000@8; *@5`, rent 750 000, full month | 40 000 + 12 500 = 52 500 |
| Withholding | rent line 500 000, withholding −60 000, cash 440 000, 8% | base 500 000 → 40 000. Owner credited 440 000 − 40 000 = 400 000 |

---

## 6. Legacy fallbacks still present

### 6.1 What remains

| Fallback | Where | Read by |
|---|---|---|
| `engagement.commission_rate` of the property's active rental engagement | `resolveRentCommission` step 2 | Invoice poster and reconciliation only |
| `OwnerAccount.CommissionRate` | `resolveRentCommission` step 3, and the inline `× rate / 100` in the credit applier, deposit settlement and schedule-mode payment | All rent consumers |
| Owner/engagement commission recompute (`commissionFor`) | `internal/modules/owner/application/services/aggregator/owner_statement_commission.go` | Owner statement, only when **no** commission leg was posted |
| `financial.historical_commission_rates` and `CommissionLookupService` | `internal/modules/financial/application/services/commission_lookup_service.go` | Legacy historical import posting |

### 6.2 Data on dev (2026-12-22)

KCRA has **643 lease-scope, 163 engagement-scope and 1 tenant-scope** management rules. Every rental engagement with a `commission_rate` has an equivalent engagement-scope rule. So once the chain is built correctly (§12), step 2 should no longer change any KCRA number. It remains a safety net.

### 6.3 Retirement plan

The proposal's plan (§14, "fallback-reader strangler") was to wrap the repository in `CompositeCommissionRuleReader`, which synthesises a rule from the legacy columns when no authored rule matches. Then every consumer could resolve through one seam, and the fallback would be deleted at G4. In the code, the composite reader exists with tests but **no `LegacyCommissionReader` implementation and no wiring**. The legacy steps live inline in each consumer instead (an "authored-first shim").

Retirement order that fits the current code:

1. The chain fixes of §12 (done), so rules reach every lease.
2. Extend the other consumers' chains to unit and engagement (§8), so a rule resolves the same way everywhere.
3. G4: make sure every lease resolves to a rule. That means a tenant-scope default per agency, or an engagement rule for every active rental engagement. Reconcile statement totals against pre-change values to the franc (KCRA).
4. G5: regenerate owner statements on dev (KCRA and demo) with zero drift.
5. Delete step 2, step 3 and the inline owner-account math. Drop `OwnerAccount.commission_*`. Delete or wire `CompositeCommissionRuleReader`: once every chain has a rule, it is not needed.

---

## 7. Posting, reconciliation and statements

### 7.1 Where commission is posted

`InvoiceLedgerPoster.postOwnerAgencyLegsForAllocation` (`internal/modules/financial/application/services/invoice_ledger_poster.go`) runs per settled payment allocation (cash basis):

1. Skip opening-balance invoices and allocations with no rent portion.
2. Idempotency: skip if a leg with `source_type = owner_rent_collection` already exists for the allocation id.
3. Resolve the renter account (lease, then contract, then client id) and the owner account.
4. `resolveRentCommission(...)` gives the commission, the effective rate and the source (`commission_rule`, `engagement` or `owner_account`).
5. Owner amount = rent portion − commission.
6. `PostRentCollectionSplit` posts the owner leg (`owner_rent_collection`) and the agency leg (`agency_commission`). Both carry `source_id` = the allocation id and the invoice's `property_id`.
7. The owner share is then reduced in this order: **commission** (step 6), then the **tax set-aside** (`invoice_ledger_poster_tax_set_aside.go`), then **owner advance recovery** from what is left.

| Source type | Leg |
|---|---|
| `owner_rent_collection` | Owner payable, rent net of commission |
| `agency_commission` | Agency commission revenue |
| `agency_fee_recognition` | Fees and penalties, not commission |
| `deposit_liability_recognition` | Deposit held, never commissioned |

Every failure in this path is logged and skipped. The renter AR leg is never rolled back.

Other posting paths:

- The credit applier and deposit settlement post their own owner/commission legs with the amount they compute.
- The schedule-mode `PaymentService` passes the rule amount as `CommissionAmountOverride` to the rent double entry.

### 7.2 Reconciliation

`InvoiceLedgerReconciliationService.reconcileOwnerAgency` (`invoice_ledger_reconciliation_service.go`) works per lease:

- It replays the allocations of billed rental invoices in creation order.
- For each, it re-derives the expected commission by calling **the same** `resolveRentCommission`, with the same `asOf` (`AppliedAt`), engagement reader and resolver.
- It compares the expected values with `SumBySource(owner_rent_collection | agency_commission, allocation)`.

Because both sides share one function, a rule change after posting shows up as a mismatch. It is not silently absorbed.

### 7.3 Owner statements

The owner statement aggregator (`internal/modules/owner/application/services/aggregator/owner_statement_aggregator.go`, invoice mode) **sums the posted agency-commission legs** for the period's allocations. The sqlc queries are `OwnerStatementPostedCommissionForLease` and the monthly variant, in `internal/modules/financial/infrastructure/repositories/invoice_sqlc_reader_aggregates.go`. It falls back to `commissionFor` only when no leg was posted (`HasPostedCommission = false`). The statement PDF assembler delegates to the aggregator in production. The schedule-mode branch still uses `commissionFor`.

---

## 8. Consumers

| Consumer | File | Chain used | Base | Fallback when no rule |
|---|---|---|---|---|
| Invoice ledger poster | `invoice_ledger_poster.go` via `rent_commission_resolution.go` | lease, unit, property, engagement, tenant | `RentCommissionBase` | engagement rate, then owner-account rate |
| Ledger reconciliation | `invoice_ledger_reconciliation_service.go` | same (shared function) | same | same |
| Renter credit application | `renter_credit_application_service.go` | lease, property, completed by the resolver (unit, engagement) | `RentCommissionBase`, prorated on the invoice | owner-account rate. Commission capped at the applied amount |
| Deposit settlement of arrears | `renter_account_service_alt_b.go` | lease, property, completed by the resolver | settled arrears, no gross-up; lease rent | owner-account rate. Only if the tenant policy `CommissionOnArrears` is on |
| Schedule-mode rent payment | `payment_service.go` | lease (contract), property, completed by the resolver | payment amount; lease rent | owner-account rate |
| Sales offer acceptance | `internal/modules/sales/application/services/sales_offer_service.go` | the sales engagement | sale price (`Compute(price, price)`) | none |
| Commission preview | `CommissionRuleService.ResolveEffective` | as supplied by the caller | n/a | `data: null` |
| Owner statement | `owner_statement_aggregator.go` | n/a, sums posted legs | n/a | `commissionFor` |

Since §12 the resolver completes the chain from the lease for every consumer, so the credit, deposit and schedule-mode paths match the same unit and engagement rules as the poster. Before, they passed only lease and property, so a unit or engagement rule was skipped and the agency default could win instead (KCRA's agency default is 0%: a credit applied to a lease without its own rule earned no commission).

---

## 9. Authoring

### 9.1 API

Routes: `internal/modules/financial/presentation/routes/commission_rule_routes.go`. Handler: `internal/modules/financial/presentation/handlers/commission_rule_handler.go`. Spec: `docs/api/paths/commission-rules.yaml`.

| Method and path | Purpose | Permission |
|---|---|---|
| `POST /api/v1/commission-rules` | Create, with dated close of the previous rule (§2.3) | `leases:write` or `commissions:write` |
| `GET /api/v1/commission-rules` | List. Filters: `scope`, `scope_id`, `kind`, `include_expired` | `leases:read` or `commissions:read` |
| `GET /api/v1/commission-rules/effective` | Preview the winning rule for `lease_id`, `unit_id`, `property_id`, `engagement_id`, `kind`, `as_of` | read |
| `GET /api/v1/commission-rules/{id}` | Get | read |
| `PATCH /api/v1/commission-rules/{id}` | Update mutable fields, or expire via `effective_to` | write |
| `DELETE /api/v1/commission-rules/{id}` | Delete | write |

- Writing a `tenant`-scope rule (the agency default) also requires the agency administrator. Otherwise the response is 403 `COMMISSION_RULE_AGENCY_DEFAULT_ADMIN_ONLY`.
- The request carries `rate_percent`, which the handler converts to basis points (rounded). It also carries `amount` (minor units with currency) and `tiers[{up_to, rate_percent}]`.
- Validation errors return HTTP 400 with the domain code.
- `/effective` resolves only the chain the caller passes. It does not build the chain from a lease, and it does not apply the legacy steps.

### 9.2 Frontend (`frontend/maagi-ui`)

| Screen | Component | Scope written |
|---|---|---|
| Settings → Configuration → Billing → Commissions | `src/features/settings/components/AgencyDefaultCommissionCard.vue` | `tenant` (admin only) |
| Property → Financials tab | `src/features/commissions/components/CommissionRateCard.vue`, `PropertyUnitCommissionRates.vue` | `property`, `unit`. The engagement default is shown read-only |
| Lease detail | `CommissionRateCard.vue` | `lease` |
| Engagement detail | `src/features/engagements/components/EngagementDetailSections.vue` | Shows the engagement's rule history. The rate is edited on the engagement form, which syncs (§9.3) |
| Create lease | `src/features/leases/components/CreateLeaseForm.vue`, `src/features/leases/composables/commissionDefault.ts` | Prefills from `/effective` (property, unit) or the active engagement. An override writes a `lease` rule |

Shared code:

- `src/services/commissionRuleApi.ts` is the API client.
- `src/features/commissions/composables/useCommissionRules.ts` loads and saves one target's history, newest first, and localizes error codes through `commissions.errors.<code>`.

The proposal's `CommissionRulesEditor.vue` no longer exists. These cards replaced it.

### 9.3 Other writers

| Writer | File | Behaviour |
|---|---|---|
| Create-lease override | `internal/modules/rental/application/services/lease_commission_override.go`, `lease_crud.go`, `cmd/api/bootstrap/modules/lease_commission_adapter.go` | Writes a `lease` rule after the lease is saved, outside the lease tx, best-effort. On failure the lease inherits |
| Engagement page | `internal/modules/engagement/application/services/engagement_service.go` → `cmd/api/bootstrap/modules/engagement_commission_sync_adapter.go` | Create or update of an engagement writes an `engagement` rule (percent, fixed or tiered). The first rule is open-ended. Later changes are dated from today (UTC midnight) unless the caller gives `CommissionEffectiveFrom`. Fixed amounts and tier bounds are converted from major units in the tenant currency |
| Legacy combo import | `internal/modules/import/infrastructure/processors/legacy_combo_commission.go`, `cmd/api/bootstrap/modules/legacy_combo_commission_adapter.go` | See below |

The legacy combo import works like this:

- **Cell syntax.** `rental_commission_rate` and `tax_commission_rate` accept `10` or `pct:10`, `fixed:40000`, or `tiered:500000@5;1000000@3;*@2`.
- **Lease rules.** Every lease row gets a `lease` rule.
- **Engagement rules.** An engagement gets an `engagement` rule only when all its rows carry the same value. Mixed engagements are reported for an operator to set on the engagement page. The engagement's display fields are stamped to match.
- **Idempotency.** A rule is skipped if one already exists for the target, so a re-import never overwrites an operator's edit. Writes join the import's tenant tx.
- **Reset.** A tenant data reset (`internal/modules/tenant/application/services/tenant_service.go`) deletes every rule except `scope = 'tenant'`. A reset followed by a re-import therefore re-creates the lease and engagement rules from the file.

### 9.4 Rate changes

Changing a rate always creates a new effective-dated rule. The previous rule is closed just before the new start, so earlier collections and the reconciliation keep the old rate.

---

## 10. Invariants and guards

1. **One rent-commission definition.** The poster and the reconciliation both call `resolveRentCommission`. Expected and posted values cannot diverge by construction.
2. **Most specific wins.** Within a scope, the later start wins (§3.3).
3. **Commission never applies to deposit or fees.** `CommissionablePortion` is the only gate, and every consumer uses it.
4. **Commission is on the full rent under withholding.** `RentCommissionBase` applies in the poster, the reconciliation and the credit applier.
5. **Idempotent legs.** Owner and agency legs are keyed by (source type, allocation id).
6. **Posting is non-fatal.** Commission problems never block or roll back the renter AR leg.
7. **Tenant isolation.** RLS FORCE on the table. Every repository call runs in `InTenantTx`.
8. **Authoring rules.** Domain validation mirrors the DB CHECKs. Scope, scope_id and kind are immutable after creation. The agency default is admin-only.
9. **The statement pays what was booked.** The invoice-mode statement sums posted legs.

---

## 11. Error and zero-commission signalling

| Situation | Behaviour |
|---|---|
| Rule lookup error | Warning `rent commission: rule resolve failed — using legacy rate`. The legacy rate is used. In the credit and deposit paths, warning `... commission rule resolve failed; using legacy rate` |
| Engagement lookup error | Warning, then the owner-account rate |
| Lease scope lookup error | Warning `lease scope lookup failed — unit rules skipped`. The chain stays without unit and lease engagement |
| Zero commission posted | Warning `invoice ledger posting: 0 commission — agency commission leg will be empty`, with `rate_source` and `property_id` |
| No rule anywhere | The resolver returns nil. Callers treat nil as "use legacy". Only the poster logs a zero result |
| Preview with no rule | `GET /effective` returns `data: null` |
| Import, mixed engagement | Listed in the import log for operator action |

The proposal's `FellBackToZeroCommission` counter does not exist. Zero commission is signalled by log warnings only.

---

## 12. Gaps fixed on branch `feat/combo-import-tax` (2026-12-22)

| Gap | Effect | Fix |
|---|---|---|
| Rent invoices did not carry `property_id`: the first invoice (`first_invoice_generator.go`), the recurring invoice (`recurring_invoice_generator.go`, whose input had no property) and imported invoices (`legacy_invoice_import_service.go`) set only the lease | The chain had no property. Property-scope rules and the legacy engagement-rate step were never reached for these invoices; the tax set-aside and the property on ledger legs were missing too | The generators copy the lease's property; the import service takes it from the lease (`LeasePropertyReader`, `cmd/api/bootstrap/modules/lease_property_adapter.go`) when the import gives none. Migration `20261222090432_invoices_property_from_lease.sql` fills existing invoices from their lease |
| `CreateLease` checked that the property has a rental engagement but stored `engagement_id` only when the request supplied it; the app's lease form never sends it | `LeaseScope` returned no engagement, so engagement-scope rules missed leases created in the app | Creation stores the engagement (`linkRentalEngagement`): the property's active one, or for a lease created already ended the one found. A live lease given another engagement is refused (`lease_engagement_property_mismatch`). Migration `20261222090433_leases_link_active_rental_engagement.sql` links live leases without one to their property's only active engagement |
| Renewal (`RenewLease`) created the new lease without the engagement check, the engagement, or the unit, and passed `Renew` its arguments in the wrong order | Renewals sat outside any engagement; the old lease's `renewed_to_lease_id` held the user id | Renewal requires the property's active engagement, links it, keeps the unit, respects `Renew`'s refusal, and saves both leases in one transaction |
| No `rental.lease.created` event was emitted (a TODO in `lease_crud.go`) | Nothing could react to a new lease or its engagement | The event is saved to the outbox in the lease's transaction on creation and renewal, with `engagement_id`, `unit_id` and `status` |
| The credit, deposit and schedule-mode consumers built a chain of lease and property only | Their unit and engagement rules were skipped; the agency default (0% at KCRA) or the owner-account rate won where the poster used the engagement rule | `CommissionResolver` completes every chain from the lease (`WithLeaseScope`) |
| Fixed and tiered commission was prorated on the lease's current rent, the whole fee when that rent was unknown, with no floor on the owner's share | After a rent change an invoice earned the wrong fee; a small partial payment could earn the whole fee and make the owner's share negative | Prorated on the rent the invoice bills (`Invoice.MonthlyRentBilled`, `CommissionForInvoice`); capped at the rent collected |
| The warning on the rule-resolve error path called `invoice.PropertyID.String()` without a nil check | Nil dereference when a property-less invoice hit a resolver error | The warning names the invoice instead |

## 13. Known gaps and follow-ups

### 13.1 Proposal vs code

| Topic | Proposal | Code |
|---|---|---|
| Fixed semantics | Prorate-capped per payment: `min(fixed, fixed × recovered / rentDue)` | Prorated on the invoice's monthly rent, so at most the fee per month billed; capped at the rent collected |
| Property scope | Collapsed into engagement for v1 | A full level with its own UI |
| Strangler | Composite fallback reader backs the resolver | Composite reader not wired. Legacy steps are inline per consumer |
| Sales commission | Out of scope, left as is | `SalesOfferService` resolves the sales engagement's rule through the same resolver |
| Zero signal | `FellBackToZeroCommission` counter | Log warnings only |
| Proposal §14 import checklist | `ledger_posting_service.go` consults rules (step 0) | That file is not in the import module any more. Historical import posting relies on `CommissionLookupService` and `historical_commission_rates` |
| OpenAPI | "`fixed` needs a positive `amount`" | Domain accepts 0. The spec's 400 list omits the tiered codes |

### 13.2 Open follow-ups

1. Done (§12): one chain completion in the resolver for every consumer.
2. Done (§12): fixed and tiered capped at the rent collected.
3. **Non-deterministic tie.** The repository query has no `ORDER BY`. Two rules of the same scope with the same start (not possible through `Create`, possible through direct inserts) resolve arbitrarily.
4. **Property source.** `resolveRentCommission` takes the property only from the invoice. Since §12 every rent invoice carries it; reading the lease's property as a fallback would remove the dependency altogether.
5. **`basis` and `trigger` are unused.** Every computation assumes monthly rent and per-period.
6. **Legacy fixed engagements.** The legacy engagement step is percentage only. It is covered today because every engagement with a commission has a rule (§6.2).
7. **Gates.** G2 (fixed at posting) and G3 (all-branches e2e) are done. G1 (grep-clean: legacy `× rate / 100` remains in the credit, deposit, payment, transaction and domain sites), G4 (migrate and retire `owner_accounts.commission_*`, `owners.default_commission_*`, `historical_commission_rates`) and G5 (live zero-drift on KCRA and demo) are open.
8. **Owner portal dashboard estimate** (`owner_portal_repo_analytics.go`) uses `management_fee_percentage`, not posted legs.
9. **Schedule-mode statement branch** still recomputes with `commissionFor`.

---

## 14. Testing

| Layer | File | Covers |
|---|---|---|
| Domain | `internal/modules/financial/domain/commission_rule_test.go` | Validate, InEffect, Compute (percentage, fixed proration, flat-by-band, progressive) |
| Domain | `internal/modules/financial/domain/commission_rent_withholding_test.go`, `commission_test.go` | `RentCommissionBase` gross-up, commissionable portion |
| Resolver | `internal/modules/financial/application/services/commission_resolver_test.go` | Precedence, later-start tie-break, rent lookup |
| Composite reader | `commission_composite_reader_test.go` | Authored wins, legacy only when nothing matches |
| Rent resolution | `rent_commission_resolution_test.go` | Rule, then engagement rate, then owner-account rate, plus lease scope |
| Poster | `invoice_ledger_poster_commission_rule_test.go`, `invoice_ledger_poster_engagement_rate_test.go`, `invoice_ledger_poster_owner_agency_test.go`, `invoice_ledger_poster_tax_set_aside_test.go` | Authored %, fixed at posting, legacy fallback, split order |
| Reconciliation | `invoice_ledger_reconciliation_service_test.go` | Rule-based posting reconciles to a match |
| Authoring | `commission_rule_service_test.go`, `internal/modules/financial/presentation/handlers/commission_rule_handler_test.go`, `commission_rule_tiers_test.go` | Validation, dated close, upsert on same start, admin-only default, tier DTOs |
| Import | `internal/modules/import/infrastructure/processors/legacy_combo_commission_test.go` | Cell parsing, validation, uniform engagement detection |
| Sales | `internal/modules/sales/application/services/sales_offer_commission_test.go` | Sales engagement rule |
| Statement | `internal/modules/owner/application/services/aggregator/commission_for_test.go`, `commission_by_type_test.go` | Fallback recompute |
| Integration (real Postgres) | `internal/modules/financial/integration_tests/commission_rule_resolution_e2e_test.go` | G3: every precedence level, off-chain, fixed proration, window exclusion, repository CRUD under RLS |
| Integration | `internal/modules/financial/integration_tests/engagement_reference_and_tiers_test.go` | Engagement tiers sync, progressive round trip |
| Frontend unit | `src/services/__tests__/commissionRuleApi.test.ts`, `src/features/commissions/__tests__/CommissionRateCard.spec.ts`, `src/features/engagements/__tests__/engagementCommission.spec.ts`, `src/features/settings/components/__tests__/AgencyDefaultCommissionCard.test.ts`, `src/features/leases/composables/__tests__/commissionDefault.spec.ts` | Client, cards, create-lease default |
| API smoke | `scripts/ops/smoke-e2e-commission-rules.sh` | CRUD and effective preview against a running API |

Tests added with the §12 fixes: `commission_monthly_rent_test.go` (the invoice's monthly rent), `commission_resolver_test.go` (`TestCommissionResolver_CompletesTheChainFromTheLease`, `TestCommissionResolver_CommissionForInvoice`), `invoice_property_from_lease_test.go` (first, recurring and imported invoices carry the property) and `internal/modules/rental/application/services/lease_engagement_link_test.go` (creation links the active engagement, refuses another, keeps history; renewal links the engagement and unit and is refused without an active engagement).

Still worth adding: a reconciliation test where the chain comes only from `LeaseScope`; a nil-property resolver-error test.
