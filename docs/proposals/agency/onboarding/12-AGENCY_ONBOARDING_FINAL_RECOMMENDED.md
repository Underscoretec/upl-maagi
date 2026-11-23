# Agency Onboarding - Final Recommended Flow (2025)

## Core Principle: Owner-First Property Management

**Key Insight**: Properties belong to owners, so the natural sequence is:
1. **Owner first** (who owns the property?)
2. **Property second** (what do they own?)
3. **Lease/Renter third** (who rents it?)

This matches the real-world business flow and data model.

---

## The Modern Conversational Flow

### Step 1: Friendly Welcome & Context
**URL**: `/signup`

```
┌─────────────────────────────────────────┐
│                                         │
│          Welcome to MAAGI 👋            │
│                                         │
│   The modern way to manage properties   │
│                                         │
│  Let's get you set up in 60 seconds    │
│                                         │
│  First, what best describes you?       │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏢 I run a property agency       │   │
│  │                                  │   │
│  │ Manage properties for owners     │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 🏠 I own rental properties       │   │
│  │                                  │   │
│  │ Track your portfolio             │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 👤 I'm a renter                  │   │
│  │                                  │   │
│  │ Access your rental info          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Already have an account? Sign in      │
└─────────────────────────────────────────┘
```

---

### Step 2: Passwordless Authentication
**URL**: `/signup/agency`

```
┌─────────────────────────────────────────┐
│                                         │
│     Great! Let's create your agency     │
│                                         │
│  Sign up with:                         │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ 📧 Continue with Email           │   │
│  │    (We'll send a magic link)     │   │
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
│  By continuing, you agree to our       │
│  Terms and Privacy Policy              │
└─────────────────────────────────────────┘
```

**If Email Selected**:
```
┌─────────────────────────────────────────┐
│                                         │
│     What's your work email?             │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ you@company.com                 │   │
│  └─────────────────────────────────┘   │
│                                         │
│  We'll send you a magic link           │
│  (no password needed!)                 │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Send Magic Link →              │   │
│  └─────────────────────────────────┘   │
│                                         │
│  💡 Tip: Check spam if you don't see   │
│     it in 30 seconds                   │
└─────────────────────────────────────────┘
```

**Magic Link Email**:
```
Subject: Your MAAGI magic link 🪄

Hi there!

Click the button below to create your agency account:

  ┌─────────────────────────────┐
  │   Create My Agency →        │
  └─────────────────────────────┘

This link expires in 15 minutes.

Didn't request this? Ignore this email.
```

---

### Step 3: Conversational In-App Setup (Post-Auth)
**URL**: `/welcome` (User is now authenticated!)

#### Screen 3.1: Basic Info
```
┌─────────────────────────────────────────┐
│  [MAAGI Logo]                   [Skip ▶]│
│                                         │
│     🎉 You're in! Let's set up your     │
│         agency in 3 quick steps         │
│                                         │
│  Step 1 of 3: The Basics               │
│  ━━━━━━━━━━░░░░░░░░░░░░░░ 33%         │
│                                         │
│  What should we call your agency?      │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ e.g., Acme Property Management   │   │
│  └─────────────────────────────────┘   │
│                                         │
│  And what's your name?                 │
│                                         │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First name  │  │ Last name       │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Next →                   │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [●●○] Progress                        │
└─────────────────────────────────────────┘
```

