# Backend issues found in end-to-end testing

Tested on 2026-12-26 against `https://dev.api.maagi.utplco.com`, through the v2 web app, with an agency administrator account. Paths are under `/api/v1`.

## Blockers

### 1. File links point to an internal host (`garage:3902`)

Browsers cannot resolve this host, so affected files never load.

| What breaks | What the API returns |
| --- | --- |
| Agency logo | Presigned URL on `http://garage:3902/maagi-documents/...` |
| Property photo thumbnails | URL on `http://garage:3902/maagi-storage/...` |
| Lease contract and receipt download and preview | `GET /files/{id}/download` answers **302** to `garage:3902`. The docs say it streams the file. |

`GET /files/{id}/inline` does return the file.

**Needed:** sign URLs with the public storage address, or stream the bytes from `/download`. Please check staging and production too.

### 2. Thumbnail storage path has no tenant ID

The path is `maagi-storage/tenants//general/2026/12/25/..._thumb_....jpg`: the segment after `tenants/` is empty.

**Why it matters:** storage isolation between agencies is path-based.

## High

### 3. Payment summary fails for a lease that has not started

`GET /leases/{id}/payment-summary` → **500**, details `'from' date must not be after 'to' date`.

**Repro:** open any draft or pending lease with a future start date. The app shows "The billing figures could not be loaded".

**Needed:** 200 with zero figures.

### 4. Which unit is `lease_terms.late_fee_percentage`?

The API docs say percentage of rent (example `5`). The web app sends `200` when no fixed late fee is set (New Lease and prospect offer), then shows it as **"200% late fee"** on the engagement and property pages.

**Please confirm:** is it a percentage, or basis points (200 = 2 %)? Also, are leases saved with `200` being charged correctly? The frontend will be changed to match your answer.

### 5. Property documents refuse images

`POST /properties/{id}/documents` accepts PDF but answers **400** for `.jpg` and `.png`: `file extension .jpg is not allowed for category property_document`.

**Needed:** allow JPG, PNG and WebP, so scanned deeds and permits can be uploaded. The upload dialog already offers them.

### 6. Account statement answers 500 when the renter has no active lease

`GET /renters/{id}/account-statement` → **500**, details `renter ... has no active lease`. It happens for every renter whose lease starts in the future.

**Needed:** 400 (or 200 with an empty statement). The app now handles the current 500 as a stopgap.

## Medium

| # | Endpoint or area | What happens | Needed |
| --- | --- | --- | --- |
| 7 | `POST /owners` | A second owner with the same email is accepted (201). | Refuse with 409, or confirm duplicates are allowed. |
| 8 | Prospect documents | The first payment creates an invoice and a receipt, but `GET /files?entity_type=prospect&...&type=receipts` returns nothing. The receipt is stored on the lease only. | Also link them to the prospect, or confirm the prospect page should read the lease's files. |
| 9 | Prospect vetting | "Standard" vetting starts with no checks configured. | Configure the checks for each vetting level. |
| 10 | `GET /prospects/{id}/transitions` | "Reject" is still offered after the keys are handed over. | Confirm, or remove it. |
| 11 | `GET /renters/{id}/representatives` | 404 (route does not exist). | Add the endpoint; the app shows "not available on this server yet". |
| 12 | `GET /expenses/statistics` | Cannot be filtered by owner, so an owner's Expenses tab shows agency-wide totals. | Accept `bearer_type` and `bearer_id`. |

## Schedules and calendar (reported earlier, not re-tested in this pass)

| # | Request |
| --- | --- |
| 13 | Permission checks on the schedules APIs (today any signed-in staff user can call them). |
| 14 | `q` on `GET /schedules` (name and description; `total` counts the matches). The app already sends it. |
| 15 | `event_type` on `GET /schedules/calendar` (`viewing`, `interview`, `inspection`, `deadline`, `meeting`, `follow_up`, `contract_signing`, `delivery`). The app already sends it. |
| 16 | Status counts in the `GET /schedules` response, to avoid three extra calls. |
| 17 | `has_failures` filter on schedules; `occurrence_type` and `last_error` in responses. |
| 18 | `end_date_from` / `end_date_to` on `GET /leases`; document `expiring_in_days`. |
| 19 | Runs can stay in "Triggered" and never finish. |
| 20 | Some invalid input answers 500 instead of 400. |
| 21 | Recurring events are not expanded on the calendar; a schedule's dates cannot be cleared; the test notification sends nothing. |
| 22 | Please confirm whether `POST /schedules/run-due` runs only the caller's tenant. |
