# Agency Customizations — Inventory of Current State

**Status:** Final — baseline for framework design. Will be revisited when the framework lands.
**Author:** Platform engineering
**Scope:** Current codebase surface area for agency-level customization
**Date:** 2026-06-18

## Revision History

| Date | Change |
|---|---|
| 2026-06-18 | Initial inventory based on parallel codebase survey |
| 2026-06-18 | Restructured to lead with platform defaults (§1) before customization layers. Added `configs/financial/payment-methods.yaml` to inventory. Corrected the RegulatoryProfile claim — table is populated (`west_africa_default` covering 13 countries with workflow stage configs), not empty. Renumbered subsequent sections. |
| 2026-07-03 | §1.6 addendum reflecting the framework proposal's v8 revision — country packs now carry `ui_schemas` alongside data defaults; modules render forms by iterating over the resolved schema. Points readers at the new companion doc `02-country-adaptive-forms.md` for concrete per-country field mappings. |
| 2026-06-18 | Corrected the role-customization claim — `user_management.roles.tenant_id` is nullable + full CRUD endpoints exist + DB shows 84 tenant-scoped copies of `agency_admin` (each agency owns its roles). Added §2.7 Per-tenant role customization with the actual CRUD surface + UI affordances (Create / Duplicate / Edit / Delete). Demoted the gap 4.3 from "per-tenant role customization missing" (false) to "role base-template propagation across existing tenants" (real but low priority). Also expanded §2.4 to call out `based_on_template_id` as the inherit-from-base mechanism for document templates — the second of two canonical inherit-and-override patterns (the first being roles). |
| 2026-06-18 | Cross-referenced `docs/proposals/agency/payments/payment-method-catalog-phase-2/README.md` in §1.4 — Phase 2 (DB-backed per-tenant payment catalog) is designed but not yet shipped. The framework should reference + extend it rather than re-spec the same surface. Added a process note (and a memory entry) to check `docs/proposals/` and `docs/implementation/` for prior design work before claiming gaps. |
| 2026-08-16 | §1.4 reconciled with the Phase 2 **Option 2** decision — payment methods resolve via the customizations resolver (L0→L1 country pack→L2 tenant), **not** a standalone `financial.payment_methods` table/sentinel-UUID (that recommendation is withdrawn). Fixed the stale catalog file ref (`financial/…/payment_method_catalog.go`, not `rental/…/payment_service.go`). Noted the country-level granularity gap (MTN MoMo GH vs CI) is now closed by per-country packs. Stage A shipped. |
| 2026-07-25 | Cross-referenced new companion doc [`03-civ-agency-validation.md`](./03-civ-agency-validation.md) — a real Ivorian agency's operational rules (facture proforma / premier paiement, pas-de-porte, renouvellement bail professionnel) plus two composition-matrix screenshots (first invoice + renewal, cross-tabulated by lease type × residential rent-band track) plus a round-2 clarification pass applied as validation input against `01-framework-proposal.md` v8. Eight gaps surfaced: operator-selects-between-alternatives, stamp-duty parameterization, `operator_input` calculation kind, discretionary commission rates, discount-lines as first-class primitives, proforma-vs-invoice artifact-lifecycle split (elevated to ship in v9 — proforma is sent PRIOR to first invoice, must be first-class), renewal-composition-per-first-payment-track predicate, per-composition-rule fee calculation override. Three new system codes for the shipped `cote_d_ivoire` pack (`application_fee`, `recurring_fees` — renamed from earlier `charges_locatives` per agency, plus explicit `security_deposit` + `prepaid_rent` catalog entries). |
| 2026-07-25 | Cross-referenced new companion doc [`04-agency-settings-ux.md`](./04-agency-settings-ux.md) — UX proposal for exposing the growing set of framework primitives to agencies without a proportional growth in settings-page burden. Introduces a four-layer knob-classification model (country pack / agency settings / per-lease / per-proforma) that pushes most knobs OFF the settings page and into contextual editing at the moment of use. The small remainder (~6 knob categories) lives on a preview-driven settings surface with diff-from-default visualization + a secondary Advanced tab for invariant-approval knobs that don't render on invoices. Load-bearing property: new framework primitives surface as new preview details on existing surfaces, not as new UI pages. Supersedes §"Settings UI mockups" in `01-framework-proposal.md`. |
| 2026-08-01 | Cross-referenced [`05-fee-calculation-engine.md`](./05-fee-calculation-engine.md) (fee `FeeCalculator` design + three-module interaction map), [`06-invoice-centric-impact.md`](./06-invoice-centric-impact.md), and [`07-retire-invoice-module.md`](./07-retire-invoice-module.md). `06` defines the purpose of the `financial` (general ledger: transactions→projector→ledger), `rental` (operational rent sub-ledger: rent_payments + period-index/applications/clearance), and `invoice` (dead-as-entity PDF renderer) modules, and frames the go/no-go on the invoice-centric re-architecture — dominant cost is a full legacy payment-import rewrite; the lower-cost grain-aligned alternative keeps `rent_payments`. `07` is the PR-ready plan to retire the `invoice` module (separable, low-risk, no data migration). |

## Purpose

This document inventories **what's currently customizable per agency, what's currently hardcoded, and what plumbing exists vs. needs to be built** in the MAAGI codebase. It is **not a proposal** for a new framework — it's the factual foundation a proposal will build on.

Motivating example: payments in Côte d'Ivoire have a specific "first payment" composition (`security_deposit + agency_fee + application_fee + official_stamp_fee`) that doesn't generalize. Senegal might need `cadastre_fee` instead of `notary_fee`; Ghana has no `official_stamp_fee` and might pay rent in GHS not XOF; Kenya pays everything via M-Pesa not bank transfer. The platform was built with one country's defaults baked into many layers; expanding to others requires both **identifying the bake-in points** and **understanding the customization plumbing that already exists** so we extend rather than parallel-build.

## Methodology

Four parallel codebase surveys focused on:

1. **Configuration surfaces** — where can agencies override defaults today
2. **Hardcoded business rules** — what's baked in that some agencies may need different
3. **Locale / currency / regional assumptions** — what is country-portable today vs. not
4. **Existing per-tenant customization patterns** — the merge / override mechanisms already in use

Findings consolidated into the sections below. File paths reference the snapshot of `origin/main` at branch creation time (commit `092b1fa5`).

A round of feedback after the initial inventory uncovered material I'd missed (notably `configs/financial/payment-methods.yaml` and the actively-seeded `tenant.regulatory_profiles` table). This revision leads with the **platform defaults inventory** before any discussion of tenant overrides, so the foundation is clear before talking about how agencies vary from it.

---

## 1. Platform Defaults — What the Platform Ships With

