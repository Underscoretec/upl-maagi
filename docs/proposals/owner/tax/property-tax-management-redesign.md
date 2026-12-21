# Property Tax Management Redesign

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.25 | 2026-12-20 | Correction from the product owner: the agency's commission is on the full rent (100%), not on the money received; the withheld part counts as rent settled for the owner, and the commission on it is taken from the cash received (§6.2 part 4). §6.4 notes from a second DGI account statement: many fiscal years on one statement (arrears back to past years), rotated and multi-page scans, and mobile payments "in progress" that count only once confirmed. |
| 0.24 | 2026-12-20 | Coverage check against the product owner's list (§3.3): new generic `other` tax component; property classification gains occupancy (rented, owner-occupied, vacant, mixed) and the land regime (taxable, exempt, special); rates and bases per classification, with five base kinds following the 2026 fiscal annex; the four amounts (estimated, assessed, outstanding, disputed) per tax file and line, the assessment alone driving payments. New increment P0.2c. |
| 0.23 | 2026-12-20 | WH1–WH6 answered (§6.2): every non-individual renter may withhold; one receipt and one certificate per instalment period; no reminders, a single official request then status updates only; for individual renters the agency pays the DGI under the tax engagement; the credit reduces the notice lines the withholding stands for (pack `credits_components`). New §6.4: DGI documents (tax notice, payment receipt, DGI account statement, withholding proofs) uploaded one by one or in batches and read automatically with the shared OCR service, reviewed, then applied; the preferred path for the 2026 history. New increment P1.0 (DOC-a to DOC-d). |
| 0.22 | 2026-12-19 | Withholding corrected against a public Côte d'Ivoire calculator (verified 2026-11-08, CGI art. 168 et seq., form D-111/RL): the rate depends on the **owner** (12% individual, 15% company), so the notice line, commission base and credit are computed per owner share. Withholders are company renters (any tax regime), embassies and international organisations, not a lease type: eligibility follows the renter, the lease-type filter becomes optional in the pack, and lease type is derived from the unit's type instead of a new import column. New questions WH5 (agency as intermediary) and WH6 (which owner tax the credit reduces). |
| 0.21 | 2026-12-19 | Renter withholding at source designed (§6.2): pack entry `withholding.rent_at_source`, lease opt-in with dates (form and imports), `rent_withholding` line on the rent notice, commission on the net, proof requests due by the owner's instalment dates, official request letter, verified proof becomes a credit on the owner's tax file. P1.1 rewritten in four increments; WH1–WH4 to confirm. |
| 0.20 | 2026-12-19 | Workshop questions W1–W16 answered by the product owner (§9.2). Renter withholding is reversed: a company renter on a commercial lease withholds 12% of the rent and pays the DGI itself, and the agency collects proof (receipt and certificate) by the owner's instalment dates; commission is on the money received. To design next (§6.2, P1.1 promoted). New: the DGI account statement and arrears deferral plans (W13), the notice's tax payment centre (W4). |
| 0.19 | 2026-12-19 | P0.2b done (API 1.59.0): per-country delivery through `cmd/tax-country-rules` (resolve, write the rule sets back into the reference pack, generate the merge migration from the reused statements); the stored-equals-resolver guard runs over every country, in unit and integration tests; taxes and supplementary triggers are named per language from the pack; the screens' last Côte d'Ivoire labels (tax names, sector deadlines) are gone. |
| 0.18 | 2026-12-19 | P0.2b: currency and country from the agency's country (API 1.58.0): tax files in the country's currency from its pack, accounts in the agency's country (no CI default in the services, the domain or the tax record import), report and statement totals in the agency's currency; the hardcoded Côte d'Ivoire city list is gone from the account form, the account list filter and the import mapper (a city code saved as the jurisdiction hid the account, like the old record form's tax centre). Deferred to P2.4: the old module's persistence still defaults an empty currency to XOF (repository helpers and column defaults). |
| 0.17 | 2026-12-19 | P0.2b: tax authority done (API 1.57.0): pack key `tax.authority` (name, short name, identifier label and example, tax centres and accounting posts, source), served by `GET /tax/authority`; `dgi_fiscal_reference` and `dgi_reference` renamed to `authority_*` (columns and API); neutral notice title and estimate note code; the old record form lists the pack's tax centres, files the chosen centre on the declaration and no longer sends a tax centre as the jurisdiction. The Abidjan tax centre list is a starting list to verify. |
| 0.16 | 2026-12-19 | P0.2b in progress (branch `feat/tax-country-pack`): notice lines done (API 1.55.0); taxpayer categories done (API 1.56.0): catalog entry `taxpayer.categories` with legal identities, a default per legal identity, subcategories, declaration and instalment categories, a rate category per asset holding and a default holding; the database checks are dropped and `dge_dme_sector` is `taxpayer_subcategory`; the estimate loops over the year's taxes. §3.2 part 2 records the shape. |
| 0.15 | 2026-12-19 | Country abstraction (§3.2, increment P0.2b, before P0.3 step 3): taxes are the rule set's components and a notice is a set of lines (`tax.tax_notice_lines`); taxpayer categories and their mappings come from the pack; authority name, identifier label and tax centres from the pack; currency from the country; per-country delivery and guard test. Decided: notice lines rather than a JSON map. |
| 0.14 | 2026-12-19 | P0.3 part A implemented (branch `feat/tax-funding-plans`, API 1.54.0): funding plans with versions and owner portal sign-off, and the owner tax reserve in the ledger (read side and posting primitive). Not yet: deductions hooked into rent allocation and payouts (step 3), funding requests, approval by SMS or WhatsApp link, owner notification on proposal, a daily job activating approved versions that start later. |
| 0.13 | 2026-12-19 | P0.2 backend implemented (branch `feat/tax-dossiers`): fiscal years, yearly tax files, DGI notices recorded as assessments and their instalments, opening a year from the active tax engagements (missing taxpayer profiles and parcels created), arrears carried forward, overdue read from the due date. Deferred with their increment: the new events (P1.2, their first consumer), a notice covering several assets (W5), linking previously imported records (§8 steps 3 to 5, with the import re-pointed) and the screens (next on this branch). Instalments of a tax file no longer draft an owner expense: the product owner decided (2026-12-19) that nothing is charged to an owner automatically when nothing was received or taken; they show on the tax file and are paid when the agency pays them. |
| 0.12 | 2026-12-19 | Product owner decisions on declarations: the agency prepares and files every declaration on the owner's behalf; every property gets a yearly fiscal review, and an individual owner's unchanged property needs no filing (W2 answered). The increment order of §10 is confirmed: P0.2 next, declarations in P1.3. Today's Declarations screen is a yearly tax record with instalment payments, not the P1.3 workflow. Open: whether the owner sees a declaration before it is filed (D1). P0.1 screens: taxpayer profile card, agency fee setting, declaration fees report (paged, searchable, inactive owners hidden by default, deleted owners left out) and tax rates. |
| 0.11 | 2026-12-17 | Classification and rates drive estimates only; the DGI notice is final, and a missing or inconsistent estimate input never blocks saving (§3.0). The suggested or confirmed classification concept is removed: the classification is pre-filled from the owner's legal identity and the agency can change it. Joint tenancy (indivision) is a legal entity like a company. The DGE/DME sector is optional (the general company deadline applies without it) and the property asset holding is never required at save. |
| 0.10 | 2026-12-14 | Country rules become a versioned fiscal rules catalog: individually versioned, fiscal-year-effective entries (rates, fee scale, calendar, withholding, supplementary triggers), where a change is a new entry that supersedes the old one. Yearly rule sets are resolved snapshots of the catalog and record which entry each rule came from. Worked example: TVHA moved from 2% on the rental value (2025) to 0.2% on the market value (2026 fiscal annex). Every amount MAAGI computes is an estimate with its basis; the DGI notice is final (§1, §3.1). The migration merges the pack with reusable, idempotent statements (catalog entries are appended and never modified, rule sets upserted per fiscal year, context merged), and §3.1 says how to ship a rule change. |
| 0.9 | 2026-12-14 | Legal identity is separated from fiscal classification. The owner's legal identity (natural person or legal entity) only suggests a taxpayer classification, recorded as `derived_from_owner` until confirmed; the classification on the fiscal profile decides the rate. New property fiscal classification (`personal` or `enterprise` asset) resolves, with the classification, to a rate category. Individual enterprise rates decided: 4% IRF and 11% IPF, same as companies (§3, §9). |
| 0.8 | 2026-12-14 | P0.1 implemented and extended. The agency can charge the declaration fee at the scale, at a discount or not at all (the decree scale is a cap), with an optional per-owner override, and the agency sees what it forgoes per fiscal year (§5.4). Rates are stored per category and taxpayer type in basis points (§3.1). Every fiscal profile version after the first records why and who. The calendar is a yearly template with a concrete-date snapshot per fiscal year, confirmed by the DGI communiqué of 27 October 2023: statutory dates are separate from the agency's internal targets, and a supplementary declaration has no rolling statutory deadline (§3.1, §5.5, §6.1). Taxpayer classification: `individual_enterprise` and the DGE/DME sector; the taxpayer type comes from the owner record (§3). Declaration model: one declaration per parcel covering IRF, IPF and TVHA, kinds and workflow statuses revised, "nil-change" replaced by an annual review outcome (§3, §10 P1.3). |
| 0.7 | 2026-12-13 | Ownership transfer during the year (CGI articles 154, 157, 164, 177, 179 bis): the 1 January owner owes the whole year; the dossier keeps current owner, 1 January taxpayer, registered taxpayer and funding party separate and does not change taxpayer on a sale; mutation status tracked (§5.6). |
| 0.6 | 2026-12-13 | Product owner decisions: year-end surplus is released to the owner; if the owner refuses a plan the agency negotiates, then either continues with an approved plan or ends the tax mandate; a change during the year affects next year's tax, not the current year's (worked example rewritten, §5.3). |
| 0.5 | 2026-12-13 | Owners without portal access approve through a link sent by SMS or WhatsApp. Supplementary declaration triggers from CGI article 177 and the general declaration calendar added; each declaration task has an internal deadline (default 30 days, agency setting) and a separate statutory deadline (§5.5). |
| 0.4 | 2026-12-13 | Product owner decisions: the declaration fee is calculated per slice (tiered); there is no tolerance, so any change to the set-aside amount needs the owner's re-approval, and the agency is notified to request it. |
| 0.3 | 2026-12-13 | Fee scale checked against the official text of decree 2024-1115, article 9: brackets and rates confirmed; fees are excluding VAT plus VAT, paid by the owner, on the annual rental value used as the property-tax base. The decree does not say whether a rate applies to the whole value or per slice; both methods are supported, with the Côte d'Ivoire setting to be confirmed (§5.4). |
| 0.2 | 2026-12-13 | Product owner answers: portal approval is the sign-off (no signed document); tax set-aside comes before advance recovery; no separate bank account for the reserve; property and lease changes require a supplementary declaration; the fee scale applies the whole bracket, with a worked example (§5.4). All tax figures MAAGI computes are projections; the tax authority's notice is the final amount. |
| 0.1 | 2026-12-13 | First draft. Maps the product owner's reference proposal (Côte d'Ivoire, December 2026) onto the codebase, and adds two requirements: an owner-approved tax deduction plan, and the tax impact of lease and property events. |

> **Status: in progress.** P0.0, P0.1 and P0.2 (with its screens) are shipped; P0.3 part A is implemented; P0.2b (country abstraction, §3.2) is implemented (see §10). The rest is design. Rates, deadlines and legal readings come from preliminary research, not verified law. A local tax specialist must validate them before any rule is marked verified.
>
> **Supersedes:** `OWNER_TAX_CENTER_PRODUCT_DECISION.md` (owner Tax Center, 2025-01-31), `docs/design/tax-module-design.md` (generic multi-country design), `docs/implementation/property-tax-vs-tax-module.md` (stale comparison) and `docs/implementation/frontend/implementation/property-tax.md`. Those stay as history.

---

## 1. Summary

**Today.** The tax module is an impôt foncier tracker. Its data comes mostly from the `tax_records` import, which creates a declaration, four quarterly installments and monthly payments per owner and year (`internal/modules/import/infrastructure/processors/tax_record_import_processing.go:356-421`). An owner has one registration per country (`PropertyTaxAccount`, `internal/modules/tax/domain/property_tax_account.go:31`). A daily River job marks installments due and the financial module turns each due installment into an owner property-tax expense. There is no fiscal year, no official assessment as a distinct record, no funding, no withholding balance and no link to leases. Several screens are stubs.

**Target.** The **annual tax dossier** is the central concept: one record per owner, taxable asset and fiscal year. It answers six questions: who is responsible (mandate), what was declared, what the authority assessed, what is owed now, what money is set aside to pay it, and what proof of payment exists. Around it:

- a versioned country fiscal rules catalog (rates, calendars, fee scales) in the L1 country pack, each entry effective-dated by fiscal year and marked verified or not, resolved into yearly rule sets (§3.1). **Every amount MAAGI computes from it is an estimate; the tax authority's (DGI) notice is final;**
- an **owner-approved deduction plan** that lets the agency set money aside from collected rent into a per-owner tax reserve (requirement a, §4);
- an **impact engine** that re-estimates the year's tax when a lease or property changes, flags a likely supplementary declaration and proposes a plan change (requirement b, §5);
- payment through the existing Payment Center, never a separate payment path.

