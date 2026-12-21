# Configuration Parameter Inventory — by Resolution Level

**Status:** Reference inventory (code-verified).
**Author:** Platform engineering
**Builds on:** [`00-inventory-current-state.md`](./00-inventory-current-state.md), [`01-framework-proposal.md`](./01-framework-proposal.md)
**Purpose:** A single, reviewable catalogue of every configuration parameter ("knob") in the MAAGI platform, organized by the customizations-framework resolution levels and by logical group, with code citations, resolver status, and API/UI exposure. Used to plan the customizations-framework rollout.

## Revision History

| Date | Version | Change |
|---|---|---|
| 2026-12-13 | v1.0 | New `localization.party_titles` (name people with their title on screens, documents and messages; country default, agency override). |
| 2026-11-22 | v0.9 | New `leasing.deposit_custody_default` (who holds a new lease's deposit; CI pack: the owner). Agency overrides of every registry knob now reach the config snapshot (lease-terms approval and proforma validity were stored but never resolved). |
| 2026-11-14 | v0.8 | `approvals.lease_terms.mode` built; new `leasing.proforma_validity_days` (proforma expiry, create-lease increment 6). |
| 2026-11-14 | v0.7 | **Approvals** group: approval policies redesigned as registry knobs (`approvals.<action>.*`) instead of the `tenant.approval_policies` table; first knob `approvals.lease_terms.mode` planned in the create-lease UX consolidation. Pending queue deferred until a second consumer. |
| 2026-10-11 | v0.6 | **Axis A1 fan-out + A2 ratchet + go-live.** Reader-backed knobs migrated onto `Resolve[T]` getters on `TenantRepository`: `primary_language` (`GetPrimaryLanguage`), `currency` (`GetTenantCurrency`), `regulatory_profile` (`GetRegulatoryProfile`), renter-payment (`GetRenterPaymentPolicy`) — resolver columns below updated from *direct read*. A2 blanket direct-read ratchet added (`config_direct_read_baseline.txt`, down to one deliberate existence-guard). `financial.invoice_generation_enabled` flipped **default ON** (go-live). Admin force-run endpoint `POST /api/v1/invoices/runs` added. |
| 2026-10-11 | v0.5 | **Axis D shipped** for both generation-schedule knobs: `GET`/`PATCH /tenants/current/generation-schedules` + the `GenerationScheduleEditor.vue` control in `AccountingSettings` (+ en/fr i18n, adapter). API + UI columns flipped ✗→✓. |
| 2026-10-11 | v0.4 | **Axis F consumed**: `renter_generation_schedule` is read by the River `RecurringSweeper` (record creation); `owner_generation_schedule` now seeds the auto-provisioned `monthly_owner_statements` cron and is run by `OwnerStatementScheduleActionHandler` → `GenerateScheduledStatements` (persists the statement record + PDF, smart current/previous-cycle period). Both knob rows updated from "partial" → "consumed". Owner statements no longer have a scheduled-data gap. |
| 2026-10-11 | v0.3 | **Axis A1** — `owner_statement_attribution_mode` migrated from direct-read to `customizations.Resolve[string]` (resolver status updated). **Axis F** — added two new resolver-backed knobs `renter_generation_schedule` + `owner_generation_schedule` (shared `scheduling.GenerationSchedule`; L0 absolute day 25 / 28; group Financial); marked the legacy `lead_time_days` (relative-14) and `statement_day_of_month` (absolute-5) as **superseded** by them (both become vestigial once the River jobs read the new knobs). See `11-generation-scheduling-unification.md`. |
| 2026-10-11 | v0.2 | Added **storage-source per knob/level** (new "Storage (L1/L2/L3)" column in every group table) — exact DB table + JSONB path / dedicated column / config file, verified against the schema (`tenant.organizations` `settings`/`billing_info`/`localization`/`branding`/`country`, `tenant.regulatory_profiles.config`, `rental.leases.settings`/`billing_mode`, `financial.renter_accounts.billing_mode`, numbering/role/template/schedule tables). Pinned the level-model table to real columns; added feature-flag 3-tier storage + explicit env-var names; noted `renter_payment` JSON key. |
| 2026-10-11 | v0.1 | Initial inventory. Code-verified against branch `verify-779`. Knobs catalogued per logical group (Financial / Legal & Regulatory / Operations / Identity & Access / Branding & Communication / Approvals) with L0–L3 cascade, resolver status, API/UI exposure, and a Gaps section. |

---

## The level model (recap)

Per [`01-framework-proposal.md` §"The architectural principle: 4-layer resolution"](./01-framework-proposal.md), every customizable knob resolves through up to four layers, most-specific wins:

| Level | Name | Physical store (verified) | Who owns it |
|---|---|---|---|
| **L0** | Platform default | Go code (constants / factory functions; the `Spec.Initial` of a resolver) + seed files (`configs/features/feature_flags.json`, `configs/financial/payment-methods.yaml`, `configs/roles/*.yaml`) | Platform (release-only) |
| **L1** | Country pack | `tenant.regulatory_profiles` table — `config` JSONB (`RegulatoryProfileConfig.Defaults` / `.UISchemas`) + `name` | Platform admin (seed migrations / admin tool) |
| **L2** | Tenant override | `tenant.organizations` row — mostly the **`settings`** JSONB (`TenantSettings`), plus sibling JSONB columns **`billing_info`** (tax), **`localization`** (number/address format), **`branding`**, and the scalar **`country`** column | Agency admin (self-service) |
| **L3** | Entity override | per-entity column — e.g. `rental.leases.settings` JSONB, `rental.leases.billing_mode` / `billing_anchor_date`, `financial.renter_accounts.billing_mode`, `user_management.users.preferred_language` | Agency operator |

> **Per-knob "Storage" column convention (below):** L0 = the "Code location" column; L1 = `regulatory_profiles.config` JSONB (path noted where populated; mostly empty today); the **Storage** column gives the L2 path (relative to the `settings` JSONB unless a sibling column is named) and any L3/dedicated-table store. Paths use `>` for JSONB nesting, `(col)` for a dedicated column, `(table)` for a dedicated table.

Resolution walks `Initial` (L0) → `Layers` (L1, L2, L3) in order, calling a type-specific `Merge` for each non-nil contribution. The contract is the generic `customizations.Resolve[T]`:

- `internal/shared/customizations/resolver.go:77` — `func Resolve[T any](ctx, spec Spec[T]) (T, error)`
- `Spec[T]` (`resolver.go:48`): `Initial T` (L0 floor, always returned), `Layers []LayerFunc[T]` (ordered L1/L2/L3), `Merge MergeFunc[T]`, `Name string`.
- `LayerFunc[T]` (`resolver.go:38`): `func(ctx) (*T, error)` — a `nil` return skips the layer ("no opinion").

> There are no functions literally named `PlatformDefault`/`CountryPack`/`TenantOverride`/`EntityOverride`. Each concrete resolver supplies L0 as its `Spec.Initial` and L1/L2/L3 as ordered `LayerFunc` closures (e.g. `l1FromPack`, `l2FromTenant` in the fee-catalog resolver).

**L4 / runtime — operator overrides.** [`01-framework-proposal.md` §"Operator overrides — runtime adjustments with audit"](./01-framework-proposal.md) (added v5) defines a layer *distinct* from the L0–L3 config cascade: an operator edits a **generated** document line at runtime, supplies a required reason, captured in `financial.operator_overrides` (original, new, reason, user, timestamp). This is a per-document mutation, not policy config, and does **not** flow through `Resolve[T]`. **Status: designed-not-shipped** — no `operator_overrides` table or `OperatorOverride` Go type exists in the codebase yet. It is listed here only for completeness; it does not appear in the per-group knob tables below.

The authoritative overridability contract (which layer may set which knob) is the "governance/contract table" in [`01-framework-proposal.md` §"Which layers can override which knobs"](./01-framework-proposal.md). This document is the **code-verified** companion to that table.

### Legend

- **Levels** — layers the knob actually resolves through today (shipped), with `(designed)` marking layers the framework intends but hasn't wired.
- **Resolver** — `Resolve[T]`-backed (named), a dedicated resolver, or *direct read* (no resolver — read straight off the struct/column).
- **API** — ✓ there is an HTTP endpoint/field to set it at L2; ✗ none; *(admin)* only via the platform-admin full-tenant `PUT /tenants/:id`.
- **UI** — ✓ an agency-facing control exists in the frontend; ✗ none (or read-only display).
- **Status** — `shipped` / `partial` (e.g. resolver + API but no UI) / `designed` (not shipped).

---

## Financial

| Knob (Go field / JSON key) | Levels | L0 default | Code location | Storage (L1/L2/L3) | Resolver | API | UI | Status |
|---|---|---|---|---|---|---|---|---|
| Billing basis (`PaymentProfile.Basis` / `basis`) | L0,L2,L3, L1(designed) | `advance` | `rental/domain/payment_profile.go:129`; default `payment_profile.go:317` (`DefaultPaymentProfile`) | L2 `settings>lease_defaults.payment_profile.basis`; L3 `rental.leases.settings` | `LeaseSettingsResolver` → `customizations.Resolve[PaymentProfile]` (`rental/application/services/lease_settings_resolver.go:77`) | ✓ `PATCH /tenants/current/lease-defaults` (`payment_profile.basis`) | ✓ `LeaseDefaultsEditor.vue` (`ldp-basis`) | shipped |
| Payment frequency (`PaymentProfile.Frequency` / `frequency`) | L0,L2,L3, L1(designed) | `monthly` | `rental/domain/payment_profile.go:133`; enum `rental/domain/lease_terms.go:19` | L2 `settings>lease_defaults.payment_profile.frequency`; L3 `rental.leases.settings` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`payment_profile.frequency`) | ✓ `LeaseDefaultsEditor.vue` (`ldp-frequency`) | shipped |
| Due day (`PaymentProfile.DueDay` / `due_day`) | L0,L2,L3, L1(designed) | `1` | `rental/domain/payment_profile.go:138` | L2 `settings>lease_defaults.payment_profile.due_day`; L3 `rental.leases.settings` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`due_day`, 1..31) | ✓ `LeaseDefaultsEditor.vue` (`ldp-due-day`) | shipped |
| Due-day overflow (`PaymentProfile.DueDayOverflow` / `due_day_overflow`) | L0,L2 (tenant-only per D7) | `clamp` | `rental/domain/payment_profile.go:142`; enum `:56` | L2 `settings>lease_defaults.payment_profile.due_day_overflow` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`due_day_overflow`) | ✓ `LeaseDefaultsEditor.vue` (`ldp-overflow`) | shipped |
| Grace days (`PaymentProfile.GraceDays` / `grace_days`) | L0,L2,L3, L1(designed) | `nil` → `0` effective (`EffectiveGraceDays`) | `rental/domain/payment_profile.go:158`; `:180` | L2 `settings>lease_defaults.payment_profile.grace_days`; L3 `rental.leases.settings` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`grace_days`, 0..31) | ✓ `LeaseDefaultsEditor.vue` (`ldp-grace-days`) | shipped |
| Rolling-invoice lead time (`PaymentProfile.LeadTimeDays` / `lead_time_days`) | L0,L2,L3, L1(designed) | `14` (`DefaultLeadTimeDays`) | `rental/domain/payment_profile.go:169`; const `:175`; `:190` | L2 `settings>lease_defaults.payment_profile.lead_time_days`; L3 `rental.leases.settings` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`lead_time_days`, 0..90) | ✗ **no control** | **superseded** by `renter_generation_schedule` (axis F) — still live until the River sweeper reads the new knob; then vestigial |
| First payment — deposit months (`FirstPaymentConfig.DepositMonths` / `deposit_months`) | L0,L2,L3, L1(designed) | `2` | `rental/domain/payment_profile.go:83`; default `:324` | L2 `settings>lease_defaults.payment_profile.first_payment.deposit_months`; L3 `rental.leases.settings` | `LeaseSettingsResolver` (`mergeFirstPayment`) | ✓ lease-defaults patch (`first_payment.deposit_months`) | ✓ `LeaseDefaultsEditor.vue` (`ldp-deposit-months`) | shipped |
| First payment — prepaid rent months (`FirstPaymentConfig.PrepaidRentMonths` / `prepaid_rent_months`) | L0,L2,L3, L1(designed) | `nil` → cadence-derived (`EffectivePrepaidRentMonths`) | `rental/domain/payment_profile.go:91`; `:106` | L2 `settings>lease_defaults.payment_profile.first_payment.prepaid_rent_months`; L3 `rental.leases.settings` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`first_payment.prepaid_rent_months`) | ✓ `LeaseDefaultsEditor.vue` (`ldp-prepaid-months`) | shipped |
| First payment — fee codes (`FirstPaymentConfig.FeeCodes` / `fee_codes`) | L0,L2,L3, L1(designed) | `[]` (empty) | `rental/domain/payment_profile.go:97` | L2 `settings>lease_defaults.payment_profile.first_payment.fee_codes`; L3 `rental.leases.settings` | `LeaseSettingsResolver` | ✓ lease-defaults patch (`first_payment.fee_codes`; validated vs catalog) | ✓ `LeaseDefaultsEditor.vue` (`ldp-fee-codes`) | shipped |
| First-payment composition (conditional, `applies_when`-guarded rules) | L1(designed),L2(designed),L3(designed) | unconditional zero-fee fallback | designed in [`01-` §"Conditional compositions"](./01-framework-proposal.md); predicate parser `shared/customizations/applies_when.go`; `CatalogFee.AppliesWhen` `tenant/domain/lease_defaults.go:135` | not yet stored (designed) — would ride `settings>lease_defaults` + pack `config.defaults` | — (composition resolver designed) | ✗ | ✗ | designed |
| Fee catalog (`LeaseDefaults.FeeCatalog` `[]CatalogFee` / `fee_catalog`) | L0,L1,L2 | `DefaultFeeCatalog()` — 3 Ivorian fees (`agency_fee` 50000, `registration_fee` 25000, `notary_fee` 30000 XOF) | struct `tenant/domain/lease_defaults.go:89`; default `:297` | L1 `regulatory_profiles.config.defaults.fee_catalog` (empty today); L2 `settings>lease_defaults.fee_catalog` | **`FeeCatalogResolver`** (`tenant/application/resolvers/fee_catalog_resolver.go:124`; L0 `DefaultFeeCatalog`, L1 `l1FromPack`, L2 `l2FromTenant`; merge-by-code `:188`) | ✓ `PUT /tenants/current/lease-defaults/fee-catalog` (full replace) | ✓ `FeeCatalogEditor.vue` / `FeeRowForm.vue` | shipped |
| Fee calculation kind (`CatalogFee.DefaultKind` / `default_kind`) | L0,L1,L2 | `fixed` | `tenant/domain/lease_defaults.go:108` (enum: `fixed`\|`percent_of_monthly_rent`\|`percent_of_base`\|`fixed_per_unit`\|`operator_input`) | L1 pack `config.defaults.fee_catalog[].default_kind`; L2 `settings>lease_defaults.fee_catalog[].default_kind` | via `FeeCatalogResolver` | ✓ fee-catalog PUT (`default_kind`) | ✓ `FeeRowForm.vue` (kind select) | shipped |
| Fee percent base (`CatalogFee.Base` / `base`) | L0,L1,L2 | `monthly_rent` | `tenant/domain/lease_defaults.go:114` (enum `monthly_rent`\|`monthly_rent_times_lease_months`\|`invoice_total`) | L2 `settings>lease_defaults.fee_catalog[].base` (round-trips; no UI) | via `FeeCatalogResolver` | ✓ fee-catalog PUT (round-trip) | ✗ (not in row editor) | partial |
| Commission eligibility per fee (`CatalogFee.CommissionEligible` / `commission_eligible`) | L0,L1,L2 | `false` | `tenant/domain/lease_defaults.go:122` | L2 `settings>lease_defaults.fee_catalog[].commission_eligible` | via `FeeCatalogResolver`; consumed by `Invoice.CommissionableBase()` (`financial/domain/commission.go:58`) | ✓ fee-catalog PUT (round-trip) | ✗ | partial |
| Commission base (which line kinds are commissionable) | L0 (code) | rent + prepaid rent + key money eligible; deposits/penalties/fees/taxes not | `financial/domain/commission.go:24` (`IsCommissionEligibleLineKind`), `:58` (`CommissionableBase`) | L0 code only — not stored (L2 config designed) | *direct* (computed from line kinds, not config) | ✗ | ✗ (`CustomizationsFinancial.vue` has a stub section only) | shipped (as code); L2 config **designed** |
| Commission rate (per engagement) (`ManagementAgreement.*CommissionPercentage`) | per-engagement (L3-like), historical overrides | none | `owner/domain/agreement.go:99` (`LettingCommissionPercentage`, `RenewalCommissionPercentage`, `SaleCommissionPercentage`); type enum `owner/domain/entities.go:210`; `financial/domain/historical_commission_rate.go:18` | `owner.management_agreements` (cols) + `financial.historical_commission_rates` (table) — per-engagement, not tenant config | `CommissionLookupService.GetRateAt` (`financial/application/services/commission_lookup_service.go:21`) | ✓ per-engagement endpoints (not a tenant-settings knob) | ✓ per-engagement (`EngagementEditView.vue`), not agency-wide config | shipped (per-engagement) |
| Payment method catalog (`TenantSettings.PaymentMethodCatalog` `[]PaymentMethodDef` / `payment_method_catalog`) | L0,L1,L2 | universal subset (cash, bank_transfer, bank_deposit, card, check, other) via `configs/financial/payment-methods.yaml` | type `shared/customizations/payment_method.go:29`; field `tenant/domain/tenant.go:154` | L0 `configs/financial/payment-methods.yaml`; L1 `regulatory_profiles.config.payment_methods`; L2 `settings>payment_method_catalog` | **`PaymentMethodCatalog.ListForTenant`** / `MergePaymentMethodsByCode` (`financial/application/services/payment_method_catalog.go`; L0+L1 `GetPaymentMethodsForTenant`+L2 settings) | ✓ `GET`/`PUT /tenants/current/payment-method-catalog` | ✓ `PaymentMethodCatalogEditor.vue` / `PaymentMethodAddForm.vue` | shipped |
| Owner-statement attribution mode (`AccountingSettings.OwnerStatementAttributionMode` / `owner_statement_attribution_mode`) | L0,L2, L1/L3(reserved) | `clearance` (`DefaultOwnerStatementAttributionMode`) | `tenant/domain/tenant.go:118` | L2 `settings>accounting.owner_statement_attribution_mode` | **`customizations.Resolve[string]`** (`SqlcTenantRepository.GetOwnerStatementAttributionMode`; axis A1 reference migration) | ✓ `PATCH /tenants/current/accounting-settings` | ✓ `AccountingSettings.vue` (`as-attribution-mode`) | shipped |
| Renter generation schedule (`GenerationSettings.RenterGenerationSchedule` / `renter_generation_schedule`) | L0,L2, L1/L3(reserved) | `{absolute, day 25}` (`DefaultRenterGenerationSchedule`) — **flips** legacy relative-14 | type `shared/scheduling/generation_schedule.go`; field `tenant/domain/tenant.go` (`GenerationSettings`) | L2 `settings>generation.renter_generation_schedule` (explicit only; `lead_time_days` not auto-promoted) | **`customizations.Resolve[GenerationSchedule]`** (`SqlcTenantRepository.GetRenterGenerationSchedule`; axis F) | ✓ `GET`/`PATCH /tenants/current/generation-schedules` | ✓ `GenerationScheduleEditor.vue` (in `AccountingSettings`) | **consumed** by the River renter sweeper (`recurringPlanAdapter` → `EffectiveSchedule.DuePeriodsToIssueWithSchedule`), gated by `invoice_generation_enabled`; UI = axis D |
| Owner generation schedule (`GenerationSettings.OwnerGenerationSchedule` / `owner_generation_schedule`) | L0,L2, L1/L3(reserved) | `{absolute, day 28}` (`DefaultOwnerGenerationSchedule`) — **changes** legacy day-5 | type `shared/scheduling/generation_schedule.go`; field `tenant/domain/tenant.go` (`GenerationSettings`) | L2 `settings>generation.owner_generation_schedule` (explicit only; `statement_day_of_month` not auto-promoted) | **`customizations.Resolve[GenerationSchedule]`** (`SqlcTenantRepository.GetOwnerGenerationSchedule`; axis F) | ✓ `GET`/`PATCH /tenants/current/generation-schedules` | ✓ `GenerationScheduleEditor.vue` (in `AccountingSettings`) | **consumed**: seeds the auto-provisioned `monthly_owner_statements` cron (`ProvisionOwnerStatementSchedules` → `ToCron`); run by `OwnerStatementScheduleActionHandler` → `GenerateScheduledStatements` (persists record + PDF; smart period). UI = axis D |
| Statement day of month (`LeaseDefaults.StatementDayOfMonth` / `statement_day_of_month`) | L0,L2 | `5` (`EffectiveStatementDayOfMonth`) | `tenant/domain/lease_defaults.go:241`; `:248` | L2 `settings>lease_defaults.statement_day_of_month` | *direct read* | ✓ lease-defaults patch (`statement_day_of_month`, 1..28) | ✗ | **superseded** by `owner_generation_schedule` (axis F) — still drives the Temporal schedule until the River owner job + Temporal retirement land; then vestigial |
| Renter — allow partial payments (`RenterPaymentPolicy.AllowPartialPayments` / `allow_partial_payments`) | L0,L2 | `nil` → ON | `tenant/domain/tenant.go:183`; accessor `:189`; policy under `TenantSettings.RenterPayment` (`tenant.go:177`, JSON key **`renter_payment`**) | L2 `settings>renter_payment.allow_partial_payments` | **`GetRenterPaymentPolicy`** (repo getter; A1) — consumers read via the getter, not the struct | ✓ `PATCH /tenants/current/renter-payment-policy` | ✓ `AccountingSettings.vue` (`renterPolicy.allowPartialPayments`) | shipped |
| Renter — allow overpayment (`RenterPaymentPolicy.AllowOverpayment` / `allow_overpayment`) | L0,L2 | `nil` → ON | `tenant/domain/tenant.go:184`; accessor `:195` | L2 `settings>renter_payment.allow_overpayment` | **`GetRenterPaymentPolicy`** (repo getter; A1) | ✓ renter-payment-policy patch | ✓ `AccountingSettings.vue` (`renterPolicy.allowOverpayment`) | shipped |
| Currency (`TenantSettings.Currency` / `currency`) | L0,L1 shipped; L2(admin) | `XOF` (`PlatformDefaultCurrency`) | field `tenant/domain/tenant.go:129`; resolver `tenant/application/resolvers/currency_resolver.go:36`,`:67` | L1 `regulatory_profiles.config` (via CurrencyResolver); L2 `settings>currency` (admin-only write) | **`CurrencyResolver`** (L0+L1) for the catalog path; **`GetTenantCurrency`** repo getter (Settings→Localization→XOF, A1) for the renter-service read path | *(admin)* `PUT /tenants/:id` full settings | ✗ (read-only `RegionalSettingsCard.vue`) | partial |
| Tax / VAT rate (`BillingInfo.TaxRate` / `tax_rate`) | L0,L2, L1(designed), L3(existing per-txn) | `0` | `tenant/domain/tenant.go:301` | L2 **`tenant.organizations.billing_info`** JSONB (col) `>tax_rate` | *direct read* | *(admin)* `PUT /tenants/:id` (`billing_info.tax_rate`) | ✗ (agency); platform-admin tenant edit only | partial |

