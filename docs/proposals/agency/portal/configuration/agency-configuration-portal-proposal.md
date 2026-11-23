# Agency Configuration Portal - Design Proposal

**Date**: 2025-11-22
**Author**: Claude (AI Assistant)
**Status**: Proposal for Review
**Related Documents**:
- [MAAGI Specifications v2](../../../specifications/000-MAAGI_SPECIFICATIONS-v2.md)
- [Documents Module Proposal](../documents/documents-module-proposal.md)

---

## Executive Summary

This proposal presents **three alternative design approaches** for a comprehensive agency configuration portal that addresses critical missing features in MAAGI's agency administration capabilities. Each approach offers a different user experience philosophy while maintaining feature parity.

### Missing Features Being Addressed

1. **Team Building & Invitations** - Enhanced invitation system with role assignment and onboarding codes
2. **Custom Role Management** - Create custom roles with granular permission control
3. **Notification Configuration Center** - Comprehensive notification settings (Email, SMS, WhatsApp) with scheduling
4. **Document Template Management** - Visual template editor and customization system
5. **Payment Gateway Configuration** - Agency-wide payment method setup (Credit Card, Mobile Money: Orange, Wave, MTN)
6. **General Settings** - Currency, timezone, default language, branding

### Current State Analysis

**What Exists:**
- ✅ Basic user settings (profile, notifications, security, privacy)
- ✅ Role listing and viewing (system roles)
- ✅ Basic team invitation components
- ✅ Notification center (display only)
- ✅ Payment components (renter/owner specific, not agency-wide)

**What's Missing:**
- ❌ Comprehensive team invitation workflow with role assignment
- ❌ Custom role creation with permission builder
- ❌ Agency-wide notification configuration and scheduling
- ❌ Document template management interface
- ❌ Centralized payment gateway configuration
- ❌ Agency branding and customization settings

---

## Table of Contents

