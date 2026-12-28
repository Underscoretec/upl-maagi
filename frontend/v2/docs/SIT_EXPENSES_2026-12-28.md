# SIT report: Expenses (v2)

**Date:** 2026-12-28 · **Build:** branch `feat/v2-satyajit`, local dev server with uncommitted changes
**Backend:** dev.api.maagi.utplco.com · **User:** agency administrator of KCRA Homes · **Browser:** Chromium (Playwright, headed)

## Verdict

**Not ready to sign off.** The main flow works (record, submit, approve, pay, reject, delete), but the date
filter is broken, receipts cannot be opened, and renter expenses fail on void and do not reach the renter's ledger.

## Fix status (2026-12-28, after this test run)

| Defect | Status |
|--------|--------|
| D1, D5, D6, D7, D8, D10 | Fixed in the frontend. Re-tested in the browser on 2026-12-28: pass |
| D9 | Moved to backend: `GET /expenses/{id}` returns no reason for a voided expense, so there is nothing to show |
| D2, D3, D4 | Open (backend / infrastructure) |

D1 note: the server ignores the documented `from` / `to`; it filters only on `incurred_from` / `incurred_to`
as date-times. The published spec should be corrected.

D6 note: the limit added for it was removed on the product side's decision; the server decides which amounts it accepts.

The owner's expense page is now the Finance expense page. Re-tested on it: open from the tab, receipt upload
and remove, delete draft, submit, reject, Back to the tab, and another bearer's expense refused.
Minor, open: on a phone, History shows above Details.

The re-test added `SIT-1228 R1` (rejected, stays on the server); `R2` was deleted.

## Defects

| ID | Severity | Where to fix | Defect |
|----|----------|--------------|--------|
| D1 | High | Frontend | Date filter fails on Finance > Expenses and on the owner's Expenses tab |
| D2 | High | Backend / infra | Receipts upload, but preview and download fail |
| D3 | High | Backend | Voiding a renter expense returns HTTP 500 |
| D4 | High | Backend (confirm) | A paid renter expense is missing from the renter's ledger |
| D5 | Medium | Frontend | Renter expense page shows neither the renter nor the lease |
| D6 | Medium | Frontend | Create form accepts an amount of 99999999999999999999 |
| D7 | Medium | Frontend | Owner's expense page differs from the Finance one: receipts are only counted |
| D8 | Low | Frontend | Payment method shows the code (`wave`), not its name |
| D9 | Low | Frontend (check API) | The reason for voiding is not shown on the expense |
| D10 | Low | Frontend | French create form has an English "Step 1 of 4" text (likely screen-reader text) |

**D1.** Pick any "from" date. `GET /expenses?incurred_from=2026-12-21` returns 400: the server expects a full
date-time (`2026-12-21T00:00:00Z`). Expected: the list is filtered.

**D2.** Open or download a receipt. `GET /files/{id}/download` redirects to
`http://garage:3902/...`, an internal host name the browser cannot resolve. The storage public address needs
to be set, over HTTPS. A failing image on every page load is probably the same cause.

**D3.** Approve a renter expense, then Void with a reason. `PATCH /expenses/{id}` returns 500
(`failed to post expense void: failed to load owner account ...`). Void works for owner and agency expenses.

**D4.** Record a renter expense on Seydou Ouattara's lease, approve it and mark it paid. Their ledger still has
3 entries and a balance of F CFA 190,000. Confirm whether a charge should appear at approval or on a later invoice.

**D6.** The form moved on to the last step; it was not submitted. A maximum amount is needed.

## Passed

| Area | Checked |
|------|---------|
| List | Status (6), category, bearer filters; search incl. special characters; filters kept after reload; paging; back keeps page and size; reversed date range message; unknown URL values ignored |
| Figure cards | Open the matching rows; counts update after create and delete |
| Create | Owner (with property), renter (with lease), agency, pass-through, from an owner's page; required fields; bad amounts; XOF decimals refused; unsaved-changes warning; double click sends once |
| Receipts | Upload on create and on a draft; remove; wrong type, SVG and over 10 MB refused; locked after submit |
| Actions | Submit, approve, mark paid, reject (reason 5 to 500), void (owner, agency) |
| Delete | From the page, from a row, and two at once; cancel keeps the draft |
| Errors | Deleted or unknown expense shows a clear message |
| Owner tab | Requests only that owner's expenses; creating from it prefills the owner |
| Other pages | Property Expenses tab lists them; approved owner bills match Payables (4 bills, F CFA 157,300); paying there marks the expense Paid |
| Security | HTML in a description shows as text |
| Screens | 360, 768, 1366 and 1920 px: no sideways page scroll (tables scroll inside themselves on small screens) |
| French, dark mode | French pages translated (except D10); dark mode checked on the detail page |

## Questions for the product owner

1. A **paid** expense can be voided. Is that intended?
2. Tax larger than the amount is accepted. Should it be?
3. The owner tab's four figures are agency-wide (the page says so). Are per-owner figures needed?
4. Pass-through expenses are not listed on the owner's tab (it asks for owner-borne ones only). Is that right?

## Not tested

Other roles and missing permissions, a second agency (data isolation), server or network outage, two people
changing one expense, a bill with a payment in progress, statements, Firefox and Safari, screen readers.

## Test data left on the dev server

All are labelled `SIT-1228`. They cannot be deleted because they are no longer drafts: E1, E5, E6 (void),
E2 (rejected), E3, E10 (paid). E4, E7, E8 and E9 were deleted. E1 keeps one receipt file.