---

## Legal & Regulatory

| Knob (Go field / JSON key) | Levels | L0 default | Code location | Storage (L1/L2/L3) | Resolver | API | UI | Status |
|---|---|---|---|---|---|---|---|---|
| Regulatory profile / country pack selection (`TenantSettings.RegulatoryProfile` / `regulatory_profile`) | L2 (points at the L1 pack) | none | field `tenant/domain/tenant.go:132`; profile struct `shared/domain/workflow.go:77`; config `:110` | L2 `settings>regulatory_profile`; the pack itself: `tenant.regulatory_profiles` (table: `name`+`config`) | selection via `RegulatoryProfileRepository.GetMostSpecificByCountry` (`shared/domain/interfaces.go:204`); consumers read the tenant's value via **`GetRegulatoryProfile`** (repo getter, A1) | *(admin)* profile CRUD `/tenants/regulatory-profiles` (`tenant_routes.go`) | ✗ (platform-admin; `RegulatoryProfileHandler`) | shipped (selection); pack *content* mostly unpopulated |
| Country pack `Config.Defaults` (fee catalog, payment profile, first-payment, payment methods, currency) | L1 | `json.RawMessage` (empty today) | `shared/domain/workflow.go:112` | L1 **`tenant.regulatory_profiles.config`** JSONB `>defaults.*` (empty today) | consumed by all tenant resolvers via `CountryPackReader` (`fee_catalog_resolver.go:48`); reader `postgres_country_pack_reader.go` | *(admin)* profile CRUD | ✗ | partial (schema shipped; packs not populated beyond workflows) |
| Tenant country (`Tenant.Country` / `country`, ISO 3166-1 alpha-2) | set at tenant creation | `nil` (rollout window) | `tenant/domain/tenant.go:29` | **`tenant.organizations.country`** (varchar(2) col) | drives L1 pack selection | *(admin)* at creation | ✗ | shipped |
| Workflow stage overrides (`TenantWorkflowOverrides.EnabledStages` / `workflows`) | L0,L1,L2 | all stages enabled | `shared/domain/workflow.go:51`; resolve `:123` (`ResolveEffectiveWorkflow`) | L1 `regulatory_profiles.config` (workflow stages); L2 `settings>workflows` | `ResolveEffectiveWorkflow` (dedicated) | *(admin)* via tenant settings | partial (workflow config UI) | shipped |
| UI schemas / country-adaptive form fields (`RegulatoryProfileConfig.UISchemas` / `ui_schemas`) | L1 only (L2 designed) | empty (`UISchema{}`) | `shared/domain/workflow.go:113`; resolver `tenant/application/resolvers/ui_schema_resolver.go:59` | L1 **`regulatory_profiles.config.ui_schemas`** JSONB; L2 not yet stored (designed) | **`UISchemaResolver`** (L1-only; L2 deferred, design note `:94`) | ✓ read: `GET /customizations/ui-schemas[/:name]`; write *(admin)* via pack | ✗ (consumers render from schema) | partial (read path + resolver shipped; write = pack only) |
| Default dial / phone country code (`ui_schemas` → `phone.default_country_code`) | L1 | none (E.164 required) | pack `ui_schemas.phone`; handler `DialCodeHandler` | L1 `regulatory_profiles.config.ui_schemas.phone` | via `UISchemaResolver` / country pack | ✓ read `GET /customizations/dial-code` | ✗ | partial |
| Address schema (required/optional fields) (`AddressFormat` / `address_format`; pack `ui_schemas.property_address`) | L0,L1(designed),L2 | minimal (street/city/country) | `tenant/domain/tenant.go:233` (`AddressFormat`); pack schema in `01-`/`02-` | L1 `regulatory_profiles.config.ui_schemas.property_address`; L2 **`tenant.organizations.localization`** JSONB (col) `>address_format` | via `UISchemaResolver` (pack) + direct read (`AddressFormat`) | *(admin)* full settings | ✗ | partial |
| Lease activation gates (signed_at + first_payment + date window) | L0, L1(designed),L2(designed),L3(existing escape hatch) | signed_at required (unless `ImportGrandfatheredAt`) + `now∈[start,end]` | `rental/domain/lease.go:213` (`Lease.Activate`); first-payment gate at service layer | L0 code only — not stored (L1/L2 policy designed); L3 escape hatch `rental.leases.import_grandfathered_at` | *direct* (no activation-policy resolver) | ✗ | ✗ | shipped (hardcoded); configurability **designed** |

