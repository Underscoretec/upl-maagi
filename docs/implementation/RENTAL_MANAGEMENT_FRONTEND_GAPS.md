# Rental Management: Backend vs Frontend Gap Analysis

This document lists backend rental endpoints and features that are **not yet used** (or only partially used) in the frontend, so you can decide what to implement next.

## Summary

| Area                      | Status         | Gaps                                                                                                                                                                                                                                |
| ------------------------- | -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Renters**               | ✅ Done        | Renter enhancements completed (see RENTER_MANAGEMENT_FRONTEND_ENHANCEMENTS.md). Identity (masked/full/verify/reject) is wired on RenterDetailPage.                                                                                  |
| **Prospects**             | ✅ Done        | Create, list, get, update, submit-application, approve, reject, vetting-status are used.                                                                                                                                            |
| **Leases**                | ✅ Mostly done | List search wired (GET /rental/leases?search=). Delete removed from UI (backend has no DELETE).                                                                                                                                     |
| **Payments**              | ✅ Done        | RentPaymentsPage: due-in-range, financial-summary, process-overdue. searchPayments in API (optional UI).                                                                                                                            |
| **Renter docs / history** | ⚠️ Partial     | addRenterDocument (JSON), addRentalHistory in renterApi; Documents + Rental history sections + modals on RenterDetailPage. **Rental history does not persist:** backend does not store or return it on GET (see Backend ask below). |

---

## 1. Renters — Done

- All main renter endpoints are used (list, get, create, update, verify, reject, export, pending/verified, search, verify-for-lease, invoices, employment/financial/preferences/references).
- Identity (GET masked/full, verify, reject) is used on **RenterDetailPage** (Identity section + modals).
- **Done:** `POST /rental/renters/:id/documents` — `renterApi.uploadDocument` exists but **no UI** calls it (no “Upload document” for renter profile).
- **Not in frontend:** `POST /rental/renters/:id/rental-history` — no method in renterApi and no UI for “Add rental history”.

---

## 2. Leases — Mostly Done

| Backend                                                 | Frontend                                                                                        |
| ------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| POST /rental/leases                                     | ✅ createLease                                                                                  |
| GET /rental/leases                                      | ✅ listLeases                                                                                   |
| GET /rental/leases/:id                                  | ✅ getLease                                                                                     |
| PUT /rental/leases/:id                                  | ✅ updateLease                                                                                  |
| **DELETE /rental/leases/:id**                           | ❌ Backend has no DELETE — "Delete lease" removed from LeaseManagementPage and LeaseDetailPage. |
| POST sign, activate, terminate, cancel, renew, validate | ✅ All used                                                                                     |
| Parties: add, get, update, remove                       | ✅ In leaseApi                                                                                  |
| GET /rental/leases/active                               | ✅ getActiveLeases                                                                              |
| GET /rental/leases/expiring                             | ✅ getExpiringLeases (with days param)                                                          |
| GET /rental/leases (query `search`)                     | ✅ listLeases accepts `search`; LeaseManagementPage uses it (search on Enter).                  |
| POST /rental/leases/search                              | Optional; list with `search` param used for list page.                                          |
| GET /rental/leases/:id/payments                         | Equivalent: UI uses GET /rental/payments with `lease_id` filter.                                |

**UI flows:** Lease list search runs on Enter. Lease detail shows only "Terminate" (active) or "Cancel lease" (draft/pending)—no Delete.

---

## 3. Payments — Done

| Backend                                | Frontend                                                              |
| -------------------------------------- | --------------------------------------------------------------------- |
| POST /rental/payments                  | ✅ createPayment                                                      |
| GET /rental/payments                   | ✅ listPayments                                                       |
| GET /rental/payments/:id               | ✅ getPayment                                                         |
| POST /rental/payments/:id/process      | ✅ processPayment                                                     |
| POST /rental/payments/:id/late-fee     | ✅ applyLateFee                                                       |
| POST /rental/payments/:id/refund       | ✅ refundPayment                                                      |
| GET /rental/payments/overdue           | ✅ getOverduePayments                                                 |
| GET /rental/payments/pending           | ✅ getPendingPayments                                                 |
| GET /rental/payments/due-in-range      | ✅ getPaymentsDueInRange — used on **RentPaymentsPage**               |
| POST /rental/payments/search           | ✅ searchPayments (API; optional UI)                                  |
| GET /rental/payments/financial-summary | ✅ getFinancialSummary — used on **RentPaymentsPage**                 |
| POST /rental/payments/process-overdue  | ✅ processOverduePayments — "Process overdue" on **RentPaymentsPage** |

**UI:** **RentPaymentsPage** (`/lease-management/rent-payments`) shows date range, financial summary (total due/paid, overdue count), payments due in range, and "Process overdue" button. Linked from Lease Management header.

---

## 4. Prospects — Done

Create, list, get, update, submit-application, approve, reject, getVettingStatus are implemented and used. No known gaps.

---

## 5. Completed Items

- **Renter documents:** Add UI that calls `renterApi.uploadDocument(renterId, formData)` (e.g. on RenterDetailPage or RenterEditPage) so users can upload documents for a renter.
- **Rental history:** If you want “Add rental history” in the UI, add `addRentalHistory(renterId, payload)` in renterApi and a small form/modal that calls it.
- **Lease delete:** Either remove `leaseApi.deleteLease` and any “Delete lease” button, or add a DELETE endpoint on the backend and keep the current frontend.

---

## Next Steps (if you want to close gaps)

1. **Lease:** ✅ Delete removed from UI. List search wired (Enter to search).
2. **Payments:** Implement in frontend: due-in-range, search, financial-summary, process-overdue (API + UI where useful).
3. **Renter:** Add “Upload document” UI using `renterApi.uploadDocument`; optionally add “Rental history” UI and `addRentalHistory` in renterApi.
4. **Lease search:** List page uses GET /rental/leases?search=… . POST /rental/leases/search is optional.

---

## Backend ask: Renter rental history

**Current behavior:** The frontend has "Add rental history" on RenterDetailPage and calls `POST /rental/renters/:id/rental-history`. The API accepts the payload and returns the renter with `rental_history` in the response, but **rental history is not persisted**. The domain model uses `RentalHistory []RentalHistoryEntry` with `gorm:"-"`, so:

- **GET** `/rental/renters/:id` never returns `rental_history` (it is not loaded from the DB).
- After adding an entry and refreshing the page, the list is empty.

**Ask for backend team:** Persist rental history (e.g. add a `rental_history` JSONB column on `rental.renters` and a type that implements Value/Scan, or an equivalent) and populate it when returning a renter from GET `/rental/renters/:id`, so the frontend can display it after reload.
