# Move-ins / Move-outs: plan

Status: Phases 1 and 2 built (2026-12-29).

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