**Regulatory caveat.** The reference proposal cites the CGI (articles 168-179), DGI doctrine and decree 2024-1115. Its figures (12% / 15% withholding, the fee scale, the installment calendar) are unverified. In MAAGI every rule set carries a verification status, and an unverified rule set cannot drive deductions, fees or reminders. Estimates never replace official assessments.

## 2. What we keep, reshape and retire

| Piece | Decision | Reason | Code |
|---|---|---|---|
| `PropertyTaxAccount` (owner registration: NCC encrypted, tax center, accounting post, country) | **Keep, reshape** into `TaxpayerProfile` | Right grain (owner × country), already encrypted and imported | `tax/domain/property_tax_account.go:31-55` |
| `TaxAccountManagementPeriod` (who managed the account when) | **Keep** as mandate history until engagements cover it, then derive from engagements | History must not be lost | `tax/domain/tax_account_management_period.go` |
| `TaxDeclaration` | **Reshape**: attach to a dossier; add kind (initial, annual, supplementary), review outcome, evidence, approval | Fields fit; missing dossier link | `tax/domain/tax_entities.go:147-178` |
| `TaxInstallment` (Q1-Q4) | **Reshape** into `TaxObligation` lines generated from an assessment and the country calendar | Today always 4 × 25%, created from the import total (`consolidated_tax_installments.go:13`), not from an assessment | `tax_entities.go:89-119` |
| `TaxPayment` | **Reshape** into `TaxPaymentAllocation` linked to a Payment Center disbursement | A payment must be a real outflow with a receipt, allocated to obligations | `tax_entities.go:12` |
| `TaxNotice` | **Reshape** into `TaxAssessment` (official notice) | Notices are the assessment source | `tax_entities.go:208` |
| `TaxLegalProceeding` | **Keep, rename in UI** to dispute / enforcement; extend into `TaxDispute` | Backend is real; FE modal is a stub | `tax_entities.go:263` |
| Old model `TaxAccount` / `PropertyTaxAssessment` / `TaxExemption` (`tax.tax_accounts`, `tax.property_assessments`) | **Retire** | Per-property account with no NCC; not usable for CI; nothing in the import writes it | `tax/domain/consolidated_tax_account.go:12,68,696` |
| Daily `MarkInstallmentsDue` River job | **Fix now, then replace** by the obligation calendar job | **Bug:** installments FK `tax.property_tax_accounts` (`baseline_schema.sql:25875`) but the job loads the account from `tax.tax_accounts` (`consolidated_tax_installments.go:163` → `consolidated_tax_store.go:204` → `tax.get_tax_account_by_id`, `sqlc/queries/tax_account.sql:89-93`). The lookup fails, `acct` is nil (`:193`), so `tax.installment.due` carries no tenant, owner or property | `tax/infrastructure/jobs/installment_due_worker.go` |
| `CreatePropertyTaxAssessment` endpoint | **Retire** | Reads the old `tax.tax_accounts` (`consolidated_tax_accounts.go:138`) | `tax_routes.go:141` |
| `tax.installment.due` → owner property-tax expense | **Reshape** | Expense creation should come from a funded, approved payment, not from a due date. Today it creates an expense with no owner when the event is empty (see bug) | `financial/infrastructure/events/tax_installment_due_expense_handler.go:86-149` |
| Tax engagement + yearly fixed fee | **Keep** as the tax mandate; extend scope fields | Engagements already model agency × property × service | `engagement/domain/engagement_type.go:15`, `engagement_tax_fee.go:19` |
| Owner statement tax withholding (`TaxRate`, default 0) | **Reshape**: the statement shows lines produced by the deduction plan and statutory withholding; no rate on the statement | A flat rate on net amount is not a tax rule | `owner/domain/financial.go:490-493`, `owner_statement_service.go:127` |
| Owner `tax_management` preference (owner / agency / exempt) | **Keep** as a default only; the mandate decides | Coarse but useful for import | `owner/domain/entities.go:205-207` |
| Disbursement payee `tax_authority`, funding source `tax_withheld` | **Keep**, add funding source `tax_reserve` | Payment Center is the payment path | `financial/domain/disbursement.go:19`, `disbursement_funding.go:15` |
| Country tax config from L1 (`config.country_profiles.tax`, skips `_needs_review`) | **Reshape**: version by fiscal year with effective dates and per-rule verification | Today one undated blob; CI values are placeholders | `tax/infrastructure/repositories/country_tax_config_l1_reader.go`, `tax/domain/country_config.go:13` |
| `tax_records` import | **Keep** as the history source; re-point to dossiers (§8) | Real agency data | `import/.../tax_record_import_processor.go` |
| FE `/property-tax/*` (13 routes, `router/index.ts:1544-1664`) | **Reshape** into seven tabs (§7) | Several views are fakes | `features/property-tax/` |
| FE stubs: notices (mock data, `CreateTaxNoticeView.vue:340,417`, `TaxNoticeDetailView.vue:381,527`), legal proceeding modal (`NewLegalProceedingModal.vue:253-273`) | **Retire** | Show invented data | — |
| FE `propertyTaxApi.ts`: 22 calls to `/property-taxes/*` | **Retire** | Endpoints do not exist (e.g. `propertyTaxApi.ts:459,527,547,651,664`) | — |
| Permission | **Add** `tax:manage` (writes) and `tax:plan_propose`; keep `tax:view` | Writes are gated on `tax:view` only (`tax_routes.go:96`; `BACKLOG.md:81`) | `configs/reference/permissions.json:1276` |

## 3. Target model mapped onto the codebase

All tables live in the `tax` schema with `tenant_id`, `FORCE ROW LEVEL SECURITY` and `app.current_tenant()` policies. Repositories are sqlc/pgx. Money is minor units with currency.

| Entity | New or evolved | Content | Notes |
|---|---|---|---|
| **TaxpayerProfile** | Evolve `tax.property_tax_accounts` | NCC (encrypted), taxpayer type, regime, tax center, accounting post, certificates, documents, optional declaration fee override | One per owner × country. Required when a tax mandate is activated, not when an owner is created. **Classification:** `individual`, `individual_enterprise`, `legal_entity`, `large_enterprise` (DGE), `medium_enterprise` (DME); a DGE or DME taxpayer can also have a sector (`industrial`, `commercial`, `services`) that picks its deadline (optional: the general company deadline applies without it). The classification is the taxpayer's own, never the agency's. It is pre-filled from the owner record (individual → individual; company, trust, partnership, joint tenancy → legal entity) and the agency can change it; it only feeds estimates |
| **PropertyFiscalProfile** | New `tax.property_fiscal_profiles` | DGI fiscal reference, land title, cadastral refs, land/built area, completion date, built/undeveloped, use (residential, commercial, mixed), exemptions | Effective-dated rows: a change of use creates a new row, not an update |
| **TaxableAsset** | New `tax.taxable_assets` | What the authority taxes: a parcel, a building or a unit. Links to one or more MAAGI properties/units | A notice can cover several MAAGI units, or one unit can be part of a larger asset |
| **TaxMandate** | **Reuse** `engagement.engagements` with `engagement_type = tax` | Add scope flags (declarations, assessment checks, payments, disputes, withholding, reporting), funding authority, fee rule ref, termination handling | No new table. `TaxAccountManagementPeriod` is derived from engagement dates after migration. Rental-only scenarios use the rental engagement plus statutory withholding |
| **FiscalYear** | New `tax.fiscal_years` | Country, year, rule-set version, status (`open`, `closing`, `closed`) | One per tenant × country × year |
| **AnnualTaxDossier** | New `tax.annual_dossiers` | 1 January taxpayer + taxable asset + fiscal year; current owner, registered taxpayer and funding party (§5.6); mutation status; mandate ref; status; estimated / assessed / paid / credited / outstanding / disputed totals (computed); carried-forward arrears; impact notes | Unique (tenant, 1 January taxpayer, asset, year). The taxpayer never changes during the year. The tax dossier screen reads this |
| **TaxDeclaration** | Evolve `tax.tax_declarations` | Add `dossier_id`. **One declaration per parcel covers IRF, IPF and TVHA where applicable, never three filings.** Kinds: `initial` (new acquisition), `annual` (companies and legal entities), `supplementary` (property modification, rental value change, usage change, sale or change of taxpayer). Unchanged individual property has a fiscal review with outcome `annual_review_only` ("No filing required"), not a filing. Status: `fiscal_review_scheduled` → `declaration_required` or `no_filing_required` (the review outcome is recorded) → `in_preparation` → `awaiting_approval` → `ready_for_submission` → `submitted` → `acknowledged`. Each declaration keeps effective date, discovery date, target fiscal year, statutory deadline, internal target, submission date and acknowledgement, plus trigger, approval and evidence files | Keep `amendment_of`. The next fiscal year's dossier is created before the current year closes |
| **TaxAssessment** | Evolve `tax.tax_notices` into assessments | Official amount per tax category (IRF, IPF, TVHA, penalties), notice number, date, document, covered assets | Only an assessment creates obligations. Estimates live on the dossier, never here |
| **TaxObligation** | Evolve `tax.tax_installments` | Due line: amount, due date from the country calendar, category, status (`pending`, `due`, `paid`, `overdue`, `partial`, `cancelled`), source assessment | Individuals: 4 × 25%; legal entities: 2 × 50% (unverified) |
| **TaxWithholding** | New `tax.withholdings` | Per collected rent: base, rule ref, expected, retained, remitted, officially credited | Tracks "retained but not remitted" separately. Retaining is not paying |
| **TaxCredit** | New `tax.credits` | Recognised credit (withholding credited by DGI, overpayment, relief) with evidence and verification | Reduces outstanding only once verified |
| **TaxFundingPlan** | New `tax.funding_plans` (+ `funding_plan_versions`) | The owner-approved deduction plan (§4) | Requirement a |
| **TaxFundingRequest** | New `tax.funding_requests` | Request to an owner for money not covered by the reserve | Notified to the owner portal |
| **TaxPaymentAllocation** | Evolve `tax.tax_payments` | Links a Payment Center disbursement (`payee_type = tax_authority`) or a verified direct owner payment to obligations | Direct owner payments reduce liability, never agency cash |
| **TaxDispute** | Evolve `tax.tax_legal_proceedings` | Contest, relief request, enforcement; disputed amount; outcome | Disputed amount shown apart from outstanding |
| **TaxReconciliation** | New `tax.reconciliations` | Year-end check: obligations vs allocations vs credits vs reserve; open items carried forward | Closes the dossier |
| **TaxImpactAssessment** | New `tax.impact_assessments` | Output of the impact engine (§5) | Requirement b |

### 3.0 Legal identity, fiscal profile and property classification

**Principle.** Classification and rates drive **estimates only**; the DGI notice is final. A missing or inconsistent estimate input therefore never blocks saving: the data is saved as entered and the estimate says what is missing or inconsistent (it answers with an error code and never guesses). The one guard kept at save is the legal identity: a legal entity cannot be classified as an individual or an individual enterprise.

The rate does not follow from who the owner is in law. Three things are kept apart:

1. **Legal identity** (the owner record, unchanged): a natural person or a legal entity (company, trust, partnership, and joint tenancy, which the owner model treats like a company with a required representative).
2. **Fiscal profile** (the TaxpayerProfile): NCC, tax regime and the **taxpayer classification** (`individual`, `individual_enterprise`, `legal_entity`, `large_enterprise`, `medium_enterprise`, with the DGE/DME sector). The classification is what an estimate uses. It is pre-filled when the profile is created from the legal identity (natural person → individual; company, trust, partnership, joint tenancy → legal entity; empty only for an owner with no type) and the agency can change it (for example individual → individual enterprise, or legal entity → large or medium enterprise). There is no confirmation step on top of data we already have. A natural person can be classified as an individual enterprise (it has no separate legal personality); a legal entity, joint tenancy included, cannot be an individual or an individual enterprise. The DGE/DME sector is optional: it picks the declaration deadline, and without it the general company deadline (15 January) applies.
3. **Property fiscal classification** (`asset_holding` on each fiscal profile version, versioned with its change reason): `personal` or `enterprise` asset. It defaults from the classification (enterprise for legal entities and DGE/DME, personal for individuals). An individual enterprise has no default: an entrepreneur may hold some properties personally and others as enterprise assets, so each property chooses; until it does, the holding stays unset and the estimate asks for it.

The versioned rules engine resolves the pair (classification, asset holding) to a rate category. The instalment split and the declaration calendar follow the taxpayer classification alone.

```mermaid
flowchart LR
  O["Owner"] --> L["Legal identity - natural person or legal entity"]
  O --> F["Fiscal profile - NCC, regime, taxpayer classification, DGE/DME sector"]
  L -. suggests .-> F
  F --> P["Property fiscal classification - personal or enterprise asset"]
  F --> R["Versioned fiscal rules engine"]
  P --> R
  R --> C["Rate category and calendar"]
```

| Taxpayer classification | Asset holding | Rate category | IRF | IPF | Combined |
|---|---|---|---:|---:|---:|
| Individual | personal | individual | 3% | 9% | 12% |
| Individual | enterprise | Estimate error: reclassify the taxpayer first | | | |
| Individual enterprise | enterprise | individual enterprise | 4% | 11% | 15% |
| Individual enterprise | personal | individual | 3% | 9% | 12% |
| Individual enterprise | not set | Estimate error: the holding is required | | | |
| Legal entity, DGE, DME | enterprise (or not set) | company | 4% | 11% | 15% |
| Legal entity, DGE, DME | personal | Estimate error: a company holds no personal assets | | | |

