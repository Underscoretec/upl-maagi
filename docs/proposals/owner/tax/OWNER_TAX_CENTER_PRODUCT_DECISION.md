# Owner Tax Center – Product & Business Decision

> **Superseded (2026-12-13)** by `docs/proposals/owner/tax/property-tax-management-redesign.md`. Kept as history.

**Audience:** Owner portal (Property Owner role)  
**Status:** Proposal for product decision  
**Date:** 2025-01-31

---

## 1. Goal

Add a **Tax Center** in the owner portal so property owners can see their property tax registrations (NCC/tax accounts) and assessments (amounts, due dates, payment status) in one place. This is **read-only** for owners; the agency manages registration and payments.

---

## 2. Agency UI for creating tax data (so owners can see it)

| Data | Agency UI today? | Where | Gap? |
|------|------------------|--------|------|
| **Tax accounts** (NCC / jurisdiction) | **Yes** | **Owner Detail** page: Property Owners → select an owner → scroll to **Property tax** section → **Add tax account** / **Edit tax account** (modal: jurisdiction, account number, management type, registration date). Uses `taxApi.createAccount`, `taxApi.updateAccount`, `taxApi.setAccountNumber`. | None. |
| **Tax assessments** (amounts, due dates, payment status) | **No** | Owner Detail page only **lists** assessments for that owner; there is no “Create assessment” button or form. Backend has `POST /api/v1/tax/assessments` (CreatePropertyTaxAssessment). | **Gap:** No frontend UI for agency to create or edit assessments. Owners will see assessments in Tax Center only if data exists (e.g. from import, backend admin, or a future agency UI). |

**Recommendation:** Add an agency flow to create (and optionally edit) property tax assessments, e.g.:
- From **Owner Detail** → Property tax section: “Add assessment” button + modal/form (property, tax account, tax year, assessed value, tax amount, due date, etc.), calling `POST /api/v1/tax/assessments`, **or**
- A dedicated **Tax Management** page (e.g. under Agency) to manage declarations/assessments/payments, with owner and property filters.

Until then, owners may see tax accounts (if the agency added them from Owner Detail) but assessments may be empty unless created via API or another tool.

---

## 3. What the Backend Already Supports

Property owners have access to `/api/v1/tax` (allowed in `data_access.go`). The following endpoints are **owner-scoped** when the path `owner_id` is the current user’s owner (backend must enforce: property owner can only call these with their own `owner_id`).

| What | API | Purpose |
|------|-----|---------|
| **Tax accounts** (NCC / tax ID per jurisdiction) | `GET /api/v1/tax/accounts/owner/{owner_id}` | List owner’s property tax accounts (jurisdiction, status, management type, masked account number). |
| **Property tax assessments** | `GET /api/v1/tax/assessments/owner/{owner_id}` | List assessments (property, tax year, assessed value, tax amount, due date, payment status, balance due). |

**Backend note:** There is no dedicated “owner tax summary” endpoint. The agency has `GET /api/v1/tax/property-manager/{id}/owner/{owner_id}/summary` (for property managers). For the owner portal we can either:
- **Option A:** Compute summary on the frontend from `listAccountsByOwner` + `listAssessmentsByOwner` (totals, overdue count, etc.), or  
- **Option B:** Add a simple `GET /api/v1/tax/owner/{owner_id}/summary` (or re-use existing logic with a direct owner path) so the owner gets one summary payload.

---

## 4. What to Display in the Owner Tax Center (Recommendation)

### 3.1 Summary cards (top of page)

Derived from assessments for the current year (or from a future summary API). **Read-only.**

| Metric | Source | Note |
|--------|--------|------|
| **Total assessed (current year)** | Sum of `final_tax_amount` for current year | What they owe in total for the year. |
| **Total paid (current year)** | Sum of `total_paid` for current year | What’s already paid. |
| **Balance due** | Sum of `balance_due` for current year | Outstanding amount. |
| **Overdue count** | Count of assessments with `payment_status` in `overdue` / `delinquent` | Number of late items. |

Optional: **Upcoming due** (e.g. next 30 days) from assessments with `due_date` in range and status `pending` / `partial`.

### 3.2 Tax accounts (registrations)

