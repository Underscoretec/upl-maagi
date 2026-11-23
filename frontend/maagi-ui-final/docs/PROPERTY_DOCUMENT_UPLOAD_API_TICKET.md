## Title

**API request: Property document upload (multipart) when creating/editing a property**

---

## Context (frontend)

On **Create Property** we have a **Documents** step where the user can attach files (e.g. title deed, survey plan). After the property is created we call an endpoint to upload those documents. **Document upload currently does not work** — we send multipart form-data but the API does not accept it (we need an endpoint that accepts file upload for property documents).

---

## Current frontend behaviour

1. User adds documents in the Create Property wizard (Documents step).
2. We submit the property; property is created.
3. We then call **upload property document** for each file: POST with multipart form-data.
4. If that fails we show: "Property created but failed to upload documents. You can upload them later."

---

## What we need from the API

**Request**

- **Method:** `POST`
- **URL:** e.g. `POST /api/v1/properties/{propertyId}/documents` (same base as other property endpoints).
- **Headers:** Same auth as other property endpoints. Body is multipart.
- **Body:** `multipart/form-data` with:
  - **`document`** — the document file (one file per request).
  - **`document_type`** — string (e.g. `title_deed`, `survey_plan`, `other`).
  - **`title`** — optional string.

We send one request per document after creating a property.

**Response we expect**

- **Success (e.g. 200 or 201):** JSON in your usual wrapper; we only need to know the request succeeded.
- **Errors:** Standard status codes (400, 401, 403, 404) so we can show an appropriate message.

---

## Acceptance criteria (frontend view)

- [ ] **POST** to upload a document for a property (multipart form with `document`, `document_type`, optional `title`) returns success when given a valid property ID and file.
- [ ] Invalid or missing property returns a clear error (e.g. 404).
- [ ] Unauthorized or forbidden requests return 401 or 403.
- [ ] When this works, property creation with documents will complete without the "failed to upload documents" fallback for valid uploads.
