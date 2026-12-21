# Owner Statement Generation: Preview, Monthly Run, Review by Exception

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.3 | 2026-12-06 | Owner contact details are partially masked on owner-facing documents (section 7). |
| 0.2 | 2026-11-23 | After review on the screens: generate for chosen owners; estimated figures in the month list; the preview shows the statement template, View PDF in place (no Print); amending (decision 8). |
| 0.1 | 2026-11-23 | Design agreed from the mockup (owner statements canvas): preview any period without saving; every active owner listed per month in Finance › Statements › Owners; scheduled monthly generation with review by exception; manual sending; a Statements tab on owner details; finance access. Tracker for the single implementation branch `feat/owner-statement-generation`. |

## 1. Why

Finance › Statements › Owners lists only statements that were already saved, and nothing in the
live UI saves one: generation is reachable only from a page outside the sidebar
(`/financial/statements`) and from the owner details "View Statements" page, which fails
("Cannot read properties of null (reading 'filter')"). The old generator's "preview" saves a real
statement, its download calls a function that does not exist, and its bulk mode loops in the
browser. Sending a statement (`DeliverStatement`) records a delivery but emails nothing: delivery
was never built.

The backend has the hard parts: the canonical aggregator (`OwnerStatementAggregator`, any
start–end period), per-owner generation (`POST /owners/:id/statements`), the review flow
(open-review, refresh, defer/annotate lines, finalize, mark-sent, discard, reopen), the monthly
run for all active owners (`GenerateScheduledStatements`, skips owners that already have one),
the schedule setting (`statements.owner.generation_schedule`, default day 28), and a non-saving
HTML render (`PreviewDocumentHTML`).

## 2. Decisions

1. **Preview any period, nothing saved.** Staff pick an owner and a start–end period (shortcuts:
   this month, last month, year to date). The preview is computed from the ledger when opened. It
   can be printed, downloaded as PDF, or emailed to the owner as PDF. A preview PDF carries a
   PREVIEW mark and no statement number. "Save as <month> statement" turns a month preview into
   the numbered statement.
2. **Finance › Statements › Owners shows every active owner for the chosen month**, not only
   owners with a saved statement. Owners without one show the would-be figures (computed, not
   saved) with Preview and Generate. Saved statements show their status and next action.
3. **Monthly statements are generated on the schedule** for the current month (setting in
   Settings › Configuration › Payouts & statements), and staff can generate for all owners on
   demand. Owners that already have a statement for the month are skipped.
4. **Review by exception.** Each generated statement is checked against review rules. One that
   trips no rule is finalized as **Ready to send**; one that trips a rule stays **Needs review**,
   with the reason shown. Rules (agency setting, defaults in brackets): the owner owes the agency
   [on]; net due differs from last month by more than N % [on, 30 %]; lines are held for review or
   an advance or manual adjustment falls in the period [on]; no rent collected [off]; always [off].
   Approving a reviewed statement finalizes it (Ready to send).
5. **Sending is manual**: send all ready statements in one action, or one at a time. Sending
   emails the PDF to the owner (real delivery, replacing the stub) and marks the statement sent.
6. **Owner details gets a Statements tab** (preview + saved statements), replacing the broken
   `/owners/:id/statements` page. The old generator page and its components are removed and their
   links point to the new screens.
7. **Access: `agency_financials:view`** for preview, generation and sending. Agency admins (and
   agency owners) pass today through their `*` wildcard permission; that temporary access ends when
   `agency_admin` is narrowed (backlog: "RBAC: narrow `agency_admin` to administrative activities").
8. **Amending.** Figures come from the ledger, so a correction is made at the source (expense,
   payment, owner adjustment) and the statement is brought back in line. In review: Refresh from
   ledger, defer or annotate lines. Ready to send (not sent): **Back to review**, then the same.
   Sent: **Amend** with a reason. The sent statement is locked (superseded) as the record of what
   the owner received, and a corrected revision for the same period (new number, linked to it)
   waits for review; its PDF carries the revision header. Reopening a sent statement in place is
   not offered: it would change what the owner already has without a record.