- **Source:** `GET /api/v1/tax/accounts/owner/{owner_id}` (already in `taxApi.listAccountsByOwner(ownerId)`).
- **Display:** List of tax accounts (e.g. one per jurisdiction):
  - Jurisdiction name / code  
  - Status (active / suspended / closed)  
  - Management type (agency / self / other)  
  - Masked account number (e.g. last 4 digits) if available  
  - Registration date  
- **Interaction:** Read-only; no create/update/delete from owner portal.

### 3.3 Property tax assessments

- **Source:** `GET /api/v1/tax/assessments/owner/{owner_id}` (already in `taxApi.listAssessmentsByOwner(ownerId)`).
- **Display:** Table or list of assessments with:
  - Property (e.g. address or property ID)  
  - Tax year  
  - Assessment number  
  - Assessed value  
  - Tax amount  
  - Due date  
  - Payment status (pending / partial / paid / overdue)  
  - Balance due  
- **Interaction:** Read-only; no payment or declaration submission from owner portal (handled by agency).

### 3.4 Optional sections (later)

- **Due soon:** Assessments with due date in the next 30 days.  
- **Documents:** Links to tax statements/notices if the backend exposes owner-scoped tax documents (e.g. from `/api/v1/tax/statements` or similar).  
- **Year filter:** Switch summary and list between current year and previous years.

---

## 5. Business Rules (Product Decision)

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **Owner can change tax data** | No | Tax registration and payments stay with the agency; owner sees status only. |
| **Owner can pay tax from portal** | No (for v1) | Keeps compliance and payment flows with the agency; can be revisited later (e.g. “pay” button that hands off to agency). |
| **What owner sees** | Only their own accounts and assessments | Enforced by using their `owner_id` and backend ensuring property owner can only request own ID. |
| **Default year** | Current year | Summary and list default to current year; optional year selector later. |
| **Empty state** | “No tax accounts” / “No assessments” + short explanation | E.g. “Your agency will register property tax accounts when needed.” |

---

## 6. Implementation Outline (Frontend)

1. **Route:** Add an owner-portal route, e.g. `/owner-tax` or `/owner-tax-center`, and a nav entry “Tax” or “Tax Center” in the owner section (alongside Dashboard, Financial).
2. **Resolve owner:** Reuse the same owner resolution as Owner Dashboard / Financial (e.g. `/owners/me`, or resolved `owner_id` from metadata / getOwners / properties).
3. **Page structure:**
   - Summary cards (totals and overdue count; from assessments or future summary API).
   - Section “Tax accounts” using `taxApi.listAccountsByOwner(ownerId)`.
   - Section “Assessments” using `taxApi.listAssessmentsByOwner(ownerId)` with current-year filter by default.
4. **APIs:** Only `GET /api/v1/tax/accounts/owner/{owner_id}` and `GET /api/v1/tax/assessments/owner/{owner_id}` are required; frontend can derive summary from assessments. If backend adds `GET /api/v1/tax/owner/{owner_id}/summary`, the page can switch to that for the summary block.

---

## 7. Backend Checklist (for backend team)

- [ ] Confirm property owner is only allowed to call `/api/v1/tax/accounts/owner/{owner_id}` and `/api/v1/tax/assessments/owner/{owner_id}` when `owner_id` equals the authenticated owner (e.g. same rule as `/owners/:id` for property owner).
- [ ] Optional: Add `GET /api/v1/tax/owner/{owner_id}/summary?year=YYYY` returning `total_assessed`, `total_paid`, `total_owed`, `overdue_count` (and optionally `upcoming_due`) for that owner and year.

---

## 8. Summary

| Item | Decision |
|------|----------|
| **What** | Owner Tax Center: read-only view of tax accounts + assessments. |
| **Where** | Owner portal; new route e.g. `/owner-tax` and nav item “Tax” / “Tax Center”. |
| **Data** | Tax accounts (list by owner), Property tax assessments (list by owner); summary computed from assessments or from a future summary API. |
| **Actions** | None for v1 (no create/update/pay from owner). |
| **APIs** | Existing: `GET /tax/accounts/owner/{owner_id}`, `GET /tax/assessments/owner/{owner_id}`. Optional: owner summary endpoint. |
