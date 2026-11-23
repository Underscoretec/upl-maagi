# Lease Activation Flow — Design & Implementation

Guides an agency operator through taking a **Draft** lease to **Active**:
Signature → Initial Obligation (first payment) → Activation. Implements
proposal `02-PMS_Renter_Lease_Consolidation_Proposal.pdf` §7 steps 6–7.

## Revision History
| Date | Change |
|------|--------|
| 2026-09-30 | Initial. Grounded in a read-only map of the current mechanics. |

## 1. What already exists (backend — do NOT rebuild)
- **Computed sub-state machine** `Lease.ComputeSubState(firstPaymentPaid)`
  (`domain/lease.go:801`): `ready_for_signature` (no `SignedDate`) →
  `awaiting_initial_payment` (signed, first payment unpaid) → `ready_to_activate`
  (first payment paid / grandfathered) → `active`. Surfaced as `sub_status` on
  **GetLease** only (`lease_crud.go:397`).
- **Sign**: `PATCH /leases/:id {action:"sign", signed_contract_url}` (canonical;
  `POST /:id/sign` deprecated). Sets `SignedDate`, status → **pending**. Draft
  cannot jump straight to active — it must pass through Sign.
- **Activate**: `PATCH /leases/:id {action:"activate"}` (canonical; `POST
  /:id/activate` **already deprecated** via `rentalActionDeprecated`). Gate:
  requires the first payment `paid`/`overpaid` else **409
  `LEASE_FIRST_PAYMENT_NOT_COLLECTED`**; requires `SignedDate` (unless
  grandfathered); now ∈ [start,end]. Sets status → active, publishes
  `rental.lease.activated` (→ portal invite, renter status, unit occupancy,
  first-invoice-on-activation [invoice-mode, flag-gated]).
- **Initial obligation**: schedule-mode creates a `rent_payments`
  `payment_kind='first_payment'` row at lease creation (deposit + prepaid rent +
  fees); this is what the gate + sub-state read. Invoice-mode generates the first
  invoice on activation.
- **Lease agreement PDF** auto-generated (unsigned) via the documents module.

### API convention note
Activation/sign already follow MAAGI's **PATCH-with-action** convention; the
`POST` verb routes are already deprecated aliases with Sunset headers. **No
backend route work** — the FE simply uses the PATCH endpoints.

## 2. The gap (this slice = frontend)
`LeaseDetailView.vue` shows a `sub_status` badge but has **no CTA** to advance the
lease. `leaseApi.ts` has `signLease` but **no `activateLease`**. There is no
initial-obligation summary and no 409 handling. Build the guided flow.

## 3. Target UX — an activation panel on Lease Detail
A prominent **Activation** card shown while `sub_status ∈ {ready_for_signature,
awaiting_initial_payment, ready_to_activate}` (i.e. pre-active draft/pending),
rendering the three steps with the current one actionable:

| Sub-state | Step shown as… | Primary CTA |
|-----------|----------------|-------------|
| `ready_for_signature` | Step 1 active | **Mark as Signed** → sign modal (attach signed contract URL / upload) → `PATCH action:sign` |
| `awaiting_initial_payment` | Step 1 ✓, Step 2 active | **Record Initial Payment** → jump to the first-payment record flow (Payments tab); shows the obligation breakdown |
| `ready_to_activate` | Steps 1–2 ✓, Step 3 active | **Activate Lease** → `PATCH action:activate`; on 409 surface `firstPaymentRequired` |

The panel shows the **initial obligation breakdown** (deposit + prepaid rent +
fees, from the first-payment row / lease terms) so the operator knows what must be
collected. Realtime: refetch the lease after each action (reuse existing SSE/WS
refresh if present, else refetch on success).