---

## Operations

| Knob (Go field / JSON key) | Levels | L0 default | Code location | Storage (L1/L2/L3) | Resolver | API | UI | Status |
|---|---|---|---|---|---|---|---|---|
| Lease numbering scheme (`LeaseNumberingScheme` — template / prefix / seq_reset / seq_padding) | L0,L2 | `LSE-{YYYY}{MM}{DD}-{RAND}` | `rental/domain/lease_numbering.go:26`; default `:95` | L2 **`tenant.lease_numbering_schemes`** (table; `replaced_at IS NULL` versioning) | *direct* | ✓ `GET`/`PUT /tenants/current/lease-numbering` (+ preview/confirm/history) | ✓ `LeaseNumberingSettings.vue` | shipped |
| Invoice numbering scheme | L0,L2 | per `tenant.numbering_schemes` (document_type=invoice) | consolidated numbering (see `01-` v3) | L2 **`tenant.numbering_schemes`** (table; `document_type='invoice'`) | *direct* | ✓ invoice-numbering endpoints | ✓ `InvoiceNumberingSettings.vue` | shipped |
| Renter-statement numbering scheme | L0,L2 | per `tenant.numbering_schemes` | consolidated numbering | L2 **`tenant.numbering_schemes`** (table; `document_type='renter_statement'`) | *direct* | ✓ statement-numbering endpoints | ✓ `RenterStatementNumberingSettings.vue` | shipped |
| Timezone (`TenantSettings.Timezone` / `timezone`) | L0, L1(designed), L2(admin) | `Africa/Dakar` (creation default); `UTC` floor | `tenant/domain/tenant.go:128`; creation default `tenant/application/services/tenant_service.go:~1388` | L2 `settings>timezone` (admin-only write) | *direct read* (no dedicated resolver) | *(admin)* full settings | ✗ (read-only `RegionalSettingsCard.vue`) | partial |
| Universal scheduler per-tenant config (`messaging.tenant_schedules.config`) | platform-def + per-tenant instance | per `schedule_definitions.default_config` | `messaging` module; `schedule_definitions` / `tenant_schedules` | L0 **`messaging.schedule_definitions.default_config`** (table); per-tenant **`messaging.tenant_schedules.config`** (table) | *direct* (two-layer, not `Resolve[T]`) | ✓ schedule endpoints | partial (scheduling UI) | shipped |
| Payment frequencies available (enum) | L0 (code) | monthly/bimonthly/quarterly/quadrimonthly/semi_annually/annually | `rental/domain/lease_terms.go:19` | L0 code only (not stored) | — | ✗ | ✗ | shipped (hardcoded enum; no weekly/custom) |
| Per-tenant feature flags (`TenantSettings.Features` / `features`) | L0,L2 | `{}` (empty) | `tenant/domain/tenant.go:131` | L2 `settings>features` (map) | *direct read* (merged ad-hoc; no uniform resolver) | partial (`temporal_enabled` only) | ✗ | partial (gap 4.2 in `00-`) |
| Temporal enablement (`TenantSettings.TemporalEnabled` / `temporal_enabled`) | L0,L2 | `true` | `tenant/domain/tenant.go:170` | L2 `settings>temporal_enabled` | *direct read* | *(admin)* `PATCH /tenants/:id/feature-flags` | ✗ (platform-admin only) | shipped |

