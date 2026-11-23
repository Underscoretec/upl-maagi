## Title

**API request: Update and delete owner bank accounts (for Edit / Remove on Owner Detail)**

---

## Context (frontend)

On the **Owner Detail** page we want to let users **edit** and **remove** bank accounts. We already have the UI ready (edit modal with validation, delete confirmation dialog) but we need two API endpoints to call. This ticket is a request for those endpoints from a frontend perspective: we only specify the contract we need, not how the backend implements it.

---

## 1. Update a bank account

**What we need:** One endpoint to update an existing bank account for an owner (partial update: only send fields that changed).

**Request**

- **Method:** `PATCH`
- **URL:** Same base as existing owner bank-accounts, with an account identifier. For example:
  - `PATCH /api/v1/owners/{ownerId}/bank-accounts/{accountId}`
  - (Exact path and API prefix to match your existing owners/bank-accounts routes.)
- **Headers:** Same auth as other owner endpoints (e.g. Bearer token).
- **Body (JSON):** Object with only the fields we want to change. All keys optional. We may send any subset of:
  - `account_holder_name` (string)
  - `bank_name` (string)
  - `account_number` (string)
  - `bank_code` (string)
  - `iban` (string)
  - `swift` (string)
  - `account_type` (string, e.g. `"bank"`, `"mobile_money"`, `"cash"`, `"other"`)
  - `currency` (string, max 3 characters, e.g. `"XOF"`, `"USD"`)
  - `is_primary` (boolean)
  - `notes` (string)

**Response we expect**

- **Success (e.g. 200):** JSON in the same wrapper format as the rest of the app (e.g. `{ "data": { ... } }`). The `data` object should be the updated bank account in the **same shape** as one item from `GET .../owners/{ownerId}/bank-accounts` (so we can refresh the list or update local state).
- **Errors:** Standard HTTP status codes (e.g. 400 invalid body/params, 401 unauthorized, 403 forbidden, 404 account not found, 422 validation).

---

## 2. Delete a bank account

**What we need:** One endpoint to remove an existing bank account for an owner (soft delete is fine; we just need it to no longer appear in the list).

**Request**

- **Method:** `DELETE`
- **URL:** Same base as above, with the same account identifier. For example:
  - `DELETE /api/v1/owners/{ownerId}/bank-accounts/{accountId}`
- **Headers:** Same auth as other owner endpoints.

**Response we expect**

- **Success (e.g. 200 or 204):** No body required, or a simple success wrapper (e.g. `{ "data": null }`). After a success we will refetch `GET .../owners/{ownerId}/bank-accounts` to update the list.
- **Errors:** Standard HTTP status codes (e.g. 401, 403, 404 account not found).

---

## How we’ll use this on the frontend

- **Edit:** User clicks Edit on a bank account card → we open a modal with current values (from the list), user edits and saves → we call the **PATCH** endpoint with the changed fields → on success we close the modal and refetch the bank accounts list.
- **Remove:** User clicks Remove → we show a confirmation dialog → on confirm we call the **DELETE** endpoint → on success we close the dialog and refetch the bank accounts list.

Once these two endpoints are available and match the contract above, we will re-enable the Edit and Remove buttons on each bank account card on the Owner Detail page.

---

## Acceptance criteria (frontend view)

- [ ] **PATCH** to update an owner’s bank account by some `ownerId` and `accountId` returns success and a response body that represents the updated bank account in the same shape as a list item from GET bank-accounts.
- [ ] **DELETE** to remove an owner’s bank account by the same identifiers returns success; after that, a subsequent GET bank-accounts for that owner no longer includes that account.
- [ ] Invalid or missing IDs return a clear error (e.g. 400 or 404).
- [ ] Unauthorized or forbidden requests return 401 or 403 so we can show the right message in the UI.
