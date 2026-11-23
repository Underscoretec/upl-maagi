# Renter User Account Linking Strategy

This document analyzes the gap in linking bulk-imported renters to user accounts and proposes solutions.

## Current State Analysis

### The Problem

During bulk import of renters, the system generates **synthetic placeholder UUIDs** for the `user_id` field because:

1. The `user_id` field is **required** (`not null`) in the renter schema
2. Imported renters don't have actual user accounts
3. **No mechanism exists** to later link these placeholders to real user accounts

**Source**: `internal/modules/import/infrastructure/processors/renter_import_processor.go` (lines 561-569)

```go
// Generate a unique synthetic user ID for each imported renter
syntheticUserID := domain.NewID()

req := rentalServices.CreateRenterProfileRequest{
    UserID: syntheticUserID, // Unique ID for each imported renter
    ...
}
```

### Comparison: Owner vs Renter Account Linking

| Aspect | Owner | Renter |
|--------|-------|--------|
| `user_id` field | Optional (`*domain.ID`) | **Required** (`domain.ID`) |
| Schema constraint | Nullable | `NOT NULL` |
| Bulk import | Works without `user_id` | Generates fake placeholder IDs |
| Portal access mechanism | Invitation flow | **None implemented** |
| Account linking | Via `LinkUserAccount()` method | **Not implemented** |
| API field exposure | `has_linked_user` boolean | Raw `user_id` (placeholder) |

### Impact on Existing Workflows

#### Prospect-to-Renter Workflow (Unaffected)

The existing prospect workflow creates renters with real user accounts:

```
Prospect Application → Vetting → Approval → Renter Profile + User Account
```

**File**: `internal/modules/rental/application/services/renter_activation_service.go`

In this flow:
- User account is created during prospect application
- `user_id` is the actual user account ID
- Portal access works immediately after activation

#### Bulk Import Workflow (Broken)

```
CSV Import → Renter Profile (with placeholder user_id) → ??? Portal Access
```

Issues:
1. Placeholder `user_id` points to non-existent user
2. No way to send portal invitations
3. No way to link real accounts later
4. Renter cannot access portal

---

## Proposed Solution: Renter Invitation Flow

### Overview

Implement an invitation system for renters similar to the existing owner invitation flow:

```
Bulk Import → Renter Profile (placeholder) → Send Invitation → Accept → Link Real User
```

### Design

#### 1. Schema Changes

**Option A: Make `user_id` Optional (Recommended)**

```sql
-- Migration: Make user_id nullable for renters
ALTER TABLE rental.renter_profiles
ALTER COLUMN user_id DROP NOT NULL;

-- Add invitation tracking fields
ALTER TABLE rental.renter_profiles
ADD COLUMN invitation_status VARCHAR(20) DEFAULT 'none',
ADD COLUMN invitation_token VARCHAR(255),
ADD COLUMN invitation_sent_at TIMESTAMP,
ADD COLUMN invitation_expires_at TIMESTAMP,
ADD COLUMN invitation_accepted_at TIMESTAMP;
```

**Option B: Keep Required, Use Placeholder Flag**

```sql
-- Add flag to identify placeholder user_ids
ALTER TABLE rental.renter_profiles
ADD COLUMN is_placeholder_user BOOLEAN DEFAULT false,
ADD COLUMN invitation_status VARCHAR(20) DEFAULT 'none',
ADD COLUMN invitation_token VARCHAR(255),
ADD COLUMN invitation_sent_at TIMESTAMP,
ADD COLUMN invitation_expires_at TIMESTAMP;
```

#### 2. Domain Model Changes

**File**: `internal/modules/rental/domain/renter.go`

