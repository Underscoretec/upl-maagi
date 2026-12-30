# Maintenance Requests: plan

**Date:** 2026-12-29
**Scope:** `operations/maintenance/requests`: list, request detail and Create Request (decided 2026-12-29).
**Design:** Figma `02_Maintenance requests – List`, `03_` and `04_Create Request`. No detail design yet.
**Content** follows the old app (`maagi-ui/src/features/maintenance/`). The figure cards use v2's `StatCard`,
as on the dashboard.

## Verified on dev

With two TEST requests created that day on "Villa Riviera Golf" (no lease). They are still there.

| Request                                      | State now |
| -------------------------------------------- | --------- |
| `TEST leaking tap (MAAGI v2 check)`          | approved  |
| `TEST no power (MAAGI v2 check)` (emergency) | submitted |

### The list has two response shapes

| Call                                                                                                  | Rows in         | Page size in |
| ----------------------------------------------------------------------------------------------------- | --------------- | ------------ |
| no filter or sort                                                                                     | `data.items`    | `page_size`  |
| with `status`, `priority`, `category`, `search`, `sortBy`, `isOverdue`, `isEmergency` or `propertyId` | `data.requests` | `limit`      |

We read both. Page size is set with `page_size` in both; a `limit` parameter is ignored (the old app sends it,
so it always gets 20). `page_size` is capped at 100.

### Filters and sorting

| Parameter                   | Result                                                                 |
| --------------------------- | ---------------------------------------------------------------------- |
| `status=a,b`                | works, several allowed                                                 |
| `priority`, `category`      | one value only; `a,b` returns nothing                                  |
| `search`                    | matches the title; a property name found nothing                       |
| `sortBy=reportedDate`       | works                                                                  |
| `sortBy=priority`, `status` | sorts **alphabetically** (emergency, medium), not by severity or stage |
| `isEmergency`, `propertyId` | work                                                                   |
| `isOverdue`                 | returned nothing; no overdue record to confirm                         |

### Workflow

```
submitted → start_review → reviewing → start_assessment → assessing → approve → approved → assign → …
```

- `GET /requests/{id}/transitions` gives `{current_status, transitions[], workflow_type}`; buttons come from it.
- Also offered: `reject`, `cancel`, `put_on_hold`.
- **Approve is refused for a submitted request** (400). The old list shows a quick approve on exactly those rows.
- `assign` needs a contractor and the agency has none, so assigned, in progress and completed are **not verified**.
- Each step adds an entry to `communication_log` marked as an email, addressed to the requester. For an
  agency-created request that is the agency user, not the renter.

### Records

