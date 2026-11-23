# Move-in / Move-out — Architecture Design

> Durable architecture for the handover ("Entrées / sorties") capability: the
> condition-of-the-property lifecycle at both ends of a lease, its correlation with
> prospect→renter onboarding and lease termination, the configurable inspection
> model, and the generated end-of-lease comparison document.
>
> Companion scoping proposal: `docs/proposals/agency/move-ins-move-outs-operations-workspace.md`.
> Source material: *PMS Dashboard Positioning — Detailed Companion* §20–23 (prospect→renter
> lifecycle, lease activation timing, debt rule).

## Revision History

| Date | Rev | Notes |
|---|---|---|
| 2026-10-20 | 0.1 | Initial architecture — domain, ERD, lifecycle, events, workflows, onboarding/termination correlation, configurable aspects, generated comparison doc, and a gap analysis vs the current build. |
| 2026-10-20 | 0.2 | Mockup-informed refinements (`~/Downloads/move-in-out`): 5-step operator wizard + richer queue statuses (§4), room-grouped inspection with a 4-level condition scale / provider-specific meters / typed keys / offline + AI assist (§8a), the move-out **deposit-decision surface** with assessment classification, supporting evidence, owner approval + tenant dispute + signatures (§9), validation & dispute workflows (§7.4), and a refreshed gap analysis. |

## 1. Purpose & scope

A **move event** is the operational record of handing a dwelling over (move-in) or
taking it back (move-out) for a lease. It owns the **condition report** (état des
lieux), **meter readings** and **key custody**, and it is the hinge between two
lifecycles the agency already runs:

- **Onboarding:** prospect → application → approval → lease → **move-in** → active tenancy.
- **Offboarding:** termination → **move-out** → deposit settlement → closed tenancy (debt may persist).

Scope: the handover aggregate, its lifecycle, its correlation points with the lease
and prospect/renter lifecycles, the tenant/country-configurable inspection model, the
event surface, and the generated comparison document used to settle the deposit.

**Out of scope:** the prospect/application/vetting workflow itself (companion §20–21,
already built), the lease domain, and the deposit-settlement *calculation* engine
(`rental/application/services/settlement_service.go`, reused not rebuilt).

### Design tenet — handover is its own aggregate

`rental.leases.status` is a coarse tenancy state (`draft/pending/active/expired/
terminated/renewed/cancelled`). The companion's `pre_delivery → delivering →
keys_handed_over` are **handover** sub-states, not tenancy states. Modelling them as a
separate `MoveEvent` aggregate keeps the lease state machine clean, lets a lease have
many handovers over time (move-in, mid-term, move-out, re-let), and lets the handover
carry its own artifacts and authorization.

## 2. Domain model

```mermaid
classDiagram
  class MoveEvent {
    +ID id
    +ID leaseId
    +MoveDirection direction
    +MoveStatus status
    +time scheduledAt
    +time startedAt
    +time completedAt
    +ID assigneeId
    +string notes
    +Start()
    +CompleteInspection()
    +Complete()
    +Cancel()
  }
  class ConditionReport {
    +ID id
    +ID moveEventId
    +ReportKind kind
    +ID signedBy
    +time signedAt
    +jsonb acceptance
  }
  class ConditionReportItem {
    +ID id
    +string area
    +string item
    +string condition
    +string notes
    +ID[] photoFileIds
  }
  class MeterReading {
    +ID id
    +string utility
    +decimal value
    +string unit
    +time readAt
    +ID photoFileId
  }
  class KeyCustody {
    +ID id
    +string label
    +int count
    +ID holderId
    +KeyAction action
    +time occurredAt
  }
  MoveEvent "1" --> "0..*" ConditionReport : entry + exit
  ConditionReport "1" --> "0..*" ConditionReportItem
  MoveEvent "1" --> "0..*" MeterReading
  MoveEvent "1" --> "0..*" KeyCustody
  MoveEvent "*" --> "1" Lease : lease_id
