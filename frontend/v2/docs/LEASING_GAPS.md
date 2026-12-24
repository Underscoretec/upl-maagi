# Leasing: old app (maagi-ui) compared with v2

As of 2026-12-23. Covers Leases, Prospects and Renters on the agency side.

## Built after this report

Unit-tested, not yet tried in a browser. The tables below still describe the state before these.

- **Prospect lease offer:** payment schedule, commission, special conditions and additional terms (including late fee). Saved terms load back and are kept on the next save. A saved commission is not sent back by the server, so the form shows "Agency default" and keeps it unless another is chosen. No rent withholding in the offer (set it on the lease).
- **Lease page:** rent withholding (set, change, stop) and the commission rate (rate that applies, new rate, remove).
- **Approvals:** no separate page. Decided on 2026-12-23: the owner approves or rejects on the prospect's lease offer page. So there is no queue, and a user who may only approve (without `leases:create`) cannot open that page.

Terminate and renew are not built: the old app does not have them either.

## Summary

Most daily work is now in v2: create a lease, sign, take payments, activate, amend, transfer, and run prospects and renters. The biggest gaps left are:

1. **The renter cannot pay online.** v2 can create a payment link, but it has no page for the link to open.
2. **The prospect's lease offer lacks several terms**, and saving it again may lose values agreed earlier.
3. **Owner approval of an offer is hard to use**: no queue, no approval screen, and a user who may only approve cannot open the page.
4. **A running lease cannot be managed fully**: no terminate or renew on the lease page, and no commission, withholding or payment terms.
5. **The new Renters screens may not match this repository's server** (see "Risks to check first").

**How this was checked:** by reading the code of both apps and the server in this repository. Nothing was clicked through, and the live server was not called. Line-by-line behaviour marked "test" still needs a manual check.

"Priority" is a suggestion: **High** blocks daily work or can lose data, **Medium** slows work, **Low** is comfort.

## Risks to check first

These are in v2 today. The Renters screens are still being built.

| Risk | Detail |
| --- | --- |
| Offer terms may be lost | Reopening a saved prospect offer and saving it may keep removed fees, reset prepaid months, or erase a payment schedule set in the old app. **Test.** |
| Renter type filter | v2 sends types such as `individual_enterprise` and `public_body`. This repository's server accepts only individual, company, association and government. |
| Renter identity | v2 reads and sends `government_id`. This repository's server uses other field names, so the ID may show empty and not save. |
| Renter employment | The start date is sent as a day only. The server expects a full date and time, so saving is likely refused. |
| Renter representatives, legal form, tax number, postal address | This repository's server has no representatives route and none of these fields. |
| New Lease first invoice | The old app's New Lease creates no first invoice. v2 does, so a new lease waits for a payment before activation. Confirm this is wanted. |
| Unprotected actions | The server checks no permission on lease bulk status, parties, amendments, transfers and auto-renewal, or on most prospect actions. Hiding buttons does not protect them. Needs a server fix. |

The five renter rows come from the server code here. v2 is configured to use the shared development server, which may be newer.

## Leases

### Present in v2

List with search, filters, stat cards, sorting, bulk status and CSV export. New Lease with all the fields the server keeps. Lease page with tabs: information, payments, amendments, transfers, documents, timeline. Sign, activate, edit (before signing), record, confirm and cancel payments, payment links, auto-renewal opt-out.

### Missing or partial

| Priority | Where | Missing in v2 | API |
| --- | --- | --- | --- |
| High | Public page `/pay/:token` | The whole page where a renter pays from a link | `/public/payment-links/{token}` |
| High | Lease page | Set or remove rent withholding | `PATCH /leases/{id}` |
| High | Lease page | Commission: show the rate, set one for this lease | `/commission-rules` |
| Medium | Lease page, payments | Payment terms for this lease only (grace days, billing basis) | `PATCH /leases/{id}` |
| Medium | Payments tab | Period picker and detailed totals (penalties, overdue count, charges) | `GET /leases/{id}/payment-summary` |
| Medium | Payments tab | Columns paid on, method, recorded by; status filter; days overdue; late fee | `GET /leases/{id}/payments` |
| Medium | Payments tab | Click a row to see its history and cheque details | same |
| Medium | Record payment | Upload a scanned cheque | `cheque_scan_id` field |
| Medium | Documents tab | Generate an invoice or receipt for a month | `POST /documents/generate` |
| Medium | Property and unit pages | "New lease" button from a property or unit | none needed |
| Medium | Edit lease | Only rent, deposit, dates and type. Not unit, renter, custody, due day or fees | `PATCH /leases/{id}` |
| Low | List | Card view, "needs attention" filter, row menu actions, days left | `GET /leases` |
| Low | New Lease | Turn optional agency fees on or off | `POST /leases` |
| Low | New Lease | Fill property and unit from the address; billing timeline in the side panel | none needed |
| Low | Lease page | Sign by pasting a contract link; links to the renter and unit pages | `PATCH /leases/{id}` |
| Low | Documents tab | Groups and bulk delete | `/files` |
| Low | Amendments | Types "terms", "parties", "other" (in the old app they only store a note) | `POST /leases/{id}/amendments` |