---

## Identity & Access

| Knob (Go field / JSON key) | Levels | L0 default | Code location | Storage (L1/L2/L3) | Resolver | API | UI | Status |
|---|---|---|---|---|---|---|---|---|
| Primary language (`TenantSettings.PrimaryLanguage` / `primary_language`) | L0, L1(designed), L2(admin), L3 per-user | `fr` (creation); `en` floor | `tenant/domain/tenant.go:126` | L2 `settings>primary_language`; L3 `user_management.users.preferred_language` (col) | *direct read* | *(admin)* full settings | ✗ (read-only card) | partial |
| Supported languages (`TenantSettings.SupportedLanguages` / `supported_languages`) | L0,L2(admin) | `["en","fr"]` | `tenant/domain/tenant.go:127` | L2 `settings>supported_languages` | *direct read* (hardcoded `en`/`fr` enumeration downstream) | *(admin)* full settings | ✗ (per-template only) | partial (declared but not honored — gap 4.4 in `00-`) |
| User preferred language (`user.preferred_language`) | L3 (per-user) | tenant primary | user module | L3 **`user_management.users.preferred_language`** (col) | *direct* | ✓ user profile | ✓ user `SettingsView.vue` | shipped |
| Allow self-registration (`TenantSettings.AllowSelfRegistration` / `allow_self_registration`) | L0,L2 | config | `tenant/domain/tenant.go:124` | L2 `settings>allow_self_registration` | *direct read* | *(admin)* full settings | ✗ | partial |
| Default user role (`TenantSettings.DefaultUserRole` / `default_user_role`) | L0,L2 | config | `tenant/domain/tenant.go:125` | L2 `settings>default_user_role` | *direct read* | *(admin)* full settings | ✗ | partial |
| Max users (`TenantSettings.MaxUsers` / `max_users`) | L0 (plan),L2 | plan ceiling | `tenant/domain/tenant.go:130` | L2 `settings>max_users` (plan-derived) | *direct read* | *(admin)* subscription | partial | shipped |
| Role definitions (`user_management.roles`, per-tenant CRUD) | L0 templates (`configs/roles/*.yaml`),L2 | plan template seed | `configs/roles/*.yaml`; role CRUD (`user` module) | L0 `configs/roles/*.yaml`; L2 **`user_management.roles`** (table; `parent_role_id` inherit-and-override) | *direct* (inherit-and-override via `parent_role_id`) | ✓ `POST/GET/PUT/DELETE /roles` | ✓ `/roles` page (Create/Duplicate/Edit/Delete) | shipped |

