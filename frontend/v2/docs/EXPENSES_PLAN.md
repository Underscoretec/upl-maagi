# Finance → Expenses page in v2: plan

Status: draft, waiting on the your review. Written 2026-12-28.

**Scope:** the agency's Finance → Expenses page (`agency.expenses`, today "Coming soon").
The owner Expenses tab is done and is **not** being changed.

Sources: old app `maagi-ui/src/features/expenses`, the published spec
(<https://dev.api.maagi.utplco.com/openapi.yaml>; the local copy in `docs/api/` is far shorter), and the v2 owner
and finance code. Nothing here has been checked against a running server.

## 1. Relation to the owner tab

Same records, same API. The owner tab is `GET /expenses` limited to one owner; this page shows all of the agency's
expenses (owner, renter, agency, passthrough). A change made here must also refresh the owner's cached data
(`ownerKeys.expenses(bearerId)`), plus payouts and property expense data.

### Bearer types (all four, everywhere on this page)

The list shows, filters by and opens all four; the create form offers all four.

| Bearer | Chosen in the form | Sent | v2 create form today | Purpose and funding |
| --- | --- | --- | --- | --- |
| Owner | Owner (property optional) | `bearer_id` = owner | Done | Owner-share |
| Renter | Lease | `bearer_id` = renter, `lease_id` | **Missing**, added in Phase 4 | Not offered |
| Agency | Nothing | no `bearer_id` | Done | `agency_cost` |
| Pass-through | Owner today (to confirm) | `bearer_id` = owner | Done, but redirects to "not found" | Owner-share |

## 2. What the page has (from the old app)

- Title, subtitle, "Record expense" (opens the existing `finance/expenses/new`).
- Four figures: total, pending approval, pending amount, drafts. `GET /expenses/statistics` is agency-wide,
  which is right here.
- Filters kept in the URL: search, category, status, bearer, incurred from and to.
- Table: description (vendor, purpose, funding), category, bearer, amount, date, status, actions.
- View a row; delete a draft; select drafts and delete them together.
- Server pagination.

## 3. API

| Use | Call |
| --- | --- |
| List | `GET /expenses` |
| Figures | `GET /expenses/statistics` |
| Delete a draft | `DELETE /expenses/{id}` |
| Detail | `GET /expenses/{id}` |
| Actions | `PATCH /expenses/{id}` with `submit`, `approve`, `reject`, `mark-paid`, `void` |

Query names and status values follow the v2 owner tab (`limit`, `incurred_from`, `incurred_to`, `search`,
`pending_approval`, `voided`). The spec says `page_size`, `from`, `to`, `submitted`, `void` and has no search.
A wrong name may be ignored silently, so **each filter is tested against the server before it is called done**.

## 4. Code structure

In `features/finance`: `api.ts` (list, figures, delete, query keys), `types.ts`, `composables/useExpenseList.ts`
(filters in the URL, queries, mutations), `components/ExpenseFilters.vue`, `components/ExpenseTable.vue`,
`views/ExpensesListView.vue`, and `views/ExpenseDetailView.vue`. The create form stays in its current files.

Finance must not import another feature's components. If the detail page reuses the owner's actions component,
that component moves to a shared place; only the owner's import line changes, not its behaviour.

## 5. Phases

Each ends with `type-check`, `lint`, `vitest run`, `build`, EN and FR strings, light and dark mode.

### Phase 1: list, figures, filters, pagination
- Route and menu entry need `financial:read`.
- Edge cases: loading, empty, no match, page past the end, unknown URL values ignored, `from` after `to`, unknown
  category or status shown as sent, different currencies never added together, long text, 360 px width, French.
- Errors: list and figures fail separately, each with retry; 403 shows a message; old results are never shown
  as the new filter's results.

### Phase 2: record and delete
- "Record expense" only with `financial:create`; delete only for drafts and with `financial:delete`, after confirming.
- Edge cases: already deleted (404), no longer a draft, bulk delete partly failing (say how many, keep them
  selected), deleting the last row of a page, double click.
- The create form sends a new expense back to this list or its detail page.

### Phase 3: detail page and actions
- `finance/expenses/:id` for any bearer: details, history, actions allowed by status and `financial:update`.
- Edge cases: a bill with `payment_in_progress` cannot be marked paid or voided (say why); status changed by
  someone else (reload and explain); 404; reason of 5 to 500 characters; paid date not in the future.
- Built 2026-12-28. The list opens every expense here; "Back" returns to the list with its filters and page.
  Editing a draft is not on this page; receipts are counted only (Phase 5). Not yet tried against the server.

### Phase 4: complete the create form
- Add renter bearer with a lease picker, vendor picker, unit, payment method and detail, payment reference,
  recipient type and name.
- Calls: `GET /leases`, `/vendors`, `/properties/{id}/units`, `/payments/methods`.
- Edge cases: changing the bearer clears fields that no longer apply; pickers search on the server, debounced,
  with empty and error states; a property with no units; XOF takes no decimals; comma or point; incurred date at
  most one day ahead; no double submit; unsaved-changes guard.
- The spec does not list purpose, funding, channel or recipient in the create body. The old app sends them, so
  confirm on the server that they are saved.
- To confirm: whether passthrough needs an owner. v2 requires one; the old app never sends one.

### Phase 5: receipts
- Upload on the create form and the detail page; list, open and remove.
- Calls: `POST /files`, `POST /expenses/{id}/receipts`, `DELETE /expenses/{id}/receipts/{file_id}`,
  `GET /files/{id}/download`.
- Edge cases: images and PDF only, 10 MB (as in the old app), checked before upload; one of several files fails;
  uploaded but not attached (offer retry); already attached (409); the expense is saved but a receipt fails (keep
  the expense, name the file). Changes allowed on drafts only, as in the old app.
- Security: download through the API client, no token in a URL, revoke object URLs, no SVG or HTML preview.

Not included: creating a vendor from inside the form, and auto-fill from a scanned receipt (OCR).

## 6. Security, errors, tests

- The backend enforces permission and agency isolation; hidden buttons are only usability. Never send `tenant_id`.
- Treat URL values as untrusted: allow-list filters, check ids before building a path.
- Show messages by error code, never the server's text. No `v-html`, no expense data in logs.
- Tests: query building, URL filters, permissions (allowed and refused), delete and bulk delete failures, cache
  refresh, one French render.
- Known bug to fix in this work: recording a **passthrough** expense redirects to the owner's detail page, which
  accepts only owner-borne expenses, so it shows "not found".

## 7. Decisions (2026-12-28)

- The detail page `finance/expenses/:id` is approved, for every bearer.
- The missing create-form fields and receipts are part of this task.
- Building starts only after this plan has been reviewed.
