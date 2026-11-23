# Agency Onboarding - Final v2 (Team-First + Bulk Import)

## Real-World Agency Workflow

### Key Insights
1. **Admin builds team first** - Delegates work to specialists
2. **Team handles operations** - Property managers add owners/properties
3. **Bulk import for migration** - Agencies switching from other systems
4. **Role-based workflow** - Different users have different responsibilities

---

## Updated Modern Flow

### Step 1: Welcome & Context
**URL**: `/signup`

```
┌─────────────────────────────────────────┐
│          Welcome to MAAGI 👋            │
│   The modern way to manage properties   │
│                                         │
│  Let's get you set up in 60 seconds    │
│                                         │
│  First, what best describes you?       │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏢 I run a property agency       │   │
│  │    Manage properties for owners  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏠 I own rental properties       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 👤 I'm a renter                  │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

### Step 2: Modern Authentication Options
**URL**: `/signup/agency`

```
┌─────────────────────────────────────────┐
│     Great! Let's create your agency     │
│                                         │
│  Sign up with:                         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🔐 Continue with Passkey         │   │
│  │    (Face ID, Touch ID, or Key)   │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 📧 Continue with Email           │   │
│  │    (Magic link - no password)    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🔵 Continue with Google          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🔷 Continue with Microsoft       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ─────────── or ───────────            │
│                                         │
│  Other sign-in options ▼               │
│  • Password-based login                │
└─────────────────────────────────────────┘
```

**Passkey Flow** (if passkey selected):
```
┌─────────────────────────────────────────┐
│     Set Up Your Passkey                 │
│                                         │
│  What's your email?                    │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Next, we'll use your device's         │
│  built-in security to create a         │
│  passkey (Face ID, Touch ID, etc.)     │
│                                         │
│  ✅ More secure than passwords         │
│  ✅ Faster sign-in                     │
│  ✅ Works across your devices          │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Create Passkey →               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Use a different method]              │
└─────────────────────────────────────────┘
```

**After clicking "Create Passkey"** → Browser prompts for Face ID/Touch ID/Security Key → Auto-authenticated

**Magic Link Flow** (if email selected):
- User enters email
- Receives magic link
- Clicks link → Auto-authenticated

---

### Step 3: Quick Setup (3 Screens)
**URL**: `/welcome` (User authenticated!)

#### Screen 3.1: Agency Basics
```
┌─────────────────────────────────────────┐
│  🎉 You're in! Let's set up your agency │
│                                         │
│  Step 1 of 3: The Basics               │
│  ━━━━━━━━━━░░░░░░░░░░░░░░ 33%         │
│                                         │
│  What should we call your agency?      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Acme Property Management         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Your name?                            │
│                                         │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ John        │  │ Smith           │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Next →                   │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

#### Screen 3.2: Choose Plan
```
┌─────────────────────────────────────────┐
│  Step 2 of 3: Choose Your Plan         │
│  ━━━━━━━━━━━━━━━━━━░░░░░░ 66%         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Starter                        │   │
│  │   • Up to 50 properties          │   │
│  │   • 5 team members               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Professional (Recommended)     │   │
│  │   • Up to 500 properties         │   │
│  │   • Unlimited team members       │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Enterprise                     │   │
│  │   • Unlimited everything         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Next →                   │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

#### Screen 3.3: Team Size (NEW!)
```
┌─────────────────────────────────────────┐
│  Step 3 of 3: Your Team                │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━ 100%     │
│                                         │
│  How many people are on your team?     │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Just me (for now)              │   │
│  │   I'll add team members later    │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● I have a team (2-10 people)    │   │
│  │   I'll invite them next          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Large team (10+ people)        │   │
│  │   I'll set up team structure     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  💡 Your team can handle data entry,   │
│     migration, and daily operations    │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Complete Setup →               │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

---

### Step 4: Dashboard with Personalized Onboarding
**URL**: `/dashboard`