---

## Branding & Communication

| Knob (Go field / JSON key) | Levels | L0 default | Code location | Storage (L1/L2/L3) | Resolver | API | UI | Status |
|---|---|---|---|---|---|---|---|---|
| Branding (logo, colors, fonts, letterhead) (`Branding` / `branding`) | L0,L2 | none | `tenant/domain/tenant.go:240` (`Branding`) | L2 **`tenant.organizations.branding`** JSONB (col) | *direct read* | ✓ tenant settings | ✓ `BrandingCard.vue` (logo/stamp upload, color pickers) | shipped |
| Document templates (HTML/Handlebars) (`documents_management.templates`) | L0 base,L2 clone-and-edit | platform base per type | `documents_management` module; `based_on_template_id` | L2 **`documents_management.templates`** (table; `based_on_template_id` inherit) | *direct* (inherit-and-override) | ✓ template CRUD | ✓ template UI (`TemplateSetupModal.vue`) | shipped |
| Number/date format (`Localization.NumberFormat`, `AddressFormat`) | L0,L2 | `,` decimal / space thousands / suffix (creation default) | `tenant/domain/tenant.go:226` (`NumberFormat`), `:213` (`Localization`) | L2 **`tenant.organizations.localization`** JSONB (col) `>number_format` / `>address_format` | *direct read* (date format derived from country, not stored) | *(admin)* full settings | ✗ | partial |
| Notification channels (enum) | L0 (code) | email, sms, in_app, push, webhook | `notifications/domain/notification.go:86` | L0 code only (fixed enum) | — | ✗ | ✗ | shipped (fixed enum) |
| Per-tenant notification channel preference per type | L0,L1(designed),L2(designed) | platform routing | designed (`00-` gap 4.5; `01-` contract table) | not yet stored (designed) | — | ✗ | ✗ | designed |

