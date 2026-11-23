## Title

**Expiring leases endpoint must include property and renter preview fields for the lease dashboard**

---

## Description

### 1. Expiring leases endpoint

**Endpoint:** `GET /rental/leases/expiring?days={days}`

This endpoint is used by the **Lease Dashboard** to power:

- The **“Expiring leases”** list (card rows with property + renter, end date, and chip showing Expiring/Expired)
- The **hero “Expiring soon” count** (derived from the number of expiring leases)

On the frontend, we have explicitly removed N+1 calls (no more `GET /renters/{id}` or `GET /properties/{id}` inside the dashboard) and rely entirely on the data returned by this endpoint.

**Current behaviour (problem):**

- `/rental/leases/expiring` returns leases, but for many records:
  - `tenant` is missing or only partially populated
  - `renter_name` / `renter_email` may be absent
  - `property` / `property_name` / `property_code` may be absent
- As a result, the UI falls back to generic labels like “Property” or “Unknown”, or has to make additional API calls (which we are trying to avoid).

**Required behaviour:**

For each lease returned by `GET /rental/leases/expiring`, the backend should return the **same enriched projection** that is used for `GET /rental/leases` (the paginated list endpoint used by `listLeases` in the frontend), including:

- **Property preview fields**
  - `property_name` – human-readable property name (string)
  - `property_code` – property code/reference (string, optional)
  - `unit_number` – unit reference where applicable (string, optional)
  - `property` – nested object with at least:
    - `title` (used as primary display name when present)
- **Renter / tenant preview fields**
  - `tenant` – nested object with:
    - `first_name`
    - `last_name`
    - `email`
  - `renter_name` – fallback display name for the renter (string)
  - `renter_email` – fallback email for the renter (string)
- **Core lease fields (already present but listed for clarity)**
  - `id`
  - `lease_number`
  - `status`
  - `start_date`
  - `end_date`

In other words, the leases returned by `/rental/leases/expiring` should be shaped equivalently to the leases returned by `/rental/leases` (the list endpoint), not a “slim” version.

This allows the frontend to:

- Compute the property line using only lease data:
  - `lease.property.title` → `lease.property_name` → `lease.lease_number` → fallback label
- Compute the renter line using only lease data:
  - `tenant.first_name/last_name` → `tenant.email` → `renter_name` → `renter_email` → fallback label
- Avoid any additional per-lease calls to the **renter** or **property** APIs from the dashboard.

### 2. Days parameter

**Parameter:** `days` (query, integer, default 30)

Current frontend behaviour:

- The dashboard calls `GET /rental/leases/expiring?days={daysAhead}` (default 30) and:
  - Uses `data.leases.length` as `expiringSoonCount`
  - Uses the first N (e.g. 8) leases for the “Expiring leases” list

**Required behaviour:**

- The `days` parameter must be respected consistently:
  - Only leases with `end_date` within the next `{days}` days (or already expired within that window, depending on backend rules) should be included.
- The response should continue to return an array of enriched `leases` as described above.

---

## Acceptance criteria

- **Shape parity with list endpoint:**
  - For any successful call to `GET /rental/leases/expiring?days=30`, each entry in `data.leases` contains:
    - `property_name` (or `property.title`) for property display
    - `unit_number` when applicable
    - `tenant` with `first_name`, `last_name`, `email`
    - `renter_name` and/or `renter_email` when available
    - Core lease fields: `id`, `lease_number`, `status`, `start_date`, `end_date`
- **No N+1 required for dashboard:**
  - The Lease Dashboard can render the **“Expiring leases”** list (property line + renter line + end date + status chip) using **only** the response from `GET /rental/leases/expiring`, with **no** additional `GET /renters/{id}` or `GET /properties/{id}` calls.
- **Consistent days filter:**
  - Changing the `days` parameter (e.g. 7, 30, 60) correctly adjusts which leases appear in `data.leases`.
- **Backwards compatibility:**
  - Existing clients that only depend on `id`, `status`, `start_date`, and `end_date` continue to work; they simply gain additional fields (`property_*`, `tenant`, `renter_*`) in the same payload.

