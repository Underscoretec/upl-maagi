# Operations → Vendors in v2: plan

Status: draft, waiting for review. Written 2026-12-29.

**Scope:** the agency's Vendors page (`operations/vendors`, today `released: false`). Maintenance dashboard,
maintenance requests and move-in / move-out are separate, later tasks.

**Sources:** old apps `maagi-ui` and `maagi-ui-final`, the live spec
(<https://dev.api.maagi.utplco.com/openapi.yaml>) and the v2 code. Nothing here has been tried against a running
server.

## 1. What a vendor is

A supplier the agency pays: utility, insurer, tax authority, software, professional services, landlord, HOA,
other. **Contractors** are a maintenance thing (`/maintenance/contractors`): each also appears in `/vendors`
with kind `contractor`, but cannot be created through it.

Vendors already show up in v2 in two places: the vendor picker on the expense form (`finance/api.ts`
`searchVendors`) and vendor payments on Payouts (`payouts/api.ts` `listActiveVendors`). Creating or editing a
vendor must refresh both.

## 2. How the old apps work

| | `maagi-ui` | `maagi-ui-final` |
| --- | --- | --- |
| List | Search; name, type, status, email | Search; name, type, email, phone, status |
| Create | Dialog: name, type, email | Full page: identity, contact, payment terms, currency, notes, bank details |
| Detail | Tabs: Overview, Account, Payment accounts, Expenses | One page: identity, contact, balance, expenses |
| Edit | None | Inline edit |
| Payment accounts | Add, make primary, show number, history, remove | None |
| Kind / status filters | None | None |

The flow is list → vendor → its balance and expenses. Vendors are paid from Payouts, not from this page.

Old behaviour **not** to copy (read from the code against the spec):

- Both send `limit`; the API takes `page_size`. Neither list has page controls, so only the first page is seen.
- The type filter is sent as `vendor_kind`; the API takes `kind`.
- `maagi-ui` reads vendor expenses from `data.data`; the spec returns `data.items`, so the tab would be empty.
- `maagi-ui-final` drops emptied fields on save, so a value cannot be cleared.
- Failed balance or expense requests show as "no data" instead of an error.

## 3. API

| Call | Use | Notes |
| --- | --- | --- |
| `GET /vendors` | List | `page`, `page_size` (max 100), `kind`, `status`, `search` (display and legal name). No sort. |
| `POST /vendors` | Create | Required: `vendor_kind`, `display_name` (1–255). `currency` defaults to XOF. 409 for contractor. |
| `GET /vendors/{id}` | Detail | 404 when missing. |
| `PATCH /vendors/{id}` | Edit | All optional. No type, status or currency. No version check: last save wins. |
| `GET /vendors/{id}/account` | Balance | Money in minor and major units. |
| `GET /vendors/{id}/expenses` | Expenses | `page`, `page_size`. |
| `GET /vendors/payables/aging` | Ageing report | 0–30, 31–60, 61–90, 90+ days. |
| `GET/POST /payment-destinations` | Payment accounts | `payee_type=vendor`. |
| `PATCH/DELETE /payment-destinations/{id}` | Primary, edit, remove | Masked numbers sent back keep the stored value. |
| `GET /payment-destinations/{id}/details`, `/history` | Full number, audit | Showing a number is recorded; needs `financial:update`. |

`POST /payments/vendor` is removed (410) and is not used.

**Not possible with this API:** deleting a vendor, or changing its status (the spec has `active`, `inactive`,
`suspended`, `blacklisted`, but no call sets one). The page shows status and filters by it, nothing more.

## 4. Code structure

`src/features/vendors/`: `api.ts`, `types.ts`, `schemas.ts`, `errors.ts`, `views/` (list, detail),
`components/`, `composables/`. Routes `agency.vendors` and `agency.vendors.detail`; set the nav entry to
released. shadcn-vue only, zod + vee-validate, TanStack Query, EN and FR.

## 5. Phases

Each phase ends with its own tests, type-check, lint, the full test run and a build.

### Phase 1: list

- Table (cards on small screens): name and legal name, type, contact, status.
- Search (debounced), type and status filters, pagination; all kept in the URL.
- Edge cases: no vendors vs no match; page beyond the last; unknown URL values ignored; very long names;
  unknown kind or status shown as is; contractors labelled.
- Errors: failed load with retry; 403 shows "no access"; old results stay while the next page loads.

### Phase 2: create

- Dialog as in `maagi-ui`: name and type (required), email (optional).
- Contractor is not offered.
- Edge cases: spaces trimmed, blank email not sent, name over 255, bad email, double submit.
- Errors: 400 and 409 by code, 403, no network; typed values stay.
- After saving: refresh the list and both pickers.
- No duplicate check is documented; none is invented.

### Phase 3: detail, with tabs

- Header (name, type, legal name, status); tab kept in the URL.
- Overview: email, phone, tax ID, payment terms, notes, bank details (account numbers masked).
- Account: balance, currency, account status.
- Expenses: paginated, linking to the Finance expense page.
- No editing, as in `maagi-ui`.
- Edge cases: invalid or unknown id; vendor without account; empty fields.
- Errors: balance and expenses load and fail independently, never shown as zero or empty on failure.

### Phase 4: payment accounts

- A tab: list, add (bank or mobile money), make primary, remove with confirmation, show number, history.
  The add dialog, number reveal and history are the ones Payouts and Owners use.
- Edge cases: first account becomes primary; removing the primary; required fields per account kind; 409.
- Errors: a failed action changes nothing on screen until the server confirms.

### Phase 5: payables ageing

- Total and the 0–30, 31–60, 61–90, 90+ day amounts, on the Vendors page.
- In the old app this is a card on the financial dashboard (`/financial`, no longer in its menu), not on the
  vendor pages. v2 puts it on Vendors.
- Edge cases: nothing owed; more than one currency is not described by the spec.
- Errors: own loading and retry; a failure never reads as "nothing owed", and does not block the list.

## 6. Security

- The server enforces permissions and agency isolation; hiding buttons is only usability. Never send
  `tenant_id`.
- Check every id before building a path; allow-list URL filters.
- Account numbers stay masked; a shown number is kept in the component only, never in the query cache, URL or
  logs, and is cleared on leaving.
- The vendor responses may carry `bank_details` in full: not shown in the list, masked on the detail page.
- Plain text rendering only (no `v-html`); messages by error code, not server text; `mailto:` / `tel:` only for
  values that look like one.

## 7. Permissions

The spec names none for `/vendors`. `maagi-ui` guards the page with `expenses:read`; payment accounts use
`financial:read` and `financial:update`. To be confirmed on a running server with an agency login.

## 8. Decisions (2026-12-29)

- Follow `maagi-ui`: create dialog, detail with tabs, no editing.
- Bank information: the vendor's `bank_details` are shown on the details (Overview) tab, read-only; bank and
  mobile money accounts are added on the payment accounts tab.
- Payables ageing: included, because the old app has it.
- Contractors: handled as in `maagi-ui`: listed and labelled "Contractor", not creatable here (they are managed
  in the maintenance module).