## 4. Phasing (single PR, batched commits)
| Phase | Scope | Tests |
|-------|-------|-------|
| **1** | `leaseApi.ts`: add `activateLease(id)` = `PATCH /leases/:id {action:"activate"}` + typed 409 (`LEASE_FIRST_PAYMENT_NOT_COLLECTED`) result; confirm `signLease` uses PATCH. Sub-status + activation i18n keys (en/fr). | leaseApi spec: activate payload + 409 mapping |
| **2** | `LeaseActivationPanel.vue` — 3-step stepper driven by `sub_status`, obligation breakdown, per-step CTA; rendered in `LeaseDetailView` for pre-active leases. | component spec: renders correct active step + CTA per sub_status |
| **3** | **Sign** step: "Mark as Signed" modal (signed_contract_url required by backend) wired to `signLease`; refetch. | modal emits sign payload; validation |
| **4** | **Initial payment** step: CTA routes to the first-payment record flow (reuse existing Payments record UI); breakdown display. Verify recording the first payment flips sub_status → ready_to_activate. | CTA target + breakdown render |
| **5** | **Activate** action + success/empty states + 409 toast + realtime refresh; hide panel once active. | activate success + 409 path |

## 5. Decisions / scope
- **Agency-only.** Activation, sign and initial-payment collection stay agency-side
  (renter portal is read-only for leases; no new portal write endpoints this slice).
- **No e-signature integration.** "Mark as Signed" attaches the out-of-band signed
  contract URL (as the backend `sign` action already expects) — not DocuSign.
