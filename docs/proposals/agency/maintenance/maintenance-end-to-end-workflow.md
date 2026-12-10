# Maintenance from start to finish

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal, agreed with the product owner: one Maintenance workspace; one supplier directory (contractors and vendors merged); work orders in scope; agency-owner approval above an agency threshold; suppliers act through a no-login link; costs flow to the payer's account. |

> **Status: AGREED, not started.** Part of the agency workflows wave.

## 1. Problem

Maintenance is spread over screens that don't connect, and the end-to-end resolution has no single path.

- `/agency/maintenance` (dashboard), `/agency/maintenance/requests` (list, detail, create) and
  `/agency/maintenance/contractors` (not in the menu, reachable only from the dashboard).
- **Two supplier directories for the same records.** "Contractors" (`/maintenance/contractors`) and
  "Vendors" (`/vendors`, under Operations) both read `financial.vendors`; a contractor is a vendor of kind
  `contractor` with the same id (`financial/domain/vendor.go`). Contractor vendors can only be created
  through the maintenance endpoint.
- **Work orders have a full API and no screen.** `/maintenance/work-orders` and its lifecycle exist;
  `useMaintenanceAgency.fetchWorkOrders` and `services/workOrderApi.ts` are not used by any view. Completing
  a work order already creates an expense (`work_order_completed_expense_handler.go`).
- **Frontend statuses don't match the backend.** Requests: the frontend uses acknowledged, waiting_parts,
  waiting_approval, closed; the backend uses reviewing, assessing, approved, rejected, scheduled, follow_up.
  Work orders differ the same way. The database CHECK is correct (it includes `scheduled`).
- No approval rule on cost, and no link from a cost to the owner's funds or the renter's account.
- Legacy routes render the wrong view (`/property-manager/maintenance`, `/tenant/maintenance-status`), and
  two renter-portal routes share `/renter/maintenance`.

## 2. Target workflow

| Step | Who | What |
|------|-----|------|
| 1. Request | Renter (portal), agency staff, or a move-in/out inspection | Unit, category, description, photos, urgency. |
| 2. Triage | Agency staff | Accept or reject (with reason), priority, **who pays**: owner, agency or renter. |
| 3. Estimate and approval | Agency staff; agency owner above the threshold | Estimated cost. Above `approvals.maintenance.agency_owner_above` the work order waits for the **agency owner's** approval; below it, it proceeds. |
| 4. Work order | Agency staff | Supplier from the directory, scheduled date. A request can have several work orders. |
| 5. Work done | Supplier (no-login link) or staff | Accept the job, propose a date, mark done with photos and the supplier's invoice. |
| 6. Confirmation | Renter (portal) or staff | Confirm resolved, or reopen with a reason (follow-up). |
| 7. Cost | System | The supplier bill becomes a payable in the Payment Center. If the owner pays, it is deducted on the owner funds sheet and the owner statement; if the renter pays, it is charged to the renter account; if the agency pays, it is an agency expense. |
| 8. Closed | System | When the work is confirmed and the cost is settled. |

The approval is the **agency owner's** (the agency's own decision maker), not the property owner's. The
threshold is one agency setting in the existing `approvals` config group (where
`approvals.lease_terms.mode` already lives), so payouts, expenses and maintenance share one approvals area.

## 3. Statuses

One status set, used by backend and frontend alike (backend values are the source):

- **Request:** submitted → reviewing → approved \| rejected → in_progress → completed → closed, plus
  on_hold, cancelled, follow_up. `assessing` and `scheduled` on the request are derived from its work
  orders rather than set by hand.
- **Work order:** pending (awaiting approval) → assigned → scheduled → in_progress → completed, plus
  on_hold, cancelled, rejected.

`frontend/maagi-ui/src/types/maintenance.ts` is aligned to these; labels are translated, never raw values.

## 4. Suppliers

- One **Suppliers** directory replaces Contractors and Vendors: a type filter (contractor, utility,
  service, other) and trade/specialty for contractors.
- Created from one form; the contractor-only creation path is folded into it.
- `/vendors` and `/agency/maintenance/contractors` redirect to the new directory.
- A supplier needs a phone number (for the link) and, to be paid, a payout destination.

**No-login link for suppliers:** a single-use, time-limited link sent by SMS or WhatsApp for one work
order. It lets the supplier accept or decline, propose a date, and mark the job done with photos and an
invoice amount. It is the same link mechanism as the partner visit link (prospect sources proposal) and
the planned mobile money payment links. Staff can always record the same steps themselves.

## 5. Screens

One **Maintenance** workspace (Operations menu) with tabs:

- **Dashboard** — the current KPIs, plus "waiting for approval" and "waiting for confirmation".
- **Requests** — list and detail; the detail shows its work orders, approval, cost and who pays.
- **Suppliers** — the merged directory.

Approvals above the threshold also appear in My Work → Approvals for the agency owner.

## 6. Increments

1. Status alignment, supplier directory merge, redirects, menu.
2. Work orders inside the request detail (create, assign, schedule, complete), who pays, cost.
3. Approval threshold and agency-owner approval.
4. Costs flowing to the Payment Center, the owner funds sheet and the renter account.
5. Supplier no-login link (shares the link mechanism with partner visits).
6. Remove the legacy and duplicate routes; retire `POST /:id/transition` on maintenance.

## 7. Open points

- Default value of the threshold per country pack (proposal: none set, so every work order with a cost
  needs approval until the agency sets it).
