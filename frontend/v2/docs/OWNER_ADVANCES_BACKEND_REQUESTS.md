# Owner advances: requests for the backend team

Date: 2026-12-30. Page: Finance → Owner advances (UI v2). Based on the API documentation and on responses seen while
building; backend code was not read.

## What already works (no change needed)

The owner search on the advances page uses `GET /owners?search=` to find an owner, then
`GET /owners/advances?owner_id=` to filter the table. Both are documented.

## Requests

### 1. Search the advances list by text (needed: v2 will send it)

`GET /api/v1/owners/advances?search=<text>&status=&page=&page_size=`

- Match the owner's legal name, display name, owner reference and email, ignoring accents and case, the same way
  `GET /owners?search=` does.
- Combine with `status`, `owner_id` and paging; `total` and `total_pages` count the matches.
- No match: `200` with an empty `items`.

v2 will send `search` once the user has typed 2 characters. Until the server reads it, the table is not filtered by the
text; picking a suggested owner still filters it through `owner_id`.

### 2. Search and page the owner funds list

`GET /api/v1/accounts/owners/funds?search=<text>&page=&page_size=`

The New advance dialog loads every owner and searches in the browser. This will be slow for large agencies.

### 3. Owners without an account

New owners get no account, so they are missing from `GET /accounts/owners/funds` and cannot be chosen in New advance.
Approving an advance for such an owner returned a 500. (`BACKEND_ISSUES.md`, item 3.)

### 4. Rejected advances still show an amount to recover

A rejected advance keeps its full amount as outstanding. We expect `0`. (`BACKEND_ISSUES.md`, item 5.)

### 5. Minimum length of the advance reason

`POST /owners/{id}/advances` refuses a reason under 20 characters (`400 VALIDATION_ERROR` on `Reason`). We would like 5.

## Please confirm

1. Page size on `GET /owners/advances`: the documentation says `page_size`, but the old app and v2 send `limit`.
   Which one does the server read?
2. `GET /owners/advances/aging`: is the total field `total` or `total_outstanding`?
3. Each advance: please document `source` and `owner_salutation`, and the fields of
   `GET /owners/{id}/advances/{advance_id}/recoupments`.