This section inventories every place the platform sets a default that an agency *might* eventually want to vary. It's the "out-of-the-box" snapshot — what a brand-new tenant inherits before any customization. Section 2 covers the override mechanisms layered on top.

### 1.1 Runtime environment configuration (`configs/app/*.yaml`)

Per-environment platform defaults: development, staging, production, plus Go-version-specific variants. These are NOT per-tenant — they configure the platform binary itself.

| File | Key sections | Per-tenant relevance |
|---|---|---|
| `configs/app/development.yaml` | server, database, redis, auth (jwt_secret, jwt_expiry, bcrypt_cost, max_login_attempts, lockout_duration), file_storage (provider, max_file_size, allowed_extensions) | Platform-only |
| `configs/app/production.yaml` | Same shape, production values | Platform-only |
| `configs/app/staging-go-1.25.yaml`, `production-go-1.25.yaml` | Same + Go-1.25-tuned values | Platform-only |
| `configs/performance/gc-config.yaml` | GC tuning | Platform-only |

**Notable platform-level defaults relevant to agency behaviour:**

- `auth.max_login_attempts: 10`, `auth.lockout_duration: 5m` — security policy applied uniformly across all agencies
- `auth.jwt_expiry: 24h`, `auth.refresh_token_expiry: 7d` — session length is fixed platform-wide
- `auth.session_timeout: 8h` — idle session expiry
- `file_storage.max_file_size: 10MB` (dev) — upload ceiling
- `file_storage.allowed_extensions: [.jpg, .jpeg, .png, .gif, .pdf, .doc, .docx, .xlsx, .xls, .txt]` — what agencies can upload as documents/images

None of these are tenant-overridable today. Most don't need to be (security policy applies uniformly), but `max_file_size` and `allowed_extensions` are plausibly per-tenant concerns at scale.

### 1.2 Feature flags (`configs/features/feature_flags.json`)

47 platform-wide boolean toggles. Loaded at startup; consulted at runtime by the modules that own each flag.

Categories:
- **Infrastructure** — `use_grpc_*`, `grpc_server_enabled`, `grpc_traffic_percent`, fallback timeouts, circuit breaker thresholds (~12 flags)
- **Event-driven ledger** — `event_driven_ledger_*_enabled` for 16 modules
- **Feature gates** — `ocr_enabled`, `self_signup_enabled`, `async_payment_clearance_enabled`, `recurring_fees_ui_enabled`, etc.

**All platform-wide.** No per-tenant feature flag mechanism today (see gap 4.2 in §4).

Plus `configs/features/grpc_deployment.yaml` — gRPC migration rollout tuning, platform-only.

### 1.3 Role + permission templates (`configs/roles/*.yaml`)

Three plan-tied templates that act as the **platform seed** for per-tenant role customization:

| Template | Tier | Roles included | Restrictions |
|---|---|---|---|
| `real-estate-starter.yaml` | Free / entry | agency_owner, agency_admin, basic operator roles + external (owner, renter) | Lower user caps, no advanced features |
| `real-estate-professional.yaml` | Mid | + leasing_agent, property_agent, maintenance_coordinator | Mid caps |
| `real-estate-enterprise.yaml` | Top | + regional roles, financial roles | Unlimited caps |

Each role specifies permissions as resource:action pairs (e.g. `users:read`, `properties:*`, `*:*`) plus metadata (category, organization_level, ui_profile).

**At tenant creation**, the chosen plan template populates the tenant's `user_management.roles` table — each role becomes a per-tenant row with `tenant_id = <new_tenant>`. From that point on the platform YAML is purely a seed: changes to YAML don't propagate to existing tenants.

**After tenant creation, roles are fully customizable** — see §2.7 for the per-tenant role customization plumbing (CRUD API, `parent_role_id` hierarchy, UI Create / Duplicate / Edit / Delete).

### 1.4 Payment methods catalog (`configs/financial/payment-methods.yaml`)

10 platform-defined payment methods, loaded at startup by `PaymentMethodCatalog` (`internal/modules/financial/application/services/payment_method_catalog.go`, `//go:embed assets/payment-methods.yaml`).

**Status of customization work**: Phase 1 (YAML catalog) shipped. **Phase 2 shipped via Option 2** (resolver, no table) — Stage A (enum/DTO) + Stage B (L0→L1→L2 resolver read path) in #633, Stage C (per-tenant + country-pack overrides + editor + catalog-based validation) in #634 (2026-08-16). B1 (L0 slim) + Stage D (descriptor-driven FE fields) deferred.

