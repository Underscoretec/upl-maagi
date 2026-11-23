# Configuration reorganization plan

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-11 | 0.2 | Progress + axis-E safety finding. **A — DONE:** `Resolve[T]` contract adopted for the reader-backed knobs (owner_statement_attribution_mode, generation schedules, primary_language, currency, regulatory_profile, renter-payment) + the A2 blanket direct-read ratchet (baseline down to one deliberate existence-guard). **F — DONE** (generation-scheduling). **D — partial** (generation-schedule knobs have UI/API). **E — BLOCKED/deferred:** the country packs are keyed by `organizations.country`, but on dev **40 of 58 tenants have empty/null country**, so emptying `DefaultFeeCatalog()` would hand those tenants an empty catalog — a regression. E requires a **country backfill first** (business decision on the default country for unlinked tenants), then the L0→L1 move; tracked as its own sequenced PR. **B2 (Settings-UX 6-group nav)** — pending, frontend-only, separable. |
| 2026-10-11 | 0.1 | Initial plan: bridge current-state config (per `09-config-inventory-by-level.md`) to the target framework (`01-framework-proposal.md`). Scope the complexity the agency flagged — fragmentation, UI gaps, unexercised L1, naming — into a phased reorganization. |

## Why
Configuration is **too complex today** (agency-flagged). The inventory
(`09-config-inventory-by-level.md`) shows why: ~45 knobs + 27 global flags spread across Go
defaults, tenant `settings` JSONB, lease/entity columns, and feature flags, with
**inconsistent resolution, storage, and exposure**. The target architecture already exists
on paper (`01-framework-proposal.md`: `ConfigResolver[T]`, L0→L4 levels, logical groups, L1
country packs). This doc is the **bridge + sequencing** from where we are to that target —
not a new architecture.

## Current-state problems (from the inventory)
1. **No single resolution contract.** Some knobs go through `LeaseSettingsResolver`; others
   are read directly from `tenant.organizations.settings` JSONB or Go defaults. The
   framework's rule ("one path: `ConfigResolver[T]`") isn't enforced yet.
2. **Exposure is inconsistent.** ~8 Financial/Operations knobs resolve through the cascade
   but have **no UI** (e.g. `lead_time_days` — resolver + L2 API, no frontend control); the
   **currency / timezone / language / tax_rate** cluster is **platform-admin-only** (agency
   `RegionalSettingsCard.vue` is read-only); commission-rules config is a frontend stub.
3. **L1 (country pack) is unexercised.** `FeeCatalogResolver`/`CurrencyResolver`/payment
   methods read L1, but `regulatory_profiles.config` ships **empty**; the Ivorian defaults
   are still **hardcoded at L0** (`DefaultFeeCatalog`), so L1 contributes nothing in prod.
4. **Storage is heterogeneous.** L2 lives in one big `settings` JSONB blob; some entity
   config is a dedicated column (`renter_accounts.billing_mode`), some a JSONB snapshot.
   No documented convention for "where does level N store knob X."
5. **Naming / duplication.** Two generation schedulers with two timing knobs — owner
   statements use absolute `statement_day_of_month` (Temporal); renter invoices use relative
   `lead_time_days` (River) — with overlapping intent and no unified "generation schedule."
6. **Designed-not-shipped layers.** Operator overrides (L4), first-payment composition,
   approval policies, payment-allocation policy exist only as design.

## Reorganization — six axes

### A. One resolution contract
Generalize `LeaseSettingsResolver` into **`ConfigResolver[T]`** (the framework's stated first
deliverable) and route **all** config reads through it. Add a lint/guard so modules can't
read `settings`/`regulatory_profiles.config` JSONB directly. Adding a knob then = one
contract-table row + one resolver call (no module shortcut).

### B. Organize by logical group (Settings UX + governance)
Adopt the six logical groups as the top-level structure for both the **Settings UI nav** and
the **inventory/governance table**: Financial · Legal & Regulatory · Operations · Identity &
Access · Branding & Communication · Approvals. Each knob is tagged to exactly one group;
permissions + audit filter by group.

### C. Consistent storage & governance per level
Document and standardize the storage convention (feed from the inventory's new "Source"
column): L0 = Go defaults; L1 = `regulatory_profiles.config` JSONB (per-key paths); L2 =
`organizations.settings` JSONB (namespaced by group); L3 = entity column/JSONB snapshot;
L4 = `operator_overrides`. One documented path per (level, knob).

### D. Close the UI gaps
Surface the agency-editable knobs that have resolver/API but no UI — prioritize
`lead_time_days` / the new generation-schedule knob, `statement_day_of_month`, `due_day`,
and move **currency / timezone / language / tax_rate** from platform-admin-only into the
agency Financial/Regional settings (write path, not just read). Ship the commission-rules
editor (currently a stub).

### E. Exercise L1 (country packs)
Move the hardcoded Ivorian defaults from L0 into the **`cote_d_ivoire`** pack
(`regulatory_profiles.config`) so `DefaultFeeCatalog()` et al. return empty at L0 and the
Ivorian values flow via L1 — proving the layer end-to-end without changing what existing
Ivorian tenants see (behaviour-neutral migration).

### F. Unify generation-timing (removes a duplication)
Fold owner-statement and renter-invoice generation timing into **one resolver-backed
generation-schedule knob** (absolute day, default 25, with a relative fallback) — see
`agency/invoice-first/schedule-reconciliation-with-import.md` v0.4. Reconcile the two schedulers
(Temporal owner-statement schedule vs River renter-invoice sweeper) behind that single knob.

## Phasing
1. **Inventory (done)** — `09-config-inventory-by-level.md` (+ storage sources).
2. **`ConfigResolver[T]` generalization** (axis A) — foundation; no behaviour change.
3. **Logical-group reorg of Settings UX + governance table** (axis B).
4. **Storage convention doc + normalize** (axis C).
5. **Close UI gaps** (axis D) — incremental, highest agency value.
6. **L1 country-pack population** (axis E) — behaviour-neutral Ivorian migration.
7. **Generation-timing unification** (axis F) — ties into the invoice-first go-live.

Axes A–B–C are architectural (do first, low user-visible risk); D–E–F deliver visible value
and can proceed per-knob once the contract is in place.

## Non-goals
- No new config *capabilities* beyond what `01-` already specifies (no formula DSL, etc.).
- Not a data migration of existing tenant settings beyond the behaviour-neutral L0→L1 move.

## Open questions
1. **Scope of the first slice** — do axes A+B (architecture) first, or lead with axis D
   (close the highest-value UI gaps) for quick agency wins while A proceeds underneath?
2. **Settings UX** — single grouped Settings page vs per-group pages; who sees what (role).
3. **L4 operator overrides** — ship now or defer (currently designed-only).
4. **Migration** — any existing `settings` JSONB reshaping needed for the group namespacing
   (axis C), and is it behaviour-neutral?

## Dependencies / references
- Current state: `docs/proposals/customizations/09-config-inventory-by-level.md`.
- Target architecture: `docs/proposals/customizations/01-framework-proposal.md` (+ `00-`).
- Generation-timing: `docs/proposals/agency/invoice-first/schedule-reconciliation-with-import.md`.
- Sits in the stabilization plan as **P3.5**.