## 3. Plan and progress (one branch, one PR)

| # | Increment | Status |
|---|-----------|--------|
| 1 | Backend preview: aggregator data for any start–end period; staff preview (JSON) and preview PDF (PREVIEW mark, no number, nothing stored) | Done: `GET /owners/:id/statements/preview` and `/preview/pdf` (`?start=&end=` as YYYY-MM-DD, `&lang=`); the statement PDF now uses the agency attribution mode like the saved statement; statement routes gated on `agency_financials:view` |
| 2 | Real delivery: email the statement PDF to the owner (new `owner_statement` email template, en/fr); send a preview PDF | Done: `POST .../:statement_id/send` emails the PDF (attached) in the agency language and marks a finalized statement sent (drafts refused: `STATEMENT_NOT_FINALIZED`; resend allowed); `POST /owners/:id/statements/preview/emails` emails a preview |
| 3 | Month overview: every active owner for a month with statement status or would-be figures; generate for all owners on the server; send all ready | Done (backend): `GET /owners/statements?period=`, `POST /owners/statements`, `POST /owners/statements/deliveries`. A discarded or superseded statement no longer blocks regenerating the month. Would-be figures are not computed in the list (one calculation per owner is too slow for 100+ owners); the row offers Preview instead |
| 4 | Review rules: agency setting + evaluation at generation; Needs review (with reasons) vs Ready to send; approve | Done (backend): setting `statements.owner.review_rules`; every generated statement (monthly run, generate all, one owner) is opened for review, then finalized when no rule trips, else held with `metadata.review_reasons`; approve = finalize. A check that cannot be read counts as a reason |
| 5 | Frontend: Finance › Statements › Owners; preview screen; owner details Statements tab; Payouts & statements review rules | Done: `OwnerStatementsMonth` (Owners tab), `OwnerStatementPreview` + `/owners/:id/statements/preview`, `OwnerStatementsTab` (owner details `?tab=statements`), `ConfigOwnerReviewRulesPanel`; `/owners/:id/statements` redirects to the tab; en/fr `ownerStatements.json` |
| 6 | Remove the old generator page, components and links | Done: `StatementsView`, `OwnerStatementsView` and both `StatementGenerator` components deleted; `financial-statements`, `owner-statements` and `owner-payment-history` routes redirect (an `ownerId` opens that owner's Statements tab); the broken Financial Manager link fixed |

## 7. Masked owner contact details on documents

Decision of 2026-12-06 (product owner): on documents addressed to owners, the owner's phone and email
are always partly hidden. The owner code stays in full; the owner name is already left off the statement.

- Phone: the country code and the last 4 digits stay, the other digits become "•", spacing kept
  (pairs when the number has none): `+2250708626631` and `+225 07 08 62 66 31` print
  `+225 •• •• •• 66 31`. A number without a country code keeps its last 4 digits; fewer than 5 digits are
  hidden entirely.
- Email: first letter of the local part and of the domain name, then the suffix:
  `koualyna@yahoo.fr` prints `k•••@y•••.fr`, `x@mail.co.uk` prints `x•••@m•••.co.uk`. An invalid address prints nothing.

Where: the helper `MaskPhone` / `MaskEmail` (`internal/shared/domain/contact_mask.go`) is applied where the
statement data is assembled (`OwnerStatementAssembler`, which feeds the monthly statement, the preview, the
owner account statement and any other period, annual included, since there is no separate annual assembler), replacing `data.owner.phone` and `data.owner.email`
in place. The real values never reach the PDF or HTML, and uploaded templates need no change. Screens and
API responses are not masked (agency staff see full details), nor are renter documents. The statement email
body carries neither phone nor email. An agency option to show the full details is tracked in the backlog.
