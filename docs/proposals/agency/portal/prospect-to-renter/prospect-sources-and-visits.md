# Prospect sources, visits and the path to renter

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal, agreed with the product owner: every prospect records its source (direct, or the sales team with an optional outside partner); a partner's prospect can be created without contact details; visits are their own records with a report; partners take part without platform access. |
| 0.2 | 2026-12-07 | Folds in the product owner's onboarding and intermediary design: joint and group visits, report provenance and revisions, identity states with duplicate search, partner commission as an agency payable, My Work tasks, acceptance criteria. Defines the whole flow from first contact to renter, with the gates the backend enforces, and lists today's gaps the flow closes. Keeps the prospect as the single record (no separate "opportunity"), keeps today's status values, and follows the API convention (PATCH with an action). |
| 0.3 | 2026-12-07 | Open points decided by the product owner: commission payable when the lease is signed and the first payment cleared, amount agreed separately with each partner; partner claim duration is an agency setting; no visit required before an application; application documents come from a country-pack checklist. |

> **Status: AGREED (v0.3), not started.** Part of the agency workflows wave. Revises the
> earlier prospect-to-renter documents in this folder, which assumed every prospect contacts the agency
> directly.

## 1. Problem

The current flow assumes the agency knows every prospect and talks to them directly. In practice
prospects arrive two ways:

- **Direct:** the prospect sees an ad, a sign or a QR code, or gets the agency's details, and contacts
  the agency.
