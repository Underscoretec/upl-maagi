# Move-ins / Move-outs: plan

Status: Phases 1 to 7 built (2026-12-30). Phase 6: see [MOVE_SETTLEMENT_PLAN.md](MOVE_SETTLEMENT_PLAN.md).

**Scope:** the agency page `operations/moves` (today `released: false`), permission
`move:view`. The renter portal's move-in checklist and move-out process are not part of it.

## Sources

- Old app: `maagi-ui/src/features/operations/views/MoveEventsView.vue` (queue and case
  drawer), `MoveSettlementPanel`, `SignatureCaptureModal`, `InspectionTemplateEditor`,
  `ChargeScheduleEditor`, `services/moveEventService.ts`, `types/moveEvent.ts`.
- Live API docs, `/move-events*`.
- Dev, GET only (2026-12-29): no move events yet; the inspection template and the
  charge schedule return data.

## What the old page does

1. Header: Configure checklist and Configure charges (`move:configure`), Schedule (`move:manage`).
2. Five figures: scheduled move-ins, scheduled move-outs, in progress, overdue, completed recently.
3. Filters: direction (all / move-in / move-out) and status. No search, no date range.
4. Table: direction, renter, property, scheduled date, status; 20 per page.
5. A side drawer per row: lifecycle (scheduled → in progress → inspection done →
   completed, or cancelled), condition report with photos, two signatures, move-in vs
   move-out comparison and its PDF, meter readings, keys, final settlement (move-out).

## Phases

| #   | Content                                                                                    |
| --- | ------------------------------------------------------------------------------------------ |
| 1   | List: figures, direction and status filters, table (cards on narrow screens), pagination   |
| 2   | Schedule a move-in / move-out: lease search, direction, date                               |
| 3   | Case view and lifecycle: start, complete inspection, complete, cancel                      |
| 4   | Condition report: checklist, photos, comparison, signatures, comparison PDF                |
| 5   | Meter readings and key custody                                                             |
| 6   | Settlement (move-out): lines, standard charges, finalize, repair work order, statement PDF |
| 7   | Checklist and charge-schedule editors (`move:configure`)                                   |

## Phase 1 in detail

- `GET /move-events/summary`, `GET /move-events?direction&status&page&page_size`.
- Feature folder `src/features/moves/` (api, types, composable, components, view);
  route `agency.moves`; EN and FR strings.
- Filters and page live in the URL. Unknown values are ignored.
- Edge cases: loading, empty, empty because of filters, 403, other errors with retry,
  figures failing on their own (the list still works), page past the last one, missing
  renter, property or date, unknown status or direction, long names.
- Schedule, Configure checklist, Configure charges and the row's view button are
  shown as coming soon, as the design places them.
- Tests: `src/__tests__/moves.spec.ts`.

## Weak points in the old page, to fix

- Saving the condition report, meters and keys has no error handling.
- A failed figure load shows zeros.
- One failed action replaces the whole list with its error.

## To check later

- Completing a move-in can activate the lease (API description), so Phase 3 needs a
  confirmation.
- Testing Phases 3 to 6 needs a real move event on dev. None exists.

## Designs received (2026-12-29)

The list, and the Schedule, Inspection checklist and Standard charges dialogs
(for Phases 2 and 7). The list takes the layout of Maintenance Requests.

Left out of the list, having nothing behind them in the API: search, column
sorting, row checkboxes, the unit, and "vs last month". "Overdue" has no
"View details": the list cannot filter for it.

## Open decisions

1. Case view (Phase 3): a side drawer as in the old app, or a page of its own.

## Phase 2 (2026-12-29)

Dialog "Schedule a handover": lease (server search, needs `leases:read`), direction
(move-in by default), optional date, `POST /move-events`. The design's "Back" button
is left out: the dialog has one step, and Cancel closes it. Not yet tried against dev.

## Phase 3 (2026-12-30)

Decided: the case view is a side panel, as in the old app (`?move=<id>`). No design
for it; v2 style. It shows the steps, the dates and notes, and offers Start,
Complete inspection, Complete and Cancel (`move:manage`). Complete and Cancel ask
first. Editing the date or notes is not in the old page, so it is not offered.
Not tried against dev: the account is refused `/move-events` (403).

## Phase 4 (2026-12-30)

In the side panel: the checklist (rooms and items from the inspection template),
rating, notes and photos; renter and agency signatures (typed, drawn or scanned);
on a move-out, the comparison with the move-in report and its PDF.

Beyond the old page: saved rows the checklist no longer has are kept on save;
unsaved ratings are asked about before closing; photos are fetched with the
session, not through storage links; a save error is shown (the old page had none).
Removing a photo is not offered, as in the old page. Not tried against dev.

## Phase 5 (2026-12-30)

In the side panel, under the condition report: the meter readings (`POST /move-events/{id}/meter-readings`)
and the keys handed over or returned (`POST /move-events/{id}/keys`), each a list with a form (`move:manage`).
As in the old page, the meters come from the inspection template, their unit is filled in and can be changed,
and entries can be added whatever the handover's status.

The API neither changes nor removes an entry, so the forms say so, check before sending, send once, and read the
handover again even after a failure (a lost answer may have been recorded). Beyond the old page: errors are shown,
changing the meter changes a unit that was only filled in, and a half-filled form is asked about before closing.
The API also takes a date, a photo (meters) and a holder (keys); the old page did not offer them, nor does this one,
but a date the server sends is shown. Not tried against dev.

## Phase 7 (2026-12-30)

Built before Phase 6. The two dialogs of the designs, behind `move:configure`.

- Checklist: `GET/PUT/DELETE /move-events/inspection-template/override`. Meters, scale and rooms are each
  inherited or the agency's own; only the latter are sent, the rest empty. Save and reset ask for a reason
  (5 to 500 characters), sent as `reason` and `X-Change-Reason`, as the old page did.
- Charges: `GET/PUT/DELETE /move-events/charge-schedule/override`, amounts in the agency's currency (a saved
  row keeps its own). "Override" copies an inherited charge. Saving no rows asks, then resets. In English
  "30,000" is thirty thousand; without decimals (XOF) "30.000" is refused rather than read as 30.
- Codes: any text; blank and repeated ones are refused. A custom section needs a row, a room an item.
- A section saved as custom cannot show what it would inherit until the reset is saved: the API sends only
  the effective values and the platform default.

Saving has not been tried against dev (only the two `GET`s).
