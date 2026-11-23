# Owner Onboarding Implementation Plan

**Created:** November 29, 2025
**Updated:** November 29, 2025
**Status:** Design Finalized - Ready for Implementation
**Feature:** Property Owner Email Invitation Flow

---

## Overview

Implement an email invitation flow for property owners by leveraging the **existing team invitation infrastructure** in the user module. An owner is fundamentally a user with the `property_owner` role, so we reuse the existing invitation system rather than creating a parallel one.

---

## Key Insight

The user module already provides:
- ✅ Team invitation domain entity with secure tokens
- ✅ Email templates (English/French)
- ✅ Outbox pattern for reliable email delivery
- ✅ Token validation endpoint
- ✅ Invitation acceptance with password/passkey/magic link
- ✅ User creation with role assignment
- ✅ JWT token generation

**We only need to:**
1. Add metadata support to TeamInvitation (prerequisite)
2. Modify owner creation to trigger a team invitation
3. Listen for invitation acceptance to link user → owner

---

## Design Decisions

### Findings from Code Exploration

| Component | Finding |
|-----------|---------|
| **Email Templates** | `TeamInvitationEmailService` uses `team_invitation` template with dynamic `RoleName`. Role-agnostic design. |
| **gRPC Services** | No gRPC service for invitations. `user_service.proto` handles user CRUD only. |
| **Metadata Gap** | ⚠️ `TeamInvitation` entity and `TeamInvitationAcceptedEvent` do NOT have metadata fields. Must be added. |

### Design Decisions Made

| # | Decision | Choice | Rationale |
|---|----------|--------|-----------|
| **1** | How to link owner_id to invitation? | **Add `metadata` field to `TeamInvitation` entity & events** | Most flexible, enables future metadata use cases for other invitation types |
| **2** | Separate owner email template? | **No - reuse existing `team_invitation` template** | RoleName="Property Owner" is descriptive enough. Avoids template proliferation. |
| **3** | Use gRPC or REST? | **REST via existing `TeamInvitationService`** | REST is working and tested. gRPC invitation service can be a follow-up enhancement. |
| **4** | Owner status handling | **Separate `invitation_status` column** | Clearer separation of concerns. Owner `status` tracks business state, `invitation_status` tracks onboarding. |
| **5** | Invitation failure behavior | **Create owner, log warning if invitation fails** | Owner creation is the primary operation. Invitation is enhancement. |
| **6** | Frontend UI | **Add "Send invitation email" toggle** | Gives flexibility for cases where email is not needed immediately. |
| **7** | Existing owners without users | **Deferred** | Can add "Send invitation" action to owner detail page in future iteration. |

### Prerequisites (Additional Work Required)

Before implementing the owner invitation flow, the following changes to the user module are required:

#### 1. Add Metadata to TeamInvitation Entity

**File:** `internal/modules/user/domain/team_invitation.go`

```go
type TeamInvitation struct {
    // ... existing fields ...

    // Metadata for passing context to event handlers (e.g., owner_id for owner invitations)
    Metadata domain.JSONMap `json:"metadata,omitempty" gorm:"column:metadata;type:jsonb"`
}
```

#### 2. Add Metadata to TeamInvitation Events

**File:** `internal/modules/user/domain/team_invitation_events.go`

```go
type TeamInvitationAcceptedEvent struct {
    // ... existing fields ...

    // Metadata passed from invitation for cross-module linking
    Metadata map[string]interface{} `json:"metadata,omitempty"`
}
```

#### 3. Database Migration for Metadata Column

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_team_invitation_metadata.sql`

```sql
-- Add metadata column to team_invitations for passing context to event handlers
ALTER TABLE user_management.team_invitations
ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';

COMMENT ON COLUMN user_management.team_invitations.metadata IS
    'JSON metadata for passing context (e.g., owner_id for owner invitations)';
```

#### 4. Update CreateInvitationRequest

**File:** `internal/modules/user/application/services/team_invitation_service.go`

```go
type CreateInvitationRequest struct {
    Email     string                 `json:"email" binding:"required,email"`
    Role      string                 `json:"role" binding:"required"`
    InvitedBy domain.ID              `json:"-"`
    TenantID  domain.ID              `json:"-"`
    Metadata  map[string]interface{} `json:"metadata,omitempty"` // NEW: Optional metadata
}
```

---

## Architecture

### No New Endpoints Required

The existing team invitation endpoints handle everything:

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/api/v1/users/invitations/bulk` | Required | Create invitation (called internally) |
| GET | `/api/v1/invitations/validate` | Public | Validate token |
| POST | `/api/v1/invitations/accept` | Public | Accept invitation |

