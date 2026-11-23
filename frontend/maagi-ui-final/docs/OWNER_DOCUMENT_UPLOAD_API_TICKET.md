## Title

**API request: Owner document upload (for onboarding and verification)**

---

## Context (frontend)

On **Owner Onboarding** we collect required documents (Identity Card/Passport, Title Deed, Bank Statement, etc.). We currently **do not call any upload API** — the code is commented out with a TODO "when endpoint is available". So we need an API contract so we can implement the upload flow and send these files to the backend.

---

## Current frontend behaviour

1. User selects files in the Owner Onboarding flow (Documents step).
2. We create the owner via the existing API.
3. We do **not** upload the document files; the call is commented out. Files are only held in form state.
4. Once an upload endpoint exists, we will call it after owner creation (or in a separate step) and show success/error.

---

## What we need from the API

**Request**

- **Method:** `POST`
- **URL:** e.g. `POST /api/v1/owners/{ownerId}/documents` or similar (same base as other owner endpoints).
- **Headers:** Same auth as other owner endpoints. Body is multipart.
- **Body:** `multipart/form-data` with:
  - **`document`** or **`file`** — the document file (one file per request).
  - **`document_type`** — string matching what we use in onboarding, e.g. `identity_card`, `title_deed`, `bank_statement`, `tax_assessment`, etc.
  - **`title`** — optional string.

We would send one request per document after creating the owner (or when the user adds a document).

**Response we expect**

- **Success (e.g. 200 or 201):** JSON in your usual wrapper; we need to know the request succeeded.
- **Errors:** Standard status codes (400, 401, 403, 404) so we can show an appropriate message.

---

## How we’ll use it on the frontend

- After **Owner Onboarding** submit (or in a dedicated step), we will call this endpoint for each collected document file with the new owner ID and the appropriate `document_type`.
- We will show success or "failed to upload documents" and allow retry or later upload if needed.

---

## Acceptance criteria (frontend view)

- [ ] **POST** to upload a document for an owner (multipart form with file + `document_type`, optional `title`) returns success when given a valid owner ID and file.
- [ ] Invalid or missing owner returns a clear error (e.g. 404).
- [ ] Unauthorized or forbidden requests return 401 or 403.
- [ ] When this is available, we will implement the upload call in Owner Onboarding and remove the TODO.