#### Screen 3.2: Choose Plan (Feature-focused)
```
┌─────────────────────────────────────────┐
│  [MAAGI Logo]              [← Back] [Skip]│
│                                         │
│  Step 2 of 3: Choose Your Plan         │
│  ━━━━━━━━━━━━━━━━━━░░░░░░ 66%         │
│                                         │
│  Pick the plan that fits your agency   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Starter                        │   │
│  │   Perfect for getting started    │   │
│  │                                  │   │
│  │   • Up to 50 properties          │   │
│  │   • 5 team members               │   │
│  │   • Essential features           │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Professional (Recommended)     │   │
│  │   For growing agencies           │   │
│  │                                  │   │
│  │   • Up to 500 properties         │   │
│  │   • Unlimited team members       │   │
│  │   • Advanced features + API      │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Enterprise                     │   │
│  │   For large organizations        │   │
│  │                                  │   │
│  │   • Unlimited everything         │   │
│  │   • White-label + Custom         │   │
│  │   [Contact Sales]                │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │         Next →                   │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

#### Screen 3.3: Add First Owner (Correct Sequence!)
```
┌─────────────────────────────────────────┐
│  [MAAGI Logo]              [← Back] [Skip]│
│                                         │
│  Step 3 of 3: Add Your First Owner 👤  │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━ 100%     │
│                                         │
│  Property owners are your clients.     │
│  Let's add one to get started!         │
│                                         │
│  ┌─────────────┐  ┌─────────────────┐  │
│  │ First name  │  │ Last name       │  │
│  │ Sarah       │  │ Johnson         │  │
│  └─────────────┘  └─────────────────┘  │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Email                            │   │
│  │ sarah.j@email.com               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Phone (optional)                 │   │
│  │ +1 (555) 123-4567               │   │
│  └─────────────────────────────────┘   │
│                                         │
│  💡 We'll send them an invite to the   │
│     owner portal                       │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Add Owner & Continue →         │   │
│  └─────────────────────────────────┘   │
│                                         │
│  I'll add owners later                 │
└─────────────────────────────────────────┘
```

---

### Step 4: Dashboard with Embedded Onboarding
**URL**: `/dashboard`

Dashboard shows **contextual next steps** based on what's completed:

```
┌─────────────────────────────────────────────────────────────┐
│ [MAAGI] Acme Property  [Search]  [Notifications] [Profile ▼]│
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌────────────────────────────────────────────────────┐    │
│  │ 👋 Welcome, John! Here's your next step:          │    │
│  │                                                     │    │
│  │  ✅ Owner added (Sarah Johnson)                   │    │
│  │                                                     │    │
│  │  ➡️  Now add Sarah's first property               │    │
│  │                                                     │    │
│  │  ┌──────────────────────────────────────────┐     │    │
│  │  │  🏠 Add Property for Sarah Johnson    →  │     │    │
│  │  └──────────────────────────────────────────┘     │    │
│  │                                                     │    │
│  │  Coming next:                                      │    │
│  │  ○ Create a lease agreement                       │    │
│  │  ○ Invite your team                              │    │
│  │                                                     │    │
│  │  [Maybe later]                                     │    │
│  └────────────────────────────────────────────────────┘    │
│                                                             │
│  Dashboard Content                                          │
│                                                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │ Owners       │  │ Properties   │  │ Revenue      │     │
│  │     1        │  │     0        │  │    $0        │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│                                                             │
│  Recent Activity                                            │
│  • Owner "Sarah Johnson" added (just now)                  │
│  • Agency "Acme Property" created (1 min ago)              │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

### Step 5: Add Property (Contextual Modal)
**Triggered when user clicks "Add Property"**

```
┌─────────────────────────────────────────┐
│  Add Property                       [×] │
│                                         │
│  Who owns this property?               │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ● Sarah Johnson                  │   │
│  │   sarah.j@email.com             │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ ○ Add a new owner                │   │
│  └─────────────────────────────────┘   │
│                                         │
│  Property Details                       │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Address                          │   │
│  │ 123 Main Street, Apt 4B          │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌──────────┐  ┌──────────┐  ┌───────┐ │
│  │ Beds: 2  │  │ Baths: 1 │  │ Type: │ │
│  └──────────┘  └──────────┘  │ Apt ▼ │ │
│                               └───────┘ │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │ Monthly Rent (optional)          │   │
│  │ $2,000                           │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │   Add Property                   │   │
│  └─────────────────────────────────┘   │
└─────────────────────────────────────────┘
```

**After adding property**:
```
┌─────────────────────────────────────────┐
│  ✅ Property Added!                     │
│                                         │
│  123 Main Street, Apt 4B               │
│  Owner: Sarah Johnson                  │
│  Monthly Rent: $2,000                  │
│                                         │
│  What's next?                          │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  Create a lease agreement     →  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  ┌─────────────────────────────────┐   │
│  │  Add another property         →  │   │
│  └─────────────────────────────────┘   │
│                                         │
│  [Go to Dashboard]                     │
└─────────────────────────────────────────┘
```

---

## Updated Onboarding Checklist (Proper Sequence)

### In Dashboard Sidebar
```
┌─────────────────────┐
│ 📚 Setup Guide (60%)│
│                     │
│ ✓ Create account    │
│ ✓ Choose plan       │
│ ✓ Add owner         │
│ ○ Add property      │ ← Current
│ ○ Create lease      │
│ ○ Invite team       │
│                     │
│ [Continue Setup →]  │
│ [Hide Guide]        │
└─────────────────────┘
```

