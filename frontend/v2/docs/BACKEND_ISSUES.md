# Backend issues found by the v2 frontend

The one list of backend problems found while building and testing v2, kept up to date. **Last updated 2026-12-31.**

Tested against `https://dev.api.maagi.utplco.com` through the v2 web app, with an agency administrator account. Tenant: KCRA Homes, `b7fdd273-d3d8-4047-a06f-f8d90b3a8832` since 2026-12-31; the record ids in older items are from the earlier test data (`693c6b64-6588-44c6-a42e-db0e676b43c6`). Paths are under `/api/v1`.

Every item comes from a feature that v2 has and the old app has too; nothing here asks for a new feature. In every case the frontend shows what the API returns. Each item says whether it was **checked in the code** or seen **from the API** only. Item numbers never change: a fixed item keeps its number and is marked Fixed.

## Changes

| Date       | Change                                                                                                                                                                                                                                                                       |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-31 | Re-check on hosted after the maagi-ui sync, with new test data. **Fixed: 3, 15, 16, 17, 23, 24, 30, 34, 39. Partly fixed: 29.** 21 and 28 are reported fixed but were not re-tested (both need new records); 50 is reported answered, but the answer is not in the API docs. |
| 2026-12-30 | Items 52 and 53 added from the owner groups and owner list work: group routes have no permission checks; the owners CSV export ignores the newer filters.                                                                                                                    |
| 2026-12-30 | Item 51 added: the owner response sends identity and tax numbers in full.                                                                                                                                                                                                    |
| 2026-12-28 | Items 28–31 added from the end-to-end test (sales listings, renter categories, payment summary, lease terms). The separate 2026-12-26 list is merged in and removed: its open items are 32–50; its items 1, 3 and 4 were already here as 6, 30 and 31.                       |
| 2026-12-28 | Re-check after syncing with main. **Item 7 fixed** (PR #17 `8f331fa`). Item 1: fix merged (PR #18 `3e0faf5`) but not working on hosted. Every other item still open. No other backend code changed since 2026-12-24.                                                         |
| 2026-12-24 | Items 1–27 sent to the backend developer.                                                                                                                                                                                                                                    |

## Status

**Open** = seen again on the date given. **Not re-tested** = no backend change, and re-testing needs new data.

| #   | Area           | Problem                                                                                 | Severity | Status                                          |
| --- | -------------- | --------------------------------------------------------------------------------------- | -------- | ----------------------------------------------- |
| 1   | Statements     | Owner statements saved with 0                                                           | Blocker  | **Fix merged, not working on hosted** (12-28)   |
| 2   | Statements     | Deposits and fees counted as rent; commission 0                                         | Blocker  | Open, not re-tested                             |
| 3   | Owner accounts | New owners get no owner account                                                         | Blocker  | **Fixed** (12-31)                               |
| 4   | Leases         | Lease refused when the property also has a closed engagement                            | Blocker  | Open, not re-tested                             |
| 16  | Rent notices   | No rent-notice PDF can be made                                                          | Blocker  | **Fixed** (12-31)                               |
| 32  | Storage        | Thumbnail storage path has no tenant ID                                                 | Blocker  | Open, not re-tested since 12-26                 |
| 51  | Owners         | Owner response sends passport, national ID and tax numbers in full                      | High     | Open (12-30, in the code)                       |
| 5   | Advances       | Rejected advance still outstanding                                                      | High     | Open (12-28)                                    |
| 6   | Storage        | Links on the internal `garage` host                                                     | High     | Open (12-30)                                    |
| 7   | Payments       | Owner and payee names empty                                                             | High     | **Fixed** (PR #17), see item 3 for what remains |
| 8   | Statements     | Company owner name blank                                                                | High     | Open (12-28, in the code)                       |
| 12  | Statements     | Review actions save before the owner check                                              | High     | Open (12-28, in the code)                       |
| 21  | Invoices       | Mark paid does not reach the renter's account                                           | High     | Reported fixed, not re-tested (12-31)           |
| 24  | Ledger         | Renter entries have a running balance of 0                                              | High     | **Fixed** (12-31)                               |
| 25  | Ledger         | Trust cash does not add up                                                              | High     | Open                                            |
| 29  | Renters        | Renter categories: unknown values refused or downgraded                                 | High     | **Partly fixed** (12-31)                        |
| 30  | Leases         | Payment summary answers 500 for a lease not started yet                                 | High     | **Fixed** (12-31)                               |
| 33  | Properties     | Property documents refuse images                                                        | High     | Open, not re-tested since 12-26                 |
| 34  | Renters        | Account statement answers 500 when the renter has no active lease                       | High     | **Fixed** (12-31)                               |
| 9   | Expenses       | `page_size` ignored                                                                     | Medium   | Open (12-28)                                    |
| 10  | Schedules      | Deleted schedule still active                                                           | Medium   | Open (12-28)                                    |
| 11  | Owners         | Resend invitation answers 500                                                           | Medium   | Open, not re-tested                             |
| 17  | Rent notices   | `can_send` false although the renter has an email                                       | Medium   | **Fixed** (12-31)                               |
| 18  | Invoices       | Preview shows `<nil>` and 0.00                                                          | Medium   | Open                                            |
| 19  | Invoices       | List filters apply one at a time                                                        | Medium   | Open                                            |
| 20  | Invoices       | Cancel keeps the outstanding amount                                                     | Medium   | Open                                            |
| 28  | Sales          | Activated sales engagement gets no draft listing                                        | Medium   | Reported fixed, not re-tested (12-31)           |
| 35  | Owners         | A second owner with the same email is accepted                                          | Medium   | Open, not re-tested since 12-26                 |
| 36  | Prospects      | First-payment receipt not linked to the prospect                                        | Medium   | Open, not re-tested since 12-26                 |
| 37  | Prospects      | "Standard" vetting has no checks configured                                             | Medium   | Open, not re-tested since 12-26                 |
| 38  | Prospects      | "Reject" offered after the keys are handed over                                         | Medium   | Open, not re-tested since 12-26                 |
| 39  | Renters        | `GET /renters/{id}/representatives` does not exist                                      | Medium   | **Fixed** (12-31)                               |
| 40  | Expenses       | Statistics cannot be filtered by owner                                                  | Medium   | Open, not re-tested since 12-26                 |
| 53  | Owners         | Owners CSV export ignores the newer list filters and owner types                        | Medium   | Open (12-30, in the code)                       |
| 52  | Owner groups   | No permission checks on the owner group routes                                          | Medium   | Open (12-30, in the code)                       |
| 41  | Schedules      | No permission checks on the schedules APIs                                              | Medium   | Open, not re-tested since 12-26                 |
| 42  | Schedules      | `q` ignored on `GET /schedules`                                                         | Medium   | Open (12-28)                                    |
| 43  | Schedules      | `event_type` ignored on `GET /schedules/calendar`                                       | Medium   | Open, not re-tested since 12-26                 |
| 44  | Schedules      | Runs can stay in "Triggered" forever                                                    | Medium   | Open, not re-tested since 12-26                 |
| 45  | Schedules      | Some invalid input answers 500 instead of 400                                           | Medium   | Open, not re-tested since 12-26                 |
| 46  | Schedules      | Recurring events not expanded; dates cannot be cleared; test notification sends nothing | Medium   | Open, not re-tested since 12-26                 |
| 13  | Renters        | Unknown renter statement answers 500                                                    | Minor    | Open (12-28)                                    |
| 14  | Renters        | Renter from a prospect has no R- code                                                   | Minor    | Open, not re-tested                             |
| 15  | Invoices       | First-payment invoice labelled as rent only                                             | Minor    | **Fixed** (12-31)                               |
| 26  | Ledger         | Renter and owner amounts unsigned                                                       | Minor    | Open                                            |
| 47  | Schedules      | Request: status counts in the `GET /schedules` response                                 | Request  | Open, not re-tested since 12-26                 |
| 48  | Schedules      | Request: `has_failures` filter; `occurrence_type` and `last_error`                      | Request  | Open, not re-tested since 12-26                 |
| 49  | Leases         | Request: `end_date_from` / `end_date_to` on `GET /leases`                               | Request  | Open, not re-tested since 12-26                 |
| 22  | Invoices       | Question: resend issued invoices?                                                       | Question | Open                                            |
| 27  | Ledger         | Question: page vs API permission                                                        | Question | Open                                            |
| 31  | Leases         | Question: lease terms defaults and the late-fee unit                                    | Question | Open                                            |
| 50  | Schedules      | Question: does `POST /schedules/run-due` run only the caller's tenant?                  | Question | Reported answered, answer not written down      |
| 23  | Docs           | Wrong path for the document culture                                                     | Docs     | **Fixed** (12-31)                               |

## Security

### 51. The owner response sends identity and tax numbers in full

_Checked in the code._ `GET /owners/{id}` decrypts the owner's identity data (`owner_service_facade.go`, GetOwner, around line 509) and `domainOwnerToResponse` copies the plain values into `passport_number`, `national_id` and `tax_id` (around line 871). The masked values (`PassportNumberMasked`, `NationalIDMasked`, `TaxIDMasked` in `owner_dto.go`) are tagged `json:"-"`, so they are never sent. Any user who can open an owner receives the full numbers.

The v2 edit page shows only the tax number's last four characters, but the full values are still in the response. Please send masked values (or only the last four) by default, and the full numbers only through a separate, permission-checked call if one is needed.

### 52. No permission checks on the owner group routes

_Checked in the code._ In `owner_routes.go` (around lines 156–162) the `/owners/groups` routes (create, list, get, update, archive, add and remove members) have no `RequirePermission`, unlike the other owner routes (`owners:create`, `owners:approve`…). Any signed-in staff user of the agency can create, change or archive groups and change their members.

The v2 app hides these actions without `owners:write`, but the server must refuse them too. Please add `owners:read` for the GET routes and `owners:write` (or the right permission) for the others. Same kind of problem as item 41.

## Wrong money or blocked flows

### 1. Owner statements are saved with 0 F CFA while the rent is there

_Checked in the code._

- **Scheduled run:** `STMT-P-H5SDV-2026-0002` (`df51503f-267e-495a-8fb7-9e28d3afd9be`) was saved with `gross_rental_income 0` and `net_amount 0`. The preview for the same owner and month returns rent 69,700 and net 68,116. P-KNX6P, P-49VDP and P-VAC6X from the same run were also saved with 0.
- **Generating by hand does the same:** `STMT-P-KNX6P-2026-0006` was saved with 0, while the estimate shows 89,000 rent.
- **The statement disagrees with itself:** `GET …/statements/{sid}` rebuilds the rent lines from a snapshot on every read (`owner_statement_query.go:45`), so the page shows rent lines next to a saved total of 0.
- **Refresh does not fix it:** it only re-adds expenses (`owner_statement_review_service.go:286`).
- **Where to look:** the log line "Aggregator failed — falling back to legacy rental-income query" (`owner_statement_service.go:620`), and the period the scheduled run passes (`owner_statement_scheduled_generation.go:144`).

**Re-checked 2026-12-28:** PR #18 `3e0faf5` is on main, but `POST /owners/{id}/statements/df51503f-…/refresh` → 200 "Statement refreshed from ledger", still gross 0, net 0, no lines. `GET /owners/statements/estimates?period=2026-12&owner_id=…` for the same owner (P-H5SDV) → gross 69,700, net 68,116. Either hosted does not run PR #18 yet, or `hydrateLineItems` fails there (look for "could not rebuild statement line items from the aggregator" in the logs).

### 2. Statement figures count deposits and fees as rent, and commission is 0

_From the API._

- `STMT-P-BYYPP-2026-0008` (Ivoire Habitat SARL, December 2026) has `gross_rental_income` 3,047,500. That is the whole of the first invoices: deposits, agency fees, registration and stamp duty. Rent plus charges actually received is 1,210,000.
- `agency_commission` and `commission_rate` are 0 on every line, although engagement ENG-0007 is tiered at 10% / 8%. About 121,000 was expected.
- Rent lines have `renter_id` null.

### 3. New owners never get an owner account

**Fixed.** Re-checked 2026-12-31: `GET /accounts/owners/funds/{id}` answers 200 with an `account_id` for all three new owners (P-3NQWG, P-HV4GZ, P-F4VWU). Approving an advance and voiding an expense were not re-run.

_From the API._ Owners Mariam Traoré `b652ebba-2a40-4dc8-a5ec-af7fc7f08429` and Ivoire Habitat SARL `aa19d56d-8a10-421e-9745-d782a3149baf`. Ivoire has three active leases with rent collected.

| Action                                                 | What the API returns                                                                                       |
| ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------- |
| Approve an advance: `PATCH /owners/{id}/advances/{id}` | 500 "failed to load owner account for advance disbursement: OwnerAccount not found"                        |
| Void an expense: `PATCH /expenses/{id}`                | 500 "failed to post expense void: … OwnerAccount not found"                                                |
| Owner funds: `GET /accounts/owners/funds/{id}`         | 404 `owner_account_not_found`; these owners are also missing from the funds list, so no payout is possible |

**Re-checked 2026-12-28:** `GET /accounts/owners/funds/{id}` still 404 for both owners; `GET /payment-exceptions` still has `payee_name: ""` for them.

### 4. A lease cannot be created on a property that also has a closed engagement

_From the API._ Property Résidence Les Palmiers `4422b343-ace5-492e-96cf-c8d7c7528dc6`. Engagement ENG-0006 `fb96bb7e-1531-4eb9-b3da-c18a4d78458e` is active; ENG-0009 on the same property is closed.

- `POST /leases` with `engagement_id` ENG-0006 returns 400 `lease_engagement_state_mismatch`: "cannot attach a live … lease to a closed rental engagement".
- `PUT /prospects/{id}/lease-terms` returns 500 with the same cause.
- It looks like the closed engagement is checked instead of the one that was sent.

### 16. No rent-notice PDF can be made

**Fixed.** Re-checked 2026-12-31: notice AV-R-JZJNT-2026-0001 (lease LSE-20261231-313a532c, its first-payment invoice) has `has_pdf: true` and `can_send: true`. Regenerating and sending were not tried.

_Checked in the code._

- `PATCH /rent-notices/{id}` with `{"action":"generate"}` (and `regenerate`) returns **404** "No invoice found for this statement's period" for every notice tried: `06a81e2d-f28a-4709-a177-ebb10c2ed45e`, `405063d9-507e-4e2a-b61d-876a3599f8ee`, `41455bfe-474b-4d6c-a0dc-c1541f8b366f`, `c8f1c5c7-6bab-41f4-a448-ccb61f3f16d4`, `e5448c41-793e-4ac1-9190-3d8b69a2d20a`, `f0b634d2-8272-474c-8ebe-22dbf1930000`.
- No notice has a PDF (`has_pdf: false` on all of them), so none can be downloaded or sent.
- The lookup is `resolvePeriodInvoice` (`renter_statement_handler.go:173`), which calls `FindRecurringInvoiceForLeasePeriod` (`invoice_repository.go:207`). That matches only an invoice with `billing_role = recurring` for the lease and the period's month.
- These leases do have invoices for December (first-payment invoices, and rent invoices created with `POST /invoices`), but the lookup finds none. We did not check their stored `billing_role`. Please check whether those invoices should count, or why no recurring invoice exists for the period.

### 21. Mark paid does not reach the renter's account

Reported fixed after the sync; **not re-tested** (needs an issued invoice to mark paid). A payment recorded and cleared through `PATCH /payments/invoice-settlement/{id}` does reach the renter's account (2026-12-31).

_From the API._

- `PATCH /invoices/15ea3d58-e52b-4807-8434-9b83379190ee` with `{"action":"mark-paid","payment_method":"mobile_money","payment_reference":"OM-CI-2612-778310"}` returned 200; invoice INV-R-PCXGM-2026-0012 (Seydou Ouattara) is now Paid, with 190,000 paid.
- No payment or allocation was recorded. Seydou's renter account (`GET /accounts/renters/559b4c8f-baea-43df-9d61-8a69b51d2150`) still shows a balance of 190,000 and status `in_arrears`, and its ledger has the 190,000 charge with no payment against it.

### 29. Renter categories: unknown values are refused or downgraded

**Partly fixed.** 2026-12-31: `GET /settings/ui-schemas/renter_category` is no longer empty and lists the categories, `individual_enterprise` among them; creating a `company` renter works. Not re-tested: saving each of the other categories, and the answer to an unknown value.

_Checked in the code, and seen from the API._ The backend stores four renter types: `individual`, `company`, `association`, `government` (`rental/domain/renter.go:18`). `CreateRenterProfile` (`renter_service.go:358`) does not check the value; a type that is not a company type goes down the individual branch. On 2026-12-28 v2 offered six categories (individual, individual enterprise, company, non-profit, public body, other organisation) and sent them as they were:

- `nonprofit`, `public_body`, `other_organization` (sent with `company_name`, no first and last name): `POST /renters` → 400 "first name is required" (`renter_constructors.go:19`).
- `individual_enterprise` (sent with first and last name): saved as `individual`. Renter Yao Kouamé, lease `0cdc8dfa-…`.

Had a non-company unknown type been saved as sent, `RenterType.Scan` would refuse to read it back.

**v2 has changed** (2026-12-28): when the `renter_category` UI schema is empty (as on hosted) it offers individual, company, non-profit and public body only, and sends non-profit as `association` and public body as `government`. The renter edit form no longer offers to change the category, because `UpdateRenterProfileRequest` ignores it.

**Still needed:** validate `renter_type` on create and answer a clear 400 for an unknown value. If individual enterprise and other organisation should exist (the tax rules already use `individual_enterprise` and `legal_entity`), add them and tell us the values to send.

### 30. The payment summary answers 500 for a lease that has not started

**Fixed.** Re-checked 2026-12-31: a lease starting 2027-01-01 gets 200.

_From the API._ `GET /leases/{id}/payment-summary` → **500**, details `'from' date must not be after 'to' date`, for any draft or pending lease with a future start date. The app shows "The billing figures could not be loaded". First reported on 2026-12-26; seen again on 2026-12-28 for `937a7355-2243-4711-ab2e-bfc687315bba` (draft lease starting 2027-01-01).

**Needed:** 200 with zero figures, as for a lease that has started.

### 32. Thumbnail storage path has no tenant ID

_From the API (2026-12-26)._ The path is `maagi-storage/tenants//general/2026/12/25/..._thumb_....jpg`: the segment after `tenants/` is empty. Storage isolation between agencies is path-based.

### 34. Account statement answers 500 when the renter has no active lease

**Fixed.** Re-checked 2026-12-31: 400 `renter_has_no_active_lease`. v2 already handles the 400.

_From the API._ `GET /renters/{id}/account-statement` → **500**, details `renter ... has no active lease`, for every renter whose lease has not started or is still a draft. Seen again on 2026-12-28 for renter `a4f4f62a-1ed8-480a-a6ea-a454d3c017a3` (Adjoua Kouassi, draft lease).

**Needed:** 400, or 200 with an empty statement. The app handles the 500 as a stopgap.

## Wrong data on screens

### 5. A rejected owner advance still shows the full amount as "still to recover"

_Checked in the code._

- `outstanding_amount` starts equal to the principal (`owner_advance.go:131`), and `Reject()` (line 171) changes only the status.
- `rejection_reason` comes back null.

**Re-checked 2026-12-28:** `Reject()` unchanged; 4 rejected advances still show their full outstanding amount and no `rejection_reason`.

### 6. File links use the internal storage address (`garage:3902`)

Browsers cannot resolve this host, so the files never load.

- **Logo** (_checked in the code_): `resolveImageURLs` (`brand_management_service.go:449`) presigns with `S3_ENDPOINT=http://garage:3902`. The logo never loads on any page.
- **Lease agreement** (_from the API_): `POST /documents/generate` returns a `garage` link too, so "Download agreement" opens a dead page.
- **Property photo thumbnails** (_from the API, 2026-12-26_): URL on `http://garage:3902/maagi-storage/...`.
  **Re-checked 2026-12-30** after the database wipe: still on `garage:3902`, and the tenant part of the path is empty (`.../maagi-storage/tenants//general/2026/12/30/..._thumb_....jpg`), so the thumbnail may sit outside the agency's folder. The same images also come with `width: 0`, `height: 0` and `uploaded_at: 0001-01-01T00:00:00Z`. v2 now shows the full image (`image_url`, `/files/{id}/inline`) where it would show a thumbnail; that downloads the full-size file (up to 10 MB each).
- **Lease contract and receipt download** (_from the API, 2026-12-26_): `GET /files/{id}/download` answers **302** to `garage:3902`; the docs say it streams the file. `GET /files/{id}/inline` does return the file.

**Needed:** sign URLs with the public storage address, or stream the bytes from `/download`. Please check staging and production too. **Re-checked 2026-12-28:** `GET /settings/brand` still returns `http://garage:3902` links.

### 7. Owner and payee names come back empty — Fixed

- **Funds** — **fixed** by PR #17 `8f331fa`: on 2026-12-28 `GET /accounts/owners/funds` and both payment batches (B20261224-01, -02) have every owner name, so the bank CSV has them too.
- **Approvals:** `/payment-exceptions` still returns `payee_name: ""` where the owner has no owner account (Mariam Traoré P-GK8XW, Ivoire Habitat SARL P-BYYPP). That part follows from item 3.

### 8. Company owners' statements are saved with a blank owner name

_Checked in the code._

- The name is built as `fmt.Sprintf("%s %s", FirstName, LastName)` in `owner_statement_generation.go:44`, `owner_statement_supersede.go:135` and `owner_payout_service.go:323`.
- `owner.GetFullName()` (`owner.go:216`) already falls back to the company name.

**Re-checked 2026-12-28:** unchanged in all three files.

### 12. Statement review actions save the change before checking the owner

_Checked in the code._

- In `owner_statement_review_handler.go`, all eight actions call the service first and only then compare `statement.OwnerID` (lines 100, 130, 173, 216, 246, 276, 312 and 355).
- A request with the wrong owner id is answered 403 after the change is already saved.

**Re-checked 2026-12-28:** unchanged.

### 24. Renter ledger entries have a running balance of 0

_From the API._

- `GET /accounts/renters/559b4c8f-baea-43df-9d61-8a69b51d2150/ledger` returns three entries (charges of 190,000 and 952,500, a payment of 952,500) and every one has `balance` 0, while the account balance is 190,000.
- `LedgerEntry.Balance` is documented as the running balance after the entry (`ledger_entry.go:37`).
- Agency entries (`GET /accounts/agency/ledger`) do carry correct running balances.

### 25. Trust cash does not add up

_From the API_ (`GET /accounts/agency/stats`, `GET /accounts/agency/period-summary`). Cause not checked; it may come from items 2, 3 and 21.

- `trust_breakdown.unexplained` is 3,695,330 out of 5,454,882 trust cash.
- `deposits_held` is 0, although renter accounts hold deposits (Seydou: `security_deposit_held` 360,000).
- `owners_in_credit` is 5,440 after 5,647,200 was collected from renters.
- December: `fees_earned` 1,344,500 against `commission_earned` 22,112. The agency ledger shows each first payment split into "Rent collected into trust" and a large "Fee or penalty earned" (for example INV-R-PCXGM-2026-0011: 952,500 and 232,500), and almost no owner share is posted.

### 17. `can_send` is false although the renter has an email

_From the API._ `GET /rent-notices` returns `can_send: false` for the notices of Seydou Ouattara, Aïcha Bamba, Aminata and Kouadio (for example AV-R-GPDR7-2026-0010, AV-R-V9UUP-2026-0007), although their invoices carry a real `client_email`. AV-R-R6YV8-2026-0006 has `can_send: true`. Cause not checked.

### 18. Invoice preview shows `<nil>` and 0.00

_From the API._ The preview of INV-R-GPDR7-2026-0013 (`d6e1e3d6-e6c1-4c91-857c-3019156b3537`, a lease invoice for Aïcha Bamba) shows `<nil>` in text fields and 0.00 amounts. A code comment says invoices without a lease link fall back to generic data; why this lease invoice takes that path was not checked.

### 19. Invoice list filters apply one at a time

_Checked in the code._

- `InvoiceService.ListInvoices` (`invoice_service_reads.go:40`) returns on the first filter present, in this order: status, client, search, dates. The others are ignored.
- Dates are used only when both ends are sent (line 54).
- `ListInvoicesByDateRange` (`invoice.sql:525`) compares `created_at`, not the issue or due date, with `BETWEEN` on dates parsed to midnight, so invoices created during the "to" day are left out.
- The old app has the same problem.

### 20. Cancel keeps the outstanding amount

_From the API._ After `PATCH /invoices/d6e1e3d6-e6c1-4c91-857c-3019156b3537` `{"action":"cancel"}`, INV-R-GPDR7-2026-0013 is `cancelled` but still has 165,000 outstanding (100,000 of 265,000 paid). Whether Arrears and the renter balance still count it was not checked. The v2 page now shows 0 due on cancelled invoices.

### 9. `/expenses` ignores `page_size` and always returns 20 rows

_Checked in the code._

- `expense_handler.go:277` reads `limit`, while the docs declare `page_size` (`financial.yaml:3675`).
- `recurring_expense_schedule_handler.go:210` has the same problem.

**Re-checked 2026-12-28:** unchanged; `GET /expenses?page_size=5` returns 11 rows.

### 10. A deleted schedule still opens as Active

_From the API._ After DELETE, `GET /schedules/f92be574-d25b-49fc-8372-76703289780f` returns 200 `status: active` with a `next_run_at`. Please check whether the scheduler still runs it. **Re-checked 2026-12-28:** still 200, `status: active`, `next_run_at` 2026-12-28T03:30Z.

### 11. Resending an owner invitation answers 500

_From the API._ `POST /owners/{id}/send-invitation` returns 500 "pending invitation already exists for this email". A 409 with that message would let the screen explain it; today it can only say "Something went wrong".

### 28. An activated sales engagement gets no draft listing

Reported fixed after the sync; **not re-tested** (the test data has no sales engagement, and sales is outside the current rental scope).

_From the API, and the handler checked in the code._ On activation, `EngagementActivatedHandler` should create a draft sale listing (`sales/infrastructure/events/engagement_handler.go`, subscribed in `cmd/api/bootstrap/modules/sales.go:151`). On hosted, no sales engagement has one:

- Villa 5 pièces avec piscine – Assinie and Terrain 1 000 m² – Bingerville, activated 2026-12-28.
- Westside Apartment, active since 2026-12-21.

`GET /engagements/{id}/sales/listings` and `GET /properties/{id}/sales/listings` both return `"data": []` for all three. Please check the hosted logs for "Processing sales engagement activation", and whether the `engagement.activated` event reaches the sales module.

### 33. Property documents refuse images

_From the API (2026-12-26)._ `POST /properties/{id}/documents` accepts PDF but answers **400** for `.jpg` and `.png`: `file extension .jpg is not allowed for category property_document`. **Needed:** allow JPG, PNG and WebP, so scanned deeds and permits can be uploaded. The upload dialog already offers them.

### 35–40. Owners, prospects, renters and expenses

| #   | Endpoint or area                    | What happens                                                                                                                                                                                                                                                                                                                                                 | Needed                                                                                      |
| --- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------- |
| 35  | `POST /owners`                      | A second owner with the same email is accepted (201).                                                                                                                                                                                                                                                                                                        | Refuse with 409, or confirm duplicates are allowed.                                         |
| 36  | Prospect documents                  | The first payment creates an invoice and a receipt, but `GET /files?entity_type=prospect&...&type=receipts` returns nothing. The receipt is stored on the lease only.                                                                                                                                                                                        | Also link them to the prospect, or confirm the prospect page should read the lease's files. |
| 37  | Prospect vetting                    | "Standard" vetting starts with no checks configured.                                                                                                                                                                                                                                                                                                         | Configure the checks for each vetting level.                                                |
| 38  | `GET /prospects/{id}/transitions`   | "Reject" is still offered after the keys are handed over.                                                                                                                                                                                                                                                                                                    | Confirm, or remove it.                                                                      |
| 39  | `GET /renters/{id}/representatives` | 404, the route does not exist (seen again on 2026-12-28).                                                                                                                                                                                                                                                                                                    | **Fixed** (12-31): 200 with the representatives.                                            |
| 40  | `GET /expenses/statistics`          | Cannot be filtered by owner, so an owner's Expenses tab shows agency-wide totals.                                                                                                                                                                                                                                                                            | Accept `bearer_type` and `bearer_id`.                                                       |
| 53  | `GET /owners?format=csv`            | Only `search`, `status`, the verification statuses and the older `owner_type` values are applied (`writeOwnersCSV`). The list's other filters (`categories`, `contact`, `contact_name`, `properties`, `engagement`, `payout_account`, `documents`) are ignored, so the file holds more owners than the screen. A newer type such as `succession` is refused. | Apply the same filters as the JSON list (`ListOwnerDirectory`), including `categories`.     |

### 41–50. Schedules and calendar

Reported before 2026-12-26; only item 42 was re-tested on 2026-12-28.

| #   | Request                                                                                                                                                                         |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 41  | Permission checks on the schedules APIs (today any signed-in staff user can call them).                                                                                         |
| 42  | `q` on `GET /schedules` (name and description; `total` counts the matches). The app already sends it. On 2026-12-28 `q=zzzz-nothing` still returned every schedule.             |
| 43  | `event_type` on `GET /schedules/calendar` (`viewing`, `interview`, `inspection`, `deadline`, `meeting`, `follow_up`, `contract_signing`, `delivery`). The app already sends it. |
| 44  | Runs can stay in "Triggered" and never finish.                                                                                                                                  |
| 45  | Some invalid input answers 500 instead of 400.                                                                                                                                  |
| 46  | Recurring events are not expanded on the calendar; a schedule's dates cannot be cleared; the test notification sends nothing.                                                   |
| 47  | Status counts in the `GET /schedules` response, to avoid three extra calls.                                                                                                     |
| 48  | `has_failures` filter on schedules; `occurrence_type` and `last_error` in responses.                                                                                            |
| 49  | `end_date_from` / `end_date_to` on `GET /leases`; document `expiring_in_days`.                                                                                                  |
| 50  | Please confirm whether `POST /schedules/run-due` runs only the caller's tenant.                                                                                                 |

## Minor

### 13. An unknown renter's statement answers 500

_From the API._ `GET /renters/00000000-0000-0000-0000-000000000000/account-statement` returns 500 "Failed to compute account statement" instead of 404. Seen again on 2026-12-28.

### 14. A renter created from a prospect gets no R- code

_From the API._ Renter `c65f6e53-e5eb-4919-80f7-298569bc5b42` has no code, so its invoice number uses the id instead (`INV-C65F6E-2026-0009`).

### 15. The first-payment invoice is labelled as rent only

_From the API._ It is described "Loyer + charges Novembre 2026" although it also holds the deposit, agency fee, registration and stamp duty. The renter account statement shows that label.

### 26. Renter and owner ledger amounts are unsigned

_From the API._ On renter and owner accounts a payment comes as `+952500`, the same sign as a charge; agency entries are signed (a debit is negative). The v2 page now takes the direction from `entry_type` on renter and owner accounts. Please confirm this is intended and document it.

## Questions

### 22. Should issued invoices be sendable again?

`PATCH /invoices/{id}` `{"action":"send"}` answers "Only draft invoices can be sent". The v2 page offers Send on drafts only. If re-sending an issued invoice should be allowed, please say so.

### 27. Ledger page permission vs API permission

The Ledger menu item uses `financial_control:view`, as in the old app, but every `/accounts` and `/transactions/{id}/legs` route requires `financial:read` (`financial_routes.go:252` onwards, `:426`). A role with only `financial_control:view` opens the page and gets "no access". Which permission should the page use, or should the routes accept both?

### 31. Lease terms: the defaults, and the unit of the late fee

- **Without `lease_terms`:** `POST /leases` saves `payment_frequency: ""`, `late_fee_percentage: 5`, `late_fee_grace_days: 0`, `renewable: false`, `security_deposit_refundable: false` (leases `35a0e2fa-…` to `937a7355-…`, 2026-12-28). Which values are meant when nothing is sent?
- **With `lease_terms`:** the v2 form sends the agency's payment profile for frequency, due day and grace (on hosted: monthly, day 1, grace 5), and repeats `NewDefaultLeaseTerms` for the rest, including `late_fee_percentage: 200`.
- **Which unit is `late_fee_percentage`?** The API docs say percentage of rent (example `5`). Is it a percentage, or basis points (200 = 2 %)? Are leases saved with `200` charged correctly? The engagement and property pages show "200% late fee" today. The frontend will follow your answer. (First asked on 2026-12-26.)

## Docs

### 23. Wrong path for the renter document culture

The API docs say `GET /tenants/current/renter-document-culture`; the real route is `GET /settings/renter-document-culture`, returning `renter_document_culture`.