The rows marked as estimate errors are all saved normally; only the estimate refuses to compute them and says why. Rates are the 2026 Côte d'Ivoire defaults for income-producing property, base the fiscal rental value, unverified. The CGI distinguishes enterprises from ordinary individuals for property taxation even though an individual enterprise has no separate legal personality.

### 3.1 Country rules (the fiscal rules catalog)

**Estimates, not assessments.** Everything MAAGI computes from these rules (tax estimates, fee previews, plan amounts) is an estimate. Each carries `projection: true`, the catalog entries it rests on (`basis`) and a note that the tax authority's (DGI) assessment is the authoritative amount.

**Catalog.** Tax rules change often and independently (the rate of one tax, the base of another, the calendar), so the country pack keeps a **catalog** (`tax.rules_catalog`) of individual rule entries instead of one blob per year. Each entry has a `rule_key` (`rate.irf`, `rate.ipf`, `rate.tvha`, `fee_scale.declaration`, `calendar.declaration`, `calendar.instalments`, `withholding.remittance`, `supplementary.triggers`), `applies_to` (taxpayer classifications, the condition it assumes such as income-producing property under the ordinary regime, or `where_applicable`), a `value` (for a rate: basis points and the taxable base), `effective_from_fiscal_year` and a nullable `effective_to_fiscal_year`, a `version`, `supersedes` (the entry it replaced), a `source` or legal reference, a `verification_status` with who and when, and `recorded_at`. **Entries are never edited: a change is a new entry with a higher version that supersedes the old one.** The catalog is platform-managed through the pack and migrations; there is no write API, and `GET /tax/rules-catalog` reads it with its version history.

**Resolver and snapshots.** A pure domain function `ResolveRuleSet(catalog, country, fiscal year)` picks, for each rule key (and for rates each taxpayer classification), the entry in force that year with the highest version. The yearly **rule sets are the resolver's output**, stored as snapshots in the pack so reads need no computation. Each resolved rule records the catalog entry id and version it came from, the rule set lists all of them (`basis`), and its `verification_status` is `verified` only if every resolved entry is. A test asserts the stored snapshots equal the resolver output, and the same catalog resolves any later year, so a year in which nothing changed needs no new entry.

**Worked example: TVHA.** Before the 2026 fiscal annex TVHA was 2% (200 bps) on the **rental value**; from 2026 it is 0.2% (20 bps) on the **market value**, for individuals, individual enterprises and legal entities alike.

| Entry | Version | Effective | Rate | Base | Supersedes |
|---|---:|---|---:|---|---|
| `ci.rate.tvha.v1` | 1 | fiscal year 2025 only | 2% | annual rental value | |
| `ci.rate.tvha.v2` | 2 | fiscal year 2026 onward | 0.2% | market value | `ci.rate.tvha.v1` |

The FY2025 rule set resolves to version 1 and the FY2026 and FY2027 rule sets to version 2. An estimate uses the base its rule specifies: a 2025 TVHA estimate needs no market value, a 2026 one without a market value fails with an error code rather than computing zero. IRF and IPF are one entry per classification group from 2025 (the 2025 values are carried back and unconfirmed for 2025), and the fee scale (decree 2024-1115 of 19 December 2024) is effective from 2025. All Côte d'Ivoire entries are unverified.

**How to ship a rule change** (for example the TVHA change):

1. Add a **new catalog entry** with a higher `version`, `supersedes` pointing at the entry it replaces, its `effective_from_fiscal_year`, a `source` (for example the annex) and `verification_status = unverified`. The old entry is left exactly as it is: where both are in force the resolver takes the highest version, so the new entry wins from its first fiscal year (the TVHA entry v1 only carries an end year because it was seeded that way). Entries are immutable.
2. **Regenerate the snapshots** of the affected fiscal years with the Go resolver (`ResolveRuleSet`) and keep the output, so the stored rule sets are exactly what the code resolves.
3. Write a **migration that reuses the three merge statements** of migration `20261214001632` verbatim, changing only the JSON literal: `rules_catalog` appends the entries whose `id` is not there yet (existing entries are never modified or removed), `rule_sets` upserts the supplied fiscal years by `id` (other years untouched, missing years added), `rules_context` appends legal references by `ref` and replaces only the keys it supplies. The statements are idempotent, so running one twice changes nothing.
4. The guards: `TestStoredRuleSetsEqualResolverOutput_Integration` fails when a stored snapshot differs from the resolver output, and `TestRulesCatalogMergeSQL_AppendsAndUpserts_Integration` runs the migration's own merge statements to check the append, upsert and idempotency contract. The migration itself is exercised down and up by `TestTaxFiscalProfilesMigration_DownThenUp`.

Rules move into the L1 country pack (`config.country_profiles`, `tax` sub-tree) as a catalog resolved into a list of **rule sets**, each with `fiscal_year`, `effective_from`, `effective_to`, `source` (text reference to the legal article), `verification_status` (`unverified`, `verified`), `verified_by`, `verified_at`. A rule set contains:

