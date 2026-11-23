# Backend ticket: Document preview & generate API behaviour

## Title

**Document preview and generate must render from request payload `data` and must not overwrite it**

---

## Description

### 1. Preview endpoint

**Endpoint:** `POST /documents/templates/{templateId}/preview?language={lang}`

**Request body (relevant part):**

- `data` – object that will be passed to the template engine (e.g. Handlebars) as the root context.
- May include e.g. `items` (array of line items), `subtotal_amount`, `total_amount`, `tenant`, `property`, `invoiceNumber`, `invoiceDate`, `dueDate`, `title`, `currency`, and optional `brand`.

**Required behaviour:**

- The backend must render the template using the **request body’s `data`** (and optional `brand`) as the template context.
- The response must return the rendered HTML (e.g. in `data.html_preview` or equivalent).
- The backend must **not** replace or merge the request `data` with other data sources (e.g. lease invoice preview, internal APIs) unless that behaviour is documented and part of the API contract.

**Current problem (if applicable):**  
When the client sends a valid `data` object with non-empty `items`, amounts, and labels, the returned HTML still shows empty labels and/or zero amounts, indicating the request `data` is not being used as the template context (or is being overwritten).

---

### 2. Generate endpoint

**Endpoint:** `POST /documents/generate`

**Request body (relevant part):**

- `document_type`, `language`, `data` (same semantics as above), optional `template_id`, optional `related_entity`, optional `title`, etc.

**Required behaviour:**

- The backend must create the document by rendering the selected (or default) template with the **request body’s `data`** as the template context.
- The generated document content must reflect the provided `data`.
- The backend must **not** overwrite or replace the request `data` with other data sources unless that is documented and part of the API contract.

**Current problem (if applicable):**  
Generated documents show empty or incorrect content even when the request payload contains the correct `data`.

---

### 3. Default template with fields (optional)

**Endpoint:** `GET /documents/templates/default/{documentType}`  
Example: `GET /documents/templates/default/invoice`

**Required behaviour:**

- The response must include a **`fields`** structure that describes the data shape expected by the default template.
- For document types that have a line-items table (e.g. invoice), there must be a field entry for the items array (e.g. `name: "items"`) with **`itemProps`** listing the property names of each item (e.g. `["label", "description", "quantity", "unit_price", "total"]` or `["label", "rent", "charges", "penalties", "total"]`).
- This allows clients to build request payloads that match the template’s expected structure without hardcoding template-specific shapes.

**Current problem (if applicable):**  
Response does not include `fields`, or the `items` entry does not include `itemProps`, so clients cannot generically know which keys to send for line items.

---

## Acceptance criteria

- **Preview:** For any valid request to `POST /documents/templates/{id}/preview` with a non-empty `data` object, the response HTML is the result of rendering the template with that `data` (and optional `brand`) only; no silent overwrite of `data` by the backend.
- **Generate:** For any valid request to `POST /documents/generate` with a non-empty `data` object, the generated document content matches the provided `data`; no silent overwrite of `data` by the backend.
- **Default template (optional):** `GET /documents/templates/default/invoice` (and equivalent for other types) returns a `fields` array that includes an `items`-like entry with `itemProps` describing the template’s line-item keys.

---
