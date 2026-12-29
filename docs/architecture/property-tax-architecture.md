# Property Tax — Architecture

## Revision History

| Version | Date | Change |
|---|---|---|
| 1.15 | 2026-12-28 | The tax overview, tax files and register rebuilt on the design system from the approved mockups; coverage over the eligible properties, missing files (§13.15) |
| 1.14 | 2026-12-28 | P1.3: property declarations on the tax files: campaigns per category, the workflow to the acknowledgement, the form snapshot and the fee charged on filing (§13.14); RLS inventory caught up |
| 1.13 | 2026-12-28 | The tax overview and the owner tax status read the tax files (§13.13); the Declarations screen stays until P1.3; the tenant-delete gap closed |
| 1.12 | 2026-12-28 | P0.4e: the opening position import replaces the old tax_records import (§13.12); account numbers stored as printed |
| 1.11 | 2026-12-27 | P0.4e: the old instalment → expense path retired (sweep and its function, expense-drafting handler, reverse handler), production to be re-imported (§18) |
| 1.10 | 2026-12-26 | P0.4e steps 1 to 3: property tax paid through owner expenses, audit, the agency confirms what each paid (a tax file of the statement's year or the year before, or an earlier year), nothing linked automatically (§13.11, §18) |
| 1.9 | 2026-12-26 | P0.2e: instalment terms as printed on the notice (§13.10) |
| 1.8 | 2026-12-26 | P0.4c: the agency advances an owner's shortfall at payment time (§13.9) |
| 1.7 | 2026-12-26 | P0.4g: live arrears, the catch-up schedule, arrears payment plans, spread plans fund arrears (§13.8); report schedule sends the day after a period, report screens open on the latest year with tax files |
| 1.6 | 2026-12-26 | P0.5e: the expanded tax service — prices, services signed, work recorded and charged, the agency report and time on tasks (§13.7) |
| 1.5 | 2026-12-26 | P0.5c: the owner's tax report (live, printed with the tax statement template's version 2, emailed, on its schedule) and the document pack (§13.6) |
| 1.4 | 2026-12-26 | P0.5b2: the owner's tax authorization, the visit sheet, requests to the owner with portal answers and one reminder (§13.5) |
| 1.3 | 2026-12-26 | P0.5b: a taxpayer's documents (§13.4), tax office requests and the two new task kinds, tax certificates from the country pack |
| 1.2 | 2026-12-26 | P0.5d: the expanded account statement (§10): Part 2 payments recorded as dated payments with their receipt numbers, Parts 3 and 4 kept, rows that do not add up flagged, downloaded statements read from their PDF (`read_file`); withholding proofs listed in Part 3 flagged, the WH-d rule unchanged (P0.5d2) |
| 1.1 | 2026-12-25 | P0.5a: the tax status register (§13.1), tax tasks opened and closed by tax in the tasks module (§13.2), the reasons a payment is late and the note for the owner (§13.3), resolving a statement difference (§10); events, jobs, API, data model, decisions and gaps updated; sections 13 to 19 renumbered 14 to 20 |
| 1.0 | 2026-12-22 | First version, written from what has shipped up to API 1.83.0: principles, module boundaries, data model, country pack, the tax year, funding plans and the tax reserve, every way a tax file gets paid, renter withholding, the DGI account statement, receipts and the DGI lookup, the owner side, events and jobs, security, the decision log, the legacy path and known gaps |

---

## 1. Purpose and scope

This document describes how MAAGI manages an owner's **property tax** on the agency's behalf: what the tax authority assessed, what is owed, what money is set aside to pay it, how it is paid, and what proves the payment. It describes the code as it is, and records each design decision with its reason so that nobody has to read the design proposal's revision history to learn how tax works.

Côte d'Ivoire is the first country. Its tax authority is the DGI, its taxpayer number the NCC, and its currency XOF. These names appear here as examples; in the code they are country pack data (§5).

In scope:

- the `tax` schema tables of the redesign and the services that own them;
- the country pack's tax subtree (rules catalog, rule sets, taxpayer categories, authority, nature codes, withholding rule, receipt lookup);
- funding plans and the owner tax reserve in the ledger;
- payments through the Payment Center and outside it, the DGI account statement, receipts;
- renter withholding at source and the credits it gives the owner;
- the owner statement's Property tax section, the owner portal and the owner messages.

Out of scope: the declaration workflow (P1.3, design only), the impact engine (P1.2), reading DGI documents automatically (P1.0), and the old record model, which is listed only where it still runs (§18).

Related documents:

