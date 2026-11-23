# Owner – Backend Actions Reference

**Purpose:** Confirm what actions can be performed on owners in the backend and what is missing or inconsistent on the frontend.

---

## 1. Backend Owner Routes (API)

All under `/api/v1/owners` (auth + data-access middleware).

| Method      | Path                                    | Handler               | Description                                                                                                   |
| ----------- | --------------------------------------- | --------------------- | ------------------------------------------------------------------------------------------------------------- |
| **POST**    | ``                                      | CreateOwner           | Create a new owner                                                                                            |
| **GET**     | ``                                      | ListOwners            | List owners (paginated, filters: status, search, owner_type)                                                  |
| **GET**     | `/:id`                                  | GetOwner              | Get owner by ID (masked sensitive data)                                                                       |
| **GET**     | `/:id/full`                             | GetOwnerFull          | Get owner with full unmasked data (elevated permission)                                                       |
| **PUT**     | `/:id`                                  | UpdateOwner           | Update owner (including **status**: active / inactive / suspended)                                            |
| **DELETE**  | `/:id`                                  | DeleteOwner           | **Soft delete** owner (sets status to `"deleted"`); see rules below                                           |
| **PATCH**   | `/bulk-status`                          | BulkUpdateStatus      | Set status to **active** or **inactive** for multiple owners (body: `owner_ids`, `status`, optional `reason`) |
| POST        | `/:id/bank-accounts`                    | CreateBankAccount     | Add bank account                                                                                              |
| GET         | `/:id/bank-accounts`                    | GetBankAccounts       | List bank accounts (masked)                                                                                   |
| GET         | `/:id/bank-accounts/full`               | GetBankAccountsFull   | List bank accounts (full data, elevated)                                                                      |
| POST        | `/:id/send-invitation`                  | SendInvitation        | Send portal invitation                                                                                        |
| GET         | `/:id/properties`                       | ListPropertiesByOwner | List owner's properties                                                                                       |
| GET         | `/:id/properties/stats`                 | GetPropertyOwnerStats | Owner property stats                                                                                          |
| (Financial) | `/:id/statements`, `/:id/balance`, etc. | OwnerFinancialHandler | Statements, balance, payment schedule, etc.                                                                   |

---

## 2. Delete vs Deactivate – Backend Semantics

### Deactivate (recommended for "stop using this owner")

- **Meaning:** Owner remains in the system but is no longer treated as active (e.g. excluded from payment runs, some lists).
- **How:**
  - **Single owner:** `PUT /owners/:id` with body `{ "status": "inactive" }`.
  - **Multiple owners:** `PATCH /owners/bulk-status` with body `{ "owner_ids": ["..."], "status": "inactive", "reason": "optional" }`.
- **Backend:** `UpdateOwnerRequest` has `Status *string`; list/filters use `status != "deleted"`. So `inactive` owners are still visible in lists when not filtered by status.

### Delete (soft delete – use with care)

- **Meaning:** Owner is soft-deleted: repository sets `status = "deleted"`. They are excluded from normal lists (all queries filter `status != "deleted"`).
- **How:** `DELETE /owners/:id` (optional query: `?reason=...`; default reason: "Deleted by admin").
- **Backend rules:**
  1. **Owner must have no active properties.**
     If the owner has any active property ownerships, the service returns an error:
     `"cannot delete owner with N active properties"` (and does not change status).
  2. **Soft delete only:** Repository does not remove the row; it updates `status` to `"deleted"`.

So in practice:

- **Deactivate** = set status to `inactive` (reversible, no property check).
- **Delete** = set status to `deleted` (stronger hide, **only when owner has zero active properties**).

---

## 3. Backend Implementation Details

- **Owner status (domain/repo):** Values used in DB and filters include `active`, `inactive`, `pending`, `deleted`. List/count queries exclude `deleted` unless explicitly otherwise.
- **DeleteOwner (service):**
  - Validates owner exists.
  - Loads property ownerships; if any is active, returns error and does not delete.
  - Calls repo `Delete(ctx, tenantID, ownerID)` which does `UPDATE ... SET status = 'deleted'`.
- **UpdateOwner:** Can set `status` to allowed values (e.g. active, inactive, suspended) via `UpdateOwnerRequest.Status`.
- **BulkUpdateStatus:** Body: `owner_ids` (required, 1–100), `status` (required, `active` | `inactive`), optional `reason`. Updates each owner's status.

---

## 4. Frontend vs Backend (current state)

| Backend action                             | Frontend                                   | Notes                                                                                                 |
| ------------------------------------------ | ------------------------------------------ | ----------------------------------------------------------------------------------------------------- |
| **PUT /owners/:id** (update, incl. status) | ✅ `ownerApi.updateOwner(id, data)`        | Used by edit page; supports `status: 'inactive'` / `'active'`.                                        |
| **Deactivate (PUT with status inactive)**  | ✅ `ownerApi.deactivateOwner(id)`          | Implemented; calls `updateOwner(id, { status: 'inactive' })`.                                         |
| **Activate (PUT with status active)**      | ✅ `ownerApi.activateOwner(id)`            | Implemented; calls `updateOwner(id, { status: 'active' })`.                                           |
| **DELETE /owners/:id**                     | ✅ `ownerApi.deleteOwner(id, reason?)`     | Implemented; backend error (e.g. "cannot delete owner with N active properties") is shown in a toast. |
| **PATCH /owners/bulk-status**              | ✅ `ownerApi.bulkUpdateOwnerStatus(...)`   | Owner list has row selection and bulk **Deactivate selected** / **Activate selected** (up to 100).    |
| **POST /owners/:id/send-invitation**       | ✅ `ownerApi.sendOwnerInvitation(ownerId)` | Implemented; Owner detail actions menu includes "Send portal invitation".                             |
| **Owner detail/list Delete**               | ✅ Wired                                   | Both pages call `ownerApi.deleteOwner` with confirmation and error handling.                          |
| **Deactivate / Activate in UI**            | ✅ Wired                                   | Detail and list show **Deactivate** (when active) or **Activate** (when inactive/suspended).          |