#### Scenario A: Has Team (Most Common)
```
┌─────────────────────────────────────────────────────────────┐
│ [MAAGI] Acme Property  [Search]  [Notifications] [Profile ▼]│
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌────────────────────────────────────────────────────┐    │
│  │ 👋 Welcome, John! Here's your setup path:         │    │
│  │                                                     │    │
│  │  Recommended workflow for teams:                   │    │
│  │                                                     │    │
│  │  1️⃣  Build Your Team First                        │    │
│  │      ┌──────────────────────────────────────┐     │    │
│  │      │ 👥 Invite Team Members            → │     │    │
│  │      │                                      │     │    │
│  │      │ Invite property managers, finance,   │     │    │
│  │      │ and other staff to collaborate       │     │    │
│  │      └──────────────────────────────────────┘     │    │
│  │                                                     │    │
│  │  2️⃣  Then Choose Your Approach                    │    │
│  │                                                     │    │
│  │      Your team can:                                │    │
│  │      • Import existing data (CSV upload)           │    │
│  │      • Add owners & properties manually            │    │
│  │      • Delegate work by role                       │    │
│  │                                                     │    │
│  │  [Start with Team Setup]                          │    │
│  └────────────────────────────────────────────────────┘    │
│                                                             │
│  Dashboard Stats (Empty State)                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │ Team Members │  │ Owners       │  │ Properties   │     │
│  │     1        │  │     0        │  │     0        │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
```

#### Scenario B: Solo + Starting Fresh
```
┌─────────────────────────────────────────────────────────────┐
│  ┌────────────────────────────────────────────────────┐    │
│  │ 👋 Welcome, John! Let's add your first data       │    │
│  │                                                     │    │
│  │  Quick Start:                                      │    │
│  │                                                     │    │
│  │  1️⃣  ┌──────────────────────────────────────┐     │    │
│  │      │ 👤 Add Your First Owner           → │     │    │
│  │      │ Property owners are your clients     │     │    │
│  │      └──────────────────────────────────────┘     │    │
│  │                                                     │    │
│  │  2️⃣  ┌──────────────────────────────────────┐     │    │
│  │      │ 🏠 Add a Property                 → │     │    │
│  │      │ Link it to the owner                │     │    │
│  │      └──────────────────────────────────────┘     │    │
│  │                                                     │    │
│  │  3️⃣  ┌──────────────────────────────────────┐     │    │
│  │      │ 📝 Create a Lease                 → │     │    │
│  │      │ Start managing rentals              │     │    │
│  │      └──────────────────────────────────────┘     │    │
│  │                                                     │    │
│  │  Growing? Invite team members anytime             │    │
│  │  [Invite Team]                                    │    │
│  └────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────┘
```

---

### Feature 1: Team Invitation Flow
**Modal triggered from dashboard**

```
┌─────────────────────────────────────────┐
│  Invite Your Team                   [×] │
│                                         │
│  Build your team to delegate work      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Email addresses                  │   │
│  │ jane@acme.com                    │   │
│  │ mike@acme.com                    │   │
│  │ sarah@acme.com                   │   │
│  └─────────────────────────────────┘   │
│  Separate multiple emails with commas  │
│                                         │
│  Assign roles:                         │
│                                         │
│  jane@acme.com                         │
│  ┌─────────────────────────────────┐   │
│  │ [Property Manager          ▼]    │   │
│  └─────────────────────────────────┘   │
│  • Can add owners, properties, leases  │
│                                         │
│  mike@acme.com                         │
│  ┌─────────────────────────────────┐   │
│  │ [Finance Manager           ▼]    │   │
│  └─────────────────────────────────┘   │
│  • Can manage payments, invoices       │
│                                         │
│  sarah@acme.com                        │
│  ┌─────────────────────────────────┐   │
│  │ [Leasing Agent             ▼]    │   │
│  └─────────────────────────────────┘   │
│  • Can create leases, communicate      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Send Invitations               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  💡 They'll receive email invites and  │
│     can start working immediately      │
└─────────────────────────────────────────┘
```

**After sending invites**:
```
┌─────────────────────────────────────────┐
│  ✅ Team Invitations Sent!              │
│                                         │
│  3 team members invited:                │
│  • jane@acme.com (Property Manager)    │
│  • mike@acme.com (Finance Manager)     │
│  • sarah@acme.com (Leasing Agent)      │
│                                         │
│  What's next?                          │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  Import your existing data    →  │   │
│  │  (Bulk upload owners/properties) │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  Start adding data manually   →  │   │
│  │  (You or your team can add)      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Go to Dashboard]                     │
└─────────────────────────────────────────┘
```

---