---

## Approvals

| Knob (Go field / JSON key) | Levels | L0 default | Code location | Storage (L1/L2/L3) | Resolver | API | UI | Status |
|---|---|---|---|---|---|---|---|---|
| Approval policies — registry knobs `approvals.<action>.*` (supersedes the designed `tenant.approval_policies` table). First: `approvals.lease_terms.mode` (`any_change` \| `off`, default `any_change`; compares default vs proposed lease-terms documents, prospect and direct leases). Follow-ups: `approvals.payouts.manager_limit`, `approvals.expenses.auto_approve_below`, `approvals.ledger_adjustments.second_approver_from` | L0,L1,L2 (no L3) | `any_change` (lease terms) | [`create-lease-ux-consolidation.md`](../agency/leases/create-lease-ux-consolidation.md) §6 | tenant settings (registry) | config snapshot | `/settings/config` | Settings → Workflows → Approvals | built (`approvals.lease_terms.mode`) |
| Proforma validity — `leasing.proforma_validity_days` (int 1–90, default 15): days a proforma sent to a prospect stays valid, and days an unsent draft may stay unchanged; when either lapses the hourly expiry sweep expires it and cancels its draft lease (unit released). The agent can extend a sent proforma | L0,L1,L2 (no L3) | 15 | [`create-lease-ux-consolidation.md`](../agency/leases/create-lease-ux-consolidation.md) §7 inc. 6 | tenant settings (registry) | config snapshot | `/settings/config` | schema form | built |
| Deposit holder — `leasing.deposit_custody_default` (enum `held_by_agency` \| `held_by_owner`, default `held_by_agency`): who holds the security deposit of a new lease, including imported ones; each lease keeps its own `deposit_custody`. An owner-held deposit is credited to the owner when collected and settled from the owner's balance at move-out | L0,L1,L2 (no L3; the lease field) | `held_by_agency` (CI: `held_by_owner`) | [`deposit-application-final-settlement-statement.md`](../agency/ledger/deposit-application-final-settlement-statement.md) §"Owner-held deposits" | tenant settings (registry); country pack `defaults.deposit_custody` | config snapshot + country pack reader | `/settings/config` | Billing › First invoice panel | built |
| Titles before names — `localization.party_titles` (bool, default on): renters, owners and prospects are named with their title (M., Mme…) on screens, in documents and in messages; off names everyone without it (titles stay stored) | L0,L1,L2 | on | — | tenant settings (registry); country pack `defaults.party_titles` | `sharedDomain.PartyTitlesShown` (bootstrap `partyTitlesAdapter`) + country pack reader; screens via `/settings/config/effective` | `/settings/config` | Documents & numbering › Templates | built |
| Pending approvals queue | runtime | — | per-consumer state (proforma version first) surfaced via My Work `WorkItemApprovalReader`; a shared `pending_approvals` table only when payouts need one | — | — | ✗ | My Work | planned |
| Payment allocation policy (FIFO / by-category / operator-directed) | L0,L1(designed),L2(designed),L3(designed) | penalty-last FIFO (see renter flexible-payment) | designed in [`01-` v5 §"Payment allocation policy"](./01-framework-proposal.md) | not yet stored (designed) | — | ✗ | ✗ | designed |

