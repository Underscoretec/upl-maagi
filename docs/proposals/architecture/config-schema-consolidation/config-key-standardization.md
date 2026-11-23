# Config Key Standardization — dot-separated `namespace.snake_case`

All configuration keys (the customizations registry = the kv catalog across L0/L2/L3) standardized to
**`<namespace>.<name>[.<sub>]`**, every segment **snake_case**. The top-level namespace aligns with the
registry `Group`, so "which domain owns this key" is self-evident and consistent with the UI grouping,
governance (`MinRole`), and the L0→L3 resolver keys. Companion to
[config-schema-consolidation.md](./config-schema-consolidation.md); sequenced **before CFG.3 (L2 kv
extraction)** so the new `config.tenant_settings` is born standardized.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.2 | 2026-10-27 | **Final taxonomy (approved).** Adopted concept-based namespaces (billing / payments / statements / localization / identity / limits / compliance / inspections / documents) instead of the broad `financial.*`; leaf names made self-documenting. `currency`→`localization.default_currency`, `max_users`→`limits.users.max_count`, `regulatory_profile`→`compliance.regulatory_profile`, inspections/documents/`payments.methods.available` per review. |
| 0.1 | 2026-10-27 | Initial. Before/after mapping for all 22 registry keys + the resolver-only L0 keys; migration + FE impact; cleanup of the dropped-seeder artifacts. |

## Why now
- `config.platform_configs` should hold only admin **overrides**; it is otherwise empty. L0 key renames
  are therefore **free** (no data to migrate) — except the 22 **seed artifacts** below, which are being
  removed anyway.
- The L2 store (`organizations.settings` JSONB) is keyed by these same knob keys, so the rename needs one
  data migration there; doing it **before** CFG.3 means the extraction carries standardized keys.

## Naming convention
- Form: `namespace.name` / `namespace.group.name` (e.g. `billing.payment_schedule.due_day`).
- Segments: `snake_case` only (`[a-z0-9_]+`), dots separate levels; depth ≤ 4.
- Namespace = **business concept**, not code module: `billing`, `payments`, `statements`, `localization`,
  `identity`, `limits`, `compliance`, `inspections`, `documents`. (Deliberately finer than the registry
  `Group`, which is retained only for `MinRole`/governance — concept namespaces outlive module churn.)
- Region/variant is **value context, not a key segment** where it's a filter (`payments.methods.available`),
  but a genuine variant stays a segment (`inspections.move_in.templates.furnished`).

## Before → after (final, approved)

### Registry keys (the 22 in dev)
| # | Before | After |
|---|---|---|
| 1 | `owner_statement_attribution_mode` | `statements.owner.attribution_basis` |
| 2 | `owner_generation_schedule` | `statements.owner.generation_schedule` |
| 3 | `renter_generation_schedule` | `statements.renter.generation_schedule` |
| 4 | `invoice.tax_line` | `billing.invoice.tax_line_mode` |
| 5 | `payment_profile.basis` | `billing.payment_schedule.billing_basis` |
| 6 | `payment_profile.frequency` | `billing.payment_schedule.frequency` |
| 7 | `payment_profile.due_day` | `billing.payment_schedule.due_day` |
| 8 | `payment_profile.due_day_overflow` | `billing.payment_schedule.day_overflow_policy` |
| 9 | `payment_profile.grace_days` | `billing.payment_schedule.grace_period_days` |
| 10 | `payment_profile.first_payment.deposit_months` | `billing.first_payment.security_deposit_months` |
| 11 | `payment_profile.first_payment.prepaid_rent_months` | `billing.first_payment.advance_rent_months` |
| 12 | `payment_profile.first_payment.fee_codes` | `billing.first_payment.additional_charge_codes` |
| 13 | `renter_payment.allow_partial_payments` | `payments.collection.allow_partial_payments` |
| 14 | `renter_payment.allow_overpayment` | `payments.collection.allow_overpayments` |
| 15 | `currency` | `localization.default_currency` |
| 16 | `timezone` | `localization.default_timezone` |
| 17 | `primary_language` | `localization.primary_language` |
| 18 | `supported_languages` | `localization.supported_languages` |
| 19 | `max_users` | `limits.users.max_count` |
| 20 | `allow_self_registration` | `identity.allow_self_registration` |
| 21 | `default_user_role` | `identity.default_user_role` |
| 22 | `regulatory_profile` | `compliance.regulatory_profile` |

### Resolver-only L0 keys (added in CFG.1c; NOT registry knobs, no dev rows → code-only rename)
| Before | After |
|---|---|
| `dial_code` | `localization.default_dial_code` |
| `charge_schedule` | `billing.charge_schedule` |
| `fee_catalog` | `billing.fee_catalog` |
| `payment_profile` (composite L0) | `billing.payment_schedule` |
| `settlement_policy` | `payments.settlement_policy` |
| `payment_methods.<region>` | `payments.methods.available` *(region → value context, not a key segment)* |
| `move_inspection_template.furnished` | `inspections.move_in.templates.furnished` |
| `move_inspection_template.unfurnished` | `inspections.move_in.templates.unfurnished` |
| `renter_document_culture` | `documents.renter.default_locale` |

### Notes
- `limits.users.max_count` **overlaps** the authoritative `config.plan_quotas` `users` cap — the knob is
  likely vestigial (candidate for later retirement); renamed here for consistency.
- `payments.methods.available` is now a **single** L0 key (no region segment): an admin override applies
  globally; when unset, the resolver's region-filtered default still varies per region (behaviour-neutral).

## Leftover seed artifacts (cleanup)
`config.platform_configs` currently holds **22 rows** (+ 22 `backfill` version rows) in **dev only** — all
written by the CFG.1b auto-seeder before it was dropped. They are **not** intentional admin overrides, and
because `ResolveL0` reads `platform_configs` as overrides, some now **change resolved values** (notably
`currency`=`""` overriding the currency resolver's `"XOF"` floor). They never reached CI/prod (the branch is
unpushed; the seeder only ran in dev). **Plan:** delete these seed artifacts so the table is empty (overrides
only); no migration needed elsewhere (CI/prod never had them). After cleanup, resolved values return to the
code defaults (behaviour-neutral).

## Execution (CFG.1.5)
1. **Confirm** the namespace scheme + the `currency` placement.
2. **Rename in code** (single source — one edit each): registry `Key`s, resolver `Spec.Name`s, the
   `ResolveL0` key strings (CFG.1c), and `config_knob_apply` key→field mapping.
3. **Clean** the dev seed artifacts (delete the 22 rows).
4. **Migrate L2 data**: rename the keys inside existing `organizations.settings` JSONB (and
   `tenant_settings_versions` snapshots) — a `migration_role` Goose migration with the before→after map.
5. **FE coordination**: the Settings UI references knob keys. Ship a **compat alias** (accept old → new) for
   one release, or coordinate a simultaneous FE rename. Backend returns the new keys.

## Impact / effort
- Code rename: **~S** (keys live in one registry + the resolver Spec.Name/ResolveL0 strings).
- L2 data migration: **~S→M** (a keyed JSONB rename over `organizations.settings` + version snapshots).
- FE: **~S** (alias map or coordinated rename) — the only cross-team piece.
- Net: **~M**, best done now (L0 free; before CFG.3).
