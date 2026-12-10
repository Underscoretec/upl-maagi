# Salutation (civilité) on renters, owners and representatives

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal, format agreed with the product owner: a salutation column in the renter and owner import files, stored as a code, printed per language on documents. |
| 0.2 | 2026-12-06 | Company representatives follow the same rule, printed as "SCI X, représentée par M. Y". |
| 0.3 | 2026-12-06 | Import columns fixed by the product owner: `owner_salutation`, `owner_manager_salutation`, `renter_salutation`. The renter column applies to the renter, or to the representative when the renter is a company. Fields renamed to `salutation` / `manager_salutation`. |
| 0.4 | 2026-12-06 | Naming settled: `salutation` in the database and API (avoids confusion with the renter's `job_title`); templates keep the existing `civility` placeholder, filled from it, plus `representative_civility`; screens say "Title" (EN) and "Civilité" (FR). |
| 0.5 | 2026-12-06 | Prospects get `salutation` and the import column `prospect_salutation` (unknown value: empty plus row warning). It is copied to the renter on conversion unless the renter already has one, and fills the proforma `civility` (`prospect.civility`, `tenant.civility`). |

> **Status: BUILT on `feat/agency-workflows-wave1` (2026-12-06).** Part of the agency workflows wave.
> Replaces the backlog row "Salutation (title)". Not yet in this pass: new template versions to print
> the salutation on rent notices, receipts and owner statements (the data is supplied; the lease
> contract already prints `civility`), and the renter
> account statement.

## 1. Problem

Renters, owners and the people who represent them have no salutation, so rent notices, statements,
receipts and contracts cannot address them as "M." or "Mme". Some owners are represented (companies,
fiduciaries, trusts, partnerships, joint ownership); for them the salutation belongs to the
representative (the owner's manager), not to the owner.

## 2. Import columns

Three new columns:

| Column | File | Applies to |
|--------|------|------------|
| `owner_salutation` | Owners | The owner, when the owner is a person. |
| `owner_manager_salutation` | Owners | The owner's manager / representative (`manager_name`), for represented owners: company, fiduciary, trust, partnership, joint ownership. |
| `renter_salutation` | Renters | The renter when the renter is a person; the representative (`contact_person_name`) when the renter is a company. The company name stays in its own field. |

### 2.1 Values

| In the file | Stored |
|-------------|--------|
| `M`, `M.`, `Monsieur`, `Mr` | `mr` |
| `Mme`, `Madame`, `Mrs` | `mrs` |
| `Mlle`, `Mademoiselle`, `Miss` | `miss` |
| `Dr`, `Docteur` | `dr` |
| `Me`, `Maître` | `me` |
| `Pr`, `Professeur` | `pr` |
| Empty | No salutation. |

Case, accents and a trailing dot don't matter.

### 2.2 Warnings (the row is still imported)

- An unknown value: stored empty, warning.
- `owner_salutation` on a represented owner (a company has no salutation): ignored, warning.
- `owner_manager_salutation` with no manager name on the row: ignored, warning.

## 3. Storage

| Party | Field | Meaning |
|-------|-------|---------|
| Owner | `salutation` | The owner, when a person. |
| Owner | `manager_salutation` | The owner's manager / representative. |
| Renter | `salutation` | The renter when a person; the contact person when a company. |

All nullable codes. API reads and writes use the same snake_case names.

### 3.1 Naming

| Where | Name | Why |
|-------|------|-----|
| Database and API | `salutation`, `manager_salutation` | Matches the import columns; `title` would be confused with the renter's existing `job_title`. |
| Templates | `civility` (existing), `representative_civility` (new) | The French lease contract already prints `{{data.tenant.civility}}` before an individual renter's name; the lease contract and proforma assemblers fill it with an empty string today. They fill it from `salutation`, in the document language, so the contract prints "M." / "Mme" with no template change. `representative_civility` is filled from `manager_salutation` (owners) or `salutation` (company renters). |
| Screens | "Title" (EN), "Civilité" (FR) | The natural word for users; the technical name stays out of the UI. |

Not to be confused with the archived templates' `data.salutation`, which was a letter greeting
("Madame, Monsieur,") and is not used by current templates.

## 4. Display

| Code | French | English |
|------|--------|---------|
| mr | M. | Mr |
| mrs | Mme | Mrs |
| miss | Mlle | Miss |
| dr | Dr | Dr |
| me | Me | (none) |
| pr | Pr | Prof. |

- A person: "Mme Affoué Kouamé".
- A represented owner or a company renter is addressed through its representative:
  "SCI Kncig, représentée par M. Kouassi" (French), "SCI Kncig, represented by Mr Kouassi" (English).
- Forms: a "Title" / "Civilité" select next to the person's name, or next to the manager / contact
  person's name for represented owners and company renters.

## 5. Increments

One increment: migration, domain and API, import mapping with warnings (three columns), forms, template
variables, and updated import template files.