- **Per-party signatures** (`AllPartiesSigned()` exists but isn't enforced) — out
  of scope; single sign action as today.
- **No backend route changes** (PATCH-with-action already canonical). Backend
  touched only if a gap surfaces (e.g. exposing the obligation breakdown on
  GetLease if not already derivable FE-side).

## 6. Testing & verification
- Per phase: touched-file `vue-tsc` clean, `vite build`, vitest; confirm suspected
  pre-existing errors via `git show origin/main:<file>`.
- Manual smoke on the populated dev tenant: draft → sign → record first payment →
  activate, watching `sub_status` advance and the panel update.

## 8. Review items — CONFIRMED 2026-09-30 (build plan in §9)

Confirmed decisions:
- **§8.2 Obligation** = deposit (`deposit_months×rent`) + prepaid (`prepaid_rent_months×rent`)
  + fees (`fee_codes`→FeeCatalog) from tenant config; **complete fee resolution
  (FeeCatalogReader incl. percent_of_monthly_rent) in this slice.**
- **§8.3 Gating** = materialize the first invoice **pre-activation** (both schedule
  & invoice modes); **hard-block activation until it's paid/overpaid**; renter stays
  Upcoming until then. (Invoice-mode first invoice moves from on-activation →
  pre-activation.)
- **§8.5 Renter** = born **Upcoming**, promoted to **Active** on `lease.activated`.

### 8.1 Signature — e-sign placeholder + upload interim (agreed direction)
Today `sign` requires a `signed_contract_url` (out-of-band). Target:
- **Interim (build now):** the "Mark as Signed" modal offers **upload the signed
  contract** (file → stored via the documents module → resulting URL passed to the
  existing `sign` action), in addition to pasting a URL.
- **Placeholder for e-sign:** a disabled/"coming soon" **Send for e-signature**
  affordance, and the design intent that the **lease contract is available online
  for the prospect to sign** → on completion the prospect is converted to a renter
  (ties into the prospect→renter conversion already in the New-Lease orchestrator).
  Actual e-sign provider integration (DocuSign/Yousign/etc.) is a later slice.

### 8.2 First invoice / initial obligation must come from tenant config (CONFIRM)
The activation panel currently shows a **hardcoded** obligation = `security_deposit
+ 1 × monthly_rent`. The **authoritative** initial obligation is the tenant's
first-payment/first-invoice config (`LeaseDefaults.PaymentProfile.FirstPayment`,
resolved per-lease):

| Component | Source | Notes |
|-----------|--------|-------|
| Security deposit | `deposit_months × monthly_rent` | `FirstPayment.DepositMonths` (CIV default 2); operator override allowed |
| Prepaid rent | `prepaid_rent_months × monthly_rent` | `FirstPayment.PrepaidRentMonths` (cadence-aware; "auto" = 1 period) |
| Fees | `FirstPayment.FeeCodes` → `LeaseDefaults.FeeCatalog` | e.g. agency fee, commission — **fee amount resolution is currently STUBBED** (`lease_settings_resolver.go` wave-1c TODO: no FeeCatalogReader, percent-of-rent not computed) |

`BuildFirstPaymentLineItems` already assembles deposit + prepaid + fee **stubs**;
the snapshot shape (`BuildFirstPaymentSnapshot`) is:
`{deposit_months, prepaid_rent_months_resolved, fees:[{code,label,amount,kind}], total}`.
**Proposed:** expose the resolved first-payment snapshot on `GetLease` (or a
dedicated `GET /leases/:id/initial-obligation`) and render the panel breakdown
from it — deposit + prepaid + each fee line + total — instead of the hardcoded two
lines. **Confirm:** (a) the component list above is the correct initial-obligation
definition, and (b) fee resolution (FeeCatalogReader + percent-of-rent) should be
completed as part of this slice or tracked separately.

### 8.3 Record-payment shows zero; activation not truly gated (CONFIRM)
Root cause: the panel/record-payment step assumes a `rent_payments`
`first_payment` row. That row exists only in **schedule mode** (written at lease
creation). In **invoice mode** there is **no row** — the first invoice is generated
**on/after activation** — so:
- "Record Initial Payment" opens the modal with **nothing to record → 0 F CFA**
  (the screenshot).
- The activation gate treats "no first-payment row" as *legacy → open*, so
  activation is **not actually blocked** by payment in invoice mode.

**Proposed flow (confirm):** the initial obligation must be **materialized as a
payable (invoice or first-payment row) BEFORE activation**, in both modes, so the
operator can collect it and activation is genuinely blocked until
`paid`/`overpaid`. Concretely:
1. On lease **sign** (or when the lease becomes ready), generate the **first
   invoice** from the tenant first-payment config (both modes) — not on activation.
2. The panel's "Record Initial Payment" records against that invoice/row.
3. `activate` stays gated: 409 until the initial obligation is settled (extend the
   gate to also require a settled first **invoice**, not only a `first_payment`
   row).

This changes invoice-mode timing (first invoice moves from *on-activation* to
*pre-activation*). **Confirm this is the intended behavior** before implementation,
since it touches the invoice-first go-forward path.

### 8.5 Renter shows "Active" before the lease is activated (CONFIRM the fix)
On the Renters list a renter created via New-Lease (e.g. Bill Clinton) shows
**Active** while its only lease is still **Pending** (signed, awaiting payment),
and its Current Property / Lease Dates / Rent Due columns are **empty**.

- **Why the columns are empty:** the renter-list enrichment surfaces
  `active_lease` only from a lease with `status='active'`. A pending lease has no
  active lease → those columns are correctly blank. So the *empty columns are a
  symptom*, not the bug.
- **The bug:** the renter is **Active too early**. The intended lifecycle is
  **Upcoming** (linked to a not-yet-activated lease) → **Active** on
  `rental.lease.activated` (handled by `RenterStatusEventHandler`). The
  prospect-conversion path already births the renter **Upcoming**; the **inline
  new_renter** path (Mode B of the unified New-Lease) appears to leave the renter
  **Active** on creation instead of Upcoming — so it never waits for activation.
- **Proposed fix (confirm):** a renter created for a not-yet-active lease is born
  **Upcoming**; `RenterStatusEventHandler` promotes it to Active on activation
  (already wired). Then Bill Clinton reads *Upcoming* until you complete the
  activation flow, and the property/dates populate once the lease is Active. This
  aligns with §8.3 (nothing is "Active" until the initial obligation is paid and
  the lease is activated).

### 8.4 E2E smoke
`scripts/ops/smoke-e2e-lease-creation.sh` **already** drives the full flow
(Owner→…→Lease→**PATCH sign**→first charge→**PATCH activate**), billing-mode aware.
It will be extended once §8.3 is confirmed (assert the pre-activation invoice +
that activation is blocked until paid, for both modes).

## 9. Build plan for the confirmed changes (Phases 6–10)
| Phase | Scope | Module |
|-------|-------|--------|
| **6** | **Renter born Upcoming** on the inline new_renter New-Lease path (promotion on `lease.activated` already wired). | rental |
| **7** | **Fee resolution** — FeeCatalogReader port: resolve `fee_codes`→FeeCatalog amounts incl. `percent_of_monthly_rent`; wire into `BuildFirstPaymentLineItems`/snapshot. | tenant + rental |
| **8** | **Materialize first invoice pre-activation** — generate the first invoice from the resolved obligation at sign/ready for BOTH billing modes (move invoice-mode off on-activation). | financial + rental |
| **9** | **Gate activation on payment** — `activate` requires the first invoice/row settled (`paid`/`overpaid`) in both modes; 409 otherwise (extend the current gate which treats "no row" as open). | rental |
| **10** | **FE** — panel obligation breakdown from the resolved snapshot (`GET /leases/:id` or `/initial-obligation`), not hardcoded; record-payment acts on the materialized invoice; extend the e2e smoke to assert pre-activation invoice + blocked-until-paid (both modes). | FE + scripts |

**Backend (Phases 6–9 + obligation contract) shipped** — `initial_obligation`
embedded on `GET /api/v1/rental/leases/:id` as
`{deposit, prepaid_rent, fees[], total, paid, outstanding, settled}` (minor units).
**Phase 10 FE:** panel now renders that resolved breakdown (deposit + prepaid +
each fee + total + outstanding) with a fallback to the deposit/rent heuristic;
leaseApi maps `initial_obligation`→`initialObligation`; types added. **Remaining:**
e2e smoke extension (pre-activation invoice + blocked-until-paid, both modes) and
invoice-mode record-payment path verification.

## 10. Smoke findings (dev tenant) + resolution
- **#1 e2e script failed (G10)** — outdated by Phase 8 (invoice-mode first invoice
  now on sign). Script's invoice-mode branch rewritten: assert obligation
  materialized pre-activation → assert activate blocked (409) → settle via
  `POST /payments/invoice-settlement` → activate. **Fixed.**