> **Decision (2026-08-16): Phase 2 folds payment methods into the customizations resolver (Option 2), superseding the standalone-table design** in `docs/proposals/agency/payments/payment-method-catalog-phase-2/README.md` (2026-05-25). Payment methods resolve L0 (platform default) → L1 (country pack `config.payment_methods`) → L2 (tenant `settings.payment_methods`) via a `PaymentMethodResolver` mirroring `FeeCatalogResolver` — **no `financial.payment_methods` table, no RLS policy, no sentinel UUID**. Authoritative: `docs/proposals/customizations/01-framework-proposal.md §"Payment Method Catalog Phase 2 alignment"`; plan: `docs/implementation/agency/payments/payment-method-catalog-phase-2/IMPLEMENTATION_PLAN.md`. Stages B (resolver read path) + C (per-tenant + country-pack overrides + admin UI) **shipped** (#633, #634); D (descriptor-driven fields) deferred (YAGNI).

**For this inventory** that means: per-tenant AND per-country payment-method customization is on the roadmap **as a first-class resolver dimension**, not a bespoke catalog. The framework does not adopt the (now-dropped) sentinel-UUID pattern; it reuses the existing `regulatory_profiles.config` (L1) + `organizations.settings` (L2) JSONB, the same as fee catalog.

| Code | EN label | FR label | Region | Required fields |
|---|---|---|---|---|
| `cash` | Cash | Espèces | universal | — |
| `bank_transfer` | Bank Transfer | Virement Bancaire | universal | — |
| `bank_deposit` | Bank Deposit | Versement Bancaire | universal | — |
| `orange_money` | Orange Money | Orange Money | `west_africa` | — |
| `moov_money` | Moov Money | Moov Money | `west_africa` (CI/TG/BJ/BF) | — |
| `wave` | Wave | Wave | `west_africa` | — |
| `mtn_momo` | MTN MoMo | MTN MoMo | `west_africa` | — |
| `check` | Check | Chèque | universal | `cheque_bank` (text, req), `cheque_number` (text, req), `cheque_scan_id` (file, opt) |
| `card` | Card | Carte | universal | — |
| `other` | Other | Autre | universal | — |

**Two notable patterns** already in place here:

1. **Regional gating** — `regions: [west_africa]` matches `tenant.settings.regulatory_profile`. This is **the seed of the country-pack pattern**. When the framework matures, the same mechanism extends to fee catalog, address formats, locale availability, etc.
2. **Structured required fields per method** — `requires_fields` for `check` specifies the additional inputs the form must collect. This is a generalization point — other methods could carry their own structured requirements (mobile money phone number, Wave wallet ID).

**Gaps in today's runtime state** (Phase 2 / Option 2 closes most of these):
- No way for an agency to add a custom payment method (e.g. a country-specific provider not in the catalog) → addressed by Stage C (L2 tenant override in `organizations.settings.payment_methods` + admin UI).
- `regions: []` (universal) and `regions: [west_africa]` are the only two granularities today; country-level (e.g. MTN MoMo Ghana vs MTN MoMo CI) isn't supported → **now addressed by Option 2**: per-country packs (`cote_d_ivoire` vs a Ghana pack) each carry their own `config.payment_methods` (L1), so granularity follows the country pack — no schema extension needed. The per-method `regions:` field is retired.
- Translations limited to EN/FR (same hardcoding as locales — see §1.7) → still not addressed; same fix as the broader i18n extensibility (a `jsonb` label map).

### 1.5 Event streams + Temporal cluster config

| File | Purpose | Per-tenant relevance |
|---|---|---|
| `configs/events/event_streams.json` | JetStream stream definitions (subjects, retention, replicas) | Platform infrastructure |
| `configs/events/event_streams.schema.json` | Validation schema for the above | Platform infrastructure |
| `configs/temporal/dynamicconfig/dev.yaml`, `prod.yaml` | Temporal cluster dynamic config (workflow defaults, history limits) | Platform infrastructure |

Platform-only. Agencies don't see these.

### 1.6 Regulatory profiles (DB-seeded country packs — `tenant.regulatory_profiles`)

**This is the closest thing to a country-pack mechanism the platform has today**, and it's already populated:

| Profile ID | Region | Countries | What's configured |
|---|---|---|---|
| `west_africa_default` | West Africa (OHADA) | SN, CI, CM, ML, BF, GN, TG, BJ, NE, TD, CG, GA, CF (13 countries) | Workflow stage availability for `prospect_to_renter` (11 stages, all enabled) + `maintenance_request` (9 stages, all enabled) |
| (3 additional default profiles seeded by `20260321000003_seed_default_regulatory_profiles.sql`) | | | |

Source migrations:
- `20260321000003_seed_default_regulatory_profiles.sql` — base profiles
- `20260321000005_seed_west_africa_regulatory_profile.sql` — west_africa profile body
- `20260514000001_backfill_tenant_regulatory_profile.sql` — retroactively associates existing tenants

**What's IN the profile today**: workflow stage configurations (`prospect_to_renter` and `maintenance_request` pipelines, every stage enabled = "all delivery stages standard practice in West African real estate markets"). Each tenant references a profile by name in `tenant.settings.regulatory_profile`.

**What's NOT in the profile today** (but the schema allows): fee catalog defaults, payment method region tags, address schema, phone format country code, default currency, default timezone, default language. These would be the natural content of a country pack — the mechanism exists, it just hasn't been populated yet.

**The framework should treat `RegulatoryProfile.Config` as the home for country-pack content** and extend its schema beyond `Workflows` to include the additional categories listed above.

**Update (2026-07-03):** the framework's v8 revision made this stronger — country packs are not just data defaults but **UI-shape contracts**. Each pack declares `ui_schemas` for property address, tax identifier, business registration, person identifier, phone, currency display, and postal address rendering; modules render forms by iterating over the resolved schema instead of hardcoding fields. See `01-framework-proposal.md` §"Country packs shape the UI, not just seed the data" and the companion `02-country-adaptive-forms.md` for the full contract + per-country worked mappings (CI / SN / GH / FR / US).

### 1.7 Hardcoded domain defaults (Go code)

Defaults that aren't in YAML/JSON/DB seeds — they're constants and factory functions in Go domain types. These are the most rigid platform defaults because changing them requires a release.

**1.7.1 Default fee catalog — `internal/modules/tenant/domain/lease_defaults.go:253-286`**

`DefaultFeeCatalog()` returns three Ivorian baseline fees:

| Code | Default amount | Currency | Kind |
|---|---|---|---|
| `agency_fee` | 50,000 | XOF | fixed |
| `registration_fee` | 25,000 | XOF | fixed |
| `notary_fee` | 30,000 | XOF | fixed |

This is the seed for `tenant.organizations.settings.lease_defaults.fee_catalog`. New tenants in non-Ivorian markets must override or the system bills against this Ivorian template.

**1.7.2 Default payment profile — `internal/modules/rental/domain/payment_profile.go:285-297`**

Platform fallback for missing tenant/lease overrides:

| Field | Default | Notes |
|---|---|---|
| `basis` | `advance` | Rent due at period start (vs. arrears) |
| `frequency` | `monthly` | One of: monthly, bimonthly, quarterly, quadrimonthly, semi_annually, annually |
| `due_day` | 1 | 1..28 (avoids 29-31 edge cases) |
| `due_day_overflow` | `clamp` | clamp to month-end OR roll to next_month |
| `grace_days` | 3 | Late-fee grace before charge |
| `late_fee_percent_bp` | 200 (= 2%) | Code comment: "sensible default for Senegal" |

**1.7.3 Default lease activation gates — `internal/modules/rental/domain/lease.go:213-248`**

Hardcoded in `Lease.Activate()`:
1. Status must permit transition (`Status.CanTransitionTo(LeaseStatusActive)`)
2. `SignedDate != nil` unless `ImportGrandfatheredAt` is set
3. `now >= start_date` AND `now <= end_date`

First-payment-paid check enforced at service layer (`LeaseService.activateLeaseWithGate`), not domain.

**1.7.4 Default owner statement structure — `internal/modules/owner/domain/financial.go:14-101`**

`OwnerStatement` struct columns fixed: `GrossRentalIncome`, `TotalExpenses`, `AgencyCommission`, `NetAmount`, `TaxWithheld`, `AmountDue`. `OwnerExpense.Category` enum: maintenance / repair / insurance / utility / tax / fee / commission / other.

**1.7.5 Default phone number formatter — `internal/shared/domain/utils.go:123-155`**

`FormatPhoneNumber()` handles only:
- `+225` (Côte d'Ivoire)
- `+221` (Senegal)
- `+223` (Mali)
- `+224` (Guinea)

Any other country code passes through unformatted.

**1.7.6 Default i18n locale list**

- Frontend (`frontend/maagi-ui/src/plugins/i18n.ts:123-129, 168`): hardcoded `if (stored === 'en' || stored === 'fr')`, `getAvailableLocales()` returns `[{code:'en'},{code:'fr'}]`
- Backend (`internal/shared/i18n/i18n.go:109-114`): hardcoded `switch ... case 'fr', 'en'`
- 102 translation `.json` files split across `frontend/maagi-ui/src/locales/enhanced/en/` and `/fr/`

Adding a new locale (e.g. `pt`, `sw`, `tw`, `fr-CI`) requires editing the frontend enumeration, the backend switch, and adding a new translation directory.

**1.7.7 Default monetary / locale / regional values — `internal/modules/tenant/application/services/tenant_service.go:1388-1425`**

Applied at tenant creation if not explicitly overridden:

| Field | Default |
|---|---|
| `settings.currency` | `XOF` |
| `settings.timezone` | `Africa/Dakar` |
| `settings.primary_language` | `fr` |
| `settings.supported_languages` | `["en", "fr"]` |
| `localization.date_format` | `DD/MM/YYYY` (French format) |
| `localization.number_format.decimal_separator` | `,` |
| `localization.number_format.thousands_separator` | ` ` (space) |
| `localization.number_format.currency_position` | `suffix` |
| `localization.address_format.street_first` | `false` |
| `bcrypt_cost` | 10 |

**1.7.8 Default money handling — `internal/shared/domain/value_objects.go:399-684`**

`currencyExponents` lookup table for ISO 4217 minor-unit precision:
- 0 decimals: XOF, XAF, JPY, KRW, VND
- 2 decimals: USD, EUR, GBP, GHS, KES, NGN, ZAR (and unknown defaults)
- 3 decimals: BHD, IQD, JOD

This one is **correct** as a platform default — ISO 4217 doesn't change per agency. Listed for completeness.

**1.7.9 Default notification channels — `internal/modules/notifications/domain/notification.go:86-95`**

Five fixed channels: `email`, `sms`, `in_app`, `push`, `webhook`. No WhatsApp, Telegram, or custom channel registry.

### 1.8 Summary: Platform Defaults Inventory

| Category | Source | Editability without code change |
|---|---|---|
| Runtime infrastructure | `configs/app/*.yaml` | No |
| Feature flags | `configs/features/feature_flags.json` | No (platform-wide only) |
| Role templates | `configs/roles/*.yaml` | No (seeded at tenant creation) |
| Payment methods catalog | `configs/financial/payment-methods.yaml` | No (platform-wide only) |
| Event streams + Temporal | `configs/events/`, `configs/temporal/` | No |
| Regulatory profiles | DB-seeded migrations | Operator-editable via SQL; agency cannot edit |
| Domain hardcoded values | Go code | No (release-only) |

**Of these, only the regulatory profile is currently designed as a per-tenant lever** — agencies select one via `settings.regulatory_profile`. Everything else is uniform across the platform.

The framework should aim to convert at least:
- Payment methods catalog → per-region + per-tenant additions
- Hardcoded domain defaults (fee catalog, payment profile, locale list) → per-regulatory-profile + per-tenant
- Role templates → per-tenant additive overlay (base roles fixed, custom roles addable)
- Notification channels → extensible catalog like payment methods

---

## 2. Customization Plumbing Already in Place

The codebase already implements a **3-layer customization model** in places, even though the model isn't uniformly applied across all domains. The pattern is:

```
Platform Default → Tenant Override → Entity Override
   (hardcoded)       (per-agency)      (per-lease /
                                        per-property /
                                        per-owner / etc.)
```

The richest existing implementation of this pattern is `LeaseSettingsResolver` (`internal/modules/rental/application/services/lease_settings_resolver.go`) — field-by-field merge with `nil = inherit` semantics. This is the right architectural pattern to **extend uniformly**, not replace.

### 2.1 Tenant-level JSONB knobs (`tenant.organizations.settings`)

Already-customizable per-agency keys, set via `PATCH /api/v1/tenants/current/...` endpoints:

| Key path | Type | What it controls | Default |
|---|---|---|---|
| `temporal_enabled` | bool | Per-tenant Temporal kill switch | `true` |
| `allow_self_registration` | bool | Gate user self-signup | (config) |
| `default_user_role` | string | Role for new users | (config) |
| `primary_language` | string | UI language | `fr` |
| `supported_languages` | string[] | Languages tenant exposes | `["en","fr"]` |
| `timezone` | string | IANA timezone | `Africa/Dakar` |
| `currency` | string | ISO 4217 currency code | `XOF` |
| `max_users` | int | Subscription user ceiling | (plan) |
| `features` | map[string]bool | Per-tenant feature toggles | (empty) |
| `regulatory_profile` | string | Named regulatory region | (none) |
| `workflows` | map[string]TenantWorkflowOverrides | Per-workflow stage + document config | (none) |
| `accounting.owner_statement_attribution_mode` | string | `clearance` or `deposit` | `clearance` |
| `lease_defaults.payment_profile` | object | Cadence, due day, basis, grace | (platform default) |
| `lease_defaults.first_payment` | object | Deposit months, prepaid months, fee codes | (platform default) |
| `lease_defaults.fee_catalog` | array | Tenant's custom fee definitions | (3 Ivorian defaults) |
| `lease_defaults.statement_day_of_month` | int | Statement workflow trigger day | `5` |

### 2.2 Tenant-level dedicated JSONB columns

| Column | Purpose | Per-tenant editable? |
|---|---|---|
| `subscription` | Plan ID, status, ceilings | Platform admin only |
| `onboarding_state` | Wizard progress | Auto-updated |
| `company_info` | Legal name, tax ID, hours, contact | Yes |
| `billing_info` | Address, payment method, tax rate | Yes |
| `payment_methods` | Array of supported payment methods | Yes |
| `localization` | Date format, number format, address format | Yes |
| `branding` | Logo URL, colors, fonts, letterhead | Yes |
| `integrations` | External service integrations | Yes |

### 2.3 Entity-level JSONB overrides (Layer 3)

The 3-layer pattern is implemented for one entity type:

| Entity | Column | What's overridable | Resolver |
|---|---|---|---|
| `rental.leases` | `settings` (JSONB) | `payment_profile` (sparse — null fields inherit from tenant) | `LeaseSettingsResolver` |

The same pattern is **not yet implemented** for other entities that arguably should have it (`property.units`, `owner.engagements`, etc.) — see §5.

### 2.4 Per-tenant document template system

`documents_management.templates` + `documents_management.template_versions`:

- Full CRUD per tenant for HTML/Handlebars templates
- Versioned (published versions immutable)
- `tenant_id` nullable — `NULL + is_system_template=true` means **platform-shipped base template**
- **`based_on_template_id` column** — explicit clone-from-base inheritance: a tenant clones a platform (or another tenant) template, then edits its own copy. The reference is preserved for audit + future "rebase from updated base" features.
- `is_default` per tenant per document_type — which template the system uses when no explicit choice
- `supported_languages` ARRAY — per-template language declaration
- Categories: contracts, statements, invoices, notifications
- Separate `brand_settings` table (one row per tenant) for company branding (logo, colors)
- Used by document generation for statement/invoice/contract rendering

**This is one of the two canonical "inherit and override" patterns in the codebase** — the other being roles (§2.7). Platform ships base templates; tenant clones + customizes via UI. The `based_on_template_id` reference enables future propagation of platform base updates if/when the tenant accepts them.

### 2.7 Per-tenant role customization

`user_management.roles` — full per-tenant CRUD, inherit-and-override pattern:

- `tenant_id` nullable — `NULL` means platform/system role; non-null means tenant-owned
- `is_system_role` flag distinguishes system roles from tenant-customized roles
- `parent_role_id` (self-FK) — role hierarchy within a tenant (e.g. `agency_manager` may parent under `agency_owner`)
- `permissions` JSONB — the actual resource:action grants (e.g. `users:read`, `properties:*`, `*:*`)
- `category`, `ui_profile`, `organization_level`, `department`, `metadata` JSONB
- **API endpoints** (`internal/modules/user/interfaces/http/routes/role_routes.go`):
  - `POST   /api/v1/roles` — create a custom role
  - `GET    /api/v1/roles` / `/:id` — list / fetch
  - `PUT    /api/v1/roles/:id` — update (name, description, permissions, parent, ui_profile, etc.)
  - `DELETE /api/v1/roles/:id` — remove a custom role
- **UI** (per `/roles` page screenshot from production):
  - "+ Create Role" button
  - "Duplicate" link per role card (clone an existing role as starting point)
  - Edit / Delete icons per role card
  - "Custom" badge to identify tenant-owned roles

**DB scale confirms per-tenant ownership**: e.g. `agency_admin` role exists in 84 tenant-scoped copies (one per tenant), `agency_owner` in 14, etc. Each tenant has its own editable copies seeded from the plan template at creation time.

The seeding at tenant creation comes from the YAML templates (§1.3). After that, the platform YAML is a seed only — it doesn't propagate to existing tenants. Adding `regional_property_supervisor` is a UI click (Create Role), not a code change.

### 2.5 Per-tenant universal scheduler

`messaging.schedule_definitions` (platform-defined) + `messaging.tenant_schedules` (per-tenant instances):

- 19 platform-defined schedule types (rent_reminder, monthly_owner_statements, etc.)
- Each has `configurable_fields` JSONB describing what tenants can configure
- Each has `default_config` JSONB applied to new tenant instances
- Each has `available_channels` array (email, sms, whatsapp) the tenant can pick from
- Tenant's `tenant_schedules.config` JSONB carries per-instance overrides

This is a **two-layer** pattern (platform definition + per-tenant instance config). Conceptually compatible with the 3-layer pattern; the third layer would be per-entity (e.g. per-property notification channel override) which doesn't exist yet.

### 2.6 Regulatory profiles

`tenant.regulatory_profiles` table — see §1.6 in the platform defaults inventory for what's already seeded. From the customization-plumbing perspective:

- Keyed by countries (text[] of ISO codes) — `west_africa_default` covers 13 countries
- Stores `Config` JSONB (today: only `workflows.<workflow_type>.enabled_stages` is populated)
- Tenants reference profile by name in `tenant.settings.regulatory_profile` (set at tenant creation)
- `20260514000001_backfill_tenant_regulatory_profile.sql` retroactively associated existing tenants with the West Africa profile

**This is the natural home for country-pack defaults** (fee catalog, payment methods, address schema, phone format country code, default currency / timezone / language). The schema supports it via the open `Config` JSONB; today only the workflow-stage portion is populated. Extending the seed migrations to populate the broader country-pack content is one of the highest-leverage framework moves — the wiring exists, only the content is missing.

---

## 3. Hardcoded Defaults That Should Probably Be Configurable

These are platform-wide constants where different agencies/countries plausibly need different values. Ranked by likely impact:

### 3.1 First-payment composition (HIGH)

| Location | What's hardcoded |
|---|---|
| `internal/modules/tenant/domain/lease_defaults.go:253-286` | `DefaultFeeCatalog()` returns three Ivorian baseline fees: `agency_fee` (50,000 XOF), `registration_fee` (25,000 XOF), `notary_fee` (30,000 XOF) |
| `FirstPaymentConfig.FeeCodes` | Selects WHICH catalog codes participate, but the catalog itself defaults to Ivorian fees |

**Customization gap:** Each country has its own fee structure. Senegalese agencies need `cadastre_fee`; Ghanaian agencies might have `commission_to_REGOLA` (regulator); some markets have stamp duty, others don't.

**Existing plumbing:** `lease_defaults.fee_catalog` is per-tenant overridable via `PUT /api/v1/tenants/current/lease-defaults/fee-catalog`. The default seed is Côte d'Ivoire's; new tenants in other countries must manually override. **A country-pack via `RegulatoryProfile` would supply the right defaults at tenant creation.**

### 3.2 Payment frequencies (MEDIUM)

| Location | What's hardcoded |
|---|---|
| `internal/modules/rental/domain/lease_terms.go:19-26` | Six frequencies hardcoded as enum: `monthly`, `bimonthly`, `quarterly`, `quadrimonthly`, `semi_annually`, `annually` |
| `MonthsPerPeriod()` | Maps each to fixed integer (1, 2, 3, 4, 6, 12) |

**Customization gap:** No weekly, bi-weekly, or custom-interval support. Some short-term rental markets (urban Lagos, Nairobi) use weekly cadences.

**Existing plumbing:** None for non-integer-month periods. Adding requires schema + enum + cron-generation changes.

### 3.3 Lease activation gates (MEDIUM)

| Location | What's hardcoded |
|---|---|
| `internal/modules/rental/domain/lease.go:213-248` (`Lease.Activate`) | (1) Status must permit transition; (2) `SignedDate != nil` unless `ImportGrandfatheredAt` set; (3) date window: `now >= start_date` AND `now <= end_date` |
| `internal/modules/rental/application/services/lease_service.go` | First-payment status check (`paid`/`overpaid`) enforced at service layer, not domain |

**Customization gap:** Some jurisdictions allow electronic-only contracts where `SignedDate` is auto-populated at signing UI submission; others require wet signatures and a separate manual flag. Some agencies want to skip first-payment check during onboarding.

**Existing plumbing:** Only the legacy `ImportGrandfatheredAt` escape hatch. No per-tenant "activation policy" object. Possible 3-layer pattern: platform policy → tenant override → per-lease override.

### 3.4 Owner statement structure (MEDIUM-HIGH)

| Location | What's hardcoded |
|---|---|
| `internal/modules/owner/domain/financial.go:14-101` | `OwnerStatement` struct: `GrossRentalIncome`, `TotalExpenses`, `AgencyCommission`, `NetAmount`, `TaxWithheld`, `AmountDue` — fixed columns |
| `OwnerExpense.Category` | Fixed enum: `maintenance`, `repair`, `insurance`, `utility`, `tax`, `fee`, `commission`, `other` |

**Customization gap:** A French-territorial agency might need a vacancy-loss line; a tax-heavy jurisdiction might need to break out multiple tax categories; a luxury-property agency might want concierge-cost line items.

**Existing plumbing:** `documents_management.templates` lets agencies customize the **rendered** statement, but the data model is fixed — they can't ADD a new computed category, only re-style existing ones. A `custom_line_items` JSONB on `OwnerStatement` would close this gap, paired with a per-tenant categorization config in `lease_defaults`-style settings.

### 3.5 Notification channels (HIGH)

| Location | What's hardcoded |
|---|---|
| `internal/modules/notifications/domain/notification.go:86-95` | Five channels enumerated: `email`, `sms`, `in_app`, `push`, `webhook` |
| Notification routing | Hardcoded per notification type — no tenant-configurable preferred channel per type |

**Customization gap:** West Africa generally prefers WhatsApp over SMS. Kenya uses M-Pesa SMS conventions. Some agencies want all notifications via email only; others want SMS to renters + WhatsApp to owners.

**Existing plumbing:** `messaging.schedule_definitions.available_channels` per schedule type — but the runtime notification system doesn't read it consistently. **Per-tenant channel preferences** are missing.

### 3.6 Currency defaults (LOW behavior impact, HIGH plumbing impact)

| Location | What's hardcoded |
|---|---|
| `cmd/api/bootstrap/modules/financial.go` | All account types default to `"XOF"` |
| `internal/modules/tenant/application/services/tenant_service.go:1388-1425` | Default currency `XOF`, timezone `Africa/Dakar`, language `fr` |

**Customization gap:** New tenant creation outside Côte d'Ivoire requires explicit override of these defaults. No automatic country → defaults mapping.

**Existing plumbing:** `Money` type (`internal/shared/domain/value_objects.go:399`) handles multi-currency correctly via ISO 4217 exponent table. Per-tenant currency override works. **What's missing**: country-aware default selection at tenant creation, and per-currency localization (e.g. KES uses `KSh` not `KES` in display, NGN uses `₦`).

### 3.7 Phone number formatting (MEDIUM)

| Location | What's hardcoded |
|---|---|
| `internal/shared/domain/utils.go:123-155` | `FormatPhoneNumber()` handles only Côte d'Ivoire (`+225`), Senegal (`+221`), Mali (`+223`), Guinea (`+224`) — West African only |

**Customization gap:** Cannot serve Ghana (`+233`), Nigeria (`+234`), Kenya (`+254`), South Africa (`+27`), etc.

**Existing plumbing:** Phone value object accepts any 10-15 digit international format. Only the **formatter** is West-African-locked. **Fix shape**: replace handcrafted formatter with `libphonenumber` (used standard) + a per-tenant default country code.

### 3.8 i18n locale list (MEDIUM)

| Location | What's hardcoded |
|---|---|
| `frontend/maagi-ui/src/plugins/i18n.ts:123-129, 168` | Explicit check: `if (stored === 'en' \|\| stored === 'fr')`. `getAvailableLocales()` returns only `[{code:'en'},{code:'fr'}]` |
| `internal/shared/i18n/i18n.go:109-114` | Backend `LangFromAcceptHeader` switch hardcoded to `fr` or `en` |

**Customization gap:** Adding `pt` (Lusophone Africa: Angola, Mozambique), `sw` (East Africa: Kenya, Tanzania), or regional variants like `fr-CI` vs `fr-SN` requires editing 4+ files and the locale enumeration function. Per-tenant secondary languages exist in settings but the platform can't render them.

**Existing plumbing:** `tenant.settings.supported_languages` array — declared but not honored. **Fix shape**: data-driven locale list (DB-backed), per-tenant subset selection.

### 3.9 Address fields (LOW for now, MEDIUM at scale)

| Location | What's hardcoded |
|---|---|
| `internal/modules/property/domain/property.go:24-51` | Extended address includes Ivorian cadastral fields: `LotNumber`, `Section`, `Parcel`, `Block`, `LandRegistryRef` |

**Customization gap:** Other countries have different cadastral / administrative structures. Property model carries vestigial fields most non-Ivorian tenants won't use.

**Existing plumbing:** `LocationData` JSONB on property allows per-property extensions. Per-tenant `AddressFormat` config carries `StreetFirst`, `PostalCodeFormat`, `RequiredFields`. **What's missing**: regional default address schemas (Ghanaian, Kenyan, etc.) selectable via `RegulatoryProfile`.

### 3.10 Lease activation date semantics (LOW)

| Location | What's hardcoded |
|---|---|
| `Lease.Activate()` | Requires `now >= start_date` AND `now <= end_date` |

**Customization gap:** Some agencies want to back-activate (lease physically started before system entry — common during onboarding of existing portfolios). Currently only `ImportGrandfatheredAt` allows this.

**Existing plumbing:** Same as 2.3.

### 3.11 Late fee / grace period (LOW)

| Location | What's hardcoded |
|---|---|
| `internal/modules/rental/domain/payment_profile.go:285-297`, `lease_terms.go:236-243` | Platform default grace 3 days, late fee 200 basis points (2%) |

**Customization gap:** Some markets have legal caps on late fees or required grace periods.

**Existing plumbing:** Per-lease override via `LeaseTerms.LateFeePercentage` / `GracePeriodDays`. Per-tenant default via `lease_defaults.payment_profile.grace_days` (already overridable). **Mostly closed**.

---

## 4. Gaps in Plumbing — Things That Should Exist but Don't

These are mechanisms the customization framework will probably need to introduce.

### 4.1 First-class `country` on tenants

`tenant.organizations` has no `country` column. The "what country is this agency in" question is currently answered by either:

- `company_info.address.country` (free-text, no ISO validation)
- `settings.regulatory_profile` (named profile, manually selected)

**What's needed**: an indexed `country` column (ISO 3166-1 alpha-2) on `tenant.organizations`, populated at tenant creation and used to drive default selection (currency, timezone, language, regulatory profile, fee catalog, phone format defaults).

### 4.2 Per-tenant feature flags

Today, `configs/features/feature_flags.json` carries 47 platform-wide flags. There's NO per-tenant flag mechanism. The codebase uses RLS + role permissions to gate features — which works for "who can see this" but not for "is this feature available at all in this agency's tenant."

**What's needed**: A `tenant.settings.feature_flags` JSONB map merged with platform defaults via the same 3-layer pattern as `lease_defaults`. Some flags will remain platform-only (e.g. `use_grpc_*` — runtime infrastructure choice); others should be per-tenant (e.g. `async_payment_clearance_enabled`, `recurring_fees_ui_enabled`).

### 4.3 Role base-template propagation

Per-tenant role CRUD already exists (see §2.7). The remaining gap is **propagation of platform base-template updates to existing tenants**: when `configs/roles/real-estate-professional.yaml` adds a new permission to `agency_admin`, existing tenants' `agency_admin` rows don't pick it up — the YAML is purely a seed at tenant creation.

**What's needed (low priority)**: An optional "rebase from base template" action per role that surfaces a diff (new permissions in base vs. current tenant role) and lets agency admins opt in. Same pattern would apply to document templates via the existing `based_on_template_id` reference. Not blocking the broader framework.

### 4.4 Per-tenant locale extensibility

`tenant.settings.supported_languages` is declared but the platform's hardcoded `en`/`fr` enumeration means a tenant declaring `["en", "fr", "sw"]` gets nothing for Swahili. Adding Swahili requires platform-level code + asset changes.

**What's needed**: Data-driven locale list. Translation files could live in the DB (`documents_management.translation_overrides` per tenant?) or remain file-based but extensible via a registration mechanism.

### 4.5 Per-tenant notification channel preferences per notification type

Today: each notification type's code path picks its channel. Tomorrow: `tenant.settings.notification_preferences[notification_type] = ["whatsapp","email"]` resolved at send time, falling back to platform default.

**What's needed**: `tenant.settings.notification_preferences` map; a resolver in the messaging pipeline; per-type validation (some notifications can't go through certain channels — e.g. payment receipt with PDF attachment can't go SMS-only).

### 4.6 RegulatoryProfile.Config underused

`tenant.regulatory_profiles` exists but most fields are empty. The natural use case — bundling country-specific defaults (fee catalog, payment cadence, address schema, phone format, locale, currency, timezone) — isn't materialized.

**What's needed**: Populate `RegulatoryProfile.Config` per country with the right defaults. Add a `select_regulatory_profile_from_country()` helper at tenant creation. Make profile changes idempotent (changing a profile mid-life shouldn't reset agency overrides).

### 4.7 No multi-currency per lease

Currency is per-tenant. Within a tenant, every lease uses the same currency. Agencies operating cross-border (rare but real — e.g. luxury rentals in Abidjan billed in EUR for expat clients) can't do this today.

**What's needed**: `lease.currency` column (nullable, defaults to tenant.settings.currency). Money operations already support arbitrary currencies; the gap is purely modeling.

### 4.8 Per-tenant statement structure

§2.4 covered the data model. The plumbing gap: no `custom_line_items` JSONB on `OwnerStatement`, no per-tenant "what counts as gross income vs. ancillary" rule.

---

## 5. Cross-Cutting Concerns

### 5.1 Currency conversion

Not supported. Every lease, every payment, every statement is in a single currency. Cross-border agencies, multi-currency portfolios, or agencies in countries where rent + utilities are denominated differently (e.g. USD rent + local currency utilities, common in Lagos) can't be modeled.

**Decision needed**: Is multi-currency a customization framework concern, or out of scope? If in scope, exchange rate sourcing + storage + reconciliation becomes a significant subsystem.

### 5.2 Language fallback semantics

When a tenant supports `["en","fr","sw"]` but a translation key only exists in `en`, what happens? Today: the key falls back to its English fallback or, for backend strings, an empty value. **No explicit chain** of "fr → en → key as fallback" is defined.

**Decision needed**: Per-tenant fallback chain in `tenant.settings.locale_fallback_chain`. Default: tenant's primary → English → key as literal.

### 5.3 Country-aware default selection at tenant creation

Today: a new tenant is created with all defaults set to Côte d'Ivoire values (XOF, Africa/Dakar, fr, Ivorian fee catalog). The operator manually overrides them for non-CI tenants — error-prone and forgettable.

**Decision needed**: At tenant creation, if `country` is provided, select a `RegulatoryProfile` automatically and apply its `Config` as the initial settings. Operator can override individual fields afterward.

### 5.4 Time zone display

All times stored UTC. Backend returns UTC. Frontend Vue components can use Intl APIs to render in tenant timezone, but there's **no central policy enforcing this** — some components render UTC, others render in browser local, others render in tenant TZ. Inconsistent.

**Decision needed**: A single rendering policy (use tenant TZ for everything except audit timestamps?) + a centralized formatter.

---

## 6. Country-Specific Concerns: Côte d'Ivoire vs. a Hypothetical New Country

To make the inventory concrete, here's how a new country onboarding would surface the customization gaps:

### Scenario: Onboard a Ghanaian agency

| Concern | Côte d'Ivoire (today) | Ghana (hypothetical) | Customization shape |
|---|---|---|---|
| Currency | XOF | GHS | Per-tenant currency setting ✅ already supported |
| Default phone code | +225 | +233 | Hardcoded West-African formatter ❌ — gap 3.7 |
| Default locale | `fr` | `en` (or `tw` for Twi if we wanted) | Platform supports `en` ✅; `tw` would need 2.8 fix |
| Default timezone | `Africa/Dakar` | `Africa/Accra` | Per-tenant timezone ✅ already supported |
| Address schema | Ivorian cadastral (lot/section/parcel) | Ghanaian (digital address: GhanaPostGPS) | Hardcoded extension fields ❌ — gap 3.9 |
| First-payment fees | `agency_fee + registration_fee + notary_fee` | Different mix: `commission_to_REGOLA + stamp_duty + utility_deposit` | Fee catalog override ✅ per-tenant; **defaults are Ivorian** ❌ — gap 3.1 |
| Tax / VAT | 18% TVA | 15% VAT + 2.5% NHIL | `BillingInfo.TaxRate` per-tenant ✅; single-rate model ❌ for multi-tax — gap 3.6 |
| Mobile money provider | Orange Money, Wave, MTN MoMo CI | MTN MoMo Ghana, AirtelTigo Money, Telecel Cash | `PaymentDestination.MobileMoneyDetails.Provider` is free-text ✅; **no provider catalog per country** |
| Lease signing | Wet signature + notary | Electronic acceptable | `SignedDate` required ❌ — gap 3.3 |
| Statement structure | `gross / commission / tax / net` | Same + line for `NHIL withheld` | Hardcoded schema ❌ — gap 3.4 |
| Notification preference | SMS or WhatsApp common | WhatsApp dominant; SMS secondary | Channel list ✅; preferences ❌ — gap 4.5 |
| Property type list | Maison, Appartement, Villa, etc. | Detached, Semi-detached, Compound house, Chamber-and-hall, etc. | Need to check if enum or freeform |

### What the inventory tells us

Three categories of work to enable Ghana onboarding:

1. **No code changes, just config**: currency, timezone, base locale, tax rate.
2. **Config gaps but plumbing exists**: fee catalog (override the seed via tenant settings); phone format (refactor formatter to use libphonenumber); regulatory profile lookup (populate config).
3. **Real code/schema work**: address schema flexibility, statement structure, notification channel preferences, locale extensibility (Twi support), lease activation policy.

The framework proposal should prioritize **(2) the config-gaps-with-plumbing** because it has the highest leverage — most of the plumbing exists; we're populating data.

---

## 7. The Customization Layers Already Used (Summary Table)

| Layer | Mechanism | Examples | Editability |
|---|---|---|---|
| **Platform default** | Hardcoded in Go domain types | `PaymentProfile` default cadence, `OwnerExpense.Category` enum, fee catalog seed | Platform release |
| **Country pack** | `RegulatoryProfile.Config` JSONB (populated only for workflow stages today; broader country-pack content yet to be filled) | First-payment composition, address schema, payment methods, locale availability | Platform admin |
| **Tenant** | `tenant.organizations.settings` JSONB | Currency, timezone, lease_defaults, fee_catalog, branding | Tenant admin |
| **Entity** | Per-entity JSONB columns | `rental.leases.settings.payment_profile`, `documents_management.templates` | Tenant operator |
| **User** | `user.preferred_language` | Personal locale | Self |

The Country Pack layer **exists and is populated for workflow stages** (`west_africa_default` profile across 13 countries) but the `RegulatoryProfile.Config` JSONB schema is otherwise open — extending it to carry fee catalog defaults, payment method regional defaults, address schema, etc. is the highest-leverage extension. The Tenant layer is the **richest**. The Entity layer exists for leases + documents; would benefit from extension to properties + engagements.

---

## 8. What the Future Framework Will Build On

The inventory points toward a framework with these characteristics:

1. **Extends the existing 3-layer merge pattern**, doesn't replace it. `LeaseSettingsResolver` is the reference implementation.
2. **First-classes `country` on tenant.organizations** and uses it to drive default selection from `RegulatoryProfile`.
3. **Populates `RegulatoryProfile.Config`** with country packs (Côte d'Ivoire first, since the current defaults are all Ivorian; then 2-3 other African markets).
4. **Closes the per-tenant feature flag gap** with a `tenant.settings.feature_flags` map merged against the platform-wide flags.
5. **Generalizes notification channel preferences** per notification type per tenant.
6. **Resolves the i18n hardcoded enumeration** so adding a locale doesn't require touching 4 files.
7. **Adds per-tenant role overlay** (additive only initially).
8. **Doesn't try to solve multi-currency per lease** in v1 — defer to a separate proposal.
9. **Doesn't try to solve country-pack-as-a-product** (i.e. customers selecting from a UI of country packs) in v1 — internal config first.

---

## 9. Open Questions Before the Framework Proposal Lands

1. **What's the migration story for existing tenants?** Today's tenants all run Ivorian defaults. When we introduce country packs, do we backfill `country=CI` for existing tenants? Or leave them on the un-modeled state and require explicit migration?

2. **How do we govern customization?** If every agency can override every fee code, fee amount, notification channel, locale, etc., we get N snowflakes for N tenants. Some governance (which knobs are tenant-overridable vs. platform-fixed) needs to be in the framework, not just a free-for-all.

3. **What level of customization belongs in code vs. data?** Country packs as JSONB Config is convenient but loses type safety. Per-country Go interfaces is safer but requires deploys per country. Likely answer: critical paths (fee composition, payment-cycle logic) in code with interface boundaries; soft customization (display, defaults) in data.

4. **Performance impact?** Reading `tenant.settings` JSONB on every request is fine. Deep merge resolution on every payment scheduling call could matter for high-volume operations. Existing `LeaseSettingsResolver` is called per-lease — not per-payment — so the pattern scales. New surfaces should aim for that locality too.

5. **Per-tenant template / extension hosting?** If we go far enough into customization, agencies may want to provide their own template snippets, custom validation rules, or even small scripts. That's a long way off but worth knowing the architecture won't preclude it.

---

## 10. References

### Files surveyed (high-signal)

- `internal/modules/tenant/domain/tenant.go` — TenantSettings, lease_defaults, regulatory_profile
- `internal/modules/tenant/domain/lease_defaults.go` — fee catalog, payment profile defaults
- `internal/modules/rental/domain/lease.go` — activation gates
- `internal/modules/rental/domain/lease_terms.go` — payment cadences, frequencies
- `internal/modules/rental/domain/payment_profile.go` — grace period, late fee defaults
- `internal/modules/rental/application/services/lease_settings_resolver.go` — the 3-layer merge implementation
- `internal/modules/owner/domain/financial.go` — owner statement structure
- `internal/modules/owner/domain/entities.go` — commission types, tax preferences
- `internal/modules/notifications/domain/notification.go` — notification channels
- `internal/shared/domain/value_objects.go` — Money, Phone, Address
- `internal/shared/domain/utils.go` — phone formatting (West African)
- `internal/shared/domain/workflow.go` — RegulatoryProfile, TenantWorkflowOverrides
- `internal/shared/i18n/i18n.go` — backend locale switch
- `frontend/maagi-ui/src/plugins/i18n.ts` — frontend locale enumeration
- `configs/roles/*.yaml` — platform role templates
- `configs/features/feature_flags.json` — platform flags
- `internal/modules/financial/domain/payment_destination.go` — mobile money providers, banking
- `internal/modules/documents_management/...` — template + brand settings
- `internal/modules/messaging/...` — universal scheduler, schedule_definitions
- `internal/infrastructure/database/migrations/20251122000001_*.sql` — scheduling infra
- `internal/infrastructure/database/migrations/20260531170901_*.sql` — lease settings JSONB

### Related design proposals

- `docs/proposals/agency/workflows/temporal/` — Temporal pilot + the hybrid scheduler proposal (#567)
- `docs/proposals/agency/leases/payment-grace-period-and-period-matching.md` — recent customization of payment cadence

### Related memories (in user's memory bank)

- `project_recurring_fees_ui.md` — recurring fees stored but no UI; relevant to fee catalog work
- `project_temporal_ui_platform_admin_only.md` — Temporal UI access policy (any agency-facing scheduling UI is in MAAGI, not Temporal)
- `feedback_money_conversion.md` — money handling conventions (XOF exponent=0; respect ISO 4217)

### Next document in this folder

- `01-framework-proposal.md` — to be drafted, builds on this inventory to propose the actual customization framework architecture