```go
type Renter struct {
    // ... existing fields ...

    // User account linking (similar to Owner)
    UserID           *domain.ID `json:"user_id,omitempty" gorm:"type:uuid"`  // Now optional
    InvitationStatus string     `json:"invitation_status" gorm:"default:'none'"`
    InvitationToken  string     `json:"-" gorm:"column:invitation_token"`
    InvitationSentAt *time.Time `json:"-"`
    InvitationExpiresAt *time.Time `json:"-"`
    InvitationAcceptedAt *time.Time `json:"-"`
}

// LinkUserAccount links a user account to this renter profile
func (r *Renter) LinkUserAccount(userID domain.ID) error {
    if r.HasLinkedUser() {
        return errors.New("renter already has a linked user account")
    }
    r.UserID = &userID
    r.InvitationStatus = "accepted"
    now := time.Now()
    r.InvitationAcceptedAt = &now
    return nil
}

// HasLinkedUser checks if renter has a real user account
func (r *Renter) HasLinkedUser() bool {
    return r.UserID != nil && !r.UserID.IsEmpty()
}
```

#### 3. Invitation Service

**File**: `internal/modules/rental/application/services/renter_invitation_service.go`

```go
type RenterInvitationService struct {
    renterRepo    RenterRepository
    userService   UserService
    emailService  EmailService
    tokenService  TokenService
}

// SendInvitation sends a portal access invitation to a renter
func (s *RenterInvitationService) SendInvitation(ctx context.Context, renterID, tenantID, sentBy domain.ID) error {
    // 1. Get renter profile
    // 2. Generate secure invitation token
    // 3. Set invitation status to 'pending'
    // 4. Send invitation email with link
    // 5. Return success
}

// AcceptInvitation processes invitation acceptance
func (s *RenterInvitationService) AcceptInvitation(ctx context.Context, token string, userID domain.ID) error {
    // 1. Validate token
    // 2. Check token not expired
    // 3. Link user account to renter profile
    // 4. Update invitation status to 'accepted'
    // 5. Return success
}

// ValidateInvitationToken validates and returns invitation details
func (s *RenterInvitationService) ValidateInvitationToken(ctx context.Context, token string) (*RenterInvitationDetails, error) {
    // Returns renter info for pre-populating acceptance form
}
```

#### 4. API Endpoints

```go
// POST /api/v1/rental/renters/:id/invite
// Send invitation to renter for portal access
func (h *RenterHandler) SendInvitation(c *gin.Context)

// GET /api/v1/rental/invitations/:token/validate
// Validate invitation token and get renter details
func (h *RenterHandler) ValidateInvitation(c *gin.Context)

// POST /api/v1/rental/invitations/:token/accept
// Accept invitation and link/create user account
func (h *RenterHandler) AcceptInvitation(c *gin.Context)

// DELETE /api/v1/rental/renters/:id/invitation
// Cancel pending invitation
func (h *RenterHandler) CancelInvitation(c *gin.Context)
```

#### 5. Frontend Components

Reuse/adapt existing owner invitation components:

- `RenterInvitationModal.vue` - Send invitation dialog
- `RenterInvitationAcceptanceView.vue` - Accept invitation page
- Update `RenterListView.vue` - Add invitation status column and actions

---

## Pros and Cons Analysis

### Option A: Make `user_id` Optional (Recommended)

**Pros:**
- Consistent with owner model design
- Clean separation: renter profile vs portal access
- No placeholder IDs in database
- Clearer semantics (`null` = no account, UUID = real account)
- Enables `has_linked_user` API response pattern
- Simpler queries (no need to filter placeholder IDs)

**Cons:**
- Requires schema migration
- Breaking change for existing code expecting `user_id`
- Need to update all queries that join on `user_id`
- Prospect workflow needs adjustment (create renter first, link user after)

### Option B: Keep Required with Placeholder Flag

**Pros:**
- No schema change to existing column
- Backward compatible with existing code
- Prospect workflow unchanged