---

## Global feature flags

Platform-wide boolean/scalar toggles — **not** per the L0–L3 tenant cascade. **Storage/precedence (3-tier):** Go defaults `DefaultFeatureFlags()` (`internal/shared/config/feature_flags.go:78`) **<** the seed file **`configs/features/feature_flags.json`** (27 keys, loaded via `LoadFromFile`, `:234`) **<** environment variables (applied by `applyEnvOverrides`/`InitializeFlags`, `:477`), into the `FeatureFlags` struct (`:13`). Env-var names are the explicit per-flag strings parsed in `applyEnvOverrides` (e.g. `INVOICE_GENERATION_ENABLED`, `ASYNC_PAYMENT_CLEARANCE_ENABLED`, `USE_GRPC_FINANCIAL`), NOT a mechanical uppercase of the JSON key. No per-tenant flag mechanism today (gap 4.2 in `00-`) — the lone per-tenant exception is `TenantSettings.TemporalEnabled` (see Operations group).

| Flag (JSON key) | Go field | Default | Accessor | Notes |
|---|---|---|---|---|
| `financial.invoice_generation_enabled` | `InvoiceGenerationEnabled` | **`true`** (go-live; was `false`) | `IsInvoiceGenerationEnabled` (`feature_flags.go:390`) | Go-forward invoice-first generation (renter rolling sweeper + owner statements); now default ON across Go/JSON/env.template + deploy workflows; per-env `INVOICE_GENERATION_ENABLED` can force OFF |
| `async_payment_clearance_enabled` | `AsyncPaymentClearanceEnabled` | `false` | `IsAsyncPaymentClearanceEnabled` (`:406`) | Async clearance for `settles_async` methods |
| `ocr_enabled` | `OCREnabled` | `false` | `IsOCREnabled` (`:397`) | OCR feature gate |
| `self_signup_enabled` | `SelfSignupEnabled` | `false` | `IsSelfSignupEnabled` (`:382`) | Agency self-signup |
| `use_grpc_financial` / `_auth` / `_notify` / `_property` / `_user` / `_listing` | `UseGRPCFor*` | `false` | `IsGRPCEnabledForFinancial`, `ShouldUseGRPC` | gRPC migration toggles |
| `grpc_traffic_percent` | `GRPCTrafficPercent` | `0` | `GetGRPCTrafficPercent` (`:413`) | Traffic split 0–100 |
| `grpc_server_enabled` / `_port` / `_address` | `GRPCServer*` | `false` / `9090` / `localhost:9090` | — | gRPC server config |
| `enable_fallback`, `fallback_timeout`, `circuit_breaker_threshold` | `EnableFallback`, `FallbackTimeout`, `CircuitBreakerThresh` | `true` / `5s` / `5` | — | Fallback/circuit-breaker |
| `enable_metrics`, `enable_tracing`, `log_grpc_requests`, `log_grpc_responses` | monitoring fields | `true`/`false`/`true`/`false` | — | Observability |
| `enable_load_testing`, `max_concurrency` | `EnableLoadTesting`, `MaxConcurrency` | `false` / `100` | — | Perf testing |
| `enable_compression`, `connection_pooling`, `max_connections`, `keepalive_time`, `keepalive_timeout` | perf-opt fields | `true`/`true`/`50`/`30s`/`5s` | — | gRPC transport tuning |

