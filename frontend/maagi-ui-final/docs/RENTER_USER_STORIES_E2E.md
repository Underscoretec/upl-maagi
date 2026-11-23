# Renter Portal — User Stories (E2E)

Stories a renter can perform in the app, written as E2E-style scenarios. Use these for Playwright/Vitest E2E specs and acceptance criteria.

**Persona:** Renter (tenant with an active or pending lease)

**Auth:** Renter logs in and is redirected to `/renter-dashboard`.

---

## 1. Dashboard

| # | User story | E2E scenario (Given / When / Then) |
|---|------------|------------------------------------|
| 1.1 | View my dashboard | **Given** I am logged in as a renter, **When** I go to the renter dashboard, **Then** I see "My Dashboard", my lease card(s), and a welcome message. |
| 1.2 | See lease details on dashboard | **Given** I have an active lease, **When** I am on the dashboard, **Then** I see for each lease: property, monthly rent, security deposit, lease end date, payment day, next due date, and status badge. |
| 1.3 | See lease expiry warning (60 days) | **Given** my lease ends in 60 days or less, **When** I am on the dashboard, **Then** I see a banner that my lease ends in X days and to contact the agency about renewal. |
| 1.4 | See stronger lease expiry warning (30 days) | **Given** my lease ends in 30 days or less, **When** I am on the dashboard, **Then** I see a stronger (e.g. amber) expiry banner. |
| 1.5 | See balance disclaimer | **Given** I am on the dashboard, **Then** I see a note that for current balance and next due amount I should see Invoices or contact the agency. |
| 1.6 | Navigate to pay rent from dashboard | **Given** I have a lease, **When** I click "Pay Rent" on the lease card, **Then** I am taken to the payment flow for an invoice for that lease (or to My Invoices if none). |
| 1.7 | Navigate to create maintenance request from dashboard | **Given** I have a lease, **When** I click "Maintenance" on the lease card, **Then** I am taken to the create maintenance request page (with lease context). |
| 1.8 | See my maintenance requests on dashboard | **Given** I have submitted maintenance requests, **When** I am on the dashboard, **Then** I see a list of my requests with title, status, and date. |
| 1.9 | Open maintenance request detail from dashboard | **Given** I have maintenance requests on the dashboard, **When** I click a request, **Then** I am taken to the maintenance request detail page. |
| 1.10 | Navigate to "View All" maintenance requests | **Given** I have maintenance requests, **When** I click "View All Requests", **Then** I am taken to the renter maintenance list page. |

---

## 2. My Invoices

| # | User story | E2E scenario |
|---|------------|---------------|
| 2.1 | View my invoices list | **Given** I am a renter with a lease, **When** I go to My Invoices (sidebar or route `renter-invoices`), **Then** I see a list of invoices for my lease(s) with number, property, amount, status, due date. |
| 2.2 | Filter invoices by status | **Given** I am on My Invoices, **When** I select a status filter (e.g. Paid, Unpaid), **Then** the list shows only invoices with that status. |
| 2.3 | Search invoices | **Given** I am on My Invoices, **When** I type in the search box, **Then** the list is filtered by invoice number or property. |
| 2.4 | View invoice detail and line items | **Given** I am on My Invoices, **When** I click the "View" (eye) action on an invoice, **Then** I am taken to the invoice detail page and see line items with labels (Rent, Late fee, etc.), subtotal, tax, total, amount paid/due. |
| 2.5 | Pay an unpaid invoice from list | **Given** I have an unpaid invoice, **When** I click "Pay" (or the row for that invoice), **Then** I am taken to the payment page for that invoice. |

---

## 3. Payment (Pay Rent)

| # | User story | E2E scenario |
|---|------------|---------------|
| 3.1 | Reach payment page for an invoice | **Given** I have an unpaid invoice, **When** I navigate to pay (from dashboard "Pay Rent" or from My Invoices "Pay"), **Then** I land on the payment page for that invoice. |
| 3.2 | Complete or abandon payment flow | **Given** I am on the payment page, **When** I follow the payment flow (or cancel), **Then** I am redirected appropriately (e.g. return URL or dashboard). |

*Note: Full payment flow (gateway, success/failure) depends on backend and payment provider; E2E can mock or test happy path only.*

---

## 4. Payment History

| # | User story | E2E scenario |
|---|------------|---------------|
| 4.1 | View payment history | **Given** I am a renter with a lease, **When** I go to Payment History (sidebar or `renter-payment-history`), **Then** I see a list of rent payments for my lease with date, reference, amount, status (e.g. Completed, Pending, Overdue). |
| 4.2 | Select lease when I have multiple leases | **Given** I have more than one lease, **When** I am on Payment History, **Then** I see a lease selector and the payment list updates when I change the selection. |
| 4.3 | See empty state when no lease | **Given** I have no active lease, **When** I go to Payment History, **Then** I see a message that no active lease was found and payment history will appear once I have a lease. |
| 4.4 | Filter payments by status | **Given** I am on Payment History with payments loaded, **When** I select a status (e.g. Completed, Pending), **Then** the list shows only payments with that status. |
| 4.5 | Search payments by reference | **Given** I am on Payment History, **When** I type a reference or transaction ID in search, **Then** the list is filtered accordingly. |
| 4.6 | Open payment detail | **Given** I am on Payment History with at least one payment, **When** I click a row or the eye action, **Then** a modal (or detail view) shows date, amount, status, reference, method. |

