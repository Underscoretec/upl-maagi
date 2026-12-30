# Finance → Owner advances in v2: plan

Status: approved and built on 2026-12-30 (all six phases). Not yet checked against a running API: the demo sign-in was
refused (`invalid_credentials`), so the points marked **check** are still open.

**Scope:** the agency page that lists all owner advances, the New advance flow, the details drawer and its decisions
(approve, reject, write off). The owner portal (`/owners/me/financial/advances`) is out of scope.

**Sources:** the design (frames 01 to 04 and 06 to 08), the old app `maagi-ui`, the live API spec 1.96.0
(<https://dev.api.maagi.utplco.com/openapi.yaml>), `docs/api/CHANGELOG.md` and the v2 code. No signed-in API call was
made: points marked **check** must be confirmed against a real response in phase 1.

## 1. What an advance is

Money the agency pays an owner before the rent is collected, then recovers from the owner's rent.

| Status                                      | Shown as                               | What can be done                                  |
| ------------------------------------------- | -------------------------------------- | ------------------------------------------------- |
| `requested`                                 | Requested                              | Approve and pay out, Reject                       |
| `approved`                                  | Approved                               | Nothing: it is paid with its batch or tax payment |
| `disbursed`                                 | Paid out                               | Write off                                         |
| `partially_recouped`                        | Partly recovered                       | Write off                                         |
| `fully_recouped`, `rejected`, `written_off` | Fully recovered, Rejected, Written off | Nothing                                           |

## 2. How the old app works

1. **Finance › Owner advances** (`financial:read`): five totals, status filter, owner picker, table of 25 per page.
2. **New advance** (`financial:create`): choose the owner, then the "Record an advance" dialog. The owner's page opens
   the same dialog.
3. **Record:** type the amount the owner asked for. After 400 ms the funds check splits it into what the reserve covers
   and what must be advanced. The second part fills "Amount to advance", which can be edited. If the reserve covers
   everything, no advance can be recorded.
4. **Details drawer:** amounts, terms, reason, agreement, recoveries from rent, and the actions of the table above.

## 3. API

| Need                  | Call                                                     | Permission                                                           |
| --------------------- | -------------------------------------------------------- | -------------------------------------------------------------------- |
| Table                 | `GET /owners/advances` (`status`, `owner_id`, page)      | `financial:read`                                                     |
| Five totals           | `GET /owners/advances/aging`                             | not documented                                                       |
| Owner filter          | `GET /owners?search=` (name, company, email, owner code) | as on the Owners page                                                |
| Owners in New advance | `GET /accounts/owners/funds`                             | `financial:read`                                                     |
| Funds check           | `GET /owners/{id}/advances/funds-check?amount&currency`  | `financial:read`                                                     |
| Record                | `POST /owners/{id}/advances`                             | `financial:create`                                                   |
| Details               | `GET /owners/{id}/advances/{advance_id}`                 | `financial:read`                                                     |
| Recoveries            | `GET /owners/{id}/advances/{advance_id}/recoupments`     | `financial:read`                                                     |
| Decide                | `PATCH /owners/{id}/advances/{advance_id}` with `action` | `financial:update`; approving also needs `financial:advance_approve` |

The `POST …/approve`, `…/reject` and `…/write-off` routes are deprecated and are not used.

**Money:** requests take major units, responses give minor units (`amount`) and major units (`amount_major`).

**Where the sources disagree (check in phase 1):**

- **Totals.** The spec gives the age buckets to `/aging` (with `total`) and only counts and sums to `/statistics`. The old
  app reads the buckets from `/statistics` (with `total_outstanding`). v2 uses `/aging` and accepts either name for the sum.
- **Page size.** The spec says `page_size`; the old app and v2 send `limit`. Unchanged until checked.
- **Record fields.** `funding_source`, `recovery_start` and `agreement_note` are missing from the spec, but both apps send
  them and the design needs them.
- **Recoveries.** The spec lists `statement_id`; the old app reads `payment_id` and `remaining_after`.

## 4. What v2 already has

- **Ready to reuse** in `features/owners`: list, get, create, decide, recoveries and funds-check calls, types, form
  schema, status colours, the Advances tab and a details page (`owners/:id/advances/:advanceId`).
- **Ready to reuse** elsewhere: `StatCard`, `FilterPill`, `SearchPicker`, `ListPagination`, `Sheet`, `Dialog`,
  `useServerSearch`, `listOwnerFunds` (Payouts).
- **Missing:** the page, its menu entry, the totals, the owner step, the funds check in the dialog, the drawer.
- **To correct on the way:**
  - `agency_funds_insufficient`, `advance_paid_with_tax_payment` and `funds_check_unavailable` have no message of their own.
  - The type lacks `source`, `tax_payment_id` and `owner_salutation`.
  - Comments say only large approvals need `financial:advance_approve`; since API 1.44.1 every approval does.
  - Amounts accept two decimals even for XOF, which has none.

## 5. Decisions

Agreed on 2026-12-30:

1. **No API data, not shown:** no "vs last month", no "View Details" on the totals, no sort arrows, no row checkboxes.
2. **Search:** an owner picker that filters the table by the chosen owner.
3. **One Record dialog** for this page and the owner's page, with Fee and Notes kept as optional fields.
4. **Still to recover** shows the API amount, also for advances that are requested or rejected.
5. **Reject and Write off** use the agency's brand colour (`outline-primary`), not red. In French an advance is
   "rejetée" everywhere, also on the Payment center.

Where the design is unclear, the old app's behaviour is used (confirmed on 2026-12-30):

| Design                                             | Plan                                                                                   |
| -------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Second "Amount requested by the owner" (frame 04)  | "Amount to advance", filled by the funds check                                         |
| Two "Next settlement" options                      | "Next settlement" and "From month", with a month field                                 |
| "Share of rent (%)" shown with "Fixed amount"      | One field, by mode: share, fixed amount, or none for "All that is left after expenses" |
| XOF as a dropdown                                  | Fixed to the agency's currency (user, 2026-12-30)                                      |
| Search "by name, email, or phone"                  | "by name, email or code": the API does not search phones                               |
| "Write off" on a Requested advance (frames 07, 08) | Only when Paid out or Partly recovered                                                 |
| "Fully not paid" under the amount                  | "Not paid out yet" or "Paid out on …"                                                  |
| Full green bar with nothing recovered              | Share recovered so far; empty before pay-out                                           |
| "Go to payment center"                             | Opens Finance › Payouts, its name in v2                                                |
| Approve and pay out in one click                   | Asks to confirm first, because it pays money                                           |
| Reject without a reason                            | Asks for one: the API requires at least 5 characters                                   |

## 6. Code structure

- `features/advances/`: the page, totals, table, owner step, drawer and their composables.
- `features/owners/`: keeps the API calls, types and the shared Record dialog, exposed through its `index.ts`.
  `listOwnerFunds` is exposed the same way from Payouts.
- Route `agency.ownerAdvances` at `finance/owner-advances`, permission `financial:read`, menu entry after Payouts.
- URL: `?status=`, `?owner=`, `?page=`, `?size=`, and `?advance=` with its owner `?of=` for the open drawer.

## 7. Phases

Each phase can be reviewed alone and ends with unit tests, type-check, lint and a build. Playwright runs only on request.

### Phase 1: API check and data layer

- Confirm the four **check** points with real responses. Needs a running API and a test user.
- Complete the types, add the agency-wide list and totals calls, and shared query keys.
- Map every known error code to an English and French message.
- Limit decimals to what the currency allows.

### Phase 2: page, totals and table (frame 01)

- Menu entry, route, five totals, status filter, owner picker, table, pagination.
- **Edge cases:** no advances at all or none matching; page past the end; unknown status or owner in the URL; owner without
  a name; long reasons; an unknown status shown as sent; tax-payment advances with a translated reason.
- **Errors:** totals and table fail separately, each with a retry; a failed total shows "—", never 0; 403 shows "no access".

### Phase 3: New advance (frames 02, 03, 04)

- Owner step: name, code, number of properties, amount available. Select, then Confirm.
- Shared Record dialog with the funds check, then the same dialog on the owner's page.
- **Edge cases:**
  - An owner who owes the agency cannot be chosen, and the row says why.
  - An owner without an account is missing from the funds list (open backend bug), so they cannot be chosen here. The
    empty result says so.
  - Changing the amount cancels the previous check; a late answer is ignored; Record stays off until the check is done.
  - The reserve covers everything: say that a normal payout is enough, and block Record.
  - The amount to advance is zero, or has decimals in XOF.
  - A reason under 20 characters, a share outside 1 to 100, an invalid month.
- **Errors:** funds check failed (retry), trust funds not allowed, 403, no network. What was typed stays.
- **Double recording:** the button locks while sending and the request is never repeated automatically. If the connection
  drops, the list is refreshed and the message asks the user to look there before trying again.

### Phase 4: details drawer (frames 06, 07)

- Header with owner name, code and status; amounts and progress bar; terms; reason; agreement; recoveries.
- Fee, Notes and "Fully recovered on" appear only when they have a value. Link to the owner's page.
- The advance is read again when the drawer opens, so the actions match its current status.
- **Edge cases:** a link to a missing advance; an advance that belongs to another owner; no recoveries yet.
- **Errors:** failed recoveries show their own error and retry, not "Nothing has been recovered yet". If the owner code
  cannot be read, it is left out.

### Phase 5: decisions (frames 06, 08)

- Approve with a confirmation that names the amount. Reject and write off with a reason of 5 to 500 characters.
- Buttons follow status and permission. Approve is hidden without `financial:advance_approve`.
- **Edge cases:** someone else decided first (message, then reload); double click; a tax-payment advance, where approving
  commits the funds but does not pay, so the confirmation says so.
- **Errors:** not enough agency funds, approval not allowed, status changed, no network.
- Afterwards refresh the table, totals, drawer, the owner's Advances and Disbursements tabs, and Payouts.

### Phase 6: final pass

- English and French, light and dark, 360 px and desktop, keyboard and focus, labels on icon buttons.
- Tests for users with and without each permission.
- Update `s-tasks.md`, and add new API gaps to `BACKEND_ISSUES.md`.

## 8. Security

- The backend decides; hidden buttons are only for convenience, and a 403 is always handled.
- Ids from the URL are checked before any request, and an advance is shown only if it belongs to the owner asked for.
- No agency id is ever sent. API text is shown as plain text, never as HTML, and backend error text is not shown.
- No names or amounts in logs or browser storage. The URL holds ids only.

## Changes after approval (user, 2026-12-30)

- **Search:** a search box replaces the owner dropdown. Nothing is asked before typing; from 2 characters the text is
  sent as `search` to the advances list (not in the API yet) and matching owners are suggested.
- **Currency:** a new advance is always in the agency's currency from `GET /tenants/current`. Nothing can be recorded
  until it has loaded.
- Backend requests to send: `OWNER_ADVANCES_BACKEND_REQUESTS.md`.

## 9. For the backend team

- **Known, open** (`BACKEND_ISSUES.md` item 5): a rejected advance still shows its full amount as still to recover. By
  decision 4, v2 will display that amount until it is fixed.
- **Known** (`BACKEND_ISSUES.md` item 3): new owners get no account. They are missing from the funds list, and approving
  an advance for them returned a 500.
- **Request:** accept a reason of 5 characters for a new advance. The server refuses fewer than 20
  (`400 VALIDATION_ERROR` on `Reason`, seen 2026-12-30).
- **Missing:** previous-month totals, filter by age, sorting, search by owner text, owner code in the list, and the three
  undocumented record fields.
