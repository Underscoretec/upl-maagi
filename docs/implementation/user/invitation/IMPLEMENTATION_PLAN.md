# Invitation Acceptance Implementation Plan

## Overview

This document outlines the implementation plan for the invitation acceptance flow with passwordless authentication (Passkey/WebAuthn and Magic Link).

## Implementation Phases

### Phase 1: Backend - Token Validation Endpoint (Priority: HIGH)
**Owner:** Backend Team
**Status:** ✅ COMPLETED

#### Tasks:
1. [x] Create `GET /api/v1/invitations/validate` endpoint (public)
   - Validates token without accepting
   - Returns invitation details (email, role, org, inviter)
   - Returns token status (valid, expired, already_used)

2. [x] Add invitation details to validation response:
   - Organization name
   - Role name and permissions
   - Inviter name
   - Expiration date

#### API Contract:
```
GET /api/v1/invitations/validate?token={token}

Response (200):
{
  "success": true,
  "data": {
    "id": "uuid",
    "email": "user@example.com",
    "role": "property_manager",
    "role_name": "Property Manager",
    "organization_name": "MAAGI Demo Company",
    "inviter_name": "Admin User",
    "expires_at": "2025-12-04T00:00:00Z",
    "status": "pending"
  }
}

Response (400/404):
{
  "success": false,
  "error": "Invalid or expired invitation token"
}
```

---

### Phase 2: Frontend - Route & Basic View (Priority: HIGH)
**Owner:** Frontend Team
**Status:** ✅ COMPLETED

#### Tasks:
1. [x] Add `/invitations/accept` route to router
2. [x] Create `InvitationAcceptanceView.vue` with:
   - Loading state (token validation)
   - Error state (invalid/expired token)
   - Invitation details panel
   - User information form (first/last name)
3. [x] Create `useInvitationAcceptance` composable
4. [x] Add translation keys (EN/FR)

---

### Phase 3: Password Authentication Flow (Priority: HIGH)
**Owner:** Both Teams
**Status:** ✅ COMPLETED

#### Backend Tasks:
1. [x] Extend `AcceptInvitation` to accept firstName, lastName, password
2. [x] Add user creation with password hashing for new users
3. [x] Generate JWT tokens on successful acceptance
4. [x] Return user info + tokens in response

#### Frontend Tasks:
1. [x] Implement password authentication option
2. [x] Add password validation (strength requirements)
3. [x] Add password confirmation field
4. [x] Add password strength indicator
5. [x] Integrate with existing `acceptInvitation` API
6. [x] Handle auth store initialization after acceptance
7. [x] Redirect to dashboard on success (role-aware)

#### API Contract:
```
POST /api/v1/invitations/accept

Request:
{
  "token": "invitation-token",
  "first_name": "John",
  "last_name": "Doe",
  "password": "securePassword123"
}

Response (200):
{
  "success": true,
  "message": "Invitation accepted successfully",
  "data": {
    "user": {
      "id": "user-uuid",
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "tenant_id": "tenant-uuid",
      "roles": ["property_manager"]
    },
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

---

### Phase 4: Backend - Magic Link Integration (Priority: MEDIUM)
**Owner:** Backend Team
**Status:** ✅ COMPLETED

#### Tasks:
1. [x] Extend `acceptInvitation` to support `magic_link_token` parameter
2. [x] Create flow to link magic link verification with invitation acceptance
3. [x] Ensure atomic user creation (invitation + magic link in one transaction)
4. [x] Add passwordless user domain functions

#### Implementation Notes:
- Leverages existing magic link infrastructure (`/auth/magic-link/request`)
- Created `MagicLinkValidator` interface for cross-module integration
- Added `NewUserPasswordlessWithRole` for passwordless user creation
- Magic link email must match invitation email (security check)

#### API Contract Extension:
```
POST /api/v1/invitations/accept

Body (with magic link - passwordless):
{
  "token": "invitation-token",
  "magic_link_token": "verified-magic-link-token",
  "first_name": "John",
  "last_name": "Doe"
}