## Prospects

### Present in v2

List with all statuses and filters, create and edit, the full workflow (visit, application, vetting, approve, offer, payment, convert, reject, reopen), documents, import.

### Missing or partial

| Priority | Where | Missing in v2 | API |
| --- | --- | --- | --- |
| High | Lease offer | Payment frequency, billing basis, due day, grace days | `PUT /prospects/{id}/lease-terms` |
| High | Lease offer | Commission for this lease | same (field is in server code, not in the API docs) |
| High | Lease offer | Notice, auto-renewal, pets, subletting, utilities, parking and storage (already built for New Lease, not connected here). The old app shows a late fee too, but never sends it | same |
| High | Approval | Queue of offers waiting for approval | `GET /reporting/my-work/items` |
| High | Approval | Approval screen: who asked, proposed against default, history | `GET /prospects/{id}/proforma` |
| High | Approval | A user who may only approve cannot open the offer page (it requires `leases:create`) | none needed |
| Medium | Lease offer | Turn optional fees on or off | `PUT /prospects/{id}/lease-terms` |
| Medium | Lease offer | Lines and total of the sent proforma; totals of earlier versions | `GET /prospects/{id}/proforma` |
| Medium | Lease offer | The reason an offer was returned may not be visible after a new version. **Test.** | same |
| Medium | Detail page | Property and lease details; preview of the generated document | `GET /properties/{id}`, `/documents` |
| Medium | Visits | Calendar showing the visit | `GET /schedules/calendar` |
| Medium | First payment | Scanned cheque; payment when there is no invoice yet | `POST /payments/invoice-settlement` |
| Low | List | Search by name (needs a server change); salutation; skip-a-step menu actions | `PATCH /prospects/{id}` |
| Low | Vetting | Result of each check step (whether the API returns it is not confirmed) | `GET /prospects/{id}/vetting-status` |
| Low | Visit picker, import | Property filters; drag and drop; import history | `/engagements`, `/imports/jobs` |

## Renters

### Present in v2

List with stat cards, search, filters, import and export; detail with identity, contacts, leases and portal invite; edit; account statement with PDF.

### Missing or partial

| Priority | Where | Missing in v2 | API |
| --- | --- | --- | --- |
| Medium | Create | Add a renter without a lease (only import or prospect conversion). The old create API is deprecated, so this may be intended | `POST /renters` (deprecated) |
| Medium | New Lease, new renter | Date of birth, second phone, employer, job, income, emergency contact | renter update APIs |
| Medium | Statements | Renter statements list in the finance area | `GET /statements` (not checked) |
| Low | List | Row click to open; salutation; ID columns in export (removed on purpose) | `GET /renters` |
| Low | Detail | New Lease for upcoming or former renters; "expiring soon" banner; salutation | none needed |
| Low | Edit | ID types "voter card" and "other" (the API list does not include them) | `PUT /renters/{id}/identity` |
| Low | Statement | Statement date | `GET /renters/{id}/account-statement` |
| Low | Import | Import history and background progress | `GET /imports/jobs` |

## The renter portal

Not built in v2: it shows only a placeholder home. The old portal has lease, invoices, payments, receipts, statements, maintenance, messages and profile. This is a separate project.

## Missing in both apps

| Feature | API |
| --- | --- |
| Terminate, cancel or renew from the lease page (old buttons do nothing) | `PATCH /leases/{id}` with `action` |
| See the co-renters and guarantors of a lease after creating it | `/leases/{id}/parties` |
| Deposit settlement after termination | `/leases/{id}/settlement` |
| Send reminder, download agreement | No API found |

## Do not copy these from the old app

They look like they work but do not. This comes from reading the code.

- **Editing a lease:** the server refuses the request, but the app says "updated".
- **New Lease and prospect offer:** late fee is never sent.
- **New Lease:** co-renters, portal invite, rent increase, late fee and pet terms are never sent.
- **Bulk terminate:** sends no reason, so it always fails.
- **Signing with an uploaded file:** may save a fake document address.
- **Lease list:** shows made-up leases when the server fails.
- **Prospects:** convert to renter and changing the move-in date send a date the server refuses; approval notes are not sent; "expedited" vetting causes a server error.
- **New Lease fee edits on percentage fees:** the server ignores them.

## What v2 does better

- Filters and tabs stay in the address, so a link or reload keeps them.
- Refused forms name the field that is wrong.
- Signing shows the contract before sending it.
- A payment can be recorded on any lease, and cheques and transfers are confirmed in place.
- Buttons follow the user's permissions.
- Renter ID numbers are hidden, and each reveal is recorded.

## Suggested order

1. Test saving a prospect offer twice, and the renter filter and identity screens.
2. Public payment page.
3. The missing lease offer terms (most are already built for New Lease).
4. Approval queue and screen.
5. Terminate and renew, withholding and commission on the lease page.
6. Payment tab details.
