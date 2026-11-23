# Lease Agreement Document Template — High-Level Design

**Status:** Initial / placeholder (2026-11-11). Establishes the token model and the generate-then-sign flow for the lease agreement document. The runtime template + assembler are Phase 5 of the [prospect-to-renter migration](../portal/prospect-to-renter/prospect-to-renter-architecture.md#91-phased-migration-as-is--target); this doc is the design + token contract.
**Source sample (under source control):** [`source/Contrat_final_valide_Renouvellement_de_bail_2025_POOL_FINANCES.pdf`](./source/Contrat_final_valide_Renouvellement_de_bail_2025_POOL_FINANCES.pdf) — a **commercial lease renewal (avenant à usage professionnel)**, Côte d'Ivoire. A *renewal* was the available sample; the **first-lease contract is the related base variant** (same parties/property/rent tokens, minus the renewal-specific recitals).
**Fixes (see architecture §8.3):** the workflow currently emits an orphan `document_type = "lease_agreement"` with no assembler/template; the lease document type is **`TypeLease` ("lease")**. Target: align the output to `lease` and register the template below.

---

## Revision History
| Date | Change |
|------|--------|
| 2026-11-11 | Initial. Token model + form-field mapping derived from the POOL FINANCES renewal sample; placeholder template; generate→sign flow. |

---

## 1. Flow (high level)

```
create_lease:  lease form  → fill tokens → render UNSIGNED lease agreement (document_type=lease)
   (operator may edit terms; the document regenerates)
sign:          capture signature → attach the SIGNED lease agreement (uploaded / e-sign later)
```

**Assumption (per request):** the **lease form content drives the template** — the operator fills the form, the system fills the template tokens and renders the PDF to be signed. Most tokens are **already known** (agency profile, owner, property/unit, rent/deposit, tenant-from-prospect — decision #4 "streamlined"); the form only *confirms or completes* the rest (usage, dates, representative names, company details, special conditions).

## 2. Token model

Derived from the sample. Grouped; `{{…}}` are template tokens. A token's **source** shows where the value comes from (so the form only captures what isn't already known).

### 2.1 Regulatory / agency header
| Token | Sample | Source |
|---|---|---|
| `{{agency.agrement_arrete}}` | N°1800044/MCLU/CAB/CAPPI/DK du 12/11/2018 | tenant/agency profile |
| `{{agency.name}}` / `{{agency.legal_form}}` / `{{agency.capital}}` | AGIRE Group / SARL / 2 000 000 FCFA | tenant/agency profile |
| `{{agency.registered_office}}` / `{{agency.rccm}}` / `{{agency.postal_box}}` | Cocody II Plateaux … / CI-ABJ-2005-B-3439 / 22 BP 278 | tenant/agency profile |
| `{{agency.phone}}` / `{{agency.mobile}}` / `{{agency.email}}` | 27 22 41 00 16 / 07 09 024 024 / assistante@… | tenant/agency profile |
| `{{agency.representative}}` (Gérant) | KOUAME Koutou René | tenant/agency profile |

### 2.2 Bailleur / Propriétaire (owner — agency acts as mandatary)
| Token | Sample | Source |
|---|---|---|
| `{{owner.name}}` | YAPO Assamoi Robert | property owner |
| `{{owner.capacity}}` (propriétaire / mandant) | propriétaire | property owner |

### 2.3 Preneur (tenant — individual or company)
| Token | Sample | Source |
|---|---|---|
| `{{tenant.name}}` | POOL FINANCES | renter (from prospect) |
| `{{tenant.kind}}` (individual \| company) | company | form |
| `{{tenant.legal_form}}` / `{{tenant.capital}}` / `{{tenant.rccm}}` | SARL / 1 000 000 FCFA / CI-ABJ-03-2021-B12-04856 | form (company only) |
| `{{tenant.registered_office}}` / `{{tenant.email}}` | Cocody Riviera Palmeraie / … | renter / form |
| `{{tenant.representative}}` | EBOAHUN AYAWO & DIARRASSOUBA KANIGUY CHARLES | form (company only) |

### 2.4 Property / premises
| Token | Sample | Source |
|---|---|---|
| `{{property.description}}` | local au 1er étage d'un immeuble R+3 | property/unit |
| `{{property.location}}` | Cocody Riviera Palmeraie | property/unit |
| `{{lease.usage}}` (professionnel \| habitation) | professionnel | form |

### 2.5 Lease terms
| Token | Sample | Source |
|---|---|---|
| `{{lease.duration}}` | 01 année | lease terms |
| `{{lease.start_date}}` / `{{lease.end_date}}` | 1er mars 2025 / 28 février 2026 | lease terms |
| `{{lease.renewal_clause}}` | tacite reconduction | lease terms |
| **Renewal-only:** `{{original.registration_date}}` / `{{original.registre}}` / `{{original.folio}}` / `{{original.bordereau}}` | 13 déc 2023 / n°02 / 28 / 428/10 | prior lease |

### 2.6 Rent
| Token | Sample | Source |
|---|---|---|
| `{{rent.amount_figures}}` / `{{rent.amount_words}}` | 120 000 / cent vingt mille | lease terms (+ amount-in-words helper) |
| `{{rent.currency}}` | Francs CFA | lease terms |
| **Renewal-only:** `{{rent.previous_amount}}` / `{{rent.revision_date}}` | 110 000 / 1er juin 2024 | prior lease |

### 2.7 Fees / registration (CIV) — **ties to the first-invoice fee catalog**
| Token | Sample rule | Source |
|---|---|---|
| `{{fees.registration_rate}}` (droits d'enregistrement) | loyer annuel × 2,5% (+ timbres) | **L1 country pack (CIV) fee catalog** |
| `{{fees.agency_rate}}` (honoraires) | loyer annuel × 1,5% | **L1/L2 fee catalog** |
| `{{fees.borne_by}}` | PRENEUR | lease policy |

> **Consistency invariant:** these clauses and the **first invoice's fee lines** must come from the **same L0→L3 composition** (the CIV pack, registration track `enregistrement` vs `legalisation`). The contract and the invoice are two renderings of one resolved rule set — they must never disagree. This is the concrete tie between the lease document and first-invoice config.

### 2.8 Execution / signature
| Token | Sample | Source |
|---|---|---|
| `{{execution.place}}` / `{{execution.date}}` / `{{execution.copies}}` | ABIDJAN / 28 mars 2025 / 3 exemplaires | form / system |
| `{{execution.mention}}` | lu et approuvé | template constant |
| signature blocks | LE BAILLEUR / LE PRENEUR | render |

## 3. Form fields the `create_lease` form must capture

Everything in §2 sourced as **form** (the rest is auto-filled and shown read-only): `tenant.kind` and company details (legal form, capital, RCCM, representative) when the tenant is a company; `lease.usage`; dates / duration / renewal clause if not defaulted; registration track (drives the fee tokens + the first-invoice fees); special conditions free text. These fields also feed Phase 2's "real terms" for the first invoice — **one form, two artefacts** (contract + invoice) from the same inputs.

## 4. Template variants

- **Base first-lease contract** (`lease`, residential / professional) — the primary target.
- **Renewal / avenant** (the sample) — adds §2.5/§2.6 renewal recitals; a later variant.
- **Localization** — FR first (the market); EN later. Country-specific clauses (the agrément header, registration rules) come from the L1 pack, so the template is **country-aware**, not hardcoded.

## 5. Templates (follow the established `.hbs` pattern)

Two Handlebars templates follow the same pattern as the other agency documents (`.hbs` + `_sample.json`, `{{data.*}}` tokens, branding injected from tenant settings — see [TEMPLATES.md](./TEMPLATES.md)). They can be **imported manually** once the `lease` document type is confirmed:

| Template | File | Sample | Notes |
|---|---|---|---|
| **Lease contract** (pending base) | [`contrat_bail.hbs`](./contrat_bail.hbs) | [`contrat_bail_sample.json`](./contrat_bail_sample.json) | Placeholder CIV base contract — refine against a real first-lease sample |
| **Lease renewal** (current example) | [`renouvellement_bail.hbs`](./renouvellement_bail.hbs) | [`renouvellement_bail_sample.json`](./renouvellement_bail_sample.json) | Mirrors the POOL FINANCES renewal PDF |

> **Token convention.** The runtime templates prefix every token with `data.` (e.g. `{{data.agency.name}}`), and the `_sample.json` is the `data` payload (the §2 tables show the logical fields; TEMPLATES.md ▸ Lease Agreement is the authoritative `data.*` contract). Branding (`logo_url`, `primary_color`) is injected separately.

Phase 5 registers these as `lease` document templates with an assembler binding `data.*` to lease / property / renter / L0→L3 config data, rendered via the documents module.

## 6. Open items

- Amount-in-words helper (FR) for `{{rent.amount_words}}` — reuse the invoice's `amount-in-words`.
- Individual vs company tenant branches in the template.
- Registration-track fee resolution shared with the first invoice (don't duplicate the percentages — resolve from the pack).
- E-signature (later): today "attach signed contract URL / upload"; design intent is an online sign link for the prospect that completes conversion.