- Create needs `requestor_type` (`"agent"`), which the spec does not mention; without it, 400.
- Priority: `low, medium, high, emergency` (the old app's `urgent` does not exist).
- Status starts at `submitted`, not the spec's `pending`.
- A list row has `property_name`; it has no renter name (only `contact_info.name`) and, without a unit, no unit.
- The create response has `requested_at` year 1 and `is_overdue: true`; a re-read is correct. Re-read after writes.

## List page

Top to bottom, as in the design (confirmed by the user 2026-12-29, replacing "filters under the cards"): filter
pills (Status, Category, Priority), search, Create Request at the right; four cards in the current v2 card design
(Total Requests, Submitted, In Review, Approved); Group By and Sort on the left with the status tabs (All,
Submitted, In review, Approved, Completed) on the right; table; pagination with rows per page.

| Column   | Content                        |
| -------- | ------------------------------ |
| Property | name, unit under it            |
| Title    | title, requester name under it |
| Category | chip                           |
| Priority | coloured chip                  |
| Status   | coloured chip                  |
| Reported | date and time                  |
| Action   | view; approve                  |

- Counts: one `page_size=100` call; when it brings every request, the tabs are counted from it. Beyond 100
  requests, one `page_size=1` call per status, reading `total`. "In review" is `status=reviewing,assessing`.
- Filters, tab, search, sort and page live in the URL, so the dashboard's links can open a filtered list.
- Group By (property) groups the rows of the current page, as the old app does.

### Where the design is not followed

| In the design                                                                        | Plan            | Why                                                              |
| ------------------------------------------------------------------------------------ | --------------- | ---------------------------------------------------------------- |
| Headers "Security Deposit", "Opened", "Expense category", "Renter / Email / Contact" | the table above | they look copied from another table and do not match their cells |
| Two search boxes                                                                     | one             | same search                                                      |
| Row checkboxes                                                                       | left out        | no bulk action exists                                            |
| "+10.1% vs last month"                                                               | left out        | no data for it                                                   |
| Footer "payments"                                                                    | "requests"      |                                                                  |

### Row approve (built, phase 2)

- Shown only for a request in `assessing`; the server refuses any other status.
- Verified on dev: the note is accepted, `estimated_cost` is saved, `priority_override` (sent by the old app) is
  **ignored**. A priority change is therefore a second `PATCH {priority}` after the approval; if only that one
  fails, the screen says the request is approved and the priority unchanged.
- The approval note is not visible when the request is read back.
- Group By: none, property, renter; arranges the rows of the current page. Sort: Reported date, newest or oldest.

## Detail page (built, phase 3)

- `/agency/operations/maintenance/requests/:id`. Buttons come from `GET …/transitions`; assign, start work,
  complete and follow-up show as "coming soon" until phase 4.
- Review, assessment, resume and hold (reason) post to `…/transition`; reject and cancel (reason) patch the request.
- Verified on dev: the actions of submitted, reviewing, assessing, approved, on hold; resume returns to the
  previous status; a **rejected** request still lists reject, cancel and hold, so the page offers none.
- The lease shown is the request's unit's, else its requester's; never just the property's first lease.
- Not built: changing the unit (the old page can), attachments (phase 4), linked expense (phase 4).

## Assign, start, complete, attachments (built, phase 4)

Verified on dev 2026-12-29 with one TEST contractor:

- Assign: `PATCH {action:'assign', assigned_to, assigned_by}` works. The old app's `contractor_id` returns 200 and
  marks the request assigned **to nobody** (all-zero id); the page says so for such requests.
- After `assigned` the server lists `schedule`, then refuses it ("unknown action"); `start_work` is not available
  from `assigned`. **Work cannot be started or completed**, so those two dialogs are built from the spec and the
  old app, and are unverified. Work orders (not used by the old app) were not tried.
- `scheduled_date` sent with assign is not stored, so no date is asked.
- A new contractor is `pending` and is not in `GET …/contractors/available`; the list here is
  `GET …/contractors` without inactive, suspended or blacklisted ones. Assigning a pending one is unverified.
- Register a contractor: company, contact, business type, email, phone, specialties, emergency. The old form's
  address, rates, availability and insurance were not returned by the server and are left out.
- Attachments: JPEG, PNG or PDF, 10 MB, 5 at a time.
- The old "an expense will be created" note is left out: nothing shows a request completion creates one.

## Create Request (built 2026-12-29)

`/agency/operations/maintenance/requests/new`, following design `04`: renter, property and lease, unit and photos
on the left; request details and additional options on the right.

- Renter search, then their active leases (`GET /leases?renter_id=`); one lease is chosen for them.
- Unit: a list of the property's units, starting at the lease's. The API takes `unit_id`, not a number; the old
  form's editable number was never sent.
- Verified on dev: `location`, `preferred_date`, `is_warranty_claim`, `contact_info`, `unit_id`; photos upload
  afterwards as `files` to `/maintenance/requests/{id}/attachments` and show on the detail page.
- Emergency contact, when typed, is sent as the contact's phone (the old form dropped it if the renter had one).
- Photos: JPEG/PNG, 10 MB, at most 5. If the upload fails the request is kept and the screen says so.

| In the design          | Built             | Why                                                        |
| ---------------------- | ----------------- | ---------------------------------------------------------- |
| "Visible to Renter"    | left out          | the old form never sends it, and the API has no such field |
| Second "Request Title" | Emergency Contact | what the old form has there                                |
| "Save as Draft"        | left out          | the API has no drafts                                      |

## Code structure

```
src/features/maintenance/
  requests/         api.ts, types.ts, schemas.ts, errors.ts, display.ts
  composables/      useRequestList, useRequestDetail, useRequestActions, useCreateRequest
  components/       RequestCards, RequestTabs, RequestTable, RequestActionDialog, RequestTimeline, …
  views/            MaintenanceRequestsView, MaintenanceRequestView, MaintenanceRequestCreateView
```

Renter search and leases come through the `renters` and `leases` features' public `index.ts`.

## Phases

| #   | Builds                                                                                  | Edge cases and errors                                                                                                                                                                    |
| --- | --------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | List: data layer, table, filters, search, tabs, cards, pagination                       | both shapes; `requests: null`; no results vs no requests; page past the end; bad URL values ignored; stale search replies dropped; skeleton, error + Retry, 403                          |
| 2   | Group By, Sort, row approve with its dialog                                             | approve only where allowed; double click; state changed meanwhile (400/409 → re-read, explain)                                                                                           |
| 3   | Detail: information, message log, review, assess, approve, reject, hold, resume, cancel | unknown id (404); unsafe id never requested; buttons only from `transitions`; reason required where needed; confirm before reject and cancel                                             |
| 4   | Assign, start, complete, attachments                                                    | no contractors (say so); cost in minor units; file type and size checked; a failed upload does not lose the action                                                                       |
| 5   | Create Request                                                                          | zod schema; renter with no active lease; lease changes reset the unit; no double submit; unsaved-changes prompt; upload fails after creation → keep the request, say which photos failed |
| 6   | Dashboard: turn its "coming soon" items into links; fix activity icons                  | activity rows are `{type, description, timestamp}`, and the dashboard reads `activityType`                                                                                               |

Every phase: English and French, keyboard, phone to wide screen, dark mode, tests, `type-check`, `lint`,
`vitest`, `build`.

## Security

- Tenant comes from the token; the UI never sends it.
- Titles, descriptions and messages are rendered as text (no `v-html`).
- Ids are checked before they go into a URL; bodies are built field by field.
- Photos: type and size checked in the browser; the server remains the check.
- The backend decides who may approve; only the agency admin role was tried.

## Open decisions

| #   | Question                                                                                                                                                                 | Plan assumes                                            |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------- |
| A   | Approve button on a submitted row (in the design, refused by the server): show it only when approval is possible, or have one click run review, assessment and approval? | only when possible; one click would send three messages |
| B   | Sort by priority and status is alphabetical. Offer only "Reported date" until the backend fixes it?                                                                      | yes                                                     |
| C   | No detail design. Follow the v2 Expense detail page, or will you share one?                                                                                              | follow Expense detail                                   |
| D   | Verifying assign → complete needs a contractor. May one TEST contractor be created on dev before phase 4?                                                                | ask then                                                |

## For the backend team

1. One response shape for the list.
2. Sort priority and status by rank.
3. Allow several values for `priority` and `category`.
4. Document `requestor_type` and the other create fields, and the photo upload.
5. Should the renter, not the agency user, receive the messages on agency-created requests?
6. `dashboard.quick_stats.in_progress_requests` counts an approved, unassigned request.

- Approve ignores `priority_override`, and the approval note is not returned when the request is read.
- `schedule` is listed for an assigned request and refused as an unknown action; no way to start work.
- Assign accepts `contractor_id` with 200 and assigns nobody.
- A rejected request still lists `reject`, `cancel` and `put_on_hold` as transitions.

## Added from the old list (2026-12-30)

- Live updates: `GET /realtime/sse/maintenance`, event `maintenance_update`, asks again after 800 ms. While the stream
  is open the minute refresh slows to five minutes; without it, every minute as before. Not tried on dev.
- A click on a row opens the request; links and buttons in it keep their own action.
- A group's heading folds it and says how many rows it has.
- Several statuses at once (`status=a,b`). Priority and category stay single: the server takes one.

## Sort fields (2026-12-30)

Priority and Status were left out because the server sorts them alphabetically. They are now offered beside
Reported. The chosen row of the Sort menu shows an arrow, and choosing it again flips it (asked for by the user). `?sort=priority|status&order=asc`.
The order stays alphabetical until the backend sorts by severity and stage.
