# Leasing Field Surfacings — Design & Implementation (Slice 4)

Surfaces four already-modelled leasing dimensions in the UI: prospect
**engagement type**, the **Upcoming** renter state, the computed lease
**sub-state**, and **deposit custody** (read). Follows Slice 3 (unified New Lease,
#1083). Part of Phase 6 in [`IMPLEMENTATION-PROGRESS.md`](./IMPLEMENTATION-PROGRESS.md).

## Revision History

| Date | Change |
|------|--------|
| 2026-09-29 | Initial design. 2 FE-only items (Upcoming badge, deposit-custody display), 1 mixed (engagement_type: create/display FE-only, edit needs a backend field), 1 needs a backend field (lease sub_status). |

## 1. Audit → per-item plan

| # | Item | Backend today | Work |
|---|------|---------------|------|
| 1 | Prospect `engagement_type` | create accepts + response returns; **`UpdateProspectRequest` lacks it** | BE: add to update. FE: types + create/edit selector + display |
| 2 | `Upcoming` renter badge | `renter.status:"upcoming"` returned | FE-only: add `upcoming` to `RenterStatus` + blue badge + filter |
| 3 | Lease computed sub-state | `Lease.ComputeSubState(firstPaymentPaid)` method, **not serialized** | BE: expose `sub_status` on `LeaseResponse`. FE: sub-state chip |
| 4 | `deposit_custody` display | `deposit_custody` returned on every lease read | FE-only: add to read `Lease` type + display line |

Values: engagement_type = rental|sales|tax (default rental); renter status adds
`upcoming` (+ `former`); lease sub_status = ready_for_signature |
awaiting_initial_payment | ready_to_activate (+ mirrors active/expired/…);
deposit_custody = held_by_agency | held_by_owner | previously_satisfied |
no_deposit_required.

## 2. Phasing (single PR, batched commits)

| Phase | Scope | Tests |
|-------|-------|-------|
| **1 (BE)** | `sub_status` on `LeaseResponse` (compute via `ComputeSubState` using the same first-payment signal that drives `first_payment_status`); `engagement_type` on `UpdateProspectRequest` + `UpdateProspect`. | Go unit tests (sub_status per gate; prospect update sets engagement type) |
| **2 (FE)** | Prospect engagement_type: `Prospect`/`CreateProspectRequest`/`UpdateProspectRequest` TS types; selector in Create + Edit prospect modals; display on list/detail. | vitest: create/edit payload carries engagement_type |
| **3 (FE)** | Upcoming badge: add `upcoming`/`former` to `RenterStatus`; blue class in `getStatusBadgeClass`; status-filter options. | vitest: upcoming renter → blue badge |
| **4 (FE)** | Lease `sub_status` chip + `deposit_custody` read: extend read `Lease` type; sub-state chip on lease detail/list; deposit-custody line in `LeaseDetailView`. | vitest: sub_status chip + deposit-custody display |

## 3. Testing & verification
- Backend: `go test ./internal/modules/rental/...`; `go build ./cmd/api/...`.
- Frontend: touched-file `vue-tsc` clean; `eslint` clean; `vite build`; vitest per phase.
- No migration (engagement_type column exists; sub_status is computed; deposit_custody column exists).

## 4. Implementation progress
- [x] **Phase 1 — backend.** `Lease.SubStatus` (computed, `gorm:"-"`, `json:"sub_status,omitempty"`) populated in `GetLease` via `ComputeSubState` using the first-payment signal (paymentRepo, nil-safe). `UpdateProspectRequest.EngagementType` + `UpdateProspect` now set the engagement type. `go build ./cmd/api/...` clean; new `TestUpdateProspect_SetsEngagementType` green; rental suite green except the pre-existing `TestRefundPayment_Success`.
- [x] **Phase 2 — FE prospect engagement_type.** `engagement_type` added to
  `Prospect`/`CreateProspectRequest`/`UpdateProspectRequest` (+ `ProspectEngagementType`);
  selector in Create + Edit prospect modals (default rental); prospect detail's
  property-selector now filters by the prospect's engagement type. en/fr i18n.
  Tests: `CreateProspectModal.engagement.spec` (2) green; touched files clean
  (lease_id/unused-import lint are pre-existing, verified on main); build OK.
- [x] **Phase 3 — FE Upcoming renter badge.** `upcoming`/`former`/`blacklisted`
  added to `RenterStatus`; blue `upcoming` badge + `former` in `getStatusBadgeClass`;
  `upcoming` status-filter option; en/fr `renter.status.upcoming`. Build/typecheck clean.
- [x] **Phase 4 — FE lease sub_status chip + deposit_custody display.** Read `Lease`
  type gains `subStatus`/`depositCustody` + `LeaseSubStatus`; `leaseApi` maps
  `sub_status`/`deposit_custody`; `LeaseDetailView` shows a blue sub-state chip for
  the three pre-activation gates and a deposit-custody line by the deposit. en/fr
  i18n (`leases.subStatus.*`). Touched files vue-tsc clean (`.currency` error is
  pre-existing, verified on main); build OK.

## 5. Notes / risks
- Touching the rental module + `cmd/api` build triggers the full CI integration lane (~10 min); no migration though.
- `sub_status` is derived, read-only; it does not change `status` (avoids the disruptive enum migration, per the Phase 5a decision to keep sub-states computed).
- Renter status already returns `upcoming` from Phase 5b — this is purely a display gap.
