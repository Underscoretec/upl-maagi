## Title

**API request: Allow removing a property from its owner (unassign) via transfer endpoint**

---

## Context (frontend)

On the **Owner Detail** page we have a "Remove from owner" action for each property listed under that owner. It opens a confirmation dialog; on confirm we call the same endpoint we use for **transfer ownership**, but with **no new owner** (unassign). Today that call fails because the API requires a new owner ID.

---

## Current frontend behaviour

- We call **PATCH** `/properties/{propertyId}/transfer` with body: `{ new_owner_id: null, reason: "Removed from owner" }`.
- We expect the property to be updated so it no longer has an owner (owner_id cleared or equivalent).
- Currently the API appears to require `new_owner_id` and does not accept `null`, so the request fails and "Remove from owner" does not work.

---

## What we need from the API

**Request (unchanged)**

- **Method:** `PATCH`
- **URL:** e.g. `PATCH /api/v1/properties/{propertyId}/transfer`
- **Body (JSON):** 
  - **`new_owner_id`** — **optional** (or explicitly allow `null`). When present and non-null: transfer the property to that owner. When **null** or **omitted**: remove the current owner (unassign).
  - **`reason`** — optional string (e.g. "Removed from owner" or "Transfer to new owner").

**Response we expect**

- **Success (e.g. 200):** Same as today (e.g. updated property or success message). After success we refetch the owner's properties list so the removed property disappears from the list.
- **Errors:** Same as today (400, 401, 403, 404).

---

## How we’ll use it on the frontend

- **Remove from owner:** We will keep calling PATCH transfer with `new_owner_id: null` (and optional `reason`). When the API accepts this, the property will be unassigned and we will refresh the list.
- **Transfer to another owner:** We will keep sending `new_owner_id: "<uuid>"` as we do today.

---

## Acceptance criteria (frontend view)

- [ ] **PATCH** transfer with `new_owner_id: null` (or omitted) returns success and the property no longer has an owner (or is unlinked from the previous owner).
- [ ] **PATCH** transfer with `new_owner_id: "<valid-uuid>"` continues to work as today (transfer to that owner).
- [ ] Invalid property ID or auth errors still return appropriate status codes.
- [ ] When this works, the "Remove from owner" flow on Owner Detail will succeed and the list will update.