Body (with password):
{
  "token": "invitation-token",
  "first_name": "John",
  "last_name": "Doe",
  "password": "securePassword123"
}
```

---

### Phase 5: Frontend - Magic Link Flow (Priority: MEDIUM)
**Owner:** Frontend Team
**Status:** Not Started

#### Tasks:
1. [ ] Create `MagicLinkRequest.vue` component
2. [ ] Implement magic link request flow
3. [ ] Store invitation context in sessionStorage
4. [ ] Create `InvitationMagicLinkVerifyView.vue`
5. [ ] Handle magic link verification + invitation acceptance
6. [ ] Add route for `/invitations/verify-magic-link`

---

### Phase 6: Backend - WebAuthn/Passkey Support (Priority: MEDIUM)
**Owner:** Backend Team
**Status:** Not Started

#### Tasks:
1. [ ] Create database migration for `passkey_credentials` table
2. [ ] Implement `POST /api/v1/auth/passkey/challenge` endpoint
3. [ ] Implement `POST /api/v1/auth/passkey/register` endpoint
4. [ ] Integrate passkey registration with invitation acceptance
5. [ ] Implement passkey login for future sessions

#### Database Schema:
```sql
CREATE TABLE user_management.passkey_credentials (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES user_management.users(id),
  credential_id BYTEA NOT NULL UNIQUE,
  public_key BYTEA NOT NULL,
  counter INTEGER NOT NULL DEFAULT 0,
  aaguid BYTEA,
  transports TEXT[],
  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  last_used_at TIMESTAMP WITH TIME ZONE
);
```

---

### Phase 7: Frontend - WebAuthn/Passkey Flow (Priority: MEDIUM)
**Owner:** Frontend Team
**Status:** Not Started

#### Tasks:
1. [ ] Create WebAuthn utility functions (`webauthn.ts`)
2. [ ] Create `PasskeyRegistration.vue` component
3. [ ] Implement browser capability detection
4. [ ] Integrate WebAuthn credential creation
5. [ ] Handle passkey registration + invitation acceptance
6. [ ] Add fallback messaging for unsupported browsers

---

### Phase 8: Testing (Priority: HIGH)
**Owner:** Both Teams
**Status:** Not Started

#### Backend Tests:
1. [ ] Unit tests for invitation validation endpoint
2. [ ] Unit tests for invitation acceptance with password
3. [ ] Unit tests for passkey challenge/register endpoints
4. [ ] Integration tests for invitation acceptance flows
5. [ ] API tests for all new endpoints

#### Frontend Tests:
1. [ ] Unit tests for `useInvitationAcceptance` composable
2. [ ] Component tests for all new views/components
3. [ ] E2E tests with Playwright:
   - Password acceptance flow
   - Magic link acceptance flow
   - Invalid token handling
   - WebAuthn flow (where supported)

---

### Phase 9: Polish & Accessibility (Priority: MEDIUM)
**Owner:** Frontend Team
**Status:** Not Started

#### Tasks:
1. [ ] WCAG 2.1 AA compliance audit
2. [ ] Keyboard navigation testing
3. [ ] Screen reader testing
4. [ ] Loading states and animations
5. [ ] Error message improvements
6. [ ] Mobile responsiveness

---

## Dependencies

| Phase | Depends On |
|-------|------------|
| Phase 2 (FE Route) | Phase 1 (BE Validation) |
| Phase 3 (Password Flow) | Phase 2 (FE Route) |
| Phase 5 (FE Magic Link) | Phase 4 (BE Magic Link) |
| Phase 7 (FE Passkey) | Phase 6 (BE Passkey) |
| Phase 8 (Testing) | All implementation phases |

## Files Modified/Created

### Phase 1 (Backend)
- `internal/modules/user/application/services/team_invitation_service.go`
- `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`
- `cmd/api/bootstrap/modules/user.go`

### Phase 2 (Frontend)
- `frontend/maagi-ui/src/router/index.ts`
- `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue`
- `frontend/maagi-ui/src/composables/useInvitationAcceptance.ts`
- `frontend/maagi-ui/src/services/teamInvitation.service.ts`
- `frontend/maagi-ui/src/types/teamInvitation.ts`
- `frontend/maagi-ui/src/locales/enhanced/en/team.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/team.json`

### Phase 3 (Both)
- `internal/modules/user/application/services/team_invitation_service.go`
- `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`
- `internal/modules/auth/application/services/authentication_service.go`
- `cmd/api/bootstrap/modules/user.go`
- `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue`
- `frontend/maagi-ui/src/composables/useInvitationAcceptance.ts`

## Success Criteria

1. ✅ Users can click invitation links and see invitation details
2. ✅ Users can accept invitations using Password (immediate)
3. [ ] Users can accept invitations using Magic Link (email-based)
4. [ ] Users can accept invitations using Passkey/WebAuthn (biometric)
5. ✅ Password flow results in authenticated user redirected to dashboard
6. [ ] All tests passing (unit, integration, E2E)
7. [ ] WCAG 2.1 AA accessibility compliance
8. ✅ Both English and French translations complete

## Test URLs

**Invitation acceptance page (with valid token):**
```
http://localhost:5173/invitations/accept?token=YOUR_TOKEN_HERE
```

**Create test invitation via API:**
```bash
curl -X POST http://localhost:8080/api/v1/users/invitations/bulk \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "invitations": [
      {"email": "newuser@test.com", "role": "property_manager"}
    ]
  }'
```
