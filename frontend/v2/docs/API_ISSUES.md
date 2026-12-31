# MAAGI API issues: current state on 2026-12-31

APIs that do not work as they should, by area, with the reason for each. Checked on `https://dev.api.maagi.utplco.com` through the v2 web app, as an agency administrator (tenant KCRA Homes). Paths are under `/api/v1`.

Item numbers are those of [BACKEND_ISSUES.md](BACKEND_ISSUES.md), which holds the full details, record ids and history. **When an item changes, update both files.**

## How to read this

- **Broken today:** reproduced on 2026-12-31.
- **Open, not re-tested:** reported earlier and not re-checked today, mostly because it needs a new record or test data that no longer exists. The date is when it was last seen.
- **Basis:** `API` = seen in the server's answers. `Code` = the cause was read in the backend code on the date of the original report.
- The list covers what the v2 app has used and tested. It is not an audit of every API.

## Summary

| Area                          | Broken today | Open, not re-tested | Blockers among them |
| ----------------------------- | ------------ | ------------------- | ------------------- |
| Owners and owner groups       | 0            | 6                   | 0                   |
| Owner statements and advances | 0            | 5                   | 2 (items 1, 2)      |
| Leases, prospects and sales   | 1            | 5                   | 1 (item 4)          |
| Renters                       | 1            | 2                   | 0                   |
| Invoices, ledger and expenses | 1            | 6                   | 0                   |
| Files, storage and properties | 1            | 2                   | 2 (items 6, 32)     |
| Schedules and calendar        | 1            | 8                   | 0                   |

## Broken today

| #   | Severity | Area      | API                                   | What happens                                                                                              | Reason                                                                                                                       | Needed                                                             |
| --- | -------- | --------- | ------------------------------------- | --------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| 6   | Blocker  | Files     | `GET /files`, `GET /settings/brand`   | File links point to `http://garage:3902/…`. A browser cannot open that host, so logos and documents fail. | Links are signed with the internal storage address (`S3_ENDPOINT`). Basis: Code and API.                                     | Sign with the public address, or stream the file from `/download`. |
| 31  | Question | Leases    | `POST /leases` without `lease_terms`  | The lease is saved with `payment_frequency: ""`, `late_fee_percentage: 5`, `renewable: false`.            | No defaults are applied to these fields. The unit of `late_fee_percentage` (percent or basis points) is unclear. Basis: API. | Say which defaults and which unit are meant.                       |
| 13  | Minor    | Renters   | `GET /renters/{id}/account-statement` | An unknown renter id answers **500** "Failed to compute account statement".                               | "Renter not found" is returned as a server error. Basis: API.                                                                | Answer 404.                                                        |
| 26  | Minor    | Ledger    | `GET /accounts/renters/{id}/ledger`   | A payment comes as a positive amount, the same sign as a charge. Agency entries are signed.               | Sign convention differs between account types. Basis: API.                                                                   | Confirm it is intended and document it.                            |
| 42  | Medium   | Schedules | `GET /schedules?q=…`                  | `q=zzzz-nothing` still returns schedules.                                                                 | The `q` parameter is ignored. Basis: API.                                                                                    | Filter on name and description.                                    |

## Open, not re-tested

### Owners and owner groups

| #   | Severity | API                                 | Problem and reason                                                                     | Basis, last seen |
| --- | -------- | ----------------------------------- | -------------------------------------------------------------------------------------- | ---------------- |
| 51  | High     | `GET /owners/{id}`                  | Sends passport, national ID and tax numbers in full: the masked fields are never sent. | Code, 12-30      |
| 52  | Medium   | `/owners/groups…`                   | No permission check: any signed-in staff user can create, change or archive groups.    | Code, 12-30      |
| 53  | Medium   | `GET /owners?format=csv`            | The export ignores the newer list filters and owner types.                             | Code, 12-30      |
| 35  | Medium   | `POST /owners`                      | A second owner with the same email is accepted.                                        | API, 12-26       |
| 11  | Medium   | `POST /owners/{id}/send-invitation` | 500 "pending invitation already exists" instead of 409.                                | API              |
| 40  | Medium   | `GET /expenses/statistics`          | Cannot be filtered by owner, so an owner's Expenses tab shows agency totals.           | API, 12-26       |

### Owner statements and advances

| #   | Severity | API                          | Problem and reason                                                                                         | Basis, last seen |
| --- | -------- | ---------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------- |
| 1   | Blocker  | Owner statement generation   | Statements are saved with 0 while the preview shows the rent. A fix was merged but did not work on hosted. | Code, 12-28      |
| 2   | Blocker  | Owner statement figures      | Deposits and fees are counted as rent; commission comes out as 0.                                          | API              |
| 8   | High     | Owner statements and payouts | A company owner's name is blank: the name is built from first and last name only.                          | Code, 12-28      |
| 12  | High     | Statement review actions     | The change is saved before the owner is checked, so a wrong owner id gets 403 after the save.              | Code, 12-28      |
| 5   | High     | Owner advance reject         | A rejected advance stays "still to recover": reject changes only the status.                               | Code, 12-28      |

### Leases, prospects and sales