| Document | Role |
|---|---|
| `docs/proposals/owner/tax/property-tax-management-redesign.md` | The design proposal: every increment's design, the product owner's answers and the implementation status blocks. Kept as history |
| `docs/architecture/payment-center-architecture.md` | Disbursements, funding sources, the owner funds read model |
| `docs/architecture/commission-rules-architecture.md` | Commission on rent, including the base used when a renter withholds |
| `docs/architecture/engagement-module-design.md` | Engagements; a tax engagement is an engagement of type `tax` |
| `docs/architecture/owner-module-design.md` | Owners, owner statements and the owner portal |
| `docs/architecture/customizations-resolver.md` | Agency settings (knobs) such as `tax.receipts.dgi_lookup` |
| `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | The row-level security inventory, which lists the tax tables |
| `docs/api/openapi.yaml` | The API, under `/api/v1/tax/*` and `/api/v1/owners/me/tax/*` |

---

## 2. Principles

These rules hold across the whole area. Most later sections apply one of them.

| # | Principle | Reason |
|---|---|---|
| P1 | **The authority's notice is final; everything MAAGI computes is an estimate.** Estimates carry `projection: true`, the catalog entries they rest on (`basis`) and a note that the notice is authoritative. Only a recorded notice creates instalments | Rates and rules come from preliminary research, not verified law. An estimate that looks official would mislead owners and agencies |
| P2 | **The country pack is the only source of country behaviour.** Taxes, rates, calendars, taxpayer categories, the authority, nature codes, the withholding rule and the receipt lookup are pack data or a pack capability. The code knows only generic shapes | A second country must be added without code changes |
| P3 | **An unverified rule never drives automation.** `RuleSet.CanDriveAutomation()` is false unless the rule set is `verified` with who and when | A wrong rate must not move owners' money |
| P4 | **Nothing is charged to an owner before the agency pays.** An instalment stays on the tax file until a payment is allocated to it | The old path drafted an owner expense on the due date, even when nothing was collected or paid |
| P5 | **Every payment has a source and a proof.** Paid and remaining amounts are derived from payment records, never typed. A payment without a receipt shows "receipt missing" | The agency's spreadsheet of typed figures is what the redesign replaces |
| P6 | **Never overwrite; record the difference.** A DGI account statement or receipt that disagrees with MAAGI produces a difference for the agency, not a silent correction | Recorded payments are evidence. A later document may be wrong too |
| P7 | **Saving is never blocked by a missing estimate input.** Data is saved as entered; the estimate answers with an error code. Soft requirements (the statement file, the receipt file) are flagged, not enforced, except where a step would be meaningless without them (verifying a receipt needs its file) | Hard blocks stall agents who have paper and no scan, and invite junk uploads |
| P8 | **Replays change nothing.** Ids of allocations, ledger transactions, set-asides and migrated payments are derived from their source, and amounts such as an instalment's paid amount are recomputed under a lock, never incremented | Events are redelivered; the old reverse path paid an instalment twice on redelivery |
| P9 | **Modules meet through ports.** The financial and owner modules own ports that the tax module answers through adapters in `cmd/api/bootstrap/modules`. Neither imports the other | Keeps the modular monolith's boundaries; the adapters run in the caller's tenant transaction |
| P10 | **Tenant isolation in the database.** Every tax table has `tenant_id`, `FORCE ROW LEVEL SECURITY` and a policy on `app.current_tenant()`. No tax flow reads across tenants, so no SECURITY DEFINER function was added for them | The repository-wide convention |

---

## 3. Module map

```mermaid
flowchart LR
  subgraph TAX["tax module"]
    TS["Tax files, notices, instalments"]
    FP["Funding plans, set-asides"]
    AL["Payment allocations, owner payments"]
    ST["DGI account statements"]
    RC["Receipts and DGI lookup"]
    WH["Withholding proofs and credits"]
  end
  subgraph FIN["financial module"]
    LP["Invoice ledger poster"]
    DS["Disbursements - Payment Center"]
    LG["Ledger - owner tax_reserve bucket"]
  end
  subgraph OWN["owner module"]
    OS["Owner statement aggregator"]
    OP["Owner portal"]
  end
  CP["Country pack - config.country_profiles"]
  CP --> TAX
  LP -- "TaxSetAsideCalculator" --> FP
  DS -- "TaxPaymentAllocator" --> AL
  DS -- "TaxAuthorityPostResolver" --> CP
  AL -- "OwnerReserveReader" --> LG
  OS -- "PropertyTaxReader" --> LG
  OS -- "PropertyTaxReader" --> AL
  OP --> TS
```

| Port | Owned by | Answered by (bootstrap adapter) | Used for |
|---|---|---|---|
| `TaxSetAsideCalculator` | financial | `tax_set_aside_wiring.go` over `TaxSetAsideService` | The monthly set-aside when a renter payment is allocated (§7.3) |
| `TaxPaymentAllocator` | financial | `tax_payment_allocation_wiring.go` over `TaxPaymentAllocationService` | Locking, checking, posting and releasing a tax payment's allocations (§8.2) |
| `TaxAuthorityPostResolver` | financial | `tax_authority_post_wiring.go` | Checking a payment's accounting post against the pack, deriving the payee id |
| `OwnerReserveReader` | tax | bootstrap, over the ledger | The free reserve on the Pay tax list |
| `PropertyTaxReader` | owner (statement aggregator) | `property_tax_statement_wiring.go` | The owner statement's Property tax section (§12.1) |
| Owner tax identity | owner | `owner_tax_identity_wiring.go` | Keeping an owner's tax number on the tax profile (encrypted) |
| Owner tax notices | tax | `owner_tax_notice_wiring.go` | The owner messages when the agency pays and when a receipt is verified (§12.3) |
| Receipt reader | tax | `tax_receipt_lookup_wiring.go` | Queuing the DGI lookup job and its switches (§11.3) |

`cmd/api/bootstrap/modules/tax.go` assembles the module; `tax_files_wiring.go`, `tax_fee_policy_wiring.go` and `tax_declaration_settings_wiring.go` wire the tax files, the declaration fee policy and the declaration settings.

---

## 4. Data model

All tables are in the `tax` schema unless named otherwise. Money is stored in minor units with a currency.

| Entity | Table | Content | Since |
|---|---|---|---|
| Taxpayer profile | `property_tax_accounts` | One per owner and country: taxpayer number (encrypted), taxpayer category and subcategory, regime, tax centre, default accounting post, origin, optional declaration fee override | P0.1 (reshaped in place, same ids) |
| Property fiscal profile | `property_fiscal_profiles` | Effective-dated facts of a property: references, areas, use, `asset_holding`. A change closes the current row and opens a new one with `change_reason`, `created_by` | P0.1 |
| Taxable asset | `taxable_assets`, `taxable_asset_properties` | What the authority taxes (a parcel, a building, a co-ownership lot), linked to one or more MAAGI properties or units | P0.1 |
| Rules catalog and rule sets | `config.country_profiles` (`tax` subtree) | Catalog entries, resolved yearly rule sets, context, authority (§5) | P0.1, P0.2b |
| Fiscal year | `fiscal_years` | One per tenant, country and year, with the rule set it uses | P0.2 |
| Tax file | `annual_dossiers` | One per taxable asset, 1 January taxpayer and fiscal year; current owner, registered taxpayer and funding party; mutation status; origin (`engagement`, `dgi_statement`, ...) | P0.2 |
| Notice | `tax_notices`, `tax_notice_lines` | The authority's assessment: article number, accounting post, total (`amount`), `lines_status`; lines as printed (nature code and label, base, rate in basis points, amount, component from the pack) | P0.2, P0.2b, P0.2d |
| Instalment | `tax_installments` | What is owed and when: tax file, source notice, due date, amount, paid amount (recomputed), status, `kind` (`instalment`, `penalty`) | P0.2, P0.4f |
| Funding plan | `funding_plans`, `funding_plan_versions` | The owner-approved plan for setting money aside, per owner and tax engagement, in immutable versions | P0.3 |
| Plan records | `funding_plan_set_asides` | One row per set-aside (per rent allocation), release or reserve payment (`kind`), with the shortfall | P0.3, P0.4a |
| Payment Center allocation | `tax_payment_allocations` | One row per disbursement and instalment: owner, tax file, plan, accounting post, `from_reserve_amount`, `advance_amount`, status `planned`/`sent`/`released`, reserve ledger transaction, `receipt_id`, `receipt_status` | P0.4b |
| Payment outside the Payment Center | `tax_payments` | Rows of source `owner_direct`, `dgi_statement`, `migration` (and legacy rows with no source), linked to an instalment and tax file, `payment_group_id`, status (including `in_progress`), `receipt_id`, `receipt_status` | Legacy, reshaped in P0.4a and P0.4f |
| Credit | `tax_credits` | Tax already paid or forgiven: source `renter_withholding` or `dgi_relief`, per property, owner and fiscal year, against pack components | WH-d, P0.4f |
| Withholding proofs | `withholding_proofs`, `withholding_proof_documents`, `withholding_proof_requests` | One proof request per lease, owner and due date; its documents; the official request sent | WH-c, WH-d |
| DGI account statement | `dgi_account_statements`, `dgi_account_statement_rows` | The statement as printed (account number encrypted, date, total row, file) and per row what recording did | P0.4f |
| Receipt | `tax_receipts`, `tax_receipt_lines` | The authority's receipt (number unique per tenant and post, status, DGI link, kept photo, lookup state) and one line per payment it proves | P0.4d |
| Owner tax messages | `owner_tax_notices` | The right to send one message per owner per disbursement or receipt, inserted before sending | P0.4d |
| Tax tasks | `task.tasks` (`source = 'tax'`, `source_key`, `source_params`, `time_spent_minutes`) | Tasks tax opens and closes; one open task per source and key | P0.5a |
| Statement payments and withholdings | `dgi_account_statement_payments`, `dgi_account_statement_withholdings`; `dgi_account_statements.read_from_file`, `taxpayer_name_printed` | Part 2 with what recording did per line; Parts 3 and 4 as printed | P0.5d |
| Statement resolution | `dgi_account_statement_rows.resolution_outcome`, `resolution_note`, `resolved_by`, `resolved_at` | How a row's differences were resolved | P0.5a |
| Tax documents | `tax_document_items`, `tax_document_requests` | What the agency did about each document it does not hold; requests to the tax office or the owner | P0.5b |
| Tax certificates | `tax_certificates` | Certificates the authority issued (kind from the pack, year attested, validity, file) | P0.5b |
| Expense links | `tax_expense_links` | What a property tax expense paid: a tax file (its payments are `tax_payments` of source `expense`) or an earlier year covered by the account statement | P0.4e |
| Arrears payment plans | `tax_arrears_plans`, `tax_arrears_plan_dates` | Plans agreed with the tax office for a taxpayer's arrears: reference, dates and amounts, agreement | P0.4g |
| Expanded tax service | `tax_service_prices`, `tax_owner_services`, `tax_service_items` | The agency's prices, what each owner signed for, the work done and its charge | P0.5e |
| Owner's tax reports | `owner_tax_reports` | Each report printed for an owner: period or on demand, document, when and where it was sent | P0.5c |
| Owner's tax authorization | `tax_authorizations` | What the agency may obtain from the tax authority on the owner's behalf, and how the owner granted it | P0.5b2 |
| Note for the owner | `annual_dossiers.owner_note`, `owner_note_updated_by`, `owner_note_updated_at` | The agency's note on a tax file | P0.5a |
| Lease withholding | `rental.leases.withholding_from`, `withholding_to` | The dates a renter withholds | WH-a |
| Renter tax number | `rental.renters.tax_number` | An organisation renter's tax number (public, not encrypted) | Onboarding O3 |

```mermaid
erDiagram
  PROPERTY_TAX_ACCOUNTS ||--o{ ANNUAL_DOSSIERS : "taxpayer"
  TAXABLE_ASSETS ||--o{ ANNUAL_DOSSIERS : "asset"
  FISCAL_YEARS ||--o{ ANNUAL_DOSSIERS : "year"
  ANNUAL_DOSSIERS ||--o{ TAX_NOTICES : "assessed by"
  TAX_NOTICES ||--o{ TAX_NOTICE_LINES : "printed lines"
  ANNUAL_DOSSIERS ||--o{ TAX_INSTALLMENTS : "owes"
  TAX_INSTALLMENTS ||--o{ TAX_PAYMENT_ALLOCATIONS : "paid by agency"
  TAX_INSTALLMENTS ||--o{ TAX_PAYMENTS : "paid outside"
  TAX_RECEIPTS ||--o{ TAX_RECEIPT_LINES : "proves"
  TAX_RECEIPT_LINES }o--|| TAX_PAYMENT_ALLOCATIONS : "one receipt per payment"
  TAX_RECEIPT_LINES }o--|| TAX_PAYMENTS : "one receipt per payment"
  PROPERTY_TAX_ACCOUNTS ||--o{ DGI_ACCOUNT_STATEMENTS : "statement of"
  DGI_ACCOUNT_STATEMENTS ||--o{ DGI_ACCOUNT_STATEMENT_ROWS : "rows"
  FUNDING_PLANS ||--o{ FUNDING_PLAN_VERSIONS : "versions"
  FUNDING_PLAN_VERSIONS ||--o{ FUNDING_PLAN_SET_ASIDES : "records"
```

There is no foreign key from `tax_payment_allocations` to `financial.disbursement`: the financial module reaches the table only through its port (P9).

---

## 5. Country pack

### 5.1 Catalog, resolver and rule sets

Tax rules change often and independently, so the pack keeps a **catalog** of individual entries (`tax.rules_catalog`). Each entry has a `rule_key` (`rate.irf`, `rate.ipf`, `rate.tvha`, `fee_scale.declaration`, `calendar.declaration`, `calendar.instalments`, `withholding.remittance`, `withholding.rent_at_source`, `supplementary.triggers`, `taxpayer.categories`, `notice.dgi_codes`), `applies_to`, a `value`, `effective_from_fiscal_year`, an optional `effective_to_fiscal_year`, a `version`, `supersedes`, a `source` and a `verification_status`. **Entries are never edited: a change is a new entry with a higher version.**

`ResolveRuleSet(catalog, country, fiscal year)` is a pure domain function. For each key it picks the entry in force that year with the highest version. The yearly **rule sets** are its output, stored in the pack so reads compute nothing. Each resolved rule names the entry it came from, and a rule set is `verified` only if every entry is.

Guards: a unit test resolves every country that has a catalog and compares the result with the stored rule sets; an integration test does the same on the seeded database; a merge test replays every rules migration of Côte d'Ivoire and checks the result equals the reference pack.

### 5.2 What the pack holds

| Pack data | Shape | Used by |
|---|---|---|
| Tax components | The rate categories of the rule set, each with its base, condition and labels per language, plus the generic `penalties` | Notice lines, the estimate, withholding credits |
| Calendar | A template (month-day and year offset) and a snapshot of concrete dates per fiscal year: declaration windows, instalment dates and splits per instalment category, the withholding remittance day | Instalments created from a notice, withholding proof due dates |
| Taxpayer categories (`taxpayer.categories`) | Code, labels, `legal_identities`, `default_for`, subcategories, `declaration_category`, `instalment_category`, `rate_categories` per asset holding, `default_asset_holding` | The profile form, the estimate, the instalment split, the withholding rate |
| Authority (`tax.authority`) | Name per language, short name, identifier label and example, tax centres and accounting posts (code, name, optional city), source | Neutral `authority_*` fields, the post list, payee ids |
| Nature codes (`notice.dgi_codes`) | The authority's line codes, the label as printed, labels per language, an optional component | Notice lines as printed (§6.2) |
| Rent withholding (`withholding.rent_at_source`) | Rates by rate category, rate category by subcategory, base `rent`, renter types, optional lease types, labels, required proofs, declaration form, `credits_components` | Lease opt-in, the invoice line, proofs and credits (§9) |
| Fee scale | Brackets, rates, VAT, method (`per_slice` for Côte d'Ivoire), agency policies allowed | Declaration fee preview and the forgone fees report |
| Currency | `config.country_profiles.currency` | Every tax amount; a country without one answers `tax.country_currency_unknown` |
| Party tax identity (UI schema) | The tax number's label and format | Owner and renter forms |
| Receipt lookup (`receipt_lookup` capability) | Code in `countrypack/receipt_lookup_ci.go`: accepted link shape, official document address, receipt layout parser; switch `tax.receipt_lookup.enabled` in the pack's `tax` section | The DGI lookup (§11.3) |

Côte d'Ivoire, as shipped: four nature codes mapped (000, 001 and 005 as IPF, 014 as IRF); withholding at 12% for the individual rate category and 15% for individual enterprises and companies, with an SCI letting its own property (`sci_location`) at the individual rate; instalments 4 × 25% for individuals and 2 × 50% for individual enterprises and companies; the fee scale of decree 2024-1115, article 9, per slice. All rule sets are `unverified`. The pack lists no accounting post yet; posts are learnt from notices.

### 5.3 Delivering a change

The reference pack (`configs/reference/country_profiles.json`) is the source. Edit it, then run `go run ./cmd/tax-country-rules -country XX -write-pack -migration "<purpose>"`. The tool resolves the yearly rule sets, writes them back into the pack and generates a merge migration for that country only. The migration appends missing catalog entries, merges the context key by key, upserts rule sets by id and replaces the authority; its Down restores the previous state. `-check` reports drift without writing. The seeder is seed-once, which is why a change ships as a migration and not as a seed edit.

The catalog's rule keys and base kinds stay a closed list in code: a new base needs code that computes it.

---

## 6. The tax year

### 6.1 Opening a year

`POST /tax/fiscal-years` opens a year, or refreshes an open one, from the active **tax engagements**. A missing taxpayer profile is created with its category pre-filled from the owner's legal identity; a property without a taxable asset gets a parcel named after it; and what the same taxpayer still owed on the asset at the end of the previous year is carried forward. Opening is manual.

A tax file belongs to the **1 January taxpayer** and never changes taxpayer during the year. The current owner, registered taxpayer and funding party are kept separately (they start equal), because the 1 January owner owes the whole year even after a sale.

### 6.2 Notices as printed

A notice is entered as the authority prints it: one line per nature code (code, nature, base, rate, amount) and the article number (digits only). The component of a line comes from the pack's mapping of its code. A code the pack does not know is kept with its printed label and flagged `unmapped`; it is never forced into a component. The total is the sum of the lines; a `total` sent with them must match (`tax.assessment.total_mismatch`).

During migration a notice can be recorded **by its total alone** (`total_only`), stored with `lines_status = to_complete`, and completed later with `PATCH /tax/notices/{id}` `action: complete_lines`. The lines must then add up to the recorded total. A different total is a correction: cancel the notice and record it again. The instalments were created from the total, so the assessment and the instalments never change silently.

The notice carries its **accounting post**. The taxpayer profile's post is only the default for a new notice, because one taxpayer can be assessed at two posts.

### 6.3 Instalments

Recording a notice creates its instalments from the year's calendar for the taxpayer's instalment category; the last instalment takes the rounding remainder. One notice per tax file at a time; cancelling a notice cancels its unpaid instalments. An unknown taxpayer category keeps the notice and returns a warning instead of instalments.

An instalment's **paid amount is recomputed** under a row lock from its completed payments and sent allocations, never incremented (P8). An unpaid instalment past its due date **reads** as overdue; no job marks it. Penalties from a DGI account statement are instalments of kind `penalty`.

### 6.4 The amounts of a tax file

| Amount | Definition |
|---|---|
| Assessed | The notice total (`tax_notices.amount`), so a total-only notice counts |
| Paid | The instalments' paid amounts: sent allocations, payments outside the Payment Center, opening payments |
| Credits | Verified renter withholding credits and DGI relief. A withholding credit is **held** while the notice has no line mapped to one of the components it reduces |
| Remaining | Instalments less paid less applied credits, with arrears carried in shown apart |

---

## 7. Funding plans and the tax reserve

### 7.1 The plan

A funding plan belongs to one owner and one tax engagement. Each change is a new **version**, never edited once proposed. A version has a frequency, an amount method (`fixed`, `percent_of_rent`, `spread_assessment`, `spread_estimate`), covered properties, caps, a reserve ceiling, a shortfall rule (`carry_forward`, `request_funds`, `advance`, `owner_pays`) and `termination_handling` (`release_to_owner`, `apply_to_obligations`).

Statuses: `draft` → `proposed` → `approved` → `active` → `superseded` or `terminated`; also `rejected` and `withdrawn`. Only one version is in negotiation at a time. The agency drafts and proposes (`tax:plan_propose`); the owner approves in the portal, which records the portal user, time, IP and version. A daily River job (`tax_funding_plan_activation`, 00:10 UTC) activates approved versions whose start date is reached.

### 7.2 The reserve lives in the ledger

There is no separate bank account and no stored reserve balance. The reserve is the `tax_reserve` bucket of the owner's ledger legs:

| Movement | Legs | Category |
|---|---|---|
| Set aside | Two owner legs that net to zero: out of available funds, into the reserve | `owner_tax_reserve` |
| Release | The reverse | `owner_tax_reserve_release` |
| Pay the authority | One owner leg out of the reserve; the owner balance falls with it | `owner_tax_reserve_payment` |

The owner funds read model returns `tax_reserved`, and `available = balance + deferred − in_progress − tax_reserved`. The payout and advance funds checks exclude the reserve.

### 7.3 The monthly set-aside

When a renter payment is allocated and the owner's share is credited (`InvoiceLedgerPoster`), the owner's active version covering the property, with frequency `monthly`, sets money aside in the same flow: **after commission and before advance recovery**. `fixed` sets the period amount once a month; `percent_of_rent` takes a percentage of the rent portion; the two spread methods spread what is left of the year's assessment over the months left. Caps, the reserve ceiling and the owner's share limit the amount. With no notice, the spread methods set nothing aside, because no estimate is stored.

`funding_plan_set_asides` keeps one row per allocation (unique), and the ledger transaction id is derived from it (P8). A month the owner's share could not fund records a **shortfall** on the version's period row; `carry_forward` adds it to the next month within the caps and within the fiscal year. The other shortfall rules record the gap and nothing acts on it yet.

### 7.4 Releases

At year close the agency releases what the plan holds (its set-asides less releases less payments) **less the owner's unpaid obligations of that year**, arrears included. Terminating the last running version releases according to `termination_handling`. Both are idempotent and capped by the reserve.

---

## 8. Paying a tax file

### 8.1 Every way a tax file gets paid

| Who pays the authority | How it reaches the tax file | Cash in MAAGI | Proof |
|---|---|---|---|
| The agency, from the owner's tax reserve | Payment Center, Pay tax: allocations posted on send | Agency cash out, owner reserve down | The authority's receipt |
| The agency, before the redesign, as an owner expense | Copied as payment rows by the P0.4a migration | Already posted as the expense | The expense's document |
| A company renter, withholding from the rent | Verified withholding proof, then a credit | None | The renter's receipt and certificate |
| The owner, directly | "Record a payment by the owner" (`owner_direct`) | None | The receipt; counts at once, "receipt missing" until then |
| Unknown, before MAAGI | "Paid to date" (`migration`) | None | None; to confirm with a statement |
| As the authority books it | The DGI account statement's opening payment (`dgi_statement`) | None | The statement |

All of them write to the same instalments, so the remaining amount, the statement matching and (later) the register read one source.

### 8.2 Payment Center allocations

```mermaid
sequenceDiagram
  participant A as Agent
  participant PC as Payment Center
  participant TX as Tax module
  participant LG as Ledger
  A->>PC: Pay tax - instalments of one accounting post
  PC->>TX: Lock instalments, check room, save allocations as planned
  PC->>LG: Lock owner accounts, check free reserve per owner
  PC->>PC: Save the draft disbursement
  A->>PC: mark_deposited
  PC->>LG: One reserve leg per allocation
  PC->>TX: Allocations sent, instalments recomputed, plan payment recorded
  TX-->>TX: tax.payment.recorded per tax file
  PC->>LG: tax_payment - agency cash out
```

- **Draft.** `POST /disbursements` with `payee_type = tax_authority` must carry `tax_allocations: [{obligation_id, from_reserve, advance}]`, and `amount` must equal their sum. In one tenant transaction the tax module locks the instalments in id order and refuses one that is paid, cancelled, in another currency, at another post, or allocated beyond what it still owes after other open drafts. The financial module then locks each owner account (owner id order: instalments first, then owners, a fixed order that avoids deadlocks) and refuses a reserve part above the free reserve. The disbursement row is saved last, so a refused draft leaves nothing.
- **Send.** `mark_deposited` posts one owner leg per allocation (`PayFromReserve`, keyed on the allocation), marks the allocations sent, recomputes each instalment, records the plan's reserve payment and raises `tax.payment.recorded` per tax file. Then the disbursement's `tax_payment` transaction posts the agency cash leg, with no agency cost for the reserve part. A tax payment is sent in one go and its amount cannot be edited.
- **Cancel or fail** before sending releases the planned allocations.
- **One payment per accounting post.** The payee id is derived from the agency and the post code, so all payments to one post share a payee, and `accounting_post` is checked against the pack.
- **Advance.** `advance` must be 0 (`TaxPaymentAdvanceAllowed = false`): the shortfall advance is P0.4c.

Each reserve payment is its own ledger transaction: the projector's replay guard skips a transaction that already has legs, so the owner legs cannot share the disbursement's transaction.

### 8.3 Payments outside the Payment Center

`PATCH /tax/dossiers/{id}`:

- `record_owner_payment`: one `tax_payments` row per instalment (source `owner_direct`, grouped by `payment_group_id`), counted at once, no ledger leg, the reserve untouched. Without explicit instalments it pays the asset's oldest instalments first. A receipt number typed with it creates or joins the receipt of that number at that post. Raises `tax.payment.recorded`.
- `record_paid_to_date`: writes only the amount above what MAAGI holds (source `migration`), applied by due date. Below what MAAGI holds it is refused with the amount held (`tax.payment.paid_to_date_below_held`).
- `cancel_payment`: allowed while no receipt is verified.

**Replacement of opening payments (F2).** A payment by the owner or a verified renter withholding credit lowers the same tax file's `dgi_statement` opening payments by its amount (oldest instalment first, never below zero), keyed on the payment or credit so it happens once.

---

## 9. Renter withholding at source

A renter that the law obliges to withhold (in Côte d'Ivoire every renter that is not an individual) keeps part of the rent and pays it to the authority itself, as an advance on the owner's tax on rental income. **The agency never holds or remits that money.** It shows the deduction, collects the proof and turns verified proof into a credit.

1. **Lease opt-in.** `withholding_from` and `withholding_to` on the lease, set on the form, by PATCH or by the three lease imports (`withholds_tax`). Refused unless the renter type (and lease type, when the pack filters on it) is allowed. A lease without a lease type takes it from the unit's type.
2. **Invoice line.** For a period inside the dates, the rent invoice gets a `rent_withholding` line: minus round-half-up(rent × ownership share × the owner's rate), per owner rate, on the rent line only. The owner's rate comes from the tax profile's subcategory, then category, then owner type. An owner whose rate cannot be resolved stops the invoice rather than billing the gross.
3. **Commission is on the full rent.** The withheld part is rent settled without cash: it stays in the commissionable base, and the commission on it is taken from the cash received.
4. **Proof requests** are derived from the invoices' `rent_withholding` lines each time they are listed (the invoices are the source, nothing is copied): one per lease, owner and due date. The due date is the owner's first instalment date on or after the renter's remittance day. Documents are files tagged with the proof code they answer; all codes received gives `received`, and the agency verifies.
5. **Official request.** A daily River job (`tax_withholding_proof_requests`, 08:00 UTC) sends one request (email, then WhatsApp or else SMS) when the date passed with documents missing. No reminders.
6. **Credit.** Verifying creates `tax_credits` rows, one per fiscal year of rent covered, against the pack's `credits_components`, on the owner's tax file of that year.

---

## 10. The DGI account statement

The authority issues, on request, a statement per taxpayer account listing every notice ever issued: article number, cadastral reference, accounting post, year, amount issued, amount under enforcement, penalties, relief, allowances, transfers, paid, payment in progress, remaining. It is how MAAGI learns arrears and payments it does not know about.

**Entry.** The agent picks the taxpayer, types the account number (encrypted at rest and checked against the profile's), the date and time, the rows and the total row. Recording is refused while the rows do not add up to the total. A draft can be saved. The file is a **soft requirement**: a statement without it is `file_missing`, badged and filterable, and takes its file later (`action: attach_file`, event `tax.account_statement.file_attached`).

**Recording** (`action: record`, one transaction, the statement locked, so it records once). Per row:

1. **Match** a tax file by article number, else by fiscal year and the cadastral reference of the taxpayer's assets. A file or asset of another taxpayer refuses the whole statement.
2. **No tax file:** create the past-year tax file (origin `dgi_statement`), opening the fiscal year if needed, with a notice by its total and instalments from the pack calendar of that year (or the nearest year the pack has).
3. **Penalty:** an instalment of kind `penalty` due at the statement date. **Relief and allowances:** a `dgi_relief` credit. **Transfers:** kept on the row only. Only the difference to what the file already holds is added, so a later statement adds only its delta.
4. **Paid:** when the authority shows more than MAAGI, the extra goes first to renter withholding still awaiting its proof (`withholding_pending`, nothing written), then to an **opening payment** (source `dgi_statement`, dated at the statement). When MAAGI shows more, nothing is written and the row carries `paid_in_maagi_not_booked`.
5. **Remaining:** compared with the authority's; a gap is `remaining_gap`.
6. **Payment in progress:** a payment `in_progress`, never counted; a later statement confirms or drops it.

Each row stores its match and differences. `tax.account_statement.recorded` carries the outcomes.

**The expanded statement** (P0.5d). A statement downloaded from the DGI's portal is a PDF with a text layer and four parts. Part 1 is the rows above. Part 2 lists each payment per notice (reference, mode, order and settlement dates, receipt number, amount, in progress). Part 3 lists tax withheld at source by renters that the DGI applied to notices, with the payer's taxpayer number and the receipt. Part 4 lists withheld tax not yet applied. The statement stores them (`dgi_account_statement_payments`, `dgi_account_statement_withholdings`).
- **Reading.** `action: read_file` on a draft with its file extracts the text (`pdftotext -layout`, else the pure-Go reader) and hands it to the country pack's statement reader (`StatementReaderFor`, Côte d'Ivoire in `statement_reading_ci.go`). The reader splits columns on two or more spaces, accepts seven or nine amount columns, skips repeated page headers and footnotes, and reports what it notices (`read_issues`) rather than guessing. An account number on the file that is not the taxpayer's is refused. The agent reviews the draft and records it; scans stay typed by hand (P1.0).
- **Part 2 at recording.** Within what the DGI shows paid beyond what MAAGI holds, each payment line of the row's notice that MAAGI does not hold becomes a payment (source `dgi_statement`, receipt status `statement`) dated at its settlement date, with its receipt number (`recorded`). A line whose receipt number MAAGI holds for the tax file is `existing`; another amount is the difference `payment_amount_mismatch`, on the line and its row. What is left of the DGI's paid amount stays the opening payment, which covers older payments the DGI lists without detail.
- **Rows that do not add up.** Issued + penalties − relief − allowances − transfers (transfers may or may not count) − paid is compared with the remaining printed; a gap is the difference `row_inconsistent`, the row kept as printed.
- **Parts 3 and 4** are shown on the statement. A withholding proof whose owner, renter (by taxpayer number) and fiscal year appear in Part 3 of a recorded statement is flagged `dgi_statement` when proofs are read; the flag is information only and verifying still needs the renter's documents (P0.5d2, §9 unchanged).

**Resolving a difference** (P0.5a). On the statement page each row with a difference is resolved with an outcome (`dgi_corrected`, `receipt_given_to_office`, `maagi_corrected`, `other`) and an optional note: `PATCH /tax/account-statements/{id}`, `action: resolve_difference`, `row_id`, `outcome`, `note`. It needs the statement's file (a difference closes only against the document), happens once per row, changes nothing on the tax file and raises `tax.account_statement.difference_resolved`. The row keeps the resolution (outcome, note, who, when); the statement counts `open_difference_rows`.

---

## 11. Receipts

### 11.1 One receipt, several payments

An authority receipt records one payment at one accounting post and lists one row per notice paid. One receipt can cover several notices and owners, so it is its own record (`tax_receipts`) linked to the payments it proves (`tax_receipt_lines`), not fields copied on each allocation. A number is unique per tenant and post. A payment is proven by one receipt only (unique index). The lines need not add up to the receipt's amount: the `gap` is shown and kept.

The payment's `receipt_status` (`missing`, `received`, `verified`, `statement`) stays the single field every screen reads.

### 11.2 Lifecycle

Statuses: `reading` (the DGI lookup is running), `to_complete`, `received`, `verified`. Recording checks that each payment was sent (an allocation) or counts (an owner payment), is at the receipt's post, in its currency and not already proven. **Verifying needs the file.** A verified receipt cannot be changed; a manager can reopen it (`unverify`). Removing a receipt sends its payments back to `missing`. Events: `tax.receipt.recorded`, `tax.receipt.verified`.

### 11.3 Reading a receipt from the DGI (optional)

A Côte d'Ivoire receipt carries a QR code linking to the authority's site; the same link followed by `/direct/1` returns the official PDF, whose text layer holds every field and row.

```mermaid
flowchart LR
  U["Receipt file uploaded"] --> Q["QR read on the server - gozxing, corner also enlarged"]
  Q --> L{"Link of the pack's shape and lookup on?"}
  L -- no --> M["to_complete - agent types it"]
  L -- yes --> R["Saved as reading - River job queued"]
  R --> F["Fetch the official PDF - 20 s, 5 MB, same host"]
  F --> P["pdftotext then pure-Go fallback - pack parser"]
  P --> X{"Rows match payments - article, amount, post, NCC?"}
  X -- yes --> V["verified - source dgi"]
  X -- no --> C["received or to_complete - lookup issues listed"]
  F -- "3 attempts failed" --> M
```

- **QR code.** Read at once from a JPEG, a PNG, a PDF's text layer or its embedded JPEG scan, in pure Go. The top-right corner is also tried enlarged (2×, Catmull-Rom): on a real scan the code's modules are two or three pixels wide and only read once enlarged. The number in the link fills the receipt number; a typed number that differs is refused (`tax.receipt.link_number_mismatch`).
- **Switches.** Platform switch per country (`tax.receipt_lookup.enabled`, on unless false) and agency knob `tax.receipts.dgi_lookup` (default on). An agency cannot turn on what the platform turned off.
- **Job.** `tax_receipt_lookup` on queue `tax_receipts`: 3 attempts (10 then 50 minutes apart), one request per 2 s per process, only `https://` on the pack's host and path, no redirect off it, PDF only, only the link is sent. After the last failure the receipt is `to_complete` with `lookup_error`.
- **PDF text.** Poppler's `pdftotext -layout` first (installed in the API image): the authority's PDFs are written with a hybrid cross-reference that the pure-Go reader cannot open. The pure-Go reader stays as the fallback. A layout the parser does not know, or rows that do not add up, are refused. Nothing is guessed.
- **Result.** The official PDF becomes the receipt's file and the photo is kept. A full match is `verified` with `verified_source = dgi`; otherwise `lookup_issues` codes explain what did not match. Staff screens get `tax_receipt.changed` on the financial SSE stream.
- **Tests never call the authority's site.** Fixtures are synthetic; no real receipt is committed.

---

## 12. The owner side

### 12.1 Owner statement

Tax paid from the reserve is not a cost of the period: the money left the balance to remit when it was set aside. It therefore goes in a separate **Property tax** section, not among the expenses, and **the balance to remit does not change**. The section shows the reserve (opening, set aside, paid, released, closing, from the `tax_reserve` legs), one line per payment of the period with its receipt status and number, and payments by the owner marked "paid by you". It is left out when the owner has no reserve activity and no tax payment. The preview carries `property_tax`.

Templates: the built-in "Default Owner Statement Template" (version 3, bilingual, country-neutral) is the system default for document type `statement` and includes the section. Agencies may upload their own statement template. The owner's annual tax statement has its own document type, `tax_statement`, so it can never be picked as an agency's owner statement. Finished statements are rendered in the agency's language. No template or assembler defaults a city.

### 12.2 Owner portal

- `GET /owners/me/tax/files`: the owner's tax files, newest year first, with the assessed amount, what is paid by source (`from_reserve`, `by_owner`, `renter_withholding`, `statement`), what remains, the next instalment due and the payments with their receipt status.
- `GET /owners/me/tax/receipts/{id}/file`: opens only a **verified** receipt that covers one of the owner's payments.
- The owner portal funding plan endpoints (`/owners/me/tax/funding-plans`) list and approve plan versions.

The owner is resolved from the authenticated portal user, never from the request.

### 12.3 Owner messages

| Trigger | Message | Channels |
|---|---|---|
| A tax payment is sent (`tax.payment.recorded`) | One per owner per disbursement: properties, instalments and amounts paid from the reserve, and what remains | Email, SMS, WhatsApp |
| A receipt is verified (`tax.receipt.verified`) | One per owner per receipt: the receipt PDF attached to the email, a Tax Center link by SMS or WhatsApp | Email, SMS, WhatsApp |
| A payment by the owner | Nothing | |

Templates are platform templates the agency can override. The right to send is a row of `owner_tax_notices` inserted before sending, so each message goes once.

---

## 13. The register and tax tasks

### 13.1 The register

Tax → Register: one row per tax file of a fiscal year (not per property: a property can carry several notices), from `GET /tax/register`. It is one query over the records the tax file and the Payment Center read (`tax_register.sql`), so the three agree, and nothing is stored.

| Group | Fields |
|---|---|
| Who | Owner (code, name), taxpayer type, asset and properties, accounting post and article number of the notice (else the profile's post) |
| Assessed | The notice total, and last year's total for the same asset as the reference (no estimate is stored), with the change |
| Paid | Total as the instalments show it, split: from the reserve, agency advance, by the owner, opening position; renter withholding and DGI relief credits on top |
| Owed | Remaining (obligations less paid less applied credits), arrears carried in, next due date and amount, overdue amount, planned (payments not yet sent) |
| Reserve | The owner's free reserve (ledger reserve less what payments not yet sent hold) and shortfall (what is overdue on the owner's files of the year beyond it) |
| Documents | Notice held, to complete or missing; statement held (a recorded statement dated in the year or later), file missing or to request; receipts missing |
| Flags | `overdue`, `shortfall`, `no_notice`, `lines_to_complete`, `receipts_missing`, `statement_file_missing`, `differences`, `statement_to_request`, `taxpayer_account_missing`, `credits_held` |

Totals per accounting post and for all rows count each owner's reserve and shortfall once. Filters: accounting post, owner, one flag or `missing_documents`, and a search (owner, property, asset, article number) through `app.search_key`. The screen exports the rows and the totals per post to an `.xlsx` file built in the browser (`src/utils/xlsx.ts` over `fflate`); a spreadsheet opens the same way in French and English Excel, where a CSV needs a different separator.

### 13.2 Tax tasks

The tasks module (`task.tasks`, My Work) holds tasks a module opens and closes itself: `source` (`tax`), `source_key` (`<kind>:<record id>`), `source_params` (the values the screens word the task with, `kind` among them), unique among open tasks per tenant, source and key. Category `tax`.

| Kind | Opened when | Linked to | Closed when |
|---|---|---|---|
| `statement_file_missing` | A recorded statement has no file | The statement | The file is attached |
| `statement_difference` | A recorded statement row has a difference not resolved | The statement (row in the params) | The difference is resolved |
| `receipt_to_collect` | A sent Payment Center payment (per disbursement) or an owner payment that counts has no receipt; due 14 days after the payment | The disbursement, or the tax file | Every payment it covers has a receipt |
| `taxpayer_account_missing` | A taxpayer with a tax file in the current year has no account number; priority high | The taxpayer | The number is entered |

- **How they stay in step.** `TaxTaskService` computes every task the agency's records call for (`tax_tasks.sql`) and hands the list to `TaxTaskSink`, a bootstrap adapter over `TaskService.SyncSourcedTasks`: it opens the missing tasks, refreshes the wording values of open ones and closes the open ones no longer wanted. The tasks are recomputed from the records rather than from events, so actions that raise no event (an owner payment, a receipt removed) are covered.
- **When.** After every successful tax write (a middleware on the tax routes) and after a Payment Center payment is sent (`TaxPaymentAllocationService.MarkSent`), a `tax_task_sync` job is queued 5 seconds later, outside the caller's transaction; requests in the same 10 seconds share one job and a request while one runs gets the next. A nightly pass (`tax_task_sync_all`, 01:30 UTC) covers every agency.
- **Owned tasks.** A sourced task is completed and cancelled by its source only (`409 TASK_MANAGED_BY_SOURCE`); people assign, start and snooze it, and record the time spent (`action: set_time_spent`, `time_spent_minutes`). The screens word it by its kind in the viewer's language, say when it closes and link to its record.
- **Free tasks.** "Add a task" on a tax file creates an ordinary task, category `tax`, about the tax file.

### 13.3 Why a payment is late, and the note for the owner

Each row explains itself from the records, in this order: `no_notice`, then for an overdue amount `reserve_short`, `owner_paid_receipt_awaited`, `plan_not_approved` or `no_plan`, `arrears`, `paid_not_booked` (a statement difference `paid_in_maagi_not_booked`). The agency adds a note for the owner on the tax file (`PATCH /tax/dossiers/{id}`, `action: set_owner_note`, at most 2000 characters), shown with the reasons; the owner's tax report (P0.5c) will carry both.

### 13.4 A taxpayer's documents (P0.5b)

Tax → Taxpayers → Documents (`GET /tax/accounts/{id}/documents`) lists every document the tax calls for, from the first tax file's year: the notice of each tax file, the account statement of each year (held when a statement dated in that year is recorded), the receipt of each payment, and the certificates recorded or asked for. Held is read from the records; what the agency did about a document it does not hold is a document item (`tax_document_items`, one per taxpayer and document key): requested from the tax office or the owner, received, or not available with the reason. `PATCH` asks the tax office (one `tax_document_requests` row), marks documents not available, or resets them.

- **Tax office task.** `documents_at_office:<post>` groups the documents asked for at one accounting post, across taxpayers, so one visit covers them; it closes when each is held or reset.
- **Statement to request.** From 1 February (RG3), `statement_to_request:<taxpayer>:<year>` opens for a taxpayer with a tax file in the year whose statement is neither recorded, asked for nor marked not available.
- **Certificates.** `tax_certificates` records what the authority issued (kind, the year it attests, issue date, office, valid until, file). The kinds come from the country pack (`CertificateKindsFor`); Côte d'Ivoire has the tax compliance certificate, attesting the previous year, valid to 31 December of its issue year, blocked by unpaid tax (shown as blocked while anything is overdue), with its requirements as the request's checklist.
- Requests to the owner through the portal, with a reminder, are P0.5b2 (§13.5).

### 13.5 Collecting on the owner's behalf (P0.5b2)

For most owners the agency obtains the documents itself, online or at the local tax office; the owner sending them is the exception.

- **The owner's tax authorization** (`tax_authorizations`, one proposed or approved per taxpayer): the document kinds covered, from a date, until revoked or an end date. Granted by the signed engagement contract (the agency records the signing date and may attach the contract; in force at once) or proposed to the owner, who gets a message (`tax_authorization_request`) and approves it in the owner portal (date, user and client address kept). Asking the tax office needs one in force covering each document's kind (`tax.document.authorization_required`).
- **The visit sheet** (`GET /tax/office-visits?accounting_post=`, linked from the `documents_at_office` task): per taxpayer, the owner, the taxpayer account number (an audited full read), the assets with their reference at the tax authority, the documents to obtain and the authorization. Nothing is filled in for the tax office: the documents are online or given on demand.
- **Requests to the owner.** `request_from_owner` records one request and sends the owner one message (`tax_document_request`; email, SMS and WhatsApp templates the agency can reword) linking to the owner portal's Tax Center, where each document is sent (upload) or answered "I do not have it". The answer sets the document item to `received` (with the owner's file) or `not_held` (with the note); the agency records the document as usual (it becomes held) or sends it back with a reason. Requests unanswered after 7 days get one reminder (`tax_document_reminder`), sent by the tax task sync. Each message goes once per request and channel (the owner tax notice log).
- **Opening held documents from the portal.** `GET /owners/me/tax/documents/file` gives the owner a 15-minute link to the file of a document held for one of their taxpayer profiles: a statement or certificate of that taxpayer, a verified receipt, a notice whose file is stored.
- **Tasks.** `documents_from_owner:<taxpayer>` while documents asked of the owner are unanswered; `documents_to_check:<taxpayer>` when the owner answered.
- Collecting is a service of the expanded tax offer (P0.5e), priced at zero for now.

### 13.6 The owner's tax report and the document pack (P0.5c)

- **Read from the records.** `OwnerTaxReportService.Build` assembles the report from the register rows of the owner and year (amounts, payments by source, what remains, arrears, next due, reserve, delay reasons, the agent's note, taxpayer type), the owner portal's tax files (payments with the numbers of their verified receipts), the funding plans' set-asides per month (`funding_plan_set_asides`) and the documents and certificates of the owner's taxpayer profiles. A tax file without a notice shows last year's amount, marked as an estimate. No report table holds figures.
- **Printed and sent.** The report prints with the agency's `tax_statement` template, whose platform version 2 is the report (the yearly statement endpoint prints it too). `owner_tax_reports` records each report printed: one per owner and period (`2026-Q1`, `2026-H1`, or `on_demand:<id>`), its document, when and where it was sent. The email (`tax_report_notice`) attaches the PDF when it is printed and links the owner portal, where the report is shown live with the latest PDF.
- **Schedule (RG7).** A daily River job (`tax_owner_reports`, 06:00 UTC, `TAX_OWNER_REPORT_CRON`) sends, within a week after a period's end, the report of every owner with a tax file: quarterly for individuals, end of June and December for legal entities. The period claim makes a repeated or late run send nothing twice; a failed print frees the period for the next run.
- **Document pack.** `GET /tax/accounts/{id}/document-pack` (and the owner portal's) zips the files held for the chosen years and kinds, one folder per year, with a contents list giving, for each document not in the pack, why (missing, being collected, not available with the reason, held without a file). At most 300 files and 200 MB.

### 13.7 The expanded tax service (P0.5e)

- **Catalog and prices.** The services are a closed list in code (`domain.TaxServices`): history reconstruction (once per taxpayer), years of history, visits to the tax office, certificates, representation. `tax_service_prices` holds the agency's default prices, zero until set (RG9). The tax report and the document pack are part of management and never charged (RG7).
- **What the owner signed.** `tax_owner_services` records the services an owner signed for (with the tax engagement or an amendment), their price and the signing date. Work for a service the owner did not sign, or done before they signed, is recorded at zero.
- **Work done.** `tax_service_items` records each piece of work once per owner, service and source: a certificate recorded with its file (`certificate:<id>`), a visit marked done on the visit sheet (`visit:<post>:<day>`, one per taxpayer on the sheet), or work the agent records. Work with a price becomes an `agency_fee` transaction on the owner's account through the financial module (idempotency key `tax_service:<item>`), booked on a property of their tax files and listed with the expenses on the owner statement, like the yearly tax fee. Charged work cannot be removed; the charge is reversed in the finances.
- **Agency report.** `GET /tax/service-report` gives per owner the work done, the fees charged and the time logged on tax tasks (`task.tasks.time_spent_minutes`, read only; agents log it from My Work), with the fee per hour. Tasks naming no owner, such as a tax office visit for many, form their own row.
- The owner's tax report lists the year's work and its fees.

**Owner names.** Every owner name in the tax screens, tasks and documents follows the agency rule: the queries return the owner's title code beside the name (only for a person), the screens put it before the name (`titledName`), and what the server words itself — the printed report, the document pack's contents, the task titles — uses `PartyDisplayName` with `TitleIfShown`, so the agency's choice to show titles applies everywhere.

### 13.8 Catch-up schedule and arrears payment plans (P0.4g)

- **Live arrears.** A tax file's past years' arrears are read live: what the past years' tax files of the same taxpayer and asset still owe, plus what the oldest of them carried in (a migration's or a statement's opening). `carried_forward_arrears` stays as the amount copied at opening and is used only when there is no past-year file. The tax file's totals and the register show the live figure.
- **Catch-up** (`domain.ComputeCatchUp`, never stored). Owed = the year's instalments still due (credits applied) + arrears outside an agreed plan − payments being prepared, spread evenly over the year's coming due dates (the remainder to the earliest, N3); after the last due date it is all due now. The DGI's instalments do not change. Shown on the tax file ("To catch up" by each coming date), the register (next catch-up), the owner's tax report (template version 3) and Pay tax, which pre-fills the next catch-up amount of each asset behind over its instalments, oldest due first (assets on schedule keep the usual pre-fill).
- **Arrears payment plans** (`tax_arrears_plans`, `tax_arrears_plan_dates`), per taxpayer: reference, date agreed, dates and amounts, agreement file. A plan covers what is left of it within the taxpayer's arrears, shared across the taxpayer's tax files of the year in a fixed order; what it no longer covers counts as paid, and a date is overdue when that falls short of what was due by then. Cancelling returns its arrears to the catch-up.
- **Set-aside.** The spread methods fund the year's assessment plus the arrears outside plans and what plans ask for up to the end of the year, within the plan's caps (decision 1d).

### 13.9 Shortfall advance at payment time (P0.4c)

- **When.** An owner's tax reserve holds less than what the agency pays for them. The agency may advance the rest, whatever the plan's shortfall rule (PC1), on the terms of other advances (PC3). Pay tax offers it per owner short of reserve; each row draws on the free reserve first, in list order, and the rest is its `advance` part.
- **Advance.** The draft requests one owner advance per owner and payment (id derived from both, metadata `source = tax_payment`, `disbursement_id`), agency-funded. Approval goes through the existing advance approval and only commits the agency funds; the advance cannot be paid on its own. Sending the payment is refused while an advance waits or was rejected; when it goes, the advances are paid (from the agency's funds, nothing posts) in the same transaction. Cancelling or failing the draft withdraws them.
- **Ledger.** The payment's transaction carries `from_reserve_amount` and `advance_amount`. The projector posts the advanced part on the agency commission leg (source `agency_tax_payment_advance`), as the agency's own money; rent recovers each advance as for any agency-funded advance (owner −, agency commission +).
- **Set-aside.** Instalments paid by advance are paid, so the spread methods no longer fund them; nothing else changes.

### 13.10 Instalment terms as printed on the notice (P0.2e)

- **Terms.** The DGI prints the instalment terms in the notice's footer: four for individuals, two for individual enterprises and companies. Some company (SCI) notices carry the individual terms. `tax_notices.instalment_terms` holds the pack's instalment split category the notice prints, defaulted from the taxpayer's category when the notice is recorded; empty for notices recorded before P0.2e (read as the taxpayer's category, as before).
- **Instalments follow the notice.** They are scheduled from the notice's terms. Correcting the terms (`set_instalment_terms`) reschedules them from the notice's total, in one transaction: the notice is locked, instalments nothing refers to are replaced, those with only released allocations are cancelled. The change is refused once an instalment is paid, partly paid, in a Payment Center payment planned or sent, or carries a payment record; the agency then cancels the notice and records it again.
- **Screens.** The record-notice form offers the year's distinct schedules (two categories with the same dates show once), the taxpayer's category's first; the notice shows its terms with a change action.
- **Rates.** Notices are entered as printed, so no rate changes in the pack; a CI tax specialist should still compare the 9% and 3% lines on company notices with the pack's company rates (11% and 4%).

### 13.11 Property tax paid through owner expenses (P0.4e)

- **The population.** Before the tax files, agencies paid owners' property tax as owner expenses (category `property_tax` or `land_tax`), mostly imported from the owners' statements, naming the owner but often not the property. No tax file counted them, so the register and the catch-up showed the tax as still owed. Money the agency held back for the tax (purpose `reserve_held`) was not paid to the tax office and is left out. An expense funded by an advance to the owner did pay the tax; the advance is recovered from rent on its own.
- **What an expense paid.** The imported expense carries only the date of the statement it was paid on, while it may have paid that year or the year before ("Acompte Impôt Oct 25", collected in October 2025, sits on a January 2026 statement). The agency therefore confirms each expense (product owner, 2026-12-26): a tax file of the statement's year or the year before, or an earlier year already covered by the DGI account statement (which brings past years in as arrears). Nothing is linked automatically, the import included. The tax file the statement's year would give (the owner's only open tax file of that year, or the file of the owner's single property) is shown as a hint.
- **Link.** `tax_expense_links` records the answer, one active entry per expense: kind `tax_file` with the tax file, or `earlier_year` without one. A `tax_file` link is the expense's payment of the file: `tax_payments` rows of source `expense`, paid by the owner, grouped by the link, spread over the instalments in due date order. What they cannot take waits on the link and is applied when instalments are created (a notice recorded, its terms corrected) or freed (another link ended). Nothing posts to the ledger and the tax reserve is untouched: the expense already charged the owner. Unlinking cancels the rows and recomputes the instalments.
- **Audit.** The page "Tax paid through expenses" (from the register) also counts the old instalments without a tax file, the old path's population, which must be zero before the old path is switched off.

### 13.12 Opening position import (P0.4e)

- **Replaces the old `tax_records` import**, which wrote the old model outside the tax files. It keeps the entity type, so the import screens, including the column-mapping step, carry over: an agency maps its own sheet onto the template (French and English header aliases). It is the fallback for agencies migrating from sheets; reading the notices themselves is the preferred route (P1.0).
- **One row per taxable asset of an owner and fiscal year.** The owner by code or legacy id, the property by code or legacy id (or the owner's single property), the asset by article number, else by the property's asset (by cadastral reference when the property has several lots). The fiscal year must be open.
- **What a row records** (`TaxOpeningService`, one transaction): the taxpayer profile (created when missing; the account number supplements an empty one, a different one is kept with a warning), the taxable asset and tax file (origin `import`) when missing, the notice by its total through the usual notice path (instalments by its terms, waiting expense links applied), the estimate, last year's tax and the internal note on the tax file (`annual_dossiers.estimated_total`, `previous_year_total`, `internal_note`), the arrears carried in, a penalty line (source `import`), and what was paid to date: the arrears first (lowering what is carried in), then the instalments by due date as a paid to date (source `migration`, confirmed later by the account statement). A notice with another total, a balance that does not add up, or more paid than owed refuses the row. Amounts are read in the agency's configured currency. Importing again changes nothing.
- **Account numbers** are stored as the tax office prints them (upper case, no spaces).
- **Notice numbers** are unique within an agency among notices not cancelled (`20261228055318`; the baseline made them unique across agencies, cancelled included). A row without the printed number takes the article number, else `OPENING-<year>-<tax file>`; the account statement's notices likewise take `DGI-<year>-<tax file>`. The first import of the example sheet failed on this (every row defaulted to one number).
- **Where it starts.** "Import the opening position" on the register and the tax files list opens the import on its template step (the template, named in the reader's language, with each column described); Settings → Data management offers the same. The old declarations page and dashboard no longer start it.

### 13.13 Overview and owner tax status

- **Both read the register**, so every figure agrees with it. They used to read the old declarations, which nothing on the tax files writes, so they showed nothing of notices, imports, statements or payments.
- **Overview** (`/property-tax`, `PropertyTaxDashboardView`, logic in `taxOverview.ts`): the year opens on the latest opened fiscal year up to the current one. Totals (assessed, paid with credits, still to pay, earlier years, overdue); what needs attention, as counts of the register's flags, each opening the register filtered; what falls due in the next 30 days; the largest overdue amounts; totals per accounting post when there are several.
- **Owner tax status** (`/property-tax/owners/:owner/summary`, `OwnerTaxSummaryView`): one line per opened fiscal year with tax files, then the selected year's tax files (notice, paid, remaining, overdue, next due date, catch-up, why it is late, note to the owner), and a link to the taxpayer page. The route takes the owner's id (links from the register and the tax file) or code (older links, resolved through the register search). No new endpoint: one register call per opened year.
- **The Declarations screen stays** until the declaration workflow (P1.3) replaces it: it is the old yearly record, not a declaration, but preparing the owners' declarations is critical to the agency (product owner, 2026-12-28). P1.3 now replaces it (§13.14); the old records stay reachable.

### 13.14 Property declarations (P1.3)

- **Model.** `tax.property_declarations` (`20261228070248`), one row per declaration, tied to the tax file (`dossier_id`) and its parcel: kind `annual`, `initial` or `supplementary` (at most one annual and one initial per tax file among those not cancelled: partial unique index); the declaration category (from the taxpayer's type and subcategory, `TaxpayerCategories.DeclarationCategoryFor`); review outcome and note; trigger, effective and discovery dates for a supplementary one; the statutory deadline and the internal targets (`internal_targets` JSON: review, preparation, approval, filing); `requires_owner_approval`; the form snapshot (`form` JSON) and when it was taken; the annual rental value and the fee (scale, charged excluding VAT, VAT, total, policy, when charged); submission (date, method `paper` or `online`, reference); acknowledgement (date, reference, stamped copy); cancellation reason. The old `tax.tax_declarations` (the old yearly records) is not used.
- **Workflow** (`domain.PropertyDeclaration`): annual declarations start at `fiscal_review_scheduled`, the others at `declaration_required`. `RecordReview` refuses `annual_review_only` when the category's window says it files every year (`annual_required`). `Prepare` stores the form and fee (again while in preparation). `MarkReady` goes to `awaiting_approval` when the owner approves, else `ready_for_submission`; `RecordApproval` approves or sends back with the owner's corrections. `Submit` records the paper filing; `Acknowledge` the tax office's acknowledgement. `Cancel` (with a reason) before filing. `DeadlineState`: `legally_overdue` only past a statutory date, `past_internal_target` past the current step's target.
- **Deadlines** (`domain.DeclarationDeadlines`): the statutory deadline is the end of the category's declaration window in the fiscal year's rule set; the internal targets come from the internal calendar with the agency's overrides (`FiscalService.RuleSetForAgency`). A supplementary declaration has no statutory deadline computed; its filing target is the discovery date plus the agency's supplementary days, and the agent may enter a statutory date.
- **Campaigns** (`GET/POST /tax/declaration-campaigns`): per declaration category of the year, the window and how many open tax files already have their annual declaration; starting one creates the missing ones (idempotent). Taxpayers without a type join no campaign and are counted apart.
- **The form**: preparing reads the taxpayer (names, type, legal form, phone, email, address; the account number's last four characters only, through the taxpayer service, so the encrypted number is not copied), the parcel's properties (address, municipality, district, lot, block, parcel, title deed, land registry reference) and the leases in force during the year before the fiscal year on the parcel's properties (or its units), each with its months that year and the monthly rent annualised. Refreshing keeps the rows the agent left out (with their reason).
- **The fee**: `FiscalService.PreviewDeclarationFee` on the included rows' annual rental value with the agency's policy and the owner's override; no fee scale for the country means no fee. On submission a fee above zero is charged once to the owner as an `agency_fee` transaction (idempotency key per declaration, source `tax_declaration_fee`) through the composition root's adapter, like the expanded tax services.
- **Screens** (design system: `DsPageHeader`, `DsKpiTile`, `DsCard`, `DsField`/`DsInput`, `SelectMenu`): Tax → Declarations (`/property-tax/declarations`): clickable summary tiles first (in progress, to review, to prepare, with the owner, ready to file, filed awaiting receipt, then legally overdue and behind schedule when there are any; `?view=` keeps the choice), filled from the list's `counts` and `attention` and querying several statuses at once (`status=a,b`) or a `deadline_state`; then the campaigns per category; then the declarations, two lines per row (taxpayer and parcel, kind and category), the currency stated once in the fee header and "—" for a fee not calculated yet; done and cancelled behind small toggles; the old yearly records at `/property-tax/declarations/records`. A declaration (`/property-tax/property-declarations/{id}`): the steps, the next action, deadlines, the form with the lease rows to include or leave out, the fee, notes. The tax file lists its declarations and adds an initial, supplementary or annual one (triggers named from the country pack).
- **Not yet**: the printed form as a PDF (P1.3b, laid out on the official DGI form, now provided: sections A to D for the owner and the parcel, F to H for the properties and the lease rows, E, I, J and K left for the agent where they apply; it will read the full account number through the audited taxpayer call); reminders at the agency's lead times (P1.3c); the owner annual statement and owner portal (P1.3d).

### 13.15 Tax screens on the design system (2026-12-28)

The product owner approved mockups (overview, tax files, notice verification, register, instalments, declarations); this step rebuilds the first three. Each screen has one job and no figure appears on two of them: the overview is today's work (counts, and the year's overdue total as its only amount), Tax files is the notices and coverage, the register is all the money.

- **One source.** The three screens read the register rows (`GET /tax/register`); `utils/taxScreens.ts` holds the shared rules: the notice status of a file (`missing`, `to_complete`, `imported` from `documents.notice_imported`, `confirmed`; imported and confirmed count as verified), the coverage, grouping by taxpayer (owner id, never the name) or accounting post, the payment status (a group with an unverified notice is `incomplete`, never paid), the register's order (overdue first, then by due date), the estimate of files without a notice (the estimate given to the owner, else last year), the work list and what is coming up.
- **Coverage over the eligible properties.** `GET /tax/fiscal-years` returns, for a year not closed, `eligible_properties` and `missing_files` (`ListYearFileCoverage`: active tax engagements of the year, one per owner and property, with whether the owner has the year's tax file for a taxable asset of that property). The coverage base is the files plus the properties without one, so a missing file lowers it. Tax files shows a banner and a dialog listing the missing files; creating them is opening the year again (`POST /tax/fiscal-years`).
- **Overview.** Two light tiles (portfolio: taxpayers, eligible properties, tax files; coverage with the overdue total, which opens the register on overdue files), what is coming up (instalment due dates from the files, declaration deadlines of the next year's campaigns) and the work list (overdue instalments, files without a notice or with lines to enter, files without an accounting post, missing files, declarations late or required), each opening the record that owns it.
- **Tax files.** Coverage card with a segmented bar, status tabs with counts, grouping chosen from a menu (remembered in the browser), search with the shared French search rules, filters in a drawer (taxpayer type, accounting post), paging over groups.
- **Register.** Five tiles (assessed, paid with the share collected, left to pay, overdue, not confirmed yet), three views of the same rows with matching totals, the currency once in the column headers, amounts and statuses in separate columns, "—" for unknown amounts. A post opens its files with the post kept as a removable filter chip (files without a post filtered client-side). A file's detail (paid by source, documents, why it is late, catch-up, owner note) opens in a drawer. Statements, receipts, expense links and the opening position import are under More actions; the export takes the rows shown.
- **Design system.** Two components added for these screens: `DsProgressBar` (segmented bar) and `DsAlert` (banner with an action). Row actions are icon buttons with a translated label, or icon and text for a main action.
- **Not yet** (next increments, tracked in the proposal): live updates over the existing SSE channel, work assignment (Assigned to me, Recently resolved), the declarations list with tabs per taxpayer type and paging, the individuals' yearly change check and returned declarations, notice verification beside the scan, and the instalments screen with the payment preview.

---

## 14. Events and jobs

New event types are bound to the `tax-events` stream in `configs/events/event_streams.json` and published through the outbox in the writing transaction.

| Event | Raised when | Consumers |
|---|---|---|
| `tax.payment.recorded` | A Payment Center tax payment is sent (per tax file), or a payment by the owner is recorded | Owner payment message (agency payments only) |
| `tax.account_statement.recorded` | A DGI account statement is recorded | None (tax tasks are recomputed from the records, §13.2) |
| `tax.account_statement.file_attached` | The file of a recorded statement is attached | None (the next sync closes the task) |
| `tax.account_statement.difference_resolved` | A statement row's difference is resolved | None (the next sync closes the task) |
| `tax.receipt.recorded` | A receipt is recorded | None yet |
| `tax.receipt.verified` | A receipt is verified, by an agent or by the DGI lookup | Owner receipt message |
| `tax.funding_plan.proposed`, `.approved`, `.rejected`, `.terminated` | Plan version transitions | None yet |
| `tax.installment.due` | The legacy sweep, for instalments without a tax file only | The legacy expense handler (§18) |

| River job | Schedule | Does |
|---|---|---|
| `tax_funding_plan_activation` | Daily 00:10 UTC (`TAX_FUNDING_PLAN_ACTIVATION_CRON`) | Activates approved plan versions whose start is reached |
| `tax_withholding_proof_requests` | Daily 08:00 UTC | Sends the official request for overdue withholding proofs |
| `tax_receipt_lookup` | On demand, queue `tax_receipts` | Reads a receipt from the DGI |
| `tax_installment_due` | Daily | Legacy sweep; skips instalments of a tax file |
| `tax_task_sync` | 5 s after a tax write or a sent tax payment, one job per agency per 10 s | Brings the agency's tax tasks in step (§13.2) |
| `tax_task_sync_all` | Daily 01:30 UTC (`TAX_TASK_SYNC_CRON`) | The same for every agency |

All jobs register on the process's single River job host.

---

## 15. API surface

Under `/api/v1`. Reads need `tax:view`, writes `tax:manage`; plan drafting needs `tax:plan_propose`. Actions use `PATCH` with an `action` field; responses are snake_case; errors are codes (`tax.*`, and `TAX_*` on the disbursement API) that the screens word.

| Area | Endpoints |
|---|---|
| Profiles and rules | `/tax/accounts`, `/tax/fiscal-profiles`, `/tax/taxable-assets`, `/tax/rules-catalog`, `/tax/rule-sets`, `/tax/authority`; fee preview `GET /tax/rule-sets/{id}/fee-preview`, forgone fees report `GET /tax/reports/declaration-fees` |
| Year and files | `POST /tax/fiscal-years`; `GET /tax/dossiers`, `GET/PATCH /tax/dossiers/{id}` (payments outside the Payment Center, `set_owner_note`); `GET /tax/obligations` (`payable=true` for Pay tax) |
| Notices | `POST /tax/notices`; `PATCH /tax/notices/{id}` (`complete_lines`, `set_accounting_post`, cancel) |
| Plans | `/tax/funding-plans`, `PATCH /tax/funding-plans/versions/{id}` (`release_reserve`, transitions) |
| Payments | `POST /disbursements` with `tax_allocations`; `PATCH /disbursements/{id}` (unchanged actions) |
| Statements | `POST/GET /tax/account-statements`, `GET/PATCH /tax/account-statements/{id}` (`record`, `attach_file`, `resolve_difference`) |
| Register | `GET /tax/register` (fiscal year, accounting post, owner, flag, search) |
| Declarations | `GET/POST /tax/property-declarations`, `GET/PATCH /tax/property-declarations/{id}` (`record_review`, `prepare`, `set_lease`, `mark_ready`, `record_approval`, `set_owner_approval`, `submit`, `acknowledge`, `set_statutory_due_date`, `notes`, `cancel`); `GET/POST /tax/declaration-campaigns` |
| Tasks | `GET /tasks` (`source`, `source_key_prefix`, `related_entity_type`, `related_entity_id`), `PATCH /tasks/{id}` (`set_time_spent`; complete and cancel refused on a sourced task) |
| Receipts | `POST/GET /tax/receipts`, `GET /tax/receipts/candidates`, `GET/PATCH/DELETE /tax/receipts/{id}` (`attach_file`, `verify`, `unverify`) |
| Withholding | `GET /leases/withholding-rule`; `/tax/withholding-proofs` |
| Owner portal | `GET /owners/me/tax/files`, `GET /owners/me/tax/receipts/{id}/file`, `/owners/me/tax/funding-plans` |

Agency screens live under Tax (`/property-tax/*`): tax files, account statements, receipts, withholding, declarations, taxpayers, reports. Uploads on these screens use the shared `FileDropZone` component and `fileUploadService`.

---

## 16. Security and privacy

- **Row-level security** on every tax table (P10), listed in the RLS inventory. Grants go to `app_user` and `app_readonly`.
- **Taxpayer numbers are encrypted** on the taxpayer profile and on the DGI account statement, by the application's field encryptor; reading a profile's number raises `tax.property_tax_account.number_accessed`. A renter's tax number is not encrypted: it is public (printed on invoices and receipts).
- **Permissions.** `tax:manage` was added so that writes are no longer gated by `tax:view`; there is no finer manager permission inside the tax area.
- **Outbound calls.** Only the receipt lookup calls outside, under the guards of §11.3, and only the link the receipt itself prints is sent. Production must be allowed to reach the host.
- **Personal data.** Samples of real notices, receipts and statements informed the design; none is copied into code, fixtures or documents. Test fixtures are invented.
- **Migrations** are runnable by `migration_role`, and each structural tax migration has a down/up test.

---

## 17. Decision log

Each decision with its reason. IDs are the proposal's (W: workshop, WH: withholding, PC: Payment Center, F: account statement, R: receipts, N: notices); "to confirm" marks a working decision taken while implementing.

| ID | Decision | Reason |
|---|---|---|
| — | The DGI notice is final; MAAGI's amounts are estimates | Unverified rules; an estimate must never look official |
| — | Country rules are an append-only, versioned catalog resolved into yearly snapshots | Rules change independently and often; history must stay reproducible |
| — | Notice amounts are stored as lines, not a JSON map | Lines can be queried, summed and reported per tax |
| — | Notices are entered as printed, with the authority's nature codes; unmapped codes are kept and flagged | The authority does not split notices by IRF and IPF; forcing a mapping would invent data |
| — | Classification is pre-filled from the owner's legal identity, changeable, and never blocks saving | It only feeds estimates |
| — | Instalments of a tax file draft no owner expense | Nothing is charged to an owner before the agency pays |
| W1 | A tax engagement covers declarations, assessment checks, payments, disputes, withholding and reporting | Product owner |
| W5 | One notice per taxable asset, so one tax file per asset | Matches the authority's practice, including one notice per co-ownership lot |
| W6, WH1, WH5 | A non-individual renter withholds and pays the authority itself; the agency never withholds | The law places the obligation on the renter |
| WH2 | One receipt and one certificate per instalment period | Product owner |
| WH3 | One official request, no reminders | Product owner |
| WH6 | A credit reduces the notice lines the withholding stands for (`credits_components`) | Several taxes appear on a notice; withholding is an advance on income tax only |
| — | Commission is on the full rent, withholding included | Correction by the product owner: the withheld part is rent settled for the owner |
| — | An SCI letting its own property is withheld at the individual rate | Product owner |
| W8, W9 | Plans are signed once a year; the frequency is the owner's choice | Product owner |
| — | Portal approval is the sign-off; no tolerance on amount changes | Any change needs the owner's approval again |
| — | Set-aside after commission and before advance recovery | Tax was deducted as an owner expense before; it keeps its priority |
| — | No separate bank account; the reserve is a ledger bucket | The money stays in the client account, ring-fenced |
| — | Year-end surplus is released to the owner, keeping back unpaid obligations and arrears (1e) | Product owner |
| — | Calendar months and a calendar fiscal year for deductions | Confirmed by the product owner |
| — | `spread_estimate` uses the notice once recorded | No estimate is stored; confirmed by the product owner |
| — | A plan belongs to an engagement | The agency may manage the tax of some of an owner's properties only |
| W10, PC1, PC3 | The agency may advance a shortfall at payment time, on the terms of other advances | Late penalties cost the owner more than an advance (built in P0.4c) |
| W11 | One payment can cover several owners, allocated per instalment | The agency pays many owners at one counter |
| PC2 | Partial payment of an instalment is allowed | The authority accepts it |
| PC4 | The authority's receipt is the proof; MAAGI issues none of its own | Product owner |
| PC5 | One payment per accounting post | Payments are made in person at each post |
| PC6 | Instalments ordered by due date, arrears included and ticked by default | An arrear can be deferred by agreement, so the agency may untick it |
| PC7 | The owner is told when the tax is paid, and again with the receipt | Product owner |
| — | A payment to the authority is always on owners' behalf: a new tax payment must name its instalments | Guessing whose tax a payment is would be wrong; no agency-borne leg for new payments |
| — | Accounting posts are learnt from notices; the post belongs to the notice | Posts are not published; one taxpayer can be assessed at two posts |
| — | Past instalments paid through owner expenses were copied as payment rows | Accepted by the product owner, so amounts already paid keep counting |
| F1 | A statement row without a tax file creates the past-year file | Arrears would otherwise be invisible |
| F2 | The authority's extra paid amount becomes an opening payment, later replaced by a receipt, owner payment or credit | Gives the migration an opening position without counting twice |
| F3 | Penalties are instalments, relief a credit, transfers stay on the row | The use of transfers is not known yet |
| F4 | A mobile payment in progress is a payment "in progress", counted once confirmed | The operator has not confirmed it |
| F5 | An owner's direct payment leaves the reserve untouched until year end | The year-end release handles it |
| F6 | An owner's payment counts at once, "receipt missing" until the receipt is in | Product owner |
| F7 | One account number per taxpayer; an SCI is its own taxpayer | Product owner |
| F8 | The authority's extra paid amount is matched to withholding awaiting proof first (to confirm) | A renter's withholding appears on the owner's statement |
| — | The statement file is a soft requirement | Hard-blocking stalls agents with paper only and invites junk uploads |
| — | The statement's account number is encrypted and checked against the profile | Same protection as the profile's number |
| R1 | A receipt is its own record linked to payments | One receipt covers several notices and owners |
| R2 | One receipt per payment | A payment split at the post is two payments |
| R3 | The receipt file is required to verify, not to record | Same reasoning as the statement file |
| R4 | Receipt lines need not add up | A receipt can pay something MAAGI does not know |
| R5 | Tax goes in a separate statement section; the balance to remit is unchanged | The money left the balance when set aside |
| R6 | The portal shows a receipt only once verified | Product owner |
| R7 | Two owner messages: on payment and with the receipt | The owner knows at once; the proof follows |
| R8 | Reading receipts from the DGI is optional, in the background, with typing as the fallback | Dependency on the authority's site, the network and latency |
| N1 | An SCI is a company for the authority; instalment terms are set per notice (P0.2e) | Some company notices carry individual terms |
| N2 | No mobile money payment yet; one would come with a receipt | Product owner |
| N3 | A missed instalment's catch-up spreads evenly over the coming dates (P0.4g) | Product owner |
| — | The owner's annual tax statement has its own document type | It was the system default for `statement`, so agencies without a template received it as their owner statement |
| — | No city is ever defaulted in templates or assemblers | A wrong city on a legal document is worse than none |
| RG1 | The register has one row per tax file, not per property | A property can carry several notices (co-ownership lots, supplementary assessments) |
| RG2 | A receipt task is due 14 days after the payment | Time to fetch the receipt at the post; the tasks' reminder sweep then nudges |
| RG3 | Tax tasks start unassigned, in the agency's queue | No default assignee setting yet |
| RG4 | A difference is resolved with an outcome and an optional note | The register can count differences by outcome |
| RG5 | The register exports to `.xlsx` | A CSV needs a different separator in French Excel |
| — | Tax tasks are recomputed from the records, not driven by events | Owner payments and receipt removals raise no event; a recomputation also repairs a missed sync |
| — | The register shows last year's notice for the same asset instead of an estimate | No estimate is stored, and the agency's sheet compares with last year |
| WH-d2 | A Part 3 line of a DGI statement flags the matching withholding proof; it does not verify it or create a credit | Product owner: keep the WH-d rule, let each agency decide what the DGI's line is worth |
| — | A downloaded statement is read into a draft the agent reviews, never recorded automatically | The reader may misplace a column; the agent checks the grid against the file |
| — | Part 2 lines write dated payments only within what the DGI shows paid beyond what MAAGI holds | A statement never makes MAAGI count more than the DGI's paid amount |
| — | A row that does not add up is kept as printed, with a difference | The DGI's own figures can disagree; overwriting would hide it |
| — | A sourced task is closed by its source only | The record decides when the work is done; a task closed by hand would hide a missing document |
| RG7 | The owner's tax report goes to every owner under management, quarterly, twice a year for companies, not charged (P0.5c) | Product owner |
| RG8 | Côte d'Ivoire's certificate is the tax compliance certificate (attestation de régularité de situation fiscale), issued by the DGI, valid to 31 December of its year, blocked by unpaid tax (P0.5b) | Product owner; public service procedure |
| RG9 | Expanded tax service prices start at zero and the agency sets its own (P0.5e) | Product owner |

---

## 18. Legacy path and retirement

The old record model still holds data that has no tax file:

- `tax.tax_accounts`, `tax.property_assessments`, `tax.tax_exemptions`: the old per-property model, to be exported and dropped (P2.4), with its XOF defaults.

P0.4e retired the old instalment → expense path (production is to be re-imported, so no old data depends on it):

- the daily `tax_installment_due` sweep is removed, with its SECURITY DEFINER function `tax.list_pending_installments_due_within` (`20261227065057`); a run queued before the deploy completes as a no-op (`RetiredInstallmentDueJobArgs`), and the tax River queue is now declared by `TaxQueueJobConfig`;
- the financial handler that drafted an owner property-tax expense on `tax.installment.due` is removed, and so is the reverse handler that recorded a paid expense of source `tax` as the instalment's payment;
- property tax the agency paid through owner expenses is linked to the tax files by the agency (§13.11).

The `tax_records` import is replaced by the opening position import, which lands on the tax files (§13.12). The event type `tax.installment.due` stays bound to its stream, for reminders.

---

## 19. Known gaps and follow-ups

| Gap | Where it goes |
|---|---|
| The opening position import's format may change when the agency's revised sheet arrives; the CSV import stays the fallback to reading the notices (P1.0) | P0.4e follow-up |
| Receipt records created from Part 2 lines (the payment carries the number; the statement is its proof) | Later |
| Reading notices, receipts without QR code and account statements from their scans | P1.0 |
| Impact engine, disputes | P1.2, P2.2 |
| The printed declaration form as a PDF, laid out on the official form (needs a copy from the agency) | P1.3b |
| Declaration reminders at the agency's lead times; the owner annual statement and owner portal; supplementary declarations raised from events; e-filing | P1.3c, P1.3d, P1.2, roadmap |
| Tax shortfall advances paid from trust cash (built agency-funded only, the default; trust funding would double the client-cash leg the payment already posts) | Not scheduled |
| Plan frequencies other than monthly, funding requests, owner shortfall notification, SMS or WhatsApp plan approval | Not scheduled |
| WhatsApp templates `tax_payment_notice` and `tax_receipt_notice` need approval once a real provider is chosen (only the mock exists) | Operations |
| A message left in `sending` after a crash is not retried | As for payout notices |
| Receipt lookup: no PDF rasteriser (a vector QR code or a non-JPEG scan gives no link); a number typed earlier at the same post ends `duplicate_number`; a receipt recorded with payments ticked is not looked up; a file is matched on its first notice's article number only | Later |
| Open drafts' reserve parts are counted by Pay tax, not on the owner Funds tab | Later |
| Accounting post list: Côte d'Ivoire's pack lists none; posts typed on notices are not yet collected into a list | Later |
| Taxpayer picker on statements loads the first 500 profiles (`GET /tax/accounts` has no search) | Later |
| The generic statement prints table amounts without decimals; correct for XOF, not for a currency with cents | Later |
| All Côte d'Ivoire rule sets are unverified; a local tax specialist must validate rates, bases, calendars and the fee method | Product owner |

---

## 20. File reference

| Area | Files |
|---|---|
| Domain | `internal/modules/tax/domain/` — `annual_dossier.go`, `rule_set.go`, `rules_catalog.go`, `rule_calendar.go`, `taxpayer_categories.go`, `rate_category.go`, `notice_nature_codes.go`, `tax_estimate.go`, `funding_plan.go`, `funding_plan_set_aside.go`, `tax_payment_allocation.go`, `dgi_account_statement.go`, `tax_receipt.go`, `receipt_lookup.go`, `rent_withholding.go`, `withholding_proof.go`, `tax_credit.go`, `tax_authority.go`, `owner_portal.go` |
| Services | `internal/modules/tax/application/services/` — `fiscal_service.go`, `dossier_service.go`, `dossier_payment_funding.go`, `funding_plan_service.go`, `funding_plan_reserve.go`, `tax_set_aside_service.go`, `tax_payment_allocation_service.go`, `tax_payment_record_service.go`, `dgi_statement_service.go`, `tax_receipt_service.go`, `tax_receipt_lookup_service.go`, `withholding_proof_service.go`, `withholding_proof_requests.go`, `owner_tax_portal_service.go`, `owner_tax_notice_service.go`, `tax_statement_service.go` |
| Country pack | `internal/modules/tax/infrastructure/countrypack/` (`receipt_lookup_ci.go`, `statement_reading_ci.go`, `certificates_ci.go`); `configs/reference/country_profiles.json`; `cmd/tax-country-rules` |
| Receipt reading | `internal/modules/tax/infrastructure/receiptreading/` — `qr.go`, `pdf.go`, `fetcher.go` |
| Jobs and handlers | `internal/modules/tax/infrastructure/jobs/`, `internal/modules/tax/infrastructure/events/` |
| Routes and handlers | `internal/modules/tax/presentation/routes/tax_routes.go`, `internal/modules/tax/presentation/handlers/` |
| Financial side | `internal/modules/financial/application/services/` — `invoice_ledger_poster_tax_set_aside.go`, `disbursement_tax_allocations.go`, `disbursement_tax_authority.go` |
| Wiring | `cmd/api/bootstrap/modules/` — `tax.go`, `tax_set_aside_wiring.go`, `tax_payment_allocation_wiring.go`, `tax_authority_post_wiring.go`, `property_tax_statement_wiring.go`, `owner_tax_identity_wiring.go`, `owner_tax_notice_wiring.go`, `tax_receipt_lookup_wiring.go`, `tax_files_wiring.go` |
| Migrations | `internal/infrastructure/database/migrations/`, from `20261214001632_tax_fiscal_profiles_and_rule_sets.sql` to `20261228044944_tax_dossier_opening_position.sql`; rules deliveries are the `*_tax_rules_ci_*` files |
| Templates | `configs/reference/document_templates.json` (Default Owner Statement v3, Tax Statement as `tax_statement`); agency templates under `docs/proposals/agency/templates/` |
| Frontend | `frontend/maagi-ui/src/features/property-tax/`; Pay tax in the Payment Center; owner portal Tax Center; `src/shared/components/ui/FileDropZone.vue`, `src/services/fileUploadService.ts` |
| Register and tasks | `internal/modules/tax/application/services/tax_register_service.go`, `tax_task_service.go`; `infrastructure/sqlc/queries/tax_register.sql`, `tax_tasks.sql`; `infrastructure/jobs/tax_task_sync_worker.go`; `presentation/routes/tax_task_sync_middleware.go`; tasks module `domain/task_source.go`, `application/services/sourced_task_sync.go`; wiring `cmd/api/bootstrap/modules/tax_task_wiring.go`; screens `TaxRegisterView.vue`, `TaxFileFollowUp.vue`, `ResolveDifferenceDialog.vue`, `features/home/utils/taskDisplay.ts` |
| Live tests | `frontend/maagi-ui/tests/e2e/live/` — `tax-files`, `tax-fiscal-profile`, `tax-pay-from-reserve`, `tax-statements`, `tax-receipts`, `tax-withholding`, `tax-declarations`, `tax-record-authority`, `tax-register`, `tax-statement-read`, `tax-documents`, `tax-documents-owner`, `tax-owner-report`, `tax-services`, `tax-catch-up`, `tax-pay-advance`, `tax-notice-instalment-terms`, `tax-expense-links`; API smoke `scripts/ops/smoke-e2e-tax-register.sh` |
