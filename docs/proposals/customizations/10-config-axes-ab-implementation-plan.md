# Config reorg — axes A+B implementation plan

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-10-11 | 0.1 | Concrete build plan for axis A (one resolution contract) + axis B (logical-group organization), grounded in `09-config-inventory-by-level.md` v0.2. Identifies the first buildable slice. |

## Starting point (what already exists — don't rebuild)
- **The generic resolver is built:** `internal/shared/customizations.Resolve[T]` (`Spec[T]` = L0 `Initial` + ordered `[L1,L2,L3]` `LayerFunc` closures + `Merge`, lazy eval). 
- **Already adopted by 5 types:** PaymentProfile (`LeaseSettingsResolver`), FeeCatalog (`FeeCatalogResolver`), PaymentMethod catalog, UISchema (`UISchemaResolver`), Currency (`CurrencyResolver`).
- **The inventory is already grouped** into the 6 logical groups.

So axis A is **finish adoption + enforce**, and axis B is **apply the existing group taxonomy to UX + governance** — both incremental, not greenfield.

## Axis A — one resolution contract

### A1. Migrate the direct-read config knobs onto `Resolve[T]`
From the inventory, these config knobs are read **directly** off `TenantSettings` / sibling JSONB (bypassing any resolver). Grouped by priority:

**Tier 1 — knobs the framework intends to gain L1/L3 (resolver unlocks that):**
- `tax_rate` (`BillingInfo.TaxRate`) — L1(designed)+L3(per-txn); no resolver today.
- `timezone`, `primary_language`, `supported_languages` — L1(designed); admin-only.
- `statement_day_of_month` — pairs with the generation-timing unification (axis F).
- Address schema / number format (`AddressFormat`, `Localization.NumberFormat`) — L1(designed); partially via `UISchemaResolver`.

**Tier 2 — L0/L2 scalars (consistency; lighter benefit, migrate opportunistically):**
- `owner_statement_attribution_mode`, renter payment policy (`allow_partial_payments`, `allow_overpayment`), `allow_self_registration`, `default_user_role`, `max_users`, per-tenant `features` map, `temporal_enabled`.

**Already resolver-backed (no A1 work):** PaymentProfile.* (incl. `lead_time_days`, `due_day`, `grace_days`, `frequency`, `first_payment.*`), fee catalog + per-fee kind/base/commission_eligible, payment-method catalog, currency, ui-schema.

**Out of A1 (not tenant-config cascades):** numbering schemes, roles, document templates, universal-scheduler config — these have their own dedicated tables + inherit-and-override; leave as-is (note them as "resolved by a dedicated mechanism," not direct-read violations).

Migration recipe (per knob): define `Spec[T]` with `Initial` = the L0 default, `Layers` = the L2 tenant reader (and L1/L3 closures when designed), `Merge` = later-wins / field-merge; replace the direct struct read at the call sites with `Resolve[T]`. One knob = one small PR.

### A2. Enforce "one path" (ratchet)
Add an **arch-test guard** (same pattern as the repo's existing `cross_module_baseline.txt` / GORM ratchet): fail CI when code outside `internal/shared/customizations` + the dedicated resolvers reads `tenant.organizations.settings` / `regulatory_profiles.config` JSONB directly, with an **allowlist of current violations** that only shrinks. This lets us enforce going-forward immediately while A1 burns the list down — no big-bang refactor required.

## Axis B — logical-group organization
The 6 groups (Financial / Legal&Regulatory / Operations / Identity&Access / Branding&Communication / Approvals) already structure the inventory. Apply them as **metadata + UX**:
- **B1 (backend):** attach a `group` tag to each knob's resolver/registration (a small registry mapping knob → group), so governance (permissions, audit filtering) and the Settings API can be organized by group. Low-risk metadata.
- **B2 (frontend):** reorganize the Settings UX nav into the 6 groups (the cards already exist — `LeaseDefaultsEditor`, `FeeCatalogEditor`, `AccountingSettings`, `BrandingCard`, numbering pages, `RegionalSettingsCard`, roles). This is a navigation/IA change, not new controls.

B1 can land with A; B2 is a separable frontend pass (and naturally absorbs axis D's UI-gap controls later).

## First buildable slice (proposed)
Small, safe, establishes the contract + enforcement + a reference migration:
1. **A2 guard scaffold** — arch-test that forbids *new* direct settings/config JSONB reads, seeded with the current violation allowlist (ratchet). No behaviour change; immediate going-forward enforcement.
2. **One reference A1 migration** — migrate a clean Tier-1 scalar (`owner_statement_attribution_mode` or `statement_day_of_month`) onto `Resolve[T]`, as the copy-paste recipe for the rest + the first allowlist burn-down.
3. **B1 group registry** — add the knob→group tag for the migrated knob(s) as the pattern.

This proves the end-to-end A+B pattern in one reviewable PR before fanning out the remaining migrations.

## Sequencing
1. First slice (above).
2. Fan out A1 Tier-1 migrations (one knob per PR, each shrinking the allowlist).
3. B1 group tags alongside each migration.
4. A1 Tier-2 (opportunistic) + B2 Settings-UX reorg.
5. Hand off to axes D (close UI gaps) / E (populate L1 packs) / F (generation-timing) per the reorg plan.

## Risks / notes
- **Pure L0/L2 scalars** gain little from the resolver mechanically; the value is the uniform contract + future L1/L3. Keep those PRs trivial.
- **Dedicated-table config** (numbering, roles, templates, scheduler) stays on its own mechanism — the guard must allowlist those paths, not force them through `Resolve[T]`.
- **No behaviour change** is the invariant for A1/A2/B1 — each migration must resolve to the same value it does today (add a parity check per knob).

## References
- `09-config-inventory-by-level.md` v0.2 (current state + storage).
- `08-config-reorganization-plan.md` (the six axes; this plan details A+B).
- `01-framework-proposal.md` (target: `ConfigResolver[T]`, groups, L1 packs).
