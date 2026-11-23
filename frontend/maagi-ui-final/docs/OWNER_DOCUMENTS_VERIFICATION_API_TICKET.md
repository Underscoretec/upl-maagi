## Title

**API request: Owner detail should return documents and verification status (for Documents & Verification on Owner Detail)**

---

## Context (frontend)

On the **Owner Detail** page we have a **Documents & Verification** section (Verification Status + list of uploaded documents: Identity Card, Title Deed, Bank Statement, with Upload for missing ones). It is **currently hidden** because the owner detail response does not appear to return the data we need to drive it.

We only need a clear API contract so we can re-enable the section when the data is available.

---

## What we need from the owner detail response

When we call **GET owner by id** (the same endpoint used to load the Owner Detail page), we need the response to include:

1. **Verification status**  
   A field we can use to show “Verified”, “Pending”, etc. (e.g. `verification_status` with values like `"verified"`, `"pending"`, `"rejected"`, `"expired"`).  
   If this already exists on the owner payload and is populated, we can use it as-is.

2. **Documents list**  
   An array of document records for this owner. For each item we need at least:
   - A way to know the **type** of document (e.g. `document_type` or `type`) with values we can match to:
     - Identity Card / Passport  
     - Title Deed / Proof of Ownership  
     - Bank Statement (RIB)  
   So we can show a checkmark for “uploaded” or an “Upload” link for “not uploaded”.

We don’t need to know backend implementation details; we only need the owner-by-id response to expose something like:

- `verification_status`: string
- `documents`: array of objects with at least a type field (e.g. `document_type`) that we can map to the three document types above.

(Exact field names can follow your existing conventions; we can align the frontend to the names you choose.)

---

## How we’ll use it on the frontend

- We will **re-enable** the Documents & Verification block on Owner Detail.
- We will show **Verification Status** from the owner’s verification field.
- We will show the three document rows (Identity Card, Title Deed, Bank Statement) and, for each, show “uploaded” (e.g. checkmark) or “Upload” depending on whether a document of that type exists in the `documents` array.

Upload actions (where the user actually uploads a file) can be a separate follow-up; this ticket is only about **getting the data to show status and which documents are present**.

---

## Acceptance criteria (frontend view)

- [ ] GET owner by id returns a **verification status** field we can use for the Verification Status line.
- [ ] GET owner by id returns a **documents** (or equivalent) array where each item has a **type** we can map to: identity card, title deed, bank statement.
- [ ] When that’s in place, we will set `showDocumentsVerification = true` (or equivalent) and the section will be visible and correct.
