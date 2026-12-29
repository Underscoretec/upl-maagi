# Owner and renter onboarding redesign: categories, legal forms, fiscal identity, representation and succession

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-12-20 | First version. Maps the product proposal "Owner, renter & succession onboarding" (v3 working proposal, 32 pages) onto the codebase, adds what it leaves out (the five import formats), records the product owner's decisions and splits the work into increments O1 to O6. |
| 0.2 | 2026-12-20 | Answers to Q1, Q3 and Q4. SCI rate by subtype: SCI de location immobilière takes the individual rate (12%), the other subtypes and an unknown subtype take the company rate (15%). KCRA's eight SCIs are migrated as SCI de location immobilière. A succession owner without a tax profile defaults to 12% and the agency can change it. No review task for company renters (53 of the 100 KCRA company renters have no active lease). Q2 stays open. |
| 0.3 | 2026-12-20 | Answer to Q2: an individual enterprise renter withholds tax on rent like a company. All open questions are answered. |
| 0.4 | 2026-12-20 | The SCI kind shipped ahead of O2 as a taxpayer subcategory of the company category on the tax profile (`sci_location`, `sci_construction_vente`, `sci_copropriete`, `sci_gestion`), with the withholding rule's `rate_category_by_subcategory`; O2 keeps the legal form on the owner and no longer adds an SCI subtype there. O1 serves the categories as the pack's `owner_category` and `renter_category` UI schemas (existing endpoint) and leaves `succession` to O5. |
| 0.5 | 2026-12-20 | O1 implemented (§12). |
| 0.6 | 2026-12-20 | O2 implemented (§12). The `sci_subtype` import column moves to O3 (it writes the tax profile, which O3 makes part of onboarding). |
| 0.7 | 2026-12-20 | Product owner rule: no country-specific behaviour outside the country pack. Category and legal form labels, aliases and the hidden indivision option move to the pack; the API and imports check values against the agency's country; the SCI name backfill only runs where the country offers SCI (§4, §12). |
| 0.8 | 2026-12-20 | O3 implemented (§12): owner tax number on the tax profile only, renter tax number, format from the pack (`party_tax_identity`). Decisions: no historical copy of owner tax numbers (none recorded; the planned re-import starts from an empty agency); the renter tax number is stored unencrypted (public, like the agency's NCC); import columns wait for the import template update. |
| 0.9 | 2026-12-20 | Product owner answers: the FNE (normalized electronic invoice) does not require the renter's NCC on invoices; the NCC is required when the renter withholds (pack rule `requires_renter_tax_number`, catalog `ci.withholding.rent_at_source.v4`). |
| 0.10 | 2026-12-20 | The kind of SCI is chosen on the owner form (written to the tax profile). O4 split: O4a owner representatives implemented (§12); O4b renter contact and lease party roles next. `manager_name` kept as the mirror of the primary legal representative, so naming queries and documents are unchanged. |
| 0.11 | 2026-12-20 | O4b-1 implemented (§12): lease party roles and named persons; lease parties are saved again (they were not since the move off GORM). O4b split: O4b-2 renter contact and representative next. |
| 0.12 | 2026-12-20 | O4b-2 implemented (§12): renter representatives (legal representative, authorized signatory, contact) in their own table; `contact_person_name` kept as their mirror. |
| 0.13 | 2026-12-20 | O5 backend implemented (§12): succession category, succession cases, payout hold in the Payment Center, indivision reviews in My Work, events. The owner onboarding UI proposal (17-page design, 20 December 2026) is reviewed for the screens: its "estate with missing NCC: do not infer a withholding rate" is overruled by D5 (12% by default). |
| 0.14 | 2026-12-20 | Postal address (§3.7, increment O3b) asked by the product owner for Côte d'Ivoire: owners and organisation renters. Generic platform value whose parts, print format and one-line parsing come from the country pack. Deleted owners get `deleted_at` again; the import keeps `owner_tax_id` whatever the engagements. |
| 0.15 | 2026-12-20 | Owner onboarding design v2 (21 pages): postal address as kind + lines + locality + country (§3.7, replaces zone/box/city); legal forms with their full designation and SA grouped with its governance (pack only, stored codes unchanged); SCI kind descriptions (catalog v5); representative capacity (pack list). Q5 answered: postal address optional for now. |
| 0.16 | 2026-12-20 | Owner directory redesign (§3.8) from the product owner's owners list proposal (10 pages); joint ownership (indivision) is a category of its own again, offered alongside succession, and the My Work "Confirm the succession" review is dropped (supersedes D1); imported successions are created verified (no checks on import). |

## 1. Summary

Owner and renter onboarding mixes four things that must stay apart: who a party is (a person or an organisation), how it is organised (legal form, SCI subtype), how it is taxed (NCC, taxpayer category, regime) and the roles it holds (owner, renter, representative, signatory, payee). The mix causes inconsistent labels, hides individual enterprises and SCIs, stores the tax number with identity documents, conflates every kind of representative into one field and records inheritances as an "indivision" legal identity. The tax module depends on these values: the taxpayer category of a new tax profile, the renter withholding rate and proof due dates when an owner has no tax profile, and the renter types allowed to withhold.

The proposal's design principle is adopted: **separate who a party is, how it is organised, how it is taxed and the rights or roles it holds.** This document keeps the current owner and renter tables (a shared party table is deferred, §10) and changes them in six increments: shared categories (O1), legal forms and SCI subtypes (O2), one fiscal identity (O3), representation and lease party roles (O4), succession (O5) and real steps in the lease wizard (O6).

### 1.1 Decisions (product owner, 2026-12-20)

| ID | Decision |
|---|---|
| D1 | The four KCRA indivision owners are inheritances: each becomes a succession through a review task, never an automatic conversion. |
| D2 | The withholding rate follows the owner: 12% for a private individual or an SCI de location immobilière; 15% for a company, an individual enterprise or an SCI of any other subtype (construction-vente, copropriété, gestion). An SCI whose subtype is unknown is never blocked and takes 15% until the agency sets the subtype. The SCI subtype to rate mapping lives in the country pack. KCRA's eight SCIs are SCIs de location immobilière (Q1). |
| D5 | A succession owner without a tax profile takes the individual rate (12%); the agency changes it through the owner's tax profile when needed (Q3). |
| D6 | No review task to reclassify company renters as individual enterprises. The category changes when the agency edits the renter or a re-import supplies `legal_form` (Q4). |
| D3 | The shared party table (one identity table behind owners, renters and prospects, with deduplication) is deferred until after O1 to O6. |
| D4 | Trust and partnership are not offered in Côte d'Ivoire. KCRA has none; existing records elsewhere keep working. |

## 2. What the code does today

KCRA (dev copy, 2026-12-20): 103 individual owners, 8 company owners (all SCIs by name, each with a representative), 4 indivision owners (5 properties; every name points to an inheritance), no trust or partnership owner, no owner tax number recorded; 510 individual and 100 company renters; no property with several owners.

| Topic | Today | Where |
|---|---|---|
| Owner types | `individual`, `company`, `trust`, `partnership`, `joint_tenancy` in the Go enum, `Validate()` and a database CHECK; labels Individuel / Société / Fiducie / Partenariat / Indivision, plus an unused `corporate` "Entreprise" label | `owner/domain/owner.go:15-19,189-197`; CHECK `owners_owner_type_check`; `fr/owner.json:57-69` |
| Renter types | `individual`, `company`, `association`, `government`; labels Individuel / Entreprise / Association / Gouvernement; no CHECK | `rental/domain/renter.go:18-21`; `fr/renters.json:52-55` |
| Tax categories | Particulier, Entreprise individuelle, Société (personne morale), grande et moyenne entreprise; an individual enterprise is never a default because no owner type maps to it | country pack `taxpayer.categories` |
| SCI and legal forms | No legal form on owners or renters. The country pack already lists business legal forms (entreprise individuelle, SARL, SA, SAS, GIE, SCI…) in the `business_registration` UI schema, used for the agency's own registration | `configs/reference/country_profiles.json` `ui_schemas.business_registration` |
| Tax number | Owner: `tax_id_encrypted` (plus a legacy plaintext `tax_id`), shown as "Numéro Fiscal" among identity documents. Tax profile: the NCC as `account_number`. Nothing keeps them in step. Renters: no tax number at all | `owner.go:72-76`; `OwnerCreateView.vue:284-330`; `tax/domain/property_tax_account.go:52-91` |
| Representatives | One `manager_name` + `manager_salutation` serves as legal representative ("SCI X, représentée par…"), message addressee, and, under other labels, trustee, managing partner, indivision contact and an optional "contact désigné" for individuals. No signatory. Renters: `contact_person_name` only | `owner_addressed.go:21-26`; `fr/owner.json:1302-1308` |
| Indivision | One owner record (group name, required representative); no co-owners. `owner.property_owners` has shares but nothing ties them to an indivision | `schema.sql` `owner.property_owners` |
| Lease wizard | `/leases/create` renders every section on one page; the five-step bar only displays progress and shows "Financier" active from the start in direct mode; a fixed 26rem summary panel shares the card | `CreateLeaseForm.vue:47,54-82`; `createLeaseSteps.ts` |
| Form configuration | `GET /settings/ui-schemas[/{name}]` exists and resolves schemas from the country pack (closed field vocabulary) | `internal/shared/customizations/ui_schema.go` |

**Bug found on the way:** the tax statement and declaration queries use the company name only for `company` and `joint_tenancy`; a trust or partnership owner prints as a first and last name (`tax_statement_service.go:630`, `tax_declaration.sql:164`). Fixed in O1.

## 3. Target model

### 3.1 Shared categories (O1)

One vocabulary for owners, renters and prospects. The category is a stable code; its label comes from the country pack and the translations.

| Code | fr-CI | en | Legal identity | Owner | Renter |
|---|---|---|---|---|---|
| `individual` | Particulier | Private individual | natural person | yes | yes |
| `individual_enterprise` | Entreprise individuelle | Sole proprietorship | natural person (business registration) | yes | yes |
| `company` | Société | Company | legal entity; legal form required | yes | yes |
| `nonprofit` | Association / ONG | Association / NGO | legal entity | yes | yes |
| `public_body` | Organisme public | Public institution | legal entity | yes | yes |
| `other_organization` | Autre organisation | Other organization | legal entity; review | yes | yes |
| `succession` | Succession / Ayants droit | Estate / successors | collective account (O5), not a person | CI owners only | no |

- Renter `association` becomes `nonprofit` and `government` becomes `public_body` (data migration, same meaning).
- Owner `trust`, `partnership` and `joint_tenancy` stay valid stored values so no record breaks, but the country pack does not offer them in Côte d'Ivoire (D4). `joint_tenancy` records are reviewed into successions (D1, O5).
- The country pack lists the categories enabled per role (`party.categories`), with labels; forms and imports read that list. The Go enum, `Validate()` and the database CHECK accept the union of codes.
- The legal identity of each category is fixed by the platform (natural person or legal entity, succession separately), not by the pack, because the tax module and naming depend on it.

### 3.2 Legal form (O2) and SCI kind (shipped)

- Owners and renters of an organisation category get `legal_form` (code from the pack's legal-form catalog, reusing the existing `business_registration` list, which gains `sci`).
- **SCI kind (shipped 2026-12-20, ahead of O2).** The kinds from DGI note 035 of 8 July 2024 decide how an SCI is taxed, so they live on the tax profile, as subcategories of the company category: `sci_location` (location immobilière), `sci_construction_vente`, `sci_copropriete`, `sci_gestion`. No subcategory means the kind is not known yet.
- **Tax rate choice (D2):** the renter withholding rule's `rate_category_by_subcategory` gives a subcategory its own rate category, ahead of the category's. Côte d'Ivoire: `sci_location` pays `individual` (12%); the other kinds and an SCI without a subcategory pay `legal_entity` (15%). Changing it is a pack change (versioned catalog entry), not a code change. Nothing is blocked while the kind is unknown.
- KCRA's eight SCIs let their own property (Q1): their tax profiles take the subcategory `sci_location` (seven have a profile; the inactive one has none). O2's migration sets `legal_form = sci` from the name; when O2 lands, a company profile with an SCI subcategory can only belong to an owner whose legal form is `sci`.
- Out of scope here (§10): per-associate fiscal attribution for SCI de copropriété, rental activity per unit (unfurnished, furnished long or short stay).

### 3.3 One fiscal identity (O3)

- The tax profile (`tax.property_tax_accounts`, the taxpayer profile) holds the NCC, taxpayer category, regime and tax centre. The owner form gets a "Profil fiscal" step (identity → fiscal profile → contact and access, as in the proposal's mockups) that writes the tax profile.
- The owner's `tax_id_encrypted` is migrated into the tax profile's NCC (created when missing, origin `migration`) and then only read for compatibility; the plaintext `tax_id` column is dropped after the copy is verified. KCRA has no owner tax numbers, so the migration is a no-op there.
- The default taxpayer category follows the category: `individual` → Particulier, `individual_enterprise` → Entreprise individuelle (new: today it is never a default), organisations → Société. An existing confirmed category is never overwritten.
- Renters of an organisation or individual-enterprise category get an encrypted `tax_number` (NCC) and the registration number they already have. It is optional at onboarding and asked for where it matters: the withholding switch on a lease and the withholding proofs (the DGI receipt carries the payer's NCC).
- Identity documents (CNI, passport, residence permit) stay with the person; the NCC is never shown among them again.

### 3.4 Representation and lease party roles (O4)

| Role | fr | Meaning | Today |
|---|---|---|---|
| `legal_representative` | Représentant légal / Gérant | Represents an organisation; legal naming "SCI X, représentée par…" | `manager_name` |
| `authorized_signatory` | Signataire habilité | Signs mandates and approvals within a verified authority | none |
| `contact` | Contact principal | Receives communications | `manager_name` (by label) |
| `payee` | Bénéficiaire des versements | Receives payouts to a verified account | bank accounts only |

- New table `owner.party_roles` (tenant-scoped, FORCE RLS): owner or renter id, role, a person (name, title, phone, email, or a link to an existing owner or renter), primary flag, effective dates, verification status and evidence file. One active primary per role.
- Migration: each `manager_name` becomes the `legal_representative` and the `contact` of its owner (same person); naming and `AddressedAs` read the roles, falling back to `manager_name` until it is dropped. Renter `contact_person_name` becomes the renter's `contact`.
- Lease parties get explicit roles (already partly modelled as additional parties): primary renter, co-renter, guarantor, occupant (not a debtor), legal representative, authorized signatory, third-party payer, billing contact. Example from the proposal: a company rents a villa for an executive: the company is renter and payer, the executive is occupant, a third person signs.

### 3.5 Succession (O5)

- `succession` owners are collective accounts: one owner record with a display label ("Ayants droit de feu Kouassi Bernard"), one primary representative (role `contact` + `legal_representative` or `mandataire`), optional deceased name and death date, succession status (`pending`, `verified`, `disputed`), optional number of heirs. No heir rows or shares are required (CI default); an optional heir register can come later.
- New table `owner.succession_cases`: owner id, deceased name, death date, discovery date, status, evidence files, notes.
- Payouts to a succession whose representative's authority or payee is not verified are held: a `disbursement_restriction` checked by the Payment Center before releasing an owner payout, with the reason and release criteria; the Control Center lists held balances. Collections, statements and tax files continue unchanged (the tax file keeps the registered taxpayer of 1 January).
- "Déclarer le décès" on an existing owner opens a succession case and a review task; it changes no ownership, payee, liability or engagement by itself.
- KCRA's four indivisions (D1): each gets a review task "Confirmer la succession"; when the agency confirms, the owner becomes a `succession` with its current representative as primary representative. Nothing changes before confirmation.
- Events: `owner.death_reported`, `owner.succession_opened`, `owner.representative_changed`, `owner.payout_restriction_released` (bound to the owner stream). River jobs, not Temporal (Temporal runs in production only).

### 3.6 Property ownership modes (deferred detail)

The proposal's ownership modes (sole full ownership, indivision, indivision successorale, split ownership, other) belong on the property–owner link (`owner.property_owners.ownership_type`, which exists with other values). O5 adds `succession` there for the converted records; the full set and a joint-owner share editor for non-inherited indivision are deferred (§10) since KCRA has no property with several owners.

### 3.7 Postal address (O3b)

The product owner asks for the postal address of owners and of organisation renters in Côte d'Ivoire, where mail goes to a post office box ("08 BP 2422 Abidjan 08") rather than to a street. KCRA's 52 owner addresses are all of that kind, typed on one line in the street field.

- A **postal address** is a platform value with parts named by the country pack and a printed line: `{"fields": {"kind": "po_box", "line1": "01 BP 2456", "locality": "Abidjan 01"}, "line": "01 BP 2456 Abidjan 01"}`. The platform knows no country's parts.
- The pack's UI schema `postal_address` declares the parts (fields with labels, `required`, `validation`, select options; Côte d'Ivoire per the design v2: kind PO box or street address, address line 1, line 2 for an apartment, floor or care-of, postal locality, and for an address abroad region, postal code and country — the agency's by default), the print templates (`format`, or `formats` per kind through `format_by`; one template line per printed line, a part left empty drops its placeholder and an empty line is dropped), the one-line reading `parse` with `parse_values` (a PO box typed on one line reads as kind po_box, as typed: leading zeros kept) and `parties`: who is asked for it (`owner`, `renter_organization`). A country without the schema asks no postal address. "Provide address later" leaves it empty, shown as pending.
- Stored as `postal_address jsonb` on `owner.owners` and `rental.renters` (the unused `owner.owners.address` and `mailing_address` columns stay as they are until the namespace clean-up).
- API: `postal_address` on owner and renter create, update and responses. A request sends the parts or only `line`, which is then read with the pack's `parse`; parts are checked against the pack, and the line is rebuilt from `format`. Refusal: `400 invalid_postal_address`.
- Optional for now (Q5): a missing postal address never blocks a save; screens show it as missing information for the parties the pack names. To revisit once the data is cleaned up.
- Imports: `legacy_combo` reads a new `owner_postal_address` and `renter_postal_address` column; an `owner_address_street` value that matches the pack's `parse` fills the postal address instead of the street (KCRA's one-line BP addresses).
- Screens: the owner wizard and owner edit (all categories), the renter form and the lease form's new renter (organisation categories), with the parts side by side and the printed line as preview.

### 3.8 Owner directory (owners list)

The product owner's owners list proposal (December 2026, 10 pages) replaces the list screen; the backend gives it what it needs.

- **Names.** The legal name (`company_name`, or first and last name) is never changed for display. New optional `owners.display_name` (curated by the agency) is shown when set; otherwise the screens derive a display name by removing a recognised leading prefix (whole words, case and spacing ignored) and fall back to the legal name when nothing distinctive remains. The prefixes come from the country pack (UI schema `party_name_prefixes`, Côte d'Ivoire: AYANTS DROIT, AYANT DROIT, SUCCESSION, HOIRIE, INDIVISION); initials also skip the pack's legal form abbreviations (SCI, SARL...). Avatar colour from the owner id. Never infer a category from a prefix.
- **Categories.** Joint ownership (indivision, `joint_tenancy`) is offered again beside succession: both are real categories, set at onboarding. Category options gain `short_translations` for tables ("Association" rather than "Association / NGO"). The My Work review of indivisions (D1) is dropped.
- **Search** covers legal name, display name, owner reference, email, phone (digits only) and representatives' names, accent-insensitive (French search helpers).
- **Filters** (`GET /owners`): categories (several), status, primary contact (assigned, missing, or a name), properties (with, without), engagement (rental, tax, sales, none), tax profile (complete, incomplete, missing), payout account (configured, missing), identity documents (complete, incomplete). Engagement, tax profile and payout account come from their modules through ports (owner id sets), not cross-schema joins. Document expiry is not recorded, so "expired" is not offered yet.
- **Rows** carry the primary contact (the primary contact role, else the primary legal representative; a natural person without one is their own contact) with name, title and phone, and the property count.
- **Portfolio counts** (`GET /owners/summary`): all, active, inactive and the count per category, over the agency's whole portfolio (not the filtered list).
- **Bulk actions** reuse existing endpoints (status change, export of the selected ids, owner groups); each record is checked and the outcome reported per record.
- **Imports.** An imported succession is created verified with its representative verified: no evidence or verification step for migrated estates, so its payouts are not held. Optional `owner_deceased_name` and `owner_death_date` (YYYY-MM-DD) columns fill the case. The combo import also reads `owner_manager_capacity`, `owner_sci_kind` (to the tax profile: location, construction-vente, copropriete or gestion) and `renter_tax_number`; a value the country does not have is left empty with a row warning.

## 4. Country pack

**Rule (product owner, 2026-12-20): no country-specific behaviour outside the country pack.** The platform knows the category codes, which of them are natural persons, the old codes it still reads (`association`, `government`, `corporate`) and the shape of a legal form code. Everything a country decides lives in its pack: the categories and legal forms it offers, their labels, the spellings agencies use (`aliases`), options accepted but not offered (`hidden`), tax rules. The API and the imports check owner and renter values against the agency's country; a country whose pack declares no list falls back to the platform codes.

The categories offered per role are two UI schemas of the country pack, `owner_category` and `renter_category`, each one `category` select whose options carry their French and English labels. Forms read them through the existing `GET /settings/ui-schemas/{name}`; a country without them gets the platform's list (the six codes of §3.1). `succession` joins the owner list in O5. Côte d'Ivoire:

```yaml
ui_schemas.owner_category / renter_category:   # translations, aliases (input spellings), hidden
  individual:            { fr: Particulier, en: Private individual, aliases: [Individuel, Personne physique] }
  individual_enterprise: { fr: Entreprise individuelle, en: Sole proprietorship, aliases: [EI, Entrepreneur individuel] }
  company:               { fr: Société, en: Company, aliases: [Entreprise, Personne morale] }
  nonprofit:             { fr: Association / ONG, en: Association / NGO, aliases: [Association, ONG] }
  public_body:           { fr: Organisme public, en: Public institution, aliases: [Gouvernement, État, Administration, Ambassade] }
  other_organization:    { fr: Autre organisation, en: Other organization, aliases: [Autre] }
  joint_tenancy:         { fr: Indivision, hidden: true }   # owners only: imports keep indivisions for the O5 review
business_registration.legal_form.sci: { aliases: [S.C.I, Société civile immobilière] }
legal_forms:                       # O2: ui_schemas.business_registration options gain sci
# taxpayer.categories (tax catalog, shipped): legal_entity subcategories sci_location, sci_construction_vente,
# sci_copropriete, sci_gestion
# withholding.rent_at_source (tax catalog, shipped): rate_category_by_subcategory { sci_location: individual }
```

The tax pack's `taxpayer.categories` gains `default_for_party_category` (individual_enterprise → `individual_enterprise`), and the renter withholding rule's `renter_types` becomes `[company, nonprofit, public_body, individual_enterprise]` (Q2).

## 5. Tax module impact

| Code | Change |
|---|---|
| `LegalIdentityOfOwnerType` | Map the new categories; `succession` is its own identity, treated as a natural person for rates (12%) unless the tax profile says otherwise (D5) |
| `TaxpayerCategories.DefaultFor` | Default by party category (individual enterprise gets its own category) |
| `RentWithholdingRateBps`, proof due dates | The tax profile's subcategory when the rule maps it (shipped: SCI kind, D2), else its category, else the party category's default |
| Renter withholding eligibility | Renter types from the pack (`nonprofit`, `public_body` replace `association`, `government`) |
| Owner naming in SQL (`owner_type = 'individual'`, company/joint_tenancy lists in about ten queries) | Use the legal identity (natural person or not) instead of literal codes; fixes the trust/partnership naming bug |
| NCC | Read from the tax profile only (O3); the DGI document reading (tax P1.0) matches documents by NCC, so O3 comes first |

## 6. Imports (not covered by the proposal)

**The combined legacy format (`legacy_combo`) is the one agencies use to move from their old system (product owner, 2026-12-20)**, so every new field must reach it first. State after O3: `owner_type`, `renter_type` (country labels), `owner_legal_form`, `renter_legal_form` and `owner_tax_id` (to the owner's tax profile in the agency's country) are read; `renter_tax_number` and the SCI kind (`owner_sci_subtype`, to the tax profile subcategory) remain, with the import template update before the planned re-import.

Five import formats carry party identity: owner, renter, combined legacy, lease onboarding and lease. Rules for all: old files keep working; new columns are optional; values are matched without accents or case; an unknown value is a row warning, not a failure, unless the column is required.

| Column (owner / combined `owner_`) | Values and behaviour |
|---|---|
| `owner_type` | New codes and French aliases: particulier, entreprise individuelle / EI, société, association / ONG, organisme public, autre, succession / ayants droit. Old codes accepted: `individual`, `company`, `trust`, `partnership`; `joint_tenancy` / indivision is imported as is and gets the succession review task (D1). |
| `legal_form` (new) | Pack catalog code or label (SARL, SA, SAS, SCI…); for `company`, inferred as `sci` when the name starts with "SCI" and the column is empty. |
| `sci_subtype` (new) | construction-vente, copropriété, gestion, location; written to the owner's tax profile as the subcategory; empty leaves it unknown. |
| `tax_id` / `owner_tax_id` | Now written to the tax profile's NCC (O3), never to identity documents. |
| `taxpayer_category`, `tax_regime`, `tax_centre` (new, optional) | Written to the tax profile when given. |
| `manager_name` / `owner_manager_name` | Becomes the legal representative and contact (O4). |
| `signatory_name`, `signatory_phone`, `contact_name`, `contact_phone` (new) | Separate roles when the file has them. |
| `deceased_name`, `death_date`, `succession_status`, `heir_count` (new) | For `succession` owners (O5). |

| Column (renter / combined `renter_` / lease formats) | Values and behaviour |
|---|---|
| `renter_type` | Same categories (no succession); old `association` → `nonprofit`, `government` → `public_body`, `company` stays `company`; a `legal_form` of `entreprise_individuelle` (or EI) on the row sets `individual_enterprise`. No review task (D6). |
| `legal_form`, `renter_tax_number` (new) | As for owners; the NCC feeds withholding checks. |
| `contact_person_name` | Becomes the renter's contact role. |
| `occupant_name`, `guarantor_name`, `signatory_name`, `payer_name` (new, lease formats) | Lease party roles (O4). |

The import templates, field mapper suggestions and the import report list the new columns and their warnings.

## 7. Data migration

| Today | Becomes | KCRA |
|---|---|---|
| Owner `individual` | `individual`; taxpayer category unchanged | 103 |
| Owner `company` | `company`; `legal_form = sci` when the name says SCI, subtype `location` (12%) | 8 (all SCI de location immobilière) |
| Owner `trust` / `partnership` | Unchanged values; not offered in CI; review task where present | 0 |
| Owner `joint_tenancy` | Unchanged until reviewed; review task "Confirmer la succession" (D1) | 4 |
| `manager_name` | Legal representative + contact roles | 12 |
| Owner `tax_id_encrypted` | Tax profile NCC | 0 |
| Renter `association` / `government` | `nonprofit` / `public_body` | 0 |
| Renter `company` | Unchanged; no review task (D6) | 100 (47 with an active lease) |
| Renter `contact_person_name` | Contact role | as recorded |

Every migration is idempotent and runs as `migration_role`; reclassifications that need a judgement are review tasks, never automatic.

## 8. Screens

- **Owner creation**: three steps (Identité → Profil fiscal → Coordonnées et accès). Step 1 shows the pack's categories as cards; the identity fields adapt (person names, or official name + legal form + SCI subtype + RCCM; succession: label, deceased, status, representative). Email and bank details are asked only when needed for portal access or payouts.
- **Owner detail**: a Representatives card (roles, verification), a Fiscal profile card (from the tax profile), a Succession card for successions (status, evidence, payout restriction).
- **Renter creation and the lease form's new renter**: the same categories (no succession), legal form and NCC for organisations and individual enterprises, the contact role.
- **Lease wizard (O6)**: real steps — Parties et bien → Conditions → Financier → Approbation (prospect) → Contrat — each its own page with Next and Back, validation per step, a clickable stepper for completed steps; the summary panel moves under the form below 1280px and can be folded.

## 9. Increments

| Increment | Content | Tests |
|---|---|---|
| O1 | Shared categories: pack `party.categories`, owner and renter enums and CHECK (union), renter `association`/`government` migration, labels from the pack (Particulier everywhere), owner and renter forms, imports accept new codes and aliases, tax module mapping (legal identity, default category, withholding renter types), owner naming by legal identity (fixes trust/partnership naming) | Unit (mapping, validation), migration down/up, import fixtures, smoke, live (forms in French and English) |
| O2 | Legal form on owners and renters; `sci` in the pack's legal forms; KCRA SCI legal-form migration; import columns (`legal_form`, `sci_subtype` to the tax profile). SCI kind and rate shipped ahead (D2) | Unit (rate fallback), migration, import, live |
| O3 | One fiscal identity: Profil fiscal step, owner NCC migrated to the tax profile, default category by party category, renter NCC, withholding screens ask for it; plaintext `tax_id` dropped after verification; import column `sci_subtype` (to the tax profile subcategory) | Integration (migration copy, encryption), live |
| O4 | `owner.party_roles`; manager and contact person migrated; naming and addressee from roles; signatory; lease party roles; import columns | Integration, live |
| O5 | Succession: category, `owner.succession_cases`, death report, payout restriction in the Payment Center, Control Center list, events; KCRA indivision review tasks | Integration (restriction blocks payout), smoke, live |
| O6 | Lease wizard steps and layout | Vitest, live |

O1 to O3 come before the tax module's P0.2c (classification and valuation) and P1.0 (DGI documents), which depend on the taxpayer category and a single NCC.

## 10. Deferred

- A shared party table for owners, renters and prospects, with deduplication (D3).
- SCI de copropriété fiscal attribution per associate and documented contributions; associate register.
- Rental activity per unit (unfurnished, furnished long or short stay) and its tax and invoicing effects; joins the tax module's P0.2c classification.
- Ownership modes beyond sole ownership and succession (non-inherited indivision with shares, split ownership).
- Optional heir register and individual payouts to heirs.

## 11. Open questions

| ID | Question | Answer |
|---|---|---|
| Q1 | Should the migration set the subtype of KCRA's eight SCIs to `location`? | **Answered:** yes. SCI de location immobilière takes 12%, the other subtypes 15% (D2). |
| Q2 | Does an individual enterprise renter withhold tax on rent like a company? | **Answered:** yes. Added to the pack's `renter_types`. |
| Q3 | Which rate applies to a succession owner without a tax profile? | **Answered:** 12%, and the agency handles exceptions through the tax profile (D5). |
| Q5 | Is the postal address required for owners and organisation renters in Côte d'Ivoire? | **Answered:** optional for now; to revisit once the data is cleaned up (after the re-import). |
| Q4 | Review tasks to find individual enterprises among the 100 KCRA company renters? | **Answered:** no. 53 have no active lease, and names give no reliable signal (one active renter starts with "Ets"), so nothing is pre-filled from names. Import `legal_form` fills it when present (D6). |

The proposal's workshop questions (succession evidence, authority, funds held, SCI classification, IRF/IPF per subtype, FNE) stay open with the agency and the tax authority; their answers become pack entries and tests, not code.

## 12. Implementation status

**SCI rate (shipped ahead, branch `feat/tax-sci-withholding-rate`, API 1.62.1).** Company taxpayer category subcategories `sci_location`, `sci_construction_vente`, `sci_copropriete`, `sci_gestion`; renter withholding `rate_category_by_subcategory` (`sci_location` → individual, 12%), read from the same tax profile as the category, ahead of it. Catalog entries `ci.taxpayer.categories.v2` and `ci.withholding.rent_at_source.v2`, merge migration `20261220114224`. KCRA's seven SCI tax profiles take the subcategory from the tax profile screen (no data migration).

**O1 implemented** (branch `feat/party-onboarding-redesign`, API 1.63.0).

- `internal/shared/domain/party_category.go`: the six categories, the three kept owner categories, natural person versus organisation, and `ParsePartyCategory` (codes, old codes, French and English labels, case and accents ignored).
- Owners: `OwnerType` constants, `IsPerson`, `Validate` (names for natural persons, company name for organisations, union of codes), naming, salutation and addressee by natural person; `owner_type` accepted on update; unknown category → `invalid_party_category`.
- Renters: the six categories (old `association` and `government` still scan), sole proprietors named as persons, `renter_type` and `company_name` accepted on update, the category checked in the service so the lease form's new renter and the imports refuse an unknown one too.
- Migration `20261220115722_party_categories.sql`: `renter_type` widened to `varchar(30)`, old renter codes renamed, renter CHECK (NOT VALID), owner CHECK on the union, `chk_owner_name` by natural person.
- SQL naming and salutation in about thirty queries use "not a natural person" (`NOT IN ('individual', 'individual_enterprise')`) instead of literal lists; tax statements and reports name trusts and partnerships by company name (the bug of §2).
- Tax: `LegalIdentityOfOwnerType` by category; taxpayer categories gain `default_for_party_categories` (a sole proprietor owner defaults to Entreprise individuelle, 15%); withholding `renter_types` are every category but `individual`. Catalog entries `ci.taxpayer.categories.v3` and `ci.withholding.rent_at_source.v3`, merge migration `20261220120221`.
- Pack forms: UI schemas `owner_category` and `renter_category` (migration `20261220120229`); a country without them gets the platform list.
- Imports: the five formats read `owner_type` / `renter_type` through one helper; templates and examples list the new codes and labels.
- Screens: category pickers from the pack on owner and renter creation and edit, the lease form's new renter and list filters; labels Particulier, Entreprise individuelle, Société, Association / ONG, Organisme public, Autre organisation.
- Tests: shared and owner domain units, renter request and import helper units, tax rate and default category units, migration down/up tests, SQL snapshots; smoke `scripts/ops/smoke-e2e-party-categories.sh`.

**O2 implemented** (branch `feat/party-onboarding-redesign`, API 1.64.0).

- `owner.owners.legal_form` and `rental.renters.legal_form` (code shape checked by a CHECK), migration `20261220124700_party_legal_form.sql`: company owners and renters named "SCI ..." get `sci` (KCRA's eight SCIs on the dev copy); the Côte d'Ivoire legal forms gain `sci`.
- `internal/shared/domain/legal_form.go`: `ParseLegalForm` (codes and labels such as "S.C.I", "SARL", "Entreprise individuelle") and the code shape; the pack's `business_registration` list says which forms a country offers.
- Owners and renters: `legal_form` on create, update and responses; organisations only (cleared for a natural person, also when the category changes to one); `invalid_legal_form` for a value that cannot be a code.
- Tax: a taxpayer subcategory may list `legal_forms`; the SCI kinds list `sci`, so an SCI kind needs an owner whose legal form is SCI (`tax.taxpayer.subcategory_legal_form`). Catalog entry `ci.taxpayer.categories.v4`, merge migration `20261220125656`.
- Imports: `legal_form` (owner, renter, lease onboarding, lease) and `owner_legal_form` / `renter_legal_form` (combined); an unknown value is left empty with the row warning `warning_legal_form_unknown`.
- Screens: a legal form picker from the pack on owner and renter forms for organisation categories, shown on the detail pages.
- Not done: a re-import does not update the legal form of an owner it finds already created (only new owners get it); `sci_subtype` import column moved to O3.

**Country pack as the only source of country behaviour** (2026-12-20, API 1.65.0).

- `internal/shared/customizations/party_vocabulary.go`: a country's vocabulary from its pack UI schemas (categories per role, legal forms, translations, aliases, hidden options), matching inputs once folded (case, accents, dots); `PartyVocabularyResolver`, implemented in the tenant module over the country pack reader and registered at startup (missing → startup fails).
- The shared parsers keep only codes and old codes; the French labels and aliases moved to the Côte d'Ivoire pack.
- Owners (facade) and renters (service, so the lease form's new renter too) parse and check `owner_type`, `renter_type` and `legal_form` with the agency's vocabulary; a stored value is kept on update. The five imports resolve the vocabulary once per row and carry it in the context.
- `GET /settings/ui-schemas/{name}` options carry `translations` and `hidden`; screens show the pack label first and hide hidden options unless stored.
- The SCI legal form backfill only runs in agencies whose country offers `sci`.

**O3 implemented** (branch `feat/party-onboarding-redesign`, API 1.66.0).

- Country pack UI schema `party_tax_identity` (field `tax_number`: label, hint, format; Côte d'Ivoire: the NCC as for the agency's own legal details), migration `20261220143623_party_tax_identity.sql`; `PartyVocabulary.TaxNumber` normalizes (trim, upper case, single spaces) and checks the format; `invalid_tax_number`.
- Owners: `tax_id` on create and update goes to the owner's tax profile in the agency's country (`PropertyTaxAccountService.SetOwnerTaxNumber`: created with the category pre-filled when missing, replaced, cleared on ""), through the owner module's `OwnerTaxIdentity` port; it is no longer encrypted into the owner record. Before, an owner update ignored the tax number.
- Renters: `rental.renters.tax_number` (unencrypted: public), for every category but `individual`; create, update, lease new renter.
- Withholding proofs carry `renter_tax_number`; screens ask for it on the lease withholding card and show it on the proofs.
- Country leaks removed on the way: the combined legacy import and the owner import no longer default a tax profile to `CI`.
- Not done: historical copy of `owner.owners.tax_id_encrypted` (none recorded; re-import from an empty agency planned); dropping the plaintext `tax_id` column; import columns (`renter_tax_number`, `sci_subtype`), with the import template update.
- Pre-existing country-specific code found while checking, outside this redesign: date formats and localization defaults per country (`shared/domain`), mobile money countries (`payment_provider_credential_service.go`), dial codes (`payment_link_wiring.go`), capital currency (`agency_document_details.go`), jurisdiction names (`tax/domain/property_tax_account.go`). Candidates for the country pack.

**Renter tax number before withholding** (2026-12-20, API 1.67.0). The withholding rule's `requires_renter_tax_number` (Côte d'Ivoire: true) refuses withholding on a lease whose renter has no tax number (`rental.lease.withholding_needs_tax_number`), on create, update and the lease imports (lease kept without withholding, row warning). The lease withholding card asks for the number and keeps Save disabled until it is recorded. Not enforced: clearing a renter's tax number while one of its leases withholds. The FNE does not require the renter's NCC on invoices (product owner).

**Kind of SCI on the owner form** (2026-12-20, API 1.68.0). When the legal form has kinds in the country pack (taxpayer subcategories listing it in `legal_forms`), the owner form asks for it; `taxpayer_subcategory` on owner create and update goes to the owner's tax profile in the agency's country (`SetOwnerTaxSubcategory`, created when missing) and is checked by the tax rules; the owner detail shows it. Asked for by the product owner after a review of the owner form.

**O4a implemented: owner representatives** (2026-12-20, API 1.69.0).

- `owner.party_roles` (FORCE RLS), migration `20261220153757_owner_party_roles.sql`: role, title, name, phone, email, primary (one active primary per role, unique index), effective dates, verification status, evidence file, notes. Backfill: organisation managers → primary legal representative and contact; a person's designated contact → contact (KCRA dev copy: 8 SCIs and 4 indivisions).
- `manager_name` / `manager_salutation` mirror the primary legal representative (contact for a natural person), maintained in the same transaction by the repository; the owner form's manager fields feed the roles (`SyncFromManager`). Naming queries and documents unchanged.
- API `GET/POST /owners/{id}/representatives`, `PATCH/DELETE /owners/{id}/representatives/{representative_id}` (verify/reject by action).
- Screens: representatives card on the owner page; the owner form's representative block reworked (layout polish asked by the product owner).
- Tests: domain unit, repository integration (primary switch, mirror, RLS), migration down/up, smoke `scripts/ops/smoke-e2e-owner-representatives.sh`, live `owner-representatives.live.ts`.
- Next, O4b: renter `contact_person_name` → renter contact; explicit lease party roles (occupant, guarantor, signatory, third-party payer, billing contact); import columns with the import template update. The signatory is recorded but not yet used by mandate signing.

**O4b-1 implemented: lease party roles and named persons** (2026-12-20, API 1.70.0).

- Migration `20261220155507_lease_party_roles.sql`: `rental.lease_parties.renter_id` nullable; `salutation`, `full_name`, `phone`, `email`; a party is a renter or a named person (CHECK); roles `legal_representative`, `authorized_signatory`, `third_party_payer`, `billing_contact` added. `primary_renter` and `co_renter` owe the rent and must be renters (domain rule).
- Bug fixed: adding or changing a lease party answered success but was never saved (the lease writer does not persist parties since the move off GORM). Parties are now written to their own table through sqlc (`CreateLeaseParty`, `UpdateLeasePartyDetails`); the lease row is saved only when the primary renter changes.
- API: `POST /leases/{id}/parties` takes `renter_id` or a person (`full_name`, `salutation`, `phone`, `email`); `PATCH` changes the person fields; refusals give `400 rental.lease.party_invalid`. The spec's lease party schemas were corrected to the real fields and roles.
- Screens: Parties card on the lease page (add a renter or a person, edit, remove).
- Tests: domain unit, service unit, repository integration, migration down/up, smoke `scripts/ops/smoke-e2e-lease-parties.sh`, live `lease-parties.live.ts`.
- Next, O4b-2: renter `contact_person_name` → renter contact; a company renter's legal representative; import columns with the import template update.

**O4b-2 implemented: renter representatives** (2026-12-20, API 1.71.0).

- `rental.renter_party_roles` (FORCE RLS), migration `20261220161848_renter_party_roles.sql`, same shape as `owner.party_roles` with the roles `legal_representative`, `authorized_signatory` (signs the lease and its amendments) and `contact`. Backfill: an organisation's `contact_person_name` → primary legal representative and contact (its `salutation` as title); a natural person's → contact (KCRA dev copy: one company renter).
- `contact_person_name` mirrors the primary legal representative (contact for a natural person) and, for an organisation, `salutation` that person's title (an organisation's salutation is its contact person's), maintained in the same transaction by the repository; renter create and update feed the roles (`SyncFromContactPerson`). Naming (`TitledName`, `AddressedAs`) and documents unchanged.
- API `GET/POST /renters/{id}/representatives`, `PATCH/DELETE /renters/{id}/representatives/{representative_id}`; changes need the renters write permission.
- Tests: domain unit, service unit (sync), repository integration (primary switch, mirror, RLS), migration down/up, smoke `scripts/ops/smoke-e2e-renter-representatives.sh`, live `renter-representatives.live.ts`.
- Not yet: the lease imports do not fill representatives beyond `contact_person_name` (with the import template update); the signatory is recorded but not yet used by lease signing.

**O5 implemented (backend): successions** (2026-12-20, API 1.72.0).

- Category `succession` (shared party category, owners only): named by its label (`company_name`), representative (`manager_name`) required; legal identity natural person for tax (D5, 12% by default). Country pack: CI `owner_category` option "Succession / Ayants droit" (aliases Ayants droit, Hoirie); migrations `20261220170739_owner_succession.sql` (owner type CHECK, `owner.succession_cases`, FORCE RLS) and `20261220170812_ci_succession_owner_category.sql`.
- `owner.succession_cases`: one per owner; deceased title and name, date of death, date reported, status (pending, verified, disputed), number of heirs, notes. API `GET/PUT/PATCH /owners/{id}/succession` (report a death, record, verify/dispute/reopen by action). An owner created as, or changed into, a succession gets a pending case. Confirming an indivision is the owner update (`owner_type` succession); its representative is already the primary legal representative (O4a).
- Payout hold: the financial module asks the owner module (`PayoutHoldChecker`) before money goes out to an owner (`mark_deposited`, disbursement payments): a succession is paid once its case is verified and its primary legal representative is verified; otherwise `400 financial.disbursement.payout_held`. Statements, collections and the disbursement itself carry on. The Payment Center lists held successions (`payout_held`, with the owner's balance), and so does My Work.
- Indivisions: each `joint_tenancy` owner appears in My Work as "Confirm the succession" until the agency changes its category (read from the owners; no task rows, nothing changes before the agency acts, D1).
- Events `owner.succession_opened`, `owner.succession_status_changed` (outbox, bound to `owner-events`).
- Tests: domain unit (validation, hold rule), disbursement hold unit, repository integration (one case per owner, outbox event, lists, RLS), migration down/up, smoke `scripts/ops/smoke-e2e-owner-succession.sh`.
- Not yet: evidence files on the case; the Control Center list (the Payment Center and My Work carry the held payouts); the property–owner ownership mode `succession`; a hold on owner advances (only disbursements are held); import columns (`deceased_name`, `death_date`, `succession_status`, `heir_count`) with the import template update; screens (O5 UI, with the owner onboarding UI polish).

**O3b implemented (backend): postal address** (2026-12-20, API 1.73.0).

- Shared `PostalAddress {fields, line}`; the pack's UI schema gains `format`, `parse` and `parties` (served by `GET /settings/ui-schemas/{name}`). CI pack `postal_address`: zone, box (required), city (required), format `{zone} BP {box} {city} {zone}`, a one-line reading for imports, asked of owners and organisation renters (migration `20261220174454_ci_postal_address.sql`).
- `postal_address jsonb` on `owner.owners` and `rental.renters` (migration `20261220174532_party_postal_address.sql`); owner and renter create/update/responses and a lease's `new_renter`; `400 invalid_postal_address`.
- `legacy_combo`: `owner_postal_address`, `renter_postal_address`; a box in `owner_address_street` moves to the postal address (unit test on KCRA's shapes).
- Fixes found on the way: deleted owners get `deleted_at` again (77 dev rows filled by migration `20261220173605`), deleting a deleted owner answers 404; a person's designated contact is kept on create; `owner_tax_id` is recorded whatever the engagements.
- Tests: pack/vocabulary unit, import unit, owner and renter repository round trips, migration down/up, smoke `scripts/ops/smoke-e2e-party-postal-address.sh`.
- Next: screens (owner wizard and edit, renter form, new renter on a lease); documents (owner statement, invoice addressee block) print the line; Q5.

**Owner onboarding design v2 (backend)** (2026-12-20, API 1.74.0).

- Postal address second shape (migration `20261220182143_ci_postal_address_lines.sql`): kind, lines, locality, region, postal code, country; printing per kind, line-aware.
- Legal forms: option `descriptions` (full French designation), `aliases` served; `option_groups` with `group`/`variant_translations` show the two SA forms as SA then governance (migration `20261220182408`). Stored codes unchanged.
- SCI kinds: subcategory `descriptions` (catalog `ci.taxpayer.categories.v5`).
- Representative capacity: `owner.party_roles.capacity` (migration `20261220182555`), pack list `representative_capacity` (migration `20261220183011`), owner `manager_capacity`; documents do not print it yet.
- Screens: one reusable dropdown (white menu, 10 px radius, blue check on a pale blue selected row, 40/56–60 px rows, 360 px max height, keyboard, flips upward; search for legal forms), used across the owner and renter forms.