### Logical Business Flow
1. ✅ **Create Account** (agency setup)
2. ✅ **Choose Plan** (billing tier)
3. ✅ **Add Owner** (your client/property owner)
4. ⏭️ **Add Property** (what the owner owns)
5. ⏭️ **Create Lease** (who rents the property)
6. ⏭️ **Invite Team** (your agency staff)

---

## Why Owner-First Works Better

### Real-World Business Flow ✅
```
Agency gets new client (Owner)
     ↓
Owner has properties
     ↓
Properties get rented to tenants
     ↓
Team manages the relationships
```

### Data Model Alignment ✅
```sql
owners (id, name, email, agency_id)
     ↓
properties (id, address, owner_id)
     ↓
leases (id, property_id, tenant_id)
```

### User Mental Model ✅
- "I represent property owners" ✅
- "I manage properties for my clients" ✅
- "Each property belongs to an owner" ✅

### Previous Flow (Wrong) ❌
```
Add Property (orphaned - no owner!)
     ↓
Add Owner (after property exists?)
     ↓
Link them somehow? (confusing)
```

### New Flow (Correct) ✅
```
Add Owner (Sarah Johnson)
     ↓
Add Property (Sarah's property at 123 Main St)
     ↓
Create Lease (Rent to John Doe)
```

---

## Contextual Guidance Based on State

### If Owner Exists, No Properties
```
┌────────────────────────────────────┐
│ 💡 Next Step: Add a property       │
│                                    │
│ You have 1 owner but no properties │
│                                    │
│ Add Sarah Johnson's first property │
│ [Add Property →]                   │
└────────────────────────────────────┘
```

### If Owner & Property Exist, No Lease
```
┌────────────────────────────────────┐
│ 💡 Next Step: Create a lease       │
│                                    │
│ 123 Main St is ready to be rented │
│                                    │
│ Create lease agreement             │
│ [Create Lease →]                   │
└────────────────────────────────────┘
```

### If Everything Set Up
```
┌────────────────────────────────────┐
│ 🎉 You're all set!                 │
│                                    │
│ Your agency is fully configured    │
│                                    │
│ Optional: Invite your team         │
│ [Invite Team →] [Explore Features] │
└────────────────────────────────────┘
```

---

## Technical Implementation

### Backend Sequence

```go
func (s *OnboardingService) CompleteSetup(ctx context.Context, userID domain.ID) error {
    // 1. Create tenant/agency (done during auth)
    // 2. User selects plan
    // 3. Add owner (client)
    owner, err := s.ownerService.CreateOwner(ctx, CreateOwnerRequest{
        FirstName: "Sarah",
        LastName:  "Johnson",
        Email:     "sarah.j@email.com",
        TenantID:  tenant.ID, // Agency's tenant
    })

    // 4. Add property (linked to owner)
    property, err := s.propertyService.CreateProperty(ctx, CreatePropertyRequest{
        Address:  "123 Main Street, Apt 4B",
        OwnerID:  owner.ID, // ✅ Owner ID available!
        TenantID: tenant.ID,
        Bedrooms: 2,
        Rent:     2000,
    })

    // 5. Create lease (optional)
    lease, err := s.leaseService.CreateLease(ctx, CreateLeaseRequest{
        PropertyID: property.ID,
        TenantID:   tenant.ID,
        // ... lease details
    })

    return nil
}
```

### Onboarding State Tracking

```typescript
interface OnboardingState {
  steps_completed: {
    account_created: boolean      // true
    plan_selected: boolean         // true
    owner_added: boolean          // true
    property_added: boolean       // false ← current
    lease_created: boolean        // false
    team_invited: boolean         // false
  }
  current_step: 'property_added'
  progress_percentage: 60

  // Contextual data
  owners_count: 1
  properties_count: 0
  leases_count: 0
  team_count: 1  // Just the admin
}
```

### Smart Next Step Logic