- **Through the sales team:** the agency's own sales staff work their network of outside partners
  (independent agents, contacts; FR *apporteurs d'affaires*). The partner brings and accompanies the
  prospect, and may withhold the prospect's contact details to protect their commission. Partners have no
  platform access.

The agency pays the partner's commission, so it must know where each lead came from. Whatever the source,
**visits must be scheduled and recorded**, and a **report** must show whether the prospect wants to go
ahead.

### 1.1 Gaps in today's flow

| Area | Today |
|------|-------|
| Visits | A status (`visiting`) plus a calendar event of type "viewing" whose title holds the prospect's name; the event has no link to the prospect, and no outcome is recorded. |
| Source | `source` is a free value; `source_details` and `referrer_id` exist in the model but no screen or report uses them. No partner commission anywhere. |
| Application | The required fields (date of birth, employment status, one reference) are checked on one path but skipped on the generic transition path; required documents (identity, income proof) are never checked. |
| Vetting | Manual (start vetting, then approve). The automated scoring model exists but is not connected. |
| Permissions | Status changes have no permission check; only the proforma decision is gated (`leases:approve_terms`). |
| Proforma | Approving a proforma that differs from the defaults sends the approver to My Work and does not return to the prospect. |
| Conversion | Two paths: the lease wizard (creates the lease and an upcoming renter) and a separate "Convert to renter" modal (does not create a lease). The generic transition path passes the prospect id where a renter id is expected. |
| First payment | The status moves to `payment_received` when the payment window closes; the backend does not check that a payment exists, covers the amount, or has cleared. |
| Handover | Pre-delivery, delivery and keys are status steps only; no move-in inspection is linked. |
| Closing | "Closed" exists as a status but no screen offers it, and the backend has no action for it. |
| List | Filters by status and source only; no pipeline view. |

## 2. Rules

Confirmed with the product owner:

| Id | Rule |
|----|------|
| BR-01 | Agency staff and partners may conduct visits on their own or together. |
| BR-02 | The prospect's identity must be disclosed before the application starts. |
| BR-03 | The agency pays partner commissions, from its own funds, never from owner funds or renter deposits. |
| BR-04 | Partners are contacts, not platform users. |
| BR-05 | Every visit is scheduled and recorded; every completed visit has a report. |
| BR-06 | A partner commission becomes payable when the lease is signed **and** the first payment has cleared. |
| BR-07 | The commission amount is agreed separately between the agency and each partner; the platform records it, it does not calculate it. |
| BR-08 | How long a partner's claim on a prospect lasts is an agency setting. Conflicts are reviewed by hand. |
| BR-09 | A visit is not required before an application. |
| BR-10 | The documents an application needs come from a checklist in the country pack, which the agency uses as is or adjusts. |

Also in this design: reports entered by staff are accepted as entered; reports a partner submits through a
link (later increment) are reviewed before they count.

## 3. Vocabulary

| English (screens) | French (screens) | Meaning |
|-------------------|------------------|---------|
| Prospect | Prospect | A potential renter, identified or not yet identified. |
| Partner | Apporteur d'affaires | An outside person who brings prospects; no platform access. |
| Visit | Visite | A scheduled or recorded viewing of one unit. |
| Visit report | Compte rendu de visite | What happened at a visit and how interested each prospect is. |
| Lead source | Origine du prospect | Direct (with channel) or sales team (with staff member and optional partner). |
| Application | Dossier de candidature | The formal application; needs the disclosed identity. |
| Partner commission | Commission d'apport | What the agency owes a partner for a converted prospect. |

A sales staff member who brings a lead is the source, not a partner. Who brought the lead, who leads the
visit, who writes the report and who earns a commission are separate facts and are recorded separately.

## 4. The flow, end to end

```mermaid
flowchart TD
  A[Direct contact: ad, sign, QR code, phone, walk-in] --> C[Register prospect with source]
  B[Sales team, with or without a partner, identity may be withheld] --> C
  C --> D[Plan visit: unit, time, who leads it]
  D --> E{Visit outcome}
  E -->|Cancelled or no-show| F[Reason recorded, reschedule or close]
  F --> D
  E -->|Done| G[Visit report per prospect]
  G --> H{Interest}
  H -->|Not interested| I[Close, or plan a visit of another unit]
  H -->|Undecided or unknown| J[Follow-up task with a date]
  J --> D
  H -->|Interested| K{Identity disclosed?}
  K -->|No| L[Ask the partner for the identity, duplicate search]
  L --> K
  K -->|Yes| M[Application]
  M --> N[Vetting and approval]
  N --> O[Proforma, approval if terms differ]
  O --> P[Lease created, renter profile upcoming]
  P --> Q[First payment received and cleared]
  Q --> R[Move-in inspection and keys]
  R --> S[Renter, lease active]
  Q --> T[Partner commission becomes payable]
  T --> U[Approved and paid from the Payment Center]
```

### 4.1 Steps

Each step lists who does it, what is recorded, what must be true to move on (enforced by the backend), and
the My Work task it creates.

| # | Step | Who | Recorded | Gate to the next step | My Work |
|---|------|-----|----------|-----------------------|---------|
| 1 | Register prospect | Sales staff, front desk | Source (§5.1), identity status, units of interest, budget, desired move-in date. For a partner's prospect: partner, partner's own reference if any. | A source is required. Direct prospects need a name and one contact (phone or email); withheld identity needs none. Duplicate search on phone and email before saving. | — |
| 2 | Plan visit | Sales staff | Unit, date and time (agency time zone), duration, meeting point, who leads it (staff, partner, both), prospects attending. | Unit available, or the user overrides with a reason; at least one leader; "both" needs a staff member and a partner. | "Confirm visit" if not confirmed 24 h before; reminder to the leader 24 h before. |
| 3 | Visit happens | Leader | Status: confirmed, done, cancelled, no-show; actual time. Rescheduling keeps the previous time in the visit's history. | Cancelled and no-show need a reason. | "Report due" the next business day after a done visit. |
| 4 | Visit report | Leader, or staff on the partner's behalf | Per prospect: interest (interested, undecided, not interested, unknown), reasons (price, location, condition, size, amenities, other), price discussed, next step, follow-up date. Who reported, through which channel (in person, phone, WhatsApp), who typed it in. Internal notes kept apart from notes that may be shared. | Undecided needs a follow-up date. Corrections create a new revision; earlier revisions stay. | "Follow up" on the follow-up date. |
| 5 | Decision | Sales staff | Interested: move on. Not interested: close (reason) or plan another unit. Undecided or unknown: keep following up. | An interested prospect with withheld identity cannot start an application. | "Get identity" for interested prospects whose identity is withheld. |
| 6 | Identity disclosed | Sales staff | Name, title, phone, email, and who disclosed it and when. Duplicate search on phone and email; a match is linked by a person, never merged on the name alone (renters may share a phone). The source and partner stay as recorded. | Identity complete (§7). | — |
| 7 | Application | Sales staff | Date of birth, employment status, one reference, and the documents on the application checklist (§5.6), ticked as received. Credit-check consent. | All required fields and documents present, on every path. | "Start vetting". |
| 8 | Vetting | Leasing manager | A checklist per agency (identity checked, income checked, references called, guarantor if needed), with a note per item. Automated scoring is a later step. | Every required item ticked, or the approver overrides with a reason. | "Approve or reject". |
| 9 | Approval | Holder of `prospects:approve` | Decision and reason. Rejection is final for this application; the prospect can be reopened later. | — | "Prepare proforma". |
| 10 | Proforma | Sales staff | Terms (rent, deposit, fees, commission), issued to the prospect, valid 15 days by default. When the prospect accepts terms that differ from the agency defaults, approval by a holder of `leases:approve_terms`, from the prospect page; after the decision the approver returns to where they came from. | Proforma agreed. | "Approve terms" for approvers; "Proforma expires soon" 3 days before expiry. |
| 11 | Lease created | Sales staff | Through the lease wizard only (the separate "Convert to renter" modal is removed): the agreed draft lease becomes the lease, the renter profile is created as upcoming (title copied from the prospect), the first invoice and the lease agreement are generated. | Lease exists for this prospect. | "Collect first payment". |
| 12 | First payment | Cashier, finance | The first invoice settled through the normal payment recording. | The first invoice is fully paid **and** cleared (mobile money confirmed, cheque cleared). The status changes on that event, not when the payment window closes. | "Plan move-in". |
| 13 | Handover | Property staff | Move-in inspection using the agency's move-in template (rooms, meters, photos, signatures), then keys handed over. | Inspection signed; keys recorded. | "Hand over keys" once the inspection is signed. |
| 14 | Renter | System | The prospect becomes a renter when the lease is activated; the renter profile becomes active. | — | — |
| 15 | Partner commission | Finance | For a partner's prospect: the amount agreed with the partner, created once, waiting for approval. | Lease signed and first payment cleared. | "Approve partner commission" for finance. |

Steps 2–5 can repeat (several visits, several units). Steps 2–5 are optional: a visit is not required
before an application. Closing is possible at any step before step 11 (reason required) and from the
prospect page; a closed or rejected prospect can be reopened with a reason.

## 5. Model

### 5.1 Lead source

| Field | Values |
|-------|--------|
| `source_type` | `direct` \| `sales_team` \| `unknown` (for prospects created before this change) |
| `channel` (direct) | ad, sign, qr_code, walk_in, phone, website, referral, other |
| `sales_staff_id` (sales team) | The staff member (a platform user) who brought the lead. |
| `partner_id` (sales team, optional) | The partner, if any. |
| `partner_reference` | The partner's own reference for the prospect, if they give one. |
| `source_registered_at` | When the source was recorded. Settles who brought the lead first. |

The source never changes silently: a change needs a reason and is kept in the prospect's history. Existing
prospects keep their `source` value mapped to a channel where it matches, else `unknown`.

### 5.2 Identity

`identity_status`: `withheld` (nothing known), `partial` (a first name or alias), `disclosed` (the fields
required for an application), `verified` (documents checked during vetting).

A prospect with withheld identity is shown by reference: "Prospect of {partner} · P-0042". No placeholder
names or phone numbers are stored. Disclosure records when, by whom and from which source.

**Why no separate "opportunity" record:** the prospect already carries the whole path to handover and its
units of interest. A second record above it would mean reworking every later step. Interest in each unit
comes from visits and their reports. If agencies later need one person pursuing several units as separate
deals, the opportunity record can be added then.

### 5.3 Partners

A contact record: name, phone, type (independent agent, company, other), the sales staff member who works
with them, payout details (mobile money or bank, for commission), status (active, inactive), notes, and
the commission amount agreed with them (§9). Partners never log in. An inactive partner gets no new prospects or visits; their
past prospects and commissions stay.

### 5.4 Visits

| Record | Fields |
|--------|--------|
| Visit | Unit, planned start and end, time zone, meeting point, status (planned, confirmed, done, cancelled, no_show), reason for cancel or no-show, previous times (rescheduling), calendar event link. |
| Visit prospect | Visit, prospect, attended (yes/no). One visit can have several prospects (group visit). |
| Visit leader | Visit, staff user or partner, role (leads, accompanies). |
| Visit report | Visit, revision number, reported by (staff user or partner), channel, typed in by, submitted at, status (draft, submitted, accepted, superseded). |
| Visit outcome | Report, prospect, interest, reasons, price discussed, next step, follow-up date, shared notes, internal notes. |

A visit covers one unit. A tour of several units is several visits on the same day. The calendar event
links back to the visit (today it holds only the prospect's name in its title).

### 5.5 Statuses

Today's status values stay; no rename. Visits, identity and interest are separate dimensions instead of
more statuses.

| Prospect status | Meaning in this flow |
|-----------------|----------------------|
| `prospect` | Registered, no visit planned yet. |
| `visiting` | At least one visit planned or done, not yet applied. Set when the first visit is planned. |
| `applicant`, `in_vetting`, `approved`, `rejected` | Steps 7–9. |
| `lease_created`, `payment_received` | Steps 11–12. |
| `pre_delivery`, `delivering`, `keys_handed_over` | Step 13 (inspection planned, inspection in progress, keys handed over). |
| `renter`, `former_renter`, `closed` | Step 14; ended; closed without a lease. |

The pipeline board groups them into columns: New, Visiting, Interested (visiting with an interested
outcome), Application, Vetting, Approved, Lease, Payment, Handover, plus Closed and Rejected off the board.

### 5.6 Application checklist

The country pack lists the documents an application may need, per applicant type (individual, company),
each with an EN/FR label and whether it is required by default. The agency uses the list as is, or turns
items on or off and marks them required or optional in its settings. The application screen shows it as a
checklist; the backend refuses the application while a required item is missing.

Draft for Côte d'Ivoire, to validate with the agencies:

| Individual | Company |
|------------|---------|
| National identity card (CNI) or passport | Trade register extract (RCCM) |
| Recent payslips, or proof of income | Tax identification (compte contribuable) |
| Employment certificate or contract | Articles of association |
| Proof of current address | Identity document of the representative |
| Guarantor's identity document and proof of income (if a guarantor is required) | Power of attorney of the representative |

## 6. Screens

**Prospects** keeps its place in the menu and gets tabs: **Pipeline | Visits | Applications | Partners**.
My Work shows the tasks; the tabs do not repeat them.

- **Pipeline:** list or board. Filters: status, source type, channel, sales staff, partner, unit, identity
  status, has follow-up due. Counts per column.
- **Visits:** today and upcoming first, then reports due. Counters at the top: Upcoming, Reports due,
  Follow-ups due (each a filter). Calendar view (day, week). Filters: date, unit, leader, partner, status,
  report status. Works on a phone: the person leading the visit opens it, marks it done and fills the
  report on the spot.
- **Plan a visit:** one form, prefilled from the prospect when opened there: prospect(s), unit (with
  availability), date and time, duration, meeting point, who leads it, a confirmation message to copy for
  WhatsApp or SMS (nothing is sent automatically until a messaging integration exists).
- **Visit report:** attendance per prospect, then per prospect the interest, reasons, next step and
  follow-up date; who reported and how. Printable FR/EN report from the accepted revision, without contact
  details or internal notes.
- **Prospect detail:** source block (with partner and reference), identity status with "Record identity"
  (duplicate search first), visits with their reports, the application readiness checklist (what is
  missing and why the Application button is disabled), the proforma with approval in place, documents,
  history, and Close.
- **Partners:** list and detail: contact, agreed arrangement, prospects brought, visits, conversions, commission due
  and paid. No invitation to log in. Commission figures only for finance roles.

## 7. Gates enforced by the backend

| Action | Refused unless | Error code |
|--------|----------------|------------|
| Create prospect | Source given; direct prospects have a name and a phone or email. | `prospect_source_required`, `prospect_contact_required` |
| Plan visit | Unit given, a leader given, "both" has staff and partner. | `visit_leader_required` |
| Save report | Undecided has a follow-up date. | `visit_follow_up_required` |
| Submit application | Identity disclosed; required fields and documents present. Same check on every path. | `prospect_identity_required`, `application_incomplete` |
| Approve | Vetting checklist complete or overridden with a reason; permission `prospects:approve`. | `vetting_incomplete` |
| Create lease | Proforma agreed (and approved when terms differ). | `proforma_not_agreed` |
| First payment status | First invoice paid in full and cleared. Set by the payment event, not by the screen. | `first_payment_not_cleared` |
| Hand over keys | Move-in inspection signed. | `move_in_inspection_required` |
| Close | Reason given; not possible once the lease exists (end the lease instead). | `close_reason_required` |

Codes are returned by the backend and translated on screen.

## 8. My Work and reminders

| Task | For | Due | Cleared when |
|------|-----|-----|--------------|
| Confirm visit | Visit leader (staff) | 24 h before | Visit confirmed, cancelled or rescheduled |
| Report due | Visit leader, or the partner's sales staff | Next business day after the visit | Report submitted |
| Follow up | Sales staff | Follow-up date | New visit planned, report updated, or prospect closed |
| Get identity | Sales staff of the partner's prospect | 2 business days after "interested" | Identity disclosed |
| Start vetting, Approve or reject | Leasing manager | 2 business days | Step done |
| Approve terms | Holders of `leases:approve_terms` | 1 business day | Decision made |
| Collect first payment | Cashier | Lease start date | First payment cleared |
| Plan move-in, Hand over keys | Property staff | Before lease start | Step done |
| Approve partner commission | Finance | When payable | Approved or rejected |

Tasks are created and removed by events, never duplicated (one task per visit, prospect or commission).
Rescheduling a visit replaces its reminders. Withheld prospects are never contacted directly.

## 9. Partner commission

- **Amount agreed separately:** the agency and each partner agree the commission between themselves. The
  platform does not calculate it. The partner record keeps the agreed arrangement as a note and an
  optional default amount; each commission is created with that default (or empty) and the agency enters
  or confirms the amount before approval. A changed amount keeps the earlier value and who changed it.
- **Claim:** recorded when the prospect is registered with that partner (`source_registered_at`). It lasts
  as long as the agency's setting says (`prospects.partner_claim_days`; empty means no limit). If a
  second partner, or the prospect directly, claims the same person after the identity is disclosed, both
  claims are kept and flagged for a manager's decision; no automatic first-come rule.
- **When payable:** lease signed and first payment cleared. Created once per prospect and partner, even if
  the events arrive twice or out of order.
- **Approval and payment:** finance approves; the amount appears in the Payment Center as a **partner
  payable** and is paid like other payables (mobile money or bank). Recorded as an agency expense, kept apart
  from agency fees, owner funds and supplier costs. Owner funds and renter deposits are never touched.
- **Reversal:** if the lease is cancelled or the first payment bounces before the commission is paid, the
  commission is cancelled; after payment, a recovery is recorded (agency decision per case).
- Tax withholding on commissions follows the country's rules; to confirm with the agency's accountant.

## 10. Reports

- **Per prospect:** visits, outcomes, decision, time to each step.
- **Per partner and per sales staff:** prospects, visits, interest rate, applications, leases, commission
  due and paid.
- **Per unit:** visits, interest, reasons for no interest; units that attract visits but no leases.
- **Funnel by source:** registered → visited → interested → applied → approved → lease → renter, with
  no-show and report completion rates. Visits and prospects are counted separately (group visits, repeat
  visits).

Contact details are left out of exports.

## 11. Permissions

| Permission | Granted to (defaults) | Allows |
|------------|-----------------------|--------|
| `prospects:read`, `prospects:write` | Sales and leasing roles | View, register, edit, close. Existing. |
| `viewings:schedule` | Sales and leasing roles | Plan, reschedule, cancel visits; record reports. Existing. |
| `prospects:approve` (new) | Leasing manager, agency owner | Approve or reject an application; override the vetting checklist. |
| `leases:approve_terms` | As today | Approve proforma terms that differ from the defaults. |
| `partners:manage` (new) | Sales manager, agency owner | Create and edit partners and their agreed arrangement. |
| `partner_commissions:approve` (new) | Finance manager, agency owner | Approve partner commissions. |

Every status change route checks its permission (today none do).

## 12. API

Reuse first, following the API convention (no verbs in paths; PATCH with an `action` for state changes):

| Method and path | Purpose |
|-----------------|---------|
| `POST /prospects` | Register (source and identity status in the body). Existing, extended. |
| `PATCH /prospects/{id}` `{action}` | Existing actions plus `disclose_identity`, `close`, `reopen`. The deprecated POST verbs and the `/transition` alias are retired once the screens move. |
| `GET /prospects?source_type=&partner_id=&sales_staff_id=&identity_status=&status=` | Pipeline filters. |
| `POST /visits`, `GET /visits`, `GET /visits/{id}` | Plan and list visits (with prospects and leaders). |
| `PATCH /visits/{id}` `{action: confirm, reschedule, cancel, mark_done, mark_no_show}` | Visit state changes. |
| `POST /visits/{id}/reports`, `GET /visits/{id}/reports` | Report revisions. |
| `PATCH /visits/{id}/reports/{revision}` `{action: accept, return}` | Review (link submissions, later). |
| `POST /partners`, `GET /partners`, `GET /partners/{id}`, `PATCH /partners/{id}` | Partners. |
| `GET /partner-commissions`, `PATCH /partner-commissions/{id}` `{amount}` or `{action: approve, reject}` | Commissions: enter or confirm the agreed amount, then decide; payment goes through the existing disbursement endpoints. |

All responses snake_case; tenant from the authenticated context; creations accept an idempotency key.

## 13. Decisions

All open points were decided by the product owner on 2026-12-07 (BR-06 to BR-10):

- Commission payable when the lease is signed and the first payment has cleared; the amount is agreed
  separately between the agency and the partner.
- Partner claim duration: agency setting.
- No visit required before an application.
- Application documents: a country-pack checklist the agency uses as is or adjusts. The Côte d'Ivoire draft
  in §5.6 is to be validated with the agencies.

## 14. Edge cases

| Case | Behaviour |
|------|-----------|
| Partner withholds everything | Prospect by reference only; visits and reports work; no application until disclosed. |
| Same person brought twice | Both claims kept; flagged after disclosure; manager decides. |
| Group visit | One visit; attendance and interest per prospect. |
| Repeat visit | A new visit for the same prospect. |
| Partner says interested, prospect disagrees later | New report revision; the earlier one stays. |
| Unit let to someone else | Planned visits for it flagged; reschedule to another unit or cancel. |
| Visit happened without being planned | Recorded afterwards with the actual date and a reason. |
| Partner inactive | No new prospects or visits; claims and commissions stay. |
| First payment bounces after "payment received" | Status returns to `lease_created`; commission not payable; task to collect again. |
| Lease cancelled before move-in | Commission cancelled if unpaid; prospect closed with the reason. |
| Another agency's record requested | Refused without saying whether it exists. |

## 15. Acceptance criteria

| Id | Given / when / then |
|----|---------------------|
| AC-01 | Withheld identity / staff plan a visit with a partner / the visit is saved and the prospect shows by reference. |
| AC-02 | "Both" leaders / only a staff member given / refused. |
| AC-03 | Visit marked done / no report / "Report due" appears in My Work the next business day. |
| AC-04 | Group visit / two prospects with different outcomes / each keeps its own outcome. |
| AC-05 | Interested prospect with withheld identity / application requested / refused with `prospect_identity_required`. |
| AC-06 | Identity disclosed, documents present / application submitted / accepted; source and partner unchanged. |
| AC-07 | Application through any path / missing date of birth / refused (no bypass). |
| AC-08 | Same phone as an existing prospect / identity recorded / duplicate shown; no automatic merge. |
| AC-09 | Proforma approved from the prospect page / decision saved / the approver is back on the prospect page. |
| AC-10 | Payment window closed without a payment / status stays `lease_created`. |
| AC-11 | First payment by cheque / not yet cleared / status stays `lease_created`; moves on clearance. |
| AC-12 | Keys requested / inspection not signed / refused with `move_in_inspection_required`. |
| AC-13 | Lease signed and first payment cleared, events delivered twice / one partner commission. |
| AC-14 | Partner commission paid / ledger / agency expense; owner balances unchanged. |
| AC-15 | Visit rescheduled / old reminder time passes / no reminder sent. |
| AC-16 | Report corrected / new revision / earlier revision and its author kept. |
| AC-17 | EN/FR / visit report printed / labels, dates and amounts in the language. |
| AC-18 | User without `prospects:approve` / approve / refused. |

## 16. Increments

1. **Source, partners, identity:** lead source fields, application checklist from the country pack, partners (contacts only), withheld identity and
   disclosure with duplicate search, pipeline filters, Close and Reopen, permission checks on every status
   change, application checks on every path.
2. **Visits:** visits with leaders and group visits, reports with revisions, calendar link, Visits tab,
   My Work tasks and reminders, pipeline board.
3. **Path to renter:** proforma approval on the prospect page with return; one conversion path (lease
   wizard; "Convert to renter" removed); first payment status from the cleared payment; move-in inspection
   before keys; vetting checklist.
4. **Partner commission and reports:** agreed amount per commission, commission payable in the Payment Center, approval,
   reversal; reports per partner, sales staff, unit and source.
5. **Partner links:** single-use, expiring links by SMS or WhatsApp for a partner to confirm a visit and
   submit a report (reviewed before it counts). Opening the link changes nothing; only submitting does.
   Tokens stored hashed, revocable, rate limited, never logged. Same link mechanism as the maintenance
   supplier link and mobile money payment links.

Increment 4 is needed before any agency pays partner commissions through the platform; until then claims are
recorded and shown, not paid.
