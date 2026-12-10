# Prospect sources and visits

## Revision History

| Version | Date | Change |
|---------|------|--------|
| 0.1 | 2026-12-06 | Initial proposal, agreed with the product owner: every prospect records its source (direct, or the sales team with an optional outside partner); a partner's prospect can be created without contact details; visits are their own records with a report; partners take part without platform access. |

> **Status: AGREED, not started.** Part of the agency workflows wave. Revises the earlier
> prospect-to-renter documents in this folder, which assumed every prospect contacts the agency directly.

## 1. Problem

The current flow assumes the agency knows every prospect and talks to them directly. In practice
prospects arrive two ways:

- **Direct:** the prospect sees an ad, a sign or a QR code, or gets the agency's details, and contacts
  the agency.
- **Through the sales team:** the agency's own sales staff work their network of outside partners
  (independent agents, contacts). The partner brings and accompanies the prospect, and may withhold the
  prospect's contact details to protect their commission. Partners have no platform access.

The agency pays the partner's commission, so it must know where each lead came from. Whatever the source,
**visits must be scheduled and recorded**, and a **report** must show whether the prospect wants to go
ahead.

Today, visits are a status (`visiting`) and calendar events, with no outcome; the list cannot filter the
later stages; approving a proforma that differs from the default sends the user to My Work and does not
return; and there are two ways to turn a prospect into a renter.

## 2. Model

### 2.1 Source

Every prospect has a source:

| Field | Values |
|-------|--------|
| `source_type` | `direct` \| `sales_team` |
| `channel` (direct) | ad, sign, QR code, walk-in, phone, website, referral, other |
| `sales_staff_id` (sales team) | The staff member (a platform user) who brought the lead. |
| `partner_id` (sales team, optional) | The outside partner, if any. |
| `source_registered_at` | When the source was recorded. This settles who gets the commission. |

### 2.2 Partners

A **partner** is a contact record, not a user: name, phone, type (independent agent, other), the sales
staff member who works with them, and notes. Partners never log in. The commission owed to a partner is
computed by the agency from converted prospects (rate and rules in the commission settings).

### 2.3 Withheld contact details

A prospect brought by a partner can be created **without a name or phone**: it is shown as
"Prospect of {partner} #n". Identity becomes **required at application**, since the lease needs it.

### 2.4 Visits

A visit is its own record, and a prospect can have several:

| Field | Content |
|-------|---------|
| Units | One or more units visited. |
| When | Planned date and time. |
| Led by | Agency staff, or the partner. |
| Status | planned \| done \| cancelled \| no_show |
| Report | Interest (interested \| undecided \| not_interested), reasons, price discussed, next step, follow-up date. |

Visits appear in the agency calendar.

### 2.5 Partners without access

1. **Staff record for them** (first increment): the sales staff enter what the partner reports by phone or
   WhatsApp.
2. **No-login link** (later increment): a single-use, time-limited link sent by SMS or WhatsApp lets the
   partner confirm a planned visit and fill in its report. Same link mechanism as the maintenance supplier
   link and the mobile money payment links.

## 3. Stages

lead → visit_planned → visited → interested → application → vetting → approved → lease → payment →
handover → renter, plus not_interested, rejected, closed.

Mapping from today's statuses: prospect → lead; visiting → visit_planned / visited (derived from visits);
applicant → application; in_vetting → vetting; lease_created → lease; payment_received → payment;
pre_delivery / delivering / keys_handed_over → handover (sub-steps kept).

## 4. Screens

- **Prospects list:** filter by every stage, by source, by sales staff and by partner; a **pipeline board**
  view by stage.
- **Prospect detail:** source block; visits with their reports; "Plan a visit" and "Record visit report";
  a decision after a visit (move to application, or close as not interested).
- **Proforma approval inside the prospect:** the approver sees and approves from the prospect page; My Work
  links to it and returns there.
- **One conversion path:** the lease wizard's approved-prospect mode; the separate "Convert to renter"
  modal is removed.

## 5. Reports

- **Per prospect:** visits, outcomes, decision.
- **Per partner and per sales staff:** leads, visits, interest, conversions, commission due.
- **Per unit:** visits and interest, to see which units attract interest but don't convert.

## 6. Increments

1. Source fields, partners, withheld contact details, list filters by source and every stage.
2. Visits with reports, calendar, decision after visit; pipeline board.
3. Proforma approval inside the prospect; single conversion path.
4. Reports per partner, sales staff and unit; partner commission due.
5. Partner no-login link.

## 7. Open points

- Commission rules for partners (flat amount or percentage of the first rent or of the agency
  commission) — to settle with the commission settings.
- How long a partner's claim on a prospect lasts if the prospect later contacts the agency directly.
