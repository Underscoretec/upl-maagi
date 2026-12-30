# Move-out settlement (Phase 6): plan

Status: built (2026-12-30), tested with a mocked API only. Part of [MOVE_EVENTS_PLAN.md](MOVE_EVENTS_PLAN.md).

The final account of a move-out (solde de tout compte): the deposit held, less what is charged to the renter.

## Sources

- Old app: `maagi-ui/src/features/operations/components/MoveSettlementPanel.vue` and its test.
- API docs: `/move-events/{id}/settlement`, `/finalize`, `/lines/{lineId}/repair`, `/move-events/charge-schedule`,
  `/documents/generate`.
- Dev, GET only: `/move-events` now answers 200 (it was 403 earlier). There is no move-out, so no settlement
  has been seen.

## Old flow

A section of the handover panel, shown for every move-out, `move:manage`.

1. `GET settlement` (the saved one, or an unsaved draft with the deposit and what is outstanding) and
   `GET charge-schedule`.
2. Deposit, with a warning when the owner holds it.
3. Editable lines: section, label, amount. "Add charge", or "Add standard charge" from the schedule. New lines are
   restoration works.
4. Resources, expenses, balance, and whether it is a refund, owed by the renter, or settled.
5. Save (`PUT`, replaces all lines). Finalize (asks first; then read-only). Both only once; finalize only after a save.
6. "Create repair" on a saved restoration line.
7. "Generate statement": `POST /documents/generate`, `move_out_settlement`, `move_settlement:{moveEventId}`.

## API

All calls are documented. `deposit_custody` (owner-held warning) is used by the old app but is not in the schema.
`PUT` also takes `notes`, `refund_deadline` and `exit_inspection_ref`, which the old page neither shows nor sends.

## Weak points of the old page, to fix

| Problem                                                                                 | In v2                                    |
| --------------------------------------------------------------------------------------- | ---------------------------------------- |
| Save sends no `id`, `work_order_id` or `evidence_file_id`, so a repair link can be lost | send them back                           |
| Save sends no notes, deadline or reference, so it may clear them                        | send back what the server holds          |
| Finalize and statement use the saved version, ignoring unsaved edits                    | disabled while there are unsaved edits   |
| Lines without a label or amount are dropped silently                                    | shown as errors                          |
| A failed charge schedule is hidden                                                      | a short note; the settlement still works |
| Finalized lines can still be offered for editing controls                               | everything read-only when finalized      |

## Steps

| #   | Content                                                                     |
| --- | --------------------------------------------------------------------------- |
| 6.1 | API, types, form schema (zod), totals, with tests                           |
| 6.2 | Section in the panel: draft, deposit, lines, standard charges, totals, save |
| 6.3 | Finalize (confirmation, owner-held wording), read-only afterwards           |
| 6.4 | Repair work order and statement PDF                                         |
| 6.5 | English and French, docs, all checks                                        |

## Edge cases

Loading; load error with retry; 403; 409 (no move-out, or already finalized: reload); 503 on repair; draft not yet
saved; no deposit; negative balance; currency without decimals; very large amounts; double press; unsaved edits on
close; a lost answer after save or finalize (reload before retrying); PDF still being prepared.

## Testing

Unit tests with a mocked API. A real settlement needs a move-out on dev, which would create data; not approved.

## Decisions (2026-12-30)

- Shown for every move-out, whatever its status, as the old page does.
- A line's amount must be above zero.
- Add three optional fields the old page did not have: notes, refund deadline, inspection reference.

## As built

- `features/moves/settlement.ts`, `components/SettlementSection.vue` and `SettlementForm.vue`; shown in `MovePanel.vue`.
- A standard charge in another currency is added with an empty amount, as decided for Configure charges.
- Totals are shown as "—" when the lines are not all in the deposit's currency.
- Create repair is offered only with no unsaved edits, because the answer replaces the form.
- Tests: `src/__tests__/moveSettlement.spec.ts`.
- Not verified against the real API: no move-out exists on dev. `POST /documents/generate` sends the app's
  `language` (the old page sent none) and no `data`, which the API docs also list as required.