| #   | Severity | API                               | Problem and reason                                                                             | Basis, last seen |
| --- | -------- | --------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------- |
| 4   | Blocker  | `POST /leases`                    | Refused when the property also has a closed engagement; the wrong engagement seems to be read. | API              |
| 36  | Medium   | Prospect first payment            | The receipt is not linked to the prospect.                                                     | API, 12-26       |
| 37  | Medium   | Prospect vetting                  | The "Standard" level has no checks configured.                                                 | API, 12-26       |
| 38  | Medium   | `GET /prospects/{id}/transitions` | "Reject" is still offered after the keys are handed over.                                      | API, 12-26       |
| 28  | Medium   | Sales engagement activation       | No draft sale listing is created. Reported fixed; sales is outside today's rental test.        | API, 12-28       |

Request 49: `end_date_from` / `end_date_to` filters on `GET /leases`.

### Renters

| #   | Severity | API                            | Problem and reason                                                                                                             | Basis, last seen    |
| --- | -------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ------------------- |
| 29  | High     | `POST /renters`                | Partly fixed: the category list is now served and `company` works. Unknown values and the other categories were not re-tested. | Code and API, 12-28 |
| 14  | Minor    | Renter created from a prospect | Gets no R- code.                                                                                                               | API                 |

### Invoices, ledger and expenses

| #   | Severity | API                                            | Problem and reason                                                                                                       | Basis, last seen |
| --- | -------- | ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ---------------- |
| 21  | High     | `PATCH /invoices/{id}` `mark-paid`             | The payment does not reach the renter's account. Reported fixed. (Payment through invoice settlement does work.)         | API              |
| 25  | High     | `GET /accounts/agency/stats`, `period-summary` | Trust cash does not add up. Cause not checked; may follow from items 2 and 21.                                           | API              |
| 18  | Medium   | Invoice preview                                | Some lease invoices show `<nil>` and 0.00. Cause not checked.                                                            | API              |
| 19  | Medium   | `GET /invoices`                                | Only one filter applies at a time; the date filter uses the creation date and misses the last day.                       | Code             |
| 20  | Medium   | `PATCH /invoices/{id}` `cancel`                | A cancelled invoice keeps its outstanding amount.                                                                        | API              |
| 9   | Medium   | `GET /expenses`                                | `page_size` was ignored (the handler read `limit`). The answer now echoes `page_size`, but there are no rows to confirm. | Code, 12-28      |

### Files, storage and properties

| #   | Severity | API                               | Problem and reason                                                               | Basis, last seen |
| --- | -------- | --------------------------------- | -------------------------------------------------------------------------------- | ---------------- |
| 32  | Blocker  | Thumbnail storage                 | The path has no tenant ID, and storage isolation between agencies is path-based. | API, 12-30       |
| 33  | High     | `POST /properties/{id}/documents` | JPG and PNG are refused with 400; only PDF is accepted.                          | API, 12-26       |

### Schedules and calendar

All last seen on 12-26 unless noted.

| #   | Severity | Problem                                                                                          |
| --- | -------- | ------------------------------------------------------------------------------------------------ |
| 41  | Medium   | No permission checks on the schedules APIs.                                                      |
| 43  | Medium   | `event_type` is ignored on `GET /schedules/calendar` (the calendar is empty, so not re-tested).  |
| 44  | Medium   | Runs can stay in "Triggered" forever.                                                            |
| 45  | Medium   | Some invalid input answers 500 instead of 400.                                                   |
| 46  | Medium   | Recurring events are not expanded; dates cannot be cleared; the test notification sends nothing. |
| 10  | Medium   | A deleted schedule still opens as Active (12-28).                                                |
| 47  | Request  | Status counts in the `GET /schedules` response.                                                  |
| 48  | Request  | `has_failures` filter; `occurrence_type` and `last_error` in responses.                          |

## Questions for the backend

| #   | Question                                                                                                                       |
| --- | ------------------------------------------------------------------------------------------------------------------------------ |
| 22  | Should issued invoices be sendable again?                                                                                      |
| 27  | The Ledger menu uses `financial_control:view`, but the `/accounts` routes require `financial:read`. Which should the page use? |
| 50  | Does `POST /schedules/run-due` run only the caller's tenant? Reported answered, but the answer is not in the API docs.         |

## API documentation

- The create-renter request in `docs/api/components/schemas/rental.yaml` does not list `legal_form` or `postal_address`, although `POST /renters` accepts and saves both.

## Fixed (confirmed on 2026-12-31)

| #   | What now works                                                              |
| --- | --------------------------------------------------------------------------- |
| 3   | New owners get an owner account.                                            |
| 7   | Payee names are filled in.                                                  |
| 15  | The first-payment invoice is titled "Première facture" and lists each line. |
| 16  | Rent-notice PDFs are generated.                                             |
| 17  | `can_send` is true for a renter with an email.                              |
| 23  | The documented path for the document culture is now the right one.          |
| 24  | Renter ledger entries carry a running balance.                              |
| 30  | The payment summary works for a lease that has not started.                 |
| 34  | An account statement with no active lease answers 400 with a code.          |
| 39  | The renter representatives address exists.                                  |