> Note: `IsInvoiceGenerationEnabled` is the single most load-bearing flag for the invoice-first go-forward flow — default OFF in prod; flipped per-env for the rolling-generator path.

---

## Gaps

### A. Cascade-resolved knobs lacking tenant-settings UI (and sometimes API)

| Knob | API | UI | Nature of gap |
|---|---|---|---|
| `lead_time_days` | ✓ | ✗ | Resolver + L2 API both shipped; **no frontend control** anywhere (`LeaseDefaultsEditor.vue` omits it). Agencies cannot self-serve the "~2 weeks ahead" rolling-generation lead time. |
| `fee.base` (percent base) | ✓ | ✗ | Round-trips via fee-catalog PUT but `FeeRowForm.vue` exposes no base selector. |
| `fee.commission_eligible` | ✓ | ✗ | The shipped L2 commission-base mechanism, but no UI toggle — can't mark a fee commissionable from the editor. |
| `statement_day_of_month` | ✓ | ✗ | In lease-defaults API; no settings control. |
| `currency` | (admin) | ✗ | `CurrencyResolver` is L0+L1 only; L2/L3 deferred. UI is a read-only card (`RegionalSettingsCard.vue`). |
| `timezone`, `primary_language`, `supported_languages` | (admin) | ✗ | Editable only via platform-admin full-tenant `PUT /tenants/:id`; agency-facing card is read-only. `supported_languages` is declared but not honored by the hardcoded `en`/`fr` enumeration (gap 4.4). |
| `tax_rate` | (admin) | ✗ | On `BillingInfo`; agency has no self-serve control, no resolver, no L1 cascade. |
| Commission base / rules | ✗ | ✗ (stub) | `CustomizationsFinancial.vue` has a placeholder `commission` section with no control; L2 commission-base config is designed-not-shipped. |

### B. Hardcoded at L0 that the framework intends to make L1/L2 configurable

- **Fee catalog defaults** (`DefaultFeeCatalog`, `lease_defaults.go:297`) — three Ivorian fees baked at L0; framework intends these move to the `cote_d_ivoire` L1 pack (`DefaultFeeCatalog()` returns empty once packs are populated). Pack `Config.Defaults` schema exists but is unpopulated beyond workflow stages.
- **Country pack `Config.Defaults` / `UISchemas`** (`workflow.go:112-113`) — JSONB fields shipped but empty; no concrete `cote_d_ivoire` / `ghana` packs seeded yet. L1 is the biggest un-exercised layer.
- **Lease activation gates** (`lease.go:213`) — signed_at / first-payment / date-window rules hardcoded; `01-` contract table marks these L0→L1→L2(limited)→L3, none wired.
- **Payment frequency enum** (`lease_terms.go:19`) — fixed six values; no weekly/custom (gap 3.2).
- **Notification channels** (`notification.go:86`) — fixed five-channel enum; per-tenant channel-preference-per-type is designed-not-shipped (gap 4.5).
- **Phone formatter / i18n locale list** — West-African-only formatter and hardcoded `en`/`fr` switch (gaps 3.7, 3.8 in `00-`).
- **First-payment composition resolver** (conditional `applies_when` rules), **operator overrides (L4/runtime)**, **approval policies**, **payment allocation policy** — all designed in `01-` but not shipped; the `applies_when` predicate vocabulary (`shared/customizations/applies_when.go`) is the only part landed.

### C. Resolvers wired but L1 unexercised

`FeeCatalogResolver`, `CurrencyResolver`, `UISchemaResolver`, and the payment-method merge all read L1 via `CountryPackReader` — but the production reader resolves against packs whose `Defaults`/`UISchemas` are empty, so L1 currently contributes nothing. `LeaseSettingsResolver` reserves L1 entirely (PR-3, per code comment). Populating country packs is the highest-leverage next step (per `00-` §8).
