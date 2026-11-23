# Owner documents – API and frontend

## Current state

### Property owner detail page (frontend)

- **Documents & Verification** section shows:
  - Verification status (verified / pending)
  - List of document types: Identity card, Title deed, Bank statement
  - For each type: checkmark if present, or “Upload” link if missing
- **Upload** links are `href="#"` – there is no document upload flow.
- The UI reads `owner.documents` (array of `{ document_type, ... }`). The agency GET owner response does not currently include documents (see below).

### Backend – what exists

| Layer                     | Owner documents                                                                                            | Notes                                                                                                                                            |
| ------------------------- | ---------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Domain**                | `owner.Domain.Document`                                                                                    | DocumentType (identity_card, passport, title_deed, bank_statement, etc.), Title, FileName, FileURL, FileSize, MimeType, OwnerID, status, expiry. |
| **Repository**            | `CreateDocument`, `UpdateDocument`, `DeleteDocument`, `GetDocuments(ctx, tenantID, ownerID, documentType)` | In `owner_repository.go` / adapter.                                                                                                              |
| **OwnerService**          | `CreateDocument(ctx, document)`, `GetDocuments(ctx, tenantID, ownerID, documentType)`                      | In `owner_service.go`.                                                                                                                           |
| **GetOwnerWithRelations** | Supports `"documents"` in `includeRelations`                                                               | Loads `owner.Documents` when relation is requested.                                                                                              |
| **Agency HTTP routes**    | **None**                                                                                                   | No `GET /api/v1/owners/:id/documents` and no `POST /api/v1/owners/:id/documents` in `owner_routes.go`.                                           |
| **GetOwner handler**      | Uses facade `GetOwner` → `ownerService.GetOwner`                                                           | Does **not** call `GetOwnerWithRelations` with `documents`, so the API never returns documents.                                                  |
| **Portal**                | `GET /api/v1/owners/me/documents`, upload in `OwnerPortalService`                                          | For **legal documents** (LegalDocument type – leases, etc.), not the same as owner.Domain.Document (identity, title deed, bank statement).       |

So: **there is no agency API for owner document list or upload.** The service and repository support it; no HTTP endpoints expose it.

### Comparison with other modules

- **Renters**: `POST /renters/:id/documents` (JSON: `document_type`, `document_url`).
- **Properties**: `POST /properties/:id/documents` (JSON: document_type, title, file_name, file_url, …) and property file handler for multipart upload.
- **Owners (agency)**: No equivalent routes.

---

## What would be needed for a functional flow

### 1. Backend (agency owner routes)

- **GET /api/v1/owners/:id/documents**
  - Handler: resolve tenant/user, call `OwnerService.GetDocuments(ctx, tenantID, ownerID, "")`, return list (with optional `?document_type=identity_card` etc.).
- **POST /api/v1/owners/:id/documents**
  - Option A (like property): JSON body with `document_type`, `title`, `file_name`, `file_url` (and optionally `file_size`, `mime_type`). Client uploads file first (e.g. via existing `/files` or property-style upload), then calls this with the resulting URL.
  - Option B: Multipart handler that uploads the file (reusing files module or property-file style), then builds `owner.Domain.Document` and calls `OwnerService.CreateDocument`.
- **Optional**:
  - Include documents in GET owner when requested, e.g. `GET /api/v1/owners/:id?expand=documents` by having the handler use `GetOwnerWithRelations` with `["documents"]` and mapping documents into the response DTO.

### 2. Frontend

- **ownerApi.ts**: Add `getOwnerDocuments(ownerId)`, `uploadOwnerDocument(ownerId, payload)` (and if using multipart, a method that posts FormData).
- **Owner detail page**:
  - Either fetch documents via `getOwnerDocuments(ownerId)` or ensure GET owner returns documents (e.g. with `expand=documents`).
  - Replace “Upload” placeholders with a real flow: choose file → upload (files API or multipart) → call POST owner document with type + file URL (or send file in one step).
  - After success, refresh documents and update the checklist (identity_card, title_deed, bank_statement).

---

## Summary

- **Is there something functional from the API we can use for owner document upload on the property owner detail page?**  
  **No.** The agency API does not expose owner document list or upload. The domain and service support it; the HTTP layer does not.
- To make the existing “Documents & Verification” section functional, the next step is to add the agency owner document routes above and then wire the frontend to them (and, if needed, to the existing file upload flow).