- **#2 auto-sign** — intended (sign step). No change.
- **#3 first payment reads "overdue"** — correct/expected. No change.
- **#4 "Payment not found" recording invoice-mode payment** — invoice-mode has no
  rent_payments row; now records via `/payments/invoice-settlement` (modal detects
  `payment.invoice_id` + client_id). **Fixed.**
- **#5 invoice preview uses the renter-statement template** — should map to a
  first-invoice template. **OPEN** (documents-module template; separate follow-up).

## 7. Progress
- [x] **Phase 1 — leaseApi activate + 409 + i18n.** Added `leaseApi.activateLease`
  (`PATCH /leases/:id {action:"activate"}`) + `isFirstPaymentRequiredError` /
  `LEASE_FIRST_PAYMENT_NOT_COLLECTED`; facade entry; en/fr `leases.activation.*`
  block (panel/steps/CTAs/obligation/errors/signModal). Spec covers the activate
  payload + 409 detection. Build + typecheck clean.
- [x] **Phase 2 — LeaseActivationPanel stepper.** New `LeaseActivationPanel.vue`
  (3-step stepper driven by `sub_status`, obligation breakdown, per-step CTA);
  rendered in `LeaseDetailView` for pre-active leases. Component spec covers the
  active step/CTA per sub_status + obligation total.
- [x] **Phase 3 — Sign step.** "Mark as Signed" modal (signed_contract_url) wired
  to `leaseApi.signLease`; refetches on success.
- [x] **Phase 4 — Initial payment step.** CTA opens the existing RecordPayment modal
  on the `first_payment` row; `onPaymentRecorded` now also `loadLease()`s so
  `sub_status` advances to ready_to_activate.
- [x] **Phase 5 — Activate + states + realtime.** `onActivate` → `leaseApi.activateLease`,
  success toast + reload; 409 `LEASE_FIRST_PAYMENT_NOT_COLLECTED` → firstPaymentRequired
  toast + jump to Payments; panel hides once active. Build + specs green.
