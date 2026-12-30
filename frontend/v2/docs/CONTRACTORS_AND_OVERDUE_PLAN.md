# Overdue requests and Contractor Management: plan

**Date:** 2026-12-30. Opens the two dashboard shortcuts that were "coming soon".
**Content** follows the old app (`ContractorListView`, `ContractorDetailModal`, `ContractorFormModal`).

## What the API does (dev, read-only, 2026-12-30)

| Call                                       | Result                                                                                          |
| ------------------------------------------ | ----------------------------------------------------------------------------------------------- |
| `GET /maintenance/requests?isOverdue=true` | 200, the filtered list shape. `is_overdue` answers in the unfiltered shape, so it looks ignored |
| `GET /maintenance/requests/overdue`        | 200, a bare list with no paging. Not used                                                       |
| `GET /maintenance/contractors`             | 200, a bare list with no total. No parameters documented                                        |
| `PATCH /maintenance/contractors/{id}`      | fields, or `action`: activate; deactivate and suspend (reason required)                         |

Dev held no requests or contractors that day, so no filter was seen working on real rows.

The old list also had "Emergency Only" and "Unassigned Only". `isEmergency` answers in the filtered shape and is
built (`?emergency=true`). `isUnassigned` is sent as `?unassigned=true` turns on, as the old page sent it (2026-12-30). The server still
ignores it, so every request shows until the backend adds the filter.

## Phases

| #   | Builds                                                                                         | Edge cases and errors                                                                                                      | State       |
| --- | ---------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ----------- |
| 1   | Overdue: filter on the requests list (`?overdue=true`), dashboard card and shortcut link to it | works with the other filters; cleared with them; bad values ignored                                                        | built       |
| 2   | Contractors list: four figures, search, status, specialty, emergency, pages                    | none vs no match; failed refresh keeps the rows; 403 without retry; over 100 contractors; page past the end                | built       |
| 3   | Details in a side panel (`?contractor=<id>`)                                                   | unknown id; missing values shown as a dash                                                                                 | built       |
| 4   | Add, edit, activate, deactivate, suspend                                                       | only changed fields sent; double click; unsaved changes; 400, 404, 409, 429, no connection; status changed by someone else | built       |
| 5   | Address, availability, insurance and rates                                                     | formats must be confirmed first                                                                                            | **waiting** |

## Differences from the old page

- A failed call shows an error. The old page showed made-up contractors.
- Figures cover every contractor; the old ones covered the page on screen.
- Suspend suspends; the old button opened Deactivate. A reason is required, as in the API.
- Activate asks to confirm.
- Search, filters and pages are applied in the browser, as the API documents none.
- "Completed / total jobs" is one figure: the API has no total.
- Email is required, as in the register form of the assign dialog.
- Blacklist is not offered; the old page did not have it.

## Phase 5: why it waits

The API lists `address`, `insurance_info` and `availability_schedule` as objects with no fields, and rates without
their unit. The old form sent availability and insurance under names the API does not list.

## Security

Text is never rendered as HTML; ids are encoded in URLs; the tenant comes from the token; the backend decides who
may change a contractor (no permission name is documented, so a refusal is explained, not predicted).
