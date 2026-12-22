# MAAGI API Changelog

## 1.66.0 — 2026-12-22 — Error codes, tenant currency, spec corrections

### Added

- **Tenant currency** — `GET /tenants/current` (and `GET /tenants/{id}`) returns `currency` (ISO 4217, from the agency's settings, `XOF` by default) next to `country`.

### Changed

- **Validation errors are 400, not 500** — creating or updating an owner or a renter that breaks a rule now answers `400` with the rule's code: `NAME_REQUIRED`, `INVALID_PHONE`, `INVALID_EMAIL`, `INVALID_RENTER_TYPE` (renters), `NAME_REQUIRED`, `MANAGER_NAME_REQUIRED`, `EMAIL_REQUIRED`, `INVALID_OWNER_TYPE` (owners). The services wrap the domain errors, and the handlers compared them with `==`, so none matched.
- **`GET /owners/{id}`** answers `404` only when the owner does not exist; a database failure is a `500`.
- **`GET /properties`, owner without a linked profile** — the empty list now uses the same envelope as every other response (`items`, `total`, `page`, `page_size`, ...); before it was `properties`.

### Fixed (documentation)

- **`GET /properties`** — the pager is `page` and `page_size` (`limit` was never read), and `data` is `{items, total, page, page_size, total_pages, has_next, has_previous}`, not `{properties, pagination}`.
- **`GET /engagements`** — `page` and `page_size` replace `offset` and `limit`; the list is in `data.items`, not `data.engagements`.
- **`GET /renters`** — the list is `data.renter_profiles` with `total`, `page`, `page_size` and `summary` (there is no `total_pages`, `has_next` or `has_previous`); items carry `active_lease` and `outstanding_balance`; default `page_size` 20; the `q`, `status` and `type` filters are listed.
- **Dates** — engagement `start_date` and `end_date`, and renter `date_of_birth`, are RFC 3339 date-times (`2026-03-01T00:00:00Z`). A plain `2026-03-01` is rejected, although the spec said `format: date`.
- **`POST /renters`** — a phone number may be shared, so a `409` is for an email or a user already in use only.

## 1.65.0 — 2026-12-22 — Owner statistics, owner type filter, owner fixes

### Added

- **Owner statistics** — `GET /owners/stats` returns the total and the count per `status` and per `owner_type`, each with `previous_month` (owners that existed before the start of the month), `change` and `change_percent`.
- **Owner type filter** — `GET /owners?owner_type=` (individual, company, trust, partnership, joint_tenancy; 400 otherwise), also for `format=csv`.
- **Invitation outcome** — `POST /owners` with `send_invitation` returns `invitation_status` `pending` when the invitation was sent, or `failed` with `invitation_error` when it was not (the owner is still created and stays `none` in storage).

### Changed

- **Single owner** — `GET /owners/{id}` includes `id_verification_status`, like the list.
- **Address** — an owner's `address` is returned when any of its fields is set (a postal code or country alone included); before, it needed a street or a city, and the next update erased the others.

## 1.64.0 — 2026-12-22 — Property list filters, drafts, address merge, unit lease summary

### Added

- **List filters** — `GET /properties` reads `type`, `min_price`/`max_price` (minor units), `min_bedrooms`/`max_bedrooms`, `min_bathrooms`/`max_bathrooms`, `min_area`/`max_area`, `city`, `neighborhood` and `sortBy`/`sortOrder` (they combine with `search`, `owner_id`, `status`, `has_active_engagement` and `has_available_unit`). A value that is not a number is refused with 400.
- **Draft** — `draft` is accepted as a `status` on `POST /properties`, filtered with `GET /properties?status=draft`, and counted by `GET /properties/stats`. A draft can be saved without `owner_id` and `city`; both are needed to leave draft (400 `property_draft_incomplete`). Creating a property that is not a draft still requires `city` (400 `validation.city`).
- **Landmark, virtual tour, manager** — `landmark`, `virtual_tour_url` and `manager_id` on `POST /properties` and `PUT /properties/{id}`, and on the property in responses.
- **Unit lease summary** — a unit with a `current_lease_id` carries `current_lease`: lease number and status, renter name, start, end, move-in date, monthly rent, `balance` (what the renter owes now) and currency. On `GET /units/{id}`, `GET /units` and `GET /properties/{id}/units`.

### Changed

- **Address merge** — `PUT /properties/{id}` changes only the `address` fields sent; district, postal code, latitude and longitude are no longer wiped when left out.
- **Same exclusions everywhere** — `search` and the owner filter on `GET /properties` leave out `inactive`, `sold` and `terminated` properties like the plain list, unless `status` is given.
- **Errors** — a validation or business-rule failure on property create, update and status change answers 400 with its code instead of a 500.


## 1.63.0 — 2026-12-22 — Engagement date rules, leases by engagement, property status counts

### Added

- **Leases by engagement** — `GET /leases?engagement_id=<uuid>` lists the leases signed under one engagement.
- **Property status counts** — `GET /properties/stats` returns the tenant's property total and the count per status (all properties, not one page).
- **Error codes** — `ENGAGEMENT_START_DATE_LOCKED` (400), `ENGAGEMENT_PROPERTY_NOT_FOUND` (400) and `ENGAGEMENT_PROPERTY_HAS_NO_OWNER` (400), the last two on `POST /engagements` instead of a generic 500 `ENGAGEMENT_UNEXPECTED_ERROR`.

### Changed

- **Engagement dates** — `PATCH /engagements/{id}` refuses a new `start_date` on an `active` or `paused` engagement (same date accepted). `end_date` before `start_date` is refused on create and update (`ENGAGEMENT_END_BEFORE_START`).
- **Handover** — replacing an active engagement ends it the day before the new one starts, but never before its own start date.
- **Commission on create** — the engagement and its commission rule are saved together; if the rule cannot be saved, the create fails and nothing is kept.
- **Expiring filter** — `expiring=true` and the `expiring_soon` statistic include engagements ending today (compared by UTC calendar day, today to 30 days ahead).

## 1.62.0 — 2026-12-20 — Withholding requests and credits on the owner's tax

### Added

- **Official request** — `PATCH /tax/withholding-proofs/{id}` `{"action":"request"}` sends the renter the official request for the missing withholding documents (email, then WhatsApp or else SMS, from the agency's `withholding_proof_request` templates). A daily job (`TAX_WITHHOLDING_REQUEST_CRON`, default 08:00 UTC) sends it once for every request whose owner instalment date has passed with documents missing; there are no reminders. Each message is logged and listed in `requests` on `GET /tax/withholding-proofs/{id}` (channel, sent_to, status, manual). New error codes `tax.withholding_proof.nothing_to_request` (409), `tax.withholding_proof.request_not_sent` (422).
- **Credits** — verifying a proof request turns its withholding into credits on the owner's tax, one per fiscal year of the rent it covers, and the request becomes `credited`; `GET /tax/withholding-proofs/{id}` lists them in `credits`. Tax files: `totals.credits` on `GET /tax/dossiers` and `GET /tax/dossiers/{id}`, `credits` on the detail; `totals.outstanding` is net of credits.

## 1.61.0 — 2026-12-20 — Renter withholding proofs

### Added

- **Withholding proofs** — `GET /tax/withholding-proofs` lists one proof request per lease, owner and owner instalment date, derived from the rent invoices with a `rent_withholding` line: due date, rent months covered, amount withheld, status (`expected`, `partial`, `received`, `verified`, `requested`, `credited`), `overdue`, `required_proofs` and `documents`; `unresolved` counts withheld invoices whose owner has no taxpayer category. `GET /tax/withholding-proofs/{id}` adds the invoices. `POST /tax/withholding-proofs/{id}/documents` attaches a file uploaded with `POST /files` under a proof code; `DELETE …/documents/{document_id}` removes one; `PATCH /tax/withholding-proofs/{id}` `{"action":"verify"}` verifies a request with every document. Error codes `tax.withholding_proof.not_found`, `.unknown_proof_code`, `.incomplete`, `.locked`, `.no_instalment_dates`.

### Changed

- **Owner statement data** — each renter row carries `amountWithheld` and each site `totalWithheld` (the rent the renter withheld for the owner's tax). The statement's fallback commission (no commission posted) is on the full rent, renter withholding included.

## 1.60.0 — 2026-12-20 — Renter withholding at source on leases

### Added

- **Renter withholding** — a lease records `rent_withholding` (`from`, optional `to`): the period during which the renter keeps the owner's tax instalment out of the rent and pays the tax authority itself. Set it with `rent_withholding` on `POST /leases` or `PATCH /leases/{id}` (`{"from": null}` clears it). Only the renter types the country's rule allows (Côte d'Ivoire: company, association, government; not individuals), and the lease types when the rule limits them: otherwise 400 `rental.lease.withholding_not_allowed`; bad dates give 400 `rental.lease.withholding_dates_invalid`. Changing a lease's renter or lease type re-checks it.
- **Withholding rule** — `GET /leases/withholding-rule?date=YYYY-MM-DD` returns `available` and the country's rule for that fiscal year: `renter_types`, `lease_types`, `rates` (basis points by owner rate category: 12% for an individual owner, 15% for a company in Côte d'Ivoire), `labels`, `proofs`.
- **Rule sets** — `GET /tax/rule-sets/{id}` adds `rent_withholding` (catalog entry `withholding.rent_at_source`).
- **Rent invoices** — for a period the renter withholds, the recurring rent invoice carries an item of kind `rent_withholding` (negative, the owner's rate on the rent alone, `calc_kind` `percent_of_base`, `rate_bp`), right after the rent; the invoice total, and so what the renter owes, is the net. The rent notice shows it as a deduction row under the rent (`totalWithholding`). Agency commission stays on the full rent: the owner is credited the cash received less the commission on the gross rent.
- **Lease imports** — the lease, onboarding and combined imports read `withholds_tax` (yes/no) and `withholding_from` (YYYY-MM-DD, default the lease start; `lease_` prefix in the combined import). A row the country's rule refuses creates its lease without withholding and reports `warning_rent_withholding`.

### Changed

- **Lease type** — a lease created without `lease_type` takes it from the unit's type (the property's for a whole-property unit): commercial, office, retail and warehouse space gives `commercial`, anything else `residential`. The imports, which have no lease type column, now create commercial leases on commercial units.

## 1.59.0 — 2026-12-19 — Tax and trigger names per language from the country pack (country abstraction)

### Added

- **Rule sets** — each tax in `categories` adds `labels` (its full name per language, from the pack's rules context `tax_labels`); `label` stays the short name. Each of the `supplementary_triggers` has `labels` per language; the single-language `label` is only kept for entries recorded before.
- **Tax files** — `GET /tax/dossiers/{id}` `components` add `labels` (the tax's full name per language; none for penalties).

## 1.58.0 — 2026-12-19 — Country and currency from the agency's country (country abstraction)

### Changed

- **Tax accounts** — `jurisdiction_code` is optional on `POST /tax/accounts` and on the import lookup: the account is in the agency's country. Nothing defaults to Côte d'Ivoire any more; an agency without a country gets `tax.country_unknown` (422).
- **Tax files** — `POST /tax/fiscal-years` creates tax files in the currency of the country from its pack (`config.country_profiles.currency`), not the fee scale's; a country without one answers `tax.country_currency_unknown` (422).
- **Tax record import** — imported accounts are in the agency's country and their declarations and payments in its currency; amounts written with any currency code or symbol are read as the number.
- **Tax reports and statements** — totals with no rows are in the agency's currency instead of XOF.

## 1.57.0 — 2026-12-19 — Tax authority from the country pack (country abstraction)

### Added

- **Tax authority** — `GET /tax/authority` (`tax:view`) returns the tenant country's tax authority from its pack: `name` and `short_name` per language, `identifier_label` (the taxpayer identifier, for Côte d'Ivoire the NCC), `identifier_example`, `tax_centres` and `accounting_posts` (`code`, `name`, `city`) and `source`. `tax.authority.not_found` (404) when the pack has none, `tax.country_unknown` (422) without a country.

### Changed

- **Neutral field names** — `dgi_fiscal_reference` on fiscal profiles is now `authority_fiscal_reference`, and `dgi_reference` on taxable assets and on a tax file's `taxable_asset` is now `authority_reference`, in requests and responses.
- **Estimates** — the note code every estimate carries is `tax.estimate.authority_notice_final` (was `tax.estimate.dgi_authoritative`).
- **Notices** — a notice recorded on a tax file is titled with its notice number (was "DGI notice" and the number); existing ones were renamed.

## 1.56.0 — 2026-12-19 — Taxpayer categories from the country pack (country abstraction)

### Changed

- **Taxpayer categories** — the categories a taxpayer profile can have, and what each one means, come from the country pack (new catalog entry `taxpayer.categories`, resolved per fiscal year like the rates) instead of a fixed list. Rule sets (`GET /tax/rule-sets`, `GET /tax/rule-sets/{id}`) add `taxpayer_categories`: `code`, `labels`, `legal_identities`, `default_for`, `subcategories`, `declaration_category`, `instalment_category`, `rate_categories` and `default_asset_holding`. Côte d'Ivoire keeps its five categories with the same rules.
- **Tax accounts** — `dge_dme_sector` is renamed `taxpayer_subcategory` in requests and responses; it must be one of the category's subcategories in the pack, else `tax.taxpayer.invalid_subcategory` (was `tax.taxpayer.invalid_dge_dme_sector`), and an empty value clears it. `taxpayer_type` is checked against the pack of the account's country: a code the pack does not have is refused with `tax.taxpayer.invalid_type`, and a country whose pack has no categories accepts none and pre-fills none.
- **Rule sets** — `combined_irf_ipf_bps` is replaced by `combined_rental_value_bps` (per rate category, the rates on the annual rental value that apply to every estimate). The calendar no longer has `dge_dme_without_sector`: a category without its subcategory follows the category's own declaration window.

## 1.55.0 — 2026-12-19 — DGI notices as one line per tax of the year (country abstraction)

### Changed

- **DGI notices** — the taxes of a notice are the year's rule set categories from the country pack, not fixed fields. `POST /tax/notices` takes `lines: [{component, amount}]` instead of `irf`, `ipf`, `tvha` and `penalties`; `component` is a tax of the year or `penalties`, a component appears once, zero amounts make no line. A tax the year's rules do not have is refused with `tax.assessment.unknown_component`; a repeated one with `tax.assessment.duplicate_component`. Notices in responses carry `lines` (`component`, `amount`) and `total` instead of the four fixed amounts. `GET /tax/dossiers/{id}` adds `components`: the taxes a notice of the year may carry (`code` and the pack's `label`), then `penalties`. Existing notices keep their amounts as lines.

## 1.54.0 — 2026-12-19 — Owner-approved tax funding plans and the owner tax reserve

### Added

- **Tax funding plans** — `GET /tax/funding-plans` (`tax:view`, paged, `owner_id`), `GET /tax/funding-plans/{id}`, `POST /tax/funding-plans` (drafts a version on the owner's plan for a tax engagement, `mandate_id`; the plan is created on first use) and `PATCH /tax/funding-plans/versions/{id}` (revise a draft, or `action` `propose`, `withdraw`, `terminate` with a `reason`). Writes need the new permission `tax:plan_propose` (agency owner, agency admin, finance manager, accountant, agency manager). A version holds frequency, amount method, covered properties, effective dates, caps, shortfall rule and termination handling; versions are never edited once proposed. On approval a version becomes active from its `effective_from` and supersedes the previous active one.
- **Owner portal** — `GET /owners/me/tax/funding-plans` and `PATCH /owners/me/tax/funding-plans/versions/{id}` with `action` `approve` or `reject` (`reason` required to reject); the portal user, time, IP and version are recorded.
- **Events** — `tax.funding_plan.proposed`, `tax.funding_plan.approved`, `tax.funding_plan.rejected`, `tax.funding_plan.terminated`.
- **Owner tax reserve** — `GET /accounts/owners/funds` and `GET /accounts/owners/funds/{owner_id}` return `tax_reserved` (and `totals.tax_reserved`); `available = balance + deferred − in_progress − tax_reserved`. Funds sheet lines can have `kind` `tax_reserve`. Money in the reserve cannot fund an owner payout or an advance. Nothing sets money aside automatically yet.
- **Error codes** — `tax.funding_plan.not_found`, `tax.funding_plan.not_draft`, `tax.funding_plan.not_proposed`, `tax.funding_plan.version_in_negotiation`, `tax.funding_plan.mandate_invalid`, `tax.funding_plan.owner_not_resolved` and the other `tax.funding_plan.*` validation codes.
## 1.53.1 — 2026-12-19 — Owner portal lists the owner's engagements

### Fixed

- **Owner portal engagements** — `GET /owners/me/engagements` read the legacy management agreements table, so owners saw none of their engagements. It now lists the owner's engagements from `engagement.engagements` (rental, sales and tax; drafts left out), newest first, with `property_id`, `property_title` and `reference` added and `engagement_type` `rental`, `sales` or `tax`. New optional filters `type` and `status` (400 with `owner.engagements.invalid_type` or `owner.engagements.invalid_status`). Management agreements stay under `GET /owners/me/agreements`.

## 1.53.0 — 2026-12-19 — Fiscal years, yearly tax files, DGI notices and instalments

### Added

- **Fiscal years** — `GET /tax/fiscal-years` (`tax:view`) lists the tenant country's fiscal years with the rule set each uses, status (`open`, `closing`, `closed`), `dossier_count` and `unverified_rates`. `POST /tax/fiscal-years` (`tax:manage`, body `fiscal_year`) opens a year with that year's rule set and creates a yearly tax file for every active tax engagement; calling it again adds only what is missing (201 when the year was created, 200 otherwise). A missing taxpayer profile is created with the classification pre-filled from the owner, and a property without a taxable asset gets a parcel named after it. `skipped` lists engagements that got no tax file, with a reason code.
- **Yearly tax files** — `GET /tax/dossiers` (`tax:view`; `fiscal_year`, `status`, `owner_id`, `notice_state` `missing` or `recorded`, `search`, paged) and `GET /tax/dossiers/{id}`. One tax file per taxable asset and taxpayer of 1 January; the taxpayer never changes during the year, and current owner, registered taxpayer and funding party are kept apart. Totals: `assessed`, `obligations`, `paid`, `carried_forward` (what the same taxpayer still owed on the asset at the end of the previous year) and `outstanding`, with `next_due_date` and `overdue_count`.
- **DGI notices** — `POST /tax/notices` (`tax:manage`) records the official amounts (`irf`, `ipf`, `tvha`, `penalties` in minor units) on a tax file and creates its instalments from the country calendar: 4 × 25% for an individual, 2 × 50% for an individual enterprise or a legal entity, the last instalment taking the rounding remainder. One notice per tax file at a time; `PATCH /tax/notices/{id}` with `action` `cancel` cancels it with its unpaid instalments. `GET /tax/notices/{id}` (`tax:view`). When the taxpayer type is unknown the notice is kept and `warnings` holds `tax.obligations.taxpayer_type_required`.
- **No automatic owner expense for tax file instalments** — the daily installment-due sweep leaves instalments that belong to a yearly tax file alone: they raise no `tax.installment.due` and draft no owner property-tax expense. They show on the tax file and are paid when the agency pays them. Instalments without a tax file keep the previous behaviour.
- **Instalments** — `GET /tax/obligations` (`tax:view`; `fiscal_year` or `dossier_id`, `status`, `due_before`, paged), earliest due first, with the taxpayer and the asset.
## 1.52.0 — 2026-12-19 — Declarations list paged, filtered and counted on the server

### Changed

- **Declarations list** — `GET /tax/declarations` filters, counts and pages on the server. New query parameters: `search` (accent-insensitive; owner name or code, property title or code, declaration number, filing reference, tax centre), `status` (`paid`, `partial`, `due`, `overdue`), `quarter` (1–4), `tax_center`, `legal_status` (`none` or an active proceeding's case type) and `owner_code`. Paging uses `page`/`page_size` (at most 100); `limit`/`offset` are deprecated but still read when `page`/`page_size` are absent. The response is the standard pagination envelope plus `status_counts` (paid, partial, due and overdue over every filter except status) and `tax_centers`. Items add `payment_status`, `owner_declaration_count`, `has_legal_proceeding`, `legal_proceeding_type` and `declaration_number`; `owner_name` and `owner_salutation` are always present (salutation empty for a company). Rows are ordered by owner. `year` defaults to the current year. Invalid parameters return 400 with `tax.declarations.invalid_pagination`, `tax.declarations.invalid_status`, `tax.declarations.invalid_quarter` or `tax.declarations.invalid_legal_status`.

## 1.51.0 — 2026-12-18 — Owner names with their title in tax accounts; declaration fees report pages, search and owner status

### Added

- **Declaration fees report** — each owner of `GET /tax/reports/declaration-fees` carries `owner_salutation`, the title code of an individual owner (`mr`, `mrs`, `miss`, `dr`, `me`, `pr`; empty for a company), so the screen names owners with their title like everywhere else.
- **Tax accounts** — `GET /tax/accounts`, `GET /tax/accounts/{id}` and `GET /tax/accounts/owner/{owner_id}` carry `owner_name`, `owner_salutation` (empty for a company) and `owner_type`, so the taxpayer list names every owner without loading the owners separately.

### Changed

- **Declaration fees report** — `GET /tax/reports/declaration-fees` returns its owners one page at a time (`page`, `page_size`, default 20, at most 100), most forgone first then by name, with `total`, `page`, `page_size` and `has_next`; `only_forgone=true` keeps the owners with a forgone fee. `search` (owner name or code, property title or code; accent- and case-insensitive) narrows the list. Deleted owners are no longer included, and inactive owners are left out by default: `owner_status` (`active`, `inactive`, `all`) sets which owners the report covers, each owner carries `owner_status`, and `inactive_owner_count` counts the inactive owners with rent in the year. `totals` and the new `owner_count`, `property_count` and `owners_with_forgone` cover every owner of the status filter, whatever the search. A caller that read every owner from one response now pages with `page_size`.

## 1.50.0 — 2026-12-14 — Property fiscal profiles, taxable assets, tax rule sets and declaration fees

### Added

- **Property fiscal profiles** — `GET /tax/fiscal-profiles?property_id=` (`tax:view`) lists every version of a property's fiscal profile (units included), newest first; `GET /tax/fiscal-profiles/{id}` (`tax:view`); `POST /tax/fiscal-profiles` (`tax:manage`) adds a version. Versions are effective-dated (`effective_from`, `effective_to`, `is_current`): a change adds a version and closes the current one the day before, and the facts of an existing version are never edited. Every version after the first needs `change_reason` (error code `tax.fiscal_profile.change_reason_required`); each version keeps `change_reason`, `created_by` and `created_at`. Facts: `dgi_fiscal_reference`, `land_title_number`, `cadastral_reference`, `land_area_sqm`, `built_area_sqm`, `completion_date`, `development_status` (`built`, `undeveloped`), `use` (`residential`, `commercial`, `mixed`), `exemption_notes`.
- **Taxable assets** — `GET /tax/taxable-assets` (`tax:view`; filters `property_id`, `status`), `GET /tax/taxable-assets/{id}`, `POST /tax/taxable-assets`, `PATCH /tax/taxable-assets/{id}`, `DELETE /tax/taxable-assets/{id}`, `POST /tax/taxable-assets/{id}/properties` and `DELETE /tax/taxable-assets/{id}/properties/{link_id}` (`tax:manage`). An asset (`parcel`, `building` or `unit`) can cover several properties or units, and a unit can belong to a larger asset.
- **Fiscal rules catalog** — `GET /tax/rules-catalog` (`tax:view`; filters `rule_key`, `fiscal_year`) lists the country's individually versioned, fiscal-year-effective rule entries (`rate.irf`, `rate.ipf`, `rate.tvha`, `fee_scale.declaration`, `calendar.declaration`, `calendar.instalments`, `withholding.remittance`, `supplementary.triggers`) with `applies_to`, `value`, `effective_from_fiscal_year`, `effective_to_fiscal_year`, `version`, `supersedes`, `superseded_by`, `source` and the verification status. A change is a new entry that supersedes the old one; the catalog is read only and platform-managed. Example: TVHA was 2% on the rental value in 2025 (`ci.rate.tvha.v1`) and is 0.2% on the market value from 2026 (`ci.rate.tvha.v2`, 2026 fiscal annex).
- **Tax rule sets** — rule sets are now the resolved snapshots of the catalog, one per fiscal year (2025, 2026, 2027 for Côte d'Ivoire); each rate carries `catalog_entry_id` and `catalog_version`, `basis` lists every entry the rule set rests on, and it is `verified` only if every one is. `GET /tax/rule-sets` and `GET /tax/rule-sets/{id}` (`tax:view`) return the versioned rules of the tenant's country: categories, rates, calendar, declaration fee scale and supplementary declaration triggers, with `verification_status` (`unverified`, `verified`), `can_drive_automation` and `unverified_rates`. All Côte d'Ivoire rule sets (2026, 2027) are `unverified`: they support estimates labelled "Unverified rates" and nothing automatic.
- **Rates** — `rates` lists `rate_bps` (basis points) per `category` (`irf`, `ipf`, `tvha`) and `taxpayer_type`, with the `base` (`annual_rental_value` or `market_value`), `applies_when` (`where_applicable` for TVHA, which is never added to every estimate) and the `condition` the rate assumes (income-producing property under the ordinary regime). `combined_irf_ipf_bps` gives IRF plus IPF, derived. Rates are listed for `individual`, `individual_enterprise` and `legal_entity` (2026 matrix, income-producing property, base the fiscal rental value: individual 3% + 9% = 12%; individual enterprise and company 4% + 11% = 15%); DGE and DME use the legal entity rates. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality.
- **Calendar** — `calendar` is the statutory calendar of the fiscal year with concrete ISO dates (generated from the country's yearly template): declaration windows (`annual_required` false means an unchanged property needs only an annual review, no filing), instalments with their dates, `supplementary` (`statutory_days` is null: no rolling deadline; `statutory_rule` `next_ordinary_campaign` is unconfirmed and never makes a task legally overdue) and `withholding_remittance_day_of_month`. `internal_calendar` is the agency's own working calendar, kept apart and never a legal deadline: `reminder_days`, `supplementary_internal_days` and `targets` (review, preparation, approval, filing). Rule sets also carry `country_code`, `rule_version`, `legal_references` and `official_extensions`.
- **Fee preview** — `GET /tax/rule-sets/{id}/fee-preview?annual_rental_value=` (`tax:view`; amount in minor units, optional `currency` and `owner_id`) returns the scale fee (excluding VAT, VAT, total, slices) and, after the agency's policy or the owner's override, `charged_fee`, `forgone` and `policy` (`kind`, `discount_percent`, `source`: `owner`, `agency` or `default`). A projection, never an invoice; `basis` names the fee scale's catalog entry and `note` is `tax.estimate.dgi_authoritative` (every amount MAAGI computes is an estimate: the DGI assessment is final).
- **Declaration fee policy** — the agency settings `tax.declaration_fee.policy` (`scale` default, `discount`, `waived`) and `tax.declaration_fee.discount_percent` (0 to 100) lower what the agency charges; the legal scale is a cap, so a policy can never raise the fee. An owner can override it on their taxpayer profile.
- **Internal calendar settings** — `tax.declaration.reminder_days` (default 30, 15, 7, 1), `tax.supplementary_declaration.internal_days` (default 30) and `tax.declaration.internal_target_overrides` (for example `{"individual.review": "08-15", "legal_entity.approval": 12}`: a month-day, or days before the legal deadline) tune the agency's own targets. They never change a statutory date.
- **Forgone fees report** — `GET /tax/reports/declaration-fees?fiscal_year=` (`tax:view`): per owner and per property, `annual_rental_value`, `scale_fee`, `charged_fee` and `forgone` (each excluding VAT, VAT and including VAT), the policy that applied, and totals. `rental_value_source` states the base: `lease_monthly_rent_x_months_in_force`, the monthly rent of the property's leases in force that year (active, renewed, expired or terminated) times the calendar months of the year each lease touches.
- **Property fiscal classification** — fiscal profile versions carry `asset_holding` (`personal` or `enterprise`), versioned like the other facts. It defaults from the owner's taxpayer classification (enterprise for legal entities and DGE/DME, personal for individuals; unset for an individual enterprise, who chooses per property). Nothing about it blocks saving: classification and holding only feed estimates, so a missing or inconsistent holding is reported by the estimate, not at save. The pair (taxpayer classification, asset holding) resolves the rate category: individual + personal → individual rates; individual enterprise + enterprise → individual enterprise rates; individual enterprise + personal → individual rates; legal entity, DGE and DME → company rates. An estimate that cannot resolve a rate category answers with an error code and never guesses: `tax.fiscal_profile.asset_holding_required` (an individual enterprise with no holding), `tax.classification.personal_asset_requires_individual_taxpayer` (a company with a personal asset), `tax.classification.enterprise_asset_requires_enterprise_taxpayer` (an individual with an enterprise asset), `tax.estimate.taxpayer_type_required`.
- **Error codes** — the new endpoints answer with a stable `code` and no translated text, for example `tax.fiscal_profile.effective_from_not_after_current`, `tax.asset.link_exists`, `tax.rule_set.not_found`, `tax.country_unknown`, `tax.declaration_fee.policy_not_allowed`, `tax.taxpayer.dge_dme_sector_required`.

### Changed

- **Tax accounts** are now the taxpayer profile: responses and `POST /tax/accounts`, `PATCH /tax/accounts/{id}` carry `taxpayer_type` (`individual`, `individual_enterprise`, `legal_entity`, `large_enterprise`, `medium_enterprise`; `null` while unknown), `dge_dme_sector` (`industrial`, `commercial`, `services`; optional for a large or medium enterprise: without it the general company deadline applies, as the rule set's `calendar.dge_dme_without_sector` says), `tax_regime` (optional text), `origin` (`manual` default, `import` for accounts created by imports; read-only), and the owner's fee override `declaration_fee_policy` and `declaration_fee_discount_percent` (`null` = agency setting; `"inherit"` clears it). A new profile's `taxpayer_type` is pre-filled from the owner's legal identity (individual; company, trust, partnership and joint tenancy are legal entities; `null` only for an owner with no type), and existing profiles were set from the owner record in the migration. The agency can change it (for example to `individual_enterprise`, or to a large or medium enterprise); it only feeds estimates, the DGI notice is final, and nothing here needs a confirmation. A legal entity, joint tenancy included, cannot be classified `individual` or `individual_enterprise` (`tax.classification.incompatible_with_legal_identity`); a natural person can be any classification.

## 1.49.0 — 2026-12-13 — Changing tax data needs `tax:manage`

### Changed

- **Tax writes** — every `POST`, `PUT`, `PATCH` and `DELETE` under `/tax/*` (tax accounts incl. `/tax/accounts/lookup`, `/tax/accounts/{id}/account-number`, suspend/activate; `/tax/assessments`; `/tax/declarations` incl. `bulk-delete`; `/tax/payments`; `/tax/legal-proceedings`) now requires the new `tax:manage` permission; a caller with only `tax:view` gets `403`. Reads keep `tax:view`. `tax:manage` is granted to the agency owner, agency administrator, finance manager and accountant.
- **`POST /tax/statements/owner`** and **`POST /tax/statements/yearly-summary`** stay on `tax:view` — they render a PDF from existing data and change nothing.

## 1.48.0 — 2026-12-13 — Account numbers masked; showing one is recorded

### Changed

- **Payment destinations** — `GET /payment-destinations` and `GET /payment-destinations/{id}` (and the create, update and verify responses) mask `account_number`, `iban`, `rib_key` and `routing_number` in `details` to their last 4 characters (`••••0008`) for every account and every caller; agency administrators no longer see the agency's collection accounts in full there. Documents (statements, invoices) still print the full collection account.
- **`PATCH /payment-destinations/{id}`** — a masked value of those keys sent back in `details` keeps the stored value; it is never saved.
- **Vendors** — `bank_details.account_number`, `iban` and `routing_code` are masked the same way in every vendor response (list, get, create, update). On `POST /vendors` and `PATCH /vendors/{id}`, a masked value sent back keeps the stored number (dropped when none is stored); a new value replaces it. Changes to a vendor's bank details now appear in its payout account's history (`created`, `updated`).

### Added

- **`GET /payment-destinations/{id}/details`** (`financial:update`; the agency's own accounts need an agency administrator) — `{id, details}` unmasked. Each call adds a `viewed` entry to the account's history; when it cannot be recorded, nothing is returned.
- **`number_changed_at`** on payment destinations — when the account's number (account number, IBAN, SWIFT, routing number, RIB key or Mobile Money phone) was last changed after creation; absent when it never was.
- **History** — new action `viewed`, and `changed_by_name` (the user's name; absent when unknown) on each entry.

## 1.47.0 — 2026-12-13 — Change history of payout accounts

### Added

- **`GET /payment-destinations/{id}/history`** (`financial:read`) — every create, update, verification and removal of a bank or Mobile Money account: `{id, action, changed_by, changed_at, changes}`, newest first, `changes` as `{field: {from, to}}`. Account numbers, IBANs, SWIFT codes, routing numbers and RIB keys appear only as their last 4 characters (`••••0008`). The history is append-only.
- **Disbursement `destination_snapshot.number_tail`** — the last 4 characters of the account number (IBAN, or the phone for Mobile Money) the payout went to, as `••••1234`; absent when the account has no number (cash, cheque, other). Payouts made before this change do not have it.

## 1.46.0 — 2026-12-13 — Titles beside party names

### Added

- **Party titles** — wherever a response gives a name the server put together for a renter, owner or payer, it now also gives that person's title code beside it (`mr`, `mrs`, `miss`, `dr`, `me`, `pr`), named after the name field: `owner_name` → `owner_salutation`, `renter_name` → `renter_salutation`, `payer_name` → `payer_salutation`, `payee_name` → `payee_salutation`, `client_name` → `client_salutation`, `tenant_name` → `tenant_salutation`. Disbursements, whose payee name is in `payee_snapshot`, get `payee_salutation`, read from the owner or renter when the payout is read. A company, trust or other non-person has none (its stored title is its contact person's). The name itself is unchanged. This covers leases and lease parties, move events and comparisons, the monthly invoice preview, invoices, recurring schedules, renter statements, renter and owner accounts, arrears, collections, Payment Center funds, batches, exceptions and recovery plans, owner advances and statement-line reviews, engagements, owner statements, owner groups, the owner portal, tax reports and declarations, and the agency reports.

- **`localization.party_titles`** — a new agency setting (`/settings/config`, boolean, default on; a country pack can set its default under `defaults.party_titles`). Off, screens, documents and messages name people without their title; the `*_salutation` fields are still sent.

### Changed

- **Documents and messages** name a person with their title ("Mme Awa Koné"; a company by its name, or through its contact person in a greeting): invoices, proposals, renter account statements, move-out reports, termination notices, renewal offer letters and tax statements, and the payout notice, owner statement, rent reminder, renter portal invitation, rent notice, pay-online link and receipt emails. New versions of the platform's lease agreement (the owner's title) and renewal offer letter (formal French greeting) templates; an agency's own copies are unchanged.

## 1.45.0 — 2026-12-12 — Payouts end at Paid; owner payout notice; statement lines in the approvals queue

### Changed

- **Disbursements** — the `validate` step is removed: `confirmed` (Paid, the payee has the money) is the end of a payout, and `validated` is no longer a status (existing validated payouts are now `confirmed`). `PATCH /disbursements/{id}` no longer takes `{"action":"validate"}`; cancel is refused once sent and fail once paid. A `mobile_money` disbursement is Paid as soon as it is sent: `mark_deposited` also confirms it. Imported payouts are created `confirmed`.
- **`GET /disbursements/kpis`** — `pending_validation_count` and `pending_validation_total` are removed; a paid payout is no longer counted as pending.
- **`GET /payment-exceptions`** — new kind `statement_line` (group `exception`): an imported statement line to sort out, with its review reason as `detail`, its text as `description` and the suggested cost `category`. It is closed by sorting it out, not by `resolve`/`dismiss` (`400 statement_line_needs_sorting`).
- **`PATCH /financial/review-items/{id}`** — `action` is only `decide`; new outcomes `owner_payout` (a completed payout to the owner, dated as the line, with an optional `method`), `settled_before_go_live` and `duplicate` (nothing recorded). `owner_id` names the owner in the same call (the `move` action is removed); the `ask` action is removed.

### Removed

- **`POST /financial/review-items`** — lines are no longer held by hand; they come only from imports.

### Added

- **Payout notice** — reaching Paid raises `disbursement.paid` (financial-events). An owner then gets the agency's `payout_notice` template by email, SMS and WhatsApp (each when the owner has the address and the sender is configured), each recorded in `financial.payout_notices`. `payout_notice` is a new document template type with `email`, `sms` and `whatsapp` variants (English and French); an agency rewords it by cloning the platform's (`POST /templates/{id}/clone`). The email's `<title>` is its subject.

## 1.44.1 — 2026-12-11 — Every owner advance needs the agency owner

### Changed

- **Owner advances** — approving any advance now needs `financial:advance_approve` (the agency owner), whatever its amount, whether it was requested on its own (`PATCH /owners/{id}/advances/{advance_id}` approve) or is the advance part of a payment batch. Before, advances up to 150,000 could be approved without it. Without the permission the approval is refused with `advance_approval_required`.

## 1.44.0 — 2026-12-07 — Disbursement batches with a funding plan

### Added

- **`POST /payment-batches`** — prepare a batch: `rows` of `owner_id`, `amount` (minor units), `advance` (the part of `amount` agreed as an agency advance, 0 when none) and `method` (`bank_transfer`, `mobile_money`, `cash`, `check`), optional `notes`. Per owner, the part covered by the owner's available funds (owner funds `available`) becomes a draft disbursement, checked and reserved under a per-owner lock; the part above it, sent as `advance`, becomes an owner advance request (agency funds) for the agency owner to approve. The server never decides an advance: when the owner's funds changed since the plan was made, the batch is refused with `batch_funds_changed`. Owners who owe the agency are refused (`batch_owner_owes_agency`); other `400` codes: `batch_empty`, `batch_too_many_rows` (200), `batch_duplicate_owner`, `batch_invalid_amount`, `batch_invalid_method`, `batch_owner_not_found`. A row that cannot be prepared is kept with `state: failed` and an `error_code` (for example `insufficient_funds`); the others go ahead. Returns the `DisbursementBatch` with a `reference` such as `B20261207-01`.
- **`GET /payment-batches`** — Payment Center batches, newest first: totals (`from_funds_total`, `advance_total`, `total`), row counts and `status` (`awaiting_approval`, `ready`, `sending`, `completed`, `cancelled` when every row was stopped before paying, `failed`) worked out from the rows' disbursements and advances, plus `has_issues`. `GET /payment-batches/{id}` returns the same with `rows` for these batches.
- **`GET /accounts/agency/funds`** — agency funds available for advances: `agency_funds` (commission earned and kept), `advances_outstanding`, `approved_unpaid`, `available`, and `awaiting_approval` (not deducted).
- **`PATCH /payment-batches/{id}`** — `{"action":"retry_failed"}` or `{"action":"complete"}` (with optional `payment_method`, `external_reference`), replacing the action-verb routes. For batches with a funding plan: `{"action":"request_signature"}` sends the draft disbursements for signature, and `{"action":"mark_sent","reference":"..."}` records the signed payments as sent, paying each owner's approved advance at the same moment as the part from their funds (one payment). Both take optional `row_ids` and return `DisbursementBatchActionResult` (`batch`, `done`, `not_done` with a `code` per row: `signature_needed`, `advance_awaiting_approval`, …). `mark_sent` without a reference: `400 batch_reference_required`.

- **`GET /payment-exceptions`** — the Payment Center's approvals and exceptions queue: advances waiting for approval, disbursements waiting for a signature, bank transfers with no bank details, payments failed in the last 60 days, owners whose collections are not cleared, owners who owe the agency. Each item has a `key` (`<kind>:<entity_id>`), payee, amount, `since`, batch `reference`, and `assignee_id`/`assignee_name`; `counts` per kind and `total` cover the whole queue. Filters: `assignee=me`, `kind`.
- **Approvals and exceptions groups** — each item has a `group`: `approval` (advance_approval, signature), `exception` (missing_bank, failed_payment) or `monitoring` (owes_agency, waiting_clearance). The list adds `group_counts`, `action_total` (approvals + exceptions), `owed_total`, `currency` and `closed_total`, and takes `group` and `state=closed`. Items carry `note`, `note_by`, `note_at`, and on closed items `resolution`, `resolved_by`, `resolved_at`. Monitoring items reach My Work only when assigned.
- **`PATCH /payment-exceptions/{key}`** — `{"action":"assign","assignee_id":"..."}`, `{"action":"unassign"}`, `{"action":"note","note":"..."}`, `{"action":"resolve"}` / `{"action":"dismiss"}` (closed at the item's current amount; it opens again by itself when the amount changes) and `{"action":"reopen"}`. Assigned items appear in the assignee's My Work (`GET /reporting/my-work/items`, `work_type` `payment_<kind>`, `link_entity_type` `payment_exception`); unassigned ones sit in the agency queue.

### Changed

- **`GET /disbursements`** — `status` takes several statuses separated by commas (Payables: `draft,pending_signature,deposited`; History: `confirmed,validated,cancelled,failed`), so counts and pages cover the whole tab. Each item carries `funding` (`DisbursementFunding`: `source` — `owner_funds`, `agency_funds`, `deposit`, `tax_withheld` — plus the `advance` paid with it, `advance_status`, `batch_id`, `batch_reference`).
- **`GET /disbursements`** — `paid_from` / `paid_to` (YYYY-MM-DD) filter on the day the money left (deposited, else confirmed or validated) or the payment was stopped: the Payment Center History period.
- **`GET /disbursements/{id}`** — adds `funding`, `ledger_entries` (the legs it and its partial payments posted) and `owner_statement` (the owner's statement whose period contains the day the money left).
- **`GET /disbursements`** — adds `amount_total` and `currency`: the total of every row matching the filters (History period total). **`GET /disbursements/kpis`** — exact counts and totals (one aggregate query; previously the first 100 rows of each step) and optional `payee_type`.
- **`GET /expenses`** — `paid_from` / `paid_to` (YYYY-MM-DD) filter on the day a bill was paid; the response adds `amount_total` and `currency` for every matching expense. The Payment Center pays approved supplier bills with the existing `PATCH /expenses/{id}` `{"action":"mark-paid"}` and lists paid ones in History.
- **Disbursement destination** — a bank transfer or mobile money disbursement created without a destination gets the payee's default account of that kind; one created before the payee had an account gets it when it is sent for signature or recorded as sent. The approvals queue lists missing bank details only while the payee has no bank account for payouts; owner funds `has_primary_bank` reads the payee's bank accounts.
- **Live updates** — every successful write on a payment path (disbursements, payment batches, approvals and exceptions, payment destinations, expenses, payments, invoices, accounts, owner advances) is announced on the financial SSE stream (`GET /sse/financial`, event `financial_update`, `event_type` `payment_center.changed`, no data) so open Payment Center screens refetch.
- **`POST /disbursements`** for an owner — checked against the owner funds read model (`available`, under the per-owner lock), as batches are: more than available is refused with `409 INSUFFICIENT_CLEARED_FUNDS`. The Payment Center then offers to pay what is available, to add an agency advance (prepared as a one-owner batch, approved by the agency owner and sent with the payment), or to defer.
- **Owner recovery plans** — `GET/POST /owner-recovery-plans`, `GET/PATCH /owner-recovery-plans/{id}` (`approve` / `reject` by the agency owner, `cancel`). An owner who owes the agency repays on the instalments of an agreement; once approved, the owner funds `deferred` figure (instalments not yet due) is added back: `available = balance + deferred − in_progress`, and `owes_agency` only counts what has fallen due. Plans waiting for approval appear in `GET /payment-exceptions` as kind `recovery_plan`.
- **`GET /payment-batches/{id}`** rows add `destination_label` (the account each payment goes to, as a label) for the sending instructions.
- **Owner advance approval** (`PATCH /owners/{id}/advances/{advance_id}` with `approve`): an agency-funded advance is refused with `400 agency_funds_insufficient` when it would take the agency funds available below zero (checked under a per-agency lock). An advance prepared in a batch is approved without being paid (`status: approved`); it is paid when its batch is recorded as sent.
- **`PATCH /disbursements/{id}`** with `mark_deposited`: a disbursement prepared in a batch whose advance is not paid yet is refused with `400 disbursement_sent_with_batch`; it is sent from its batch.
- **Vendor payments pay approved bills** — `POST /disbursements` for payee_type `vendor` requires `bill_ids` (approved bills of that vendor, in the payment's currency, not already in a payment under way) and `amount` equal to their total (`400 VENDOR_BILLS_REQUIRED`, `BILLS_ONLY_FOR_VENDORS`, `BILL_NOT_FOUND`, `BILL_VENDOR_MISMATCH`, `BILL_CURRENCY_MISMATCH`, `BILL_AMOUNT_MISMATCH`; `409 BILL_NOT_APPROVED`, `BILL_PAYMENT_IN_PROGRESS`). Sending it (`mark_deposited`) marks each bill paid and posts the bill's payment (it previously posted the payment as a new cost); cancelling or failing it releases the bills; it is paid in one go (`409 DISBURSEMENT_PAYS_BILLS_IN_FULL` on partial payments). Disbursements carry `bills`; expenses carry `payment_in_progress` (`disbursement_id`, `disbursement_status`), and such a bill is refused `mark-paid` and `void` with `expense_payment_in_progress`.

### Removed

- **`POST /payments/vendor`** — answers `410 ENDPOINT_REMOVED`; pay a vendor with `POST /disbursements` (payee_type `vendor`, `bill_ids`).

### Deprecated

- `POST /payment-batches/{id}/retry-failed` and `POST /payment-batches/{id}/complete` — use `PATCH /payment-batches/{id}` with the matching `action`. They answer with `Deprecation` and `Link` headers.

## 1.43.0 — 2026-12-07 — Owner funds before disbursement

### Added

- **`GET /accounts/owners/funds`** — the Payment Center Funds tab: per open owner account, `owner_name`, `owner_code`, `property_count`, `brought_forward` (an imported opening balance always counts here), `collected` (gross, including rent paid from renter credit), `commission`, `deductions`, `adjustments` (other credits), `balance`, `in_progress` (disbursements created but not yet sent, net of partial payments); `brought_forward + collected − deductions + adjustments = balance`, `not_cleared` (renter payments recorded but not yet cleared; they are not in the balance), `available` (`balance − in_progress`) and `status` (`ready`, `in_progress`, `waiting_clearance`, `owes_agency`, `nothing_to_pay`), plus `totals`. Amounts are minor units of `currency`. Optional `as_of=YYYY-MM-DD` shows every figure as it stood at the end of that day, `in_progress` and `not_cleared` included (disbursements created by then and not yet sent; renter payments received by then and cleared later or not at all); the sheet takes the same parameter.
- **`GET /accounts/owners/funds/{owner_id}`** — the owner funds sheet: the same summary, every movement in the period (`kind`: collection, expense, advance_recovery, disbursement, adjustment; collections carry the rent month paid, renter, unit, method, date received, gross and commission), `open_disbursements`, `uncleared_payments` and `unexplained` (0 when the sheet adds up). The period starts just after the owner's last disbursement posted to the ledger, or at the start of the as-of month. `404` with `owner_account_not_found` when the owner has no open account.

## 1.42.0 — 2026-12-06 — Title (civilité) on renters and owners

### Added

- **Renters** — `salutation` on `GET/POST /renters`, `GET/PUT/PATCH /renters/{id}`: the renter's title, or the contact person's when the renter is a company. `null` when none.
- **Owners** — `salutation` (the owner, when a person) and `manager_salutation` (the manager or representative, `manager_name`) on `GET/POST /owners`, `GET/PUT/PATCH /owners/{id}`. `null` when none.
- Codes: `mr`, `mrs`, `miss`, `dr`, `me`, `pr`; documents print them per language (French M., Mme, Mlle, Dr, Me, Pr; English Mr, Mrs, Miss, Dr, Prof.). On updates, omitting the field leaves it unchanged; an empty string clears it.
- **Imports** — owner and renter files take `owner_salutation`, `owner_manager_salutation` and `renter_salutation` (M, M., Monsieur, Mme, Mlle, Dr, Me, Pr ... accepted, accents and case ignored). A bad value never rejects a row: it is stored empty and shown as a row warning in the preview. A re-import sets the title on existing owners and renters. `POST /imports/owners` lists row `warnings` next to `errors`.
- Documents: `civility` is filled from the renter's title in the lease contract, rent notice and receipts; `representative_civility` (company renter's contact person, owner's manager) is added to them and to the owner statement.
- **`GET /renters/{id}/account-statement`, `GET /renters/me/account-statement`** — the `renter` block adds `display_name` (the name with its title in the statement language: "Mme Affoué Kouamé"; a company renter "SCI Kncig, représentée par M. Kouassi" / "SCI Kncig, represented by Mr Kouassi") and `salutation` (the code, `null` when none). The language follows `Accept-Language` (`en` or `fr`, default `fr`). The statement PDF prints `display_name`.
- **Prospects** — `salutation` on `GET/POST /prospects`, `GET/PUT/PATCH /prospects/{id}`: the prospect's title (same codes), `null` when none; omitting it on an update leaves it unchanged, an empty string clears it; an unknown code gives `400` with `code: invalid_salutation`. It is copied to the renter when the prospect converts (unless the renter already has one) and fills `civility` in the proforma (`prospect.civility` and `tenant.civility`, in the document language, plus an empty `representative_civility`).
- **Prospect import** — the prospects file takes `prospect_salutation` (same accepted values; an unknown value is stored empty with a row warning, never a rejected row).
- **`GET /owners/statements`** — each owner row adds `salutation` (the title code of an owner who is a person; omitted for a represented owner, whose name is the company's, and when none).
- **`GET /statements`** — renter rows add `salutation` (the title code of a renter who is a person; omitted when none and for a company renter). The lists show it before the name.

### Errors

- **`400`** with `code: invalid_salutation` when a request carries an unknown title code.

## 1.41.0 — 2026-12-06 — Owner statements settle on generation; owner code in the month's statements

### Changed

- **`POST /owners/{id}/statements`** — the new statement goes through review by exception: `finalized` (ready to send) when no review rule trips, else `pending_review` with its reasons. It was left in the legacy status `issued`, which the review step refused, so no generated statement was ever settled. `500 statement_not_settled` when the statement was saved as a draft but the review rules could not be applied (reviewed by hand). The month run (`POST /owners/statements`) and scheduled runs settle the same way.
- Statements still `issued` and never sent are settled the same way once at startup. Nothing is sent.
- **`GET /owners/statements`** — each owner row carries `owner_code` (empty when the owner has none), shown under the owner's name and searchable.

## 1.40.0 — 2026-12-05 — Documents render as jobs; Documents Hub on the server

PDFs are rendered by background jobs. A request that waits for a PDF gets it when it is ready within `PDF_INTERACTIVE_WAIT` (default 3 s), and a 202 otherwise; the user is notified when it is ready.

### Added

- **`GET /documents/{id}/revisions`** — each render of a document, newest first: `rendering`, `ready` (PDF size and SHA-256) or `failed` (`failure_code`).
- **`GET /documents/render_failures`**, **`PATCH /documents/render_failures/{id}`** `{"action": "retry"}` (agency admins) — documents whose render failed its last attempt, and queuing them again.
- **`GET /files`** — `q`, `type` and `exclude_type` (repeatable: `rent_notices`, `invoices`, `receipts`, `statements`, `other`), `entity_type` + `entity_id`, `sort` (`date`, `name`, `size`), `order`. `400 invalid_file_type` for an unknown type.
- **`PATCH /invoices/{id}`** — `generate` documented (issues the invoice's rent notice PDF).
- `ErrorResponse` documents `code` and `details`, which error responses already carried.

### Changed

- **`GET /files`** returns `{files, total, limit, offset}` (was a bare list), at most 200 per page. Without `entity_type` it lists documents only (the Documents Hub): generated document PDFs, documents imported from a ZIP and owner disbursement attachments. Import source files, photos, signatures and cheque scans are left out; an entity's files are all listed with `entity_type`. Files imported encrypted download decrypted through `/files/{id}/inline`.
- **`POST /documents/generate`** — `201` with `status: ready` and `revision`, or `202` with `status: rendering`. `422 rent_notice_unnumbered` for a `rent_notice` without an entity that numbers it: rent notices take the agency's number and are issued from their invoice.
- **`PATCH /rent-notices/{id}`** (`generate`, `regenerate`) and **`PATCH /invoices/{id}`** (`generate`) — `202` while the PDF is being prepared (`pdf_status: rendering` on notices). A regenerated notice keeps serving its earlier PDF until the new one is ready.
- **`503`** with `document_preparing` (and `Retry-After: 3`) or `document_renderer_busy` on routes that serve a PDF: document regenerate, rent notice PDF, renter receipts, owner statement PDFs (agency and owner portal), tax owner statement and yearly summary.

## 1.39.0 — 2026-11-30 — Rent notices: own path, regenerate, document settings

Rent notices (avis d'échéance) were served under `/renter-statements`, a name that suggests the renter's account statement (`/renters/{id}/account-statement`). They now have their own path; the old paths keep working, deprecated.

### Added

- **`/rent-notices`**, **`/rent-notices/{id}`**, **`/rent-notices/{id}/document[/content]`** — the agency's rent notices (same requests and responses as `/renter-statements`).
- **`/renters/me/rent-notices`**, **`/renters/me/rent-notices/{id}/document[/content]`** — the renter's own notices (same as `/renters/me/statements`).
- **`GET /rent-notices?invoice_id=`** — the notice issued for an invoice's lease period (zero or one row).
- **`PATCH /rent-notices/{id}`** `{"action": "regenerate"}` — renders the notice's PDF again with the current templates and document settings. The notice keeps its number.
- **`engine`** on template versions (`GET /templates/{id}/versions`, `GET /templates/{id}/versions/{versionId}`): `html` (every version today) or `typst`.
- **Document settings** `documents.print.legal_line` and `documents.print.payment_details` (agency, default `true`; `PATCH /settings/config`) — whether documents print the agency's legal details line and how to pay (collection accounts and payment reference). Off, templates receive an empty `agency.legal.line` / `agency.collection`.

### Changed

- Rent notices: "Mode de règlement" (`data.property.paymentMode`) lists the ways to pay the agency's documents show (e.g. "Virement bancaire, Mobile Money"); it was always empty. The arrears line reads "Impayés Juin 2026" (one month) or "Impayés Mars 2026 – Juin 2026", with accented month names.

### Deprecated

- **`/renter-statements/*`** → `/rent-notices/*`; **`/renters/me/statements/*`** and **`/renter-statements/me/*`** → `/renters/me/rent-notices/*`. Responses carry `Deprecation` and `Link: rel="successor-version"` headers.

## 1.38.0 — 2026-11-30 — Agency legal details and collection accounts

### Added

- **`PUT /tenants/current/legal-details`** (agency admins) — the agency's legal details, validated against its country's `business_registration` form; stored in `company_info.legal`.
- **`GET /payment-destinations/{id}/payments`** — what a collection account received over a period, with totals, to reconcile with its statement.
- **`POST /payments/invoice-settlement`** — optional `collection_account_id`: the agency collection account the payment was received in (`invalid_collection_account` when it is not one of the agency's active collection accounts).
- **`GET /settings/ui-schemas[/:name]`** — fields carry `applies_when` (`{"<field>": "<value>"}`: shown, and required, only while that field has that value).

### Changed

- **`/payment-destinations`** — `payee_type=agency` (with `payee_id` = the caller's agency) lists and creates the agency's own collection accounts; creating, changing, verifying or deleting them requires an agency administrator (`AGENCY_ADMIN_REQUIRED`). Requests and responses carry `purposes`, `bank_id`, `show_on_documents`, `sort_order` and `notes`. An unknown `payee_type` answers `INVALID_PAYEE_TYPE` (was lowercase on create).

## 1.37.0 — 2026-11-30 — One account store; owner bank accounts isolated per agency

The accounts of the agency, owners, vendors and renters are stored in one table, `financial.party_accounts` (formerly `financial.payment_destination`). No route is added or removed; response shapes are unchanged.

### Fixed

- **`/owners/{id}/bank-accounts`** (`GET`, `POST`), **`/owners/{id}/bank-accounts/full`** (`GET`) and **`/owners/{id}/bank-accounts/{account_id}`** (`PATCH`, `DELETE`) — answer `404` when the owner is not in the caller's agency, or the account does not belong to that owner. Before, these routes did not check the owner's agency, and the account routes ignored the owner in the URL.

### Changed

- **Owner bank accounts and payout destinations are the same records**: an account created on an owner (`POST /owners/{id}/bank-accounts`) is listed by `GET /payment-destinations?payee_type=owner&payee_id=…` and can be paid into, with no copy.
- **Vendor `bank_details`** (`/vendors`) — stored as the vendor's primary payout account; the field is read and written as before.
- **Account numbers, IBANs, SWIFT codes, routing numbers and RIB keys** are stored encrypted for every holder (they were only for owners). Responses are unchanged.
- **`POST /payment-destinations`** — `payee_type` must be a payee (`owner`, `vendor`, `renter`, `tax_authority`, `other`); bank account `details` accept `bank_code`, `branch_code` and `rib_key`.
- **Disbursements** — a destination must be a payout account of the payee; a collection account is refused with `destination_not_for_payout`.

## 1.36.0 — 2026-11-29 — Rent payments retired (invoices only)

Schedule billing (`rental.rent_payments`) is retired: rent is billed by invoices and payments are recorded against them. **Contains breaking changes** (first-party/not externally exposed — hard cut).

### Added

- **`POST /payments/invoice-settlement`** — documents `invoice_id`, `lease_id` (an advance with no invoice), `generate_receipt` (default true), and the cheque fields `cheque_bank`, `cheque_number`, `cheque_scan_id`.
- **`PATCH /payments/invoice-settlement/{paymentId}`** — documents the actions: `{action: "clear", reference?, notes?}` and `{action: "reverse", reason?}`.

### Changed

- **`GET /leases/{id}/payments`** and **`GET /leases/{id}/payment-summary`** — always built from the lease's invoices; a read failure is an error, never an empty list.
- **`GET /leases/{id}/payments`** — also lists the lease's advances (payments recorded without an invoice) as `source: "advance"` rows, so a prepayment on a lease with no invoice yet is visible and a staged cheque advance can be cleared from its row. The `source` enum is now `invoice | advance`.
- **`POST /imports/jobs`** with `entity_type=renter_payments` — imported by the invoice-native processor (same CSV as `renter_payments_invoice`); `GET /imports/templates/renter_payments` returns that template.
- **`POST /leases`** response — `first_payment_status` and `payment_schedule_status` are no longer returned (lease creation writes no payment rows).

### Removed / Breaking

- **`/rent-payments`** and every route under it (list, search, overdue, pending, due-in-range, financial-summary, process-overdue, `{id}`, `{id}/events`, `{id}/process`, `{id}/late-fee`, `{id}/refund`). Record payments with `POST /payments/invoice-settlement`.
- **`PATCH /imports/jobs/{id}`** (post-ledger / skip-ledger), **`GET /imports/jobs/{id}/ledger-status`** and **`POST /imports/post-pending-payments`** — they only acted on `rent_payments` rows.

## 1.35.0 — 2026-11-10 — Units portfolio drill-down + tasks agency queue + collection-rate correction

Home/Overview dashboard work. **Contains breaking changes to the unit routes** (first-party/not externally exposed — hard cut).

### Added

- **`GET /units?status=`** — tenant-wide, paginated list of managed units in a given status, each enriched with its property (`property_name`, `property_code` — the `UnitWithProperty` read-model). Backs the Overview portfolio drill-down (e.g. clicking "Reserved" on the occupancy donut). A valid `?status=` is **required** (else `400 INVALID_UNIT_STATUS`); `page`/`limit` paginate (default 20, max 200).
- **`?status=` on `GET /properties/{id}/units`** — optional per-property status filter (supersedes the removed `/units/available`).
- **`?unassigned=true` on `GET /tasks`** — the My Work "Agency queue": tasks with `assignee_user_id IS NULL`. Ignored when `assignee_user_id` is also set.
- **`GET /reporting/my-work/items`** — the My Work **unified work queue**: open tasks + non-terminal maintenance cases as one normalized list (so maintenance work that isn't a task still shows on the board), with per-scope counts (`mine` / `agency` / `unassigned`) computed over the full union so the scope tabs and the board reconcile. `?scope=mine|all|unassigned` (default `mine`), `?limit=` (default 100, max 200). Fixes the board showing 0 "agency queue" items while maintenance requests existed.

### Changed

- **`GET /reporting/agency-overview`** — `financial_cycle.rent_collection_rate` is now "of rent **due** in the current calendar month, how much is collected" (keyed on invoice `due_date`, billed invoices only), **not** "% of invoices created this month that are paid". The old definition read ~100% whenever few invoices were generated in-month even with large arrears; the new one reflects real collection performance and is consistent with the overdue-accounts figure on the same card.

### Removed / Breaking

- **`GET /units/available`** and **`GET /properties/{id}/units/available`** — removed. Use `GET /units?status=available` (tenant-wide) or `GET /properties/{id}/units?status=available` (per property).
- **`GET /properties/{id}/units/statistics`** — renamed to **`GET /properties/{id}/units/stats`** for consistency.
- **`/units/{unitId}`** and **`/units/{unitId}/status`** — path parameter renamed to **`{id}`** (`/units/{id}`, `/units/{id}/status`) to match the rest of the API's casing. Same behaviour.

## 1.34.0 — 2026-10-30 — Platform (L0) admin write path + Go-baseline versioning

Config-schema-consolidation CFG.6. No breaking changes.

### Added

- **`PATCH /admin/config/platform`** — platform-admin L0 override write (SystemAdminOnly). `{key, value}` sets an override; omit `value` (or send `null`) to clear a key back to the Go floor. Scalar knobs validated against the config registry; struct-prefix knobs (e.g. `billing.payment_schedule`) against a domain-registered validator. Versioned (`set`/`rollback`). The table is an override layer — empty resolves to the resolver's Go floor (nothing is auto-seeded).
- **`GET /admin/config/platform/baselines`** — Go-baseline version history: the recorded versions of the registry defaults-of-record (the L0 floor lives in code; a new version is recorded at startup when the fingerprint changes), each with its snapshot for diff / rollback.

### Changed

- **`GET /admin/config/platform`** now overlays live L0 overrides on the registry defaults (overridden knobs tagged `origin:override`) and carries a Go-baseline version header (`baseline_version`, `baseline_fingerprint`, `baseline_matches_recorded`).

## 1.33.0 — 2026-10-29 — Config L0→L3 ladder: composites, simulators, per-layer reads, entity (L3) read/write

Config-schema-consolidation work (see docs/proposals/architecture/config-schema-consolidation.md + l3-entity-config-generic-override-map.md). No breaking changes to existing fields.

### Added

- **`GET /config/first-invoice`** and **`GET /config/renewal`** — read-only first-invoice / renewal simulators. Return the composed RULES (fee kind/amount/applies_when + applied/reason/computed) with per-field + per-fee layer provenance. `rent` optional (rules-only ⇄ computed); `lease_id` for lease mode (L0→L3). `financial:read`. (The first-invoice simulator replaces the never-GA `GET /financial/first-invoice-preview`.)
- **`GET /admin/config/platform`**, **`GET /admin/config/countries`**, **`GET /admin/config/countries/{code}`** — per-layer config reads (L0 platform defaults; L1 country-pack list + one pack config-shaped). SystemAdminOnly.
- **`PATCH /config?entity_type=&entity_id=`** — entity-layer (L3) config write: scope-gated, versioned, per-entity override store. Today `entity_type=lease`.
- **`GET /config/effective?entity_type=&entity_id=`** — resolves through L3 for a specific entity (entity wins, tagged `entity`); foreign/absent entity → 404.

### Changed

- **`GET /config/effective`** response now includes a `composites` array (`billing.fee_catalog` with per-fee rules + `level` provenance + `in_first_payment`/`in_renewal`), and `level` can be `entity` on an entity-scoped read.
- **`PATCH /config`** now enforces the override-scope model: a knob not overridable at the target layer is rejected `403 CONFIG_LAYER_NOT_ALLOWED`. Notably **`limits.users.max_count` is no longer writable at L2** (it is plan-derived / L0-only); raise it by changing the tenant's plan (see below). A `null` value clears an override.
- **`PUT /tenants/current/subscription`** is now **agency-admin only** (`403` otherwise). It changes the tenant's `plan_code`, which drives the EntitlementService quotas — the supported path to raise `users`/property/etc. caps (starter 10 → professional 50 → enterprise unlimited).

## 1.32.0 — 2026-10-24 — API corrections + full spec↔implementation reconciliation

Three server-side corrections plus a documentation-completeness pass that brings the hand-authored spec into line with the routes gin actually registers. No behaviour change beyond the three fixes below.

### Fixed (API contract)

- **`POST /payments/invoice-settlement`** now returns snake_case JSON (`data.payment_id`, `data.pending_clearance`, nested `correlation`) instead of the PascalCase it previously serialized — matches the API-wide envelope convention. Any client that read `data.PaymentID` must switch to `data.payment_id`.
- **`DELETE /properties/{id}`** now accepts a bodyless request. It previously required a JSON body and rejected an empty body with `400 "Invalid request payload: EOF"`. `reason` remains optional.
- **`DELETE /owners/{id}`** no longer counts soft-deleted properties when enforcing the "no active properties" rule, so an owner whose only property was deleted can now be removed. (The rejection is also mapped to `409`, not `500`.)

### Documentation (spec ↔ implementation reconciliation)

Measured the spec against gin's startup route dump (1,110 live ops) and reconciled every path file to it: documented path-items **719→817**, live-but-undocumented **286→103**, phantom (documented-but-not-served) **85→0**. The 103 residual is intentional — 97 deprecated `/rental/*` aliases + 6 infra endpoints (`/swagger`, `/docs`, `/metrics`, `/test`, `/api-docs`, `/api-ui`).

- **Documented ~194 previously-undocumented operations**: entirely-absent modules — messaging, scheduling, tasks, tenant-health, events-catalog, roles/role-assignments, auth passkey/OTP/password-reset — plus renter/lease/owner/tenant-config/financial/documents/realtime/reporting/maintenance/properties/imports gaps; filled tax to its full surface; added renter-portal account-statement. New path files `renter-statements.yaml` and `public-payment.yaml`.
- **Removed or repointed all 85 phantom entries**: prefix-moves (`/templates/*`→`/documents/templates/*`, `/sse/*`+`/ws`→`/realtime/*`, `/brand-settings/*`→`/documents/*`), dead `/activities`/`/communications`/`/users.*preferences` surfaces (never-wired route files), `/auth/magic-link`→`/auth/magic-link/request`, and the Phase-5 tenant/outbox action verbs.

### Removed (Phase 5 — route registrations dropped; already 410 since a prior release)

- `POST /tenants/{id}/{suspend,activate,reset}`, `POST /outbox/dead-letter/{id}/{requeue,discard}`, the `/listings/sales*` + root `/viewings*` + `/listings/{id}/viewings` clusters, and `PUT /leases/{id}`. These now `404`; use their PATCH/canonical successors.

### Removed (past-sunset deprecated endpoints — verified zero live callers)

Endpoints whose deprecation sunset had long passed and which no frontend or internal caller still used (the FE had moved to the PATCH dispatchers; the old service methods were dead leftovers). Registrations and spec entries both removed:

- **Action-verb POSTs (Sunset 2026-10-01):** `POST /invoices/{id}/{send,mark-paid,cancel}`, `POST /expenses/{id}/{submit,approve,reject,mark-paid,void}`, `POST /recurring-schedules/{id}/{pause,resume,cancel}`, `POST /expenses/schedules/{id}/{pause,resume,cancel}`, `POST /imports/jobs/{id}/post-ledger` + `PATCH /imports/jobs/{id}/skip-ledger`. Use the corresponding `PATCH /<resource>/{id}` with an `action` body.
- **`/analytics/agency/reports*` alias (Sunset 2026-10-01):** use `/reporting/jobs`.
- **`/rental/*` deprecated namespace aliases (Sunset 2026-04-27):** `/rental/{leases,rent-payments,reminders,renters,prospects}` and `/rental/renters/me`. Use the canonical flat paths (`/leases`, `/rent-payments`, `/reminders`, `/renters`, `/prospects`, `/renters/me`). Ops/smoke/migration scripts were migrated to the canonical paths in the same change.

### Tooling

- Fixed a bundler collision where `arrears.yaml` and `moves.yaml` each defined a local `Money` schema; both now reference the canonical `components/schemas/common.yaml#/Money`.

## 1.31.0 — 2026-10-24 — OpenAPI 3.2.1 upgrade + PATCH-on-action sweep + move-in/out, statements, arrears (changelog catch-up)

Consolidated entry: the spec `version` field advanced 1.24.0→1.31.0 across several merged changes that did not each carry a changelog entry. Recorded here for continuity.

### OpenAPI 3.2.1 upgrade (PR #1206)

- Spec upgraded from 3.0.3 to **OpenAPI 3.2.1**: `nullable: true` replaced with the 3.1+ type syntax (`type: [X, "null"]` for scalars, `oneOf: [<ref>, {type: "null"}]` for refs) across ~225 scalars + 13 refs.
- CI lint moved from **Spectral to Redocly** — Spectral CLI v6's `oas` ruleset only understands OpenAPI 3.0 (it rejects the 3.2 version string and mis-validates templated `{id}` path refs). `redocly.yaml` carries the correctness rules at `error` and the MAAGI snake_case-param advisory at `warn`; `.spectral.yaml` retired. The API-Guard workflow now runs `redocly lint`.

### New documentation (PR #1205/#1206; routes already live)

- **Move-in / move-out** — 19 operations (`/move-events/*`: condition reports, meter readings, keys, two-party sign, settlement/finalize, charge-schedule, plus the renter-portal `/renters/me/move-events/*`).
- **Renter statements & arrears/collections** — `GET /statements`, `/statements/{party_type}/{id}`; `/arrears`, `/arrears/promises*`.

### PATCH-on-action sweep (api-simplification; spec versions 1.25.0–1.31.0)

State-transition `POST /resource/{id}/verb` endpoints migrated to `PATCH /resource/{id}` with an `action` field in the body; the legacy verb POSTs are marked `deprecated: true` with RFC-8594 `Sunset` headers. Covered: financial invoices & expenses (1.25.0/1.26.0), recurring + expense schedules (1.28.0), engagement & tax accounts (1.29.0), maintenance requests/work-orders/contractors (1.30.0), and owners/sales/rental/financial (ledger-adjustments, owner-advances, renter-accounts, payment-destinations, payments) in the 1.31.0 spec sync. Stale sales/viewing property-module aliases were retired to `410` (1.27.0). See `docs/proposals/api-simplification/00-api-simplification-status.md` for the per-module detail.

## 1.24.0 — 2026-10-12 — Unified configuration surface + lease numbering consolidation

Documents the registry-driven configuration API (config-endpoints consolidation) and the absorption of lease numbering into the generic numbering framework. New `paths/config.yaml` + `components/schemas/config.yaml`.

The `/config` surface spans **5 groups** (`financial`, `operations`, `branding_communication`, `identity_access`, `legal_regulatory`) — e.g. `currency`, `timezone`, `primary_language`, `supported_languages`, `allow_self_registration`, `default_user_role`, `max_users` (platform-admin), `regulatory_profile` (platform-admin), the renter-payment policy flags, plus the financial cadence/first-invoice knobs. The knob set is discoverable at runtime via `GET /config/schema`; composites (fee catalog, numbering, payment gateways, workflows, roles, feature flags) remain typed sub-resources.

### New endpoints

- `GET /config/schema` — the typed knob registry (drives schema-generated Settings forms).
- `GET /config/effective` — every knob resolved for the calling tenant: value + winning `level` (platform/country/tenant) + `origin` (inherited/custom), plus `tenant_id`/`country`/`count`.
- `PATCH /config` — generic validated + versioned write; accepts a single `{key,value,reason}` or a batch `{reason, items[]}` (one transaction, one version, atomic).
- `GET /config/history`, `POST /config/rollback` — tenant settings version history + rollback.
- `GET /admin/config/schema`, `GET /admin/config/effective?tenant_id=` — platform-admin (cross-tenant) variants.
- `GET·PUT /numbering/{documentType}` — documented; `documentType` now includes `lease` (Phase 0).

### Deprecations

- `/tenants/current/lease-numbering*` → use `/numbering/lease` (RFC-8594 headers; still live on the unified store).
- The pure-scalar per-knob PATCHes `/tenants/current/accounting-settings` and `/tenants/current/generation-schedules` → use `PATCH /config`.

## 1.23.0 — 2026-08-04 — Financial module spec audit (52 endpoints added, payloads completed)

Full reconciliation of `paths/financial.yaml` against the code. Every financial route registered by the 8 `Setup*Routes` functions is now documented, and every `POST`/`PUT`/`PATCH` carries a real request body derived from its handler DTO (no more bare `type: object` placeholders). Response and behavior are unchanged — this is a documentation-completeness release.

### Payloads completed on existing endpoints

- `POST /payments` — full `InitiatePaymentRequest` (was an empty `type: object`).
- `POST /payments/{id}/refund` — `{ amount (minor units), reason }`.
- `POST /invoices` + `POST /invoices/preview` — `CreateInvoiceRequest` with `items[]`.
- `PUT /invoices/{id}/status`, `POST /invoices/{id}/send`, `POST /invoices/{id}/mark-paid`.
- `POST /revenue`; `POST /recurring-schedules` + `PUT /recurring-schedules/{id}`.

### New endpoints (documented; already live in code)

- **Payments**: `POST /payments/vendor`, `POST /payments/renter-refund`, `POST /payments/invoice-settlement`.
- **Reporting** (6 GET); **Vendors** (list/get/account/expenses/payables-aging, `POST` create, `PATCH` update).
- **Owner Advances**: agency list/stats/aging/exposure; per-owner list/get/ledger/recoupments + `POST` create/approve/reject/write-off; owner self-service list/get/recoupments + `POST` request.
- **Recurring**: `POST /recurring-schedules/trigger-generation`, `POST /recurring-schedules/generate-and-schedule`.
- **Accounts**: filtered renter/owner ledgers (replacing the removed generic `/accounts/{id}/ledger/filtered`).
- **Disbursements** (kpis/list/get, `POST` create, `PATCH` dual-mode); **Payment Destinations** (list/get, `POST`/`PATCH`/`DELETE`, `POST` verify).
- **Dashboards** (3 KPI GETs); **Banks** (list/search, `POST /admin/banks`); `POST /outbox/replay`; `GET /financial/health`.

### Schema changes

- Added `MoneyInput` (major-unit `number`) for disbursement/advance request DTOs, distinct from `Money` (minor-unit `integer`) used by payment/invoice/revenue bodies.

### Removed

- Stale `/invoice/health/{status,subscriber,events}` paths (retired invoice module) and the generic `/accounts/{id}/ledger/filtered` (superseded by the renter/owner-scoped variants).

## 1.22.0 — 2026-08-02 — Invoice HTML preview (rendering decoupled from the invoice)

Invoice PDF rendering is now decoupled from the invoice lifecycle: creating an invoice no longer renders inline. Rendering has two modes — **pdf** (persisted document, generated asynchronously and event-driven) and **html** (ephemeral preview, on-demand, no side effects). Both render from the same country-aware template data, so a preview matches the eventual issued document. See `docs/implementation/agency/financial/invoice/`.

### New endpoints

#### `GET /api/v1/invoices/{id}/preview`

Renders an HTML preview of a persisted invoice. **Read-only** — no PDF is generated, no document is persisted, and no event is emitted. Dates render in the tenant's country civil format (e.g. `DD/MM/YYYY` for Côte d'Ivoire). Returns `text/html`. Access: `financial:read`.

#### `POST /api/v1/invoices/preview`

Renders an HTML preview from a **draft** invoice request without persisting anything — the proforma primitive. Uses the same construction as `POST /invoices`, so the preview matches what would be issued. Returns `text/html`. Access: `financial:read`. Request body matches `POST /invoices`.

### Behavior changes (non-breaking)

- Invoice PDF generation moved from a fire-and-forget goroutine in `CreateInvoice` to the event-driven `invoice.created` handler (idempotent, with retry/DLQ). Applies to both interactive and recurring invoices. No API surface change; PDFs are still produced.
- `invoice.created` / `invoice.sent` events and their stream bindings are unchanged.

## 1.21.0 — 2026-07-03 — Agency customizations framework endpoints

Covers the framework's read + write surface for the operator-facing customizations UI (see `docs/proposals/customizations/` for the full framework contract).

### New endpoints

#### `GET /api/v1/customizations/financial/effective`

Returns the merged Financial-group view for the calling tenant in one call: effective fee catalog + payment profile + first-payment composition. Each carries per-entry/per-field origin as a two-state discriminator (`inherited` vs `custom`) so the UI renders Override/Reset affordances without exposing the L0/L1/L2 vocabulary. `inherited` collapses the framework's L0 platform default + L1 country pack; `custom` means L2 tenant override present.

Response shape:

```json
{
  "success": true,
  "message": "Financial customizations resolved",
  "data": {
    "fee_catalog": [
      {"code": "agency_fee", "translations": {"fr": "…"}, "default_amount": "…",
       "currency": "XOF", "default_kind": "fixed", "origin": "custom"}
    ],
    "payment_profile": {
      "effective": {"basis": "advance", "frequency": "monthly", "due_day": 1,
                    "due_day_overflow": "clamp", "grace_days": 3},
      "field_origins": {"basis": "custom", "frequency": "inherited", ...}
    },
    "first_payment": {
      "effective": {"deposit_months": 2, "prepaid_rent_months": 2,
                    "fee_codes": ["agency_fee", ...]},
      "field_origins": {"deposit_months": "custom", "prepaid_rent_months": "inherited", ...}
    }
  }
}
```

Error codes (500): `CUSTOMIZATIONS_TENANT_READ_FAILED`, `CUSTOMIZATIONS_PACK_READ_FAILED`, `CUSTOMIZATIONS_RESOLVE_FAILED`.

#### `GET /api/v1/customizations/ui-schemas`

Returns every UI schema the tenant's country pack declares (Phase M1 of country-adaptive forms). Response is a map keyed by schema name; the closed vocabulary is `property_address`, `property_tax_identifier`, `business_registration`, `person_identifier`, `phone`, `currency_display`, `postal_address`.

L1-only in v1.21.0 — L2 tenant per-field overrides are deferred to a future release (agencies can override individual field defaults, tighten validation, and change hint text, but never add/remove/rename fields — that's a platform-admin concern via the country pack).

Error codes (500): `CUSTOMIZATIONS_UI_SCHEMA_RESOLVE_FAILED`.

#### `GET /api/v1/customizations/ui-schemas/{name}`

Returns the schema with the given name. When the pack doesn't declare it, returns `{name, fields: [], empty: true}` — NOT a 404, because the resolution contract says missing = fall back to consumer defaults, not an error.

Per-field shape:

```json
{
  "key": "commune",
  "input": "text",
  "required": true,
  "label_key": "address.commune_ci",
  "hint_key": "address.commune_ci.hint",
  "validation": {"pattern": "^[A-Za-zÀ-ÿ '-]{2,40}$", "max_length": 40},
  "value": null,
  "options": []
}
```

- `input`: closed enum — `text | number | select | date | phone | readonly_country | digital_address | email | checkbox`
- `validation`: closed-vocabulary predicates — `pattern | min | max | min_length | max_length | enum`
- Adding to either enum = platform release, not a country-pack change

Error codes (400): `CUSTOMIZATIONS_MISSING_SCHEMA_NAME`. (500): `CUSTOMIZATIONS_UI_SCHEMA_RESOLVE_FAILED`.

### Contract additions on existing endpoints

#### `PATCH /api/v1/tenants/current/lease-defaults`

Two additions to the sparse-merge PATCH:

1. **`payment_profile.grace_days`** was already in v1.20.0 — no change here.
2. **`statement_day_of_month`** (int 1..28) — sparse-merge like the other fields. Validation error code: `TENANT_LEASE_DEFAULTS_INVALID_STATEMENT_DAY`.
3. **`clear` array** — closed-vocabulary list of L2 field paths to remove. Applied AFTER the sparse merge so a single request can override some fields and reset others in one round-trip.

Supported clear paths (closed enum; unknown paths return `400 TENANT_LEASE_DEFAULTS_UNKNOWN_CLEAR_PATH`):

- `payment_profile.basis`
- `payment_profile.frequency`
- `payment_profile.due_day`
- `payment_profile.due_day_overflow`
- `payment_profile.grace_days`
- `payment_profile.first_payment.deposit_months`
- `payment_profile.first_payment.prepaid_rent_months`
- `payment_profile.first_payment.fee_codes`

Clearing a field drops the tenant-level (L2) override; the resolver then falls back to L1 country pack / L0 platform default. Pointer fields (`grace_days`, `prepaid_rent_months`) become nil; scalar fields become the zero value, which the merge layer treats as "no override".

Example — override `basis` and reset `grace_days` in one call:

```json
{
  "payment_profile": {"basis": "advance"},
  "clear": ["payment_profile.grace_days"]
}
```

#### `PUT /api/v1/tenants/current/lease-defaults/fee-catalog`

Fee catalog entries now accept **two mutually-exclusive input styles**:

1. **Full shape** — supply `code` + `translations`. Used for round-tripping existing entries and for advanced/system callers that need control over the identifier.
2. **Label-only shape** — supply only `label`. Used by the operator-facing Customizations UI when the agency creates a new custom fee. Backend generates `code = slugify(label) + "_" + 4-char-random-suffix` and materializes `translations` as `{tenant_primary_locale: label}`.

Discriminator: `label` non-empty + `code` empty → label-only. Otherwise treated as full-shape.

Codes are STABLE — subsequent edits round-trip via full-shape so the code never changes just because the label was edited.

Motivation: fee codes are engineering identifiers, not operator UX. Agencies think in terms of "Entretien piscine", not "pool_maintenance". The label-only shape lets the UI collapse the fee-creation form to a single "Name" input.

Error codes unchanged: `TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG`.

### Tags

New OpenAPI tag: `Customizations`. Applied to the three new `/customizations/...` endpoints.

### Not covered by this changelog entry (framework substrate)

The customizations framework's proposal docs, resolver types (Go), migrations (country pack seeds + column additions), and Vue components landed across PRs #569-#576 — this changelog captures only the HTTP contract surface. See `docs/proposals/customizations/01-framework-proposal.md` for the framework's design and `02-country-adaptive-forms.md` for the UI-schema contract that backs the `/ui-schemas` endpoints.

---

## 1.20.0 — 2026-06-05 — Lease grace-period + period-based payment matching

### Schema (6 additive Goose migrations on the rental schema, all idempotent)

- `rental.rent_payments.period_index INT` (nullable; tightened to `NOT NULL` in a follow-up after backfill verification) + partial index `idx_rent_payments_lease_period ON (lease_id, period_index) WHERE payment_kind='recurring'`. Migration `20260605162701`.
- `rental.period_index(d, anchor, freq, basis) → INT` PL/pgSQL function (IMMUTABLE) — single source of truth for lease-anchored period derivation; mirrors `DerivePeriodIndex` Go function byte-for-byte. Day-precision month arithmetic; clamps to 1 (matcher decides pre-anchor rejection). Migration `20260605162702`.
- Backfill UPDATE filling `period_index` from `due_date + lease.start_date + cadence`. Idempotent (`WHERE period_index IS NULL`). Migration `20260605162703`.
- `rental.rent_payments.applications JSONB NOT NULL DEFAULT '[]'` + GIN index using `jsonb_path_ops` for the `@>` containment query that `FindApplicationByReceiptID` uses. Migration `20260605162704`.
- `BEFORE INSERT OR UPDATE OF applications` trigger `trg_rent_payments_paid_amount` calling `rental.recompute_paid_amount_from_applications()` — denormalises both `amount_paid` (JSONB, authoritative) and `paid_amount` (NUMERIC, legacy mirror) from `SUM(applications[].amount.amount)`. Migration `20260605162705`.
- `rental.leases.credit_balance JSONB` (nullable; NULL = no credit held). Migration `20260605162706`.

### API contract additions

#### PATCH `/api/v1/rental/payments/{id}` — `process` action

- New optional body field `overpayment_policy`: enum `"apply-to-next" | "hold-as-credit"`. When omitted, the legacy "mark this row overpaid" behaviour is preserved for backwards compatibility.
- Validation: invalid values are rejected at the HTTP edge with error code `INVALID_OVERPAYMENT_POLICY` and HTTP 400.
- The full split orchestration (when `amount > remaining` and policy is `apply-to-next`: write two applications across two periods; when `hold-as-credit`: write one application + park excess on `lease.credit_balance`) is wired through in Phase 4 once the matcher is connected to the production import path. Phase 3 ships the contract.

#### GET `/api/v1/rental/leases/{lease_id}/payments`

Each row in `payments[]` now carries three new fields, populated when the request supplies `Accept-Language`:

- `period`: `{ "index": int, "label": string }` — 1-based lease-relative period index plus a locale-aware label rendered by `PeriodLabelService` (monthly: `"Jan 2025"` / `"janv. 2025"`; quarterly: `"Jan–Mar 2025"` / `"janv.–mars 2025"`; quarterly cross-year: `"Nov 2026–Jan 2027"`; annual: `"2025"` when Jan-1-anchored else month-range). Populated only for `payment_kind='recurring'` rows with a non-null `period_index`.
- `late_after`: ISO-8601 date — computed as `due_date + grace_days` from the lease's effective `payment_profile`. Populated only when `grace_days > 0`; nil for the legacy "due day == late day" semantics.
- `applications`: array of receipt journal entries (one entry per receipt applied to this period). Empty for never-paid rows.

Locale support: the handler reads the `Accept-Language` header and plumbs the leading 2-character tag (`en-US` → `en`, `fr-CI` → `fr`) into the enrichment. Unknown locales fall back to `en`.

#### PATCH `/api/v1/tenants/current/lease-defaults`

- New optional body field `payment_profile.grace_days`: int 0..31. Sparse-merge semantics. Validation error code: `TENANT_LEASE_DEFAULTS_INVALID_GRACE_DAYS`.
- `tenant.PaymentProfileSnapshot` mirror field added to keep the lease-creation-time snapshot consistent.

#### Per-lease cadence override

- `lease.settings.payment_profile.grace_days` (sparse override) is now consumed by the resolver. No DTO change needed — the field rides the existing `LeaseSettings` JSONB.

#### CSV import — 4 new optional columns on the `renter_payment` schema

All four optional; existing CSVs keep working unchanged.

- `payment_kind` — enum `"first_payment" | "recurring"`. Explicit classification overrides the matcher's heuristics.
- `line_items` — JSON array carrying the decomposed first-payment composition.
- `coverage_periods` — int, default 1. When > 1, the matcher spreads the application across N consecutive periods.
- `bundle_id` — text. Audit-trail grouping for one physical receipt covering multiple leases.

### Domain & service additions

- New domain types: `Application`, `ApplicationLocation`, `OverpaymentPolicy` enum, `LeaseCredit` + `Lease.HoldCredit` / `DrainCredit` methods + `ErrCreditCurrencyMismatch` / `ErrCreditExceedsBalance` sentinels.
- New pure functions: `DerivePeriodIndex`, `monthsBetween`, `PeriodRange` — all mirror the PL/pgSQL function semantics byte-for-byte.
- New services: `RecurringPaymentMatcher`, `ScheduleBootstrapper` interface + noop default, `DeriveReceiptID`, `PeriodLabelService`.
- 3 new `RentPaymentRepository` methods: `FindRecurringByIndex`, `FindOldestUnpaidRecurring`, `FindApplicationByReceiptID`.
- `PaymentProfile.GraceDays *int` + `EffectiveGraceDays()` + validation (0..31).
- `LeaseSettingsResolver.mergeProfile` now merges `grace_days` field-by-field across the platform/tenant/lease tiers.

### Tests

48 new test cases across `period_index_test.go` (24-case boundary table), `payment_profile_grace_test.go`, `applications_test.go`, `lease_credit_test.go` (8 scenarios), `receipt_id_test.go` (8 tests), `recurring_payment_matcher_test.go` (10 outcome tests), `period_label_service_test.go` (22 locale × cadence cases), `payment_enrichment_test.go` (locale fallback + backward-compat guard), `payment_patch_handler_test.go` (overpayment_policy enum gates).

### Notes

- `make swagger` annotations are pending on the Phase 4 ProcessPayment / lease-detail handlers, alongside the full matcher integration in `dispatchProcess`. Phase 3 ships the contract (DTOs + validation + label rendering); Phase 4 wires the matcher through the production process flow.
- RLS: all 6 migrations are additive on existing tables — no new tables, no policy changes. Documented in `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` Rev 33.

## 1.19.0 — 2026-06-01 — Design A: collapse first-payment artefact into rent_payments

### Removed (BREAKING for any pre-deploy consumers of the v1.18.x endpoints)

- `GET  /api/v1/rental/leases/{lease_id}/first-payment` — removed. The onboarding payment is now a regular `rental.rent_payments` row with `payment_kind="first_payment"` and a populated `line_items` array; fetch it via the existing `GET /api/v1/rental/leases/{lease_id}/payments` flow and filter for the row tagged `first_payment`.
- `PATCH /api/v1/rental/leases/{lease_id}/first-payment` — removed. To collect the first payment, record a payment against the first_payment row via the existing `PATCH /api/v1/rental/payments/{id}` flow (the existing `action: "process"` or the sync record-payment path; `clearance_status` lifecycle applies). To waive, the operator marks the row as written-off (existing payment workflow).
- `rental.lease_first_payments` table — DROPPED via Goose migration `20260601064416_consolidate_first_payment_into_rent_payments.sql` (CASCADE). Any rows captured under v1.18.x are lost; the cadence branch never reached production with the old schema.

### Added

- `rental.rent_payments.payment_kind VARCHAR(32) NOT NULL DEFAULT 'recurring'` with `CHECK (payment_kind IN ('recurring','first_payment'))`.
- `rental.rent_payments.line_items JSONB` — populated only for first-payment rows. Carries the composition breakdown (security deposit + one row per prepaid month + one row per fee) as `[{code, label, quantity, unit_price, amount, kind}]`. Recurring rows leave this NULL.
- Partial index `idx_rent_payments_pending_first ON (tenant_id, status) WHERE payment_kind='first_payment' AND status NOT IN ('paid','overpaid')` for the "leases with uncollected first payments" inbox query.

### Changed

- **Lease creation** still emits a first-payment artefact, but now as a single tagged row in `rental.rent_payments` instead of in a separate table. The `POST /api/v1/rental/leases` response continues to surface `first_payment_status` (`ok` | `failed: <reason>`) so callers can detect silent failures.
- **Activation gate**: still 409 `LEASE_FIRST_PAYMENT_NOT_COLLECTED` when the gate is closed. Implementation now checks the `payment_kind='first_payment'` row's `status` via the existing `RentPaymentRepository` rather than a standalone provider. Legacy leases without a first-payment row still pass the gate (the "no row = open" fallback) so existing leases stay activatable.
- **Owner-statement aggregator** continues to emit synthetic recovered-rent rows for prepaid months, but sources them from the first-payment row's `line_items` (lines with `kind='prepaid_rent'`) instead of from the dropped `lease_first_payments.snapshot`. Per-cadence period attribution (1.10.2) and the chip-style status indicator in the FE Payments tab are unchanged.

### Notes

- v1.18.x is superseded by v1.19.0. The cadence branch is the only place v1.18.x ever shipped — `main` was never touched.
- FE: the standalone `LeaseFirstPaymentPanel.vue` + `RecordFirstPaymentModal.vue` + dedicated "First Payment" tab + activation-gate banner are removed. The first-payment row appears in the Payments tab with a `Première facture` chip and an expandable line-items breakdown (Vue card work to render the chip is a small follow-up — backend ships immediately).
- The two `scripts/ops/smoke-lease-*.sh` scripts still target the v1.18.x endpoints and need rework to use the existing payment-recording endpoints — tracked as a deferred follow-up.

## 1.18.1 — 2026-05-31 — Lease payment cadence: consolidate security deposit source-of-truth

### Changed

- **First-payment total computation now uses `lease.security_deposit` directly** instead of deriving from `deposit_months × monthly_rent`. The existing `security_deposit` lease field is now the canonical persisted value for the deposit money. `deposit_months` survives as a **tenant-policy hint** (in `lease_defaults.payment_profile.first_payment.deposit_months`) — at lease creation, if the operator did not supply `security_deposit`, the service auto-fills it from `deposit_months × monthly_rent` using the resolved tenant policy. This eliminates the dual source-of-truth that v1.18.0 introduced.
- **First-payment snapshot** gains a `security_deposit` field (`{amount, currency}`) carrying the canonical resolved deposit money. `deposit_months` is retained in the snapshot as a provenance hint (documents the tenant policy that drove the resolution at creation time).
- **CSV import** — the `first_payment_deposit_months` column is REMOVED from the lease import templates. Operators use the existing `security_deposit` column. When `security_deposit` is blank, the service auto-resolves it from the tenant policy at lease creation. The cadence helper now exports 6 columns (was 7): `payment_basis`, `payment_frequency`, `payment_due_day`, `payment_due_day_overflow`, `first_payment_prepaid_months`, `first_payment_fee_codes`.

### Notes

- v1.18.0 was released on the same day; this v1.18.1 entry consolidates the deposit source-of-truth as a follow-up before the feature ships. The `deposit_months` field on `PATCH /api/v1/tenants/current/lease-defaults` continues to accept and persist the policy hint — no breaking API change for tenant-defaults callers. The `TENANT_LEASE_DEFAULTS_INVALID_DEPOSIT_MONTHS` validation code is unchanged.

## 1.18.0 — 2026-05-31 — Lease payment cadence + first-payment artefact

### Added

- `PATCH /api/v1/tenants/current/lease-defaults` — Tenant-level cadence defaults. Body is a sparse partial: any field omitted from `payment_profile` keeps its current value. Fields: `basis` (`advance`|`arrears`), `frequency` (`monthly`|`bimonthly`|`quarterly`|`quadrimonthly`|`semi_annually`|`annually`), `due_day` (1..31), `due_day_overflow` (`clamp`|`next_month`), `first_payment.deposit_months` (0..12), `first_payment.prepaid_rent_months` (0..12), `first_payment.fee_codes` (list of codes that must exist in the tenant fee catalog). Error codes: `TENANT_LEASE_DEFAULTS_INVALID_BASIS`, `INVALID_FREQUENCY`, `INVALID_DUE_DAY`, `INVALID_OVERFLOW`, `INVALID_DEPOSIT_MONTHS`, `INVALID_PREPAID_MONTHS`, `UNKNOWN_FEE_CODE` (all 400). Frontend localises the codes.
- `PUT /api/v1/tenants/current/lease-defaults/fee-catalog` — Atomically replaces the tenant's fee_catalog list. Each entry: `code` (`^[a-z][a-z0-9_]{2,40}$`), `translations` (at least one of `en` or `fr` non-empty), `default_amount` (decimal string), `currency` (3-char uppercase ISO 4217), `default_kind` (`fixed`|`percent_of_monthly_rent`). Empty array clears the catalog and falls through to the platform default at lease-creation time. Error: 400 `TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG` (includes the offending index in the message).
- `GET /api/v1/rental/leases/{lease_id}/first-payment` — Returns the onboarding first-payment artefact for a lease: frozen `snapshot` JSONB (`deposit_months`, `prepaid_rent_months_resolved`, `monthly_rent`, `currency`, `fees[]`), `total_amount`, lifecycle `status` (`pending_collection`|`collected`|`waived`), audit fields, `version`. Returns 404 `LEASE_FIRST_PAYMENT_NOT_FOUND` for legacy leases (created before Wave 1D).
- `PATCH /api/v1/rental/leases/{lease_id}/first-payment` — PATCH-with-action dispatcher for the first-payment lifecycle. `action` is `collect` (requires `payment_method`; optional `payment_reference`, `notes`, `collected_at`) or `waive` (optional `notes`). Both transitions only valid from `pending_collection`. Replays return 409 `LEASE_FIRST_PAYMENT_INVALID_TRANSITION`. Concurrent updates return 409 `LEASE_FIRST_PAYMENT_VERSION_CONFLICT` (reload + retry). Unknown action returns 400 `LEASE_FIRST_PAYMENT_INVALID_ACTION`.
- `POST /api/v1/rental/leases` response gains `first_payment_status` field (`ok` | `failed: <reason>`). Surfaces silent first-payment-row creation failures (the gate's bypass-on-missing-row behaviour means this was previously invisible). Falsy values should be alerted on.
- `Lease` JSONB column `settings` — Sparse per-lease override of `payment_profile`. Shape: `{payment_profile?: {basis?, frequency?, due_day?, due_day_overflow?, first_payment?: {deposit_months?, prepaid_rent_months?, fee_codes?}}}`. Resolved at read time via the three-tier resolver (platform default → tenant `lease_defaults` → per-lease override).

### Changed

- **Lease activation is now gated on first-payment status** (Wave 1D, exposed end-to-end in 1E). `POST /api/v1/rental/leases/{id}/activate` returns 409 `LEASE_FIRST_PAYMENT_NOT_COLLECTED` until the first-payment row is `collected` or `waived` via the PATCH-with-action endpoint above. Legacy leases without a first-payment row default to `collected` so they remain activatable.
- **Owner statements include synthetic recovered-rent rows for prepaid months**. Months covered by the lease's `first_payment.prepaid_rent_months` window now show the corresponding rent in the owner statement (labelled `Prépayé <Mois>` in French) — previously they showed 0 collected rent because the prepaid amount lives in the first-payment artefact, not in `rental.rent_payments`. Both `amount_recovered` and `rent_due` include the synthetic rows; commission applies. Skipped silently if the `LeaseScheduleAttributesProvider` is not wired (legacy bootstrap path).
- **Owner-statement attribution is now cadence-aware** for non-monthly leases. A payment that covers multiple consumed months (e.g. quarterly+arrears with `due_date=2026-09-30` covers Jul-Aug-Sep) is now attributed to the FIRST covered month (Jul) rather than the due_date's month (Sep). Monthly-cadence leases are byte-identical to the previous behaviour. v1 lumps the full payment to the first covered month; proportional split across covered months is a future enhancement.
- **PaymentFrequency** enum extended with `bimonthly`, `quadrimonthly`, `semi_annually`. Existing `monthly`, `quarterly`, `annually` unchanged.

### Migrations

- `20260531170901_add_settings_to_leases.sql` — Adds nullable `settings JSONB` column to `rental.leases` (sparse per-lease overrides).
- `20260531170902_create_lease_first_payments.sql` — Creates `rental.lease_first_payments` (1:1 with `rental.leases`, `ON DELETE CASCADE`). Columns: `id`, `tenant_id`, `lease_id` (UNIQUE FK), `snapshot JSONB`, `total_amount JSONB`, `status` + CHECK constraints, `collected_at`, `collected_by`, `payment_method`, `payment_reference`, `notes`, audit + `version`. Partial index `idx_lease_first_payments_tenant_status WHERE status='pending_collection'`. RLS: `app.current_tenant()` + `FORCE` + `tenant_isolation` policy (per project convention; see `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` Rev 31).

### Notes

- OpenAPI generation via `make swagger` is currently blocked by a pre-existing parse error in `internal/modules/financial/presentation/handlers/recurring_schedule_handler.go` (`cannot find type definition: ErrorResponse`). The handler-level swag annotations for all 4 new endpoints above are in place and correct; the bundled `docs/swagger/` will reflect them once the unrelated financial-handler annotation is fixed. The hand-maintained `docs/api/openapi.yaml` and `docs/api/paths/` per-path files are NOT yet updated for these endpoints — tracked as a follow-up.

## 1.17.0 — 2026-05-26 — Lease payment async clearance workflow

### Added

- `PATCH /api/v1/rental/payments/{id}` — Single dispatcher for state transitions on a rent payment. The `action` field selects the operation: `clear`, `reverse`, `process`, `apply_late_fee`, `refund`. Replaces the legacy `POST .../process|refund|late-fee` URLs (sunset 2026-07-31). Mixing `action` with non-action edit fields returns 400 `BODY_MIXES_TRANSITION_AND_EDIT`; missing `action` returns 400 `NOT_IMPLEMENTED` (field-edit PATCHes not yet supported). Permissions: `lease:payment:clear` + `lease:payment:reverse` granted to `finance_manager` / `agency_owner` / `agency_admin` (Platform Admin **explicitly excluded**); `process` / `apply_late_fee` / `refund` continue to use `financial:write`. Transition error codes: `PAYMENT_NOT_PENDING_CLEARANCE` (409), `PAYMENT_ALREADY_REVERSED` (409), `PAYMENT_ALREADY_PAID` (409), `STATEMENT_ALREADY_SUPERSEDED` (409), `INVALID_STATEMENT_TRANSITION` (422), `CLEARANCE_FAILED` / `REVERSE_FAILED` / `REFUND_FAILED` / `PROCESS_FAILED` / `APPLY_LATE_FEE_FAILED` (500). Body accepts nested Money (`amount_paid: {amount, currency}`) OR flat `amount` + `currency` for `process`; same for `late_fee_amount` / `refund_amount` (use `_money` suffix for the nested form on those).
- `GET /api/v1/rental/payments/{id}/events` — Per-transition audit log composed from `rental.rent_payment_events`. One entry per real state change: `payment_recorded` (sync method), `pending_recorded` (async cheque/transfer/deposit), `cleared`, `reversed`, `refunded`, `late_fee_applied`. Each row carries amount, currency, payment_method, transaction_id, cheque metadata, clearance_reference / reversal_reason / notes, actor_id, occurred_at. Drives the operator-facing timeline drawer. Empty for legacy payments pre-dating Wave 2.
- `GET /api/v1/rental/payments?clearance_status=pending|cleared|reversed` — New filter param on the existing list endpoint. Backwards-compatible (empty value = no filter).
- `RentPayment` response shape gains 11 new fields: `clearance_status`, `cleared_at`, `cleared_by`, `clearance_reference`, `reversed_at`, `reversed_by`, `reversal_reason`, `unapplied_amount`, `pending_amount`, `pending_payment_method`, `pending_transaction_id`.

### Changed

- **Async payment methods now stay `pending_clearance` until operator confirms** (feature-flagged via `async_payment_clearance_enabled`, default off). When the flag is on, cheque / bank_transfer / bank_deposit payments are staged: `pending_amount` holds the cheque amount, `status` and `amount_paid` are NOT touched, the invoice balance stays outstanding, no ledger entries fire. The operator then PATCHes with `action=clear` to settle (moves `pending_amount` → `amount_paid`, recomputes status, publishes the same `PaymentReceivedEvent` the sync path uses). Multiple pending cheques on the same row accumulate. Cash / mobile_money / card stay synchronous (immediate cleared).
- **Mixed sync + pending payments**: when a sync payment is recorded on a row that already has uncleared cheque money, `clearance_status` stays `pending` (the row carries both — sync amount applied to `amount_paid`, cheque amount in `pending_amount`).
- **GET `/api/v1/rental/payments/{id}` and `/api/v1/rental/leases/{id}/payments`**: response DTO gains the new clearance + pending fields listed above. Backwards-compatible — old fields untouched.

### Deprecated

- `POST /api/v1/rental/payments/{id}/process` — Replaced by `PATCH /rental/payments/{id}` with `{"action":"process", ...}`. Responses include RFC 8594 `Deprecation: @1748736000`, `Sunset: Fri, 31 Jul 2026 00:00:00 GMT`, and `Link: ...; rel="successor-version"` headers. Calls increment `rental_legacy_action_verb_calls_total{action="process"}`.
- `POST /api/v1/rental/payments/{id}/refund` — Same as above with `{"action":"refund", ...}`.
- `POST /api/v1/rental/payments/{id}/late-fee` — Same as above with `{"action":"apply_late_fee", ...}`.

### Removed

_None._

---

## 1.16.0 — 2026-05-24 — Payment Center revamp Phase 1 (unified disbursements)

### Added

- `POST /api/v1/disbursements` — Create a draft disbursement for any payee type (`owner`, `vendor`, `renter`, `tax_authority`, `other`) and any method (`bank_transfer`, `check`, `cash`, `mobile_money_*`, `bank_deposit`, `card`, `other`). Body carries `payee_type`, `payee_id`, `amount`, `method`, optional `destination_id`, optional `reference_period_start`/`_end`, optional `linked_artefact_type`+`_id`, and `notes`. Returns the created disbursement with `status='draft'`. Error codes: `INVALID_PAYEE_TYPE`, `INVALID_METHOD`, `PAYEE_NOT_FOUND`, `DESTINATION_NOT_FOUND`, `DESTINATION_PAYEE_MISMATCH`, `CURRENCY_MISMATCH`, `AMOUNT_INVALID`.
- `GET /api/v1/disbursements` — List with filters: `payee_type`, `payee_id`, `status`, `method`, `wave_id`, `date_from`, `date_to`, `amount_min`, `amount_max`, `q` (notes search). Paginated per project envelope.
- `GET /api/v1/disbursements/{id}` — Read a single disbursement. 404 `DISBURSEMENT_NOT_FOUND`.
- `PATCH /api/v1/disbursements/{id}` — Single endpoint for both lifecycle transitions and field-level edits. Body shape decides which: with `action` → state-machine transition (`request_signature`, `mark_deposited` + `deposit_document_id`, `confirm` + `confirmation_document_id`, `validate`, `cancel` + `reason`, `fail` + `reason`); without `action` → partial field update (only allowed when `status='draft'`). Error codes per transition: `INVALID_TRANSITION`, `EDIT_NOT_ALLOWED_AFTER_DRAFT`, plus the action-specific payload validation codes.
- `GET /api/v1/disbursements/kpis` — Action-oriented counters for the Payment Center surface: `pending_signature_count`+`_total`, `pending_deposit_count`+`_total`, `pending_confirmation_count`+`_total`, `pending_validation_count`+`_total`, `due_within_7d_count`+`_total`. Replaces the analytical KPIs that previously duplicated `/financial/dashboard-kpi`.
- `POST /api/v1/payment-destinations` — Create a payment destination for a payee. Body: `payee_type`, `payee_id`, `destination_kind` (`bank_account`, `mobile_money`, `cash_pickup`, `check_to_payee`, `wire_swift`, `other`), `display_label`, `is_primary`, kind-specific `details` JSONB. Returns the created destination.
- `GET /api/v1/payment-destinations` — List with filters: `payee_type`, `payee_id`, `destination_kind`, `is_verified`, `active`.
- `PATCH /api/v1/payment-destinations/{id}` — Update an existing destination. Verified-state transitions tracked via `verification_method` + `verified_at`.
- `DELETE /api/v1/payment-destinations/{id}` — Soft-delete (sets `active=false`). Historical disbursements linked to this destination keep the frozen `destination_snapshot` and remain readable.

### Changed

- **Owner banking-details capture** — `OwnerCreateView` now exposes a banking section that lets the operator capture 0..N bank accounts at owner setup time. Each account is persisted via the existing `POST /api/v1/owners/{id}/bank-accounts` after the owner is created; partial failures surface inline (the owner row is good; failed accounts can be added later from the owner detail view). No backend change — only the UI gap was closed.

### Deprecated

- `POST /api/v1/accounts/owners/{id}/ledger/payouts` — Kept as a thin alias for one release. Internally creates a disbursement and atomically transitions it `draft` → `pending_signature` → `deposited` so existing callers see the same ledger side-effect. New code MUST use `POST /api/v1/disbursements` followed by `PATCH /api/v1/disbursements/{id}` transitions. Removal target: v1.18.0.

### Removed (deprecated >3 versions)

- _Nothing._ Prior versions did not use formal `deprecated: true` markers in the OpenAPI spec, so there were zero items eligible for removal under the "deprecated > 3 versions" rule. Formal deprecation markers are introduced in this release (see "Deprecated" above) and the sweep policy applies going forward.

### Schema additions

- `Disbursement`, `CreateDisbursementRequest`, `PatchDisbursementRequest` (`oneOf` transition vs draft-edit shapes), `DisbursementListResponse`, `DisbursementKPIResponse`.
- `PaymentDestination`, `CreatePaymentDestinationRequest`, `UpdatePaymentDestinationRequest`, `PaymentDestinationListResponse`.
- `DestinationDetailsBankAccount`, `DestinationDetailsMobileMoney`, `DestinationDetailsCashPickup`, `DestinationDetailsCheckToPayee`, `DestinationDetailsWireSwift` — kind-specific JSONB shapes for the polymorphic `details` field, validated server-side on write.
- New enum values added to `MovementCategory` for ledger transactions emitted at `deposited` transition: `owner_period_payout` (was already present), `vendor_payment` (was already present), `renter_refund` (new), `tax_payment` (new).

### Database changes

- `financial.payment_destination` (new table, RLS enforced, polymorphic by `payee_type` + `destination_kind`).
- `financial.disbursement` (new table, RLS enforced, status state-machine).
- `financial.bank_accounts` — superseded by `financial.payment_destination` for owners. Backfill migration copies existing rows into the new table; the old table stays for one release as a read fallback. New writes go to `payment_destination`.

### Compatibility

- Old `POST /accounts/owners/{id}/ledger/payouts` callers keep working unchanged (deprecated alias). New UI ships against the new endpoints in parallel.
- `financial.bank_accounts` reads stay valid during the transition. The new owner detail "Payment Destinations" panel reads from `financial.payment_destination` (which includes the backfilled bank accounts).

---

## 1.15.0 — 2026-05-22 — Three-Account-Tabs Navigation & Cross-Links

### Added

- `GET /api/v1/payments/center-kpi` — Payment Center 4-KPI aggregate (total rent collected, commissions, expenses, net revenue). Supports `date_from`/`date_to`, `year`+`month`, or `all_time=true`; defaults to last completed calendar month. Embeds `all_time_fallback` when the primary period has no data.
- `GET /api/v1/financial/dashboard-kpi` — Apercu Financier 4-KPI aggregate. Same period-resolution rules as `/payments/center-kpi`; frontend defaults to `all_time=true` on mount.
- `GET /api/v1/accounts/agency/period-summary` — Agency tab 3-card summary: `commission_earned`, `operating_outflow`, `net_position`. Defaults to month-to-date; `invalid_date_range` on reversed dates.
- `GET /api/v1/transactions/{id}/legs` — All ledger entries for a `transaction_id` ordered by `leg_index ASC`. 404 `transaction_not_found` when unknown or wrong-tenant.
- `GET /api/v1/payment-batches/{id}` — Batch status detail with per-owner row states (P6). Used by `BatchPayoutStatus.vue` for 3-second polling.
- `POST /api/v1/payment-batches/{id}/retry-failed` — Re-queues only `failed` rows; idempotent; `no_failed_rows_to_retry` / `batch_not_found` error codes.
- `POST /api/v1/payment-batches/{id}/complete` — Marks batch completed, records payment metadata, and fans out to `OwnerStatementService.BulkGenerate` per succeeded owner row; idempotent via `(batch_id, owner_id, period)` check; `auto_deliver_statements` flag triggers statement delivery.

### Changed

- `GET /api/v1/accounts/renters/{id}/ledger` — Unified filter contract (proposal §5.6): new params `counterparty_account_id`, `counterparty_owner_id` (P4), `property_code`, `renter_code`, `status` (renter allow-list), `category` (movement-category allow-list, replaces legacy `entry_type` for this semantic), `entry_type` (true `LedgerEntry.EntryType` allow-list), `source_type`, `source_id`, `q`, `amount_min`, `amount_max`. Error codes: `invalid_status`, `invalid_category`, `invalid_entry_type`, `invalid_source_type`, `invalid_amount_range`, `invalid_code_format`, `invalid_counterparty_owner_id`. `page_size` max 100.
- `GET /api/v1/accounts/owners/{id}/ledger` — Same unified filter contract; `status` uses owner allow-list; no `renter_code` / `counterparty_owner_id`.
- `GET /api/v1/accounts/agency/ledger` — Full filter set added; `status` param returns 400 `status_not_applicable`; `renter_code` silently ignored; `page_size` max 100.
- `GET /api/v1/accounts/renters` — Filter parity (P10b): added `property_code`, `renter_code`, `q`, `date_from`, `date_to`, `amount_min`, `amount_max`. `category`/`entry_type`/`source_type` silently ignored on account-list endpoints.
- `GET /api/v1/accounts/owners` — Filter parity (P10b): same as renters minus `renter_code`.
- `POST /api/v1/owners/{id}/statements` — New `include_empty: bool` body field (default `true`). When `false`, active-lease properties with zero rent recovered in the period are excluded from the statement. Request body now typed as `GenerateStatementRequest`.

### Schema additions

- `PaymentCenterKPIResponse`, `FinancialDashboardKPIResponse`, `KPIMoney` — KPI response shapes for P0a/P0b.
- `AgencyPeriodSummaryResponse` — Three-card summary for P2.
- `TransactionLegResponse`, `TransactionLegsResponse` — Transaction legs modal for P5.
- `BatchRowState`, `BatchStatus`, `BatchRowMoney`, `BatchRowDetail`, `PaymentBatchDetailResponse`, `RetryFailedRowsResponse` — Batch payout schemas for P6.
- `MarkBatchCompletedRequest`, `MarkBatchCompletedResponse` — Batch completion for P7.
- `GenerateStatementRequest`, `OwnerStatement` — Statement generation schema for P9. `OwnerStatement` includes `payment_batch_id?: UUID` field.

### Notes

- W4-1 (icon-only row action buttons) and W4-2 (owner display-name fix for company-type owners) are pure UI changes with no API surface impact.
- P5 (transaction legs modal backend endpoint) and P10 (shared LedgerFilterBar + full agency filter backend) are not yet shipped; their spec entries are added in this version as the planned contract.
- All error codes follow lowercase_snake convention; frontend maps each code to its i18n key.

---

## [Unreleased] - 2026-05-08 - Agency Roll-Up Reports

### Added

- `POST /api/v1/analytics/agency/reports` — submit async agency-wide financial roll-up reports. `report_type` discriminator covers `renter_balances`, `owner_disbursements`, `expenses_by_bearer`. `granularity` toggles between rollup and detail modes. `format` selects JSON or CSV.
- `GET /api/v1/analytics/agency/reports` — paginated list of jobs.
- `GET /api/v1/analytics/agency/reports/{job_id}` — status snapshot (used on SSE reconnect).
- `GET /api/v1/analytics/agency/reports/{job_id}/result` — once-only result download. Returns 410 Gone on second fetch.
- `GET /api/v1/analytics/agency/reports/catalogue` — static catalogue with `display_name_key` / `description_key` i18n keys for the frontend to resolve.
- `GET /api/v1/realtime/sse/reports` — SSE push channel for `report_completed` / `report_failed` events. Eliminates polling.

### Notes

- Async submission with **3-second inline-completion fast path** — small jobs return synchronously with `result_data` populated.
- **7-day TTL** on result blobs in file storage; metadata row retained for audit. Daily cleanup cron at 03:00 UTC.
- **Concurrency cap:** 5 in-flight jobs per tenant; 6th submission returns `429 Too Many Requests` with `Retry-After: 30`.
- **Off-session notification** (in-app + email) for long-running CSV exports (>3s + `format=csv`) so users who close the tab still get notified.
- **Once-only download** enforced via `UPDATE … WHERE first_downloaded_at IS NULL RETURNING …` (concurrency-safe).

### Deprecated

- `GET /api/v1/expenses/statistics` — superseded by `POST /api/v1/analytics/agency/reports` with `report_type="expenses_by_bearer"`. Endpoint still functional; signals deprecation via `Deprecation: true`, `Sunset: 2026-12-31`, and `Link: </api/v1/analytics/agency/reports>; rel="successor-version"` headers (RFC 8594). Removal slated ~6 months out.

---

## [1.1.0] - 2025-08-19 - <� **MAJOR UPDATE: Standardized Response Envelopes**

### **=� Added**
- **Standardized Response Envelopes**: All API endpoints now return consistent response format
  - Success responses: `{success: boolean, message: string, data: T}`
  - Error responses: `{error: string, message: string, details?: any, code?: string}`
- **Comprehensive OpenAPI 3.0 Specifications**: Updated with complete schema definitions
- **Entity Schemas**: Added schemas for User, Property, Address, Money, AuthResponse, PaginatedResponse
- **Response Examples**: Realistic examples for all major endpoints
- **Swagger UI Integration**: Updated documentation interface

### **=' Changed**  
- **All Endpoints**: Migrated from direct JSON responses to envelope format
- **Authentication Flow**: Login, refresh, and logout endpoints use standardized envelopes
- **Property Management**: List, create, update endpoints return envelope responses
- **Error Handling**: Unified error response structure across all modules
- **Pagination**: Standardized pagination format with `{data, total, page, page_size}`

### **=� Documentation**
- **Updated**: `/docs/api/openapi-spec.yaml` - Main comprehensive API specification
- **Updated**: `/docs/openapi.yaml` - Secondary specification with examples
- **Added**: `/docs/api/API_DOCUMENTATION_UPDATE_SUMMARY.md` - Complete update documentation
- **Verified**: All documented responses match actual API behavior

### ** Verified Endpoints**
- `POST /api/v1/auth/login` -  Envelope format with JWT tokens
- `GET /api/v1/properties` -  Envelope format with pagination
- `GET /health` -  Legacy format (by design)
- Swagger UI at `http://localhost:8080/swagger/index.html` -  Working

### **= Breaking Changes**
**� IMPORTANT**: This is a breaking change for API clients

**Before (v1.0.0)**:
```json
// Direct response
{
  "user": {...},
  "access_token": "...",
  "expires_in": 3600
}
```

**After (v1.1.0)**:
```json
// Envelope response  
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {...},
    "access_token": "...", 
    "expires_in": 3600
  }
}
```

### **=� Migration Guide**
For existing API clients:
1. **Update Response Processing**: Expect `{success, message, data}` envelope
2. **Error Handling**: Process `{error, message, details}` error format
3. **TypeScript**: Update interfaces to use envelope types
4. **Testing**: Update test assertions for new response structure

### **<� Impact**
- **35 Handlers Updated**: 100% API consistency achieved
- **8 Modules Covered**: auth, property, tenant, user, financial, rental, tax, maintenance, reporting, files, realtime
- **Developer Experience**: Predictable response handling across all endpoints
- **Frontend Ready**: Standardized format enables generic response processing

---

## [1.0.0] - 2025-08-17 - Initial Release

### **=� Added**
- **Multi-tenant Architecture**: Complete agency-based system
- **Authentication & Authorization**: JWT + RBAC + PBAC
- **Property Management**: Full CRUD with complex property data
- **Financial Module**: Invoices, payments, transactions, revenue tracking
- **User Management**: Comprehensive user profiles and preferences
- **Real-time Features**: WebSocket and SSE support
- **Tax Module**: Tax accounts, declarations, payments, compliance
- **Maintenance Module**: Work orders, contractor management, preventive maintenance
- **Reporting**: Analytics, dashboards, and comprehensive reporting
- **File Management**: Secure file upload, storage, and serving

### **<� Architecture**
- **Backend**: Go with Gin framework
- **Database**: PostgreSQL with multi-tenant schema design
- **Events**: NATS JetStream for async messaging  
- **Storage**: Pluggable file storage (local, S3-compatible)
- **Documentation**: Swagger/OpenAPI 3.0 specifications

---

**API Base URL**: `http://localhost:8080/api/v1` (Development)  
**Documentation**: `http://localhost:8080/swagger/index.html`  
**Health Check**: `http://localhost:8080/health`