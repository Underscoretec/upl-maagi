# Legacy combo import — capturing commission type (percentage / fixed / tiered)

## Revision History

| Date | Change |
|------|--------|
| 2026-11-13 | Initial proposal — typed commission cell → `commission_rules` row (reuses the create-lease override mechanism) |
| 2026-11-13 | Resolved open questions: tiered = flat-by-band; tax cell = same typed syntax; combo import authors at `scope='engagement'` (file grain is per owner/engagement) |
| 2026-11-13 | **Implemented** all three calc types end-to-end (domain Compute/Validate, repo tiers_json, import typed-cell parser + consumer-owned writer port, historical posting via Compute). |

## Problem

The legacy combo import captures agency commission as **percentage-only**. The CSV
has two commission cells — `rental_commission_rate` and `tax_commission_rate` —
both plain percentages (`legacy_combo_templates.go:749-777`). `parseCommissionRate`
just `ParseFloat`s the cell (`legacy_combo_import_processor.go:276`), and the only
consumer sets `CreateEngagementRequest.CommissionRate`
(`legacy_combo_entities_lease.go:433`); `CommissionType`/`CommissionAmount` are never
passed, so every imported engagement is implicitly `percent`. The import writes **no
`financial.commission_rules` rows at all**.

Legacy portfolios carry **fixed** (flat XOF per period) and, in some agencies,
**tiered** (rate varies by rent band) commissions. Today those can be neither
expressed in the input file nor stored — a fixed commission silently imports as a
percentage of itself, and tiered has no representation.

## Target model (already exists)

`financial.commission_rules` is the single source of truth the `CommissionResolver`
reads. It already has the shape:

- `scope ∈ {tenant, engagement, property, unit, lease}`, `scope_id`
- `calc_type ∈ {percentage, fixed, tiered}`
- `rate_bp` (percentage, basis points), `amount_json` (fixed Money), `tiers_json`
  (`[{up_to, rate_bp}]`), `basis` (default `monthly_rent`)

The create-lease wizard **already writes a lease-scope row** here when the operator
overrides the engagement default (`LeaseCommissionOverrideWriter` → scope `lease`,
scope_id = the lease). **The combo import should write the exact same kind of row,
one scope broader.** The legacy combo file's grain is **per owner/engagement** (the
`rental_commission_rate` cell applies to the engagement, set once in
`ensureEngagementExists`, not per lease), so the import authors at **`scope='engagement'`,
scope_id = the engagement**. Same row shape, same calc types, same resolver — only the
scope differs: the wizard writes a per-lease override (`scope='lease'`), the import writes
the per-engagement default (`scope='engagement'`), and the resolver's precedence
(lease > unit > property > engagement > tenant) lets a later wizard override still win
over the imported engagement default.

## Proposal

### 1. Input: reuse the existing commission cell with a typed syntax

Keep `rental_commission_rate` (and `tax_commission_rate`) but accept a compact typed
value, backward-compatible with today's bare number:

| Cell value | Meaning |
|------------|---------|
| `10` or `pct:10` | percentage, 10 % (bare number stays percentage — no breaking change) |
| `fixed:40000` | fixed 40 000 XOF per period |
| `tiered:500000@5;1000000@3;*@2` | **flat-by-band**: rent ≤500 000 → 5 % of rent; 500 001–1 000 000 → 3 % of rent; above → 2 % of rent |

The same typed syntax applies to **`tax_commission_rate`** (the tax-management
engagement), not just `rental_commission_rate`.

Parsing rules (a sibling of `parseCommissionRate`):
- no prefix / `pct:` → `percentage`, `rate_bp = round(pct * 100)`
- `fixed:` → `fixed`, `amount_json = {amount: <minor units>, currency}` (currency from
  the row/tenant default)
- `tiered:` → `tiered`, parse `;`-separated `<upTo>@<pct>` segments (`*` = the open top
  band) into `tiers_json = [{up_to, rate_bp}]`, ascending, last band open-ended

Validation (`legacy_combo_validation.go`): percentage 0–100; fixed > 0; tiered bands
strictly ascending and covering from 0 with exactly one open top band. Reject with a
stable per-row error code, consistent with the other combo-import validations.

### 2. Processing: author an engagement-scope `commission_rules` row

When `ensureEngagementExists` creates/updates the engagement, write one
`commission_rules` row with `scope='engagement'`, `scope_id = engagement.id`,
`kind='management'` (and a second `kind` for the tax engagement), and
`calc_type`/`rate_bp`/`amount_json`/`tiers_json` from the parsed cell — the same
authoring call the wizard override uses, one scope broader, so there is **one
mechanism**. Author **once per engagement** (not per lease row — the combo file repeats
the same owner/engagement across its lease rows). Continue to set the engagement
`CommissionRate` for display/back-compat, but the authored rule is what the resolver reads.

An empty/absent cell writes **no** rule — the engagement inherits the tenant default /
owner-account rate (today's behaviour), matching the wizard's no-override branch.

### 3. Close the compute gaps (so stored ≠ ignored)

Storing is not enough — the engine must honour each type. Phase it:

- **Percentage** — works end-to-end today. Ship first (just the typed-cell parsing +
  authoring the rule).
- **Fixed** — authored rows resolve, but two guards post it at 0 %: the import ledger
  path (`ledger_posting_service.go:373`, "percentage posting not supported") and the
  engagement rent path (`rent_commission_resolution.go`). Implement the `fixed` branch
  in both (`CommissionRule.Compute` already returns the fixed amount).
- **Tiered** — reserved only: `CommissionRule.Validate` rejects it
  (`COMMISSION_RULE_TIERED_UNSUPPORTED`, `commission_rule.go:157`) and `Compute`
  returns 0 (`:213`). Implement `Validate` (band monotonicity/coverage) and `Compute`
  using **flat-by-band** semantics: find the first band whose `up_to` ≥ the basis
  amount (the `*` top band has no bound), then `commission = basis × band.rate_bp /
  10000` — the whole rent at the matching band's rate, **not** a progressive/marginal
  sum across bands. Plus the same posting-path support. Largest of the three; sequence last.

### Scope / sequencing

1. Typed-cell parsing + validation + author engagement-scope rule (percentage live immediately).
2. Fixed compute guards (import posting + rent resolution).
3. Tiered `Validate`/`Compute` + posting support.

No schema migration — `commission_rules` already carries all three calc types. The
engagement model stays two-valued (`percent|fixed`) and is not the storage target here;
all import commissions land in `commission_rules` as engagement-scope rules.

## Resolved decisions (product, 2026-11-13)

- **Tiered band semantics — flat-by-band.** `up_to` is the inclusive upper bound of each
  band; the matching band's rate applies to the **whole** rent (not progressive/marginal).
  Reflected in the `Compute` spec above.
- **`tax_commission_rate` — same typed syntax** as `rental_commission_rate` (percentage /
  fixed / tiered), authored as a second engagement-scope rule for the tax engagement.
- **File grain is per owner/engagement → author at `scope='engagement'`.** The combo file
  carries one commission per owner/engagement, so the import writes an engagement-scope
  rule (per §2); the wizard's per-lease override (`scope='lease'`) still wins over it via
  resolver precedence.