### Feature 2: Bulk Import Flow (Migration Support)
**Modal triggered from dashboard**

```
┌─────────────────────────────────────────┐
│  Import Your Data                   [×] │
│                                         │
│  Migrating from another system?        │
│  Import all your data at once          │
│                                         │
│  Step 1: Download our templates        │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 📄 Download Templates:           │   │
│  │                                  │   │
│  │ • [Owners Template.csv]          │   │
│  │ • [Properties Template.csv]      │   │
│  │ • [Leases Template.csv]          │   │
│  │ • [Tenants Template.csv]         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Step 2: Fill in your data             │
│  Use Excel, Google Sheets, or any      │
│  spreadsheet software                  │
│                                         │
│  Step 3: Upload completed files        │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Drag files here or click to browse │
│  │                                  │   │
│  │   📊 Drop your CSV files here    │   │
│  │                                  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Files uploaded:                       │
│  • owners.csv (25 rows) ✓              │
│  • properties.csv (48 rows) ✓          │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Preview & Import →             │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Need help? Watch tutorial video]     │
└─────────────────────────────────────────┘
```

**Import Preview & Validation**:
```
┌─────────────────────────────────────────┐
│  Import Preview                     [×] │
│                                         │
│  We found:                             │
│  • 25 owners                           │
│  • 48 properties                       │
│  • 42 leases                           │
│                                         │
│  ✅ Validation Results:                │
│                                         │
│  Owners (25 records)                   │
│  ✓ 25 valid                            │
│  ⚠️ 0 warnings                          │
│  ❌ 0 errors                            │
│                                         │
│  Properties (48 records)               │
│  ✓ 46 valid                            │
│  ⚠️ 2 warnings (missing optional fields)│
│  ❌ 0 errors                            │
│                                         │
│  [View Details]                        │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  Import All Data                 │   │
│  │  (This may take a minute)        │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Cancel] [Fix Issues First]           │
└─────────────────────────────────────────┘
```

**Import Progress**:
```
┌─────────────────────────────────────────┐
│  Importing Your Data...             [×] │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  [████████████████░░░░] 75%      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ✅ Imported 25 owners                 │
│  ✅ Imported 48 properties             │
│  ⏳ Importing leases... (42/48)        │
│                                         │
│  Please don't close this window        │
└─────────────────────────────────────────┘
```

**Import Complete**:
```
┌─────────────────────────────────────────┐
│  ✅ Import Complete!                    │
│                                         │
│  Successfully imported:                │
│  • 25 owners                           │
│  • 48 properties                       │
│  • 42 leases                           │
│  • 38 tenants                          │
│                                         │
│  Your data is now in MAAGI!            │
│                                         │
│  Next steps:                           │
│  • Review imported data                │
│  • Invite owners to portal             │
│  • Set up automated workflows          │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   View My Properties →           │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Download Import Report]              │
└─────────────────────────────────────────┘
```

---

## Updated Onboarding Paths

### Path 1: Team-First (Recommended for Agencies)
```
1. ✅ Create account (magic link)
2. ✅ Basic setup (name, plan)
3. ✅ Indicate team size & migration status
4. ➡️ Dashboard shows team-first workflow
5. 👥 Invite team members (with roles)
6. 📊 Choose: Bulk import OR manual entry

   Option A: Bulk Import
   7a. Download templates
   8a. Upload CSV files
   9a. Preview & validate
   10a. Import complete! ✅

   Option B: Manual Entry (Delegated)
   7b. Team members add owners
   8b. Team members add properties
   9b. Team members create leases
```

### Path 2: Solo-First (For Individual Users)
```
1. ✅ Create account
2. ✅ Basic setup
3. ✅ Indicate "just me" + starting fresh
4. ➡️ Dashboard shows individual workflow
5. 👤 Add first owner
6. 🏠 Add property (linked to owner)
7. 📝 Create lease (optional)
8. 👥 Invite team later (as needed)
```

### Path 3: Migration-Focus (For Switchers)
```
1. ✅ Create account
2. ✅ Basic setup
3. ✅ Indicate migration
4. ➡️ Dashboard highlights bulk import
5. 📥 Download templates
6. 📊 Prepare data in spreadsheets
7. 📤 Upload CSV files
8. ✅ Import validated data
9. 👥 Invite team (optional)
10. 🎉 Start managing!
```