---

## 5. Maintenance Requests

| # | User story | E2E scenario |
|---|------------|---------------|
| 5.1 | View my maintenance requests list | **Given** I am a renter, **When** I go to Maintenance (sidebar or `renter-maintenance`), **Then** I see a list of my own maintenance requests with title, status, date (and optional priority). |
| 5.2 | Create a new maintenance request | **Given** I am a renter with a lease, **When** I go to "New request" or the create maintenance page (`renter-maintenance-request-create`), **Then** I can submit a request (e.g. title, description, priority, optional images). |
| 5.3 | Create request from dashboard | **Given** I am on the dashboard, **When** I click "Maintenance" on the lease card or "Create Request" in the maintenance section, **Then** I am taken to the create maintenance request page. |
| 5.4 | Open maintenance request detail | **Given** I have at least one maintenance request, **When** I click a request in the list, **Then** I am taken to the maintenance request detail page. |
| 5.5 | See empty state when no requests | **Given** I have no maintenance requests, **When** I go to the maintenance list, **Then** I see an empty state and a "New request" button. |

---

## 6. Documents (Invoices, Receipts, Lease)

| # | User story | E2E scenario |
|---|------------|---------------|
| 6.1 | View my documents list | **Given** I am a renter, **When** I go to Documents (if linked in nav or shared route), **Then** I see only documents related to me (e.g. by `related_entity` renter/lease), with type tabs (e.g. Invoice, Receipt, Lease). |
| 6.2 | Filter documents by type (e.g. Receipt) | **Given** I am on Documents, **When** I select the "Receipt" tab or filter by type receipt, **Then** I see only receipts. |
| 6.3 | Download a document (PDF) | **Given** I am on document detail or list with a download action, **When** I click "Download PDF", **Then** the file opens in a new tab or downloads (presigned URL in new tab). |

*Note: Renter may reach documents via a shared Documents route; renter-specific routes like `renter-receipts` may be placeholders. E2E should target the actual Documents page and renter-scoped behavior.*

---

## 7. Navigation & Layout

| # | User story | E2E scenario |
|---|------------|---------------|
| 7.1 | See renter-specific sidebar | **Given** I am logged in as a renter, **When** I look at the sidebar, **Then** I see My Dashboard, My Invoices, Payment History, and Maintenance Requests. |
| 7.2 | Navigate to dashboard from sidebar | **Given** I am elsewhere in the renter area, **When** I click "My Dashboard" in the sidebar, **Then** I am on the renter dashboard. |
| 7.3 | Navigate to My Invoices from sidebar | **When** I click "My Invoices", **Then** I am on the renter invoices list. |
| 7.4 | Navigate to Payment History from sidebar | **When** I click "Payment History", **Then** I am on the payment history page. |
| 7.5 | Navigate to Maintenance from sidebar | **When** I click "Maintenance Requests", **Then** I am on the renter maintenance list. |

---

## 8. Invoice Detail (from My Invoices)

| # | User story | E2E scenario |
|---|------------|---------------|
| 8.1 | View invoice line items and totals | **Given** I opened an invoice from My Invoices (View detail), **When** I am on the invoice detail page, **Then** I see line items with type labels (Rent, Deposit, Late fee, etc.), subtotal, tax, total, amount paid, amount due. |
| 8.2 | Pay from invoice detail | **Given** the invoice is unpaid, **When** I am on the invoice detail page and click "Pay", **Then** I am taken to the payment page for that invoice. |

---

## 9. Multi-lease (if applicable)

| # | User story | E2E scenario |
|---|------------|---------------|
| 9.1 | See lease selector on Payment History | **Given** I have more than one active/pending lease, **When** I am on Payment History, **Then** I see a lease dropdown and payments for the selected lease only. |
| 9.2 | See lease selector on My Invoices | **Given** I have more than one lease, **When** I am on My Invoices, **Then** invoices are scoped to my lease(s) (implementation may show one lease or a selector). |

---

## 10. Placeholder / Not yet implemented

The following routes exist but currently show a placeholder page. Omit from E2E until implemented, or add a simple "sees placeholder" check:

- Renter Payment Methods  
- Renter Notifications  
- Renter Preferences  
- Renter Messages  
- Renter Announcements  
- Renter Property Documents  
- Renter Statements  
- Renter Receipts (dedicated)  
- Renter Lease Overview  
- Renter Renewal / Move-in / Move-out / Modifications  
- Renter Maintenance Request Detail (if still placeholder; otherwise use shared maintenance-request-detail)  

---

## Suggested E2E test file layout

- `tests/e2e/renter/renter-dashboard.spec.ts` — stories 1.x  
- `tests/e2e/renter/renter-invoices.spec.ts` — stories 2.x, 8.x  
- `tests/e2e/renter/renter-payment.spec.ts` — stories 3.x  
- `tests/e2e/renter/renter-payment-history.spec.ts` — stories 4.x, 9.1  
- `tests/e2e/renter/renter-maintenance.spec.ts` — stories 5.x  
- `tests/e2e/renter/renter-documents.spec.ts` — stories 6.x  
- `tests/e2e/renter/renter-navigation.spec.ts` — stories 7.x  

Use a renter auth fixture (e.g. `renter@maagi-demo.com` / `password123`) and ensure test data has at least one active lease and, where needed, invoices and payments.