```

**Value objects / enums.** `MoveDirection` (move_in|move_out), `MoveStatus`
(scheduled|in_progress|inspection_done|completed|cancelled), `ConditionReportKind`
(entry|exit), `KeyAction` (handed_over|returned). Conditions are a small enum
(good/fair/poor/damaged/na) rendered as a dropdown.

**Invariants.**
- A move event belongs to exactly one lease; `direction` is immutable after create.
- Terminal states (completed/cancelled) are immutable (no further transitions).
- A condition report is **one per kind per move event** (entry report for move-in, exit
  for move-out); saving upserts and **replaces** its item set (idempotent editing).
- `signed_at` is set when `signed_by` is set; signing is server-side as the current actor.
- Photos are references to the **files module** (uuid[]); no blobs in these tables.

## 3. Entity-relationship diagram

```mermaid
erDiagram
  LEASES ||--o{ MOVE_EVENTS : "lease_id (FK, cascade)"
  MOVE_EVENTS ||--o{ CONDITION_REPORTS : "move_event_id (FK, cascade)"
  CONDITION_REPORTS ||--o{ CONDITION_REPORT_ITEMS : "condition_report_id (FK, cascade)"
  MOVE_EVENTS ||--o{ METER_READINGS : "move_event_id (FK, cascade)"
  MOVE_EVENTS ||--o{ KEY_CUSTODY : "move_event_id (FK, cascade)"
  RENTERS ||--o{ LEASES : "renter_id"
  PROPERTIES ||--o{ LEASES : "property_id"
  CONDITION_REPORT_ITEMS }o--o{ FILES : "photo_file_ids (uuid array)"
  MOVE_EVENTS }o--|| USERS : "assignee_id / created_by"
  MOVE_EVENTS ||..o| DOCUMENTS : "generated comparison doc (planned)"

  MOVE_EVENTS {
    uuid id PK
    uuid tenant_id
    uuid lease_id FK
    varchar direction
    varchar status
    timestamptz scheduled_at
    timestamptz started_at
    timestamptz completed_at
    uuid assignee_id
    text notes
  }
  CONDITION_REPORTS {
    uuid id PK
    uuid tenant_id
    uuid move_event_id FK
    varchar kind
    uuid signed_by
    timestamptz signed_at
    jsonb acceptance
  }
  CONDITION_REPORT_ITEMS {
    uuid id PK
    uuid tenant_id
    uuid condition_report_id FK
    varchar area
    varchar item
    varchar condition
    text notes
    uuid_array photo_file_ids
  }
  METER_READINGS {
    uuid id PK
    uuid tenant_id
    uuid move_event_id FK
    varchar utility
    numeric value
    varchar unit
    timestamptz read_at
    uuid photo_file_id
  }
  KEY_CUSTODY {
    uuid id PK
    uuid tenant_id
    uuid move_event_id FK
    varchar label
    int count
    uuid holder_id
    varchar action
    timestamptz occurred_at
  }
```

All five tables live in the `rental` schema with **forced RLS** (`tenant_id =
app.current_tenant()`) and `app_user` CRUD via the schema's default privileges. The
repository is hand-rolled pgx over the RLS-fenced pilot pool
(`rental/infrastructure/repositories/move_event_repository.go`).

## 4. Lifecycle & state machine

```mermaid
stateDiagram-v2
  [*] --> scheduled: Create (lease + direction + date + assignee)
  scheduled --> in_progress: Start (begin handover)
  in_progress --> inspection_done: CompleteInspection (condition report captured)
  in_progress --> completed: Complete (handover without a formal inspection step)
  inspection_done --> completed: Complete (keys + meters recorded)
  scheduled --> cancelled: Cancel
  in_progress --> cancelled: Cancel
  inspection_done --> cancelled: Cancel
  completed --> [*]
  cancelled --> [*]
```

**Readiness guards (companion §22).** Completing a **move-in** should be gated by:

| Guard | Requirement | Today |
|---|---|---|
| Contract | all signatures, approved version, no superseding amendment | enforced by `LeaseService.activateLeaseWithGate` |
| Financial | first-payment components confirmed (IF-13) | enforced by the activation gate |
| Property readiness | no blocking inspection defect, utilities/access ready | **gap** — not an explicit guard |
| Handover | key inventory + delivery acceptance recorded | captured as artifacts, **not enforced as a guard** |
| Effective time | now ≥ lease effective timestamp | enforced by the activation gate |

Completing a **move-out** is the trigger for deposit settlement and occupancy close;
per the companion **debt rule**, the renter account/debt stays open until resolved or
written off even after the lease lifecycle closes.

### 4.1 Operator wizard & queue statuses (mockup-informed)

The mockups present the handover to the inspector as a **5-step wizard**, and the queue
exposes finer **operational statuses** than the aggregate's raw states. The aggregate
stays the source of truth; these are presentation/sub-states layered on it.

| Wizard step (operator) | Aggregate state | Queue status (chip) |
|---|---|---|
| **Préparer** (readiness, appointment, template) | `scheduled` | Planifié |
| **Inspecter** (room-by-room condition + photos + meters + keys) | `in_progress` | En cours |
| **Revoir** (review completeness; unresolved items raise a *réserve*) | `in_progress` | Réserves (when defects/blocking items exist) |
| **Signer** (renter + agent acceptance) | `inspection_done` | À signer |
| **Remettre les clés / Clôture** (key handover, close) | `inspection_done` → `completed` | À valider → Terminé |

Additional queue facets from the mockups:
- **Progression %** per handover (rooms/items completed) and a **next action** hint
  ("Compléter les photos", "Signature locataire", "Relever les compteurs", "Traiter les réserves").
- **Litiges** (disputes) — a move-out whose comparison the renter contests (see §7.4);
  tracked on the comparison/decision, not as an aggregate state.
- A right-rail **"À traiter aujourd'hui"** exceptions feed: overdue signatures (>48h),
  missing meter photo, key discrepancy (expected vs returned) — derived, actionable alerts.
- **Réserve** = a flagged item requiring action (a defect noted at move-in, or a
  blocking issue) — a per-item flag that rolls up to the "Réserves" status + the blockers KPI.

**Gap vs build:** the implementation uses the 4 raw states (scheduled / in_progress /
inspection_done / completed) + cancel. The finer chips (À signer, Réserves, À valider)
and the review/sign/handover sub-steps, progression %, next-action, and the exceptions
feed are presentation concerns to add (some derivable, some needing a `réserve` flag and
a signatures model — §9).

## 5. Correlation with onboarding & termination

This is the crux — the handover is the bridge, not an island.

### 5.1 Move-in within prospect→renter onboarding

```mermaid
sequenceDiagram
  participant P as Prospect/Engagement
  participant L as Lease
  participant M as MoveEvent (move_in)
  participant R as Renter
  P->>L: approved application -> lease_created (future effective date)
  L->>L: signed, financially ready (first invoice, IF-13)
  Note over L,M: pre_delivery — property readiness + appointment
  L->>M: schedule move-in handover
  M->>M: start -> entry condition report (signed) -> meters -> keys
  M->>L: Complete -> ActivateLease (best-effort, gated)
  L->>R: lease.activated -> renter role + portal access
```

Mapping the companion's lease-through-renter states onto this architecture:

| Companion state | Representation here |
|---|---|
| `lease_created` | `leases.status = pending/draft` |
| `payment_received` | first invoice/account (IF-13), activation Financial guard |
| `pre_delivery` | MoveEvent `scheduled` (readiness being prepared) |
| `delivering` | MoveEvent `in_progress` → `inspection_done` (entry report, meters, keys) |
| `keys_handed_over` | KeyCustody `handed_over` + MoveEvent `completed` |
| `renter` | `lease.activated` event → renter role activation (RenterStatusEventHandler) |

The entry condition report **signed at move-in is the baseline** for the end-of-lease
comparison (§9). Prospect history is preserved (companion: "do not delete prospect
history") — the renter is the same party, linked through the lease.

### 5.2 Move-out within lease termination

```mermaid
sequenceDiagram
  participant L as Lease (terminating)
  participant M as MoveEvent (move_out)
  participant S as SettlementService
  participant Doc as Documents (comparison)
  L->>M: schedule move-out (on/after termination notice)
  M->>M: start -> exit condition report -> meters -> keys (returned)
  M->>Doc: generate end-of-lease comparison (entry vs exit) [planned]
  M->>S: Complete -> initiate deposit settlement (deductions from damages)
  S->>L: settlement finalized -> occupancy closed (debt stays open if unpaid)
```

Correlation points:
- **Termination → move-out:** a lease termination should offer/auto-schedule a move-out
  handover (gap — not yet linked). The exit report cannot be a formal settlement input
  until the lease is terminated (the settlement calc requires a terminated lease).
- **Move-out → settlement:** exit damages (conditions worse than the signed entry
  baseline) become **settlement deductions**; the deposit nets to a refund or a balance
  owed. The current build links to the read-only settlement *calculation*; auto-deriving
  deductions from the comparison is the target (§9, gap).
- **Debt rule:** closing occupancy/lease does not close the renter ledger; any remaining
  balance persists for recovery (ties into the Arrears/Collections surface).

## 6. Events

| Event | Subject (stream `rental-events`) | Emitted when | Consumers |
|---|---|---|---|
| `TenantMoveInEvent` | `rental.tenant.move_in` | move-in `Complete` | (reserved — notifications/audit) |
| `TenantMoveOutEvent` | `rental.tenant.move_out` | move-out `Complete` | (reserved) |
| `rental.lease.activated` | `rental.lease.activated` | activation after move-in complete | FirstInvoiceOnActivation, RenterStatus |

Both move subjects are already bound to the `rental-events` JetStream stream
(`nats_event_bus_streams.go`) and registered (`event_type_registrar.go`). Publishing is
**best-effort** on completion and enriches the event with property/renter from a lease
read. **Gaps:** the reused `TenantMove*Event.GetEventID()` returns a random id (breaks
inbox-dedup — same class as the IF-14 bug); there are no business consumers yet
(notifications to renter/owner, audit trail, calendar sync); and there are no discrete
`MoveScheduled` / `ConditionReportRecorded` events. Target: dedicated, stable-ID event
types with a notification consumer (renter reminder, owner notice) and a calendar
projection.

## 7. Workflows

### 7.1 Handover (both directions)

1. **Schedule** — pick lease (search picker), direction, date, assignee → `scheduled`.
2. **Prepare** (move-in `pre_delivery`) — confirm readiness; (gap) a readiness checklist.
3. **Conduct** — `Start`; walk the predefined **inspection checklist** (§8), set each
   row's condition + notes + **photos**; record **meter readings**; record **keys**.
4. **Sign** — the entry (move-in) / exit (move-out) report is **signed** (acceptance).
5. **Complete** — `Complete`; move-in triggers activation, move-out triggers settlement
   + the generated comparison document.

### 7.2 Comparison workflow (move-out)

On a move-out the exit report is compared row-by-row against the **signed entry report**
of the lease's move-in; changed/worse conditions are surfaced (and, target, become
deduction candidates). A **generated comparison document** (§9) is the durable artifact.

### 7.3 Authorization

`move:view` (read the queue/case) and `move:manage` (schedule, run, sign) — granted to
property_manager, leasing_agent, maintenance_coordinator, agency_manager, office_manager,
and admins (access-matrix §increment-2). Renter-portal checklists keep their own
`/renters/me` endpoints.

### 7.4 Validation & dispute workflow (move-out decision)

```mermaid
stateDiagram-v2
  [*] --> draft: exit inspection complete -> comparison generated
  draft --> owner_review: submit for validation
  owner_review --> approved: owner approves
  owner_review --> draft: owner requests changes
  approved --> shared: share with tenant
  shared --> accepted: tenant accepts (signs)
  shared --> disputed: tenant contests (Litige)
  disputed --> owner_review: revise proposal
  accepted --> settled: deposit settled (refund / balance owed)
  settled --> [*]
```

- **draft** — agent assembles the comparison + proposed deductions (+ evidence).
- **owner_review** — owner approval gate (deductions affect the owner's funds).
- **shared / accepted / disputed** — the tenant receives the proposal; accepting signs it,
  contesting opens a **Litige** (the queue's dispute tab) routed back for revision.
- **settled** — deposit refund issued (or balance owed persists on the renter ledger per the
  debt rule). Repairs for chargeable items are created as maintenance work orders.

This governance (owner approval + tenant dispute + dual signatures) is the main
**new workflow** beyond the current read-only settlement link.

## 8. Configurable aspects

Handover is heavily locale/agency-specific. Resolution follows the existing
customizations framework layering (`shared/customizations`): **L0 platform default →
L1 country pack → L2 tenant → L3 property-type / lease**.

| Dimension | What varies | Layer | Today |
|---|---|---|---|
| **Inspection checklist template** | areas × items (e.g. studio vs villa; CIV vs FR) | L0→L3 | **gap** — a client-side hardcoded template; target: a DB-managed template catalog resolved per property type/country |
| **Condition scale** | good/fair/poor/damaged/na vs a 1–5 grade | L1/L2 | fixed enum (gap) |
| **Meter utilities** | electricity/water/gas (+ district heating, etc.) | L1 | fixed list (gap) |
| **Required readiness guards** | which guards block activation | L2 | activation gate only (gap) |
| **Signature policy** | renter-only vs renter+owner+agent; e-sign vs wet | L2 | single `signed_by` actor (gap) |
| **Document culture** | "état des lieux" (FR/OHADA) vs "inventory/condition report" (Anglo) | L1 (reuse RenterDocumentCulture) | partial — UI i18n only |
| **Move-out auto-scheduling** | days before lease end to schedule the exit handover | L2 | gap |
| **Deposit deduction policy** | how exit damages map to deduction amounts | L2 (settlement config) | gap — manual deductions |

**Recommended config model:** an `inspection_template` (areas + items + applicable
property types) resolved by the customizations resolver, seeded as an L0 default and
overridable per country pack / tenant — mirroring how payment-method catalog and
lease-defaults resolve. This removes the hardcoded FE checklist and makes new
property types / markets a configuration change, not a code change.

### 8a. Inspection execution model (mockup-informed)

The entry/exit inspection mockup (`Kitchen move-in inspection dashboard.png`) sharpens
the execution model beyond a flat checklist:

- **Room-grouped** — the template is organized by **room/area** (Général, Entrée, Séjour,
  Cuisine, Chambre, Salle d'eau, Extérieur) with **per-room completion** (e.g. Cuisine 3/7)
  and overall progression. Each room holds its items.
- **4-level condition scale** — the default scale is **Neuf / Bon / État d'usage / Mauvais**
  (New / Good / Worn / Bad), not the current good/fair/poor/damaged/na. The scale itself is
  a config dimension (country/tenant); the stored value is a code the UI localizes.
- **Per-item observation + photos + réserve** — each item has a free-text observation, a
  photo count/gallery, and can raise a **réserve** (defect requiring action). A banner rolls
  up "N éléments nécessitent une réserve".
- **Provider-specific meters** — "Comptages" are named by utility **provider** (CIE
  électricité, SODECI eau in CIV) with value + unit — provider list is country-configurable.
- **Typed keys & badges** — "Clés & badges remis": Clés logement, Badges/télécommandes,
  Autres (count each) — a typed refinement of the current free-label key custody.
- **Furnished variant** — "Logement meublé — Avec mobilier et équipements": a furnished
  dwelling pulls an extended template (appliances, furniture); unfurnished a lighter one.
- **Renter observations** — a renter-facing free-text block captured in the report acceptance.
- **Offline-first** — the inspection is used on-site (often poor connectivity): data is
  saved on-device and **synced** ("Synchronisation hors ligne · Synchronisé"). This implies
  an offline capture + sync strategy (local store + idempotent upsert on reconnect) — a
  significant capability not in the current build.
- **AI + voice assist** — per-item AI-suggested observations ("Assistance IA · Utiliser"),
  "Dicter une observation" (voice-to-text), and a "pré-remplir la check-list" prep assistant
  (see §8b). These are optional accelerators; the agent always confirms.

### 8b. AI assistance (agentique) — cross-cutting

The mockups show an opt-in AI layer at three points; all are **suggestions the agent
confirms**, never auto-applied:

1. **Prep assistant** (queue) — suggests a template for the lot, pre-fills the check-list
   with the unit's known equipment, and proposes adding sections (meters, photos).
2. **Per-item observations** (inspection) — drafts the observation text per item from the
   photo/condition ("Réfrigérateur hors service (probable panne)"), with a one-click *Use*.
3. **Wear-vs-damage analysis** (comparison) — classifies each item as normal wear vs
   chargeable damage given occupancy duration, and proposes the refund — explicitly
   "reste à votre validation" (subject to your validation).

Architecturally this is an **optional, pluggable assist service** behind a feature flag,
consuming the inspection/comparison data and returning suggestions; it has no authority
(no state change without agent action) and must degrade gracefully when disabled/unavailable.

## 9. Generated documents & templates (end-of-lease comparison)

The signed **entry** état des lieux is the baseline; at move-out the **exit** report is
compared and a **comparison document** is generated — the evidentiary artifact for the
deposit settlement and any dispute.

```mermaid
flowchart LR
  entry["Entry report (signed, move-in)"] --> cmp[Comparison engine]
  exit["Exit report (move-out)"] --> cmp
  meters["Meter deltas (entry vs exit)"] --> cmp
  cmp --> doc["Comparison document (numbered, templated PDF)"]
  doc --> settle["Deposit settlement deductions"]
  doc --> deliver["Delivered to renter + owner"]
```

Design (mirrors the renter-statement / receipt pattern — numbered, templated, lazy PDF,
delivered):

- **Document type** `move_condition_comparison` (new) with its own gap-free number per
  tenant via the shared `numbering` service (like `AV-`/receipt numbers).
- **Template** per document culture (FR/OHADA "État des lieux comparatif de sortie" vs
  EN "Move-out condition comparison"), seeded as a platform default so rendering
  degrades gracefully (cf. the renter_statement default-template gap).
- **Content:** per area/item — entry condition vs exit condition, delta flag, notes,
  **photo thumbnails from both reports**; meter entry→exit consumption; a deductions
  summary; signature blocks (renter + owner/agent).
- **Lifecycle:** generated on move-out `Complete` (or on demand), stored in the
  documents module, linked from the move event (`documents` relation in the ERD),
  delivered to renter + owner, and used as the settlement's supporting document.
- **Entry/exit report PDFs** are the individual signed états des lieux (baseline +
  final); the comparison composes them.

This is the main **new build** the architecture calls for — today the comparison exists
only as an in-drawer table, not a generated, numbered, signable, delivered document.

### 9a. Move-out comparison = deposit-decision surface (mockup-informed)

The mockups (`Comparaison de sortie et décision de dépôt.png` / `MAAGI Move-out
Comparison Dashboard.png`) show the comparison is not just a document — it is the
**deposit-decision workspace**:

- **Header KPIs:** unchanged items (e.g. 38, 86%), **normal wear** (3), **chargeable
  damage** (2), **missing keys** (1).
- **Comparison table:** per item — **move-in photo + date** vs **move-out photo + date**,
  plus an **assessment** badge: *normal wear (usure normale)* · *to check (à vérifier)* ·
  *chargeable damage (dégradation imputable)* · *missing (manquant)*. This assessment is a
  **classification layer** on top of the raw entry/exit conditions that decides deduction
  eligibility (normal wear → no charge; chargeable → deduction; missing → charged per barème).
- **Decision panel (Décision de clôture):**
  `security deposit (at entry) − justified repairs − key/badge replacement − unpaid rent/charges = refund proposed`.
  Example: 1,000,000 − 175,000 − 25,000 − 0 = **800,000 FCFA**, with a **refund deadline**.
- **Supporting evidence (mandatory for any deduction):** attached quotes/devis per
  chargeable item (files module), each validated.
- **Governance:** **owner approval** (pending → approved), **tenant dispute** (none →
  contested, after they receive it), and **signatures** (both parties). Nothing is withheld
  automatically — every deduction is agent-proposed and validation-gated.
- **Actions:** *Submit for validation*, *Share with tenant*, *Create repairs* (spin up work
  orders for the chargeable items).

**Data implications:** a `MoveOutDecision` (or deposit-settlement extension) holding the
deposit-at-entry, the line deductions (each linked to a comparison item + evidence file +
amount + barème reference), unpaid-rent pull (from the renter ledger), computed refund,
deadline, owner-approval state, tenant-dispute state, and signatures. It reuses
`settlement_service` for the math and the renter ledger for arrears, and emits the repairs
as maintenance work orders. The **deduction barème** (schedule of charges, e.g. key/badge
replacement cost) is a config dimension (§8).

## 10. Gap analysis (as-built vs target)

| Area | As-built | Target | Gap |
|---|---|---|---|
| Aggregate + lifecycle | ✅ MoveEvent + states + artifacts | — | none |
| Permissions | ✅ move:view / move:manage (87/87 tenants) | — | none |
| API + queue + KPIs | ✅ CRUD, summary, list w/ renter/property | — | none |
| Inspection checklist | ✅ predefined (client-side) | DB/config-driven per property type/country | **config model** |
| Photos | ✅ upload + thumbnails | per-report renter+owner signatures | partial |
| Sign | ✅ single-actor sign + badge | multi-party signature policy | partial |
| Comparison | ✅ in-drawer entry-vs-exit table | generated numbered/signable **document** + decision surface (§9/§9a) | **doc generation** |
| Move-in → activation | ✅ best-effort ActivateLease on complete | explicit readiness guards surfaced in the handover | partial |
| Move-out → deposit | ✅ read-only settlement calc link | exit damages → auto deductions; termination auto-schedules move-out | **correlation** |
| Events | ✅ reuse move_in/move_out (best-effort) | stable-ID dedicated events + notification/calendar consumers | partial |
| Meters | ✅ capture | entry→exit consumption delta; provider-specific naming | partial |
| **Inspection structure** | flat checklist | **room-grouped** w/ per-room progress (§8a) | **restructure** |
| **Condition scale** | good/fair/poor/damaged/na | 4-level Neuf/Bon/État d'usage/Mauvais, configurable | **config** |
| **Keys & badges** | free-label custody | typed (logement / badges / autres) | partial |
| **Furnished variant** | one template | furnished vs unfurnished template | **config** |
| **Offline capture** | online only | offline-first inspection + sync (§8a) | **not started** |
| **AI assist** | none | prep / per-item / wear-vs-damage suggestions (§8b) | **not started** |
| **Queue statuses** | 4 raw states | À signer / Réserves / À valider + progress + next-action + exceptions feed (§4.1) | partial |
| **Deposit decision** | — | owner approval + tenant dispute + dual signatures + evidence/quotes + create-repairs (§9a, §7.4) | **not started** |
| **Deduction barème** | manual | configurable schedule of charges (§8) | **config** |

### 10.1 Delivered — increment 1: configurable inspection template

The hardcoded client-side checklist is removed. The inspection template (rooms →
items), the condition scale, and the meters are now resolved on the backend and
fetched by the condition-report UI:

- `GET /api/v1/move-events/inspection-template?furnished=<bool>` (read, gated
  `move:view`) returns `{ furnished, condition_scale[], meters[], rooms[] }` as stable
  codes the UI localizes (`moveEvents.areas.* / items.* / conditions.* / utilities.*`).
- Platform-default (L0) template in `rental/domain/move_inspection_template.go`
  (`DefaultInspectionTemplate(furnished)`), furnished-aware (adds `appliances` /
  `furniture`). Default condition scale is the 4-level **new / good / worn / bad** (+ n/a)
  — resolves open decision #6 (4-level default, kept overridable); legacy codes still
  render for existing reports.
- The FE renders the checklist **grouped by room** with the configured scale and meters
  (`MoveEventsView.vue`); meter unit is prefilled from the template.

### 10.2 Delivered — increment 2: customizations resolution (L0 → L1 → L2)

The template now resolves through the customizations ladder, mirroring
`FeeCatalogResolver`:

- Type moved to `internal/shared/customizations/move_inspection_template.go` (+
  `MergeInspectionTemplate`, per-section replacement). Wire shape and the
  increment-1 endpoint/UI contract are byte-identical — rental consumes the
  shared type.
- `MoveInspectionTemplateResolver` (tenant module) walks **L0 platform default →
  L1 country pack → L2 tenant override** via the generic `customizations.Resolve[T]`.
  A layer that provides a non-empty `condition_scale` / `meters` / `rooms`
  replaces that section; empty sections inherit the layer below. `furnished` is a
  request property carried by the L0 base — an override never changes it.
- L1 reader: `PostgresCountryPackReader.GetMoveInspectionTemplateForTenant`
  (`config.defaults.move_inspection_template`). L2 reader/writer:
  `TenantSettings.MoveInspectionTemplate` + `Get/UpdateMoveInspectionTemplateOverride`.
- Wired at the composition root (`tenant.moveInspectionTemplateResolver`); rental's
  move-event service consumes it nil-safe (absent/erroring → L0 default).
- Seed migration `…_seed_move_inspection_template_country_pack.sql` gives the
  **Côte d'Ivoire** pack provider meters (CIE electricity, SODECI water; piped gas
  dropped) and the **West-Africa** regional pack electricity/water without
  provider labels. Live-verified: a CI tenant (KCRA) resolves CIE/SODECI; a
  country-less tenant falls back to the L0 default. Resolves open decision #1 —
  the resolver, seeded, is the answer (not a bespoke per-tenant table).

### 10.3 Delivered — increment 2b: tenant self-service editor

Agencies can now customize the template for themselves (the L2 override), not just
inherit L1/L0:

- Move-event service gains a nil-safe L2 store port (`WithInspectionTemplateStore`)
  and `GetInspectionTemplateEditor` / `SaveInspectionTemplateOverride` /
  `ResetInspectionTemplateOverride`. The save path sanitizes + drops blank rows and
  strips `furnished` (never part of an override).
- Endpoints on the same resource:
  `GET /move-events/inspection-template/override` (effective + raw L2 override + L0
  default, `move:view`), `PUT …/override` and `DELETE …/override` (`move:manage`).
  Writes go through the tenant repo's versioned `mutateSettings`, so every change is
  snapshotted.
- FE: `InspectionTemplateEditor.vue` — a modal launched from the workspace header
  ("Configure checklist", `move:manage`). Per section (meters / condition scale /
  rooms & items) an **Inherited ↔ Custom** toggle: inherited shows the resolved
  values read-only; customizing seeds an editable list from the current effective
  values. Only customized sections are saved; "Reset to inherited" clears a section,
  "Reset all" clears the override. EN/FR localized.

Live-verified on KCRA: GET (inherited CIE/SODECI) → PUT (3-level scale + a bottled-gas
meter; rooms still inherited) → effective reflects it → DELETE restores inherited.
Write gated to `move:manage`.

### 10.4 Delivered — increment 2c: permission tightening

Configuring the agency-wide template is now its own permission, separate from running
a handover:

- New `move:configure` permission (migration `…_add_move_configure_permission.sql`),
  granted to the admin tier only — `agency_manager`, `office_manager`, `agency_admin`,
  `agency_owner`. The handover operators (`property_manager`, `leasing_agent`,
  `maintenance_coordinator`) keep `move:manage` (run inspections) but are excluded.
- All three editor endpoints (`GET/PUT/DELETE /move-events/inspection-template/override`)
  are gated on `move:configure`; the effective-template read
  (`GET /move-events/inspection-template`) stays on `move:view` so operators still
  render the checklist. FE: the "Configure checklist" button requires `move:configure`.
- Live-verified: agency_manager (non-wildcard grant) → 200 on the editor;
  property_agent (no grant) → 403; the effective-template read still 200.

Deferred / backlog: an L3 property-type variant of the template, and migrating the
codes to first-class localized labels.

### 10.5 Delivered — increment (b): generated comparison document (slice 1)

The §9 end-of-lease comparison is now a real generated document, not just an
in-drawer table — mirroring the renter-statement / receipt pattern (numbered,
templated, ChromeDP PDF, persisted, downloadable):

- New document type `move_condition_comparison` (prefix **MCC-**), its file
  category (`property_inspection`), and a seeded NULL-tenant system-default
  template (bilingual FR/EN via `(eq language ...)`; no currency helper, so the
  receipt `formatCurrency` trap doesn't apply).
- `MoveEventService.BuildLeaseComparison` composes the lease's latest signed
  move-in entry report vs its latest move-out exit report into ordered
  area/item rows (entry vs exit condition + changed flag + notes) and meter
  deltas, with labels localized via the resolved inspection template → built-in
  EN/FR map → humanized fallback.
- `MoveComparisonAssembler` (entity type `move_comparison`, id = lease id)
  registered in the documents assembler registry; generated on demand via the
  existing `POST /api/v1/documents/generate` (no new endpoint). FE: a "Generate
  comparison document" button on the move-out drawer (`move:manage`) opens the
  returned presigned URL.
- Live-verified on KCRA: `MCC-002-2026` rendered with real FR rows
  (Cuisine/Évier, Séjour/Murs), condition labels, and header names from the
  move-event join; PDF stored in S3.

Deferred to the next slices: **photo thumbnails** from both reports in the doc;
**auto-generate on move-out Complete** (currently on-demand only); **delivery** to
renter + owner (reuse `SendDocument` / the avis portal-notifier); idempotent
one-per-lease regeneration; and the **deposit-decision surface** (§9a — owner
approval / tenant dispute / signatures / deduction barème), which consumes this
document.

## 11. Open decisions

1. **Inspection template config** — adopt the customizations resolver (L0→L3) with a
   seeded default, or a simpler tenant-level editable template first?
2. **Comparison document** — generate automatically on move-out complete, or on explicit
   agent action after review?
3. **Termination ↔ move-out coupling** — auto-create a move-out on termination notice
   (configurable lead days), or leave manual?
4. **Signature model** — single actor (today) vs a party-signature table (renter + owner
   + agent) with e-sign status.
5. **Dedicated events** — introduce `MoveInCompleted`/`MoveOutCompleted` with stable IDs
   (fixing the random-GetEventID class) or keep reusing `TenantMove*Event`?
6. **Condition scale** — standardize on the mockup's 4-level Neuf/Bon/État d'usage/Mauvais
   as the default (with the assessment layer normal-wear/chargeable/missing on top), or keep
   it fully configurable from day one?
7. **Offline-first inspection** — is on-site offline capture a launch requirement (local
   store + sync) or a fast-follow? It materially shapes the inspection client.
8. **Deposit-decision ownership** — model it as an extension of `settlement_service`
   (deposit math already there) plus a decision/governance record, or a new aggregate?
9. **AI assist** — build the pluggable suggestion service now (flagged, no authority) or
   stub the hooks and defer?

## 12. References

- Scoping proposal: `docs/proposals/agency/move-ins-move-outs-operations-workspace.md`
- Mockups (`~/Downloads/move-in-out`): Entrées & sorties (queue), Kitchen move-in inspection (room-grouped), Move-out Comparison / Comparaison de sortie et décision de dépôt (deposit decision)
- Companion §20–23 (prospect→renter lifecycle, activation timing, debt rule)
- Customizations resolver: `docs/architecture/customizations-resolver.md`
- Deposit settlement: `rental/application/services/settlement_service.go`
- Numbering + documents pattern: renter statements / receipts (`financial` + `documents` modules)
- Access matrix: `docs/proposals/agency/financial-access-matrix.md`