**Cons:**
- Placeholder UUIDs pollute the database
- Need extra flag to distinguish real vs fake IDs
- Confusing data model (UUID exists but isn't valid)
- Queries need `WHERE is_placeholder_user = false` everywhere
- Risk of accidentally treating placeholder as real user

---

## Impact Assessment on Prospect-to-Renter Workflow

### Current Prospect Workflow

```
1. Prospect submits application (creates User account)
2. Prospect goes through vetting
3. Prospect approved → RenterActivationService creates RenterProfile
4. RenterProfile.UserID = Prospect.UserID (real user)
5. Renter can access portal immediately
```

**Source**: `internal/modules/rental/application/services/renter_activation_service.go`

### Impact of Option A (Optional `user_id`)

**Changes Required:**

1. **RenterActivationService** - Minor update:
   ```go
   // Before: UserID is required in constructor
   renter, err := domain.NewRenter(userID, ...)

   // After: Set UserID explicitly after creation
   renter, err := domain.NewRenter(...)
   renter.LinkUserAccount(userID)
   ```

2. **Domain Constructors** - Update to not require `userID`:
   ```go
   // Before
   func NewRenter(userID domain.ID, firstName, lastName string, ...) (*Renter, error)

   // After
   func NewRenter(firstName, lastName string, ...) (*Renter, error)
   func (r *Renter) LinkUserAccount(userID domain.ID) error
   ```

3. **Queries** - Update to handle nullable `user_id`:
   ```go
   // GetByUserID needs to handle null case
   func (r *RenterRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*Renter, error)
   ```

**Risk Level**: LOW
- Prospect workflow continues to work
- User account is linked immediately after renter creation
- No functional change to end users

### Impact of Option B (Placeholder Flag)

**Changes Required:**

1. **Bulk Import** - Set flag when creating placeholder:
   ```go
   req.IsPlaceholderUser = true
   ```

2. **All Queries** - Add filter:
   ```go
   .Where("is_placeholder_user = ?", false)
   ```

3. **KPI Calculations** - Exclude placeholders from user counts

**Risk Level**: MEDIUM
- Easy to forget the filter in new queries
- Data integrity depends on correct flag setting
- Confusing when debugging (UUIDs look valid but aren't)

---

## Recommended Implementation Plan

### Phase 1: Schema & Domain Changes
1. Create migration to make `user_id` nullable
2. Add invitation tracking columns
3. Update `Renter` domain entity
4. Add `LinkUserAccount()` and `HasLinkedUser()` methods
5. Update domain constructors

### Phase 2: Invitation Service
1. Create `RenterInvitationService`
2. Implement token generation/validation
3. Implement email sending
4. Add invitation acceptance logic

### Phase 3: API Endpoints
1. Add invitation endpoints to renter handler
2. Update renter list endpoint to include `has_linked_user`
3. Add invitation validation endpoint (public)
4. Add invitation acceptance endpoint

### Phase 4: Frontend Updates
1. Add invitation column to renter list
2. Create invitation modal component
3. Create invitation acceptance page
4. Update renter detail view

### Phase 5: Bulk Import Updates
1. Remove synthetic `user_id` generation
2. Set `user_id` to null for imported renters
3. Update import template documentation

### Phase 6: Testing & Migration
1. Unit tests for invitation service
2. Integration tests for full flow
3. Data migration for existing placeholder IDs
4. Update E2E tests

---

## Migration Strategy for Existing Data

For renters with placeholder `user_id` values:

```sql
-- Identify placeholder user_ids (UUIDs not in users table)
UPDATE rental.renter_profiles rp
SET user_id = NULL,
    invitation_status = 'none'
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.users u
    WHERE u.id = rp.user_id
);
```

---

## Related Files

- `internal/modules/rental/domain/renter.go` - Renter entity
- `internal/modules/rental/application/services/renter_service.go` - Renter service
- `internal/modules/rental/application/services/renter_activation_service.go` - Prospect activation
- `internal/modules/import/infrastructure/processors/renter_import_processor.go` - Bulk import
- `internal/modules/owner/application/services/owner_invitation_service.go` - Reference implementation
- `internal/modules/owner/domain/owner.go` - Owner entity (reference for optional user_id)
