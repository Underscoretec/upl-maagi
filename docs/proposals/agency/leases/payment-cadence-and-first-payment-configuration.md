# Lease payment configuration — billing basis, cadence, and first-payment composition

**Date:** 2026-05-30
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Severity:** P2 — three agencies (KCRA, MAAGI-Demo, plus the new Côte d'Ivoire onboarding pipeline) have asked for behaviour that today requires either manual back-dating of payments, off-platform spreadsheets for the first month's cheque, or per-renter ledger adjustments. Each ask is small in isolation; together they reshape how the system thinks about "when is a payment due, what does it cover, and how is the very first one composed."

## Revision History

| Date | Change |
|------|--------|
| 2026-05-30 | Initial draft. Captures the three agency asks (deadline-anchor `advance` vs `arrears`, non-monthly cadences including `bimonthly`, Côte d'Ivoire first-payment composition with N months deposit + M months prepaid rent + agency fees). Proposes a tenant-default + lease-override settings shape under `tenant_settings.accounting.lease_defaults`, an additional `settings JSONB` column on `rental.leases` for per-lease overrides, an effective-config merge at read time, and a single derived `EffectiveSchedule.NextDueDate(cadence, anchor, due_day, lease_start)` function consumed by schedule generation, statements, reminders, and late-fee computation. Six open questions surfaced for user decision before implementation. |
| 2026-05-30 | Terminology rename: `before_consumption` → `advance`, `after_consumption` → `arrears` per user direction. Cleaner industry-standard accounting terms; translates naturally to *payable d'avance* / *payable à terme échu* for the FR-facing UI. Affects the enum values, prose, mockups, and import-CSV column documentation throughout. No semantic change. |
| 2026-05-30 | **All six open questions resolved by user — design locked.** Q1: new default anchor for all tenants is **`advance`** (matches Ivorian operator practice; supersedes the earlier "preserve current behaviour" recommendation). Q2: tenant-default changes apply to **newly-created leases only**; in-flight schedules are not regenerated. Q3: first-payment composition is **frozen on lease creation** (snapshot stored on the lease). Q4: first-payment fees are **one-time** (not re-applied on renewal). Q5: bimonthly **and** quarterly periods are **lease-start aligned** (single convention — overrides the earlier split recommendation). Q6: **first payment is collected at lease-creation time, before the recurring schedule starts** — the recurring rent schedule begins the month immediately AFTER the prepaid-rent months elapse. No overlap with scheduled rent rows is possible; the design simplifies accordingly. Open Questions section replaced by a Decisions table; affected design sections updated. |
| 2026-05-31 | Made the **three-tier default resolution** explicit (platform → tenant → lease), citing the existing `LeaseNumberingService` pattern as the precedent. Renamed §Common foundation intro and added a Three-tier table + `LeaseSettingsResolver` description. No semantic change — formalises what was implicit. |
| 2026-05-31 | **Detail-locking pass (D1–D7 + naming + first-payment shape).** Major changes: (a) `payment_anchor` renamed to **`billing_basis`** (industry term, accounting/SaaS standard); (b) all cadence-related fields nested under a new **`payment_profile`** umbrella sub-object — consumers now take one struct argument instead of five (`payment_profile.basis`, `.frequency`, `.due_day`, `.due_day_overflow`, `.first_payment`); (c) added cadence `quadrimonthly` (every 4 months) for future-proofing; (d) introduced **`fee_catalog`** at tenant level — i18n-aware fee definitions with `code`, `translations`, `default_amount`, `default_kind`; leases reference fees by `code` only, with locale-aware label resolution at render time; (e) `prepaid_rent_months` default is now **cadence-derived** (1/2/3/4/6/12 matching the frequency) unless explicitly overridden; (f) new table **`rental.lease_first_payments`** (1:1 with leases) for the first-payment lifecycle (`pending_collection | collected | waived`), with RLS via `app.current_tenant()` + `FORCE` per project convention; (g) lease activation is **gated** on first-payment being `collected` or `waived`; (h) migration runbook **simplified** — since data will be cleared + re-imported, no per-lease `arrears` pinning is needed (D4); (i) import CSV references fees by **catalog code** rather than embedded strings; (j) `due_day_overflow` is **tenant-level only** (not per-lease) per D7; (k) per-lease "Regenerate schedule" action ships **preview-only** in v1 (D6); (l) **JIT rent scheduling** added to Out of Scope as a separate post-cadence-ship follow-up proposal. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft — design stage, locking decisions before implementation. No code changes yet."). Evidence: `FirstPaymentConfig` (`payment_profile.go:79`) + cadences (`lease_terms.go:14`) + activation gate; migrations `20260531170902…`, `20260601064416…`. Tracked in docs/BACKLOG.md §C. |

---

## Three agency asks (verbatim, lightly paraphrased)

1. **Payment-billing basis.** *"We have renters with two different payment deadlines on the 5th of each month. One is **advance** on the 5th for the current month, the other is **arrears** for the previous month. This is agency-specific and should be configurable. How can this be captured and integrated in import?"*

   - **advance** (pre-paid): rent for May is due on May 5th.
   - **arrears** (post-paid): rent for May is due on June 5th.
   - The day-of-month itself (1, 5, 10, 15…) varies across Ivorian agencies and must be a knob.
   - Must flow through all three lease import processors.

2. **Non-monthly cadences.** *"Not all renters are on monthly. Some are quarterly or every 2 months. We need to capture that and properly schedule the payment."*

   - Existing `PaymentFrequency` enum holds `monthly | quarterly | annually` (`internal/modules/rental/domain/lease_terms.go:13-19`).
   - Need at minimum: add `bimonthly` (every 2 months). Likely add `semi_annually` for completeness. `custom_interval_months` is flagged but recommended out-of-scope for v1.
   - Cadence interacts with the anchor: a quarterly lease "advance" pays for Q3 on July 5; "arrears" pays for Q3 on October 5.

3. **First-payment composition (Côte d'Ivoire convention).** *"The first payment is special and includes 2 months of security deposit, 2 months of rent in advance, and some fees. The next subsequent payment is on the third month for a monthly renter."*

   - First payment bundles: N months deposit (typically 2) + M months rent advance (typically 2) + agency/inventory/commission fees (each a named line item).
   - After a first payment with M months of prepaid rent, the next scheduled rent payment is offset by M months (since M were prepaid).
   - All three components (deposit-months, prepaid-rent-months, fee set) are tenant-configurable with per-lease overrides — a premium owner may waive deposit; a commercial lease may want 3 months deposit; a long-term renter may negotiate fee waivers.

---

## Problem statement — current behaviour and where it bites

### What the data model holds today

- **`rental.leases.terms` JSONB → `LeaseTerms`** (`internal/modules/rental/domain/lease_terms.go:141-188`) holds `PaymentDay int (1-31)`, `PaymentFrequency` (monthly/quarterly/annually), `GracePeriodDays`, `LateFeePercentage`. Defaults from `NewLeaseTerms()` are `PaymentDay=1`, `PaymentFrequency=monthly`, `GracePeriodDays=3`.
- **`rental.leases.security_deposit JSONB`** holds a single `Money` value — one number, no "how many months" semantics. The deposit-months calculation lives entirely in the operator's head.
- **`rental.leases.rental_conditions.fees`** (`RentalFees`) supports `one_time_fees` and `recurring_fees`. The one-time fees are appropriate for first-payment fees (agency fee, inventory fee, key deposit) but there's no flag distinguishing "include in first payment" from "include in some other initial billing event" — today they all go on the lease but the schedule generator does not bundle them into a first invoice.
- **`tenant_settings.accounting`** (`internal/modules/tenant/domain/tenant.go:105-112`) currently holds exactly one knob: `OwnerStatementAttributionMode`. That field is the precedent we extend.

### Hard-coded assumptions baked into today's code

| Site | Assumption |
|------|------------|
| `LeaseTerms.GetNextPaymentDate` (lease_terms.go:282-301) | Always advances by 1 month. No cadence awareness. |
| `LeaseService.generatePaymentSchedule` (lease_service.go:1115-1166) | Loops in 1-month increments (`currentDate.AddDate(0, 1, 0)`). Uses `PaymentDay` of the current month. No notion of anchor — implicitly "arrears" because the due-day falls **within** the period being paid for. |
| `LeaseService.PreviewPaymentSchedule` (lease_service.go:1050-1105) | Twin of the above. Same monthly hard-coding. |
| `dueDateForMonthUTC` (invoice_preview_service.go:55-66) | Computes a single month's due date, monthly assumption. Clamps `paymentDay > lastDayOfMonth` down to last-day-of-month. |
| `RentalFees.CalculateMonthlyRecurringFees` (lease_terms.go:104-112) | Iterates recurring fees, only includes `RecurringFrequencyMonthly`. Quarterly/annual recurring fees exist in the domain but are silently ignored in monthly-rent totals. |
| Import processors (all three) | `payment_day` column validated against `1..28` (deliberately conservative). `payment_frequency` is **not exposed as a column** at all — every imported lease is monthly. |
| Reminder service (`reminder_service.go`) | `RentDueReminderDays` is "days before due_date"; works for any cadence but cannot distinguish "5 days before end of period" from "5 days before next due date" — fine for arrears, ambiguous for advance. |

### Concrete operator pain (today)

1. **Manual back-dating after import.** Operator imports a lease with `payment_day=5`, lease starts mid-month. Schedule generator emits a row for the 5th of the *current* month (which has already passed). Operator has to either delete that row or back-date a fake payment so the renter's outstanding balance doesn't include a month already paid.

2. **Quarterly leases imported as monthly.** Agencies running quarterly leases manually delete two of every three generated rows so the renter only sees the right ones. When they forget, the renter portal shows three "pending" rows for one quarter and the dunning email goes out twice a month for "missed" rent.

3. **First-payment chaos.** Operator creates a lease, generator emits monthly rent rows starting month 1. Operator then manually creates: (a) a one-time payment for 2 months deposit, (b) a one-time payment for "advance rent" (lump-sum, no period tagged), (c) an agency-fee payment. Three of these rows are orphaned from the schedule — they show up in the financial reports under "Other" and do not roll up into owner statements correctly. The "next scheduled rent" row for month 3 is generated by the system but the rows for months 1 and 2 still exist as unpaid, causing artificial overdue notices.

4. **Off-by-one statements.** Owner statement aggregator (`internal/modules/owner/application/services/aggregator/owner_statement_aggregator.go`) reads `paid_date` (or `due_date` fallback) to attribute payments to a period. For "advance" renters this attribution is wrong by one month — May's rent (paid May 5) is attributed to May, but the renter is paying for May, which is fine; for "arrears" renters paying May rent on June 5, the payment lands in June's statement but the rent **covers** May. Today the system doesn't model this distinction and the agency manually fixes statements before sending them to owners.

5. **Late-fee starts too early on bimonthly leases.** Operators have set up bimonthly leases as "monthly with double rent every other month" — when month 2 has no payment due, the system still flags it overdue and emails the renter.

---

## Common foundation — settings shape and override mechanism

All three concerns share the same machinery: a **three-tier default resolution** producing an "effective config" at read time. Each leaf field is resolved bottom-up — lease override → tenant override → platform default — taking the first non-null value.

### Three-tier default resolution (precedent: lease numbering)

The pattern mirrors how `LeaseNumberingService` already handles defaults today:

| Tier | Lease numbering (existing precedent) | This proposal |
|---|---|---|
| **Platform default** | Hard-coded in `LeaseNumberingService` (`{prefix}-{YYYYMMDD}-{seq}`, padding 5). Used when no tenant scheme exists. | Hard-coded constants in a new `lease_defaults.go`: `frequency=monthly`, `anchor=advance`, `due_day=1`, `deposit_months=0`, `prepaid_rent_months=0`, no fees. |
| **Tenant override** | `rental.lease_numbering_schemes` row per tenant, edited via `Settings → Lease Numbering`. | `tenant.organizations.settings.lease_defaults` JSONB sub-object, edited via `Settings → Accounting → Lease Defaults` (new sub-section of the existing accounting-settings page from F6/F9). |
| **Lease override** | Not applicable — every lease in a tenant shares the tenant's scheme. | `lease.settings JSONB` per-lease, edited via the new "Payment terms" tab on the lease detail page. |

A single resolver — `LeaseSettingsResolver.Resolve(ctx, tenantID, leaseID) → EffectiveLeaseSettings` — walks the three tiers and produces the merged object. Every downstream consumer (schedule generator, statement aggregator, late-fee computer, reminders, import processors) calls the resolver rather than reading any individual layer directly. This keeps the merge logic in one place and prevents partial-resolution bugs.

The resolver is also the only thing that knows the platform defaults. Renaming or re-defaulting a platform value is a one-file change; no downstream consumer needs updating.

### Where the tenant defaults live

Introduce a new sibling `LeaseDefaults` under `TenantSettings`. Keep `Accounting` strictly for owner-side accounting policy (attribution mode, future audit toggles); put lease-side defaults under their own sub-object. Rationale: the lease-defaults section is read by the lease lifecycle (schedule generation, import, lease UI) — coupling it to `Accounting` would force every lease-creation code path to load owner-side settings it does not care about, and vice versa for the owner statement aggregator. Two separate sub-objects keep the read paths clean.

Inside `LeaseDefaults`, all cadence-related fields nest under a single **`payment_profile`** umbrella. This makes consumers (schedule generator, statement aggregator, reminder service, late-fee computer, import processor, UI) take one struct argument instead of five disconnected fields. The `fee_catalog` lives as a sibling of `payment_profile` because leases reference catalog entries by code rather than overriding them.

```jsonc
// tenant_settings JSONB (new fields shown alongside existing for context)
{
  "allow_self_registration": false,
  "currency": "XOF",
  // ...
  "accounting": {
    "owner_statement_attribution_mode": "clearance"     // existing
  },
  "lease_defaults": {                                    // NEW
    "payment_profile": {
      "basis": "advance",                                // advance | arrears
      "frequency": "monthly",                            // monthly | bimonthly | quarterly | quadrimonthly | semi_annually | annually
      "due_day": 5,                                      // int 1..31
      "due_day_overflow": "roll_back",                   // roll_back | roll_forward (tenant-level only — not per-lease)
      "first_payment": {
        "deposit_months": 2,
        // prepaid_rent_months defaults to the cadence's month-count
        // (monthly→1, bimonthly→2, quarterly→3, quadrimonthly→4,
        // semi_annually→6, annually→12) unless explicitly set here.
        "prepaid_rent_months": 2,
        "fee_codes": ["agency_fee", "inventory_fee"]    // references fee_catalog entries by code
      }
    },
    "fee_catalog": [                                     // tenant-level — leases reference by code only
      {
        "code": "agency_fee",
        "translations": { "fr": "Frais d'agence", "en": "Agency fee" },
        "default_amount": { "amount": 50000, "currency": "XOF" },
        "default_kind": "fixed"                          // fixed | percent_of_monthly_rent
      },
      {
        "code": "inventory_fee",
        "translations": { "fr": "État des lieux", "en": "Inventory fee" },
        "default_amount": { "amount": 25000, "currency": "XOF" },
        "default_kind": "fixed"
      },
      {
        "code": "commission",
        "translations": { "fr": "Commission", "en": "Commission" },
        "default_amount": { "amount": 10000, "currency": "XOF" },  // 10% in basis points if kind=percent
        "default_kind": "percent_of_monthly_rent"
      }
    ]
  }
}
```

### Where the per-lease override lives

Add `settings JSONB` column to `rental.leases`. Shape mirrors `LeaseDefaults` but **only carries the delta** — fields not present inherit from tenant. Lease overrides are scoped to `payment_profile` only; the fee catalog is tenant-only (leases pick from it, they don't override entries).

```jsonc
// rental.leases.settings — sparse override; absent fields inherit
{
  "payment_profile": {
    "basis": "arrears",                  // override only this — everything else inherits
    "first_payment": {
      "deposit_months": 3                // override only deposit count
    }
  }
}
```

**Never duplicate the full shape on the lease.** The merge function below resolves the effective value at read time. Field-omission = inherit; v1 has no field where literal `null` is semantically different from omission.

### Effective-config merge

```
effective(profile.field) = lease.settings.payment_profile.field   if present
                         = tenant.lease_defaults.payment_profile.field   if present
                         = hard-coded library default              otherwise

effective(first_payment.fee_codes) →  resolved fees[] by joining tenant.lease_defaults.fee_catalog
                                       on code, applying snapshot defaults at lease-creation time
```

For nested objects inside `payment_profile` (`first_payment.*`), the merge is **shallow per leaf**: each individual leaf (`deposit_months`, `prepaid_rent_months`, `fee_codes`) is merged independently.

A single helper service `LeaseSettingsResolver.Resolve(ctx, tenantID, leaseID) → EffectiveLeaseSettings` reads tenant + lease and returns the fully-resolved value object. Consumers receive a typed `EffectiveLeaseSettings` and pass the embedded `PaymentProfile` struct to downstream services as a single argument:

```go
type EffectiveLeaseSettings struct {
    PaymentProfile PaymentProfile      // single struct — basis + frequency + due_day + overflow + first_payment
    FeeCatalog     []CatalogFee        // tenant-level catalog (resolved labels per locale)
}

// Downstream signature becomes one-arg, not five:
func (s *ScheduleGenerator) Generate(profile PaymentProfile, leaseStart time.Time) ([]ScheduledPayment, error)
```

This shape also means future additions (late-fee policy, grace-period days, partial-period proration) slot under `payment_profile.*` without bloating the root or changing downstream signatures.

### Cross-cutting principle

> **Never duplicate values.** Tenant defaults live once in `tenant_settings`. Lease overrides hold only the delta. Render the effective config at read time via the resolver. No nightly job to copy tenant defaults into leases. No code path reads the lease setting without going through the resolver.

---

## Concern 1 — billing basis

### Data model

All three fields live under `payment_profile` in the umbrella:

| Field | Path | Type | Default | Allowed values | Notes |
|-------|------|------|---------|----------------|-------|
| `basis` | `payment_profile.basis` | enum string | `advance` (per Q1) | `advance`, `arrears` | Tenant default + lease override |
| `due_day` | `payment_profile.due_day` | int | `1` (matches today's default) | 1..31 | Resolver maps the legacy `LeaseTerms.PaymentDay` field into `payment_profile.due_day` unless an override is present. |
| `due_day_overflow` | `payment_profile.due_day_overflow` | enum string | `roll_back` (matches today's `GetNextPaymentDate` behaviour at lease_terms.go:294-298) | `roll_back`, `roll_forward` | **Tenant-level only** — not per-lease per D7 decision. Edge case for due_day=31 in February: `roll_back` → Feb-28/29, `roll_forward` → Mar-1. |

### Semantics

For period `P` (a month, a quarter, a 2-month block — whichever the cadence dictates):

- **advance:** due date = first calendar day of `P` rolled forward to `due_day` (with overflow policy if needed).
- **arrears:** due date = first calendar day of the **month immediately following** the last month of `P`, rolled to `due_day`.

Examples (monthly cadence, due_day=5):

| Period covered | advance | arrears |
|----------------|--------------------|-------------------|
| May 2026 | 2026-05-05 | 2026-06-05 |
| June 2026 | 2026-06-05 | 2026-07-05 |

Examples (quarterly cadence, due_day=15, first quarter = Apr/May/Jun for a lease starting Apr 1):

| Period covered | advance | arrears |
|----------------|--------------------|-------------------|
| 2026 Q (Apr-Jun) | 2026-04-15 | 2026-07-15 |
| 2026 Q (Jul-Sep) | 2026-07-15 | 2026-10-15 |

### Backward compatibility

**Per Q1 + D4 decisions:** the new tenant default is `advance` for all tenants. Since existing production data will be cleared and re-imported as part of the rollout, no per-lease "pin to arrears" step is needed — every lease comes back with the new defaults baked in (or with explicit overrides set during re-import). The migration runbook simplifies to: write the new tenant `lease_defaults.payment_profile` block, clear existing rental schedules, run the import.

### Import column

| Column | Allowed values | Default | Notes |
|--------|----------------|---------|-------|
| `billing_basis` | `advance \| arrears` | inherit tenant | New optional column on all three processors |
| `payment_due_day` | int 1..31 | inherit tenant (or existing `payment_day` column for backwards compat) | Today's import column is named `payment_day`; keep that name for backward compat, but recognise `payment_due_day` as an alias. The existing 1..28 validation tightens to 1..31 with overflow-policy handling. |

---

## Concern 2 — non-monthly cadences

### Data model

Extend `PaymentFrequency` (rental/domain/lease_terms.go:13-19) with three new values: `bimonthly`, `quadrimonthly`, `semi_annually`:

```go
const (
    PaymentFrequencyMonthly        PaymentFrequency = "monthly"        // existing
    PaymentFrequencyBimonthly      PaymentFrequency = "bimonthly"      // NEW — every 2 months
    PaymentFrequencyQuarterly      PaymentFrequency = "quarterly"      // existing
    PaymentFrequencyQuadrimonthly  PaymentFrequency = "quadrimonthly"  // NEW — every 4 months (rare; future-proofing)
    PaymentFrequencySemiAnnually   PaymentFrequency = "semi_annually"  // NEW — every 6 months
    PaymentFrequencyAnnually       PaymentFrequency = "annually"       // existing
)
```

`custom_interval_months` (an arbitrary integer N) remains **explicitly out-of-scope for v1**. The six named cadences cover every real-world request the team has heard.

### Cadence-aware period arithmetic

| Cadence | Months per period | Next-period offset |
|---------|-------------------|---------------------|
| monthly | 1 | +1 month |
| bimonthly | 2 | +2 months |
| quarterly | 3 | +3 months |
| quadrimonthly | 4 | +4 months |
| semi_annually | 6 | +6 months |
| annually | 12 | +12 months |

### Period alignment (bimonthly + quarterly)

**Decision (Q5, 2026-05-30):** **lease-start-aligned for all non-monthly cadences** (bimonthly, quarterly, semi-annually). The first period starts on `lease.start_date` and subsequent periods advance by the cadence's month count, irrespective of civic calendar quarter.

Single consistent rule across the board — easier for operators to reason about, and statement period boundaries follow each lease's anniversary cleanly. Trade-off accepted: a quarterly lease starting mid-February will have its statement periods at Feb-Apr / May-Jul / Aug-Oct / Nov-Jan, not aligned to civic Q1/Q2/Q3/Q4. Monthly and annual are unambiguous either way.

### Backward compatibility

All existing leases stay `monthly` (the existing default). The two new enum values are additive — existing serialised values still parse. The schedule generator's monthly hard-coding (`currentDate.AddDate(0, 1, 0)`) becomes `currentDate.AddDate(0, periodMonths, 0)` where `periodMonths` comes from the effective cadence.

### Import column

| Column | Allowed values | Default | Notes |
|--------|----------------|---------|-------|
| `payment_frequency` | `monthly \| bimonthly \| quarterly \| quadrimonthly \| semi_annually \| annually` | inherit tenant (which defaults `monthly`) | New optional column on all three processors. Validation: must be one of the six named values. |

---

## Concern 3 — first-payment composition

### Tenant-level Fee Catalog (i18n-aware)

Fees are defined **once per tenant** in `tenant_settings.lease_defaults.fee_catalog[]` (shape shown in §Common foundation). Each entry has a stable `code`, locale-keyed `translations`, a `default_amount`, and a `default_kind`. Leases reference fees **by `code` only** — they never embed translation strings or amounts in their settings. Snapshot resolution at lease-creation time joins the catalog and persists the resolved labels + amounts into the lease's `first_payment_snapshot` so subsequent catalog edits don't mutate signed-contract terms.

Receipt, invoice, statement and dashboard renderers look up the renter's locale and pick the right translation; missing-locale fallback chain is `renter.preferred_language → agency.default_language → code (literal)`.

### First-payment data on the lease

The first-payment configuration on `payment_profile` carries **three knobs and one reference list**:

```jsonc
{
  "payment_profile": {
    "first_payment": {
      "deposit_months": 2,                // int — overrides the cadence-derived default
      "prepaid_rent_months": null,        // null/omitted → derived from cadence (see below)
      "fee_codes": ["agency_fee", "inventory_fee"]   // references catalog entries; ordered
    }
  }
}
```

**Cadence-matched `prepaid_rent_months` default**: when `prepaid_rent_months` is omitted (or `null`), the resolver derives it from the effective `payment_profile.frequency`:

| Cadence | Derived `prepaid_rent_months` default |
|---------|---------------------------------------|
| monthly | 1 |
| bimonthly | 2 |
| quarterly | 3 |
| quadrimonthly | 4 |
| semi_annually | 6 |
| annually | 12 |

Rationale: prepaying one full cadence period matches every operator's mental model ("the renter pays one period upfront, then the recurring schedule starts the period after"). Tenants can override at the tenant level (e.g. CI monthly tenants override to `2` to match their convention); individual leases can override further.

### Fee `kind` values

| kind | Required catalog fields | Computed amount at snapshot time |
|------|-------------------------|----------------------------------|
| `fixed` | `default_amount: Money` | `default_amount` |
| `percent_of_monthly_rent` | `default_amount: Money` where amount holds the basis points (10000 = 100%) | `lease.monthly_rent * default_amount.amount / 10000` |

Two `kind`s cover every documented use case for v1. `percent_of_deposit`, `percent_of_lease_value`, formula strings are out-of-scope.

### First-payment total

```
first_payment_total = (deposit_months * monthly_rent)
                    + (prepaid_rent_months_resolved * monthly_rent)
                    + Σ resolved fees (each computed per `kind` against monthly_rent at creation time)
```

### Where the first payment lives — `rental.lease_first_payments` table

**Per D3 decision**, the first payment is a **standalone aggregate** in its own table (1:1 with `rental.leases`), not a row in the recurring rent schedule. This separates the one-time onboarding artefact from the recurring stream and gives the operator a clear "Has the first payment been collected?" gate before the lease can go active.

```sql
CREATE TABLE rental.lease_first_payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenant.organizations(id),
    lease_id            UUID NOT NULL UNIQUE REFERENCES rental.leases(id) ON DELETE CASCADE,
    snapshot            JSONB NOT NULL,                                -- resolved deposit_months, prepaid_rent_months, fees[] (labels+amounts), monthly_rent, currency
    total_amount        JSONB NOT NULL,                                -- {amount, currency} — sum from snapshot, frozen
    status              VARCHAR(32) NOT NULL DEFAULT 'pending_collection',
                                                                       -- pending_collection | collected | waived
    collected_at        TIMESTAMPTZ,
    collected_by        UUID,
    payment_method      VARCHAR(32),                                   -- cash | bank_transfer | mobile_money | check | other (free-form per existing PaymentMethod enum)
    payment_reference   TEXT,                                          -- bank ref, cheque number, etc.
    notes               TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    version             INT NOT NULL DEFAULT 1,

    CHECK (status IN ('pending_collection', 'collected', 'waived')),
    CHECK ((status != 'collected') OR (collected_at IS NOT NULL AND collected_by IS NOT NULL AND payment_method IS NOT NULL))
);

CREATE INDEX idx_lease_first_payments_tenant_status
    ON rental.lease_first_payments(tenant_id, status)
    WHERE status = 'pending_collection';

-- RLS — project convention (app.current_tenant() helper + FORCE)
ALTER TABLE rental.lease_first_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_first_payments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rental.lease_first_payments
    USING (tenant_id = app.current_tenant());
```

The RLS inventory doc (`docs/implementation/security/dynamic-credentials/rls-table-inventory.md`) gets a new revision row when the migration lands.

**Lifecycle gate**: a lease cannot transition to `active` while its `lease_first_payments` row is in `pending_collection`. The transition validator reads the first-payment status before approving lease activation. `waived` is an explicit operator action (premium owner, side deal) and is treated as equivalent to `collected` for the purposes of lease activation.

**Why a snapshot column instead of normalised columns**: the snapshot is frozen and read together as a unit (template renderer, audit replay, operator review). Normalising would force a JOIN against the catalog table — which may have moved on since lease creation — defeating the snapshot purpose.

### Statement attribution for prepaid months

The prepaid rent baked into the first payment is attributed to the months it **covers**, not to the lease-creation date. The owner-statement aggregator reads the snapshot's `prepaid_rent_months` and `monthly_rent` and emits one synthetic recovered-rent row per covered month (months 1..prepaid_rent_months from `lease.start_date`). This way monthly owner statements for months 1 and 2 of an Ivorian lease still show the correct collected amount even though the cash arrived on lease-creation day.

### Import column

| Column | Format | Default | Notes |
|--------|--------|---------|-------|
| `deposit_months` | int | inherit tenant | Overrides the computed deposit. If both `security_deposit` (existing column, raw money) and `deposit_months` (new) are set, **`deposit_months` wins** and `security_deposit` is recomputed; the import emits a warning row. |
| `prepaid_rent_months` | int (or empty) | empty → cadence-derived default | Explicit `0` is a real value (waived prepaid). Empty/missing falls through to cadence default. |
| `first_payment_fees` | pipe-separated **catalog codes** (e.g., `agency_fee\|inventory_fee\|commission`) | inherit tenant | Wholesale-replaces the tenant's fee_codes list for this lease. Empty string = no first-payment fees (explicit removal). Field absent = inherit tenant. Codes must exist in the tenant's `fee_catalog` at import time — unknown codes fail the row with i18n-aware error messages. |

Imports use catalog codes only — translation strings and amounts come from the catalog. This keeps cells short and prevents typos in fee names.

### Schedule generation impact (worked examples)

**Example 1 — Monthly + advance + due_day=5 + 2mo deposit + 2mo prepaid + agency_fee 50k**

Lease start: 2026-04-15. Monthly rent: 200,000 XOF.

| Event | Date | Components | Total |
|-------|------|------------|-------|
| First payment (single bundled row, status=pending) | 2026-04-15 (lease start, or due_day if before start) | 2mo deposit (400k) + 2mo prepaid rent (Apr+May = 400k) + agency fee (50k) | 850,000 XOF |
| Scheduled rent (June) | 2026-06-05 | Monthly rent | 200,000 XOF |
| Scheduled rent (July) | 2026-07-05 | Monthly rent | 200,000 XOF |
| … | … | … | … |

Note: April and May rent rows are **not** emitted as separate schedule rows — they're embedded in the prepaid portion of the first payment. The renter portal shows them as "paid (prepaid in first invoice)".

**Example 2 — Quarterly + arrears + due_day=15 + 1mo deposit + 0mo prepaid**

Lease start: 2026-04-01. Monthly rent: 300,000 XOF. Quarterly period = 3 months × 300,000 = 900,000.

| Event | Date | Components | Total |
|-------|------|------------|-------|
| First payment | 2026-04-01 | 1mo deposit | 300,000 XOF |
| Scheduled rent (Q2: Apr-Jun, arrears) | 2026-07-15 | Quarterly rent | 900,000 XOF |
| Scheduled rent (Q3: Jul-Sep) | 2026-10-15 | Quarterly rent | 900,000 XOF |

**Example 3 — Bimonthly + advance + due_day=1 + 2mo deposit + 0mo prepaid**

Lease start: 2026-04-10. Monthly rent: 150,000. Bimonthly period = 300,000.

| Event | Date | Components | Total |
|-------|------|------------|-------|
| First payment | 2026-04-10 | 2mo deposit | 300,000 XOF |
| Scheduled rent (Apr-May) | 2026-04-10 (or 2026-04-01 rolled forward to lease start) | Bimonthly rent | 300,000 XOF |
| Scheduled rent (Jun-Jul) | 2026-06-01 | Bimonthly rent | 300,000 XOF |
| Scheduled rent (Aug-Sep) | 2026-08-01 | Bimonthly rent | 300,000 XOF |

Note: per Q6 decision, the first payment is collected at lease-creation time as a precondition (not as the first row of the recurring schedule). The schedule's first row is therefore the row following the prepaid-rent months — no overlap with the first-payment record is possible. The "two-rows vs merge" ambiguity from earlier drafts no longer applies.

---

## Derived schedule function — `EffectiveSchedule.NextDueDate`

A single function consumed by every code path that asks "when is the next payment due?". Located in `internal/modules/rental/domain/effective_schedule.go` (new file).

```go
// Pseudo-signature; real implementation belongs to the resolver service.
func NextDueDate(
    cadence  PaymentFrequency,
    anchor   PaymentAnchor,       // advance | arrears
    dueDay   int,                 // 1..31
    overflow OverflowPolicy,      // last_day_of_month | first_day_of_next_month
    leaseStart time.Time,
    fromDate time.Time,           // compute next due-date strictly after this
) time.Time
```

Callers:

| Caller | Today | After |
|--------|-------|-------|
| `LeaseService.generatePaymentSchedule` | hardcoded monthly + `PaymentDay` | calls `NextDueDate` in a loop |
| `LeaseService.PreviewPaymentSchedule` | same hardcoded loop | same call |
| `LeaseTerms.GetNextPaymentDate` | monthly only | becomes a thin wrapper around `NextDueDate` (deprecated; kept for now for binary-compatible callers) |
| `dueDateForMonthUTC` (invoice_preview_service.go) | single-month due date | replaced by `NextDueDate` |
| Reminder service | reads `payment.due_date` (already computed) | unchanged — reads the stored due date |
| Owner statement aggregator | reads `paid_date` / `due_date` | reads the **anchor** to determine *which period* a payment covers (see Reporting section below) |
| Late-fee computation | `dueDate + grace_period < today` | unchanged — relies on stored due date, which `NextDueDate` produced |

Test matrix for `NextDueDate` covers all 5 cadences × 2 anchors × edge days (1, 28, 30, 31) × two overflow policies × cross-year boundaries × leap years (Feb 29).

---

## Import integration

Each of the three processors (`LeaseImportProcessor`, `LeaseOnboardingImportProcessor`, `LegacyComboImportProcessor` — see `internal/modules/import/infrastructure/processors/`) gains the same set of new optional columns. The processors share no helper code today; each will need its own validation+mapping code, but the input column names and semantics are identical so docs/templates can be unified.

### New columns (all optional)

| Column | Type | Validation | Notes |
|--------|------|------------|-------|
| `billing_basis` | string | one of `advance`, `arrears` | new |
| `payment_due_day` | int | 1..31 (overflow handled by tenant policy) | alias for existing `payment_day`; widen validation from `1..28` to `1..31` |
| `payment_frequency` | string | one of `monthly`, `bimonthly`, `quarterly`, `quadrimonthly`, `semi_annually`, `annually` | new — today not exposed |
| `deposit_months` | int | ≥ 0 | new — overrides `security_deposit` if both present |
| `prepaid_rent_months` | int (or empty) | empty → cadence-derived default (matches `payment_frequency`); explicit `0` = waived | new |
| `first_payment_fees` | string | pipe-separated **catalog codes** (e.g., `agency_fee\|inventory_fee\|commission`) | new — codes must exist in tenant's `fee_catalog`; unknown codes fail the row with i18n-aware error messages |

### Defaulting

Every new column is optional. Blank cell → inherit tenant default → inherit platform default (`monthly`, `advance`, `payment_due_day=1`, `deposit_months=0`, `prepaid_rent_months` cadence-derived, no first-payment fees). This preserves existing import behaviour exactly: old CSVs with no new columns import identically to today (with the one exception that the new `advance` tenant default applies — see "Migration" below).

### Conflicting columns

When both `security_deposit` (raw Money, existing) and `deposit_months` (new) are set, `deposit_months * monthly_rent` wins and an `ImportWarning` row is emitted: `"deposit_months overrides security_deposit; computed value 400000 XOF (2 × monthly_rent)"`. The same convention applies to any future field that has both raw and derived inputs.

### Sample-data updates

`SampleData []map[string]string` in each processor's `GetTemplate()` gains the new columns with concrete values (`billing_basis: "advance"`, `payment_frequency: "monthly"`, `deposit_months: "2"`, `prepaid_rent_months: "2"`, `first_payment_fees: "agency_fee|inventory_fee"`) so the downloaded sample CSV demonstrates the feature. The Fee Catalog itself ships pre-seeded with `agency_fee`, `inventory_fee`, and `commission` entries (FR + EN translations) for new tenants; operators can edit / add via the Tenant Settings UI.

### i18n during import

Import error and warning messages are i18n-aware: row-level errors render in the importing operator's locale (currently FR or EN, expandable). Catalog code lookups that miss return a localised `"Fee code 'foo' not found in catalog. Add it via Settings → Lease Defaults → Fees, or use one of: [list]"` message — never a bare code dump. This is consistent with the existing import-processor pattern (memory: `feedback_backend_error_codes_not_i18n` — codes returned from BE, FE localises).

### Migration of existing imported leases

**Per D4 decision:** since the rollout includes a full data clear + re-import, no per-lease `billing_basis = 'arrears'` pinning is needed. Every existing lease is dropped and re-imported with the new defaults baked in (or with explicit overrides set during re-import). The migration runbook reduces to: ① write the new `tenant_settings.lease_defaults` block including the seeded `fee_catalog`; ② clear `rental.leases` + `rental.rent_payments` + `rental.lease_first_payments` rows for affected tenants; ③ run the re-import via the operator UI.

Tenant-default changes **after** rollout still apply only to newly-created leases (per Q2). The per-lease "Regenerate schedule" action (D6 — preview-only in v1) is the operator's tool for opting an existing lease into a changed default.

---

## Admin UI exposure

Two surface changes; neither is a redesign.

### Tenant settings — new "Lease defaults" sub-section

Extends the existing **Accounting Settings** page (the one shipped with F6/F9 attribution-mode work). New collapsible card below the existing Attribution-Mode card:

```
┌─ Lease defaults ──────────────────────────────────────────────────────┐
│ Payment terms                                                          │
│   Anchor       ◉ Advance   ○ Arrears              │
│   Due day      [ 5 ]   (1-31)                                          │
│   Overflow     ◉ Last day of month   ○ First day of next month         │
│   Cadence      ▾ Monthly                                               │
│                                                                        │
│ First payment composition                                              │
│   Deposit          [ 2 ] months of rent                                │
│   Prepaid rent     [ 2 ] months                                        │
│   Fees:                                                                │
│     • agency_fee       50,000 XOF (fixed)              [✏] [×]        │
│     • inventory_fee    25,000 XOF (fixed)              [✏] [×]        │
│     • commission       100% of monthly rent (percent)  [✏] [×]        │
│     [ + Add fee ]                                                      │
│                                                                        │
│                                                  [ Save defaults ]     │
└────────────────────────────────────────────────────────────────────────┘
```

API: `PATCH /api/v1/tenants/current/accounting-settings` (existing endpoint) gains a sibling `PATCH /api/v1/tenants/current/lease-defaults`. The handler validates and persists into the new `lease_defaults` sub-object of `tenant_settings`.

### Per-lease override — new "Payment terms" tab on the Lease detail page

Adds one tab to the existing lease detail page. Field labels mirror tenant settings; each field defaults to a greyed-out `(default: 5)` placeholder pulled from the tenant config. Edit button per field unlocks the input; the explicit value is then stored as the lease override.

```
┌─ Lease #L-2026-0142 ─ Payment terms ─────────────────────────────────────┐
│  Payment terms       (effective values — overrides shown in bold)         │
│                                                                           │
│   Anchor       Advance  (default)                  [ Edit ]    │
│   Due day      5  (default)                                   [ Edit ]    │
│   Cadence      Monthly  (default)                             [ Edit ]    │
│   Overflow     Last day of month  (default)                   [ Edit ]    │
│                                                                           │
│  First payment composition                                                │
│   Deposit          **3 months** (lease override)              [ Edit ]    │
│   Prepaid rent     2 months  (default)                        [ Edit ]    │
│   Fees:                                                                   │
│     • agency_fee       50,000 XOF (fixed)  — inherited                    │
│     • inventory_fee    25,000 XOF (fixed)  — inherited                    │
│     • commission       100% of monthly rent — inherited                   │
│     [ Override fee schedule for this lease ]                              │
│                                                                           │
│  ⚠ Changing these values does NOT regenerate the existing schedule.       │
│     Use [ Regenerate schedule ] (in Actions menu) to apply.               │
└───────────────────────────────────────────────────────────────────────────┘
```

API: `PATCH /api/v1/leases/:id` already accepts arbitrary lease updates; extend the payload to accept the new `settings` object. Validation reuses the same logic as the tenant endpoint.

The "Regenerate schedule" action is a separate, deliberate operator click — it must not happen implicitly on field edit, because it deletes pending `rent_payment` rows and rebuilds them, which is destructive if any payments have been collected against them.

### What this proposal explicitly does NOT change in the UI

- The main lease-creation form. New fields surface only on the dedicated "Payment terms" tab on the **detail** page (post-creation editing), not on creation. Creation uses tenant defaults; operators wanting overrides edit after the fact. This is deliberate — keeps the lease-creation form short and predictable.
- The existing security-deposit input field. Stays as-is on the lease form. When `deposit_months` is set, the input becomes a read-only display of the computed value, with a tooltip explaining the source.

---

## Forward-schedule generation — behaviour summary

The schedule generator (`LeaseService.generatePaymentSchedule` and its preview twin) refactors to:

1. Resolve effective settings via `LeaseSettingsResolver.Resolve(lease, tenant)`.
2. If `first_payment.deposit_months > 0` or `first_payment.prepaid_rent_months > 0` or `first_payment.fees` is non-empty → emit the first-payment row at `lease.start_date` (or `payment_due_day` of start month if before, or rolled forward per the anchor rules).
3. Compute the "schedule cursor" — the date from which **regular** scheduled rent rows begin generating. If `prepaid_rent_months = M`, the cursor advances by `M × cadence_period_months` from lease start.
4. Loop from the cursor: for each period until `lease.end_date`, compute the due date via `EffectiveSchedule.NextDueDate(...)`. Emit one `RentPayment` row.
5. Dedupe (existing logic at lease_service.go:1138-1143): skip if a payment exists for the same `(lease_id, due_date)`.

The loop's monthly hard-coding (`currentDate.AddDate(0, 1, 0)`) becomes `currentDate.AddDate(0, periodMonths, 0)` driven by cadence.

---

## Backwards compatibility

- All new fields are optional at the column level (NULL → inherit tenant default). Existing tenants get the new platform defaults: `frequency=monthly`, **`basis=advance`** (per Q1), `due_day=1`, `due_day_overflow=roll_back`, `deposit_months=0`, `prepaid_rent_months=null` (cadence-derived → 1 for monthly), no first-payment fees.
- **Per D4**, the rollout includes a full data clear + re-import for the existing affected tenants — every lease comes back with the new defaults baked in (or with explicit overrides set during re-import). No per-lease `arrears` pinning workaround is needed. Per Q2, any **post-rollout** tenant-default changes still apply only to newly-created leases; in-flight schedules are unchanged.
- Existing imports continue working without modification — all new columns are optional. Old CSVs imported post-rollout produce leases with the new `advance` default applied (since the old CSVs don't carry a `billing_basis` column, the lease inherits the tenant default).
- Leases get no `settings` JSONB value (null) until an operator explicitly overrides a field, so the resolver returns tenant defaults for every leaf. The UI shows `(default)` next to every inherited field on the Payment Terms tab; operators can opt to override per-lease.
- The legacy `LeaseTerms.PaymentDay int` field stays in the JSON shape and the database for backward compatibility. The resolver maps it to the effective `payment_profile.due_day` if no override is present.
- The existing `PaymentFrequency` enum values (`monthly`, `quarterly`, `annually`) keep their semantics; the three new values (`bimonthly`, `quadrimonthly`, `semi_annually`) are additive.
- The `LeaseTerms.GetNextPaymentDate(fromDate time.Time)` function (lease_terms.go:282-301) becomes a deprecated thin wrapper around the new `EffectiveSchedule.NextDueDate(profile, fromDate)` with a hard-coded monthly+arrears profile for callers that don't supply context. Every in-tree caller will be migrated to pass the resolved `PaymentProfile`.

---

## Reporting + statement impact

### Owner statement aggregator

The aggregator (`internal/modules/owner/application/services/aggregator/owner_statement_aggregator.go`) currently uses payment dates (`paid_date` with `due_date` fallback) plus the per-tenant `OwnerStatementAttributionMode` (`clearance` / `deposit`) to decide which statement period a payment belongs to. With the billing basis added, the aggregator gains one more input:

- For `arrears` leases: the payment **covers** the period whose end-month is one before the due-month. A rent paid 2026-06-05 (due 2026-06-05) for May 2026 should appear on **May**'s statement, not June's.
- For `advance` leases: the payment **covers** the period whose start-month equals the due-month. A rent paid 2026-05-05 (due 2026-05-05) for May 2026 appears on May's statement. This matches today's behaviour.

Implementation note: the aggregator already reads from `OwnerStatementOptions{AttributionMode}` — extend with `LeaseAnchorResolver` (a callback or service that, given a `lease_id`, returns the effective anchor). The aggregator loads it once per period and uses it to compute `period_covered = due_date_to_period(due_date, anchor, cadence)`.

The interaction with the existing `OwnerStatementAttributionMode` (clearance vs deposit) is **orthogonal**: attribution mode says *when* a payment is recognised (cleared vs deposited); anchor says *what period it covers*. Both inputs are needed for arrears leases.

### Late-fee computation

Late fees today fire when `today > due_date + grace_period_days`. This logic is anchor-agnostic — it consumes the stored due-date, which `NextDueDate` produced correctly per the anchor. **No change** to late-fee math.

What does change: late fees on bimonthly/quarterly/etc. leases use the cadence-aware due-dates, so periods with no due date never produce false "overdue" flags. This fixes one of the operator-pain issues listed above.

### Reminder service

`ReminderConfig.RentDueReminderDays []int` is "N days before due date" — still correct, since due dates are now produced per the anchor. But "5 days before end of month" reminders (if any tenant configured one) become ambiguous for advance: end of which month — the covered month or the due-day's month? Recommend: the existing "days before due date" config is the supported model; pre-period reminders are a separate, post-MVP feature.

### Renter portal

The portal's "next payment" tile reads the next `RentPayment` row with `status=pending` and shows its `due_date`. This is unchanged. The portal **does** gain one new display: "for period X" — derived as `due_date_to_period(due_date, effective_anchor, effective_cadence)`. Today the portal shows "Monthly rent — due June 5" without specifying that it covers May. With the anchor explicit, this becomes "Monthly rent for May 2026 — due June 5".

---

## Decisions

All six originally-open questions are resolved (2026-05-30). Recorded here for traceability; affected design sections updated to match.

| # | Question | Decision | Implication |
|---|----------|----------|-------------|
| **Q1** | Default `billing_basis` for tenants | **`advance`** for all tenants (existing + new) | Existing tenants are backfilled to `advance` on the rollout migration; matches Ivorian operator practice. Owner-statement period attribution for existing renters shifts to advance semantics — flag prominently in the migration runbook so the agency can validate one cycle of statements after rollout. |
| **Q2** | Tenant-default changes — regenerate in-flight or new leases only? | **Only newly-created leases pick up tenant changes** | In-flight schedules are immutable from the tenant-default's perspective; operators wanting to apply a new default to an existing lease use the per-lease "Regenerate schedule" action explicitly. Drops the need for a bulk-regenerate background job. |
| **Q3** | First-payment composition — snapshot or live-derived? | **Snapshot on lease creation** | The resolved component list (deposit months, prepaid months, resolved fees with labels + amounts) is persisted into `rental.lease_first_payments.snapshot` JSONB at creation time. Subsequent catalog or tenant-default edits do not retroactively alter signed-contract terms. |
| **Q4** | First-payment fees — one-time or re-applied on renewal? | **One-time only** | No `apply_on_renewal` flag in v1. Renewals do not re-charge deposit, prepaid rent, or onboarding fees. If a tenant later asks for "re-charge agency fee on renewal", file as v2 follow-up. |
| **Q5** | Bimonthly + quarterly period alignment | **Lease-start-aligned for both** | Single consistent rule across non-monthly cadences — easier for operators to reason about. Overrides the agent's split recommendation. Statement period boundaries follow the lease's anniversary, not the civic calendar. |
| **Q6** | Overlap when first-payment date coincides with first scheduled rent due-date | **Cannot occur by construction** | The first payment is **collected at lease-creation time as a precondition**, before the recurring schedule starts. The recurring schedule's first rent due-date is `lease_start + prepaid_rent_months × cadence_interval` (rolled to the configured `payment_due_day`). With `prepaid_rent_months ≥ 1` (the CI norm) there is always a gap between the lease-creation first payment and the first scheduled rent row. When `prepaid_rent_months = 0` (some commercial leases), the recurring schedule's first row is still posted **on the next due date AFTER lease creation**, not on the same day. No overlap, no merge logic needed. |

### Knock-on design changes from Q6

The earlier draft modelled the first payment as **the first row** of the recurring schedule with `is_first_payment=true`. With Q6 resolved, that's wrong:

- The first payment is now a **standalone artefact** persisted at lease-creation time. Status begins at `pending_collection`; transitions to `collected` when the operator records receipt. The lease cannot be marked `active` until the first payment is `collected` (gate condition).
- The recurring schedule begins at `lease_start + prepaid_rent_months × cadence_interval`, rolled to the effective `payment_due_day`. With `prepaid_rent_months = 2` on a monthly cadence, the first scheduled rent row is for month 3.
- Statement attribution: the prepaid rent months baked into the first payment are attributed to the months they cover (months 1 and 2), not to the lease-creation date. The owner statement aggregator reads the snapshot's `prepaid_rent_months` and emits one synthetic recovered-rent row per covered month so monthly owner statements for months 1 and 2 still show the correct collected amount.
- Late-fee logic: the first payment is gated on lease activation; the recurring schedule's first row is the first one that can carry a late fee.

This is materially simpler than the earlier draft. Affected sections elsewhere in the doc (Concern 3 — first-payment composition; Forward-schedule generation; Reporting + statement impact) should be re-read with this framing in mind.

---

## Out of scope (deferred for v1)

- **`custom_interval_months`** — arbitrary N-month cadences. No concrete request; defer until one materialises.
- **Calendar overrides** (e.g., "5th of every month except December where it's the 20th"). Possible request from agencies that close for end-of-year; revisit if asked.
- **Per-fee `apply_on_renewal: bool`** — explicitly rejected per Q4 decision. First-payment fees are strictly one-time. Revisit only if a tenant later asks to re-charge agency fee on renewal.
- **Percent-of-deposit, percent-of-lease-value, formula strings** as fee `kind`s. `fixed` + `percent_of_monthly_rent` cover every documented use case.
- **Partial first-period billing** when lease starts mid-period on a cadence longer than monthly (e.g., quarterly lease starting in February — does the first quarter's rent prorate?). Worth modelling but adds significant complexity to schedule generation. Defer to a follow-up after the basic case ships.
- **Per-lease `regenerate schedule` write mode** — D6 ships v1 with **preview-only** mode (the operator sees the diff of what would change but cannot commit). Write-mode requires careful handling of in-flight rent payments tied to old rows and ships as a follow-up.
- **Bulk backfill of in-flight schedules** to the new `advance` default — moot since rollout includes a full data clear + re-import (per D4). Post-rollout, tenant-default changes still apply only to newly-created leases (per Q2).
- **A dedicated `lease.settings JSONB` UI editor.** The "Payment terms" tab covers the v1 fields explicitly; a generic JSON editor for advanced overrides is out-of-scope (and arguably an anti-pattern).
- **Renter-side UI for editing payment terms.** Renters see the effective values but cannot change them; only agency operators can.
- **Reporting on "renters paying advance vs arrears"** as an aggregate dashboard tile. Useful but not part of this proposal.
- **Named payment profiles** (e.g., "Standard Monthly Advance", "CI First-Payment Default") that agencies define once and apply to multiple leases. The umbrella shape makes this a natural future addition (a `payment_profile_template_id` reference on the lease, with the template stored in a tenant-level catalog like the fee catalog), but v1 ships with inline per-lease overrides only.
- **JIT (just-in-time) rent scheduling** — only the next-due rent row persists in DB; the system auto-creates the following one on payment. Addresses operator-mis-edit risk and simplifies rent increases, but materially reshapes the data model and the renter-portal "upcoming payments" view. Tracked as a separate follow-up proposal **post-cadence-ship**, with two design options to compare (full JIT vs locked-edit-only with all rows persisted).

---

## Acceptance signal for design lock

**Design is locked** as of 2026-05-31 (six original questions + seven detail decisions D1–D7 + naming + first-payment shape all resolved). Implementation plan + progress tracker can now be drafted in the `../maagi-cadence` worktree.

Outstanding pre-implementation items, none of which require further design discussion:

1. ~~All six open questions resolved.~~ ✅
2. ~~D1–D7 + payment_profile umbrella + fee catalog + cadence-matched prepaid + quadrimonthly cadence + simplified migration runbook + JIT-deferred.~~ ✅
3. Implementation plan to be drafted next, including the Goose migration sequence (`tenant_settings.lease_defaults` write, `rental.leases.settings` column add, `rental.lease_first_payments` table + RLS), the data clear + re-import runbook, and the FE surface (Accounting Settings sub-section + Payment terms tab + per-lease Regenerate-preview action).