---

## 5. Frontend implementation (done)

- **Owner detail:** Actions menu shows **Send portal invitation**, **Deactivate** (when status is active), **Activate** (when inactive/suspended), and **Delete**. Delete calls `ownerApi.deleteOwner(id)`; on backend error (e.g. "cannot delete owner with N active properties") the message is shown in a toast.
- **Owner list:** Per-row actions include View, Edit, **Deactivate** or **Activate** (by status), and **Delete** with the same delete/error handling.
- **Bulk status:** Owner list has row selection (checkboxes), a bulk toolbar when rows are selected, and **Deactivate selected** / **Activate selected** buttons that call `ownerApi.bulkUpdateOwnerStatus(ownerIds, status)` (up to 100 per request). Success/partial/failure toasts and selection clear after the request.

---

## 6. File References (Backend)

- **Routes:** `internal/modules/owner/presentation/routes/owner_routes.go`
- **Handler:** `internal/modules/owner/presentation/handlers/owner_handler.go` (GetOwner, CreateOwner, UpdateOwner, DeleteOwner, BulkUpdateStatus, bank accounts, etc.)
- **Service:** `internal/modules/owner/application/services/owner_service.go` (UpdateOwner, DeleteOwner with "no active properties" check)
- **DTOs:** `internal/modules/owner/application/services/owner_dto.go` (CreateOwnerRequest, UpdateOwnerRequest, BulkStatusUpdateRequest)
- **Repository:** `internal/modules/owner/infrastructure/repositories/owner_repository.go` (Delete sets `status = 'deleted'`)

---

## 7. API actions – frontend coverage (complete)

All backend owner-related actions under `/api/v1/owners` now have API methods in `ownerApi.ts` and UI flows where applicable.

| Backend action                                                         | ownerApi                                     | UI                                                                                                |
| ---------------------------------------------------------------------- | -------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| **GET /owners/:id/full** (GetOwnerFull)                                | ✅ `getOwnerFull(id)`                        | ✅ OwnerDetailPage: "View full details" (elevated); modal with unmasked data.                     |
| **GET /owners/:id/bank-accounts/full** (GetBankAccountsFull)           | ✅ `getBankAccountsFull(ownerId)`            | ✅ OwnerDetailPage: Bank accounts + "View full" (elevated); modal with full account numbers.      |
| **GET /owners/:id/properties/stats** (GetPropertyOwnerStats)           | ✅ `getPropertyOwnerStats(ownerId)`          | ✅ OwnerDetailPage: stats block (active, occupied, units, occupancy, for rent/sale, total value). |
| **PUT /owners/expenses/:expense_id/approve** (ApproveExpense)          | ✅ `approveExpense(expenseId, notes?)`       | ✅ OwnerStatementDetailPage: Approve button on pending expenses; refresh + toast.                 |
| **PUT /owners/adjustments/:adjustment_id/approve** (ApproveAdjustment) | ✅ `approveAdjustment(adjustmentId, notes?)` | ✅ OwnerStatementDetailPage: Approve button on pending adjustments; refresh + toast.              |
| **GET /owners/payment-waves/schedule** (GetPaymentWaveSchedule)        | ✅ `getPaymentWaveSchedule(month, year)`     | ✅ PaymentWavesPage: month/year selector; Wave 1 & 2 cards.                                       |
| **POST /owners/payment-waves/process** (ProcessPaymentWave)            | ✅ `processPaymentWave(payload)`             | ✅ PaymentWavesPage: Dry run and Process per wave; result (success/failed, errors).               |
| **POST /owners/transfer-orders** (CreateTransferOrders)                | ✅ `createTransferOrders(payload)`           | ✅ PaymentWavesPage: statement IDs, grouping, Create transfer orders; result and download links.  |

**All covered**

- **Approve expense / adjustment:** OwnerStatementDetailPage shows an Approve button for pending expenses and adjustments; calls `approveExpense` / `approveAdjustment`, then refreshes and shows a toast.
- **Full owner / bank data:** OwnerDetailPage has "View full details" and Bank accounts + "View full" (elevated); modals show unmasked data.
- **Property stats:** OwnerDetailPage displays stats from `getPropertyOwnerStats` (active, occupied, units, occupancy, for rent/sale, total value).
- **Payment waves / transfer orders:** PaymentWavesPage provides schedule (month/year), dry run/process per wave, and Create transfer orders with result and download links. Schedule API errors (e.g. backend HoldThreshold type issue) are handled gracefully with a retry option.

---

_Summary: **All** owner-related API actions provided by the backend for property owners are implemented on the frontend: ownerApi methods exist for every route, and UI flows (OwnerDetailPage, OwnerStatementDetailPage, OwnerManagementPage, PaymentWavesPage) cover full/full bank, property stats, approve expense/adjustment, and payment waves + transfer orders._