```typescript
function getNextStep(state: OnboardingState): OnboardingStep {
  if (!state.steps_completed.owner_added) {
    return {
      step: 'add_owner',
      title: 'Add Your First Owner',
      description: 'Property owners are your clients',
      cta: 'Add Owner',
      modal: 'AddOwnerModal'
    }
  }

  if (!state.steps_completed.property_added) {
    return {
      step: 'add_property',
      title: 'Add a Property',
      description: `Add a property for ${state.latest_owner_name}`,
      cta: 'Add Property',
      modal: 'AddPropertyModal',
      context: { owner_id: state.latest_owner_id } // Pre-select owner
    }
  }

  if (!state.steps_completed.lease_created && state.properties_count > 0) {
    return {
      step: 'create_lease',
      title: 'Create a Lease',
      description: 'Start earning rent',
      cta: 'Create Lease',
      modal: 'CreateLeaseModal'
    }
  }

  // All core steps done
  return {
    step: 'optional_team',
    title: 'Invite Your Team (Optional)',
    description: 'Collaborate with colleagues',
    cta: 'Invite Team',
    modal: 'InviteTeamModal',
    optional: true
  }
}
```

---

## API Endpoints

### Onboarding Flow

```
POST /api/v1/auth/magic-link/send
→ Send magic link

GET /api/v1/auth/magic-link/verify?token=xxx
→ Verify link, create account, return JWT

POST /api/v1/users/me/setup
→ Save name, company, plan (in-app setup wizard)

POST /api/v1/owners
→ Create owner (first step after setup)

POST /api/v1/properties
{
  "owner_id": "uuid", // ✅ Required!
  "address": "123 Main St",
  "bedrooms": 2,
  "rent": 2000
}
→ Create property (must have owner_id)

POST /api/v1/leases
{
  "property_id": "uuid",
  "tenant_id": "uuid",
  // ... lease details
}
→ Create lease (optional)

GET /api/v1/users/me/onboarding
→ Get current onboarding state

POST /api/v1/users/me/onboarding/complete-step
{
  "step": "property_added"
}
→ Mark step as complete
```

---

## Updated Success Flow

### Typical User Journey (2-3 minutes)
```
1. Land on welcome page (5 sec)
2. Click "Continue with Google" (2 sec)
3. OAuth flow (5 sec)
4. ✅ Auto-logged in
5. Modal 1: Enter company name + your name (15 sec)
6. Modal 2: Select plan (10 sec)
7. Modal 3: Add first owner (Sarah Johnson) (30 sec)
8. ✅ Dashboard loads
9. Click "Add Property for Sarah" (15 sec)
10. Fill property details (30 sec)
11. ✅ First property added!
12. See suggestion: "Create lease?" (optional)

Total: ~2 minutes to functional agency setup
```

### Key Improvements
- ✅ **Owner-first** matches business reality
- ✅ **Property-second** ensures data integrity
- ✅ **Lease-third** completes the workflow
- ✅ **Team-last** is truly optional
- ✅ **No orphaned data** (every property has owner)

---

## Comparison: Old vs New

### Old Flow (Wrong Sequence)
```
1. Email verify
2. Long form (all fields)
3. Add property (no owner yet! ❌)
4. Add owner (after property? ❌)
5. Team setup
6. Dashboard

Issues:
- Property created without owner
- Confusing sequence
- Data integrity problems
```

### New Flow (Correct Sequence)
```
1. Magic link (passwordless)
2. Auto-login
3. 3-step wizard (name, plan, owner) ✅
4. Dashboard
5. Add property (with owner) ✅
6. Create lease (optional) ✅
7. Invite team (optional)

Benefits:
- Matches business reality
- Data integrity maintained
- Contextual next steps
- Natural progression
```

---

## Timeline: Still 2 Weeks

### Week 1: Auth & Core Flow
- Magic link system
- Social OAuth (Google/Microsoft)
- 3-step setup wizard (name, plan, **owner**)
- Owner creation API

### Week 2: Dashboard Integration
- Contextual onboarding checklist
- Owner → Property → Lease modals
- Smart next-step logic
- Progress tracking

---

## Final Recommendation

**This owner-first sequence is the correct approach** because:

1. ✅ **Matches Reality**: Agencies represent owners who have properties
2. ✅ **Data Integrity**: Properties must have owners (foreign key)
3. ✅ **User Mental Model**: "My client Sarah owns 123 Main St"
4. ✅ **Natural Progression**: Client → Assets → Tenants
5. ✅ **Avoids Orphans**: No properties without owners

The updated flow maintains all the modern UX benefits (passwordless, conversational, embedded onboarding) while ensuring the **correct business logic sequence**.

Should we proceed with this owner-first implementation? 🚀