- tax categories and bases (IRF and IPF on the annual rental value, TVHA on the market value where applicable, penalties);
- rates per category and taxpayer type, in basis points, each with its base and the condition it assumes (income-producing property under the ordinary regime). IRF + IPF is derived, never stored (Côte d'Ivoire defaults, unverified: individuals 3% + 9% = 12%, companies 4% + 11% = 15%, TVHA 0.2% where applicable). DGE and DME use the company rate unless the pack says otherwise; an individual enterprise has its own listed rates (4% and 11%). An estimate is a projection;
- the calendar: declaration windows, instalment dates and splits per taxpayer type, supplementary declaration rule and withholding remittance day. The calendar repeats every year, so the country pack keeps a **template** (month-day plus a year offset relative to the fiscal year) and every yearly rule set holds a **snapshot with concrete ISO dates** generated from it (next year's rule set is produced the same way). The agency's own working targets and reminders are a separate **internal calendar** with the same snapshot, tuned by agency settings (`tax.declaration.reminder_days`, `tax.supplementary_declaration.internal_days`, `tax.declaration.internal_target_overrides`); an internal target never makes anything legally overdue;
- the agency fee scale (a cap: the agency may charge the scale, a percentage less or nothing): brackets, rates, VAT treatment and calculation method (`per_slice` for Côte d'Ivoire, decided; `whole_bracket` kept for other countries, §5.4);
- withholding rules (which collections qualify, exemptions).

L2 (agency) may only choose options the country pack allows (for example its fee pricing within the legal scale). It cannot change rates.

**Activation rule.** The `_needs_review` flag the reader already honours (`country_tax_config_l1_reader.go`) is replaced by per-rule-set `verification_status`. An unverified rule set:

- can produce estimates on screen, labelled "Unverified rates";
- cannot activate automatic deductions computed from rates, fee invoicing or statutory withholding;
- cannot be selected as a fiscal year's rule set without a platform admin override recorded in the audit log.

Agencies can always work manually: enter assessed amounts, set fixed-amount deduction plans and record payments.

### 3.2 Country abstraction (the country pack drives the tax model)

MAAGI starts with Côte d'Ivoire, but the tax model must take a second country without code changes: everything that is the law of a country lives in its country pack (`config.country_profiles`, `config.tax`), and the code only knows generic shapes. An audit on 2026-12-19 found the rules machinery already generic (catalog and rule-set loading per ISO country, fee-scale maths, calendar templates, instalment splits of any length, fiscal years and tax files keyed by country, tenant country with no fallback). Five things were still Côte d'Ivoire in code or schema; this section replaces them (increment P0.2b).

**1. Taxes are pack data, and a notice is a set of lines.** The taxes of a year are the rate categories of its rule set (`rate.irf`, `rate.ipf`, `rate.tvha` for Côte d'Ivoire), each with its base and its "where applicable" condition, plus a generic `penalties` line every country has. The pack gives each tax a label in each language. Nothing in code names IRF, IPF or TVHA.

- A DGI notice is stored as lines: new table `tax.tax_notice_lines` (`notice_id`, `component_code`, `amount` in minor units; one line per component; forced row-level security). The notice keeps its number, dates, currency, source and verification; its total is the sum of its lines. The fixed `irf_amount`, `ipf_amount`, `tvha_amount` and `penalties_amount` columns are moved into lines by the migration and dropped (no production data yet: P0.2 reached staging only).
- `POST /tax/notices` takes `lines: [{component, amount}]`; a component the year's rule set does not have is refused (`tax.assessment.unknown_component`). Responses carry `lines` with each component's label and the total.
- The notice form and the tax file screen build their fields from the year's components. The estimate (`EstimateTax`) loops over the components of the rule set instead of adding IRF and IPF by name; "TVHA only where applicable" becomes the component's `applies_when`.
- Decided: lines rather than a JSON map, so amounts per tax can be queried, summed and reported (product owner, 2026-12-19).

**2. Taxpayer categories are pack data.** The pack lists the country's taxpayer categories, each with:

| Field | Côte d'Ivoire example |
|---|---|
| `code`, labels | `individual`, `individual_enterprise`, `legal_entity`, `large_enterprise`, `medium_enterprise` |
| `legal_identities` (which owner types may have it) | natural person: any; legal entity (company, trust, partnership, joint tenancy): `legal_entity`, `large_enterprise`, `medium_enterprise` |
| `subcategories` (optional) | DGE/DME sector: `industrial`, `commercial`, `services` |
| `declaration_category` (per subcategory when it applies) | `individual`; `legal_entity`; `dge_dme_<sector>`, or `legal_entity` without a sector |
| `instalment_category` | `individual`; `individual_enterprise`; `legal_entity` |
| `rate_category` (which rates it pays) | `individual`, or the company rates |
| `default_asset_holding` | `personal` for an individual, `enterprise` otherwise |
| `from_owner_type` | individual → `individual`; company, trust, partnership, joint tenancy → `legal_entity` |

The categories are a versioned catalog entry (`taxpayer.categories`), resolved per fiscal year like the rates. As built: each category has `code`, `labels` per language, `legal_identities` (`natural_person`, `legal_entity`; empty means any), `default_for` (the legal identity whose new profiles get it; at most one per identity), optional `subcategories` (`code`, `labels`, `declaration_category`), `declaration_category`, `instalment_category`, `rate_categories` (one rate category per asset holding, `personal` and `enterprise`; a holding missing from the map cannot be used) and `default_asset_holding`. The owner type maps to a legal identity in code, because owner types belong to the owner model, not to a country. A rule set is invalid if a category points at a declaration window, an instalment split or a rate category the year does not have. A country whose pack has no categories accepts no taxpayer type and pre-fills none. The calendar's `dge_dme_without_sector` field is gone: a category without its subcategory follows the category's own window. The Go switches (`DeclarationCategoryFor`, `InstalmentCategoryFor`, `rateTaxpayerType`, `ResolveRateCategory`, `TaxpayerTypeFromOwnerType`) become lookups in the resolved categories, and the database checks on `taxpayer_type` and `dge_dme_sector` are dropped: values are checked against the pack when saved. `dge_dme_sector` becomes `taxpayer_subcategory` (column and API field). The screens take the categories and their labels from the rule set.

**3. The tax authority comes from the pack.** `tax.authority`: name (per language), short name (DGI), the label of the taxpayer identifier (NCC), and the tax centres and accounting posts the agency picks from. Code and API stay neutral: `dgi_fiscal_reference` and `dgi_reference` become `authority_fiscal_reference` and `authority_reference`; the stored notice title and the estimate note code no longer say DGI. The hardcoded tax-centre list on the old record form goes; that form also stops sending a tax centre as the jurisdiction (a bug: it sent `CI-ABJ-PLT`, so the profiles it created were never found). As built: the authority is one object replaced as a whole (not versioned catalog entries), loaded at startup like the rule sets. Tax centres and accounting posts have a lower-case `code`, a `name` and an optional `city`; the form stores the centre's name on the declaration. Côte d'Ivoire ships six Abidjan centres as an unverified starting list; the authority's `source` says so.

**4. Currency comes from the country.** Tax files, notices and estimates take the currency of the tenant's country (`config.country_profiles.currency`), not the fee scale's bracket currency. The `CI` and `XOF` fallbacks in the tax services, the tax record import and the tax screens are removed; a missing country answers `tax.country_unknown`. As built: the country currencies are loaded at startup from `config.country_profiles.currency`; a country without one answers `tax.country_currency_unknown` when a year is opened. Accounts created without a jurisdiction (forms, the tax record import) take the agency's country through a tenant-country lookup. The old module's persistence defaults are left to P2.4, which drops that module.

**5. Delivering a country.** A country's rules ship as a merge migration that reuses the three idempotent statements of `20261214001632` (append catalog entries, upsert rule sets per year, merge context) for that country code, because the seeder only inserts missing countries. The guard test that resolves the catalog and compares it with the stored rule sets loops over every country in the pack, not only Côte d'Ivoire. The catalog's rule keys and rate bases stay a closed list in code (a new base needs code that computes it), and supplementary-trigger labels become per-language labels instead of French text. As built:

- The reference pack is the source of a country's rules. Edit its `tax.rules_catalog` (a change is a new entry that supersedes the old one), `tax.rules_context` (legal references, internal targets, `tax_labels`) or `tax.authority`, then run `go run ./cmd/tax-country-rules -country XX -write-pack -migration "<purpose>"`. It resolves the yearly rule sets (`-years` adds a year), writes them back into the pack, and writes a migration that appends the missing catalog entries, merges the context, upserts the rule sets and sets the authority for that country only, from the statements of the first delivery. Its Down removes the entries it added and restores the previous rule sets. `-check` reports drift without writing.
- Guards: a unit test resolves every country of the pack that has a catalog and compares it with the stored rule sets; the integration test does the same on the seeded database; the merge test replays every rules migration of Côte d'Ivoire and checks the result equals the reference pack.
- The first generated migration, `20261219181041_tax_rules_ci_labels_per_language`, names Côte d'Ivoire's taxes and supplementary triggers per language (catalog entry `ci.supplementary.triggers.v2` supersedes v1).

**Out of scope here.** The old module's fixed four quarterly instalments (due 15 March, June, September and December) in its services, reports and screens are left as they are: that module is retired with P1.3 and P2.4, and the tax files already take their instalments from the pack.

### 3.3 Tax categories, property classification, valuation and the four amounts (product owner reminder, 2026-12-20)

Property tax is never one generic charge. This section checks the model against the product owner's list and says what is added.

**1. Tax categories.**

| Category | Code | Today | Added |
|---|---|---|---|
| Impôt sur le revenu foncier | IRF | Pack component `irf` | Nothing |
| Impôt sur le patrimoine foncier | IPF | Pack component `ipf` | Rates per classification (part 3) |
| Taxe de voirie, d'hygiène et d'assainissement | TVHA | Pack component `tvha`, "where applicable" | The condition becomes a classification rule instead of a yes/no from the caller |
| Penalties and late charges | PENALTY | Generic component `penalties` on every notice | Nothing |
| Other applicable fiscal charges | OTHER | **Missing** | Generic component `other`, on every notice like `penalties`, with the DGI's own label kept on the line. Unmapped DGI nature codes (§6.4) land here |

The codes in the table are what people see; the stored component codes stay lowercase pack data (`irf`, `ipf`, `tvha`, `penalties`, `other`).

**2. Property classification.** Separate from the operational property type, on the property fiscal profile (versioned, §3.0):

| Development | Fiscal situation | Today | Added |
|---|---|---|---|
| Built | Rented | `development_status` built; no occupancy | `occupancy` `rented` |
| Built | Owner-occupied | No | `occupancy` `owner_occupied` (main or secondary residence, the declaration's part F) |
| Built | Vacant | No | `occupancy` `vacant`, with the months vacant and evidence (CGI art. 158: six consecutive months; I1) |
| Built | Mixed usage | `use` mixed (residential and commercial) only | `occupancy` `mixed`: a split by unit, so the rented part is taxed on its rent and the rest on its own rule |
| Undeveloped | Taxable land | `development_status` undeveloped | `land_regime` `taxable` |
| Undeveloped | Exempt or special regime | Free-text `exemption_notes` | `land_regime` `exempt` or `special`, with the pack's regime code, legal basis, start and end dates and evidence. Exemptions on built property use the same record (pulled forward from P2.2) |

Occupancy is proposed from the leases (a unit with an active lease is rented; units without one are vacant unless the agency says owner-occupied), and the agency confirms it, as the taxpayer classification is confirmed. A change of occupancy is a new profile version and feeds the impact engine (§5.1).

**3. Valuation methods.** The 2026 fiscal annex makes the base depend on the classification. A catalog rate entry gains `applies_to.classifications` (development, occupancy, land regime, and the existing taxpayer categories and asset holding), and the base kinds become:

| Base | Used for (Côte d'Ivoire, to verify against the 2026 annex) | Input |
|---|---|---|
| `annual_rent` | Rented built property: the rent actually charged, annualised when the lease covered part of the year (declaration part H) | Leases |
| `annual_rental_value` | Built property taxed on a rental value set by the DGI or declared | Fiscal profile, or the last notice |
| `market_value` | Owner-occupied or vacant built property (part F), TVHA from 2026 | Fiscal profile: value, date and source |
| `market_value_per_sqm` | Undeveloped land (part G): area × value per square metre | Fiscal profile: area and value per m² |
| `market_value_coefficient` | Enterprise property (part E): market value × a coefficient per asset kind (for example 15% or 10% for offices, shops and staff housing, 5.6% for factory land and buildings) | Fiscal profile: value per asset kind |

The estimate picks, for each component, the entry whose classification matches, and fails with an error code when an input is missing, never with a zero. A mixed property is estimated unit by unit and added up. The current engine only knows the income-producing rule (rental value or market value by taxpayer category), so this is a change to `EstimateTax` and the catalog, not just data. The rates stay unverified until checked against the 2026 annex.

**4. The four amounts.** Shown for each tax file and each component line:

| Amount | Definition | Drives payments |
|---|---|---|
| Estimated | MAAGI's projection from the pack (budgeting, the deduction plan before a notice exists) | No |
| Assessed | The official amount on the DGI notice (assessment lines) | **Yes**: only an assessment creates obligations |
| Outstanding | Assessed + penalties − recognised payments − verified credits (withholding, relief, overpayment) | Yes |
| Disputed | The part of an assessment under administrative review (TaxDispute) | Shown apart; it stays in outstanding unless the agency records a payment deferral granted by the DGI |

When a notice arrives, the obligations follow the assessed amount and the estimate stays for comparison (estimate against notice, per line). The deduction plan switches from the estimate to the assessment.

## 4. Owner-approved deduction plan (requirement a)

The agency wants the owner to sign off on how it sets money aside for the owner's property taxes. Without an active, approved plan the agency cannot deduct anything for tax from the owner's funds.

### 4.1 Plan content

A `TaxFundingPlan` belongs to one owner and one tax mandate. Each change is a new **version**; versions are never edited once proposed.

| Field | Options |
|---|---|
| Frequency | `monthly` (each payout), `quarterly`, `per_installment` (before each obligation due date), `annual` (one lump sum), `none` (owner pays the authority directly; the agency only tracks) |
| Amount method | `fixed` (amount per period), `percent_of_rent` (of rent collected for the covered properties), `spread_estimate` (estimated annual tax spread over the remaining periods), `spread_assessment` (official assessment spread; replaces the estimate once recorded) |
| Covered properties | All properties under the mandate, or a list |
| Start / end | Effective dates; open-ended allowed |
| Cap | Maximum per period and/or per fiscal year; reserve target ceiling |
| Shortfall rule | `request_funds` (send a funding request), `carry_forward` (deduct the gap from next periods, within cap), `advance` (agency advance through the existing advance approval), `owner_pays` |
| Surplus | At year close, any reserve left after the year's obligations are paid is released to the owner's available funds (decided; no carry-forward) |
| Priority | Fixed order: commission, then tax set-aside, then advance recovery (decided: the set-aside comes before advances, as the tax is deducted as an owner expense today) |

### 4.2 Sign-off flow

Statuses: `draft` → `proposed` → `approved` → `active` → `superseded` | `terminated`; also `rejected` and `withdrawn`.

1. The agency drafts the plan (permission `tax:plan_propose`). The screen shows the estimate it is based on and the rule-set verification status.
2. The agency proposes it. The owner gets a notification and an approval card in the owner portal Tax Center.
3. The owner approves or rejects in the portal (identity of the portal user, timestamp, IP and the exact plan version are recorded). Portal approval is the sign-off; no signed document is needed (decided). An owner without portal access gets the approval request by SMS or WhatsApp on the phone number on file (decided). The message carries a single-use link to an approval page showing the plan version; the owner confirms with a one-time code sent to the same number. The record keeps the channel, phone number, timestamp and plan version. If the link expires the agency can resend it.
4. On approval the version becomes `active` from its `effective_from`; the previous version becomes `superseded` on the same date.

This follows the existing owner sign-off pattern of management agreements (`owner/domain/agreement.go:346` `SubmitForSignature`, `:300` `SignByOwner`, `:366` `Activate`; events `owner.agreement.*` bound in `configs/events/event_streams.json`). The plan is not folded into the management agreement because it changes yearly; the agreement may reference "tax set-aside per approved plan".

Any change to frequency, method, covered properties, cap, shortfall rule **or amount** needs a new version and a new owner sign-off (decided: no tolerance). The agency is notified to send the new version to the owner for approval. Until it is approved the current version keeps running.

### 4.3 How deductions run

- **When.** At each owner payout run and on each allocated rent payment, depending on frequency. The owner share is credited when a renter payment is allocated (`financial/application/services/invoice_ledger_poster.go:266`); the deduction runs after commission and before advance recovery.
- **Where the money goes.** A ledger transaction moves the amount from the owner's account to the owner's **tax reserve** (no separate bank account, decided: the money stays in the agency client account and is ring-fenced in the ledger): a new `owner_bucket = tax_reserve` dimension on owner ledger legs, following the agency bucket pattern (`financial/domain/agency_bucket.go`). New category `owner_tax_reserve` (in) and `owner_tax_reserve_release` (out). No stored balance: the reserve is read from the ledger.
- **Funds read model.** `GET /accounts/owners/funds` gains `tax_reserved`; `available = balance + deferred − in_progress − tax_reserved` (current formula: `docs/architecture/payment-center-architecture.md` §3). Reserved money cannot fund an owner payout or a vendor payment.
- **Paying the tax.** A Payment Center disbursement with `payee_type = tax_authority` and a new funding source `tax_reserve` may only draw on the reserves of the owners it pays for, allocated per owner and per obligation. This closes the gap noted in `payment-center-architecture.md:333` (no running tax balance).
- **Statements and payout notices.** Each deduction is a statement line with purpose `reserve_held` (exists: `financial/domain/statement_line_attributes.go:24`) and label "Set aside for property tax (plan v3)". The owner statement shows reserve opening, set aside, paid to the authority, closing. The owner statement `TaxRate` calculation (`owner/domain/financial.go:490`) is removed.

### 4.4 Shortfall, change, termination

- **Shortfall** (collections below the planned amount, or an assessment above the reserve before a due date): apply the plan's shortfall rule. `request_funds` creates a `TaxFundingRequest`; `advance` goes through the existing advance approval (agency owner, per `owner_advance_terms.go:110` `NewFundsCheck`). The dossier shows the gap.
- **Plan change** proposed by the impact engine (§5) or the agency: new version, new sign-off.
- **Owner refuses a plan** (decided): the agency negotiates and can revise and resend the version. The outcome is either an approved plan, and tax management continues, or the agency ends the tax mandate (engagement closed, termination below). While negotiating, the last approved version keeps running; with no approved version, no deductions run and the dossier shows "Plan awaiting owner".
- **Year close** (decided): surplus reserve is released to the owner's available funds, with a statement line "Tax reserve released".
- **Termination** (mandate ends, owner withdraws approval, property sold): deductions stop on the termination date. Reserve still held is either applied to obligations already due under the mandate, or released to the owner's available funds, as the plan's termination clause says. Open obligations are listed in a handover statement.
- **Audit.** Every version, approval, deduction, release and override is an audit event with actor, before/after and document.

## 5. Impact of contract and other events (requirement b)

### 5.1 Event catalogue

| Event | Source in code today | Taxes affected | MAAGI recomputes | User-facing outcome |
|---|---|---|---|---|
| Rent increase / decrease (amendment) | `rental.lease.amended` with `previous_rent`/`new_rent` (`rental/domain/events_lease.go:525-552`, emitted at `lease_amendment_service.go:247`) | IRF (rental value), withholding, agency fee bracket | Next year's annual rental value and estimate, fee bracket; withholding expected on rent collected from the change | Impact note on the dossier; plan change proposed if the amount changes |
| Lease renewal with new rent | `rental.lease.renewed` (`events_lease.go:229`) | Same | Same | Same |
| New lease / activation | `rental.lease.activated` (`events_lease.go:94`) | IRF, withholding; IPF/vacancy treatment | Occupancy months, rental value | Note; supplementary declaration required (vacant → rented) |
| Lease end / vacancy | `rental.lease.terminated` (`:185`), `rental.tenant.move_out` (`:320`), `property.unit.vacated` (`property/domain/unit_events.go:118`) | IRF falls; vacancy rules may apply | Remaining rental value; vacancy months | Note; lower set-aside proposed for next year; vacancy evidence reminder |
| Move-in | `rental.tenant.move_in` (`:274`), `property.unit.occupied` (`unit_events.go:82`) | Occupancy-based rules | Occupancy months | Note |
| Owner-occupation / free occupancy | No event; property or unit status change (`property/domain/property.go:576,631`) | IRF stops; IPF on owner-occupied rules | Occupancy class change | Note; supplementary declaration flag |
| Change of use (residential → commercial) | New `PropertyFiscalProfile` version (new) | Rates per use | Re-estimate under new class | Note; supplementary declaration flag |
| Property sold / ownership transfer | `TransferOwnership` (`property/application/services/property_service_with_events.go:138`) | None this year (1 January owner owes the year); buyer liable too until the mutation completes | Current owner; funding party per sale deed; buyer's next-year estimate | Supplementary declaration and "Fiscal mutation pending" tasks; dossier keeps its taxpayer; buyer dossier from next year (§5.6) |
| Primary or secondary owner change | Co-ownership change on the property (source event to confirm in code) | Taxpayer from next year | Next year's taxpayer and shares | Supplementary declaration required; this year's dossier unchanged; next year's plan proposed (§5.6) |
| Mandate start / end | `engagement.activated` / `engagement.closed` (`engagement/domain/events.go:65,127`); a handler already exists (`tax/infrastructure/events/engagement_closed_handler.go`) | All (scope) | Dossier responsibility; fee proration (`engagement_tax_fee.go:19`) | Dossier opened or handed over; plan started or terminated |
| Renovation / construction completed | New fiscal profile version (completion date, built area) | IPF, IRF base | Re-estimate | Supplementary declaration flag |
| Official assessment recorded | New `tax.assessment.recorded` | All | Obligations; estimate vs assessed delta | Plan switch to `spread_assessment` proposed if the plan used an estimate |
| Country rate / calendar change | New rule-set version in the country pack (`tax.rule_set.published`, new) | All under that country and year | Re-estimate every open dossier | Bulk impact list; plan proposals |

**Event plumbing gaps found.** Property module events use PascalCase types (`"PropertyStatusChanged"`, `"PropertyOwnershipTransferred"`, `property/domain/events.go:75,176`) while the stream binds `property.status.changed` and `property.ownership.transferred` (`configs/events/event_streams.json`). Verify whether they are delivered before relying on them; fix by aligning the type names.

### 5.2 How the engine works

1. A NATS consumer in the tax module listens to the events above and enqueues one River job `tax_impact_recompute` per affected dossier (unique key dossier + fiscal year, so bursts collapse). No Temporal.
2. The job rebuilds the dossier's **estimate** from facts, not from deltas: for each month of the fiscal year, the rent in force, occupancy, use class and owner; then applies the fiscal year's rule set.
3. It stores a `TaxImpactAssessment`: trigger event, before/after estimate per category, delta, effect on next year, rule-set version and verification status, flags (`supplementary_declaration_required`, `plan_change_needed`, `fee_bracket_changed`). A required declaration creates a task on the dossier.
4. If the funding plan's next amounts change at all, it drafts a new plan version and notifies the agency (`proposed` only after a person confirms it). The agency reviews it; the owner signs it off (§4.2).
5. It notifies the agency worklist; the owner sees the impact only once the agency sends the proposal.

**Estimation basis.** A change during the year affects next year's tax (decided); the current year's estimate stays unless an official assessment says otherwise. Rental-value taxes (IRF) follow the rent in force at the start of the year; withholding follows rent actually collected. Patrimony and vacancy taxes (IPF) follow the property value, use and occupancy. TVHA and other charges follow the country pack. Rates and bases come only from the country pack. Every estimate shows the rule-set version and "Estimate, not an official assessment". When a rule set is unverified the impact note still shows, but no plan amount is derived from a rate; only `fixed` plans run.

### 5.3 Worked example (illustrative)

Hypothetical tax rate taken from the reference proposal: 12% of the annual rental value. **Not** a verified CI rate. Declaration fee per decree 2024-1115, article 9, per slice (§5.4).

Owner has a `spread_estimate` plan, monthly, approved at 30,000 FCFA/month. Rent rises from 250,000 to 300,000 FCFA/month from 1 July. A change during the year affects **next year's** tax (decided); this year's tax is unchanged.

| Item | This year | Next year | Difference |
|---|---:|---:|---:|
| Annual rental value (tax base) | 12 × 250,000 = 3,000,000 | 12 × 300,000 = 3,600,000 | +600,000 |
| Estimated tax at hypothetical 12% | 360,000 | 432,000 | +72,000 |
| Monthly set-aside | 30,000 (unchanged) | 432,000 / 12 = 36,000 | +6,000 / month |
| Declaration fee, per slice (excl. VAT) | 3,000,000 × 0.5% = 15,000 | 15,000 + 600,000 × 0.4% = 17,400 | +2,400 |

Outcome:

- This year's plan keeps running at 30,000/month; nothing to re-approve for this year.
- The rent change requires a supplementary declaration (article 177, change in rental value), so MAAGI opens a declaration task now, with the internal 30-day target and the statutory deadline (§5.5).
- MAAGI drafts plan v2 at 36,000/month from 1 January and notifies the agency, which sends it to the owner for approval (portal, SMS or WhatsApp). Next year's dossier shows the 432,000 estimate.
- Statutory withholding, where it applies, follows the rent actually collected from July and is tracked separately (§6.2).
- All amounts are projections; the tax authority's notice sets the final tax.

### 5.4 Declaration fee scale (decree 2024-1115, article 9)

Source: decree n° 2024-1115 of 19 December 2024 setting the fees of real-estate agencies and brokers (construction.gouv.ci, certified copy). Article 9, checked against the official text:

- tax declaration fees for property taxes are **declining** (*dégressifs*);
- they are stated **excluding VAT, plus VAT**;
- they are **paid by the owner**;
- they are calculated on the **annual rental value, as the base used for property taxes**;
- the brackets and rates below are fixed by the decree. Article 2 says the rate is capped and negotiable, so an agency may charge less, never more.

Related articles the design relies on: article 6 keeps property taxes the owner's responsibility; article 5 caps the management fee at 8% of the monthly rent (excluding VAT); article 16 gave existing mandates six months to comply.

**Calculation method: per slice (decided).** The decree lists the brackets but does not say how they combine. The product owner confirmed the scale is tiered: each bracket's rate applies only to the part of the rental value inside that bracket. The rule set stores the method (`per_slice` for Côte d'Ivoire; `whole_bracket` stays available for other countries). Whole bracket is shown below for comparison only. This fee is what the agency charges the owner; it is separate from the tax itself, which comes from the tax authority's notice.

| Bracket (annual rental value, FCFA) | Rate |
|---|---:|
| Up to 3,000,000 | 0.5% |
| 3,000,001 – 6,000,000 | 0.4% |
| 6,000,001 – 12,000,000 | 0.3% |
| 12,000,001 – 24,000,000 | 0.2% |
| Above 24,000,000 | 0.1% |

| Annual rental value | Bracket rate | Whole bracket (not used) | Per slice (Côte d'Ivoire) |
|---:|---:|---:|---:|
| 2,400,000 | 0.5% | 12,000 | 12,000 |
| 3,000,000 | 0.5% | 15,000 | 15,000 |
| 3,300,000 | 0.4% | 13,200 | 16,200 |
| 6,000,000 | 0.4% | 24,000 | 27,000 |
| 7,200,000 | 0.3% | 21,600 | 30,600 |
| 12,000,000 | 0.3% | 36,000 | 45,000 |
| 13,000,000 | 0.2% | 26,000 | 47,000 |
| 30,000,000 | 0.1% | 30,000 | 75,000 |

Per slice: the first 3,000,000 at 0.5%, the next 3,000,000 at 0.4%, and so on (7,200,000 → 15,000 + 12,000 + 3,600 = 30,600). The fee always rises with the rental value. Whole bracket drops at each bracket edge (3,000,000 → 15,000; 3,300,000 → 13,200), so a rent increase can lower the fee. The impact engine records `fee_bracket_changed` and shows the fee before and after.

**The scale is a cap.** The agency can charge the scale, the scale less a percentage, or nothing (one agency charges owners nothing today). The agency setting is `tax.declaration_fee.policy` (`scale` default, `discount`, `waived`) with `tax.declaration_fee.discount_percent`; an owner can have their own override on the taxpayer profile, and the country pack says which policies an agency may choose. A policy can only lower the fee. The fee preview shows the scale fee, the charged fee and the forgone fee (excluding VAT, VAT and total) and which policy applied (owner override, agency setting or default). The agency's forgone fees report lists, per fiscal year, per owner and per property: the annual rental value used, the scale fee, the charged fee and the forgone fee, with totals. The annual rental value of a property is the monthly rent of its leases in force that year (active, renewed, expired or terminated) times the calendar months of the year each lease touches.

**Projections only.** Every tax amount MAAGI computes (estimates, impact deltas, plan amounts) is a projection, labelled as such. The tax authority's notice is the final amount: once recorded, it replaces the estimate (§3.1, `tax.assessment.recorded` in §5.1).

### 5.5 Supplementary declarations (CGI article 177)

Article 177 requires a supplementary declaration when any of the following happens. Each trigger maps onto the event catalogue (§5.1):

| Trigger | French term | Events in §5.1 |
|---|---|---|
| Modification of the property | Modification d'immeuble | Renovation or construction completed; property status change |
| Change in rental value | Modification de la valeur locative | Rent increase or decrease; renewal with new rent; new lease (vacant → rented); lease end |
| Change in property usage | Modification de l'affectation de l'immeuble | Change of use; owner-occupation or free occupancy |
| Sale or transfer of property | Cession de l'immeuble | Property sold, ownership transfer |
| Change in the taxpayer responsible | Changement du redevable de l'impôt | Primary or secondary owner change; ownership transfer |

The rule set stores the trigger list (`supplementary_triggers`) with its legal source, so the impact engine sets `supplementary_declaration_required` from the rules, not from code.

**Calendar (confirmed by the DGI communiqué of 27 October 2023; stored in the rule set as a template plus a snapshot per fiscal year).** Fiscal year N:

| Taxpayer classification | Declaration | Annual filing |
|---|---|---|
| Individual owners | 1 October – 15 November of N−1 | Only when something changed: unchanged property needs an annual review, not a filing |
| Companies, legal entities, individual enterprises | 15 January of N | Yes |
| DGE/DME, industrial (including petroleum and mining) | 10 January of N | Yes |
| DGE/DME, commercial | 15 January of N | Yes |
| DGE/DME, services | 20 January of N | Yes |

The classification is the taxpayer's, not the agency's. Instalments for fiscal year N: individuals 4 × 25% on 15 March, 15 June, 15 September and 15 December; individual enterprises and legal entities 2 × 50% on 15 March and 15 June. Withholding is remitted by the 15th of the following month. Exceptional campaign extensions announced by the tax authority are recorded on the rule set (`official_extensions`, empty today). Status: operational specification, not a legal opinion; validation outstanding for exceptional extensions, amendments, post-campaign changes and special regimes.

**There is no rolling statutory deadline for a supplementary declaration.** Article 177 sets no number of days; changes during the year were included in the ordinary autumn campaign. The rule set keeps `supplementary.statutory_days = null` and an unconfirmed `statutory_rule = next_ordinary_campaign`. A supplementary declaration task therefore has:

- `internal_due_date`: the agency's review target, event date + 30 days by default (agency setting `tax.supplementary_declaration.internal_days`). It is an internal target only;
- `statutory_due_date`: empty unless the agency enters one. It is not computed from days, and the unconfirmed rule is not used yet.

Status wording follows the two dates separately. Past `internal_due_date` the task shows "Past internal target" (warning). Only a recorded `statutory_due_date` in the past shows "Legally overdue" (critical). A task with no statutory date is never labelled legally overdue, and nothing is ever derived from an internal target.

**Open questions (legal validation).** What applies to a change after 15 November (post-campaign changes)? Urgent transfers: is a declaration due before the next campaign? Corporate amendments after 15 January? From which date is a reassessment effective for the tax (effective reassessment dates)?

### 5.6 Ownership transfer during the year

**Legal basis** (product owner research; to be validated with the other rules):

| CGI article | Rule |
|---|---|
| 154 | IRF is owed for the whole year by the owner or possessor on 1 January |
| 157 | Extends article 154 to IPF on built property |
| 164 | IPF on undeveloped land is owed for the whole year by the qualifying holder on 1 January |
| 177 | A transfer triggers a supplementary declaration (§5.5) |
| 179 bis | As amended by the 2022 fiscal annex: the buyer (*cessionnaire*) and the notary are liable for the tax while the fiscal ownership transfer (*mutation*) is incomplete, and must send the transaction details to the DGI |

So the 1 January owner owes the whole year, and the buyer cannot assume that unpaid tax stays the seller's problem until the mutation is complete.

**Four parties on the dossier.** The dossier records them separately and never infers one from another:

| Field | French | Example after a July sale | Set by |
|---|---|---|---|
| `current_owner` | Propriétaire actuel | Buyer | Property ownership (follows the transfer) |
| `taxpayer_jan1` | Redevable au 1er janvier | Seller | Fixed when the dossier opens; never changes during the year |
| `registered_taxpayer` | Redevable inscrit au rôle | Seller, until the mutation is complete | Agency, from the DGI notice or mutation evidence |
| `funding_party` | Partie chargée du règlement | As agreed in the sale deed | Agency, from the deed (with the document attached); defaults to `taxpayer_jan1` |

**Rules:**

- The dossier's taxpayer does **not** change when ownership changes. The year stays with `taxpayer_jan1`; the buyer's own dossier starts on the next 1 January.
- The dossier also stores `mutation_status` (`not_started`, `filed`, `completed`), the completion date and evidence, and the notary.
- A transfer opens a supplementary declaration task (article 177) and a "Fiscal mutation pending" task until `mutation_status = completed`.
- While the mutation is incomplete, the dossier shows that the buyer and notary are also liable (article 179 bis), and unpaid amounts stay visible on both the seller's and the buyer's side.
- If the sale deed allocates the year's tax differently (for example pro rata from the sale date), the allocation is recorded as a contractual split between the parties with the deed attached. It changes who funds the payment, not who the tax authority treats as liable.
- Plans: the seller's plan keeps funding the year it owes unless `funding_party` is the buyer. If the agency's mandate with the seller ends at the sale, termination applies (§4.4) and the remaining obligation is listed in the handover statement. A buyer who gives the agency a tax mandate gets a plan from the next year.

## 6. Workflows

### 6.1 Annual cycle (reference §7)

| Step | Mechanism |
|---|---|
| 1. Open fiscal year; create dossiers for active tax mandates; carry forward arrears | River job `tax_fiscal_year_open` (manual trigger or periodic on the country's year start); emits `tax.fiscal_year.opened` |
| 2. Review fiscal data | Worklist; profile changes emit `tax.fiscal_profile.changed` → impact job |
| 3. Declarations: prepare, approve, file, archive | Domain state machine on `TaxDeclaration`; existing `tax.declaration.created/submitted/filed` |
| 4. Record assessments; compare with estimate and last year | Manual entry or PDF upload; emits `tax.assessment.recorded` (new); existing `tax.notice.received` retired |
| 5. Obligations from assessment and calendar; credits and arrears | Synchronous on assessment recording; existing `tax.installment.created` |
| 6. Fund: reserve and requests | Deduction runs inside payout/allocation transactions; River job `tax_funding_check` before each due date emits `tax.funding.shortfall_detected` (new) |
| 7. Pay through Payment Center | Disbursement `tax_authority`, funding `tax_reserve`; existing `tax.payment.recorded` on send |
| 8. Reconcile receipts and credits | Manual verification; emits `tax.receipt.verified` (new) |
| 9. Owner report and close | River job `tax_fiscal_year_close`; emits `tax.fiscal_year.closed` (new); statement generated |

**Timeline for fiscal year N (internal targets are defaults; the agency can change them).**

| When | Individual owners | Companies and legal entities |
|---|---|---|
| N−1, from 1 September | Fiscal review (target 1 September) | |
| N−1, October | Preparation (1 October); statutory window 1 October – 15 November; approval by 31 October; filing target 5 November | |
| N−1, December | | Review (1 December), preparation (15 December) |
| N, January | | Approval 10 days and filing 5 days before the 15 January deadline (DGE/DME: their own January deadline) |
| N, 15 March and 15 June | Instalments 1 and 2 | Instalments 1 and 2 (the only two) |
| N, 15 September and 15 December | Instalments 3 and 4 | |

The next fiscal year's dossier is created before the current year closes, so the N+1 review can start in September of N. Reminders go out at the agency's lead times (default 30, 15, 7 and 1 days before a deadline or target).

Daily River job `tax_obligation_calendar` replaces `MarkInstallmentsDue`: marks obligations due or overdue, raises reminders (`tax.installment.due`, `tax.installment.overdue` kept). It reads tenant, owner and asset from the dossier, which fixes the empty-event bug by construction. One River client per process: jobs register through the shared JobHost, like `installment_due_worker.go`.

### 6.2 Renter withholding at source (decided 2026-12-19, W6 and W7)

A renter that the law obliges to withhold (in Côte d'Ivoire: companies under any tax regime, embassies and international organisations; CGI art. 168 et seq., declared on form D-111/RL) keeps an instalment of the owner's tax on rental income ("acompte d'impôt sur revenu locatif") from the rent. The rate depends on the owner: 12% of the gross rent when the owner is an individual, 15% when the owner is a company. The renter pays it to the DGI itself. The agency never holds or remits that money: it shows the deduction on the rent notice, collects the renter's proof that the DGI was paid, chases missing proof, and turns verified proof into a credit against the owner's property tax. This replaces the earlier agency-withholds model (evaluator, remittance job), which is dropped.

**1. Country pack.** A catalog entry `withholding.rent_at_source`, versioned like the rates: `rate_bps_by_owner` keyed by the pack's taxpayer categories (`individual` 1200, `company` 1500; an owner category without a rate cannot be withheld on), `base` `rent` (the rent alone, never charges, fees or penalties), `renter_types` (`company`, `association`, `government`: every renter that is not an individual; embassies and international organisations are entered as `government` renters, WH1), an optional `lease_types` filter (empty in Côte d'Ivoire: the obligation follows the renter, not the use of the premises), `labels` per language for the rent notice line, and `proofs`, the documents the renter must give (`payment_receipt`: the DGI payment receipt for the D-111/RL declaration; `withholding_certificate`: attestation de retenue à la source), each with labels, `declaration_form` (`D-111/RL`), shown on the request letter, and `credits_components`, the notice lines a verified withholding reduces (Côte d'Ivoire: `rate.irf` and `rate.ipf`, the taxes on income-producing property, whose combined rates are the withholding rates, 3% + 9% = 12% and 4% + 11% = 15%; never `rate.tvha` or penalties). A country without the entry offers no withholding. The existing `withholding.remittance` day (15th of the following month) stays as information for the renter.

**2. Lease opt-in.** `rental.leases` gets `withholding_from date` and `withholding_to date` (null `withholding_from`: no withholding). The agency sets it when creating or editing the lease, and the lease imports (lease, onboarding, legacy combo) take a `withholds_tax` column (yes/no, with an optional start date). It is refused unless the renter type is in the pack entry, and the lease type too when the pack sets that filter (`rental.lease.withholding_not_allowed`). The switch is offered, not assumed: an eligible renter does not always withhold in practice, and the agency confirms it. No `lease_type` import column is added: when an import does not give the lease type, it is derived from the unit's type (or the property's when the unit has none): `commercial`, `office`, `retail` and `warehouse` give `commercial`, everything else `residential`.

**3. Rent notice and payment.** For a period inside the opt-in dates, the rent invoice gets a line of the new kind `rent_withholding`: minus the sum, over the property's owners, of round-half-up(rent × ownership share × the owner's rate), on the rent line only, labelled from the pack with the rate ("Acompte IRL retenu à la source (15 %)"). A property whose owners have different rates gets one line per rate. The owner's category is read when the invoice is generated, so a later change of owner type applies from the next invoice. The invoice total, and so the amount due, is the net; a payment of the net settles it with the existing allocation. The rent notice shows the line as a deduction under the rent (a new bucket in the notice assembler, not mixed into charges). A renter who pays the gross anyway leaves a credit carried forward, as for any overpayment.

**4. Commission and owner.** Commission is on the full rent, withholding included (corrected 2026-12-20; it was on the money received). The `rent_withholding` line is rent settled for the owner without cash: it does not reduce the commissionable base (`CommissionableBase` and `SplitPayment` count the rent line at its gross amount), and the commission on the withheld part is taken from the cash received. Each owner is credited the net received for their share, less the commission on their gross share. Example: rent 500,000, company owner, commission 10%: the renter pays 425,000 and the DGI 75,000; commission 50,000; the owner is credited 375,000 and gets a tax credit of 75,000 once the proof is verified. The owner statement shows the gross rent, the withholding and the net, with the withholding's proof status.

**5. Proof tracking.** Each invoiced withholding is a row of `tax.withholdings` (lease, renter, property, owner, invoice, period, base, rate, amount). Rows are grouped into a **proof request** (`tax.withholding_proofs`) per lease and per owner tax instalment period: the months withheld since the previous instalment date are due by the owner's next instalment date, with one DGI receipt and one certificate for the period (WH2). That date comes from the owner's tax file for the property's taxable asset (2 dates for a company, 4 for an individual); without a tax file it comes from the year's calendar for the owner's taxpayer category. Documents are uploaded files attached to the proof request (`storage.files`, entity `tax_withholding_proof`), each tagged with the proof code it answers. The documents are read automatically (§6.4) and their amount is compared with the period's withholdings. Statuses: `expected` → `partial` (one document) → `received` (both) → `verified` (the agency checked amounts and DGI references) → `credited`; or `requested` when the date passed without both documents.

**6. Official request.** A daily River job (`tax_withholding_proof_check`) finds proof requests past their date without both documents, generates the official request letter (document type `notice`, template `tax_withholding_proof_request`, French and English, listing the months, amounts and missing documents) and sends it to the renter by email, then WhatsApp or SMS with a link (the payout notice pattern). It is sent once per proof request and records when and how. There are no reminders (WH3): after the request, the agency records what arrives and updates the status. The agency can also send the letter by hand, for example before the date.

**7. Credit to the owner.** A verified proof request creates a `tax.credits` row for each owner of the property, for their share of the withholding, against the `credits_components` lines of the owner's notice, (source `renter_withholding`, amount, months, evidence) on the owner's tax file of the year the rent belongs to. The credit reduces what remains to pay on that tax file, next instalments first; the tax files screen shows credits next to payments. Unverified withholdings never reduce anything.

**Individual renters (WH5).** An individual renter pays the full rent. Where a tax engagement is in place, the agency pays the owner's tax to the DGI from the owner's funds, on the schedule agreed with the owner (§4). The deduction plan of a property with both kinds of renter counts the expected withholding credits, so the agency does not fund the same tax twice.

**Screens.** Lease form and detail: the withholding switch and dates, offered only when allowed. Tax menu, new tab "Withholding": proof requests by due date and status, documents to upload or verify, official requests sent. Owner portal: the withholding and credit lines.

**Answered (2026-12-20).**

| ID | Question | Answer |
|---|---|---|
| WH1 | Which renters withhold? | Every renter that is not an individual: companies under any tax regime, associations, public bodies, embassies and international organisations. |
| WH2 | One certificate per month, per instalment period or per year? | Per instalment period: one DGI receipt and one certificate. |
| WH3 | Reminders after the official request? | None. One official request, then the agency updates the status as documents arrive. |
| WH4 | Is the credit applied automatically once verified? | Not answered; working assumption kept: yes, to the tax file of the year the rent belongs to. |
| WH5 | Does the agency withhold as an intermediary? | No. For individual renters the agency pays the DGI under the tax engagement, as agreed with the owner; company-type renters withhold and pay the DGI themselves. |
| WH6 | Which tax does the credit reduce? | The tax on rental income. Several taxes appear on a notice; the pack lists the lines the withholding stands for (`credits_components`). |

### 6.3 Events and streams

New event types must be added to the `tax-events` stream subjects (`configs/events/event_streams.json:483`) and the registrar: `tax.fiscal_year.opened`, `tax.fiscal_year.closed`, `tax.fiscal_profile.changed`, `tax.assessment.recorded`, `tax.funding.shortfall_detected`, `tax.funds.reserved`, `tax.receipt.verified`, `tax.impact.assessed`, `tax.funding_plan.proposed`, `tax.funding_plan.approved`, `tax.funding_plan.rejected`, `tax.funding_plan.terminated`, `tax.rule_set.published`. Reused: `tax.declaration.*`, `tax.installment.*`, `tax.payment.recorded`, `tax.legal_proceeding.*`, plus the rental, property, engagement and owner events in §5.1. Temporal is not used: it runs in production only, and these flows are state machines plus River jobs.

### 6.4 DGI documents read automatically (decided 2026-12-20)

The agency receives the DGI's documents on paper, as scans or as phone photos. It uploads them, one at a time on a tax file or many at once, and MAAGI reads them, proposes what to record, and applies it once a person confirms. This is the preferred way to load the 2026 history; the spreadsheet import (§8 step 8) stays for agencies that keep their records in a spreadsheet. The same pipeline reads the renters' withholding proofs (§6.2 part 5).

**1. Documents and what is read from them.** Reviewed from Côte d'Ivoire samples (a 2026 tax notice, a 2025 payment receipt, a 2026 DGI account statement). The examples show formats only.

| Document | Read | Used for |
|---|---|---|
| Tax notice (avis d'impôt foncier) | Notice serial number; article number (13 digits, starts with the tax year); issue month; tax year; regional directorate and assessment office; accounting post code and name (the tax payment centre, W4); owner name, taxpayer number (NCC), address, email; property commune, quartier, îlot, lot, section, parcelle, co-ownership, file number; one row per line: DGI nature code, nature, base, rate, amount; total | The assessment and its lines, the obligations (instalments by taxpayer category), the taxable asset's cadastral reference, the payment centre |
| Payment receipt (quittance de paiement, SIGICI) | Receipt number; date; accounting period; accounting post code and name; payer name and NCC; activity; payment mode (cash, bank, mobile money) with its references; amount; operation date; one row per notice paid: tax code (`IFON`), period, notice article number, amount | A payment allocated to each notice it lists; one payment may cover several notices and several owners (W11) |
| DGI account statement (fiche de compte) | Date; NCC; name; tax; one row per notice: article number, cadastral reference, accounting post, tax year, amount issued, amount under recovery, penalties, relief, abatements, transfers, amount paid, payment in progress, remaining | Reconciliation of each notice with what MAAGI holds: arrears, penalties, payments MAAGI does not know about (W13) |
| Withholding receipt and certificate (renter) | Receipt number; date; payer (renter) and NCC; amount; period; beneficiary (owner) where printed | Proof requests of §6.2, amount compared with the period's withholdings |

The article number is the key that links the three DGI documents: the receipt lists it per line and the account statement per row. The NCC links a document to the owner's fiscal profile, the cadastral reference to the taxable asset.

**What the samples change in the model.**

- **DGI nature codes.** A notice line carries the DGI's nature code and label (the sample: unbuilt land without income, 1% of the base), which is not one of the pack's components today. The pack gains a `dgi_codes` mapping from nature codes to components, and the components it is missing. A line whose code the pack does not map is kept with the DGI's label and flagged for the agency.
- **Accounting posts.** The notice and the receipt both print the accounting post code (three digits). The pack's accounting posts are matched by that code. An unknown post is kept as printed and reported, never invented into the pack.
- **Cadastral reference.** The notice prints section and parcelle separately; the account statement prints them as one reference. Both are normalised to one form on the taxable asset.
- **Instalments.** The notice states the individual calendar (four fractions, 15 March, June, September and December, CGI art. 179), which matches the pack calendar.

**2. Pipeline.** It reuses the shared OCR service (`internal/shared/infrastructure/ocr`): the PaddleOCR sidecar, asynchronous jobs, the result cache by file, and the extractor registry already used for cheques and receipts. Changes:

- New document types `tax_notice`, `tax_receipt`, `tax_account_statement`, `withholding_receipt`, `withholding_certificate`, each with a pure extractor function (raw lines in, typed result with a confidence per field out), unit-tested on text fixtures. The fixtures are synthetic; real documents are never committed.
- The sidecar returns each line's position as well as its text and confidence, so the extractors can rebuild tables (notice lines, receipt lines, account statement rows) from rows and columns.
- Scans come rotated (a phone or CamScanner capture of a landscape page) and over several pages: the sidecar straightens each page before reading, and a document's pages are read as one.
- A classifier picks the document type from the title text ("AVIS D'IMPÔT FONCIER", "QUITTANCE DE PAIEMENT", "FICHE DE COMPTE", the withholding titles). The agency can change it.
- Country-specific patterns (article number, NCC, titles, tax codes) come from the pack (`tax.documents`), not from code, so another country adds its formats as data plus, where the layout differs, an extractor.

**3. Batch intake.** The agency drops many files (PDF or photos). Each becomes an intake row (`tax.document_intakes`: file, detected type, status, extracted fields with confidences, proposed matches, result). Statuses: `processing` → `ready` (all required fields read and every match found) or `needs_review` → `applied`, or `rejected`; `duplicate` when the same notice (article number), receipt (receipt number) or statement (NCC and date) is already applied. The review screen shows the document beside the fields, highlights the fields read with low confidence and the matches it could not make, and lets the agency correct them. "Apply" records the result; "Apply all ready" applies every ready row of a batch. Nothing financial is recorded without a person applying it.

**4. What applying does.**

- **Notice:** creates or updates the assessment of the dossier for that owner, asset and year, with its lines, and the obligations; records the payment centre and keeps the file on the dossier as the evidence.
- **Receipt:** creates the payment and allocates it to each notice by article number, with the receipt as evidence. Rows whose notice is not in MAAGI stay unallocated and are reported.
- **Account statement:** one statement covers every fiscal year of the taxpayer (a sample lists twelve, 2015 to 2026, with arrears on the last four). A row for a year without a tax file proposes one (origin `import`) so arrears are carried; payments shown "in progress" (mobile money not yet confirmed by the operator) are not counted as paid. It stores a dated snapshot per notice and shows the differences with MAAGI (amount issued, paid, remaining, penalties, recovery action). It never overwrites recorded data; each difference is a task for the agency, and a missing payment can be recorded from it.
- **Withholding proofs:** attach to the proof request of that lease and period and move its status.

**5. Owner documents (W15).** Applied documents are on the dossier and, when the agency shares them, in the owner portal.

**6. The declaration form is an output.** The DGI declaration (Déclaration foncière, CGI art. 177, one per parcel) is produced from MAAGI data in P1.3, not read: owner identity (part A), addresses (B, C), the property (D), and for income-producing property the rows of part H from the leases, with the annual rent annualised when the lease covered part of the year (the form's note 5).

## 7. Screens

### 7.1 Agency: seven tabs under the existing Tax entry

A global fiscal-year selector on every tab. Existing routes `/property-tax/*` (`router/index.ts:1544-1664`) are replaced by tab routes; old paths redirect.

| Tab | Content | Replaces |
|---|---|---|
| Overview | KPIs (assessed, paid or credited, reserve, shortfall) and action queue (upcoming obligations, insufficient funds, missing assessments, declarations to review, unreconciled payments, impact notes, plans awaiting owner) | `PropertyTaxDashboardView.vue` |
| Tax dossiers | One row per dossier; detail shows profile, estimate vs assessment, obligations, reserve, impact history, documents | `OwnerTaxSummaryView.vue`, accounts list |
| Declarations | Prepare, approve, file, evidence; supplementary flags | `TaxDeclarationsView.vue`, `AmendingDeclarationsView.vue` |
| Assessments | Notices, adjustments, disputes | Notice stubs, `LegalProceedingsView.vue` |
| Withholding | Monthly expected, retained, remitted, credited | new |
| Funding & payments | Plans (status, versions, sign-off), reserves, funding requests, link to Payment Center | `TaxPaymentsView.vue` |
| Reports | Owner annual tax statements, archives | `TaxReportsView.vue` |

Payment execution stays in the Payment Center. The owner detail page keeps a Tax section linking to dossiers and the plan.

### 7.2 Owner portal Tax Center

`/owner/tax-center` (`router/index.ts:2522`, `OwnerTaxCenterView.vue`): dossiers per year (assessed, paid or credited, reserve, balance), plan approval card (view the proposal and the impact note that triggered it, approve or reject), plan history, funding requests, annual statement and documents. Realtime updates via the existing SSE/WS channel.

### 7.3 Permissions

| Slug | Grants | Roles (proposal) |
|---|---|---|
| `tax:view` (exists) | Read all tax screens | As today (`financial-access-matrix.md`) |
| `tax:manage` (new) | Create/update profiles, dossiers, declarations, assessments, disputes | Agency owner, admin, finance manager |
| `tax:plan_propose` (new) | Draft and propose funding plans | Same as `tax:manage` plus agency manager |
| Owner portal | Approve or reject own plans; read own dossiers | Property owner, own data only |
| `disbursements:*` (exists) | Pay the tax authority | Unchanged |

## 8. Migration from today's data

1. Fix the installment job lookup first (§2) so no more empty events are produced; audit existing expenses with no owner created from `tax.installment.due`.
2. `property_tax_accounts` become `TaxpayerProfile` in place (same ids).
3. For each imported declaration (owner, property, year): create the taxable asset (one per property by default), the fiscal year and the dossier; set `dossier_id` on the declaration.
4. Imported quarterly installments become obligations with source `import` (no assessment record); a placeholder assessment is created with the imported total and flagged `imported, not verified`.
5. Imported monthly payments become `TaxPaymentAllocation` rows with source `import` and no disbursement link. They reduce outstanding but are flagged until a receipt is verified.
6. Management periods become engagement history where an engagement exists; otherwise they stay as is.
7. Old `tax.tax_accounts`, `tax.property_assessments`, `tax.tax_exemptions` are frozen read-only, exported for audit, then dropped in a later release once counts are confirmed (check row counts per tenant first).
8. The `tax_records` import is re-pointed to write dossiers directly. Re-import is the preferred correction path over backfill scripts.

No history is deleted: every migrated row keeps its original id and an `origin` column.

## 9. Open questions

Each open question has an ID so it can be answered by reference (for example "W3: from the DGI portal"). Decided questions are listed after them.

### 9.1 Still open

**From the reference workshop.** Answered by the product owner on 2026-12-19; the answers and what they change are in §9.2.

**From the impact engine (requirement b).**

| ID | Question |
|---|---|
| I1 | What evidence makes a vacancy count, and from which month? |
| I2 | Should impact notes be shown to owners automatically, or only with a plan proposal? |

**From the declaration workflow.**

| ID | Question |
|---|---|
| D1 | The agency files on the owner's behalf. Does the owner see (or approve) a declaration before it is filed, or is "awaiting approval" an agency-only check? |

**From the declaration calendar.**

| ID | Question |
|---|---|
| C1 | How are changes after 15 November, urgent ownership transfers, corporate amendments and effective reassessment dates handled (§5.5)? |
| C2 | Should a supplementary declaration carry a statutory date taken from the next ordinary campaign (stored as `next_ordinary_campaign`, unconfirmed)? |

**Assumptions made in P0.1 (confirm or correct).**

| ID | Assumption |
|---|---|
| A1 | Large and medium enterprises (DGE/DME) pay in 2 × 50%, like companies. |
| A2 | Agency internal targets exist only for individuals and companies; DGE/DME and individual enterprises use the company targets. |
| A3 | The 2025 IRF and IPF rates are the 2026 values carried back. |

**Legal validation.** A CI tax specialist must confirm every rate, base, calendar and fee rule before a rule set is marked verified. MAAGI records who verified it and when.

### 9.2 Decided

| Topic | Decision | Section |
|---|---|---|
| W1 Tax mandate scope | All of it: declarations, assessment checks, payments, disputes, withholding and reporting. | §3, §6 |
| W3 Obtaining notices | The agency gets the notice from the DGI on the owner's behalf, or from the owner. | §6.1 |
| W4 Identification | The NCC and the cadastral reference; the notice also shows the tax payment centre, which the notice record must capture (follow-up). | §3.2, P0.2 |
| W5 Notice scope | One notice per taxable asset (as modelled: one tax file per asset). | §3 |
| W6 Withholding | A company renter withholds part of the rent alone (not charges or fees) and pays it to the DGI itself; corrected in v0.22: 12% for an individual owner, 15% for a company owner, and embassies and international organisations withhold too. The rates and conditions are country pack data. The agency does not withhold. Replaces the agency-side model of §6.2. | §6.2, P1.1 |
| W7 Withholding credits | The renter gives the agency proof: the DGI payment receipt and the withholding certificate. Missing proof by the owner's tax instalment date (2 dates for a company owner, 4 for an individual) triggers an official request to the renter. A withheld amount becomes a credit against the owner's tax once its certificate is in. | §6.2, P1.1 |
| W8 Funding requests | Once a year with the owner's sign-off; the instalment schedule depends on the owner. | §4 |
| W9 Reserve from rent | Case by case, as the owner decides (the plan's frequency). | §4.1 |
| W10 Agency advances | Yes: the agency may pay the tax on the owner's behalf (owner advance framework). | P0.4 |
| W11 Grouped payments | One payment to the DGI can cover several owners; it is allocated to their tax files. | P0.4 |
| W12 Receipts | Per taxable asset. | P0.4 |
| W13 Arrears | The DGI account statement ("fiche de compte") lists the yearly payments and the arrears. An owner may agree an arrears deferral plan with the DGI: due within 6 months, renewable once; the platform records the plan and recalculates the instalments. | P1.x |
| W14 Disputes | Handled by the agency. | P1.x |
| W15 Owner documents | Tax notices, declarations, payment receipts, tax status certificates (attestation de situation fiscale) and similar. | §7.2 |
| W16 Mandate end | Open obligations transfer only with the owner's agreement. | §5.6 |
| Withholding and commission | The agency's commission is on the full rent (100%), withholding included (corrected 2026-12-20; first answer was the money received). | P1.1 |
| Fiscal year | 2026 is the current fiscal year: its historical data is loaded, and 2027 is being prepared. | §8 |
| Owner sign-off | Portal approval is enough; owners without portal access approve through an SMS or WhatsApp link. | §4.2 |
| Tolerance | None. Any amount change needs owner re-approval; the agency is notified to request it. | §4 |
| Order of deductions | The tax set-aside comes before advance recovery. | §4.3 |
| Year-end surplus | Released to the owner. | §4.4 |
| Owner refusal | The agency negotiates, then continues with an approved plan or ends the tax mandate. | §4.4 |
| Separate bank account | No. | §4 |
| Supplementary declaration events | Property changes (status, primary or secondary ownership) and lease changes, per CGI article 177. Internal target 30 days by default (agency setting); statutory deadline kept separately. | §5.5 |
| Mid-year rent change | Affects next year's tax only. | §5.3 |
| Ownership transfer | The 1 January owner owes the whole year; the buyer and notary are also liable until the mutation completes. | §5.6 |
| Fee scale | Decree 2024-1115 article 9, calculated per slice; the scale is a cap, the agency may discount or waive. | §5.4 |
| Calendar | Confirmed by the DGI communiqué of 27 October 2023: individuals declare 1 October – 15 November of N−1; companies on 15 January; DGE/DME on 10, 15 or 20 January by sector; instalments 4 × 25% for individuals, 2 × 50% for individual enterprises and companies; no rolling statutory deadline for a supplementary declaration. | §5.5, §6.1 |
| Individual enterprise rates | 4% IRF and 11% IPF, like companies. | §3.0 |
| TVHA | 2% on rental value in 2025; 0.2% on market value from 2026 (2026 fiscal annex), for all classifications. | §3.1 |
| Who files | The agency prepares and files every declaration on the owner's behalf. | §6.1, §10 P1.3 |
| Yearly review (W2) | Every property gets a fiscal review each year. An individual owner's property with no change needs no filing: the review outcome is "No filing required". Companies and legal entities file every year. | §5.5, §10 P1.3 |
| Increment order | Confirmed as in §10: P0.2 (fiscal year, dossiers, assessments, obligations) next; the declaration workflow stays in P1.3, which builds on the dossiers. | §10 |
| Country abstraction | Every country rule lives in the country pack; the code knows only generic shapes (§3.2). Done as P0.2b, before P0.3 step 3. | §3.2, §10 |
| Notice amounts | Stored as one line per tax (`tax.tax_notice_lines`), not as a JSON map, so they can be queried and reported. | §3.2 |
| Classification | Pre-filled from the owner type (joint tenancy counts as a company); the agency changes it where needed. It only feeds estimates and never blocks saving; the DGI notice is final. | §3.0 |

## 10. Increments

| # | Increment | Content | Size |
|---|---|---|---|
| P0.0 | Fix and freeze | Fix the installment job lookup (`consolidated_tax_installments.go:163`); add `tax:manage` and split writes; remove FE mock screens and `/property-taxes/*` calls | Small |
| P0.1 | Fiscal profiles + rule sets | TaxpayerProfile reshape, PropertyFiscalProfile, TaxableAsset; versioned rule sets with verification status in the country pack | Medium |
| P0.2 | Dossiers, assessments, obligations | FiscalYear, AnnualTaxDossier, assessments, obligation calendar job; migration §8 steps 2-5; Tax dossiers and Assessments tabs | Medium |
| P0.2b | **Country pack abstraction** | §3.2: taxes as rule-set components with notice lines (`tax.tax_notice_lines`, fixed columns dropped); taxpayer categories, subcategories and their mappings as a versioned pack entry; authority name, identifier label and tax centres from the pack, neutral `authority_*` fields; currency from the country; per-country merge migration and a guard test over every country; old record form's jurisdiction bug | Medium |
| P0.2c | **Classification, valuation, four amounts** | §3.3: `other` component; occupancy and land regime on the fiscal profile (proposed from leases, confirmed by the agency), structured exemptions; catalog entries per classification and the five base kinds; `EstimateTax` per classification and per unit for mixed property; estimated, assessed, outstanding and disputed per tax file and line. Rates verified against the 2026 fiscal annex | Large |
| P0.3 | **Deduction plan + tax reserve** | Funding plan versions and owner sign-off (portal, or SMS/WhatsApp link with one-time code); owner `tax_reserve` ledger bucket; `tax_reserved` in the funds read model; statement lines; funding requests | Large |
| P0.4 | Payment Center integration | `tax_reserve` funding source, allocation to obligations, receipts; retire `tax.installment.due` → expense | Medium |
| P1.0 | DGI documents read automatically (§6.4) | DOC-a: OCR sidecar returns line positions; document classifier; tax notice extractor; upload on the tax file with review and apply. DOC-b: payment receipt and DGI account statement extractors, matching by article number, reconciliation. DOC-c: batch intake queue and review screen, 2026 history through it. DOC-d: withholding receipt and certificate extraction for WH-c | Large |
| P1.1 | Renter withholding at source (§6.2), promoted to now | WH-a: pack entry, lease opt-in (form, PATCH, the three imports; lease type derived from the unit type). WH-b: `rent_withholding` invoice line, rent notice deduction, commission on the full rent taken from the cash received. WH-c: `tax.withholdings` and proof requests with due dates from the owner's instalments, document upload and verification, Withholding tab. WH-d: daily check, one official request letter and its sending, `tax.credits` applied to the owner's tax file | Large |
| P1.2 | **Impact engine v1** | Consumers for rent amendment, renewal, activation, termination, move-in/out, engagement start/end, assessment recorded; River recompute job; impact notes; plan change proposals | Medium |
| P1.3 | Declarations, fees, owner reports | Declaration workflow: one declaration per parcel (IRF, IPF and TVHA together), kinds `initial`, `annual`, `supplementary`, review outcome `annual_review_only`, statuses fiscal_review_scheduled → declaration_required or no_filing_required → in_preparation → awaiting_approval → ready_for_submission → submitted → acknowledged, with effective date, discovery date, target fiscal year, statutory deadline, internal target, submission and acknowledgement; internal targets and reminders from the rule set's internal calendar; fee scale on engagements and the forgone fees report in the agency's workflow; owner annual statement; owner portal Tax Center v2 | Medium |
| P2.1 | Impact engine v2 | Change of use, owner-occupation, ownership transfer (four parties, mutation tracking), renovation, rate-change bulk recompute; property event type alignment | Medium |
| P2.2 | Disputes and exemptions | TaxDispute, relief, exemptions on fiscal profiles | Medium |
| P2.3 | DGI integration | Provider interface; manual stays fully functional | External dependency |
| P2.4 | Retire old model | Drop `tax.tax_accounts`, `tax.property_assessments`, `tax.tax_exemptions` after export; with them go the old module's XOF defaults for an empty currency (repository helpers `money`, `pgCurrency`, `moneyJSON` and the column defaults), deferred from P0.2b | Small |

### Implementation status

**P0.1 implemented** (branch `feat/tax-fiscal-profiles`), with the product owner's extensions of 14 December 2026.

- `tax.property_tax_accounts` is the taxpayer profile in place (same ids): `taxpayer_type` (pre-filled from the owner record, nullable only for an owner with no type, changeable by the agency), `dge_dme_sector` (optional), `tax_regime`, `origin` (`manual`, `import`) and an optional declaration fee override.
- The taxpayer classification and each fiscal profile version's `asset_holding` feed estimates only; `ResolveRateCategory` and `EstimateTax` resolve the pair and answer with an error code when an input is missing or inconsistent, while saving is never blocked (§3.0).
- Country rules are a versioned catalog (`tax.rules_catalog`, with its `tax.rules_context`); the yearly rule sets for 2025, 2026 and 2027 are the resolver's output and each rule names its catalog entry. `GET /tax/rules-catalog` exposes the catalog read only. Estimates carry `projection`, their `basis` and the DGI-authoritative note; TVHA uses the base the rule specifies (§3.1).
- `tax.property_fiscal_profiles` is effective-dated; a change closes the current row the day before the new one starts and never edits facts; every version after the first records `change_reason`, `created_by` and `created_at`. `tax.taxable_assets` and `tax.taxable_asset_properties` link an asset to several properties or units. All three tables have forced row-level security.
- The Côte d'Ivoire pack carries rule sets for 2026 and 2027, all `unverified`: rates in basis points (IRF, IPF, TVHA), the fee scale (decree 2024-1115, article 9, per slice, VAT 18%, agency policies allowed), the supplementary triggers (CGI article 177), the statutory calendar snapshot with concrete dates, the internal calendar, legal references and `official_extensions`. The pack's `calendar_template` generates any year's snapshot.
- The agency can charge the declaration fee at the scale, at a discount or not at all (`tax.declaration_fee.*`, owner override on the profile); the forgone fees report lists what it gives up per owner and property.
- `RuleSet.CanDriveAutomation()` is false unless the rule set is `verified` with who and when. Nothing consumes automation yet; `EstimateTax` produces labelled projections only.
- Endpoints: fiscal profiles, taxable assets, rule sets, fee preview and the forgone fees report under `/api/v1/tax/*` (reads `tax:view`, writes `tax:manage`).
**P0.2 backend implemented** (branch `feat/tax-dossiers`, API 1.53.0, migration `20261219072036_tax_fiscal_years_and_dossiers.sql`).

- `tax.fiscal_years` (one per tenant, country and year, with the rule set of that year) and `tax.annual_dossiers` (one per taxable asset and 1 January taxpayer; current owner, registered taxpayer and funding party start as that taxpayer; mutation status; origin), both with forced row-level security.
- `POST /tax/fiscal-years` opens a year, or refreshes an open one, from the active tax engagements: a missing taxpayer profile is created with the classification pre-filled from the owner, a property without a taxable asset gets a parcel named after it, and what the same taxpayer still owed on the asset at the end of the previous year is carried forward. Opening is manual for now; a periodic opening job can follow.
- `tax.tax_notices` holds the DGI notice as the assessment (amounts per tax, currency, source, verification) and `tax.tax_installments` the obligations (dossier, source notice, source). `POST /tax/notices` records a notice and creates its instalments from the year's calendar (4 × 25% for individuals, 2 × 50% for individual enterprises and legal entities, the last taking the rounding remainder); one notice per tax file at a time, and `PATCH /tax/notices/{id}` cancels it with its unpaid instalments. An unknown taxpayer type keeps the notice and returns a warning instead of instalments.
- `GET /tax/dossiers` (paged, search, notice missing or recorded), `GET /tax/dossiers/{id}` and `GET /tax/obligations` (paged, status, due before). An unpaid instalment past its due date reads as overdue; nothing has to mark it.
- Screens (branch `feat/tax-file-screens`): Tax files in the Tax menu (between Declarations and Taxpayers). The list per fiscal year opens a year that is not open yet, searches owner and property, filters on notice missing or recorded, and pages on the server; it shows the notice, paid, still owed (with last year's arrears) and the next due date or overdue count. The tax file shows the taxpayer, asset and properties, totals, the DGI notice (record it with IRF, IPF, TVHA and penalties as on the document, or cancel it) and the instalments with their status. Live e2e test `tests/e2e/live/tax-files.live.ts`.
- The daily installment-due sweep skips instalments of a tax file (decided 2026-12-19): they raise no `tax.installment.due` and draft no owner expense. They are shown on the tax file and paid when the agency pays them, from the owner's tax reserve once P0.3 and P0.4 land. Instalments without a tax file keep the old path until P0.4 retires it.
- Deferred, with their increment: `tax.fiscal_year.opened` and `tax.assessment.recorded` events (P1.2, their first consumer); a notice covering several assets (W5); comparing the notice with the estimate on the tax file screen; linking previously imported declarations, instalments and payments to tax files (§8 steps 3 to 5) with the `tax_records` import re-pointed to tax files.

**P0.3 part A implemented** (branch `feat/tax-funding-plans`, API 1.54.0, migrations `20261219085129_tax_funding_plans.sql` and `20261219085130_ledger_owner_tax_reserve_bucket.sql`).

- `tax.funding_plans` and `tax.funding_plan_versions` (forced row-level security). Versions follow §4.2: draft, proposed, approved, active, superseded, terminated, rejected, withdrawn; only one version is in negotiation at a time and a proposed version is never edited. Approval in the owner portal records the portal user, time, IP and version; an approved version whose `effective_from` is reached becomes active and supersedes the previous one. `termination_handling` (`release_to_owner`, `apply_to_obligations`) is stored on each version. New permission `tax:plan_propose`.
- Owner tax reserve: `owner_bucket = tax_reserve` on owner ledger legs. A set-aside posts two owner legs that net to zero (out of available funds, into the reserve; categories `owner_tax_reserve` and `owner_tax_reserve_release` for a release), so the balance does not move and the reserve is read from the ledger. The funds read model returns `tax_reserved` and `available = balance + deferred − in_progress − tax_reserved`; the payout and advance funds checks exclude the reserve. Each movement is a `reserve_held` statement line.
- Not yet: deductions hooked into rent allocation and payouts (step 3), funding requests, approval by SMS or WhatsApp link with a one-time code, the owner notification on proposal, a daily job activating versions approved before their start, the owner withdrawing an approval. Vendor payments and expense approval have no available-funds check today, so the reserve is protected where the payout and advance checks apply. Open questions W8 and W10 are modelled as version fields.
- The declaration model of §3 and the workflow of §10 P1.3 are design only; implementation is P1.3. Today's Declarations screen (yearly tax records with instalment payments) stays until then.
- P0.1 screens (branch `feat/tax-fiscal-ui`): the Tax menu reads Overview, Declarations, Taxpayers and Reports; taxpayer profile card on the taxpayer detail; agency default declaration fee in Agency configuration; Reports gains Declaration fees (owners paged, most forgone first, search on owner and property, active owners by default with inactive ones counted and badged, deleted owners left out) and Tax rates. Owners are named with their title where the agency shows titles.

**P1.1 WH-a implemented** (branch `feat/tax-renter-withholding`, 2026-12-20).

- Catalog entry `ci.withholding.rent_at_source.v1` (12% for the individual rate category, 15% for individual enterprises and companies; renters company, association, government; no lease type filter; proofs and `credits_components` irf and ipf), resolved into each rule set as `rent_withholding`; merge migration `20261220065213`.
- `rental.leases.withholding_from` and `withholding_to` (migration `20261220065454`); set on create and PATCH (`rent_withholding`, `{"from": null}` clears), checked against the rule for the renter type and lease type, re-checked when the renter or the lease type changes. `GET /leases/withholding-rule` gives the rule to the lease form.
- The three lease imports read `withholds_tax` and `withholding_from`; a refused row creates its lease without withholding and reports a warning. A lease created without a lease type takes it from the unit's type.
- Screens: the switch on the new lease form (company-type renters only, with the rate by owner), a withholding card on the lease page.
- WH-b: the recurring rent invoice gets a `rent_withholding` line for a period the renter withholds (the rate of the property owner: the tax profile's category, else the owner type's), the rent notice shows it as a deduction under the rent, and commission is on the full rent (`Invoice.RentCommissionBase` grosses the cash rent portion up; the poster, the reconciliation and credit application share it). An owner whose rate cannot be resolved stops the invoice rather than billing the gross.
- WH-c: `tax.withholding_proofs` and `tax.withholding_proof_documents` (migration `20261220083208`). Proof requests are derived from the rent invoices' `rent_withholding` lines each time they are listed (no copy of the withheld amounts: the invoices are the source), one per lease, owner and due date. The due date is the first instalment date of the owner's instalment category (pack calendar) on or after the day the renter must pay the authority (the remittance day of the month after the rent period): for a company owner January and February are due on 15 March, March to July on 15 June, and later months on the next 15 March. Requests no invoice backs any more are removed while still expected and without documents. Documents are files uploaded through the files module, attached under a proof code; every required code gives `received`, and the agency then verifies (locked). Withholding tab under Tax; API 1.61.0. The owner statement data carries the withheld amount per renter and site, and its fallback commission is on the full rent.
- WH-d: the official request (`withholding_proof_request` templates for email, SMS and WhatsApp in French and English; email, then WhatsApp or else SMS; each message logged in `tax.withholding_proof_requests`), sent once by a daily River job (08:00 UTC) when the owner's instalment date passed with documents missing, or by hand from the Withholding tab; no reminders. Verifying a proof creates `tax.tax_credits` rows (one per fiscal year of the rent covered, on the property and owner, against the pack's `credits_components`) and the request becomes credited; tax file totals subtract credits from what remains. The owner account statement template (`owner_account_statement_modern.hbs`, uploaded per agency) shows a "Retenue locataire" column when there is withholding. API 1.62.0.
- Not yet: the owner's own tax file instalment dates (the pack calendar is used), credits applied to specific instalments (they reduce the file's total outstanding), the first invoice's prepaid rent (withholding is applied from the first recurring invoice), several owners with different rates on one property (the owner/agency split posts to the property owner only), proof tracking (WH-c), requests and owner credits (WH-d).
