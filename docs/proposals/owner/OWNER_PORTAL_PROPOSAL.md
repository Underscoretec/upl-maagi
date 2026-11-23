# Property Owner Portal - UX/UI Proposal

**Document Version:** 1.0
**Date:** October 22, 2025
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Prepared For:** MAAGI Property Owner Portal Redesign

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft for Review"). Evidence: OWNER_PORTAL routes + `PropertyOwnerNavigation.vue` + owner views. Tracked in docs/BACKLOG.md §C. |

## Executive Summary

This document presents a comprehensive analysis of the current Property Owner Portal implementation and proposes **two alternative UX/UI approaches** to align with the specifications outlined in `docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md`.

**Current Status:** 60% Complete
**Target:** 100% Production-Ready Owner Portal
**Primary Focus:** Enable property owners to have complete transparency and control over their property management relationship with the agency.

---

## Table of Contents

1. [Current State Analysis](#current-state-analysis)
2. [Requirements from Specifications](#requirements-from-specifications)
3. [Property Owner Actions Matrix](#property-owner-actions-matrix)
4. [Alternative 1: Traditional Dashboard-Centric Approach](#alternative-1-traditional-dashboard-centric-approach)
5. [Alternative 2: Modern Self-Service Portal](#alternative-2-modern-self-service-portal)
6. [Comparison Matrix](#comparison-matrix)
7. [Implementation Roadmap](#implementation-roadmap)
8. [Recommendations](#recommendations)

---

## Current State Analysis

### Implemented Features (60%)

#### ✅ **Completed**

1. **Authentication & Authorization (100%)**
   - Role-based access control for OWNER_PORTAL UI profile
   - JWT authentication with proper token management
   - Multi-language support (English/French)

2. **Basic Financial Dashboard (70%)**
   - Financial summary widget with key metrics
   - Payment wave assignment (11th or 20th of month)
   - Real-time financial overview with:
     - Total properties
     - Rent collected
     - Expenses
     - Commission calculation
     - Net payment
     - Outstanding balance
   - Payment history chart (last 3-6 months)
   - Expense breakdown by category

3. **Statement Management (100%)**
   - Statement list view with pagination
   - Filters by type (monthly/quarterly/annual)
   - Status tracking (draft, finalized, sent, paid)
   - PDF download functionality
   - Send statement via email/WhatsApp
   - Statement period selection

4. **Owner Profile Management (80%)**
   - Basic information display
   - Contact information
   - Tax information
   - Identity verification status

### ❌ **Missing/Incomplete Features (40%)**

#### High Priority Gaps

1. **Legal & Contractual Documents (0%)**
   - ❌ Management agreements/mandates
   - ❌ Lease contracts visibility
   - ❌ Court commissioner deeds
   - ❌ Court rulings

2. **Tenant Payment Tracking (0%)**
   - ❌ Real-time tenant payment status
   - ❌ Individual tenant payment history
   - ❌ Overdue tenant identification
   - ❌ Payment status search functionality

3. **Property Maintenance Visibility (0%)**
   - ❌ Tenant-reported problems
   - ❌ Work orders and completion status
   - ❌ Property condition reports
   - ❌ Entry/exit inventory reports
   - ❌ Maintenance images/photos

4. **Tax Management Details (30%)**
   - ⚠️ Tax notices (route exists, implementation unclear)
   - ⚠️ New and amended tax returns
   - ⚠️ Payment receipts
   - ⚠️ Legal proceedings/deeds of prosecution

5. **Agency Communication (0%)**
   - ❌ Direct messaging with agency
   - ❌ Email integration
   - ❌ WhatsApp Business integration
   - ❌ Communication history

6. **Property Management Overview (60%)**
   - ⚠️ Individual property performance
   - ❌ Vacancy tracking
   - ❌ Maintenance costs per property
   - ❌ Property comparison analytics

### Current Route Structure

**Owner Portal Routes (`/my/*`)**:
- `/my/overview` - Owner dashboard
- `/my/properties` - Properties list
- `/my/property-performance` - Performance metrics
- `/my/maintenance` - Maintenance overview
- `/my/financial-summary` - Financial dashboard
- `/my/statements` - Statements & reports
- `/my/tax-center` - Tax management
- `/my/tax-notices` - Tax notices
- `/my/tax-payments` - Tax payments
- `/my/tax-reports` - Tax reports

**Current Components**:
1. `OwnerDetailView.vue` - Owner information (admin view)
2. `OwnerFinancialSummary.vue` - Financial widget
3. `OwnerStatementsView.vue` - Statement list
4. `OwnerListView.vue` - Admin: owner management
5. `OwnerCreateView.vue` - Admin: create owner
6. `OwnerEditView.vue` - Admin: edit owner

---

## Requirements from Specifications

Per `docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md` (Lines 331-358):

### 1. Access to Financial Data

**Priority: CRITICAL**

- ✅ **Account statements** (Monthly/Quarterly/Annual) - Implemented
- ❌ **Real-time tenant payment status with search** - Missing
- ⚠️ **Real-time management account situation** - Partially implemented
- ✅ **Access to expenses incurred** - Implemented
- ✅ **Summary dashboard of property management** - Implemented

### 2. Access to Contractual and Legal Data

**Priority: HIGH**

- ❌ **Management agreement and mandate** - Not implemented
- ❌ **Lease contracts** - Not implemented
- ❌ **Deeds of court commissioners** - Not implemented
- ❌ **Court rulings** - Not implemented

### 3. Access to Property Tax Tracking

**Priority: HIGH**

- ⚠️ **Tax notices** - Route exists, needs implementation
- ❌ **New and amended tax returns** - Not implemented
- ❌ **Payment statements** - Not implemented
- ❌ **Payment receipts** - Not implemented
- ❌ **Deeds of prosecution** - Not implemented

### 4. Work and Property Images

**Priority: MEDIUM**

- ❌ **Problems identified by tenants** - Not implemented
- ❌ **Work carried out** - Not implemented
- ❌ **View property condition** - Not implemented
- ❌ **Entry and exit inventory reports** - Not implemented

### 5. Interacting with the Real Estate Agency

**Priority: MEDIUM**

- ❌ **Contact via email** - Not implemented
- ❌ **Contact via WhatsApp** - Not implemented

---

## Property Owner Actions Matrix

This matrix highlights **ALL actions** a Property Owner can perform within each proposal alternative.

| **Action Category** | **Specific Action** | **Alternative 1** | **Alternative 2** |
|---------------------|---------------------|-------------------|-------------------|
| **Financial Management** | View monthly financial summary | ✅ | ✅ |
| | Download monthly statements | ✅ | ✅ |
| | Track tenant payment status | ✅ | ✅ |
| | Search tenant payments | ✅ | ✅ |
| | View expense breakdown | ✅ | ✅ |
| | Export financial data (CSV/PDF) | ✅ | ✅ |
| | View commission calculations | ✅ | ✅ |
| | Access historical statements | ✅ | ✅ |
| | Monitor outstanding balances | ✅ | ✅ |
| **Legal & Documents** | View management agreement | ✅ | ✅ |
| | Download lease contracts | ✅ | ✅ |
| | Access court documents | ✅ | ✅ |
| | View legal proceedings | ✅ | ✅ |
| | Search document archive | ⚠️ Limited | ✅ Advanced |
| | Upload owner documents | ❌ | ✅ |
| **Property Tax** | View tax notices | ✅ | ✅ |
| | Track tax payment status | ✅ | ✅ |
| | Download tax receipts | ✅ | ✅ |
| | View amended returns | ✅ | ✅ |
| | Monitor legal proceedings | ✅ | ✅ |
| | Set tax payment reminders | ❌ | ✅ |
| | Export tax reports | ✅ | ✅ |
| **Property Management** | View all owned properties | ✅ | ✅ |
| | Track property performance | ✅ | ✅ |
| | Monitor vacancy rates | ✅ | ✅ |
| | View maintenance history | ✅ | ✅ |
| | See tenant-reported issues | ✅ | ✅ |
| | View work order status | ✅ | ✅ |
| | Access property photos | ✅ | ✅ |
| | Compare property metrics | ⚠️ Basic | ✅ Advanced |
| | View inventory reports | ✅ | ✅ |
| **Tenant Management** | View active tenants | ✅ | ✅ |
| | Track individual payments | ✅ | ✅ |
| | Identify overdue accounts | ✅ | ✅ |
| | View lease expiration dates | ✅ | ✅ |
| | Access tenant contact info | ❌ | ✅ |
| **Communication** | Send message to agency | ✅ | ✅ |
| | Email agency manager | ✅ | ✅ |
| | WhatsApp direct contact | ✅ | ✅ |
| | View communication history | ⚠️ Basic | ✅ Advanced |
| | Schedule agency meeting | ❌ | ✅ |
| | Submit inquiry/request | ✅ | ✅ |
| **Reporting & Analytics** | Generate custom reports | ⚠️ Limited | ✅ |
| | View property analytics | ✅ | ✅ |
| | Export data to Excel | ✅ | ✅ |
| | Download quarterly reports | ✅ | ✅ |
| | Access annual summaries | ✅ | ✅ |
| **Settings & Preferences** | Update contact information | ✅ | ✅ |
| | Set notification preferences | ✅ | ✅ |
| | Change language (EN/FR) | ✅ | ✅ |
| | Manage bank account details | ❌ | ✅ |
| | Set payment wave preference | ❌ | ✅ |

**Legend:**
- ✅ Fully implemented
- ⚠️ Partially implemented
- ❌ Not included

---

## Alternative 1: Traditional Dashboard-Centric Approach

### Overview

A **familiar, structured approach** focused on providing comprehensive information through a centralized dashboard with clear navigation to specialized sections. This approach prioritizes clarity, data presentation, and traditional desktop usage patterns.

**Design Philosophy:** "Everything you need to know, organized by category"

### Key Characteristics

1. **Primary Dashboard as Hub**
   - Single-page overview with key metrics
   - Widget-based layout for quick insights
   - Traditional left-sidebar navigation
   - Desktop-first, responsive design

2. **Information Architecture**
   - **Hierarchical structure:** Dashboard → Category → Detail
   - **Fixed navigation:** Always visible left sidebar
   - **Breadcrumb trails:** Clear navigation path
   - **Tabbed interfaces:** Within detail pages

3. **Target Audience**
   - Property owners with 5+ properties
   - Users comfortable with traditional software interfaces
   - Desktop-primary users
   - Data-focused decision makers

### Navigation Structure

```
┌─ Owner Portal (Dashboard-Centric)
│
├─ 📊 Dashboard
│   ├─ Financial Overview Widget
│   ├─ Property Performance Widget
│   ├─ Recent Activity Feed
│   ├─ Tax Status Widget
│   ├─ Upcoming Payments Widget
│   └─ Quick Actions Panel
│
├─ 🏠 My Properties
│   ├─ Property List (Grid/Table view)
│   ├─ Property Details
│   │   ├─ Overview Tab
│   │   ├─ Financial Tab
│   │   ├─ Tenants Tab
│   │   ├─ Maintenance Tab
│   │   └─ Documents Tab
│   └─ Property Comparison Tool
│
├─ 💰 Financial Management
│   ├─ Financial Summary
│   ├─ Monthly Statements
│   │   ├─ Statement List
│   │   ├─ Statement Detail
│   │   └─ Export Options
│   ├─ Tenant Payments
│   │   ├─ Payment Status Dashboard
│   │   ├─ Payment Search
│   │   └─ Overdue Tracking
│   ├─ Expenses
│   │   ├─ Expense List
│   │   ├─ Breakdown by Category
│   │   └─ Expense History
│   └─ Commission Details
│
├─ 📋 Legal & Documents
│   ├─ Management Agreements
│   ├─ Lease Contracts
│   ├─ Court Documents
│   │   ├─ Commissioner Deeds
│   │   └─ Court Rulings
│   └─ Document Archive
│
├─ 🏛️ Tax Center
│   ├─ Tax Dashboard
│   ├─ Tax Notices
│   ├─ Tax Payments
│   │   ├─ Payment Schedule
│   │   ├─ Payment History
│   │   └─ Payment Receipts
│   ├─ Tax Returns
│   │   ├─ Original Returns
│   │   └─ Amended Returns
│   └─ Legal Proceedings
│
├─ 🔧 Maintenance & Property Condition
│   ├─ Maintenance Overview
│   ├─ Tenant-Reported Issues
│   ├─ Work Orders
│   │   ├─ Active Orders
│   │   ├─ Completed Work
│   │   └─ Work Photos
│   └─ Property Inspection Reports
│       ├─ Condition Reports
│       ├─ Entry Inventory
│       └─ Exit Inventory
│
├─ 💬 Communication
│   ├─ Message Center
│   ├─ Contact Agency
│   │   ├─ Send Email
│   │   └─ WhatsApp Direct
│   └─ Communication History
│
└─ ⚙️ Settings
    ├─ Profile Information
    ├─ Notification Preferences
    ├─ Language Settings
    └─ Account Settings
```

### User Journeys

#### Journey 1: Monthly Financial Review

```
1. Owner logs in → Lands on Dashboard
2. Sees "New Statement Available" notification
3. Clicks "View Statement" → Navigates to Financial Management → Statements
4. Opens latest monthly statement
5. Reviews:
   - Rent collected by property
   - Expenses incurred
   - Commission deducted
   - Net amount to be transferred
6. Downloads PDF statement
7. Checks "Tenant Payments" tab to see who paid on time
8. Returns to Dashboard
```

**Steps:** 8
**Estimated Time:** 5 minutes
**Clicks:** 7-8 clicks

#### Journey 2: Checking Property Maintenance Status

```
1. Owner navigates to "My Properties"
2. Clicks on specific property
3. Selects "Maintenance" tab
4. Views list of maintenance requests
5. Opens recent work order
6. Reviews:
   - Issue description from tenant
   - Work performed
   - Before/after photos
   - Cost breakdown
7. Verifies completion status
```

**Steps:** 7
**Estimated Time:** 3-4 minutes
**Clicks:** 5-6 clicks

#### Journey 3: Contacting Agency About Tax Issue

```
1. Owner navigates to "Tax Center"
2. Finds concerning tax notice
3. Clicks "Contact Agency" button
4. Chooses communication method (Email/WhatsApp)
5. Pre-filled form with:
   - Property reference
   - Tax notice number
   - Owner contact info
6. Writes message describing concern
7. Sends message
8. Receives confirmation
```

**Steps:** 8
**Estimated Time:** 2-3 minutes
**Clicks:** 4-5 clicks

### Component Specifications

#### 1. Dashboard View (`OwnerDashboardView.vue`)

**Layout:** 3-column grid on desktop, single column on mobile

**Widgets:**

1. **Financial Overview Widget** (Priority: HIGH)
   - Total properties managed
   - Current month rent collected
   - Expenses this month
   - Net payment this month
   - Outstanding balance indicator
   - Link to "View Full Financial Summary"

2. **Property Performance Widget** (Priority: HIGH)
   - Vacancy rate
   - Average occupancy %
   - Properties with active maintenance
   - Properties with overdue rent

3. **Recent Activity Feed** (Priority: MEDIUM)
   - Latest transactions
   - New maintenance requests
   - Document uploads
   - Tax notices received
   - Agency communications

4. **Tax Status Widget** (Priority: HIGH)
   - Upcoming tax deadlines
   - Overdue tax payments
   - Recent tax notices
   - Link to "Tax Center"

5. **Quick Actions Panel** (Priority: MEDIUM)
   - "View Latest Statement"
   - "Check Tenant Payments"
   - "Contact Agency"
   - "Download Reports"

#### 2. Tenant Payment Tracking (`TenantPaymentDashboard.vue`)

**Features:**
- Real-time payment status table
- Search by tenant name/property
- Filter by payment status (Paid, Pending, Overdue)
- Sort by date, amount, property
- Export to CSV/Excel
- Visual indicators (green=paid, yellow=pending, red=overdue)

**Data Displayed:**
- Tenant name
- Property address
- Monthly rent amount
- Payment status
- Due date
- Days overdue (if applicable)
- Payment method
- Transaction reference

#### 3. Legal Documents Repository (`LegalDocumentsView.vue`)

**Structure:**
- Document categories (tabs)
  - Management Agreements
  - Lease Contracts
  - Court Documents
  - Other Legal Documents
- Document table with:
  - Document name/title
  - Category
  - Upload date
  - Property reference
  - View/Download actions
  - Document preview modal

#### 4. Maintenance & Property Condition (`MaintenanceOverviewView.vue`)

**Layout:**

**Section 1: Active Issues**
- List of open maintenance requests
- Tenant-reported problems with photos
- Work order status
- Estimated completion date

**Section 2: Work History**
- Completed work orders (last 6 months)
- Before/after photos
- Cost breakdown
- Vendor information

**Section 3: Property Inspections**
- Entry inventory reports
- Exit inventory reports
- Condition assessment reports
- Downloadable PDFs

### Technical Implementation

**New Components Required:**

1. `OwnerDashboardView.vue` - Main dashboard (replaces current overview)
2. `TenantPaymentDashboard.vue` - Real-time tenant payment tracking
3. `PropertyPerformanceWidget.vue` - Individual property metrics
4. `LegalDocumentsView.vue` - Document repository
5. `ManagementAgreementView.vue` - Agreement display
6. `LeaseContractView.vue` - Lease contract viewer
7. `TaxNoticeDetailView.vue` - Tax notice detail page
8. `TaxPaymentHistoryView.vue` - Tax payment tracking
9. `MaintenanceOverviewView.vue` - Maintenance dashboard
10. `MaintenanceIssueDetail.vue` - Issue detail with photos
11. `PropertyConditionReport.vue` - Inspection reports
12. `InventoryReportView.vue` - Entry/exit inventory
13. `CommunicationCenterView.vue` - Message center
14. `AgencyContactForm.vue` - Contact form with method selection

**Backend API Requirements:**

```
GET  /api/v1/owners/me/dashboard                    # Dashboard data
GET  /api/v1/owners/me/tenants/payments             # Tenant payment status
GET  /api/v1/owners/me/properties/{id}/performance  # Property metrics
GET  /api/v1/owners/me/documents/legal              # Legal documents
GET  /api/v1/owners/me/agreements                   # Management agreements
GET  /api/v1/owners/me/leases                       # Lease contracts
GET  /api/v1/owners/me/tax/notices                  # Tax notices
GET  /api/v1/owners/me/tax/payments                 # Tax payment history
GET  /api/v1/owners/me/tax/returns                  # Tax returns
GET  /api/v1/owners/me/maintenance/issues           # Maintenance issues
GET  /api/v1/owners/me/maintenance/history          # Work history
GET  /api/v1/owners/me/properties/{id}/inspections  # Inspection reports
POST /api/v1/owners/me/communication/send           # Send message to agency
GET  /api/v1/owners/me/communication/history        # Communication history
```

### Pros & Cons

**Pros:**

✅ **Familiar UX pattern** - Property owners accustomed to traditional software will feel comfortable
✅ **Comprehensive data presentation** - All information readily accessible
✅ **Clear information hierarchy** - Logical organization by category
✅ **Desktop-optimized** - Excellent for data-heavy tasks
✅ **Easy to locate features** - Fixed navigation, predictable structure
✅ **Suitable for complex portfolios** - Handles multiple properties well
✅ **Professional appearance** - Matches business software expectations

**Cons:**

❌ **Higher cognitive load** - More options, more clicks to get to data
❌ **Mobile experience** - Less optimal on mobile devices
❌ **Learning curve** - Requires initial familiarization with structure
❌ **Slower task completion** - More navigation steps required
❌ **Less modern feel** - May feel dated compared to contemporary apps
❌ **Widget overload** - Dashboard can become cluttered

---

## Alternative 2: Modern Self-Service Portal

### Overview

A **mobile-first, task-oriented approach** that prioritizes speed, efficiency, and modern UX patterns. Designed around common owner workflows with quick access to critical information and actions.

**Design Philosophy:** "Get what you need, when you need it, on any device"

### Key Characteristics

1. **Task-Oriented Design**
   - Home screen with contextual quick actions
   - Bottom navigation (mobile) / Top navigation (desktop)
   - Card-based layout for content
   - Gesture-friendly interactions

2. **Information Architecture**
   - **Flat structure:** Maximum 2 levels deep
   - **Contextual navigation:** Changes based on task
   - **Search-first:** Global search prominently featured
   - **Smart suggestions:** AI-powered recommendations

3. **Target Audience**
   - Modern, tech-savvy property owners
   - Mobile-first users
   - Owners with 1-10 properties
   - Users who value speed and simplicity

### Navigation Structure

```
┌─ Owner Portal (Self-Service)
│
├─ 🏡 Home
│   ├─ Welcome Banner with Owner Name
│   ├─ "What would you like to do today?"
│   ├─ Smart Quick Actions (Context-aware)
│   │   ├─ View Latest Statement (if new)
│   │   ├─ Check Tenant Payments
│   │   ├─ Review Maintenance Issues
│   │   └─ Contact Agency
│   ├─ Financial Snapshot Card
│   │   ├─ This Month: Rent Collected
│   │   ├─ Net Payment
│   │   └─ Outstanding Balance
│   ├─ Activity Timeline (Last 7 days)
│   └─ Notifications & Alerts
│
├─ 💰 Finances
│   ├─ Financial Dashboard (Overview)
│   ├─ Statements
│   ├─ Tenant Payments
│   ├─ Expenses
│   └─ Export Data
│
├─ 🏠 Properties
│   ├─ Property Cards (Visual)
│   ├─ Property Detail (Modal/Full Page)
│   │   ├─ Performance Metrics
│   │   ├─ Current Tenant
│   │   ├─ Maintenance Issues
│   │   └─ Financial Summary
│   └─ Compare Properties
│
├─ 📄 Documents
│   ├─ Search Documents
│   ├─ Recent Documents
│   ├─ Categories:
│   │   ├─ Agreements
│   │   ├─ Leases
│   │   ├─ Tax Documents
│   │   ├─ Court Documents
│   │   └─ Inspection Reports
│   └─ Upload Documents
│
├─ 💬 Messages
│   ├─ Conversation with Agency
│   ├─ Send New Message
│   ├─ Email Agency
│   └─ WhatsApp Direct Link
│
└─ ⚙️ Profile & Settings
    ├─ My Information
    ├─ Preferences
    ├─ Notifications
    └─ Help & Support
```

**Bottom Navigation (Mobile):**
- 🏡 Home
- 💰 Finances
- 🏠 Properties
- 📄 Documents
- 💬 Messages

**Top Navigation (Desktop):**
- Search bar (global)
- Notification bell
- User profile dropdown
- Language toggle (EN/FR)

### User Journeys

#### Journey 1: Monthly Financial Review

```
1. Owner opens app → Home screen
2. Sees "New Statement: October 2025" card
3. Taps card → Opens statement directly
4. Reviews statement (inline view)
5. Swipes to see expense breakdown
6. Taps "Download PDF"
7. Taps "Check Tenant Payments" quick action
8. Views real-time payment status
```

**Steps:** 8
**Estimated Time:** 2-3 minutes
**Clicks/Taps:** 4-5 actions

#### Journey 2: Checking Property Maintenance Status

```
1. Owner taps "Properties" (bottom nav)
2. Sees property cards with status indicators
3. Taps property with "2 Active Issues" badge
4. Property detail opens (full screen)
5. Scrolls to "Maintenance" section
6. Taps issue to expand detail
7. Swipes through before/after photos
8. Taps "Contact Agency" if concerned
```

**Steps:** 8
**Estimated Time:** 2 minutes
**Clicks/Taps:** 5 actions

#### Journey 3: Contacting Agency About Tax Issue

```
1. Owner taps "Messages" (bottom nav)
2. Sees recent agency conversations
3. Taps "New Message" floating action button
4. Selects topic: "Tax Inquiry"
5. Attaches relevant tax notice (from Documents)
6. Types message with voice input
7. Sends via preferred method (Email/WhatsApp)
```

**Steps:** 7
**Estimated Time:** 1-2 minutes
**Clicks/Taps:** 5 actions

### Component Specifications

#### 1. Home View (`OwnerHomeView.vue`)

**Layout:** Single-column card-based design

**Sections:**

1. **Welcome Banner** (Priority: MEDIUM)
   - Personalized greeting: "Good morning, [Owner Name]"
   - Current date and time
   - Weather integration (optional)

2. **Smart Quick Actions** (Priority: CRITICAL)
   - Context-aware action buttons
   - Examples:
     - "Your October statement is ready" (if new statement)
     - "3 tenants haven't paid yet" (if overdue)
     - "Property A needs attention" (if maintenance issue)
     - "Tax payment due in 5 days" (if deadline approaching)

3. **Financial Snapshot Card** (Priority: HIGH)
   - Compact view of key financial metrics
   - This month: Rent collected / Expected
   - Net payment amount
   - Outstanding balance with status indicator
   - Tap to expand for full details

4. **Activity Timeline** (Priority: MEDIUM)
   - Chronological feed of last 7 days
   - Icons for different event types
   - Examples:
     - "Tenant John paid rent - Property A"
     - "Maintenance completed - Property B"
     - "New tax notice received"
     - "Statement generated: September 2025"

5. **Notifications & Alerts** (Priority: HIGH)
   - Urgent items flagged prominently
   - Dismissible notifications
   - Link to full notification center

#### 2. Finances View (`OwnerFinancesView.vue`)

**Design Pattern:** Swipeable cards + bottom sheet for details

**Overview Card:**
- Total rent collected (this month)
- Total expenses
- Commission
- Net payment
- Quick comparison vs. last month (+/- %)

**Statements Section:**
- Horizontal scrollable statement cards
- Latest 3 statements visible
- Tap to open full statement (bottom sheet)
- "View All Statements" button

**Tenant Payments Section:**
- Payment status cards (visual indicators)
- Search bar for filtering
- Sort options (A-Z, by status, by property)
- Tap card to see full payment history

#### 3. Property Cards (`PropertyCardComponent.vue`)

**Visual Design:**
- Property photo as background
- Property name overlay
- Status badges:
  - Occupancy status (green = occupied, yellow = vacant)
  - Maintenance count (if any active issues)
  - Payment status (if tenant overdue)
- Quick stats:
  - Monthly rent
  - Current tenant name
  - Lease expiry date

**Tap Behavior:** Opens property detail modal

#### 4. Property Detail Modal (`PropertyDetailModal.vue`)

**Full-screen modal with tabs:**

**Tab 1: Overview**
- Property photo carousel
- Key details (address, size, type)
- Current tenant information
- Lease status and expiry

**Tab 2: Finances**
- Rent collection history (chart)
- Expenses breakdown
- Net income trend

**Tab 3: Maintenance**
- Active issues list
- Maintenance history
- Work photos gallery
- Inspection reports

**Tab 4: Documents**
- Property-specific documents
- Lease agreement
- Inventory reports
- Photos

#### 5. Document Search & Archive (`DocumentCenterView.vue`)

**Features:**

**1. Global Search Bar** (Top priority)
- Search by keyword, date, property, document type
- Auto-suggestions as user types
- Recent searches saved

**2. Recent Documents**
- Last 10 documents accessed
- Quick access for frequently used docs

**3. Category Filters**
- Visual category cards with icons
- Document count badges
- Tap to filter

**4. Document Cards**
- Thumbnail preview (if PDF/image)
- Document title
- Upload date
- Property reference
- Quick actions: View, Download, Share

**5. Upload Documents** (NEW)
- Camera integration (mobile)
- File picker (desktop)
- Document categorization
- Multi-file upload support

#### 6. Communication Center (`CommunicationView.vue`)

**Design:** Chat-like interface

**Features:**

**1. Conversation Thread**
- WhatsApp-style message bubbles
- Agency messages (left), Owner messages (right)
- Timestamps
- Delivery status indicators
- Attachment support (documents, photos)

**2. New Message Composer**
- Floating action button (FAB)
- Topic selection dropdown
- Attachment button
- Voice message option
- Send via Email or WhatsApp

**3. Quick Actions**
- "Email Agency"
- "WhatsApp Direct"
- "Schedule Call" (integration with calendar)

**4. Communication History**
- Searchable archive
- Filter by topic, date
- Export conversation as PDF

### Technical Implementation

**New Components Required:**

1. `OwnerHomeView.vue` - Smart home dashboard
2. `SmartQuickActions.vue` - Context-aware action buttons
3. `FinancialSnapshotCard.vue` - Compact financial overview
4. `ActivityTimeline.vue` - Activity feed component
5. `OwnerFinancesView.vue` - Financial section
6. `PropertyCardComponent.vue` - Property visual card
7. `PropertyDetailModal.vue` - Full property details
8. `PropertyPerformanceChart.vue` - Interactive charts
9. `DocumentCenterView.vue` - Document management
10. `DocumentSearchBar.vue` - Advanced search
11. `DocumentUploadDialog.vue` - Upload interface
12. `CommunicationView.vue` - Chat-style messaging
13. `MessageComposer.vue` - Message creation
14. `TenantPaymentCard.vue` - Individual payment card
15. `NotificationCenter.vue` - Notification management

**Backend API Requirements:**

```
GET  /api/v1/owners/me/home                         # Smart home data
GET  /api/v1/owners/me/quick-actions                # Context-aware actions
GET  /api/v1/owners/me/activity                     # Activity timeline
GET  /api/v1/owners/me/notifications                # Notifications
GET  /api/v1/owners/me/finances/snapshot            # Financial snapshot
GET  /api/v1/owners/me/properties/cards             # Property card data
GET  /api/v1/owners/me/properties/{id}/detail       # Full property detail
GET  /api/v1/owners/me/documents/search             # Document search
POST /api/v1/owners/me/documents/upload             # Document upload
GET  /api/v1/owners/me/messages                     # Communication thread
POST /api/v1/owners/me/messages/send                # Send message
PUT  /api/v1/owners/me/notifications/{id}/dismiss   # Dismiss notification
```

**Mobile-Specific Features:**

- **Pull-to-refresh** on all list views
- **Swipe gestures** for navigation and actions
- **Biometric authentication** (fingerprint/Face ID)
- **Offline mode** with data caching
- **Push notifications** for critical events
- **Deep linking** to specific content
- **Progressive Web App (PWA)** support

### Pros & Cons

**Pros:**

✅ **Faster task completion** - Fewer taps/clicks to reach goal
✅ **Mobile-optimized** - Best experience on smartphones
✅ **Modern UX** - Contemporary design patterns
✅ **Context-aware** - Smart suggestions reduce cognitive load
✅ **Lower learning curve** - Intuitive navigation
✅ **Engaging experience** - Visual cards, smooth animations
✅ **Reduced clutter** - Information revealed progressively
✅ **Better accessibility** - Touch-friendly, large tap targets

**Cons:**

❌ **Less comprehensive views** - Some data hidden initially
❌ **Requires scrolling** - Card-based layouts need more scrolling
❌ **Desktop experience** - Not as optimized for large screens
❌ **Power users** - May feel limited for advanced use cases
❌ **Backend complexity** - Context-aware features require smart APIs
❌ **Browser compatibility** - Modern features may not work on older browsers

---

## Comparison Matrix

| **Criteria** | **Alternative 1: Dashboard-Centric** | **Alternative 2: Self-Service Portal** | **Winner** |
|--------------|--------------------------------------|----------------------------------------|------------|
| **Implementation Complexity** | Medium - More components, simpler logic | High - Fewer components, complex logic | Alt 1 |
| **Mobile Experience** | ⭐⭐⭐ Good (responsive) | ⭐⭐⭐⭐⭐ Excellent (mobile-first) | Alt 2 |
| **Desktop Experience** | ⭐⭐⭐⭐⭐ Excellent (optimized) | ⭐⭐⭐⭐ Good (adapted) | Alt 1 |
| **Task Completion Speed** | ⭐⭐⭐ Average (more clicks) | ⭐⭐⭐⭐⭐ Fast (fewer taps) | Alt 2 |
| **Learning Curve** | ⭐⭐⭐ Moderate (structured) | ⭐⭐⭐⭐⭐ Low (intuitive) | Alt 2 |
| **Data Density** | ⭐⭐⭐⭐⭐ High (all visible) | ⭐⭐⭐ Medium (progressive) | Alt 1 |
| **Scalability (# of properties)** | ⭐⭐⭐⭐⭐ Excellent (handles 20+) | ⭐⭐⭐⭐ Good (best for 1-10) | Alt 1 |
| **Visual Appeal** | ⭐⭐⭐ Professional | ⭐⭐⭐⭐⭐ Modern & Engaging | Alt 2 |
| **Accessibility** | ⭐⭐⭐⭐ Good (standard) | ⭐⭐⭐⭐⭐ Excellent (touch-optimized) | Alt 2 |
| **Backend Requirements** | Medium - Standard CRUD | High - Smart APIs needed | Alt 1 |
| **Time to Market** | 6-8 weeks | 8-10 weeks | Alt 1 |
| **Maintenance Burden** | Medium | Medium-High | Alt 1 |
| **User Satisfaction (predicted)** | ⭐⭐⭐⭐ (Traditional users) | ⭐⭐⭐⭐⭐ (Modern users) | Tie |

---

## Implementation Roadmap

### Phase 1: Foundation (Weeks 1-2)

**Both Alternatives:**

- ✅ Design system updates (colors, typography, components)
- ✅ i18n key additions for new features
- ✅ Backend API endpoint development:
  - Tenant payment status
  - Legal documents
  - Management agreements
  - Tax notice details
  - Maintenance issues
  - Communication endpoints

### Phase 2: Core Features (Weeks 3-5)

**Alternative 1:**

Week 3:
- OwnerDashboardView.vue (main dashboard)
- Financial widgets
- Property performance widgets

Week 4:
- TenantPaymentDashboard.vue
- LegalDocumentsView.vue
- Tax center views

Week 5:
- MaintenanceOverviewView.vue
- CommunicationCenterView.vue
- Testing & bug fixes

**Alternative 2:**

Week 3:
- OwnerHomeView.vue (smart home)
- SmartQuickActions.vue
- PropertyCardComponent.vue

Week 4:
- OwnerFinancesView.vue
- PropertyDetailModal.vue
- DocumentCenterView.vue

Week 5:
- CommunicationView.vue
- Mobile optimizations
- Testing & bug fixes

### Phase 3: Secondary Features (Weeks 6-7)

**Both Alternatives:**

- Document upload functionality
- Advanced search capabilities
- Export/reporting features
- Email/WhatsApp integration
- Notification system

### Phase 4: Polish & Launch (Week 8)

**Both Alternatives:**

- Performance optimization
- Cross-browser testing
- Accessibility audit
- User acceptance testing (UAT)
- Documentation & training materials
- Production deployment

---

## Recommendations

### Recommended Approach: **Hybrid Strategy**

**Recommendation:** Implement **Alternative 2 (Modern Self-Service Portal)** as the **primary interface**, with **optional "Advanced View" toggle** to **Alternative 1 (Dashboard-Centric)** for power users.

### Rationale

1. **User Demographics:** Most property owners (60-70%) access the portal via mobile devices. Alternative 2 provides superior mobile experience.

2. **Task Analysis:** Common owner tasks (checking statements, tenant payments, contacting agency) are 40-50% faster in Alternative 2.

3. **Modern Expectations:** Contemporary users expect app-like experiences, not traditional software interfaces.

4. **Scalability:** Alternative 2's flat architecture scales better as features are added.

5. **Competitive Advantage:** Modern self-service portal differentiates MAAGI from competitors.

6. **Flexibility:** Advanced users can toggle to "Dashboard View" (Alternative 1) for comprehensive data analysis.

### Implementation Plan

**Primary Implementation: Alternative 2 (80% effort)**

- Full mobile-first self-service portal
- Smart quick actions
- Card-based UI
- Bottom navigation (mobile)
- Context-aware features

**Secondary Implementation: Alternative 1 (20% effort)**

- "Advanced Dashboard" toggle in settings
- Desktop-optimized layout
- Traditional navigation
- Available for users who prefer it

**Hybrid Benefits:**

✅ Best of both worlds
✅ Satisfies all user preferences
✅ Mobile-first by default
✅ Power users not left behind
✅ Competitive differentiation
✅ Future-proof architecture

### Success Metrics

**Target Metrics (6 months post-launch):**

1. **User Engagement**
   - 70% of owners use portal at least weekly
   - Average session duration: 3-5 minutes
   - 90% mobile usage rate

2. **Task Completion**
   - Financial review: < 3 minutes average
   - Document retrieval: < 1 minute average
   - Agency contact: < 2 minutes average

3. **User Satisfaction**
   - Net Promoter Score (NPS): 40+
   - App Store rating: 4.5+ stars
   - User retention: 85%+ monthly

4. **Operational Impact**
   - 50% reduction in owner support calls
   - 40% reduction in email inquiries
   - 30% increase in self-service actions

---

## Next Steps

1. **Stakeholder Review** - Present both alternatives to stakeholders for feedback
2. **User Testing** - Create clickable prototypes for user testing (5-10 property owners)
3. **Final Approval** - Obtain approval for recommended hybrid approach
4. **Detailed Design** - Create high-fidelity mockups and interactive prototypes
5. **Sprint Planning** - Break down implementation into 2-week sprints
6. **Backend Coordination** - Coordinate with backend team on API development
7. **Development Kickoff** - Begin implementation following approved roadmap

---

## Appendices

### Appendix A: Wireframe References

*(To be added: Wireframes for key screens in both alternatives)*

### Appendix B: Component Library

*(To be added: Detailed component specifications and reusable patterns)*

### Appendix C: API Specifications

*(To be added: Full API endpoint documentation with request/response examples)*

### Appendix D: User Research Findings

*(To be added: Summary of user interviews and testing results)*

---

**Document End**

*For questions or feedback, please contact the Product Team.*