### System Flow

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  OWNER CREATION WITH INVITATION                                                 │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  1. Property Manager creates owner via UI                                       │
│     └── POST /api/v1/owners { sendInvitation: true, email, firstName, ... }    │
│                                                                                 │
│  2. OwnerServiceFacade.CreateOwner()                                           │
│     ├── Create Owner record (status: "pending_invitation")                     │
│     └── If sendInvitation == true:                                             │
│         └── Call TeamInvitationService.CreateInvitation()                      │
│             └── email: owner.email                                             │
│             └── role: "property_owner"                                         │
│             └── metadata: { owner_id: owner.id }                               │
│                                                                                 │
│  3. TeamInvitationService (existing)                                           │
│     ├── Creates TeamInvitation with secure token                               │
│     └── Publishes TeamInvitationCreatedEvent via outbox                        │
│                                                                                 │
│  4. NATS handler sends invitation email (existing)                             │
│     └── Email with link: /invitation/accept?token=xxx                          │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────────────┐
│  INVITATION ACCEPTANCE                                                          │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                 │
│  1. Owner clicks invitation link                                                │
│     └── Existing InvitationAccept.vue component                                │
│                                                                                 │
│  2. Owner sets up account (password/passkey/magic link)                        │
│     └── POST /api/v1/invitations/accept (existing endpoint)                    │
│                                                                                 │
│  3. TeamInvitationService.AcceptInvitation() (existing)                        │
│     ├── Creates User with property_owner role                                  │
│     └── Publishes TeamInvitationAcceptedEvent                                  │
│                                                                                 │
│  4. OwnerInvitationEventHandler (NEW - listens to event)                       │
│     ├── Receives TeamInvitationAcceptedEvent                                   │
│     ├── Extracts owner_id from invitation metadata                             │
│     ├── Links User to Owner: owner.user_id = user.id                          │
│     └── Updates owner.status = "active"                                        │
│                                                                                 │
│  5. User redirected to Owner Portal with JWT tokens                            │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## Implementation Tasks

### Phase 0: Prerequisites - User Module Enhancement

> **Note:** These changes enhance the user module to support metadata on invitations, enabling cross-module linking.

#### 0.1 Database Migration for Metadata Column

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_team_invitation_metadata.sql`

```sql
-- Add metadata column to team_invitations for passing context to event handlers
ALTER TABLE user_management.team_invitations
ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';

COMMENT ON COLUMN user_management.team_invitations.metadata IS
    'JSON metadata for passing context (e.g., owner_id for owner invitations)';
```

#### 0.2 Update TeamInvitation Entity

**File:** `internal/modules/user/domain/team_invitation.go`

Add metadata field to the struct:

```go
// Metadata for passing context to event handlers (e.g., owner_id for owner invitations)
Metadata domain.JSONMap `json:"metadata,omitempty" gorm:"column:metadata;type:jsonb"`
```

Update `NewTeamInvitation` constructor to accept metadata parameter.

#### 0.3 Update TeamInvitation Events

**File:** `internal/modules/user/domain/team_invitation_events.go`

Add metadata field to `TeamInvitationCreatedEvent` and `TeamInvitationAcceptedEvent`:

```go
// Metadata passed from invitation for cross-module linking
Metadata map[string]interface{} `json:"metadata,omitempty"`
```

Update event constructors and `GetPayload()` methods.

#### 0.4 Update CreateInvitationRequest

**File:** `internal/modules/user/application/services/team_invitation_service.go`

Add metadata to request struct:

```go
Metadata  map[string]interface{} `json:"metadata,omitempty"`
```

Update `CreateInvitation()` to pass metadata to entity and events.

#### 0.5 Update AcceptInvitation to Include Metadata in Event

Ensure `TeamInvitationAcceptedEvent` includes the invitation's metadata so downstream handlers can access it.

---

### Phase 1: Database Migration (Owner Module)

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_owner_user_link.sql`

Add `user_id` column to owners table (if not exists):