---

## Role-Based Workflow After Setup

### Agency Admin (John)
**Can do everything:**
- ✅ Invite team members
- ✅ Manage billing & subscription
- ✅ Configure agency settings
- ✅ View all data
- ✅ Bulk import/export
- ✅ Assign permissions

### Property Manager (Jane)
**Operational focus:**
- ✅ Add/edit owners
- ✅ Add/edit properties
- ✅ Create/manage leases
- ✅ Communicate with owners/tenants
- ❌ Cannot manage billing
- ❌ Cannot delete agency

### Finance Manager (Mike)
**Financial focus:**
- ✅ Manage invoices & payments
- ✅ Generate financial reports
- ✅ Track expenses
- ✅ View all properties
- ❌ Cannot modify properties
- ❌ Cannot manage team

### Leasing Agent (Sarah)
**Customer-facing:**
- ✅ Create lease agreements
- ✅ Communicate with prospects
- ✅ Schedule viewings
- ✅ Process applications
- ❌ Cannot modify property details
- ❌ Cannot access financials

---

## Technical Implementation

### Setup Decision API
```
POST /api/v1/users/me/setup-preferences
{
  "team_size": "2-10", // "solo", "2-10", "10+"
  "has_migration_data": true,
  "previous_system": "Yardi", // optional
  "data_volume": {
    "owners": 25,
    "properties": 48,
    "estimated": true
  }
}

Response:
{
  "recommended_path": "team_first_with_import",
  "next_steps": [
    {
      "step": "invite_team",
      "priority": 1,
      "description": "Build your team first"
    },
    {
      "step": "bulk_import",
      "priority": 2,
      "description": "Import existing data"
    }
  ]
}
```

### Team Invitation API
```
POST /api/v1/teams/invitations/bulk
{
  "invitations": [
    {
      "email": "jane@acme.com",
      "role": "property_manager",
      "first_name": "Jane",
      "permissions": ["owners:write", "properties:write", "leases:write"]
    },
    {
      "email": "mike@acme.com",
      "role": "finance_manager",
      "permissions": ["financials:write", "reports:read"]
    }
  ],
  "send_email": true,
  "custom_message": "Welcome to Acme Property team!"
}

Response:
{
  "invitations_sent": 2,
  "pending_invitations": [
    {
      "id": "inv_123",
      "email": "jane@acme.com",
      "status": "pending",
      "expires_at": "2025-10-11T00:00:00Z"
    }
  ]
}
```

### Bulk Import API
```
POST /api/v1/import/validate
Content-Type: multipart/form-data

Files:
- owners.csv
- properties.csv
- leases.csv

Response:
{
  "validation_id": "val_456",
  "summary": {
    "owners": {
      "total": 25,
      "valid": 25,
      "warnings": 0,
      "errors": 0
    },
    "properties": {
      "total": 48,
      "valid": 46,
      "warnings": 2,
      "errors": 0
    }
  },
  "issues": [
    {
      "file": "properties.csv",
      "row": 15,
      "field": "owner_email",
      "level": "warning",
      "message": "Owner email not found in owners.csv"
    }
  ],
  "can_import": true
}

POST /api/v1/import/execute
{
  "validation_id": "val_456",
  "skip_warnings": false,
  "assign_to_user": "current_user" // or team member ID
}

Response:
{
  "import_id": "imp_789",
  "status": "processing",
  "estimated_time_seconds": 45
}

GET /api/v1/import/imp_789/status
Response:
{
  "import_id": "imp_789",
  "status": "completed",
  "progress": 100,
  "imported": {
    "owners": 25,
    "properties": 48,
    "leases": 42,
    "tenants": 38
  },
  "errors": [],
  "report_url": "/api/v1/import/imp_789/report"
}
```

### CSV Template Structures

#### owners_template.csv
```csv
first_name,last_name,email,phone,address,city,state,zip,notes
Sarah,Johnson,sarah.j@email.com,+1-555-0100,123 Oak St,Boston,MA,02101,VIP client
Michael,Chen,m.chen@email.com,+1-555-0101,456 Elm Ave,Boston,MA,02102,
```

