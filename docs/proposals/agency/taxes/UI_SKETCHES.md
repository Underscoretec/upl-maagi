# Property Tax Module - UI Sketches

This document provides UI mockups for the Property Tax Module, focusing on the **agency managing taxes on behalf of property owners** (per PRD "Specific case of property taxes" section).

---

## Table of Contents

1. [Tax Management Dashboard](#1-tax-management-dashboard)
2. [Property Tax Records List](#2-property-tax-records-list)
3. [Property Tax Detail View](#3-property-tax-detail-view)
4. [Monthly Payment Data Collection](#4-monthly-payment-data-collection)
5. [Legal Proceedings Tracker](#5-legal-proceedings-tracker)
6. [Amendment Declarations](#6-amendment-declarations)
7. [Tax Reports (via Reporting Module)](#7-tax-reports-via-reporting-module)
8. [Owner Portal Tax View (Secondary)](#8-owner-portal-tax-view-secondary)
9. [Tax Statement Generation (via Documents Module)](#9-tax-statement-generation-via-documents-module)
10. [Property Tax Account Management](#10-property-tax-account-management)

---

## Design Principles

### Agency-Managed Workflow (Primary Focus)

Per the PRD:
> "Most of our owners entrust us with the management of their property taxes. This requires careful monitoring every year to avoid disputes with the tax authorities."

The UI is designed for **agency staff** (accountants, property managers) to:
- Track annual tax notices for each property
- Manage quarterly installment payments (March 15, June 15, Sept 15, Dec 15)
- Monitor arrears and penalties (10% late fee)
- Track legal proceedings (summons, seizures, etc.)
- Generate per-owner/property reports

### Integration with Existing UI Patterns

- **Import**: Uses existing Import UI with new `tax_assessments` entity type
- **Reports**: Uses existing Reports UI with new tax report types
- **Notifications**: Configured via existing notification settings

---

## 1. Tax Management Dashboard

The main tax management view for agency staff to oversee all property taxes.

### Agency Dashboard (AGENCY_DASHBOARD / FINANCIAL_DASHBOARD)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI                                            [🔔] [FR/EN] [Finance Mgr ▼] │
├─────────────────────────────────────────────────────────────────────────────────┤
│  ◀ Dashboard │ Properties │ Owners │ Finances │ TAXES │ Reports │ Settings     │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  PROPERTY TAX MANAGEMENT - 2025                     Year: [2025 ▼] [📥 Import] │
│  ═══════════════════════════════════════════════════════════════════════════════│
│                                                                                 │
│  QUARTERLY PAYMENT STATUS (PRD: March 15, June 15, Sept 15, Dec 15)            │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐  ┌──────────┐│
│  │   Q1 - MAR 15    │  │   Q2 - JUN 15    │  │   Q3 - SEP 15    │  │ Q4-DEC15 ││
│  │                  │  │                  │  │                  │  │          ││
│  │  ✅ 142 paid     │  │  ⚠️ 98 paid      │  │  ⏳ UPCOMING     │  │ ⏳ FUTURE││
│  │  🔴 14 overdue   │  │  🔴 58 pending   │  │  Due in 62 days  │  │          ││
│  │  91% collected   │  │  63% collected   │  │  156 properties  │  │          ││
│  └──────────────────┘  └──────────────────┘  └──────────────────┘  └──────────┘│
│                                                                                 │
│  ┌─────────────────────────────────────────┐  ┌────────────────────────────────┐│
│  │  ANNUAL SUMMARY                         │  │  URGENT ATTENTION REQUIRED     ││
│  │  ───────────────────────────────────────│  │  ──────────────────────────────││
│  │                                         │  │                                ││
│  │  Total Tax Due:      45,230,500 XOF    │  │  🔴 LEGAL PROCEEDINGS (5)      ││
│  │  Total Collected:    32,150,000 XOF    │  │     - 2 Summons pending        ││
│  │  Outstanding:        13,080,500 XOF    │  │     - 1 Opposition to rent     ││
│  │  Previous Arrears:    2,450,000 XOF    │  │     - 2 Closure notices        ││
│  │  Penalties Applied:     890,000 XOF    │  │                                ││
│  │                                         │  │  ⚠️ OVERDUE PAYMENTS (14)     ││
│  │  Collection Rate:            71%       │  │     Total: 4,250,000 XOF       ││
│  │  Properties Tracked:         156       │  │     [View All →]               ││
│  │  Owners Managed:              89       │  │                                ││
│  │                                         │  │  📋 AMENDMENT DEADLINES (3)    ││
│  │  [📊 Generate Yearly Report]           │  │     Q4 declarations due        ││
│  └─────────────────────────────────────────┘  └────────────────────────────────┘│
│                                                                                 │
│  PROPERTIES BY PAYMENT STATUS                                                   │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │ Status      │ Count │ Amount Due    │ Amount Paid   │ Remaining     │ Action│
│  │─────────────┼───────┼───────────────┼───────────────┼───────────────┼───────│
│  │ ✅ Paid     │   89  │  25,450,000   │  25,450,000   │           0   │ View  │
│  │ ⚠️ Partial  │   53  │  15,780,500   │   6,700,000   │   9,080,500   │ View  │
│  │ 🔴 Overdue  │   14  │   4,000,000   │           0   │   4,000,000   │ View  │
│  │ ⚠️ Arrears  │   12  │   2,450,000   │     850,000   │   1,600,000   │ View  │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  QUICK ACTIONS                                                                  │
│  ┌────────────────┐  ┌────────────────┐  ┌────────────────┐  ┌────────────────┐│
│  │  📥 Import     │  │  📊 Generate   │  │  ⚖️ Legal      │  │  📝 Amend-     ││
│  │  Tax Records   │  │  Reports       │  │  Proceedings   │  │  ments         ││
│  └────────────────┘  └────────────────┘  └────────────────┘  └────────────────┘│
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Key Dashboard Metrics (PRD-Aligned)

```
┌────────────────────────────────────────────────────────────────┐
│  PRD METRICS TRACKED                                           │
│  ──────────────────────────────────────────────────────────────│
│  • Amount of taxes invoiced per year per owner per property    │
│  • Amount of annual taxes paid per owner                       │
│  • Amount of penalties paid per year (10% late fee)            │
│  • Taxes by tax center (Centre d'imposition)                   │
│  • Amount of unpaid taxes per year                             │
│  • Arrears carryforward (N-1 → N with 10% penalty)            │
└────────────────────────────────────────────────────────────────┘
```

---

## 2. Property Tax Records List

Main list view for agency staff to manage all tax records.

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  PROPERTY TAX RECORDS - 2025                                                    │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────────┐│
│  │ 🔍 Search properties, owners...  │ Status: [All ▼] │ Tax Center: [All ▼]   ││
│  │ Installment: [Q2 - Jun 15 ▼]     │ Owner: [All ▼]  │ Legal Status: [All ▼] ││
│  └─────────────────────────────────────────────────────────────────────────────┘│
│                                                                                 │
│  Showing Q2 (June 15) status for 156 properties    [📤 Export] [📊 Report]     │
│  ───────────────────────────────────────────────────────────────────────────────│
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │    │ Owner          │ Property        │ Tax Center  │ Annual Tax │ Q2 Status│
│  │    │                │                 │             │            │          │
│  │────┼────────────────┼─────────────────┼─────────────┼────────────┼──────────│
│  │ 1  │ KOUAME Jean    │ Villa Cocody    │ CI Cocody   │ 1,250,000  │ ⚠️ Due   │
│  │    │ NCC: ***6789   │ PRO-00234       │             │            │ 312,500  │
│  │────┼────────────────┼─────────────────┼─────────────┼────────────┼──────────│
│  │ 2  │ TRAORE Marie   │ Apt Plateau     │ CI Plateau  │   890,000  │ ✅ Paid  │
│  │    │ NCC: ***4521   │ PRO-00156       │             │            │ 222,500  │
│  │────┼────────────────┼─────────────────┼─────────────┼────────────┼──────────│
│  │ 3  │ DIALLO Ahmed   │ Duplex Marcory  │ CI Marcory  │   750,000  │ 🔴 Late  │
│  │    │ NCC: ***7892   │ PRO-00089       │             │            │ +18,750* │
│  │    │                │                 │             │            │ ⚖️ Legal │
│  │────┼────────────────┼─────────────────┼─────────────┼────────────┼──────────│
│  │ 4  │ N'GUESSAN Paul │ Studio Adjamé   │ CI Adjamé   │   450,000  │ ✅ Paid  │
│  │    │ NCC: ***3345   │ PRO-00312       │             │            │ 112,500  │
│  │────┼────────────────┼─────────────────┼─────────────┼────────────┼──────────│
│  │ 5  │ BAMBA Fatou    │ Local Treichv.  │ CI Treich.  │   380,000  │ ⚠️ Due   │
│  │    │ NCC: ***9087   │ PRO-00445       │             │            │  95,000  │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  * 10% penalty applied (PRD: penalties of 10% of unpaid amount)                │
│                                                                                 │
│  ◀ Previous  │  Page 1 of 16  │  Next ▶        Showing 1-10 of 156 records     │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Status Legend

```
┌────────────────────────────────────────────────────────────────┐
│  PAYMENT STATUS (Quarterly Installments)                       │
│  ──────────────────────────────────────────────────────────────│
│  ✅ Paid      Installment paid on time                        │
│  ⚠️ Due       Payment due, not yet late                       │
│  🔴 Late      Overdue, 10% penalty applies                    │
│  🔶 Arrears   Previous year balance carried forward           │
│  ⚖️ Legal     Legal proceeding in progress                    │
└────────────────────────────────────────────────────────────────┘
```

---

## 3. Property Tax Detail View

Detailed view for agency staff to manage a single property's tax status.

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  ◀ Back to Tax Records                                                          │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  TAX RECORD - Villa Cocody (2025)               [✏️ Edit] [📊 Report] [⚖️ Legal]│
│  ═══════════════════════════════════════════════════════════════════════════════│
│                                                                                 │
│  ┌─────────────────────────────────┐  ┌─────────────────────────────────────────┐
│  │  OWNER                          │  │  PROPERTY                               │
│  │  ───────────────────────────────│  │  ───────────────────────────────────────│
│  │  Name: KOUAME Jean-Baptiste     │  │  Name: Villa Cocody                     │
│  │  Code: P-A3B5C                  │  │  Code: PRO-00234                        │
│  │  Tax ID (NCC): ***6789          │  │  Address: Rue des Jardins, Cocody       │
│  │  Phone: +225 07 12 34 56 78     │  │  Commune: Cocody                        │
│  │  [View Owner →]                 │  │  Quartier: Riviera 3                    │
│  │                                 │  │  [View Property →]                      │
│  └─────────────────────────────────┘  └─────────────────────────────────────────┘
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  TAX AUTHORITY (Centre d'imposition)                                         │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │  Tax Center:         Centre des Impôts de Cocody                             │
│  │  Accounting Post:    Poste Comptable Cocody-Nord                             │
│  │  Owner Tax ID:       NCC-2025-00456789 (from owner record)                   │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  2025 TAX ASSESSMENT                                                         │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │                                                                              │
│  │   Previous Year Arrears (2024):                 250,000 XOF                  │
│  │   Penalties on Arrears (10%):                    25,000 XOF                  │
│  │   Current Year Tax Notice:                      950,000 XOF                  │
│  │   ───────────────────────────────────────────────────────────                │
│  │   TOTAL ANNUAL TAX DUE:                       1,225,000 XOF                  │
│  │                                                                              │
│  │   Quarterly Installment (÷4):                   306,250 XOF                  │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  MONTHLY PAYMENTS (data collection per month, deadlines quarterly)           │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │                                                                              │
│  │  ┌───────┬───────┬───────┬───────┬───────┬───────┬───────┬───────┬────────┐ │
│  │  │  Jan  │  Feb  │  Mar* │  Apr  │  May  │  Jun* │  Jul  │  Aug  │  ...   │ │
│  │  ├───────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼────────┤ │
│  │  │100,000│   -   │206,250│ 50,000│ 50,000│100,000│   -   │   -   │  ...   │ │
│  │  │  ✅   │       │  ✅   │  ⚠️   │  ⚠️   │  ✅   │  ⏳   │  ⏳   │        │ │
│  │  └───────┴───────┴───────┴───────┴───────┴───────┴───────┴───────┴────────┘ │
│  │  * Quarterly deadline month (Q1: Mar 15, Q2: Jun 15, Q3: Sep 15, Q4: Dec 15)│
│  │                                                                              │
│  │  QUARTERLY SUMMARY                                                           │
│  │  ┌─────────────┬─────────────┬─────────────┬─────────────┬─────────────────┐ │
│  │  │   Q1        │   Q2        │   Q3        │   Q4        │   TOTAL         │ │
│  │  │  Mar 15     │  Jun 15     │  Sep 15     │  Dec 15     │                 │ │
│  │  ├─────────────┼─────────────┼─────────────┼─────────────┼─────────────────┤ │
│  │  │ Target:     │ Target:     │ Target:     │ Target:     │ Annual:         │ │
│  │  │ 306,250     │ 306,250     │ 306,250     │ 306,250     │ 1,225,000       │ │
│  │  ├─────────────┼─────────────┼─────────────┼─────────────┼─────────────────┤ │
│  │  │ Collected:  │ Collected:  │ Collected:  │ Collected:  │ Paid:           │ │
│  │  │ 306,250     │ 200,000     │     -       │     -       │   506,250       │ │
│  │  │ ✅ On time  │ ⚠️ Partial  │ ⏳ Upcoming │ ⏳ Future   │   41% paid      │ │
│  │  └─────────────┴─────────────┴─────────────┴─────────────┴─────────────────┘ │
│  │                                                                              │
│  │  [+ Record Monthly Payment]  [View Full Monthly Grid]                        │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ┌─────────────────────────────────┐  ┌─────────────────────────────────────────┐
│  │  OBSERVATIONS                   │  │  ACTIONS TO TAKE                        │
│  │  ───────────────────────────────│  │  ───────────────────────────────────────│
│  │  Q2 partial payment received.   │  │  ☐ Follow up with owner on Q2 balance  │
│  │  Owner requested payment plan.  │  │  ☐ Send reminder before Sep 15         │
│  │                                 │  │  ☐ Review amendment if rent changes     │
│  │  [Edit Observations]            │  │  [Edit Actions]                         │
│  └─────────────────────────────────┘  └─────────────────────────────────────────┘
│                                                                                 │
│  PAYMENT HISTORY                                                                │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Date       │ Quarter  │ Amount    │ Method        │ Reference │ Recorded   │
│  │─────────────┼──────────┼───────────┼───────────────┼───────────┼────────────│
│  │  2025-06-20 │ Q2       │   200,000 │ Bank Transfer │ VIR-0620  │ Finance    │
│  │  2025-03-10 │ Q1       │   306,250 │ Bank Transfer │ VIR-0310  │ Finance    │
│  │  2024-12-15 │ Arrears  │   100,000 │ Check         │ CHK-1215  │ Finance    │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Record Payment Modal

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  RECORD TAX PAYMENT                                                      [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Property: Villa Cocody (PRO-00234)                                            │
│  Owner: KOUAME Jean-Baptiste                                                    │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  Quarter:        [Q3 - September 15 ▼]                                      │
│  │                                                                              │
│  │  Amount Due:     306,250 XOF                                                │
│  │                                                                              │
│  │  Payment Amount: [____________] XOF                                         │
│  │                                                                              │
│  │  Payment Date:   [📅 2025-09-__]                                            │
│  │                                                                              │
│  │  Payment Method: [Bank Transfer ▼]                                          │
│  │                  ○ Bank Transfer  ○ Check  ○ Cash  ○ Mobile Money           │
│  │                                                                              │
│  │  Reference:      [________________]                                          │
│  │                                                                              │
│  │  Notes:          [__________________________________________________]       │
│  │                                                                              │
│  │  ☐ This payment includes penalty amount                                     │
│  │    Penalty: [________] XOF (10% of overdue)                                 │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│                                                        [Cancel]  [💾 Save]      │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 4. Monthly Payment Data Collection

**Data is collected per month (Jan-Dec)** to match the agency's Excel workflow, while **payment deadlines are quarterly** (March 15, June 15, Sept 15, Dec 15 per PRD).

### Monthly Payment Grid (Per Property)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MONTHLY PAYMENT TRACKING - Villa Cocody - 2025                                │
│  Owner: KOUAME Jean-Baptiste │ Annual Tax: 1,225,000 XOF                       │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  MONTHLY DATA ENTRY (matches agency Excel: Janv. through Déc.)                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │      │ Jan   │ Feb   │ Mar   │ Apr   │ May   │ Jun   │ Jul   │ Aug   │ ...  │
│  │──────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼──────│
│  │Target│102,083│102,083│102,083│102,083│102,083│102,083│102,083│102,083│ ...  │
│  │──────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼──────│
│  │ Paid │100,000│     - │206,250│ 50,000│ 50,000│100,000│     - │     - │ ...  │
│  │      │ ✅    │  -    │  ✅   │  ⚠️   │  ⚠️   │  ✅   │  ⏳   │  ⏳   │      │
│  │──────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼──────│
│  │ Date │ 01/15 │   -   │ 03/10 │ 04/20 │ 05/05 │ 06/20 │   -   │   -   │      │
│  │──────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼───────┼──────│
│  │ Ref  │VIR-01 │   -   │VIR-03 │MM-042 │MM-053 │VIR-06 │   -   │   -   │      │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │      │ Sep   │ Oct   │ Nov   │ Dec   │ TOTAL         │ STATUS               │
│  │──────┼───────┼───────┼───────┼───────┼───────────────┼──────────────────────│
│  │Target│102,083│102,083│102,083│102,087│   1,225,000   │                      │
│  │──────┼───────┼───────┼───────┼───────┼───────────────┼──────────────────────│
│  │ Paid │     - │     - │     - │     - │     506,250   │ ⚠️ 41% paid          │
│  │      │  ⏳   │  ⏳   │  ⏳   │  ⏳   │               │ 718,750 remaining    │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  QUARTERLY DEADLINE STATUS (PRD: payment due dates)                            │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Quarter    │ Deadline  │ Months    │ Target    │ Collected │ Status        │
│  │─────────────┼───────────┼───────────┼───────────┼───────────┼───────────────│
│  │  Q1         │ Mar 15    │ Jan-Mar   │  306,250  │   306,250 │ ✅ On time    │
│  │  Q2         │ Jun 15    │ Apr-Jun   │  306,250  │   200,000 │ ⚠️ Partial    │
│  │  Q3         │ Sep 15    │ Jul-Sep   │  306,250  │         - │ ⏳ Upcoming   │
│  │  Q4         │ Dec 15    │ Oct-Dec   │  306,250  │         - │ ⏳ Future     │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  [+ Record Monthly Payment]  [📊 Generate Statement]  [📤 Export to Excel]     │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Record Monthly Payment Modal

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  RECORD MONTHLY PAYMENT                                                  [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Property: Villa Cocody (PRO-00234)                                            │
│  Owner: KOUAME Jean-Baptiste                                                    │
│  Annual Tax: 1,225,000 XOF │ Monthly Target: 102,083 XOF                       │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  Month:          [July 2025       ▼]                                        │
│  │                  (Juillet)                                                   │
│  │                                                                              │
│  │  Suggested:      102,083 XOF (monthly target)                               │
│  │                                                                              │
│  │  Payment Amount: [____________] XOF                                         │
│  │                                                                              │
│  │  Payment Date:   [📅 2025-07-__]                                            │
│  │                                                                              │
│  │  Payment Method: [Bank Transfer ▼]                                          │
│  │                  ○ Bank Transfer (Virement)                                 │
│  │                  ○ Check (Chèque)                                           │
│  │                  ○ Cash (Espèces)                                           │
│  │                  ○ Mobile Money                                             │
│  │                                                                              │
│  │  Reference:      [________________]                                          │
│  │                                                                              │
│  │  Notes:          [__________________________________________________]       │
│  │                                                                              │
│  │  ⓘ This payment will be counted toward Q3 (Sep 15 deadline)                │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│                                                        [Cancel]  [💾 Save]      │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Consolidated Monthly View (All Properties)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MONTHLY PAYMENT OVERVIEW - 2025                                                │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  View: [Monthly Grid ▼]  Tax Center: [All ▼]  Owner: [All ▼]    [📤 Export]   │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │ Owner/Property     │ Jan   │ Feb   │ Mar   │ Apr   │ May   │ Jun   │ ...    │
│  │────────────────────┼───────┼───────┼───────┼───────┼───────┼───────┼────────│
│  │ KOUAME J.          │       │       │       │       │       │       │        │
│  │  └ Villa Cocody    │100,000│   -   │206,250│ 50,000│ 50,000│100,000│ ...    │
│  │────────────────────┼───────┼───────┼───────┼───────┼───────┼───────┼────────│
│  │ TRAORE M.          │       │       │       │       │       │       │        │
│  │  └ Apt Plateau     │ 74,167│ 74,167│ 74,167│ 74,167│ 74,167│ 74,167│ ...    │
│  │────────────────────┼───────┼───────┼───────┼───────┼───────┼───────┼────────│
│  │ DIALLO A.          │       │       │       │       │       │       │        │
│  │  └ Duplex Marcory  │   -   │   -   │   -   │   -   │   -   │   -   │ ...    │
│  │────────────────────┼───────┼───────┼───────┼───────┼───────┼───────┼────────│
│  │ ─────────────────  │───────│───────│───────│───────│───────│───────│────────│
│  │ MONTHLY TOTALS     │174,167│ 74,167│280,417│124,167│124,167│174,167│ ...    │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  QUARTERLY DEADLINES                                                           │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Q1 (Mar 15): ✅ 11,375,000 collected │ Q2 (Jun 15): ⚠️ 7,200,000 (63%)     │
│  │  Q3 (Sep 15): ⏳ Upcoming 62 days     │ Q4 (Dec 15): ⏳ Future               │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ◀ Previous  │  Page 1 of 16  │  Next ▶                                        │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 5. Legal Proceedings Tracker

Per PRD: "Each year, a number of legal proceedings are taken against property owners"

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  LEGAL PROCEEDINGS - TAX RELATED                                                │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Year: [2025 ▼]  Type: [All ▼]  Status: [Active ▼]                [+ New]      │
│                                                                                 │
│  ACTIVE PROCEEDINGS (5)                                                         │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │    │ Type              │ Owner          │ Property       │ Amount   │ Status │
│  │────┼───────────────────┼────────────────┼────────────────┼──────────┼────────│
│  │ 1  │ 📋 Summons        │ DIALLO Ahmed   │ Duplex Marcory │  750,000 │ Active │
│  │    │ (Sommation)       │                │                │          │ Jun 10 │
│  │────┼───────────────────┼────────────────┼────────────────┼──────────┼────────│
│  │ 2  │ 📋 Free Summons   │ KONE Mariam    │ Villa Yop      │  450,000 │ Active │
│  │    │ (Sommation libre) │                │                │          │ Jun 05 │
│  │────┼───────────────────┼────────────────┼────────────────┼──────────┼────────│
│  │ 3  │ 🚫 Opposition     │ SOW Ibrahim    │ Local Adjamé   │  320,000 │ Active │
│  │    │ to Rent           │                │                │          │ May 28 │
│  │────┼───────────────────┼────────────────┼────────────────┼──────────┼────────│
│  │ 4  │ 🔒 Closure Notice │ BAMBA Ali      │ Apt Treichv.   │  580,000 │ Appeal │
│  │    │ (Avis fermeture)  │                │                │          │ May 15 │
│  │────┼───────────────────┼────────────────┼────────────────┼──────────┼────────│
│  │ 5  │ 🔒 Closure Notice │ YAPI Kouadio   │ Studio Cocody  │  290,000 │ Active │
│  │    │ (Avis fermeture)  │                │                │          │ May 10 │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  PROCEEDING TYPES (per PRD)                                                    │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  📋 Summons (Sommation) - Initial tax authority notice                      │
│  │  📋 Free Summons (Sommation libre) - Informal notice                        │
│  │  🚫 Opposition to Rent (Opposition au loyer) - Rent seizure order           │
│  │  🔒 Closure Notice (Avis de fermeture) - Property closure threat            │
│  │  ⚖️ Seizure (Saisie) - Asset seizure                                        │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### New Legal Proceeding Modal

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  NEW LEGAL PROCEEDING                                                    [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Property:        [Select Property... ▼]                                        │
│                                                                                 │
│  Proceeding Type: [Select Type... ▼]                                           │
│                   ○ Summons (Sommation)                                        │
│                   ○ Free Summons (Sommation libre)                             │
│                   ○ Opposition to Rent                                         │
│                   ○ Closure Notice                                             │
│                   ○ Seizure                                                    │
│                                                                                 │
│  Date Received:   [📅 ____-__-__]                                              │
│                                                                                 │
│  Amount Claimed:  [____________] XOF                                           │
│                                                                                 │
│  Reference:       [________________]                                            │
│                                                                                 │
│  Response Due:    [📅 ____-__-__]                                              │
│                                                                                 │
│  Notes:           [__________________________________________________]         │
│                   [__________________________________________________]         │
│                                                                                 │
│  Attachments:     [📎 Upload Document]                                         │
│                                                                                 │
│                                                        [Cancel]  [💾 Create]    │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 6. Amendment Declarations

Per PRD: "When there are changes to the rent, or a change in the status of the house (vacant, rented), an amending declaration is made in the last quarter of the year."

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  AMENDMENT DECLARATIONS (Déclarations rectificatives)                           │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Year: [2025 ▼]  Status: [All ▼]                            [+ New Amendment]  │
│                                                                                 │
│  ⚠️ Q4 Amendment Deadline: December 31, 2025                                   │
│                                                                                 │
│  PENDING AMENDMENTS (3)                                                         │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │    │ Property        │ Owner          │ Change Type     │ Old Value│New Value│
│  │────┼─────────────────┼────────────────┼─────────────────┼──────────┼─────────│
│  │ 1  │ Villa Cocody    │ KOUAME Jean    │ Rent Increase   │  350,000 │ 400,000 │
│  │    │ PRO-00234       │                │ (effective Oct) │          │         │
│  │────┼─────────────────┼────────────────┼─────────────────┼──────────┼─────────│
│  │ 2  │ Apt Plateau     │ TRAORE Marie   │ Status: Vacant  │  Rented  │ Vacant  │
│  │    │ PRO-00156       │                │ (since Sep)     │          │         │
│  │────┼─────────────────┼────────────────┼─────────────────┼──────────┼─────────│
│  │ 3  │ Local Treichv.  │ BAMBA Fatou    │ Rent Decrease   │  180,000 │ 150,000 │
│  │    │ PRO-00445       │                │ (effective Nov) │          │         │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  FILED AMENDMENTS (12)                                                          │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │    │ Property        │ Change Type     │ Filed Date │ Reference  │ Status   │
│  │────┼─────────────────┼─────────────────┼────────────┼────────────┼──────────│
│  │ 1  │ Studio Adjamé   │ Rent Increase   │ 2024-12-15 │ AMD-2024-1 │ Approved │
│  │ 2  │ Duplex Marcory  │ Status: Rented  │ 2024-12-10 │ AMD-2024-2 │ Approved │
│  │ .. │ ...             │ ...             │ ...        │ ...        │ ...      │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  BULK ACTIONS                                                                   │
│  [📤 Export for Filing]  [📊 Amendment Summary Report]                         │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 7. Tax Reports (via Reporting Module)

Reports are generated via the existing Reporting Module (`/api/v1/reports`).

### Report Selection (in existing Reports UI)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  GENERATE REPORT                                                                │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  REPORT CATEGORY: [Tax Reports ▼]                                              │
│                                                                                 │
│  TAX REPORT TEMPLATES (PRD Requirements)                                        │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐     │
│  │  📊 Owner Tax       │  │  🏠 Property Tax    │  │  📈 Yearly Tax      │     │
│  │     Statement       │  │     Summary         │  │     Summary         │     │
│  │                     │  │                     │  │                     │     │
│  │  Tax invoiced,      │  │  Per-property tax   │  │  Agency-wide annual │     │
│  │  paid, penalties    │  │  breakdown & status │  │  tax overview       │     │
│  │  per owner          │  │                     │  │                     │     │
│  │  [Generate →]       │  │  [Generate →]       │  │  [Generate →]       │     │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘     │
│                                                                                 │
│  ┌─────────────────────┐  ┌─────────────────────┐  ┌─────────────────────┐     │
│  │  💰 Outstanding     │  │  🏛️ By Tax Center   │  │  📋 Payment         │     │
│  │     Payments        │  │                     │  │     Receipts        │     │
│  │                     │  │                     │  │                     │     │
│  │  Overdue taxes,     │  │  Grouped by Centre  │  │  Payment receipts   │     │
│  │  arrears, penalties │  │  d'imposition       │  │  for tax authority  │     │
│  │                     │  │                     │  │                     │     │
│  │  [Generate →]       │  │  [Generate →]       │  │  [Generate →]       │     │
│  └─────────────────────┘  └─────────────────────┘  └─────────────────────┘     │
│                                                                                 │
│  ───────────────────────────────────────────────────────────────────────────────│
│                                                                                 │
│  GENERATE CUSTOM REPORT                                                         │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Report Type: [Owner Tax Statement ▼]                                       │
│  │                                                                              │
│  │  Year:     [2025 ▼]          Owner:    [Select Owner...     ▼]             │
│  │  Status:   [All     ▼]       Tax Center: [All Tax Centers   ▼]             │
│  │                                                                              │
│  │  Output: ○ PDF  ○ Excel  ○ CSV                                             │
│  │                                                                              │
│  │  ☑ Include payment history                                                  │
│  │  ☑ Include quarterly breakdown                                              │
│  │  ☐ Include arrears detail                                                   │
│  │                                                                              │
│  │                                                    [Preview]  [📥 Generate] │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Owner Tax Statement (PDF Preview)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  PDF PREVIEW                                                             [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────────┐│
│  │                                                                             ││
│  │                         MAAGI PROPERTY MANAGEMENT                           ││
│  │                         ─────────────────────────────                       ││
│  │                                                                             ││
│  │                         RELEVÉ D'IMPÔTS FONCIERS                           ││
│  │                         Année Fiscale 2025                                  ││
│  │                                                                             ││
│  │  ───────────────────────────────────────────────────────────────────────── ││
│  │                                                                             ││
│  │  PROPRIÉTAIRE                                                               ││
│  │  Nom: KOUAME Jean-Baptiste                                                  ││
│  │  Code: P-A3B5C                                                             ││
│  │  N° Contribuable (NCC): NCC-2025-00456789                                  ││
│  │                                                                             ││
│  │  ┌─────────────────────────────────────────────────────────────────────┐   ││
│  │  │  RÉCAPITULATIF PAR BIEN                                             │   ││
│  │  │  ─────────────────────────────────────────────────────────────────  │   ││
│  │  │  Bien              │ Impôt Annuel │ Payé      │ Reste     │ Status │   ││
│  │  │  ─────────────────────────────────────────────────────────────────  │   ││
│  │  │  Villa Cocody      │  1,225,000   │   506,250 │   718,750 │ ⚠️      │   ││
│  │  │  Apt Plateau       │    890,000   │   890,000 │         0 │ ✅      │   ││
│  │  │  ─────────────────────────────────────────────────────────────────  │   ││
│  │  │  TOTAL             │  2,115,000   │ 1,396,250 │   718,750 │         │   ││
│  │  └─────────────────────────────────────────────────────────────────────┘   ││
│  │                                                                             ││
│  │  ┌─────────────────────────────────────────────────────────────────────┐   ││
│  │  │  DÉTAIL TRIMESTRIEL - Villa Cocody                                  │   ││
│  │  │  ─────────────────────────────────────────────────────────────────  │   ││
│  │  │  Trimestre │ Échéance  │ Montant Dû │ Payé      │ Date Paiement │   ││
│  │  │  Q1        │ 15 Mars   │    306,250 │   306,250 │ 10 Mars 2025  │   ││
│  │  │  Q2        │ 15 Juin   │    306,250 │   200,000 │ 20 Juin 2025  │   ││
│  │  │  Q3        │ 15 Sept   │    306,250 │         - │       -       │   ││
│  │  │  Q4        │ 15 Déc    │    306,250 │         - │       -       │   ││
│  │  └─────────────────────────────────────────────────────────────────────┘   ││
│  │                                                                             ││
│  │  Généré le: 16/01/2026                          Page 1/1                   ││
│  │                                                                             ││
│  └─────────────────────────────────────────────────────────────────────────────┘│
│                                                                                 │
│                                                              [📥 Download PDF]  │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 8. Owner Portal Tax View (Secondary)

Per PRD: "Owners must have access... they can consult their account balance at any time."

This is a **read-only** view for owners to see their tax status (agency manages the payments).

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Owner Portal                                   [🔔] [FR/EN] [J. Kouame ▼]│
├─────────────────────────────────────────────────────────────────────────────────┤
│  ◀ Dashboard │ Properties │ Finances │ TAXES │ Documents │ Contact Agency      │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  MES IMPÔTS FONCIERS - 2025                                                    │
│  ═══════════════════════════════════════════════════════════════════════════════│
│                                                                                 │
│  ℹ️ Your property taxes are managed by AGIRE Group on your behalf.             │
│     Contact us for any questions: taxes@agire-group.ci                         │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  RÉSUMÉ ANNUEL                                                               │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │                                                                              │
│  │   Total Impôts 2025:              2,115,000 XOF                              │
│  │   Montant Payé:                   1,396,250 XOF                              │
│  │   ─────────────────────────────────────────────                              │
│  │   Solde Restant:                    718,750 XOF                              │
│  │                                                                              │
│  │   ████████████████████████░░░░░░░░░░░░  66% payé                            │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  MES BIENS                                                                      │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │  │  🏠 Villa Cocody                                           ⚠️ 41% payé │ │
│  │  │  ─────────────────────────────────────────────────────────────────────  │ │
│  │  │  Rue des Jardins, Riviera 3, Cocody                                    │ │
│  │  │  Centre d'Impôts: Cocody                                               │ │
│  │  │                                                                        │ │
│  │  │  Impôt Annuel: 1,225,000 XOF  │  Payé: 506,250 XOF  │  Reste: 718,750  │ │
│  │  │                                                                        │ │
│  │  │  Prochaine échéance: Q3 - 15 Septembre (306,250 XOF)                  │ │
│  │  │                                                                        │ │
│  │  │  [Voir Détails]  [📥 Télécharger Relevé]                              │ │
│  │  └────────────────────────────────────────────────────────────────────────┘ │
│  │                                                                              │
│  │  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │  │  🏢 Apt Plateau                                            ✅ 100% payé │ │
│  │  │  ─────────────────────────────────────────────────────────────────────  │ │
│  │  │  Av. Chardy, Plateau                                                   │ │
│  │  │  Centre d'Impôts: Plateau                                              │ │
│  │  │                                                                        │ │
│  │  │  Impôt Annuel: 890,000 XOF  │  Payé: 890,000 XOF  │  Reste: 0          │ │
│  │  │                                                                        │ │
│  │  │  ✅ Impôts 2025 entièrement réglés                                     │ │
│  │  │                                                                        │ │
│  │  │  [Voir Détails]  [📥 Télécharger Relevé]                              │ │
│  │  └────────────────────────────────────────────────────────────────────────┘ │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  HISTORIQUE DES PAIEMENTS                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Date       │ Bien           │ Trimestre │ Montant    │ Reçu               │
│  │─────────────┼────────────────┼───────────┼────────────┼────────────────────│
│  │  2025-06-20 │ Villa Cocody   │ Q2        │    200,000 │ [📥 Télécharger]   │
│  │  2025-06-15 │ Apt Plateau    │ Q2        │    222,500 │ [📥 Télécharger]   │
│  │  2025-03-15 │ Apt Plateau    │ Q1        │    222,500 │ [📥 Télécharger]   │
│  │  2025-03-10 │ Villa Cocody   │ Q1        │    306,250 │ [📥 Télécharger]   │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  [📧 Contacter l'agence concernant mes impôts]                                 │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 9. Tax Statement Generation (via Documents Module)

Tax statements and receipts are generated using the existing **Documents module** (`/api/v1/documents`). This ensures consistent PDF generation, storage, and retrieval across the platform.

### Integration Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  TAX STATEMENT GENERATION FLOW                                                  │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  User clicks [📄 Generate Tax Statement] on Tax Record Detail                  │
│                              ↓                                                  │
│  Modal opens with statement options (type, language, inclusions)                │
│                              ↓                                                  │
│  Frontend calls: POST /api/v1/documents/generate                               │
│  {                                                                              │
│    "document_type": "statement",                                               │
│    "template_id": "tax_yearly_statement",                                      │
│    "title": "Tax Statement - KOUAME Jean - 2025",                              │
│    "language": "fr",                                                            │
│    "data": {                                                                    │
│      "owner_id": "uuid",                                                        │
│      "year": 2025,                                                              │
│      "include_history": true,                                                   │
│      "include_quarterly": true                                                  │
│    },                                                                           │
│    "related_entity": "owner:uuid:tax:2025"                                     │
│  }                                                                              │
│                              ↓                                                  │
│  Documents module:                                                              │
│  1. Calls TaxStatementService to fetch tax data                                │
│  2. Renders HTML template with owner/property/payment data                     │
│  3. Converts to PDF via wkhtmltopdf or similar                                 │
│  4. Stores in tenant's document storage (S3/Garage)                            │
│  5. Returns download URL                                                        │
│                              ↓                                                  │
│  PDF opens in new tab / downloads automatically                                 │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Tax Record Detail - Documents Section

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  TAX RECORD - Villa Cocody (2025)               [✏️ Edit] [📊 Report] [⚖️ Legal]│
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ...existing sections (owner, property, assessment, payments)...                │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  DOCUMENTS                                                                   │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │                                                                              │
│  │  GENERATE NEW                                                                │
│  │  ┌────────────────────┐  ┌────────────────────┐  ┌────────────────────────┐ │
│  │  │  📄 Tax Statement  │  │  📄 Payment        │  │  📄 Quarterly          │ │
│  │  │     (Full Year)    │  │     Receipt        │  │     Summary            │ │
│  │  │                    │  │                    │  │                        │ │
│  │  │  [Generate →]      │  │  [Generate →]      │  │  [Generate →]          │ │
│  │  └────────────────────┘  └────────────────────┘  └────────────────────────┘ │
│  │                                                                              │
│  │  RECENT DOCUMENTS                                                            │
│  │  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │  │  📄  Tax Statement - 2025            │ Jun 20, 2025  │ [👁️] [📥 PDF] │   │
│  │  │  📄  Payment Receipt - Q1 2025       │ Mar 15, 2025  │ [👁️] [📥 PDF] │   │
│  │  │  📄  Payment Receipt - Arrears 2024  │ Dec 15, 2024  │ [👁️] [📥 PDF] │   │
│  │  └──────────────────────────────────────────────────────────────────────┘   │
│  │                                                                              │
│  │  [View All Documents →]                                                      │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Generate Tax Statement Modal

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  GENERATE TAX STATEMENT                                                  [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Property: Villa Cocody (PRO-00234)                                            │
│  Owner: KOUAME Jean-Baptiste                                                    │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  Statement Type:                                                             │
│  │  ┌─────────────────────────────────────────────────────────────────────────┐│
│  │  │  ◉ Full Year Summary                                                    ││
│  │  │    Complete annual statement with all payments and quarterly breakdown  ││
│  │  ├─────────────────────────────────────────────────────────────────────────┤│
│  │  │  ○ Quarterly Statement                                                  ││
│  │  │    Statement for a specific quarter (Q1-Q4)                             ││
│  │  ├─────────────────────────────────────────────────────────────────────────┤│
│  │  │  ○ Monthly Payment Grid                                                 ││
│  │  │    12-month payment grid matching agency Excel format                   ││
│  │  └─────────────────────────────────────────────────────────────────────────┘│
│  │                                                                              │
│  │  Year:            [2025 ▼]                                                  │
│  │                                                                              │
│  │  Quarter:         [All ▼]  (only for Quarterly Statement type)             │
│  │                                                                              │
│  │  Language:        ○ Français  ● English                                     │
│  │                                                                              │
│  │  Include:                                                                    │
│  │  ┌─────────────────────────────────────────────────────────────────────────┐│
│  │  │  ☑ Payment history with dates and references                           ││
│  │  │  ☑ Quarterly deadline breakdown (Mar/Jun/Sep/Dec 15)                    ││
│  │  │  ☐ Previous year comparison                                             ││
│  │  │  ☐ Penalty calculation details                                          ││
│  │  │  ☐ Tax center and accounting post information                           ││
│  │  └─────────────────────────────────────────────────────────────────────────┘│
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ⓘ Document will be generated via the Documents module and saved to            │
│    this property's document folder for future access.                           │
│                                                                                 │
│                                              [Cancel]  [📄 Generate & Download] │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Statement Templates (Documents Module)

| Template ID | Description | Output Format |
|-------------|-------------|---------------|
| `tax_yearly_statement` | Full year owner/property summary | PDF |
| `tax_quarterly_statement` | Single quarter details | PDF |
| `tax_monthly_grid` | 12-month payment grid (agency format) | PDF / Excel |
| `tax_payment_receipt` | Individual payment receipt | PDF |
| `tax_outstanding_notice` | Outstanding balance reminder | PDF |

### Frontend Implementation

```typescript
// composables/useTaxDocuments.ts
import { useDocuments } from '@/composables/useDocuments'

export function useTaxDocuments() {
  const { generateDocument } = useDocuments()

  async function generateTaxStatement(params: {
    assessmentId: string
    ownerId: string
    propertyId: string
    year: number
    type: 'yearly' | 'quarterly' | 'monthly'
    quarter?: 1 | 2 | 3 | 4
    language: 'fr' | 'en'
    options: {
      includeHistory?: boolean
      includeQuarterly?: boolean
      includePenalties?: boolean
      includePreviousYear?: boolean
    }
  }) {
    // Uses existing documents module API
    const templateMap = {
      yearly: 'tax_yearly_statement',
      quarterly: 'tax_quarterly_statement',
      monthly: 'tax_monthly_grid'
    }

    return generateDocument({
      documentType: 'statement',
      templateId: templateMap[params.type],
      title: `Tax Statement - ${params.year}${params.quarter ? ` Q${params.quarter}` : ''}`,
      language: params.language,
      data: {
        assessment_id: params.assessmentId,
        owner_id: params.ownerId,
        property_id: params.propertyId,
        year: params.year,
        quarter: params.quarter,
        ...params.options
      },
      relatedEntity: `tax_assessment:${params.assessmentId}`
    })
  }

  async function generatePaymentReceipt(params: {
    paymentId: string
    assessmentId: string
    language: 'fr' | 'en'
  }) {
    return generateDocument({
      documentType: 'receipt',
      templateId: 'tax_payment_receipt',
      title: `Tax Payment Receipt`,
      language: params.language,
      data: {
        payment_id: params.paymentId,
        assessment_id: params.assessmentId
      },
      relatedEntity: `tax_payment:${params.paymentId}`
    })
  }

  return { generateTaxStatement, generatePaymentReceipt }
}
```

### Owner Portal - Download Statements

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  OWNER PORTAL - My Tax Documents                                                │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Year: [2025 ▼]  Property: [All Properties ▼]                                  │
│                                                                                 │
│  AVAILABLE STATEMENTS                                                           │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │  │  📄 Relevé d'Impôts 2025 - Villa Cocody                                │ │
│  │  │     Generated: June 20, 2025 │ Status: ⚠️ Balance due                  │ │
│  │  │     [📥 Download PDF]  [👁️ Preview]                                    │ │
│  │  └────────────────────────────────────────────────────────────────────────┘ │
│  │                                                                              │
│  │  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │  │  📄 Relevé d'Impôts 2025 - Apt Plateau                                 │ │
│  │  │     Generated: June 20, 2025 │ Status: ✅ Fully paid                   │ │
│  │  │     [📥 Download PDF]  [👁️ Preview]                                    │ │
│  │  └────────────────────────────────────────────────────────────────────────┘ │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  PAYMENT RECEIPTS                                                               │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Date       │ Property       │ Amount     │ Quarter │ Receipt              │
│  │─────────────┼────────────────┼────────────┼─────────┼──────────────────────│
│  │  2025-06-20 │ Villa Cocody   │   200,000  │ Q2      │ [📥 PDF]             │
│  │  2025-03-10 │ Villa Cocody   │   306,250  │ Q1      │ [📥 PDF]             │
│  │  2025-03-15 │ Apt Plateau    │   222,500  │ Q1      │ [📥 PDF]             │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  [📧 Request Updated Statement from Agency]                                     │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## Component Architecture

### Vue Component Structure

```
src/
├── views/
│   └── tax/
│       ├── TaxDashboard.vue           # Agency tax management dashboard
│       ├── TaxRecordsList.vue         # Property tax records list
│       ├── TaxRecordDetail.vue        # Single property tax detail
│       ├── QuarterlyTracking.vue      # Quarterly payment overview
│       ├── LegalProceedings.vue       # Legal proceedings tracker
│       └── AmendmentDeclarations.vue  # Amendment management
│
├── components/
│   └── tax/
│       ├── TaxKPICards.vue            # Dashboard KPI cards
│       ├── TaxRecordTable.vue         # Paginated tax records
│       ├── QuarterlyPaymentGrid.vue   # Q1-Q4 payment tracking
│       ├── PaymentRecordForm.vue      # Record payment modal
│       ├── LegalProceedingForm.vue    # New proceeding modal
│       ├── AmendmentForm.vue          # New amendment modal
│       └── owner-portal/
│           └── OwnerTaxSummary.vue    # Read-only owner view
│
└── stores/
    └── tax.ts                          # Pinia store (existing, extend)
```

### Integration with Existing UI

| Feature | Existing UI Component | Tax Extension |
|---------|----------------------|---------------|
| Import | `ImportWizard.vue` | Add `tax_assessments` entity type |
| Reports | `ReportsView.vue` | Add tax report templates |
| Notifications | `NotificationSettings.vue` | Add tax reminder templates |
| Documents | `DocumentsView.vue` | Tax receipts, notices |

---

## PRD Compliance Checklist

Per "Specific case of property taxes" section:

| PRD Requirement | UI Implementation |
|-----------------|-------------------|
| Annual tax notice per property | Tax Record Detail View |
| Four quarterly installments | Quarterly Payment Grid (Q1-Q4) |
| 10% late penalty tracking | Payment status indicators, penalty field |
| Arrears (N-1 → N) | Previous year arrears in assessment |
| Tax center tracking | Tax center field in records |
| Amendment declarations (Q4) | Amendment Declarations view |
| Legal proceedings | Legal Proceedings Tracker |
| Per-owner summaries | Owner Tax Statement report |
| Per-property summaries | Property Tax Summary report |
| Taxes by tax center | By Tax Center report |
| Payment receipts | Payment history with download |
| Owner portal access | Read-only Owner Tax View |

---

## Responsive Design Notes

- **Desktop**: Full layouts with side-by-side panels
- **Tablet**: Stacked panels, collapsible filters
- **Mobile**: Single column, quarterly grid as horizontal scroll

## Accessibility (WCAG 2.1 AA)

- Status indicators use icons + text (not color alone)
- Form labels properly associated
- Keyboard navigation for all actions
- Screen reader announcements for status changes

---

## 10. Property Tax Account Management

The **PropertyTaxAccount** entity stores property-tax-specific identifiers (NCC/Numéro de Compte Contribuable) per owner per jurisdiction. This is separate from owner identity data and supports multi-jurisdiction scenarios.

### Why PropertyTaxAccount?

| Aspect | Description |
|--------|-------------|
| **Scope** | Property-tax-specific, not general taxpayer ID |
| **Multi-jurisdiction** | One owner can have accounts in CI, SN, etc. |
| **Encryption** | NCC stored encrypted in Tax module |
| **Linking** | Uses OwnerCode (P-XXXXX) for imports |

### Property Tax Account List

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  PROPERTY TAX ACCOUNTS                                                          │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  [🔍 Search by owner code, name...] [Jurisdiction: All ▼] [Status: Active ▼]   │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │    │ Owner          │ Owner Code │ NCC (Masked) │ Jurisdiction │ Tax Center │
│  │────┼────────────────┼────────────┼──────────────┼──────────────┼────────────│
│  │ 1  │ KOUAME Jean    │ P-A3B5C    │ ***6789      │ 🇨🇮 CI       │ Cocody     │
│  │    │                │            │              │              │            │
│  │────┼────────────────┼────────────┼──────────────┼──────────────┼────────────│
│  │ 2  │ TRAORE Marie   │ P-B7D9E    │ ***4521      │ 🇨🇮 CI       │ Plateau    │
│  │    │                │            │              │              │            │
│  │────┼────────────────┼────────────┼──────────────┼──────────────┼────────────│
│  │ 3  │ DIALLO Ahmed   │ P-C2F4G    │ ***7892      │ 🇨🇮 CI       │ Marcory    │
│  │    │                │            │ ***1234      │ 🇸🇳 SN       │ Dakar      │
│  │────┼────────────────┼────────────┼──────────────┼──────────────┼────────────│
│  │ 4  │ N'GUESSAN Paul │ P-D5H8K    │ (not set)    │ 🇨🇮 CI       │    -       │
│  │    │                │            │              │              │            │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ⓘ NCC values are encrypted. Click on a row to view/edit account details.     │
│                                                                                 │
│  ◀ Previous  │  Page 1 of 9  │  Next ▶                                         │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Property Tax Account Detail (Accessible from Owner Profile or Tax Record)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  ◀ Back to Owner Profile                                                        │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  PROPERTY TAX ACCOUNT                                                [✏️ Edit]  │
│  ═══════════════════════════════════════════════════════════════════════════════│
│                                                                                 │
│  ┌─────────────────────────────────┐  ┌─────────────────────────────────────────┐
│  │  OWNER INFORMATION             │  │  TAX ACCOUNT                            │
│  │  ───────────────────────────────│  │  ───────────────────────────────────────│
│  │                                 │  │                                         │
│  │  Name: KOUAME Jean-Baptiste     │  │  Jurisdiction: 🇨🇮 Côte d'Ivoire (CI)   │
│  │  Code: P-A3B5C                  │  │                                         │
│  │  Email: jean.kouame@email.ci    │  │  NCC: ***6789  [👁️ View Full]           │
│  │  Phone: +225 07 12 34 56 78     │  │                                         │
│  │                                 │  │  Tax Center: Centre des Impôts Cocody   │
│  │  [View Full Owner Profile →]    │  │  Accounting Post: Poste Comptable Nord  │
│  │                                 │  │                                         │
│  └─────────────────────────────────┘  │  Status: ● Active                       │
│                                       │  Registration: Jan 15, 2020              │
│                                       │                                         │
│                                       └─────────────────────────────────────────┘
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  LINKED TAX ASSESSMENTS                                                      │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │                                                                              │
│  │  This tax account is linked to the following property tax assessments:       │
│  │                                                                              │
│  │  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  │  Year │ Property        │ Annual Tax  │ Paid        │ Status          │  │
│  │  │───────┼─────────────────┼─────────────┼─────────────┼─────────────────│  │
│  │  │ 2025  │ Villa Cocody    │  1,225,000  │    506,250  │ ⚠️ 41% paid     │  │
│  │  │ 2025  │ Apt Plateau     │    890,000  │    890,000  │ ✅ Fully paid   │  │
│  │  │ 2024  │ Villa Cocody    │  1,150,000  │  1,150,000  │ ✅ Closed       │  │
│  │  │ 2024  │ Apt Plateau     │    850,000  │    850,000  │ ✅ Closed       │  │
│  │  └────────────────────────────────────────────────────────────────────────┘  │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  AUDIT LOG                                                                   │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │  2025-06-20 14:32  │  NCC updated  │  finance@agency.ci                      │
│  │  2025-01-10 09:15  │  Tax center updated to Cocody  │  admin@agency.ci       │
│  │  2020-01-15 10:00  │  Account created  │  System (Import)                    │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Edit Property Tax Account Modal

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  EDIT PROPERTY TAX ACCOUNT                                               [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Owner: KOUAME Jean-Baptiste (P-A3B5C)                                         │
│  Jurisdiction: 🇨🇮 Côte d'Ivoire (CI)                                           │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  NCC (Numéro de Compte Contribuable):                                        │
│  │  ┌─────────────────────────────────────────────────────────────────────────┐│
│  │  │  [NCC-2025-00456789_______________]   [👁️ Show/Hide]                    ││
│  │  └─────────────────────────────────────────────────────────────────────────┘│
│  │  ⓘ This value is encrypted and stored securely                             │
│  │                                                                              │
│  │  Tax Center (Centre d'imposition):                                           │
│  │  [Centre des Impôts de Cocody___________________________________]            │
│  │                                                                              │
│  │  Accounting Post (Poste Comptable):                                          │
│  │  [Poste Comptable Cocody-Nord___________________________________]            │
│  │                                                                              │
│  │  Registration Date:                                                          │
│  │  [📅 2020-01-15]                                                             │
│  │                                                                              │
│  │  Status:                                                                     │
│  │  [● Active ▼]                                                                │
│  │    ○ Active     - Account is in use                                         │
│  │    ○ Suspended  - Temporarily inactive                                       │
│  │    ○ Closed     - No longer in use                                          │
│  │                                                                              │
│  │  Notes:                                                                      │
│  │  [__________________________________________________________________]        │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ⚠️ Changes to NCC will be logged for audit purposes                           │
│                                                                                 │
│                                                        [Cancel]  [💾 Save]      │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Add New Tax Account (for Multi-Jurisdiction)

When an owner operates in multiple jurisdictions (e.g., has properties in both Côte d'Ivoire and Senegal):

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  ADD TAX ACCOUNT FOR OWNER                                               [✕]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  Owner: DIALLO Ahmed (P-C2F4G)                                                 │
│                                                                                 │
│  ℹ️ This owner already has tax accounts in:                                    │
│     • 🇨🇮 Côte d'Ivoire (CI) - NCC: ***7892                                     │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │                                                                              │
│  │  Jurisdiction:                                                               │
│  │  [🇸🇳 Senegal (SN) ▼]                                                        │
│  │    ○ 🇨🇮 Côte d'Ivoire (CI) - Already exists                                │
│  │    ● 🇸🇳 Senegal (SN)                                                        │
│  │    ○ 🇲🇱 Mali (ML)                                                           │
│  │    ○ 🇧🇯 Benin (BJ)                                                          │
│  │    ○ 🇹🇬 Togo (TG)                                                           │
│  │                                                                              │
│  │  NCC (Tax Account Number):                                                   │
│  │  [________________________________]   [👁️ Show/Hide]                        │
│  │                                                                              │
│  │  Tax Center:                                                                 │
│  │  [________________________________]                                          │
│  │                                                                              │
│  │  Accounting Post:                                                            │
│  │  [________________________________]                                          │
│  │                                                                              │
│  │  Registration Date:                                                          │
│  │  [📅 ____-__-__]                                                             │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│                                                        [Cancel]  [💾 Create]    │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Owner Profile - Tax Accounts Section

This section appears in the Owner profile view:

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  OWNER PROFILE - KOUAME Jean-Baptiste                                          │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  ... existing owner profile sections (contact info, properties, etc.) ...      │
│                                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  PROPERTY TAX ACCOUNTS                              [+ Add Tax Account]     │
│  │  ────────────────────────────────────────────────────────────────────────────│
│  │                                                                              │
│  │  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │  │  🇨🇮 Côte d'Ivoire (CI)                                      [Edit] │   │
│  │  │  ─────────────────────────────────────────────────────────────────── │   │
│  │  │  NCC: ***6789                                                        │   │
│  │  │  Tax Center: Centre des Impôts de Cocody                             │   │
│  │  │  Accounting Post: Poste Comptable Cocody-Nord                        │   │
│  │  │  Status: ● Active                                                    │   │
│  │  │  Linked Assessments: 4 (2 current year, 2 previous)                  │   │
│  │  └──────────────────────────────────────────────────────────────────────┘   │
│  │                                                                              │
│  │  ℹ️ Tax accounts store property-tax-specific identifiers (NCC) per          │
│  │     jurisdiction. NCCs are encrypted for security.                           │
│  │                                                                              │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Import Integration: PropertyTaxAccount from Tax Assessment Import

When importing tax assessments, the PropertyTaxAccount is automatically created or updated:

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  IMPORT TAX ASSESSMENTS - Column Mapping                                        │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  File: etat-impot-2025.xlsx                                                     │
│  Records: 156 rows detected                                                     │
│                                                                                 │
│  COLUMN MAPPING                                                                 │
│  ┌──────────────────────────────────────────────────────────────────────────────┐
│  │  Your Column             │ Maps To System Field        │ Preview            │
│  │──────────────────────────┼─────────────────────────────┼────────────────────│
│  │  Code Propriétaire       │ [owner_code ▼]              │ P-A3B5C            │
│  │  Bien                    │ [property_ref ▼]            │ Villa Cocody       │
│  │  Montant Impôt           │ [annual_tax ▼]              │ 1,225,000          │
│  │  NCC                     │ [tax_id ▼]                  │ NCC-2025-00456789  │
│  │  Centre d'imposition     │ [tax_center ▼]              │ Centre Cocody      │
│  │  Poste Comptable         │ [accounting_post ▼]         │ Poste Nord         │
│  │  Janv.                   │ [month_01 ▼]                │ 100,000            │
│  │  ...                     │ ...                         │ ...                │
│  └──────────────────────────────────────────────────────────────────────────────┘
│                                                                                 │
│  ⓘ The Tax ID, Tax Center, and Accounting Post values will be saved to the     │
│    owner's PropertyTaxAccount. If no account exists, one will be created.      │
│                                                                                 │
│  Default Jurisdiction: [🇨🇮 Côte d'Ivoire (CI) ▼]                              │
│                                                                                 │
│  ☑ Update existing PropertyTaxAccount if tax_id differs                        │
│  ☐ Skip records where owner_code is not found                                  │
│                                                                                 │
│                                                      [◀ Back]  [Start Import →] │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Frontend Component: PropertyTaxAccount Composable

```typescript
// composables/usePropertyTaxAccount.ts
// Following existing patterns from useOwner.ts and useSensitiveData.ts

interface PropertyTaxAccountMasked {
  id: string
  tenantId: string
  ownerId: string
  ownerCode: string
  accountNumberLast4: string  // "6789" (last 4 digits only)
  hasAccountNumber: boolean
  taxCenter: string
  accountingPost: string
  jurisdictionCode: string
  status: 'active' | 'suspended' | 'closed'
  registrationDate: string | null
  createdAt: string
  updatedAt: string
}

interface PropertyTaxAccountFull extends Omit<PropertyTaxAccountMasked, 'accountNumberLast4' | 'hasAccountNumber'> {
  accountNumber: string  // Full NCC value
  auditEventId: string   // Audit trail reference
}

export function usePropertyTaxAccount() {
  const BASE_URL = '/api/v1/tax/accounts'

  // Get tax account with masked NCC (default)
  async function getTaxAccount(accountId: string): Promise<PropertyTaxAccountMasked> {
    const response = await api.get(`${BASE_URL}/${accountId}`)
    return response.data
  }

  // Get tax account with full unmasked NCC (audited, requires elevated permissions)
  async function getTaxAccountFull(accountId: string): Promise<PropertyTaxAccountFull> {
    const response = await api.get(`${BASE_URL}/${accountId}/full`)
    return response.data
  }

  // List all tax accounts for an owner
  async function getOwnerTaxAccounts(ownerId: string): Promise<PropertyTaxAccountMasked[]> {
    const response = await api.get(`${BASE_URL}/owner/${ownerId}`)
    return response.data.property_tax_accounts
  }

  // Get or create tax account by owner code and jurisdiction
  async function getOrCreateByOwnerCode(
    ownerCode: string,
    jurisdictionCode: string
  ): Promise<PropertyTaxAccountMasked> {
    const response = await api.post(`${BASE_URL}/lookup`, {
      owner_code: ownerCode,
      jurisdiction_code: jurisdictionCode
    })
    return response.data
  }

  // Create new tax account
  async function createTaxAccount(data: {
    ownerId: string
    accountNumber?: string  // Will be encrypted server-side
    taxCenter?: string
    accountingPost?: string
    jurisdictionCode: string
    registrationDate?: string
  }): Promise<PropertyTaxAccountMasked> {
    const response = await api.post(BASE_URL, data)
    return response.data
  }

  // Update tax account (NCC is encrypted server-side)
  async function updateTaxAccount(
    accountId: string,
    data: {
      accountNumber?: string  // Will be encrypted server-side
      taxCenter?: string
      accountingPost?: string
      status?: 'active' | 'suspended' | 'closed'
      registrationDate?: string
    }
  ): Promise<PropertyTaxAccountMasked> {
    const response = await api.patch(`${BASE_URL}/${accountId}`, data)
    return response.data
  }

  return {
    getTaxAccount,
    getTaxAccountFull,
    getOwnerTaxAccounts,
    getOrCreateByOwnerCode,
    createTaxAccount,
    updateTaxAccount,
  }
}
```

### API Endpoints for PropertyTaxAccount

Following the existing tax module route pattern (`/api/v1/tax/*`) and the sensitive data pattern (`/full` suffix for unmasked data).

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/tax/accounts` | List all property tax accounts (paginated) |
| `GET` | `/api/v1/tax/accounts/:id` | Get single property tax account (masked) |
| `GET` | `/api/v1/tax/accounts/:id/full` | Get with full unmasked data (audited) |
| `POST` | `/api/v1/tax/accounts` | Create new property tax account |
| `PATCH` | `/api/v1/tax/accounts/:id` | Update property tax account (encrypts sensitive data) |
| `GET` | `/api/v1/tax/accounts/owner/:owner_id` | List tax accounts by owner |
| `POST` | `/api/v1/tax/accounts/lookup` | Get or create by owner_code + jurisdiction |

**Note**: All endpoints follow `/docs/api/API_GUIDELINES.md`:
- Use `presentation.SendSuccessResponse()` for success responses
- Use `presentation.SendErrorResponse()` for errors
- Extract `tenant_id` and `user_id` from JWT context
- Include standard pagination metadata for list endpoints

### Response Examples (per API Guidelines)

**GET /api/v1/tax/accounts/:id** (masked):
```json
{
  "success": true,
  "message": "Property tax account retrieved successfully",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "owner_code": "P-A3B5C",
    "account_number_last4": "6789",
    "has_account_number": true,
    "tax_center": "Centre des Impôts de Cocody",
    "accounting_post": "Poste Comptable Nord",
    "jurisdiction_code": "CI",
    "status": "active"
  }
}
```

**GET /api/v1/tax/accounts/:id/full** (unmasked, audited):
```json
{
  "success": true,
  "message": "Property tax account retrieved with full data (access logged)",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "owner_code": "P-A3B5C",
    "account_number": "NCC-2025-00456789",
    "tax_center": "Centre des Impôts de Cocody",
    "accounting_post": "Poste Comptable Nord",
    "jurisdiction_code": "CI",
    "status": "active",
    "audit_event_id": "uuid"
  }
}
```

### Permission Requirements

| Action | Required Permission |
|--------|---------------------|
| View tax accounts (masked) | `tax:read` |
| View full NCC (unmasked) | `tax:read` + `sensitive_data:view` + audit log |
| Create tax account | `tax:write` |
| Update tax account | `tax:write` |
| Import with NCC | `import:write` + `tax:write`