```sql
-- Add user_id to link owner to their user account
ALTER TABLE owner_management.owners
ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES user_management.users(id);

-- Add status for invitation tracking
ALTER TABLE owner_management.owners
ADD COLUMN IF NOT EXISTS invitation_status VARCHAR(20) DEFAULT 'none'
    CHECK (invitation_status IN ('none', 'pending', 'accepted', 'expired'));

-- Index for lookup by user_id
CREATE INDEX IF NOT EXISTS idx_owners_user_id ON owner_management.owners(user_id);
```

### Phase 2: Modify Owner Service

**File:** `internal/modules/owner/application/services/owner_service_facade.go`

Modify `CreateOwner()` to handle invitation:

```go
func (s *OwnerServiceFacade) CreateOwner(ctx context.Context, req CreateOwnerRequest) (*OwnerResponse, error) {
    // 1. Create owner record
    owner := s.createOwnerEntity(req)

    if req.SendInvitation {
        owner.InvitationStatus = "pending"
    }

    createdOwner, err := s.ownerService.CreateOwner(ctx, owner)
    if err != nil {
        return nil, err
    }

    // 2. Send invitation if requested
    if req.SendInvitation {
        inviteReq := teamservices.CreateInvitationRequest{
            Email:     req.Email,
            Role:      "property_owner",
            InvitedBy: req.CreatedBy,
            Metadata: map[string]interface{}{
                "owner_id":   createdOwner.ID.String(),
                "owner_type": req.OwnerType,
            },
        }

        _, err = s.teamInvitationService.CreateInvitation(ctx, inviteReq)
        if err != nil {
            // Log error but don't fail owner creation
            s.logger.Warn("failed to send owner invitation",
                domain.Field{Key: "owner_id", Value: createdOwner.ID},
                domain.Field{Key: "error", Value: err})
        }
    }

    return s.toResponse(createdOwner), nil
}
```

### Phase 3: Event Handler for Invitation Acceptance

**File:** `internal/modules/owner/infrastructure/events/invitation_accepted_handler.go`

Listen for `TeamInvitationAcceptedEvent` and link user to owner:

```go
type InvitationAcceptedHandler struct {
    ownerRepo  domain.OwnerRepository
    logger     domain.Logger
}

func (h *InvitationAcceptedHandler) HandleTeamInvitationAccepted(
    ctx context.Context,
    event *userevents.TeamInvitationAcceptedEvent,
) error {
    // Only process property_owner invitations
    if event.Role != "property_owner" {
        return nil
    }

    // Extract owner_id from metadata
    ownerIDStr, ok := event.Metadata["owner_id"].(string)
    if !ok {
        h.logger.Warn("owner_id not found in invitation metadata")
        return nil
    }

    ownerID, err := domain.ParseID(ownerIDStr)
    if err != nil {
        return fmt.Errorf("invalid owner_id in metadata: %w", err)
    }

    // Link user to owner
    owner, err := h.ownerRepo.FindByID(ctx, ownerID)
    if err != nil {
        return fmt.Errorf("failed to find owner: %w", err)
    }

    owner.UserID = &event.UserID
    owner.InvitationStatus = "accepted"
    owner.Status = "active"

    if err := h.ownerRepo.Update(ctx, owner); err != nil {
        return fmt.Errorf("failed to update owner: %w", err)
    }

    h.logger.Info("linked user to owner",
        domain.Field{Key: "owner_id", Value: ownerID},
        domain.Field{Key: "user_id", Value: event.UserID})

    return nil
}
```

### Phase 4: Register Event Handler

**File:** `cmd/api/bootstrap/modules/owner.go`

Register the handler to listen for team invitation events:

```go
func (m *OwnerModule) RegisterEventHandlers(subscriber events.Subscriber) error {
    handler := ownerevents.NewInvitationAcceptedHandler(
        m.ownerRepo,
        m.logger,
    )

    return subscriber.Subscribe(
        "user.team_invitation.accepted",
        handler.HandleTeamInvitationAccepted,
    )
}
```

### Phase 5: Update Owner Domain

**File:** `internal/modules/owner/domain/owner.go`

Add fields for user linking:

```go
type Owner struct {
    // ... existing fields ...

    // User account link (set when invitation is accepted)
    UserID *domain.ID

    // Invitation tracking
    InvitationStatus string  // none, pending, accepted, expired
}
```

### Phase 6: NATS Event Configuration

**File:** `configs/events/event_streams.json`

Ensure `user.team_invitation.accepted` is configured (likely already exists).

---