#### properties_template.csv
```csv
address,owner_email,bedrooms,bathrooms,type,rent,available_date,notes
123 Main St Apt 4B,sarah.j@email.com,2,1,apartment,2000,2025-01-01,Recently renovated
789 Oak Ave,m.chen@email.com,3,2,house,3500,2025-02-01,
```

#### leases_template.csv
```csv
property_address,tenant_email,tenant_name,start_date,end_date,rent,deposit,status
123 Main St Apt 4B,john.d@email.com,John Doe,2025-01-01,2026-01-01,2000,4000,active
```

---

## Updated Dashboard States

### State 1: Team Built, Ready to Import
```
┌────────────────────────────────────────┐
│ 🎉 Your team is ready!                 │
│                                        │
│ Team: 3 members                        │
│ • Jane (Property Manager)              │
│ • Mike (Finance Manager)               │
│ • Sarah (Leasing Agent)                │
│                                        │
│ Next: Import your data                 │
│ ┌────────────────────────────────┐     │
│ │ 📊 Bulk Import Data         → │     │
│ └────────────────────────────────┘     │
│                                        │
│ Or let your team add manually:         │
│ Jane can start adding owners/properties│
│ [View Team Dashboard →]                │
└────────────────────────────────────────┘
```

### State 2: Import Complete
```
┌────────────────────────────────────────┐
│ ✅ All set! Your agency is live        │
│                                        │
│ 📊 Your data:                          │
│ • 25 owners                            │
│ • 48 properties                        │
│ • 42 active leases                     │
│ • 3 team members                       │
│                                        │
│ Suggested next steps:                  │
│ • Invite owners to portal              │
│ • Set up automated rent collection     │
│ • Configure notifications              │
│                                        │
│ [Explore Features]  [Get Support]      │
└────────────────────────────────────────┘
```

### State 3: Team Working (Live Updates)
```
┌────────────────────────────────────────┐
│ 👥 Your team is active                 │
│                                        │
│ Recent activity:                       │
│ • Jane added 3 new properties (5m ago) │
│ • Mike created invoice #1234 (12m ago) │
│ • Sarah signed new lease (1h ago)      │
│                                        │
│ [View All Activity →]                  │
└────────────────────────────────────────┘
```

---

## Updated Success Metrics

### Team-First Path
- Team invitation completion: >80%
- Average team size at setup: 3-5 members
- Delegation rate: >60% (team adds data, not admin)

### Bulk Import Path
- Import attempt rate: >40% (of migration users)
- Import success rate: >95%
- Average import time: <2 minutes
- Data accuracy: >98%

### Overall
- Setup completion (team path): >75%
- Setup completion (solo path): >65%
- Time to first property: <10 min (import) or <30 min (manual)
- 7-day retention: >80%

---

## Implementation Timeline: 3 Weeks

### Week 1: Core Flow + Team
- Magic link authentication
- 3-step setup wizard
- Team invitation system
- Role-based permissions

### Week 2: Bulk Import
- CSV template generation
- File upload & validation
- Import preview
- Batch processing API
- Progress tracking

### Week 3: Polish & Integration
- Dashboard personalization
- Real-time activity feed
- Team collaboration features
- Documentation & tutorials
- Launch! 🚀

---

## Key Improvements

### 1. ✅ Team-First Approach
- Admin builds team during setup
- Delegates operational work
- Role-based permissions from day 1

### 2. ✅ Bulk Import Support
- Easy migration from other systems
- CSV templates provided
- Validation before import
- Progress tracking

### 3. ✅ Flexible Workflows
- **Solo users**: Manual entry workflow
- **Teams**: Delegation workflow
- **Migrating**: Bulk import workflow

### 4. ✅ Real-World Alignment
- Admin focuses on team/strategy
- Property managers handle operations
- Finance team manages billing
- Leasing agents handle customers

---

## Final Recommendation

This updated flow reflects **real agency operations**:

1. 🏢 **Admin sets up agency** (60 seconds)
2. 👥 **Builds team first** (invite 3-5 people)
3. 📊 **Chooses data approach**:
   - **Bulk import** (for migration)
   - **Team delegation** (for manual entry)
4. 🚀 **Team collaborates** (role-based work)

**Expected Results**:
- Faster onboarding for agencies with teams
- Easy migration from competitors
- Better delegation and collaboration
- Higher retention (team invested, not just admin)

This is how modern property management agencies actually work! 🎯
