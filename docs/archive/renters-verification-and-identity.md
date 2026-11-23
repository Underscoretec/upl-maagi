# Renter verification column and identity API

## Which verification status is shown on the table

The **Renter Management** table shows a **Verification** column. The value comes from:

1. **`id_verification_status`** (identity document verification), when present  
2. **`verification_status`** (profile-level verification), as fallback  

So the table displays: **`renter.id_verification_status ?? renter.verification_status`**.

- **List API** (`GET /api/v1/rental/renters`) returns both `id_verification_status` and `verification_status` on each renter.
- **Masked identity API** (`GET /api/v1/rental/renters/:id/identity`) returns `id_verification_status` in the masked payload; that value is stored on the renter profile and included in list/detail responses.

Allowed statuses (and their display): **pending**, **verified**, **rejected**, **expired**.

---

## How to update a renter identity

### API

**Endpoint:** `PUT /api/v1/rental/renters/:id/identity`

**Auth:** Required; user must have full renter access (e.g. `RENTERS:FULL` or equivalent) so the backend can apply identity updates.

**Request body (all fields optional):**

```json
{
  "id_type": "passport",
  "passport_number": "AB1234567",
  "national_id": "",
  "id_expiry_date": "2030-12-31",
  "id_issue_date": "2020-01-15",
  "id_issuing_country": "USA"
}
```

- **Sensitive fields** (`passport_number`, `national_id`) are encrypted at rest by the backend.
- **Dates** are date-only strings (e.g. `YYYY-MM-DD`).

**Response (200):** Masked identity payload (same shape as `GET .../identity`), e.g. `id_verification_status`, `id_type`, `id_expiry_date`, `id_issuing_country`, masked ID number.

**Backend:** Handler `RenterIdentityHandler.UpdateRenterIdentity`; service `RenterSensitiveDataService.UpdateRenterIdentity`. Identity routes are registered only when the identity handler (encryption) is available.

### Frontend flow

1. **Renter detail** → **Identity** section.
2. **Edit identity** (visible when user has full renter access).
3. Modal with: ID type, passport number, national ID, expiry date, issue date, issuing country.
4. **Save** → `PUT /api/v1/rental/renters/:id/identity` with the form payload; on success the masked identity and renter are refreshed.

**Other identity endpoints:**

- `GET /api/v1/rental/renters/:id/identity` – masked identity (incl. `id_verification_status`).
- `GET /api/v1/rental/renters/:id/identity/full` – full identity (elevated permission).
- `POST /api/v1/rental/renters/:id/identity/verify` – set identity as verified.
- `POST /api/v1/rental/renters/:id/identity/reject` – reject identity (body: `{ "reason": "..." }`).