## Files to Create/Modify

### Phase 0: User Module (Prerequisites)

| Path | Type | Description |
|------|------|-------------|
| `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_team_invitation_metadata.sql` | New | Add metadata JSONB column to team_invitations |
| `internal/modules/user/domain/team_invitation.go` | Modify | Add Metadata field to entity |
| `internal/modules/user/domain/team_invitation_events.go` | Modify | Add Metadata to events and GetPayload() |
| `internal/modules/user/application/services/team_invitation_service.go` | Modify | Add Metadata to CreateInvitationRequest, pass through flow |

### Phase 1-5: Owner Module

#### New Files

| Path | Description |
|------|-------------|
| `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_owner_user_link.sql` | Add user_id and invitation_status to owners |
| `internal/modules/owner/infrastructure/events/invitation_accepted_handler.go` | Event handler to link user → owner |
| `internal/modules/owner/infrastructure/events/invitation_accepted_handler_test.go` | Unit tests for event handler |

#### Modified Files

| Path | Changes |
|------|---------|
| `internal/modules/owner/domain/owner.go` | Add UserID and InvitationStatus fields |
| `internal/modules/owner/application/services/owner_service_facade.go` | Call TeamInvitationService when sendInvitation=true |
| `internal/modules/owner/infrastructure/repositories/owner_repository.go` | Handle new fields |
| `cmd/api/bootstrap/modules/owner.go` | Inject TeamInvitationService, register event handler |

### Frontend (Optional - Phase 6)

| Path | Changes |
|------|---------|
| `frontend/maagi-ui/src/views/owners/AddOwner.vue` | Add "Send invitation email" toggle |
| `frontend/maagi-ui/src/services/owner.service.ts` | Add sendInvitation parameter to create request |

---

## Testing Strategy

### Unit Tests

| Component | Test |
|-----------|------|
| OwnerServiceFacade | CreateOwner with sendInvitation=true calls invitation service |
| InvitationAcceptedHandler | Correctly links user to owner on event |
| InvitationAcceptedHandler | Ignores non-property_owner invitations |

### Integration Tests

| Scenario | Validation |
|----------|------------|
| Create owner with invitation | Owner created, invitation sent |
| Accept invitation | User created, linked to owner, owner status = active |
| Create owner without invitation | No invitation sent, owner functional |

---

## Benefits of This Approach

1. **No new endpoints** - Reuses existing invitation infrastructure
2. **No new invitation entity** - Uses TeamInvitation with metadata
3. **Consistent UX** - Same acceptance flow as team members
4. **Maintainable** - Single invitation codebase to maintain
5. **Tested** - Leverages battle-tested invitation code
6. **Minimal changes** - ~200 lines of new code

---

## Success Criteria

1. ✅ Creating owner with `sendInvitation=true` sends invitation email
2. ✅ Owner receives professional invitation email
3. ✅ Owner can accept via password, passkey, or magic link
4. ✅ Accepted invitation creates user with `property_owner` role
5. ✅ User is automatically linked to owner record
6. ✅ Owner redirected to Owner Portal after acceptance
7. ✅ Creating owner without invitation works as before

---

## Timeline Estimate

### Phase 0: User Module Prerequisites

| Task | Effort |
|------|--------|
| Migration for metadata column | 0.25 hour |
| TeamInvitation entity update | 0.5 hour |
| TeamInvitation events update | 0.5 hour |
| TeamInvitationService update | 0.5 hour |
| Unit tests for metadata flow | 0.5 hour |
| **Phase 0 Subtotal** | **2.25 hours** |

### Phases 1-5: Owner Module

| Task | Effort |
|------|--------|
| Database migration (owner) | 0.5 hour |
| Owner domain updates | 0.5 hour |
| Owner service modification | 1 hour |
| Event handler implementation | 1 hour |
| DI wiring and registration | 0.5 hour |
| Unit tests | 1 hour |
| Integration testing | 1 hour |
| **Phases 1-5 Subtotal** | **5.5 hours** |

### Phase 6: Frontend (Optional)

| Task | Effort |
|------|--------|
| Add invitation toggle to form | 0.5 hour |
| Update owner service | 0.25 hour |
| **Phase 6 Subtotal** | **0.75 hour** |

---

| **Total (All Phases)** | **8.5 hours** |
|------------------------|---------------|
| **Backend Only (Phase 0-5)** | **7.75 hours** |
