# Move-out: exit inspection (état des lieux) and final settlement (solde de tout compte)

## Revision history

| Date | Version | Notes |
|---|---|---|
| 2026-10-23 | 0.1 | Initial proposal — a single "deposit-decision surface" (assessment + MoveOutDecision aggregate + barème + governance). |
| 2026-10-23 | 0.2 | Reframed around real agency samples: **decouple** the exit inspection (renter-filled, two-party-signed condition report) from the final settlement (agency-initiated "solde de tout compte"). Two artifacts, two flows. Added renter-involvement design and the Ressources/Dépenses settlement model. |
| 2026-10-23 | 0.3 | Locked the open decisions (see §0). Both capture modes; **typed-acknowledgement** signatures + captured-image/PDF-upload fallback; receivable is **event-only**; utilities **manual**; **no owner involvement and no formal dispute state** (agency handles disputes operationally); barème **seeded in the L1 country pack with L2 additions** (by-code merge); the entry-vs-exit comparison is **folded into the signed exit report** (no standalone comparison document). Phasing trimmed accordingly. |
| 2026-10-24 | 0.3 — SHIPPED | Implemented and merged (PR #1205). Exit inspection (two-party-signed état des lieux with folded entry-vs-exit comparison), barème (charge schedule) L1→L2 + editor, agency-initiated solde de tout compte with deposit/balance auto-pull and create-repairs, renter-portal exit capture, STC/EDL PDFs. Deferred follow-ups tracked in `docs/BACKLOG.md`: Tier-1 document sealing + e-sign (`move-out-document-sealing-and-esign.md`), L3 property-type template variant, and localized inspection labels. |

## 0. Resolved decisions (v0.3)

1. **Renter capture** — support **both** renter-portal self-capture **and** agent-assisted record-on-behalf (agent-assisted is today's reality).
2. **Signatures** — **typed acknowledgement** is the baseline record (actor + role + timestamp, server-captured). On top of it, an optional **captured signature** — drawn on-device during agent-assisted capture, or a **printed-and-uploaded signed PDF** — is attached as evidence. Third-party **e-signature** (audit trail / certificate) is the eventual upgrade behind the same signature abstraction. (Proposed refinement over typed-only: the on-device drawn-signature capture is cheap, needs no vendor, and matches the on-site workflow — so it ships alongside typed-ack rather than waiting for full e-sign.)
3. **Receivable when the renter owes** — **event-only**: finalize emits the settlement event carrying the signed net; the financial module owns any posting. No auto-invoice here.
4. **Utility bills (solde factures)** — **manual entry only**. No tariff config dimension.
5. **Governance** — **no owner involvement and no formal dispute workflow.** The agency handles disputes operationally. The **état** is co-signed (renter + agency); the **solde** is agency-produced and **shared** with the renter (notification/portal), with no approve/dispute system gates.
6. **Barème** — **seeded in the L1 country pack** (CI/West-Africa standard restoration/key charges), with the agency able to **add items** at L2. Merge is **by code** (append new, override same code) — the fee-catalog pattern, not the template's section-replacement.
7. **Comparison** — the entry-vs-exit comparison is **folded into the signed exit report** (a section of the état des lieux de sortie), not a separate numbered document. The shipped `move_condition_comparison` type/assembler is superseded; its `BuildLeaseComparison` logic is reused to render the comparison section inside the état.

## 1. Summary

Move-out has **two decoupled artifacts**, not one:

1. **Exit inspection — "état des lieux de sortie"**: a condition report typically **filled with the renter present** (the renter records/agrees the state, or agency staff records it on their behalf) and **signed by both** the renter (*locataire*) and the agency (*mandataire*). It captures room-by-room conditions, meter readings, keys returned, and a general comments list. It is **evidence**, produced and signed **independently** of any money decision.
2. **Final settlement — "solde de tout compte"**: an **agency-initiated** statement that auto-pulls the security deposit and the renter's outstanding balance, then lets the agency **edit / add restoration charges** ("travaux de remise en état") and utility bills, and computes the net **solde** — which may be a refund to the renter **or** a balance the renter owes.

The settlement **references** the exit inspection as input (the comments list informs the restoration works) but is a **separate, agency-owned** document with its own line items and amounts. Decoupling them is the core of this revision.

This supersedes v0.1's single "MoveOutDecision" surface. It still realizes §9/§9a of `docs/architecture/move-in-move-out-architecture.md` and reuses the existing settlement math, the configurable inspection template, and the document-generation subsystem.

## 2. Grounding — the agency samples

Two real exit inspections and one settlement from one francophone (CI) agency were provided. Salient structure:

**État des lieux de sortie** (2-part, both-party-signed):
- Header: bailleur/mandataire, locataire, **désignation des locaux** (room list).
- **Locaux grid**: rooms (Salon, Chambre, Cuisine, Salle d'eau, Balcon…) × aspects (Sols, Murs, Plafond, Électricité, Portes et fenêtres, Nombre de clés, Commentaires) on a **4-level scale: TB / B / M / O** (Très bon / Bon / Moyen / Mauvais).
- Dedicated **Sanitaires**, **Cuisine**, **Divers** sections with per-item 4-level checkboxes + comments.
- **Commentaire général**: free-text defect/works list.
- **Relevé des compteurs**: Eau (m³ + meter no.), Électricité (kWh + meter no. + amp).
- **Clefs remises ce jour**: Non / Oui — number of keys.
- "en deux exemplaires", **Signature du Locataire** + **Signature du Mandataire**.

**Solde de tout compte** (one page, agency-produced):
- Header: locataire, propriétaire, type de bien, quartier, date d'entrée, date de sortie, **date d'arrêté**.
- A two-column **Ressources / Dépenses** table by Libellé:
  - **Dépôt de garantie** → Ressources (e.g. 180 000).
  - **Loyer impayé**, **Charges locatives** → Dépenses.
  - **Solde factures**: per-utility (Facture CIE, Facture SODECI).
  - **Travaux de remise en état**: per-trade (Plomberie, Écran de surveillance, Vitrerie, Menuiserie, Nettoyage, Électricité, Peinture intérieure).
  - **Total** Ressources / Dépenses.
- **Solde de tout compte** = Ressources − Dépenses (sign matters: here −1 193 775, i.e. "en notre faveur" — the renter owes), plus the **amount in words**.

Two takeaways that reshape the design:
- The exit report uses **TB/B/M/O**, not the platform-default new/good/worn/bad — exactly why the condition scale is a configurable template (§2 inspection template already shipped). No code change; this agency's L2 scale is `{TB, B, M, O}`.
- The settlement is a **signed Ressources/Dépenses ledger** whose net can go **either way**, not a "deposit − deductions = refund (≥0)" one-way calc.

## 3. Artifact A — exit inspection (renter-involved, two-party-signed)

### 3.1 Decoupling + renter involvement (the key requirement)
The exit inspection is **the renter's state-of-the-property record**, co-signed by the agency. The system must let the renter record/agree their assessment, with agency support. Two capture modes, both supported:

- **Renter-portal capture**: the renter opens the scheduled move-out in the renter portal (`/renters/me/...`) and records/reviews conditions, comments, meters, and keys, then signs.
- **Agent-assisted capture**: on-site, agency staff records the renter's assessment on the renter's behalf (today this is paper — the sample) and captures the renter's signature on the device, then the agent co-signs.

Both converge on the **same exit condition report** with a **two-party signature** (renter + agency). This is decoupled from any settlement: the report is complete and signed on its own.

### 3.2 Reuse + the gap
- **Reuse**: the `MoveEvent` + `ConditionReport` (entry/exit) + `MeterReading` + `KeyCustody` aggregates already exist; the configurable inspection template (rooms/items, scale, meters) already drives capture; photo upload exists.
- **Gaps**:
  - **Two-party signatures.** `ConditionReport.SignedBy`/`SignedAt` is single-actor today. Add a party-signature set (renter + agency) — actor, role, `method ∈ {typed, drawn, uploaded_pdf, esign}`, signed_at, optional `signature_file_id` (the drawn image or uploaded signed PDF). Typed acknowledgement is the baseline; drawn/uploaded are optional evidence; e-sign is a later method behind the same set.
  - **Renter-portal access** to the exit inspection (read + record + sign on `/renters/me/...`), with agency-staff "record on behalf" + capture the renter's signature (typed or drawn on-device).
  - **Signed état PDF** — a generated, numbered document (new type `move_condition_report`, prefix e.g. `EDL`) rendering the structured report (locaux grid on the configured scale, sanitaires/cuisine/divers, comments, meters, keys, both signatures) **and, folded in, the entry-vs-exit comparison section** (reusing `BuildLeaseComparison`). This replaces the standalone `move_condition_comparison` document (§10.5 shipped) — the comparison becomes a section of the signed exit report, not its own numbered artifact.
  - **Commentaire général**: a free-text summary field on the exit report (feeds, but does not bind, the settlement's restoration works).

## 4. Artifact B — final settlement ("solde de tout compte")

### 4.1 Agency-initiated, auto-pull, editable
The agency initiates the settlement for a terminated/ending lease. The system **auto-pulls**:
- **Dépôt de garantie** (security deposit held) → Ressources (reuses `lease.SecurityDeposit` + `deposit_custody`).
- **Loyer impayé / Charges locatives** (outstanding balance) → Dépenses (reuses `SettlementService` / the invoice-outstanding reader / renter ledger).

The agency then **edits / adds**:
- **Solde factures**: utility bills (CIE/SODECI…), **entered manually** (no tariff derivation).
- **Travaux de remise en état**: restoration line items (plomberie, menuiserie, nettoyage, peinture…), each with an amount, an optional **barème** reference (standard charge), optional **evidence** (devis/quote file), and an optional **work order** ("create repairs").

### 4.2 Settlement model (reshaped from v0.1)
A persisted **`LeaseSettlement`** aggregate (agency-owned), grouped like the sample:
- `security_deposit` (Ressources).
- `lines []SettlementLine` grouped by `section ∈ { unpaid_rent, charges, utility_bills, restoration_works }`, each: `{label, amount (Money), source (auto|manual), bareme_ref?, evidence_file_id?, work_order_id?}`.
- `resources_total, expenses_total`, and a **signed net `solde`** (Ressources − Dépenses) with a `direction ∈ { refund_to_renter, owed_by_renter, zero }`.
- `exit_inspection_ref` (link to the signed état), `refund_deadline`, `status`, `amount_in_words`, audit.

It **composes `SettlementService.CalculateSettlement`** for the deposit + outstanding math (the engine stays), adds the utility + restoration lines, and persists — replacing the current *ephemeral* `SettlementCalculation` for move-out (`settlement.go:60` — "not persisted"). On finalize it emits the existing `LeaseSettlementCalculatedEvent` the financial module consumes, now carrying a signed net (refund **or** receivable).

### 4.3 Governance (minimal — decision §0.5)
- The **état** carries the two-party signatures (renter + agency) — that is the signed artifact.
- The **solde** is agency-produced ("arrêté … en notre faveur") and **shared with the renter** (notification + renter portal). **No owner involvement and no formal dispute state** — the agency handles disputes operationally. There is no approve/dispute system gate; the only state transition is agency **finalize** (→ emit the settlement event) after the solde is assembled.

### 4.4 Settlement document
A generated, numbered **"solde de tout compte"** PDF (new document type `move_out_settlement`, prefix e.g. `STC`), rendering the Ressources/Dépenses ledger, the net solde, the amount in words, and the header (locataire/propriétaire/type/quartier/dates/date d'arrêté) — mirroring the sample. Reuses the document-generation subsystem (assembler + seeded template), like the comparison doc.

## 5. Deduction / restoration barème (config)

The "travaux de remise en état" standard charges (and key/badge replacement) are a per-tenant-resolvable **barème** — same resolver wiring as the inspection template (shared type + tenant resolver + country-pack L1 + tenant L2 + `move:configure` editor). Per decision §0.6, the standard items are **seeded in the L1 country pack** (CI/West-Africa) and the agency can **add items** at L2. Merge is **by code** (append new, override same code) — the `MergeFeeCatalogByCode` pattern, **not** the template's section-replacement — so tenant additions sit alongside the pack's standard items. A restoration line may reference a barème item to pre-fill its amount; amounts stay agency-editable per case (sample amounts are case-specific).

## 6. Domain + schema (new)

- **Two-party signature** — child `rental.condition_report_signatures`: actor, role (`renter|agency`), `method ∈ {typed, drawn, uploaded_pdf, esign}`, signed_at, optional `signature_file_id` (drawn image / uploaded signed PDF). (Keep the existing single `SignedBy`/`SignedAt` for back-compat; the set is the source of truth going forward.)
- **`rental.lease_settlements`** (one per lease move-out; unique `(tenant_id, lease_id, move_event_id)`): deposit, totals, signed solde + direction, exit_inspection_ref, refund_deadline, `status ∈ {draft, shared, finalized}`, amount_in_words, audit. (No owner-approval / dispute columns — decision §0.5.)
- **`rental.lease_settlement_lines`**: section, label, amount (JSONB Money), source, bareme_ref, evidence_file_id, work_order_id.
- Barème: shared `customizations` type + `TenantSettings` L2 + country-pack L1 (mirror the inspection template).
- Forced RLS (`app.current_tenant()` + FORCE) on all new tables; Money as JSONB; dates UTC.

## 7. API (flat `/api/v1`, renter surface under `/renters/me`)

**Exit inspection (Artifact A)** — mostly existing move-event endpoints, plus:
- `POST /api/v1/move-events/:id/condition-report/sign` — capture a party signature (renter or agency). Agency `move:manage`; renter via the portal route below.
- `GET/PUT /api/v1/renters/me/move-events/:id/condition-report` — renter self-service record/review of their exit inspection.
- `POST /api/v1/renters/me/move-events/:id/condition-report/sign` — renter signs.
- Generate the signed **état** PDF via the existing `POST /api/v1/documents/generate` (`move_condition_report`).

**Settlement (Artifact B)**:
- `GET  /api/v1/leases/:id/settlement` — load (or lazily derive a draft: auto-pulled deposit + outstanding).
- `PUT  /api/v1/leases/:id/settlement` — save lines (utility + restoration edits/adds). `move:manage`.
- `POST /api/v1/leases/:id/settlement/share` — share the solde with the renter (notification/portal). `move:manage`.
- `POST /api/v1/leases/:id/settlement/finalize` — finalize + emit the settlement event (signed net). `move:manage`.
- `POST /api/v1/leases/:id/settlement/lines/:lineId/repair` — spin a maintenance work order.
- Generate the **solde** PDF via `POST /api/v1/documents/generate` (`move_out_settlement`).
- Reuse the §2b-pattern barème editor endpoints (`move:configure`).
- (No approve/dispute endpoints — decision §0.5.)

## 8. Frontend

- **Exit inspection**: the existing move-out drawer inspection grid, now (a) accessible in the renter portal for renter capture/review + signature, (b) with agency "record on behalf" + capture-renter-signature, and (c) a two-party signed-state badge. Generate/download the signed état.
- **Settlement workspace**: a Ressources/Dépenses editor — auto-pulled deposit + outstanding (read-only origin badges), editable utility + restoration lines (barème picker + amount + optional evidence + "create repairs"), live net **solde** with direction (refund to renter / owed by renter) and deadline, generate/download the solde PDF, and (config-gated) share/approve/dispute controls. EN/FR localized.

## 9. Phasing

| Phase | Delivers |
|---|---|
| **s1** | Two-party signatures (typed-ack + optional drawn/uploaded) on the condition report + the signed **état des lieux** document (new type + template) **with the entry-vs-exit comparison folded in**; retire the standalone `move_condition_comparison` document. |
| **s2** | Renter-portal exit-inspection capture/review + renter signature; agency record-on-behalf. |
| **s3** | `LeaseSettlement` aggregate + Ressources/Dépenses model (compose `SettlementService`, auto-pull deposit + outstanding) + restoration **barème** config (L1-seeded, L2-addable, by-code merge) + the editable settlement workspace (manual utilities + restoration lines). |
| **s4** | **Solde de tout compte** document (new type + template, amount in words) + share-with-renter + finalize → settlement event (signed net: refund or receivable) + create-repairs work orders. |

Governance is intentionally out (decision §0.5 — no owner, no dispute gate). Each phase is independently shippable and live-smoke-able on KCRA.

## 10. Open questions

All v0.1/v0.2 open questions are resolved — see **§0 Resolved decisions**. Remaining smaller choices, deferrable to build time:
- The L1 barème item set + amounts for CI/West-Africa (seed values) — to be drafted with the agency in s3.
- Signature-image storage: reuse the files module (proposed) with a `signature`/`inspection` category.

## 11. Verification

- Unit: two-party signature state; settlement net/direction math vs `SettlementService`; barème resolver (L0/L1/L2).
- Integration: renter-portal vs agency capture converge on one signed report; RLS isolation on the new settlement tables; finalize event carries the signed net.
- Live smoke (KCRA): capture + co-sign an exit état (render the signed PDF); initiate a settlement that auto-pulls deposit + outstanding, add a restoration line, finalize, and render a solde whose net matches; confirm the settlement event fires and a work order is created for a restoration line.

## 12. References

- `docs/architecture/move-in-move-out-architecture.md` §9 / §9a / §7.4 / §8.
- `internal/modules/rental/application/services/settlement_service.go`, `internal/modules/rental/domain/settlement.go` (ephemeral `SettlementCalculation`).
- Inspection-template customizations resolver (architecture §2 / §2b / §2c) — the pattern the barème mirrors; confirms the configurable TB/B/M/O scale.
- `move_condition_comparison` generated document (§10.5).
- Provided AGIRE Group samples: two "état des lieux de sortie" and one "solde de tout compte" (francophone CI agency).
