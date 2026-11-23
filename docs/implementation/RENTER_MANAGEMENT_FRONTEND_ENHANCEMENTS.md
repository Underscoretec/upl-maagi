# Renter Management Frontend Enhancements

This document describes the plan and implementation status for integrating all backend renter endpoints into the frontend renter management module.

## Overview

The backend exposes several rental renter endpoints that were not previously used by the frontend. This enhancement adds full integration for export, lookup by user ID, profile-level reject, pending/verified lists, POST search, verify-for-lease, and renter-scoped invoices.

## Backend Endpoints (Reference)

| Endpoint                               | Method | Purpose                                                                 |
| -------------------------------------- | ------ | ----------------------------------------------------------------------- |
| `/rental/renters/export`               | GET    | Export renters as CSV                                                   |
| `/rental/renters/by-user/:user_id`     | GET    | Get renter profile by user ID                                           |
| `/rental/renters/:id/reject`           | POST   | Reject renter profile (body: `{ "reason": "..." }`)                     |
| `/rental/renters/pending-verification` | GET    | List renters pending verification                                       |
| `/rental/renters/verified`             | GET    | List verified renters                                                   |
| `/rental/renters/search`               | POST   | Search renters (body: RenterSearchCriteria)                             |
| `/rental/renters/:id/verify-for-lease` | GET    | Check qualification for lease (query: `monthly_rent`, `currency`)       |
| `/rental/renters/:id/invoices`         | GET    | List invoices for renter (query: `page`, `page_size`, `status`, `type`) |

## Implementation Plan

### 1. Renter API service (`frontend/maagi-ui-final/src/services/renterApi.ts`) — DONE

- [x] **exportRentersCSV()** – `GET /rental/renters/export`, return `Blob`, trigger download in UI.
- [x] **getRenterByUserId(userId)** – `GET /rental/renters/by-user/:user_id`.
- [x] **rejectRenterProfile(renterId, reason)** – `POST /rental/renters/:id/reject` with `{ reason }`.
- [x] **getPendingVerificationRenters()** – `GET /rental/renters/pending-verification`, normalize to `RenterListResponse`.
- [x] **getVerifiedRenters()** – `GET /rental/renters/verified`, normalize to `RenterListResponse`.
- [x] **searchRenters(payload)** – `POST /rental/renters/search` with criteria (search_text, filters, offset, limit).
- [x] **verifyRenterForLease(renterId, monthlyRent, currency?)** – `GET /rental/renters/:id/verify-for-lease?monthly_rent=&currency=XOF`, return qualification + missing docs.
- [x] **getRenterInvoices(renterId, params?)** – `GET /rental/renters/:id/invoices` with pagination/filters.
- [x] Deprecate **updateRenterStatus** (backend has no `PATCH /rental/renters/:id/status`).
- [x] Deprecate **bulkImportRenters** (backend has no `POST /rental/renters/bulk-import`); keep using job-based import.

### 2. Renter list page (`RenterManagementPage.vue`) — DONE

- [x] Add "Export CSV" button calling `exportRentersCSV()` and triggering file download.
- [x] Add verification filters: "Pending verification" and "Verified" using `getPendingVerificationRenters()` and `getVerifiedRenters()`.
- [x] Add "Reject" action in row actions calling `rejectRenterProfile(id, reason)` with a reason modal.

### 3. Renter detail page (`RenterDetailPage.vue`) — DONE

- [x] Use `renterApi.getRenterInvoices(renterId, params)` instead of `invoiceApi.getInvoices({ renter_id })`.
- [x] Add "Reject profile" action with reason modal calling `rejectRenterProfile`.

### 4. Renter edit page (`RenterEditPage.vue`) — DONE

- [x] On save: send basic profile via `PUT /rental/renters/:id`; send employment via `PUT .../employment`, financial via `PUT .../financial`, preferences via `PUT .../preferences`, and emergency contact via `POST .../references` when those sections have data. Public methods `setEmploymentInfo`, `setFinancialInfo`, `setRentalPreferences`, `addReference` added to `renterApi.ts`.

### 5. Create lease page (`CreateLeasePage.vue`) — DONE

- [x] When renter and monthly rent are set, call `verifyRenterForLease(renterId, monthlyRent, currency)` and display qualification status, income-to-rent ratio, and missing documents.

### 6. getRenterByUserId usage

- [x] Method `getRenterByUserId(userId)` is available in `renterApi.ts`. Use where the UI has a `user_id` (e.g. from auth or user list) and needs to load the renter profile.

### 7. i18n — DONE

- [x] Added keys: `renters.export.csv`, `renters.filters.pendingVerification`, `renters.filters.verified`, `renters.actions.rejectProfile`, `renters.profile.*` (reject modal), `renters.qualification.*` (lease creation). English and French.

---

## Implementation Status

_Completed 2025-01-30._

- **1. renterApi.ts**: Done
- **2. RenterManagementPage.vue**: Done (Export CSV, Pending/Verified filters, Reject profile action + modal)
- **3. RenterDetailPage.vue**: Done (getRenterInvoices, Reject profile action + modal)
- **4. RenterEditPage.vue**: Done (full edit flow: basic PUT + employment, financial, preferences, reference endpoints)
- **5. CreateLeasePage.vue**: Done (verify-for-lease qualification block)
- **6. getRenterByUserId**: API method available; use where `user_id` is in context
- **7. i18n**: Done (en + fr)
