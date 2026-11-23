# Customizations Resolver — Architecture Reference

**Status:** Working reference (Phase 1 landed)
**Authoritative proposal:** [`docs/proposals/customizations/01-framework-proposal.md`](../proposals/customizations/01-framework-proposal.md)
**Inventory baseline:** [`docs/proposals/customizations/00-inventory-current-state.md`](../proposals/customizations/00-inventory-current-state.md)

This is a concise engineering reference for the customizations resolver. The full design + tradeoffs are in the proposal; this doc captures the load-bearing mental model so day-to-day work doesn't require re-reading 2,500 lines.

---

## The 4-layer resolution model

Every customizable knob resolves through the same four layers, in order of specificity. Earlier layers are fallbacks; later layers override.

```
L0 — Platform default (Go code)
       Hardcoded minimum-viable values. Never country-specific.
L1 — Country pack (RegulatoryProfile.Config JSONB)
       Per-jurisdiction defaults (currency, locale, fee catalog, payment methods, etc.)
L2 — Tenant override (tenant.organizations.settings JSONB)
       Agency-specific overrides on top of L1
L3 — Entity override (rental.leases.settings, etc.)
       Per-lease / per-engagement / per-payment overrides
```

Resolution: walk top-to-bottom; the most specific layer with a value wins; fall back when missing.

---

## Where things live

| Layer | Location | Mutable by |
|---|---|---|
| L0 | Go code (`internal/modules/...`) | Platform release |
| L1 | `tenant.regulatory_profiles.config` JSONB; versioned (see proposal §"Country pack versioning") | Platform admin via Goose migration |
| L2 | `tenant.organizations.settings` JSONB (deserialized into `TenantSettings` struct) | Agency via Settings UI; emits `tenant.settings.updated` event |
| L3 | Entity rows (e.g. `rental.leases.settings`) | Operator via per-entity edit; emits entity-specific events |

`tenant.settings` is NOT a table — it's the `settings` JSONB column on `tenant.organizations`, deserialized into `TenantSettings` at `internal/modules/tenant/domain/tenant.go`.

---

## Country pack selection

Each tenant pins to one country pack via the `tenant.organizations.country` column (ISO 3166-1 alpha-2, e.g. `CI`, `GH`, `SN`). Set at tenant creation; immutable thereafter.

The country pack is the most-specific `tenant.regulatory_profiles` row whose `countries` array contains the tenant's country code AND whose version is active (`effective_from <= NOW() AND (superseded_at IS NULL OR superseded_at > NOW())`). When multiple packs match (e.g. both `west_africa_default` and `ivory_coast` contain `CI`), the smaller `countries` array wins (more specific).

Versioning: a regulator change in CI is a NEW row with `version+1`, not an UPDATE. Each lease pins to the pack version it was created against (`rental.leases.regulatory_profile_id_at_creation`) so historical resolution stays stable. See proposal §"Country pack versioning".

---

## Foundational invariants

1. **Policies editable. Documents immutable. Ledgers append-only.**
   - Policies (config) are editable at any time; edits are versioned + audited.
   - Documents (invoices, receipts, statements, disbursements) are NEVER recalculated. They snapshot resolved values + rendered locale + label translations + policy versions at generation time.
   - Ledgers are append-only. Corrections are new reversal+replacement entries; no UPDATE/DELETE.

2. **Documents snapshot their rendering context.** Every generated document captures locale + per-code label translations + policy versions. Future locale additions or label retranslations don't retroactively alter old documents.

3. **The resolver is the single funnel.** Modules never read `tenant.organizations.settings` JSONB directly or fall back to L0 defaults with their own logic. The `ConfigResolver[T]` is the contract.

---

## Enforcement (Phases 10-11, not yet shipped)

Once the resolver lands:
- Every framework-tracked entity (Invoice, Lease, Disbursement, Statement, PaymentReceipt) is created through a **factory** in `internal/modules/<m>/application/factories/`. The factory holds the resolver(s) and invokes them before persistence.
- A **lint rule** fails CI on direct `Create(&domain.Invoice{...})` outside factories (short allowlist: factories + integration tests + import processors).
- An **audit-trail invariant** verifies every framework-tracked row has a matching `audit_events` row carrying `ResolverContext` (policy versions + rendered locale + label snapshot + factory name).

---

## What's in Phase 1 (this PR)

- `country` column on `tenant.organizations` (nullable for the rollout window; CHECK enforces ISO 3166-1 alpha-2 shape; partial index for lookup)
- `Country *string` field on the `Tenant` Go struct
- This architecture reference doc

Backfill from `company_info.address.country` text + the existing `regulatory_profile` setting happens in Phase 3 when the resolver lands. Until then, the column is set only at new-tenant creation (when supplied) and is otherwise NULL.

---

## What's next

Per the proposal's recommended MVP slice:

- **PR-2 (Phase 3 narrow):** `ConfigResolver[T]` generic + `FeeCatalogResolver` as the first concrete resolver + reroute the existing `LeaseSettingsResolver` to use it
- **PR-3 (Phase 2):** `ivory_coast` country pack seed (data only; behavior unchanged) + backfill of `tenant.organizations.country` from existing heuristics + wire the existing Accounting Settings UI to call the resolver path

Each subsequent phase becomes a delta on a known-good substrate.

---

## When in doubt

- **Adding a new customizable knob?** Add a row to the contract table in the proposal (§"The architectural principle: 4-layer resolution"), then add the resolver call inside the relevant factory. No module shortcut.
- **Adding a new country?** One Goose migration adds a row to `tenant.regulatory_profiles` with the country code + `config.defaults`. No code change needed (after Phase 2 ships).
- **Adding a new fee code at the platform level?** Add to the country pack's `config.defaults.fee_catalog` (with `is_system: true`). For an agency to add their own custom code, that's a Settings UI CRUD on `TenantSettings.LeaseDefaults.FeeCatalog`.
- **Need to evolve the model?** Update the proposal first, then implement. The proposal is the authoritative design doc.
