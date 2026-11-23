# maagi-ui-final ↔ Backend API Alignment

This document summarizes how **maagi-ui-final** is aligned with the current MAAGI backend APIs so the frontend can be updated when the backend changes.

## Base URL

- Frontend `apiClient` uses base URL `/api/v1` (or `VITE_API_URL` / `VITE_API_BASE_URL`).
- All endpoints below are relative to `/api/v1`.

---

## Accounts (Financial Module)

**Prefix:** `/api/v1/accounts`

### Renter accounts

| Frontend API | Backend | Notes |
|-------------|--------|--------|
| `listRenterAccounts({ page, page_size, status?, property_id? })` | `GET /accounts/renters` | Response: `accounts`, `total_count`, `page`, `page_size`, `total_pages` |
| `getRenterAccountStats()` | `GET /accounts/renters/stats` | Response: `counts_by_status`, `total_count`, `total_outstanding` |
| `getRenterAccount(id)` | `GET /accounts/renters/:id` | |
| `createRenterAccount(body)` | `POST /accounts/renters` | `security_deposit` in minor units |
| `initiateRenterSettlement(id, body)` | `POST /accounts/renters/:id/initiate-settlement` | |
| `completeRenterSettlement(id)` | `POST /accounts/renters/:id/complete-settlement` | |
| `writeOffRenterAccount(id, body)` | `POST /accounts/renters/:id/write-off` | |
| `escalateRenterAccount(id, body)` | `POST /accounts/renters/:id/escalate` | |
| `getRenterLedger(id, { page?, page_size?, from_date?, to_date? })` | `GET /accounts/renters/:id/ledger` | |
| `postRenterLedgerCharge(id, body)` | `POST /accounts/renters/:id/ledger/charges` | Amount in minor units |
| `postRenterLedgerPayment(id, body)` | `POST /accounts/renters/:id/ledger/payments` | Amount in minor units |

### Owner accounts

| Frontend API | Backend | Notes |
|-------------|--------|--------|
| `listOwnerAccounts({ page, page_size, status? })` | `GET /accounts/owners` | |
| `getOwnerAccountStats()` | `GET /accounts/owners/stats` | Response: `counts_by_status`, `total_count`, `total_owed` |
| `getOwnerPendingPayout({ page?, page_size? })` | `GET /accounts/owners/pending-payout` | |
| `getOwnerAccount(id)` | `GET /accounts/owners/:id` | |
| `createOwnerAccount(body)` | `POST /accounts/owners` | |
| `getOwnerLedger(id, { page?, page_size? })` | `GET /accounts/owners/:id/ledger` | |

### Agency account (one per tenant)

| Frontend API | Backend | Notes |
|-------------|--------|--------|
| `getAgencyAccount()` | `GET /accounts/agency` | Get or create agency account |
| `getAgencyLedger({ page?, page_size? })` | `GET /accounts/agency/ledger` | Response: `entries`, `total`, `page`, `limit` |
| `getAgencyStats()` | `GET /accounts/agency/stats` | |
| `postAgencyIncome(body)` | `POST /accounts/agency/ledger/income` | Amount in minor units |
| `postAgencyExpense(body)` | `POST /accounts/agency/ledger/expense` | Amount in minor units |

---

## Engagements (Engagement Module)

**Prefix:** `/api/v1/engagements` and `/api/v1/properties/:id/engagements`

### List & filters

- **Backend** `GET /engagements` query params: `offset`, `limit`, `type`, `status`, `property_id`, `owner_id` (all optional).
- **Frontend** sends: `offset`, `limit` (or derived from `page`/`limit`), `type`, `status`, `property_id`, `owner_id`. Backend does not use `search`, `sort_by`, `sort_order` (ignored).

### Response shapes

- List: `{ engagements, total, offset, limit }` (wrapped in standard `{ success, message, data }`).
- Statistics: `GET /engagements/statistics` → `total`, `by_status`, `by_type`, `by_type_and_status`, `expiring_soon`, `drafts_count`.
- Property-scoped: `GET /properties/:id/engagements` returns an **array** of engagements (in `data`).

### Create / update

- **Create:** `POST /engagements` — `owner_id` is **optional** (backend allows engagement without owner).
- **Update:** `PATCH /engagements/:id` — accepts `start_date`, `end_date`, `commission_rate`, `metadata`, `notes`.

### Lifecycle

- `POST /engagements/:id/activate`
- `POST /engagements/:id/pause`
- `POST /engagements/:id/close`

---

## Standard response wrapper

Backend uses:

```json
{ "success": true, "message": "...", "data": { ... } }
```

Frontend `accountApi` and `engagementApi` use a `getData<T>(response)` helper that returns `response.data?.data ?? response.data` so both wrapped and unwrapped responses work.

---

## When the backend changes

1. **New endpoint:** Add the method to the appropriate `*Api.ts` service and call it from views/stores.
2. **Renamed/removed endpoint:** Update the service and any callers; consider feature flags if rolling out gradually.
3. **Response shape change:** Update the corresponding type in `src/types/*.ts` and the service’s mapping if needed.
4. **New query/body params:** Extend the request type and pass through in the service.

After changes, run:

- `npm run type-check`
- `npm run lint`
- Manual smoke tests against the running backend.