1. [Alternative 1: Unified Settings Hub](#alternative-1-unified-settings-hub)
2. [Alternative 2: Modular Configuration Dashboard](#alternative-2-modular-configuration-dashboard)
3. [Alternative 3: Wizard-Based Setup Experience](#alternative-3-wizard-based-setup-experience)
4. [Feature Comparison Matrix](#feature-comparison-matrix)
5. [Implementation Roadmap](#implementation-roadmap)
6. [Recommendations](#recommendations)

---

## Alternative 1: Unified Settings Hub

### Overview

A **single-page settings interface** with vertical navigation on the left and content panels on the right. This approach follows the current `SettingsView.vue` pattern but significantly expands it with agency-specific configurations.

### Design Philosophy

- **Familiarity**: Extends existing settings interface pattern
- **Simplicity**: All settings accessible from one place
- **Context**: Settings remain visible while navigating sections
- **Efficiency**: Quick switching between configuration sections

### Navigation Structure

```
📋 Agency Settings
├── 🏢 General
│   ├── Agency Information
│   ├── Branding & Logo
│   ├── Currency & Timezone
│   └── Default Language
├── 👥 Team Management
│   ├── Team Members
│   ├── Invite Members
│   ├── Pending Invitations
│   └── Roles & Permissions
├── 🔐 Roles & Permissions
│   ├── System Roles (Read-only)
│   ├── Custom Roles
│   ├── Create Custom Role
│   └── Permission Matrix
├── 🔔 Notifications
│   ├── General Notifications
│   ├── Email Configuration
│   ├── SMS Configuration
│   ├── WhatsApp Configuration
│   ├── Recurring Reminders
│   └── Automated Schedules
├── 📄 Documents & Templates
│   ├── Template Library
│   ├── Invoice Templates
│   ├── Lease Templates
│   ├── Statement Templates
│   └── Custom Documents
├── 💳 Payment Configuration
│   ├── Payment Gateways
│   ├── Credit Card (Stripe)
│   ├── Mobile Money (Orange, Wave, MTN)
│   ├── Bank Transfer
│   └── Payment Webhooks
└── 🔒 Security & Privacy
    ├── Two-Factor Authentication
    ├── Session Management
    └── Audit Logs
```

### Key Features

#### 1. Team Management Section

**Invite Members Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│ Team Management > Invite Members                            │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  📧 Invite Team Members                                     │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  Single Invitation                                          │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Email Address *                                     │   │
│  │ [email@example.com                              ]   │   │
│  │                                                     │   │
│  │ Role *                                              │   │
│  │ [Select Role ▼] [Agency Manager]                  │   │
│  │                                                     │   │
│  │ Department (Optional)                               │   │
│  │ [Select Department ▼]                              │   │
│  │                                                     │   │
│  │ Custom Message (Optional)                           │   │
│  │ ┌──────────────────────────────────────────────┐   │   │
│  │ │ Welcome to MAAGI! We're excited to...        │   │   │
│  │ └──────────────────────────────────────────────┘   │   │
│  │                                                     │   │
│  │           [Send Invitation]                         │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ──────────────── OR ────────────────                      │
│                                                             │
│  Bulk Invitations                                           │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📤 Upload CSV File                                  │   │
│  │                                                     │   │
│  │    Drag and drop or [Browse Files]                 │   │
│  │                                                     │   │
│  │    Format: email, role, department, message        │   │
│  │    [Download Template]                              │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Recent Invitations                                         │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Email              Role            Status    Actions│   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ john@example.com   Property Mgr   ⏳ Pending        │   │
│  │                                    [Resend][Revoke] │   │
│  │ sarah@test.com     Accountant     ✅ Accepted       │   │
│  │ mike@demo.com      Agent          ❌ Expired        │   │
│  │                                    [Resend]         │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

**Invitation Email Preview:**
```
Subject: You're invited to join MAAGI Demo Company

Dear [Name],

You've been invited to join MAAGI Demo Company as a [Role].

Your invitation code: ABC-DEF-123-XYZ
This code expires in 7 days.

To accept this invitation, click the link below:
[Accept Invitation]

Or manually enter the code at: https://app.maagi.com/join

[Custom Message from Agency]

Welcome aboard!
```

#### 2. Custom Roles Section

**Permission Builder Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│ Roles & Permissions > Create Custom Role                   │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Basic Information                                          │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Role Name *                                         │   │
│  │ [Custom Property Inspector                      ]   │   │
│  │                                                     │   │
│  │ Role Description                                    │   │
│  │ ┌──────────────────────────────────────────────┐   │   │
│  │ │ Specialized inspector for property quality  │   │   │
│  │ │ assurance and compliance checks              │   │   │
│  │ └──────────────────────────────────────────────┘   │   │
│  │                                                     │   │
│  │ Role Category                                       │   │
│  │ ○ System  ● Agency  ○ External  ○ Service         │   │
│  │                                                     │   │
│  │ UI Profile                                          │   │
│  │ [Select Profile ▼] [PROPERTY_DASHBOARD]           │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Permission Configuration                                   │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  🔍 Search permissions...                                   │
│  [Show all] [By category ▼] [By module ▼]                 │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 🏠 PROPERTY MANAGEMENT                              │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ ☑ Properties                                        │   │
│  │   ☑ View Properties        ☑ Create Properties     │   │
│  │   ☑ Edit Properties        ☐ Delete Properties     │   │
│  │   ☑ View Property Details  ☐ Manage Ownership      │   │
│  │                                                     │   │
│  │ ☑ Property Inspections                              │   │
│  │   ☑ View Inspections       ☑ Create Inspections    │   │
│  │   ☑ Edit Inspections       ☑ Complete Inspections  │   │
│  │   ☐ Delete Inspections     ☑ Upload Photos         │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 💰 FINANCIAL MANAGEMENT                             │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ ☐ Invoices                                          │   │
│  │   ☐ View Invoices          ☐ Create Invoices       │   │
│  │   ☐ Edit Invoices          ☐ Delete Invoices       │   │
│  │                                                     │   │
│  │ ☐ Payments                                          │   │
│  │   ☐ View Payments          ☐ Record Payments       │   │
│  │   ☐ Refund Payments        ☐ Export Reports        │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 🔧 MAINTENANCE                                      │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ ☑ Work Orders                                       │   │
│  │   ☑ View Work Orders       ☐ Create Work Orders    │   │
│  │   ☐ Assign Vendors         ☐ Close Work Orders     │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Permission Summary: 12 of 87 permissions selected         │
│                                                             │
│  [Cancel]                   [Save as Draft] [Create Role]  │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### 3. Notification Configuration Center

**Notification Scheduling Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│ Notifications > Recurring Reminders                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  📅 Automated Notification Schedules                        │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  For Renters                                                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 💰 Rent Payment Reminders                           │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ ✓ Enabled                                            │   │
│  │                                                     │   │
│  │ Send via: ☑ Email ☑ SMS ☑ WhatsApp                │   │
│  │                                                     │   │
│  │ Reminder Schedule:                                  │   │
│  │ ☑ 7 days before due date                           │   │
│  │ ☑ 3 days before due date                           │   │
│  │ ☑ 1 day before due date                            │   │
│  │ ☑ On due date (5th of month)                       │   │
│  │ ☑ 3 days after due date (late notice)             │   │
│  │ ☑ 7 days after due date (urgent)                  │   │
│  │                                                     │   │
│  │ Message Template:                                   │   │
│  │ [View/Edit Template →]                             │   │
│  │                                                     │   │
│  │ [Save Changes]                                      │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📋 Lease Renewal Reminders                          │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ ✓ Enabled                                            │   │
│  │                                                     │   │
│  │ Send via: ☑ Email ☑ SMS ☐ WhatsApp                │   │
│  │                                                     │   │
│  │ Reminder Schedule:                                  │   │
│  │ ☑ 90 days before expiration                        │   │
│  │ ☑ 60 days before expiration                        │   │
│  │ ☑ 30 days before expiration                        │   │
│  │                                                     │   │
│  │ [Save Changes]                                      │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  For Owners                                                 │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📊 Monthly Statement Generation                     │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ ✓ Enabled                                            │   │
│  │                                                     │   │
│  │ Generation Schedule:                                │   │
│  │ ○ Twice monthly (11th & 20th) - Default           │   │
│  │ ○ Monthly (last day of month)                      │   │
│  │ ○ Custom dates: [____] [____]                      │   │
│  │                                                     │   │
│  │ Send via: ☑ Email ☐ SMS ☐ WhatsApp                │   │
│  │                                                     │   │
│  │ Statement Template:                                 │   │
│  │ [Select Template ▼] [Standard Owner Statement]    │   │
│  │                                                     │   │
│  │ Include:                                            │   │
│  │ ☑ Rent collected                                   │   │
│  │ ☑ Expenses incurred                                │   │
│  │ ☑ Commission deducted                              │   │
│  │ ☑ Net payment                                      │   │
│  │ ☑ Property tax summary                             │   │
│  │                                                     │   │
│  │ [Save Changes]                                      │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 🏛️ Property Tax Reminders                           │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ ✓ Enabled                                            │   │
│  │                                                     │   │
│  │ Send via: ☑ Email ☑ SMS ☐ WhatsApp                │   │
│  │                                                     │   │
│  │ Quarterly Payment Deadlines:                        │   │
│  │ ☑ March 15  (30 days before, 7 days before)       │   │
│  │ ☑ June 15   (30 days before, 7 days before)       │   │
│  │ ☑ Sept 15   (30 days before, 7 days before)       │   │
│  │ ☑ Dec 15    (30 days before, 7 days before)       │   │
│  │                                                     │   │
│  │ [Save Changes]                                      │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

**Communication Channel Configuration:**
```
┌─────────────────────────────────────────────────────────────┐
│ Notifications > WhatsApp Configuration                      │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  📱 WhatsApp Business API Setup                             │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  Provider: [Select Provider ▼] [Twilio]                    │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Account SID *                                       │   │
│  │ [AC********************************]                │   │
│  │                                                     │   │
│  │ Auth Token *                                        │   │
│  │ [••••••••••••••••••••••••••••••••]  [Show]        │   │
│  │                                                     │   │
│  │ WhatsApp Number *                                   │   │
│  │ [+225 00 00 00 00 00                            ]   │   │
│  │                                                     │   │
│  │ Webhook URL (Auto-configured)                       │   │
│  │ https://api.maagi.com/webhooks/whatsapp           │   │
│  │                                                     │   │
│  │ Status: 🟢 Connected                                │   │
│  │ Last tested: 2 minutes ago                          │   │
│  │                                                     │   │
│  │ [Test Connection]  [Save Configuration]            │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Message Templates                                          │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  ℹ️  WhatsApp requires pre-approved message templates     │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Template                    Status      Actions     │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ rent_payment_reminder       ✅ Approved  [Edit]     │   │
│  │ lease_renewal_notice        ✅ Approved  [Edit]     │   │
│  │ maintenance_update          ⏳ Pending   [View]     │   │
│  │ payment_confirmation        ✅ Approved  [Edit]     │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  [+ Create New Template]                                    │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### 4. Document Templates Section

**Template Management Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│ Documents & Templates > Template Library                    │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  📚 Document Template Library                               │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  Filter: [All Types ▼] [Active ▼]  🔍 [Search templates...] │
│                                                             │
│  System Templates (Read-only)                               │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📄 Standard Invoice                                 │   │
│  │    Professional invoice with itemized billing       │   │
│  │    Languages: 🇬🇧 English, 🇫🇷 French               │   │
│  │    [Preview] [Clone & Customize]                    │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 📄 Standard Residential Lease                       │   │
│  │    Comprehensive lease agreement for properties     │   │
│  │    Languages: 🇬🇧 English, 🇫🇷 French               │   │
│  │    [Preview] [Clone & Customize]                    │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 📄 Property Management Contract                     │   │
│  │    Agreement between owner and agency               │   │
│  │    Languages: 🇬🇧 English, 🇫🇷 French               │   │
│  │    [Preview] [Clone & Customize]                    │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Custom Templates (Your Agency)                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📄 Luxury Property Invoice                          │   │
│  │    Based on: Standard Invoice                       │   │
│  │    Modified: 2 days ago                             │   │
│  │    Status: ✅ Active (Default)                       │   │
│  │    [Edit] [Preview] [Duplicate] [Deactivate]       │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 📄 Short-term Rental Lease                          │   │
│  │    Based on: Standard Residential Lease             │   │
│  │    Modified: 1 week ago                             │   │
│  │    Status: ✅ Active                                 │   │
│  │    [Edit] [Preview] [Duplicate] [Deactivate]       │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 📄 Monthly Owner Statement (Custom)                 │   │
│  │    Created from scratch                             │   │
│  │    Modified: 3 weeks ago                            │   │
│  │    Status: 📝 Draft                                  │   │
│  │    [Edit] [Preview] [Publish] [Delete]             │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  [+ Create New Template] [Import Template]                 │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

**Template Editor Interface:**
```
┌─────────────────────────────────────────────────────────────┐
│ Edit Template > Luxury Property Invoice                     │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  [Visual Editor] [HTML/CSS Editor] [Preview] [Variables]   │
│                                                             │
│  ┌────────────────────┬────────────────────────────────┐   │
│  │ Components         │ Canvas (A4)                    │   │
│  ├────────────────────┤                                │   │
│  │                    │  ┌──────────────────────────┐  │   │
│  │ Layout             │  │ 🏢 [Agency Logo]         │  │   │
│  │ • Header           │  │ MAAGI Demo Company       │  │   │
│  │ • Content          │  │ 456 Blvd République      │  │   │
│  │ • Footer           │  │ Plateau, Côte d'Ivoire   │  │   │
│  │                    │  │                          │  │   │
│  │ Text               │  │ INVOICE #{{invoice.num}} │  │   │
│  │ • Heading          │  │ Date: {{invoice.date}}   │  │   │
│  │ • Paragraph        │  ├──────────────────────────┤  │   │
│  │ • List             │  │ Bill To:                 │  │   │
│  │                    │  │ {{client.name}}          │  │   │
│  │ Data               │  │ {{client.address}}       │  │   │
│  │ • Variable         │  ├──────────────────────────┤  │   │
│  │ • Table            │  │ Item    Qty  Price  Tot  │  │   │
│  │ • Conditional      │  │ {{#each items}}          │  │   │
│  │                    │  │ {{desc}} {{qty}} {{amt}} │  │   │
│  │ Style              │  │ {{/each}}                │  │   │
│  │ • Watermark        │  ├──────────────────────────┤  │   │
│  │ • Border           │  │ Subtotal: {{subtotal}}   │  │   │
│  │ • Background       │  │ Tax:      {{tax}}        │  │   │
│  │                    │  │ TOTAL:    {{total}} XOF  │  │   │
│  │ [+ Add Component]  │  └──────────────────────────┘  │   │
│  │                    │                                │   │
│  └────────────────────┴────────────────────────────────┘   │
│                                                             │
│  Properties Panel                                           │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Primary Color:  [#1A73E8] 🎨                        │   │
│  │ Secondary Color: [#34A853] 🎨                        │   │
│  │ Font Family:    [Roboto ▼]                          │   │
│  │ Font Size:      [11pt ▼]                            │   │
│  │ Logo Width:     [120px]                             │   │
│  │ Page Size:      [A4 ▼]                              │   │
│  │ Orientation:    ○ Portrait ● Landscape              │   │
│  │ Watermark:      ☑ Draft (50% opacity)               │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  [Cancel] [Save Draft] [Preview PDF] [Publish Template]   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### 5. Payment Configuration Section

**Payment Gateway Setup:**
```
┌─────────────────────────────────────────────────────────────┐
│ Payment Configuration > Payment Gateways                    │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  💳 Payment Methods Configuration                           │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 💳 Credit/Debit Cards (Stripe)                      │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ Status: 🟢 Active                                    │   │
│  │                                                     │   │
│  │ Publishable Key *                                   │   │
│  │ [pk_live_********************************]          │   │
│  │                                                     │   │
│  │ Secret Key *                                        │   │
│  │ [••••••••••••••••••••••••••••••••]  [Show]        │   │
│  │                                                     │   │
│  │ Webhook Secret                                      │   │
│  │ [whsec_************************]                   │   │
│  │                                                     │   │
│  │ Accepted Cards:                                     │   │
│  │ ☑ Visa  ☑ Mastercard  ☑ American Express           │   │
│  │                                                     │   │
│  │ Transaction Fee:                                    │   │
│  │ ○ Pass to customer   ● Absorb by agency            │   │
│  │                                                     │   │
│  │ [Test Connection]  [Save]  [Disable]               │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📱 Orange Money                                      │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ Status: 🟡 Configured, Not Active                   │   │
│  │                                                     │   │
│  │ Merchant Code *                                     │   │
│  │ [OM-CI-MAAGI-001                                ]   │   │
│  │                                                     │   │
│  │ API Username *                                      │   │
│  │ [merchant_api_user                              ]   │   │
│  │                                                     │   │
│  │ API Password *                                      │   │
│  │ [••••••••••••••••••••]  [Show]                    │   │
│  │                                                     │   │
│  │ API Key *                                           │   │
│  │ [********************************]                 │   │
│  │                                                     │   │
│  │ Callback URL (Auto-configured)                      │   │
│  │ https://api.maagi.com/webhooks/orange-money       │   │
│  │                                                     │   │
│  │ Transaction Fee: 1.5% + 100 XOF                    │   │
│  │ ○ Pass to customer   ● Absorb by agency            │   │
│  │                                                     │   │
│  │ [Test Connection]  [Save & Activate]  [Delete]     │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📱 Wave Mobile Money                                 │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ Status: 🔴 Not Configured                            │   │
│  │                                                     │   │
│  │ [Configure Wave]                                    │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 📱 MTN Mobile Money                                  │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ Status: 🔴 Not Configured                            │   │
│  │                                                     │   │
│  │ [Configure MTN]                                     │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 🏦 Bank Transfer                                     │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │ Status: 🟢 Active (Manual)                           │   │
│  │                                                     │   │
│  │ Bank Account Details:                               │   │
│  │ Bank Name:     [Ecobank Côte d'Ivoire          ]   │   │
│  │ Account Name:  [MAAGI Demo Company             ]   │   │
│  │ Account Number: [123456789012                   ]   │   │
│  │ SWIFT/BIC:     [ECOCCIAB                        ]   │   │
│  │                                                     │   │
│  │ Instructions for Customers:                         │   │
│  │ ┌──────────────────────────────────────────────┐   │   │
│  │ │ Please include your invoice number in the    │   │   │
│  │ │ transfer reference. Send proof of payment    │   │   │
│  │ │ to finance@maagi-demo.com                    │   │   │
│  │ └──────────────────────────────────────────────┘   │   │
│  │                                                     │   │
│  │ [Save]  [Disable]                                   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Default Payment Method: [Credit Card (Stripe) ▼]          │
│                                                             │
│  Payment Receipt Settings                                   │
│  ☑ Send automatic receipt after successful payment         │
│  ☑ Include transaction details                             │
│  ☑ Attach payment invoice                                  │
│                                                             │
│  [Save All Changes]                                         │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### 6. General Settings Section

**Agency Information & Branding:**
```
┌─────────────────────────────────────────────────────────────┐
│ General Settings > Agency Information                       │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  🏢 Agency Details                                          │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Agency Name *                                       │   │
│  │ [MAAGI Demo Company                             ]   │   │
│  │                                                     │   │
│  │ Legal Name                                          │   │
│  │ [MAAGI Côte d'Ivoire SARL                       ]   │   │
│  │                                                     │   │
│  │ Registration Number                                 │   │
│  │ [RCCM-12345-A-2024                              ]   │   │
│  │                                                     │   │
│  │ Tax ID / TIN                                        │   │
│  │ [CI-123456789                                   ]   │   │
│  │                                                     │   │
│  │ Contact Email *                                     │   │
│  │ [contact@maagi-demo.com                         ]   │   │
│  │                                                     │   │
│  │ Phone Number *                                      │   │
│  │ [+225 05 00 00 00 00                            ]   │   │
│  │                                                     │   │
│  │ Address *                                           │   │
│  │ [456 Boulevard de la République                 ]   │   │
│  │ [Plateau, Abidjan                               ]   │   │
│  │ [Côte d'Ivoire                                  ]   │   │
│  │                                                     │   │
│  │ Website                                             │   │
│  │ [https://maagi-demo.com                         ]   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  🎨 Branding                                                │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Logo                                                │   │
│  │                                                     │   │
│  │ Current Logo:                                       │   │
│  │ ┌─────────────┐                                    │   │
│  │ │             │                                    │   │
│  │ │   [LOGO]    │  Recommended: 300x100px, PNG       │   │
│  │ │             │  Max size: 2MB                     │   │
│  │ └─────────────┘                                    │   │
│  │                                                     │   │
│  │ [Upload New Logo] [Remove Logo]                    │   │
│  │                                                     │   │
│  │ Primary Brand Color                                 │   │
│  │ [#1A73E8] 🎨                                        │   │
│  │                                                     │   │
│  │ Secondary Brand Color                               │   │
│  │ [#34A853] 🎨                                        │   │
│  │                                                     │   │
│  │ Accent Color                                        │   │
│  │ [#FBBC04] 🎨                                        │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  🌍 Regional Settings                                       │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Default Currency *                                  │   │
│  │ [XOF - West African CFA franc ▼]                   │   │
│  │                                                     │   │
│  │ Additional Currencies                               │   │
│  │ ☑ EUR - Euro                                       │   │
│  │ ☑ USD - US Dollar                                  │   │
│  │ ☐ GHS - Ghanaian Cedi                              │   │
│  │                                                     │   │
│  │ Timezone *                                          │   │
│  │ [Africa/Abidjan (GMT+0) ▼]                         │   │
│  │                                                     │   │
│  │ Default Language *                                  │   │
│  │ [Français (French) ▼]                              │   │
│  │                                                     │   │
│  │ Date Format                                         │   │
│  │ ○ DD/MM/YYYY (31/12/2025)                          │   │
│  │ ● MM/DD/YYYY (12/31/2025)                          │   │
│  │ ○ YYYY-MM-DD (2025-12-31)                          │   │
│  │                                                     │   │
│  │ Number Format                                       │   │
│  │ ● 1,234.56 (International)                         │   │
│  │ ○ 1 234,56 (French)                                │   │
│  │ ○ 1.234,56 (German)                                │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  [Save Changes]                                             │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Advantages

✅ **Familiar Pattern**: Extends existing settings interface
✅ **Quick Navigation**: All settings accessible from single sidebar
✅ **Contextual**: User always knows where they are
✅ **Simple Implementation**: Build on existing `SettingsView.vue`
✅ **Efficient**: No page reloads between sections

### Disadvantages

❌ **Can become cluttered**: Too many options in one place
❌ **Limited visual hierarchy**: Flat structure may be overwhelming
❌ **Scrolling**: Long pages for complex sections
❌ **Less guided**: Users must know what they're looking for

### Use Cases

- **Best for**: Experienced administrators who know the system well
- **Ideal when**: Quick access to specific settings is priority
- **Users**: Technical users, system administrators

---

## Alternative 2: Modular Configuration Dashboard

### Overview

A **card-based dashboard approach** where each configuration area is represented by a prominent card with quick stats, status indicators, and direct action buttons. This approach emphasizes visual organization and progressive disclosure.

### Design Philosophy

- **Visual Hierarchy**: Important settings get prominent placement
- **Progressive Disclosure**: Show overview first, details on demand
- **Action-Oriented**: Direct access to common tasks
- **Status at a Glance**: Quick visual indicators of configuration health

### Dashboard Layout

```
┌─────────────────────────────────────────────────────────────┐
│ ⚙️ Agency Configuration                          [Profile ▼]│
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  🏠 Quick Overview                                          │
│  ┌──────────────┬──────────────┬──────────────┬──────────┐ │
│  │ 👥 Team      │ 🔔 Active    │ 📄 Templates │ 💳 Payments│ │
│  │ 12 members   │ 47 schedules │ 8 custom     │ 3 enabled │ │
│  └──────────────┴──────────────┴──────────────┴──────────┘ │
│                                                             │
│  Configuration Modules                                      │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  Core Settings                                              │
│  ┌──────────────────────────┬──────────────────────────┐   │
│  │ 🏢 Agency Information    │ 👥 Team Management       │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━ │ ━━━━━━━━━━━━━━━━━━━━━━ │   │
│  │ Status: ✅ Complete      │ Status: ⚠️ 3 Pending     │   │
│  │                          │                          │   │
│  │ MAAGI Demo Company       │ 12 Active Members        │   │
│  │ Abidjan, Côte d'Ivoire  │ 3 Pending Invitations   │   │
│  │                          │                          │   │
│  │ Last updated: Today      │ Last invite: 2 days ago  │   │
│  │                          │                          │   │
│  │ [View Details →]         │ [Invite Members]         │   │
│  │                          │ [Manage Team →]          │   │
│  └──────────────────────────┴──────────────────────────┘   │
│                                                             │
│  ┌──────────────────────────┬──────────────────────────┐   │
│  │ 🔐 Roles & Permissions   │ 🌍 Regional Settings     │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━ │ ━━━━━━━━━━━━━━━━━━━━━━ │   │
│  │ Status: ✅ Configured    │ Status: ✅ Complete      │   │
│  │                          │                          │   │
│  │ 7 System Roles           │ Currency: XOF            │   │
│  │ 3 Custom Roles           │ Timezone: Africa/Abidjan │   │
│  │                          │ Language: Français       │   │
│  │ Last modified: 1 week    │                          │   │
│  │                          │ Last updated: 2 weeks    │   │
│  │ [Create Custom Role]     │                          │   │
│  │ [View All Roles →]       │ [Update Settings →]      │   │
│  └──────────────────────────┴──────────────────────────┘   │
│                                                             │
│  Communication & Automation                                 │
│  ┌──────────────────────────┬──────────────────────────┐   │
│  │ 🔔 Notification Center   │ 📱 Communication Channels│   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━ │ ━━━━━━━━━━━━━━━━━━━━━━ │   │
│  │ Status: ⚠️ Incomplete    │ Status: ⚠️ Partial       │   │
│  │                          │                          │   │
│  │ ✅ Email (Configured)    │ ✅ Email (Active)        │   │
│  │ ✅ SMS (Configured)      │ ✅ SMS (Active)          │   │
│  │ ❌ WhatsApp (Not setup)  │ ❌ WhatsApp (Not setup)  │   │
│  │                          │                          │   │
│  │ 47 Active Schedules      │ 234 sent today           │   │
│  │                          │                          │   │
│  │ [Configure WhatsApp]     │ [Setup WhatsApp →]       │   │
│  │ [Manage Schedules →]     │ [View Activity →]        │   │
│  └──────────────────────────┴──────────────────────────┘   │
│                                                             │
│  Documents & Payments                                       │
│  ┌──────────────────────────┬──────────────────────────┐   │
│  │ 📄 Document Templates    │ 💳 Payment Gateways      │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━ │ ━━━━━━━━━━━━━━━━━━━━━━ │   │
│  │ Status: ✅ Ready         │ Status: ⚠️ Action Needed │   │
│  │                          │                          │   │
│  │ 12 System Templates      │ ✅ Stripe (Active)       │   │
│  │ 8 Custom Templates       │ ⚠️ Orange Money (Test)   │   │
│  │                          │ ❌ Wave (Not configured) │   │
│  │ 145 docs generated       │ ❌ MTN (Not configured)  │   │
│  │ this month               │                          │   │
│  │                          │ 42 transactions today    │   │
│  │ [Create Template]        │                          │   │
│  │ [Manage Templates →]     │ [Configure Gateways →]   │   │
│  └──────────────────────────┴──────────────────────────┘   │
│                                                             │
│  Advanced Configuration                                     │
│  ┌──────────────────────────┬──────────────────────────┐   │
│  │ 🔒 Security & Compliance │ 📊 Integration Settings  │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━ │ ━━━━━━━━━━━━━━━━━━━━━━ │   │
│  │ Status: ✅ Secure        │ Status: ℹ️ Optional      │   │
│  │                          │                          │   │
│  │ ✅ 2FA Available         │ API Access               │   │
│  │ ✅ Session timeout: 30m  │ Webhooks                 │   │
│  │ ✅ Audit logs enabled    │ Third-party apps         │   │
│  │                          │                          │   │
│  │ Last security audit:     │ No integrations yet      │   │
│  │ 1 week ago              │                          │   │
│  │                          │                          │   │
│  │ [View Security →]        │ [Explore Integrations →] │   │
│  └──────────────────────────┴──────────────────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Module Detail View Example: Team Management

```
┌─────────────────────────────────────────────────────────────┐
│ ← Back to Configuration      👥 Team Management             │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  📊 Team Overview                                           │
│  ┌──────────────┬──────────────┬──────────────┬──────────┐ │
│  │ Total Members│ Active       │ Pending      │ Roles    │ │
│  │ 12           │ 9            │ 3            │ 10       │ │
│  └──────────────┴──────────────┴──────────────┴──────────┘ │
│                                                             │
│  Quick Actions                                              │
│  [+ Invite Member] [Manage Roles] [Export Team List]       │
│                                                             │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  Active Team Members                   🔍 [Search...]  [⚙️] │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 👤 Name            Role              Dept   Actions │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 👤 John Doe        Agency Admin      -      [•••]  │   │
│  │    john@maagi.com  Last active: Now                │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 👤 Sarah Connor    Property Mgr      Ops    [•••]  │   │
│  │    sarah@maagi.com Last active: 2h ago              │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ 👤 Mike Ross       Finance Mgr       Finance [•••]  │   │
│  │    mike@maagi.com  Last active: Today               │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Pending Invitations                                        │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Email              Role         Sent      Actions   │   │
│  ├─────────────────────────────────────────────────────┤   │
│  │ new@maagi.com      Agent        2d ago    [Resend] │   │
│  │                                            [Revoke] │   │
│  │ jane@demo.com      Accountant   1w ago    [Resend] │   │
│  │                                  ⚠️ Expiring [Revoke]│   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Advantages

✅ **Visual Clarity**: Easy to scan and understand status at a glance
✅ **Action-Oriented**: Direct access to common tasks
✅ **Status Indicators**: Quick identification of incomplete setups
✅ **Flexible Layout**: Cards can be reordered or customized
✅ **Progress Tracking**: Visual indicators show configuration completeness

### Disadvantages

❌ **More Clicks**: Requires navigation to detail views
❌ **Less Compact**: Takes more screen space
❌ **Context Switching**: Harder to compare settings across modules

### Use Cases

- **Best for**: Visual learners, new administrators
- **Ideal when**: Configuration health monitoring is important
- **Users**: All user types, especially non-technical administrators

---

## Alternative 3: Wizard-Based Setup Experience

### Overview

A **step-by-step wizard approach** that guides administrators through agency configuration with a clear progression path. Combines initial setup wizard with ongoing configuration management.

### Design Philosophy

- **Guided Experience**: Step-by-step progression through setup
- **Contextual Help**: In-line explanations and best practices
- **Validation**: Real-time validation and error prevention
- **Progress Tracking**: Clear indication of completion status
- **Flexibility**: Skip optional steps, return to completed steps

### Wizard Flow Structure

```
┌─────────────────────────────────────────────────────────────┐
│ Agency Configuration Wizard                                 │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Progress: ████████░░░░░░░░ 40% Complete                    │
│                                                             │
│  Steps:                                                     │
│  ✅ 1. Agency Information                                   │
│  ✅ 2. Branding & Regional Settings                         │
│  ✅ 3. Team Setup                                           │
│  ▶️  4. Roles & Permissions       ← Current Step            │
│  ⏸️  5. Notification Configuration                          │
│  ⏸️  6. Document Templates                                  │
│  ⏸️  7. Payment Gateways                                    │
│  ⏸️  8. Review & Launch                                     │
│                                                             │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  │
│                                                             │
│  Step 4: Roles & Permissions                                │
│                                                             │
│  📋 Configure user roles and permission levels              │
│                                                             │
│  System roles are pre-configured and cannot be modified.    │
│  You can create custom roles tailored to your agency's     │
│  specific needs.                                            │
│                                                             │
│  System Roles (7)                                           │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ ✅ Platform Administrator                            │   │
│  │ ✅ Agency Administrator                              │   │
│  │ ✅ Agency Manager                                    │   │
│  │ ✅ Property Manager                                  │   │
│  │ ✅ Finance Manager                                   │   │
│  │ ✅ Property Owner                                    │   │
│  │ ✅ Tenant                                            │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Custom Roles                                               │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ No custom roles created yet                          │   │
│  │                                                     │   │
│  │ [+ Create Custom Role]                              │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  💡 Tip: Most agencies start with system roles and add     │
│     custom roles as their team grows.                      │
│                                                             │
│  [← Previous Step]  [Skip This Step]  [Continue →]         │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Step Examples

#### Step 1: Agency Information

```
┌─────────────────────────────────────────────────────────────┐
│ Step 1 of 8: Agency Information                             │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Progress: ██░░░░░░░░░░░░░░ 12.5% Complete                  │
│                                                             │
│  Let's start with your agency's basic information           │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Legal & Business Information                        │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │                                                     │   │
│  │ Agency Name *                                       │   │
│  │ [MAAGI Demo Company                             ]   │   │
│  │ ✅ This name will appear on all documents           │   │
│  │                                                     │   │
│  │ Legal Name                                          │   │
│  │ [MAAGI Côte d'Ivoire SARL                       ]   │   │
│  │ ℹ️ Official registered business name                │   │
│  │                                                     │   │
│  │ Registration Number                                 │   │
│  │ [RCCM-12345-A-2024                              ]   │   │
│  │ ℹ️ Commercial register number                       │   │
│  │                                                     │   │
│  │ Tax ID / TIN                                        │   │
│  │ [CI-123456789                                   ]   │   │
│  │ ℹ️ Required for invoicing and tax reporting         │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Contact Information                                 │   │
│  │ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━│   │
│  │                                                     │   │
│  │ Primary Email *                                     │   │
│  │ [contact@maagi-demo.com                         ]   │   │
│  │ ✅ Valid email format                               │   │
│  │                                                     │   │
│  │ Phone Number *                                      │   │
│  │ [+225] [05 00 00 00 00                          ]   │   │
│  │ ℹ️ Include country code                             │   │
│  │                                                     │   │
│  │ Physical Address *                                  │   │
│  │ Street: [456 Boulevard de la République         ]   │   │
│  │ City:   [Abidjan                                ]   │   │
│  │ State:  [Plateau                                ]   │   │
│  │ Postal: [00225                                  ]   │   │
│  │ Country: [Côte d'Ivoire ▼]                         │   │
│  │                                                     │   │
│  │ Website (Optional)                                  │   │
│  │ [https://maagi-demo.com                         ]   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  * Required fields                                          │
│                                                             │
│  [Save & Continue →]                                        │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### Step 5: Notification Configuration

```
┌─────────────────────────────────────────────────────────────┐
│ Step 5 of 8: Notification Configuration                     │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Progress: ████████████░░░░ 62.5% Complete                  │
│                                                             │
│  Configure how your agency communicates with renters        │
│  and owners                                                 │
│                                                             │
│  Notification Channels                                      │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Select which communication channels to enable:      │   │
│  │                                                     │   │
│  │ ☑ Email                                             │   │
│  │   Status: ✅ Ready (using your domain)              │   │
│  │   [Configure →]                                     │   │
│  │                                                     │   │
│  │ ☑ SMS                                               │   │
│  │   Status: ⚠️ Requires setup                         │   │
│  │   Provider: [Select SMS Provider ▼]                │   │
│  │   [Configure →]                                     │   │
│  │                                                     │   │
│  │ ☐ WhatsApp Business                                │   │
│  │   Status: ❌ Not configured                          │   │
│  │   [Setup Guide →]                                   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Automated Notifications                                    │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 💡 We recommend enabling these essential            │   │
│  │    notifications:                                   │   │
│  │                                                     │   │
│  │ For Renters:                                        │   │
│  │ ☑ Rent payment reminders (7 days, 3 days, 1 day)  │   │
│  │ ☑ Late payment notices                             │   │
│  │ ☑ Lease renewal reminders (60 days before)        │   │
│  │ ☐ Maintenance updates                              │   │
│  │                                                     │   │
│  │ For Owners:                                         │   │
│  │ ☑ Monthly statements (11th & 20th of month)       │   │
│  │ ☑ Property tax reminders (quarterly)               │   │
│  │ ☑ Payment confirmations                            │   │
│  │ ☐ Vacancy alerts                                   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  💡 You can customize these schedules later in settings     │
│                                                             │
│  [← Back]  [Configure Later]  [Save & Continue →]          │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

#### Step 8: Review & Launch

```
┌─────────────────────────────────────────────────────────────┐
│ Step 8 of 8: Review & Launch                                │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Progress: ████████████████ 100% Complete! 🎉              │
│                                                             │
│  Review your configuration before launching                 │
│                                                             │
│  Configuration Summary                                      │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ ✅ Agency Information                    [Edit]     │   │
│  │    MAAGI Demo Company                               │   │
│  │    Abidjan, Côte d'Ivoire                          │   │
│  │                                                     │   │
│  │ ✅ Branding & Settings                   [Edit]     │   │
│  │    Logo: Uploaded                                   │   │
│  │    Currency: XOF                                    │   │
│  │    Language: Français                               │   │
│  │                                                     │   │
│  │ ✅ Team Setup                            [Edit]     │   │
│  │    3 team members invited                           │   │
│  │    7 system roles + 0 custom roles                  │   │
│  │                                                     │   │
│  │ ⚠️ Notification Configuration            [Edit]     │   │
│  │    Email: ✅ Configured                              │   │
│  │    SMS: ⏸️ Skipped                                   │   │
│  │    WhatsApp: ❌ Not configured                       │   │
│  │    8 automated schedules enabled                    │   │
│  │                                                     │   │
│  │ ✅ Document Templates                    [Edit]     │   │
│  │    Using 12 system templates                        │   │
│  │    1 custom template created                        │   │
│  │                                                     │   │
│  │ ✅ Payment Gateways                      [Edit]     │   │
│  │    Stripe: ✅ Active                                 │   │
│  │    Orange Money: ⏸️ In test mode                     │   │
│  │    Bank Transfer: ✅ Active                          │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ⚠️ Recommended Actions Before Launch                      │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 1. Complete SMS configuration for critical alerts   │   │
│  │    [Configure SMS →]                                │   │
│  │                                                     │   │
│  │ 2. Set up WhatsApp Business for better engagement   │   │
│  │    [Setup WhatsApp →]                               │   │
│  │                                                     │   │
│  │ 3. Activate Orange Money production mode            │   │
│  │    [Activate →]                                     │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Next Steps After Launch                                    │
│  • Import your existing properties and tenants              │
│  • Invite additional team members                           │
│  • Create custom roles as needed                            │
│  • Customize notification templates                         │
│  • Set up recurring invoice generation                      │
│                                                             │
│  [← Back]  [Save as Draft]  [🚀 Launch Configuration]      │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Post-Setup Management Dashboard

```
┌─────────────────────────────────────────────────────────────┐
│ Agency Configuration                             [Edit Mode]│
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Configuration Health: 85% ████████████████░░               │
│                                                             │
│  ⚠️ 3 recommended actions                                   │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 1. Configure WhatsApp Business API                  │   │
│  │    Improve communication with 60% of your users     │   │
│  │    [Setup Now →]  [Dismiss]                         │   │
│  │                                                     │   │
│  │ 2. Activate Orange Money production mode            │   │
│  │    Start accepting mobile payments                  │   │
│  │    [Activate →]  [Later]                            │   │
│  │                                                     │   │
│  │ 3. Create custom role for inspectors                │   │
│  │    Better control over property inspections         │   │
│  │    [Create Role →]  [Skip]                          │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  Quick Access                                               │
│  [Team] [Roles] [Notifications] [Templates] [Payments]     │
│                                                             │
│  Recent Configuration Changes                               │
│  • Payment gateway updated - 2 hours ago (by John Doe)      │
│  • New custom template created - Yesterday (by Sarah C.)    │
│  • Team member invited - 2 days ago (by John Doe)           │
│                                                             │
│  [View Full Configuration →]  [Run Setup Wizard Again]     │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Advantages

✅ **Guided Experience**: Perfect for first-time setup
✅ **Contextual Help**: Built-in tips and best practices
✅ **Validation**: Prevents configuration errors
✅ **Progress Tracking**: Clear completion status
✅ **Flexible**: Can skip steps and return later
✅ **Onboarding**: Excellent for new agencies

### Disadvantages

❌ **Linear Flow**: Less flexible for experienced users
❌ **More Steps**: Can feel lengthy for quick changes
❌ **Overhead**: Wizard UI for simple setting changes

### Use Cases

- **Best for**: New agency setup, onboarding
- **Ideal when**: Comprehensive initial configuration needed
- **Users**: New administrators, agencies new to MAAGI

---

## Feature Comparison Matrix

| Feature | Alternative 1:<br/>Unified Hub | Alternative 2:<br/>Modular Dashboard | Alternative 3:<br/>Wizard Setup |
|---------|-------------------------------|--------------------------------------|--------------------------------|
| **Team Invitations** | Single form + list | Card with quick action | Step-by-step wizard |
| **Custom Roles** | Permission builder panel | Modal permission editor | Guided role creation |
| **Notification Config** | Nested settings pages | Dedicated module card | Multi-step configuration |
| **Document Templates** | List + inline editor | Card library + editor | Template selection wizard |
| **Payment Setup** | Gateway configuration tabs | Individual gateway cards | Payment method wizard |
| **General Settings** | Settings group | Quick edit cards | Initial setup wizard |
| | | | |
| **Learning Curve** | Low (familiar pattern) | Medium (visual discovery) | Low (guided) |
| **Setup Time** | Fast for power users | Medium | Longer but thorough |
| **Ongoing Management** | Efficient | Very efficient | Requires exit to dashboard |
| **Visual Appeal** | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| **Mobile Friendly** | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| **Status Visibility** | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| **Quick Access** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐ |
| **Error Prevention** | ⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| | | | |
| **Best For** | Experienced admins | All user types | New agencies |
| **Implementation Complexity** | Low | Medium | High |

---

## Implementation Roadmap

### Phase 1: Foundation (Weeks 1-4)

**Common Components (All Alternatives):**

1. **Team Invitation System**
   - Create invitation service and API integration
   - Build invitation form component
   - Implement invitation list with filters
   - Add bulk invitation upload
   - Create email templates for invitations
   - Build acceptance workflow

2. **Role Permission Builder**
   - Design permission data structure
   - Create permission grouping component
   - Build permission matrix view
   - Implement role creation/edit workflow
   - Add role assignment interface

3. **Base Configuration Services**
   - Create configuration API services
   - Build validation utilities
   - Implement state management (Pinia stores)
   - Create shared configuration components

### Phase 2: Communication & Notifications (Weeks 5-8)

4. **Notification Configuration Center**
   - Build channel configuration components (Email, SMS, WhatsApp)
   - Create schedule builder interface
   - Implement template management
   - Build notification preview system
   - Create testing & validation tools

5. **Communication Channel Integration**
   - WhatsApp Business API integration
   - SMS provider integration (Twilio, etc.)
   - Email service configuration
   - Webhook management system
   - Message template editor

### Phase 3: Documents & Payments (Weeks 9-12)

6. **Document Template Management**
   - Template library interface
   - Visual template editor (Handlebars-based)
   - Template preview system
   - Variable mapping interface
   - Multi-language template support

7. **Payment Gateway Configuration**
   - Stripe integration interface
   - Mobile Money setup (Orange, Wave, MTN)
   - Bank transfer configuration
   - Payment method testing tools
   - Webhook configuration
   - Transaction fee management

### Phase 4: General Settings & Polish (Weeks 13-16)

8. **General Settings**
   - Agency information management
   - Branding and logo upload
   - Regional settings (currency, timezone, language)
   - Date/number format configuration

9. **Alternative-Specific Implementation**
   - **Alt 1**: Extend existing `SettingsView.vue` with new sections
   - **Alt 2**: Build card-based dashboard with module cards
   - **Alt 3**: Create wizard flow system and step components

10. **Testing & Refinement**
    - End-to-end testing
    - User acceptance testing
    - Performance optimization
    - Accessibility compliance (WCAG 2.1 AA)
    - Mobile responsiveness
    - i18n validation (French/English)

### Alternative-Specific Effort Estimates

| Implementation Aspect | Alt 1: Hub | Alt 2: Dashboard | Alt 3: Wizard |
|----------------------|------------|------------------|---------------|
| Frontend Development | 8 weeks | 10 weeks | 12 weeks |
| Backend Integration | 6 weeks | 6 weeks | 6 weeks |
| Testing | 2 weeks | 3 weeks | 3 weeks |
| Documentation | 1 week | 1 week | 2 weeks |
| **Total Estimated Time** | **16-17 weeks** | **19-20 weeks** | **22-23 weeks** |

---

## Recommendations

### Primary Recommendation: Hybrid Approach

**Combine Alternative 2 (Modular Dashboard) for ongoing management with Alternative 3 (Wizard) for initial setup:**

```
New Agency Onboarding:
1. Run comprehensive setup wizard (Alternative 3)
2. After completion, redirect to modular dashboard (Alternative 2)

Existing Agencies:
1. Land directly on modular dashboard (Alternative 2)
2. Quick access to all configuration modules
3. Visual health indicators guide improvements
```

### Why This Hybrid Approach?

✅ **Best of Both Worlds**
- Guided setup for new agencies (reduces errors, improves completion rate)
- Efficient management for ongoing operations (visual, action-oriented)

✅ **User Journey Alignment**
- New admins need guidance → Wizard excels here
- Experienced admins need speed → Dashboard excels here

✅ **Progressive Disclosure**
- Wizard prevents overwhelm during setup
- Dashboard provides comprehensive access post-setup

✅ **Flexibility**
- "Run setup wizard again" option available from dashboard
- Individual modules can be re-configured via wizard-style flows

### Implementation Priority Order

**Phase 1 - Critical (Must-Have):**
1. Team Invitation System with role assignment
2. Custom Role Creation with permission builder
3. Basic notification configuration (Email + SMS)
4. Payment gateway setup (Stripe + Mobile Money)
5. General settings (Currency, timezone, language)

**Phase 2 - Important (Should-Have):**
6. WhatsApp Business integration
7. Advanced notification scheduling
8. Document template management
9. Notification template customization
10. Branding customization

**Phase 3 - Enhancement (Nice-to-Have):**
11. Bulk operations and imports
12. Advanced analytics on configuration
13. Configuration export/import
14. Multi-agency management (for platform admins)
15. Custom integration webhooks

### Alternative Selection Guide

**Choose Alternative 1 (Unified Hub) if:**
- Your team is already familiar with settings-based interfaces
- You prioritize quick access over visual appeal
- You have experienced administrators
- You want faster development timeline (16-17 weeks)

**Choose Alternative 2 (Modular Dashboard) if:**
- Visual status indicators are important
- You have diverse user skill levels
- Configuration health monitoring is a priority
- You want the most modern, appealing interface

**Choose Alternative 3 (Wizard Setup) if:**
- You're targeting new agencies with no prior system
- Guided onboarding is critical
- You can invest in longer development time (22-23 weeks)
- You want to minimize configuration errors

**Choose Hybrid (Alternative 2 + 3) if:**
- You want optimal user experience for all scenarios
- You can allocate resources for comprehensive implementation
- You prioritize both onboarding and ongoing efficiency
- You're building for long-term platform growth

---

## Success Metrics

### Configuration Completion Rate
- **Target**: 85% of agencies complete all critical configuration
- **Measurement**: Track wizard completion, incomplete sections in dashboard

### Time to First Productive Use
- **Target**: Agency sends first invoice within 48 hours of signup
- **Measurement**: Time from signup to first generated document

### Feature Adoption
- **Target**: 70% adoption of notification schedules within 30 days
- **Measurement**: Active notification schedules / total agencies

### Support Tickets Reduction
- **Target**: 40% reduction in configuration-related support tickets
- **Measurement**: Compare pre/post implementation support volume

### User Satisfaction
- **Target**: 4.5/5 satisfaction rating on configuration experience
- **Measurement**: Post-setup survey, NPS score

---

## Appendices

### Appendix A: Mockup Files

All mockups referenced in this proposal are available in:
- `/docs/proposals/agency-portal/configuration/mockups/`

### Appendix B: Technical Specifications

Detailed technical specifications for each feature:
- API endpoint definitions
- Database schema changes
- Service integration requirements
- Security considerations

Available in separate technical documentation.

### Appendix C: User Research

Based on analysis of:
- Current user feedback from `MAAGI Demo Company` tenant
- Specification requirements from `000-MAAGI_SPECIFICATIONS-v2.md`
- Documents module proposal architecture
- Industry best practices for SaaS configuration

---

**Next Steps:**
1. Review proposal with stakeholders
2. Select preferred alternative (or hybrid approach)
3. Validate technical feasibility with backend team
4. Create detailed implementation plan
5. Begin Phase 1 development

**Questions? Contact:**
- Product Team for feature prioritization
- Technical Team for implementation details
- UX Team for mockup refinements
