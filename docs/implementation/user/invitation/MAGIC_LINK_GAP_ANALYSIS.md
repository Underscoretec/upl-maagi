# Magic Link Implementation - Gap Analysis

**Date:** 2025-11-27
**Purpose:** Document findings and gaps in the existing magic link implementation for team invitation acceptance flow

---

## Executive Summary

The existing magic link infrastructure was designed for **agency signup** (creating new tenants/organizations). The team invitation acceptance flow requires a **different use case**: accepting an invitation to join an existing organization as a team member. This document identifies what can be reused vs. what needs to be built.

---

## Existing Implementation Analysis

### Backend Components

#### 1. Magic Link Handler (`/internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`)

| Endpoint | Purpose | Reusable for Invitations? |
|----------|---------|---------------------------|
| `POST /auth/magic-link/request` | Request magic link email | ✅ YES - Can reuse for sending magic links |
| `POST /auth/magic-link/verify` | Verify token for existing users | ⚠️ PARTIAL - Returns login tokens, not suitable for new users |
| `POST /auth/magic-link/complete-signup` | Complete agency signup (create tenant) | ❌ NO - Creates tenants, not team members |
| `GET /auth/magic-link/wizard-status/:request_id` | Check signup wizard status | ❌ NO - Specific to tenant creation |
| `GET /auth/magic-link/stream/:request_id` | SSE stream for wizard progress | ❌ NO - Specific to tenant creation |

**Key Finding:** The `CompleteSignup` endpoint creates new **tenants** (organizations), not new **team members** within an existing tenant.

#### 2. Magic Link Service (`/internal/modules/auth/application/services/magic_link_service.go`)

| Method | Purpose | Reusable? |
|--------|---------|-----------|
| `RequestMagicLink` | Generate and send magic link | ✅ YES |
| `VerifyMagicLink` | Verify token for existing users | ⚠️ PARTIAL - Assumes user exists |
| `CompleteSignup` | Create tenant with signup data | ❌ NO |
| `ValidateAndConsumeMagicLinkForInvitation` | **NEW** - Validate for invitation flow | ✅ YES (Phase 4 addition) |

#### 3. Database Tables

| Table | Purpose | Reusable? |
|-------|---------|-----------|
| `auth.magic_links` | Store magic link tokens | ✅ YES |
| `auth.signup_requests` | Track signup wizard progress | ❌ NO - For agency signup only |

### Frontend Components

#### 1. Magic Link Verify View (`/frontend/maagi-ui/src/features/auth/views/MagicLinkVerifyView.vue`)

**Current Behavior:**
```typescript
// On successful verification:
sessionStorage.setItem('magic_link_token', token)
sessionStorage.setItem('magic_link_email', email)
router.push({ name: 'setup-wizard' })  // Redirects to tenant creation wizard
```

**Gap:** This view is hardcoded to redirect to the `setup-wizard` route for creating new agencies/tenants.

**What We Need:** A view that:
1. Recognizes invitation context (passed via URL or sessionStorage)
2. Redirects back to invitation acceptance page
3. Passes magic link token for final acceptance

#### 2. Magic Link Service (`/frontend/maagi-ui/src/services/magicLink.service.ts`)

| Method | Purpose | Reusable? |
|--------|---------|-----------|
| `requestMagicLink(email)` | Request magic link via API | ✅ YES |
| `verifyMagicLink(token)` | Verify token (expects AuthResponse) | ⚠️ PARTIAL - Type mismatch for invitation flow |

**Gap:** The `verifyMagicLink` method expects an `AuthResponse` with access tokens. For invitation flow, we need to:
1. Verify the magic link is valid
2. Return the verification status (not full auth tokens)
3. Keep the token for submission to `/invitations/accept`

#### 3. Magic Link Composable (`/frontend/maagi-ui/src/composables/useMagicLink.ts`)

| Feature | Purpose | Reusable? |
|---------|---------|-----------|
| `isRequesting`, `isVerifying` states | Loading states | ✅ YES |
| `error`, `successMessage` states | Error/success handling | ✅ YES |
| `requestMagicLink(email)` | Request magic link | ✅ YES |
| `verifyMagicLink(token)` | Verify + auto-login | ⚠️ PARTIAL - Login logic not needed |

**Gap:** The composable's `verifyMagicLink` method:
1. Expects user to already exist in the system
2. Calls `authStore.setAuth()` after verification
3. Redirects to dashboard

For invitation flow, we need different behavior after verification.

---

## Flow Comparison

### Existing Flow: Agency Signup with Magic Link

```
┌────────────────┐     ┌──────────────────┐     ┌─────────────────┐     ┌──────────────────┐
│ Landing Page   │────▶│ Request Magic    │────▶│ Email with Link │────▶│ Verify Magic     │
│ (New Agency)   │     │ Link Form        │     │ Sent to User    │     │ Link Page        │
└────────────────┘     └──────────────────┘     └─────────────────┘     └────────┬─────────┘
                                                                                  │
                                                                                  ▼
┌────────────────┐     ┌──────────────────┐     ┌─────────────────┐     ┌──────────────────┐
│ Dashboard      │◀────│ User Logged In   │◀────│ Tenant Created  │◀────│ Setup Wizard     │
│                │     │                  │     │                 │     │ (Agency Info)    │
└────────────────┘     └──────────────────┘     └─────────────────┘     └──────────────────┘
```

### Required Flow: Invitation Acceptance with Magic Link

```
┌────────────────┐     ┌──────────────────┐     ┌─────────────────┐     ┌──────────────────┐
│ Invitation     │────▶│ User Clicks      │────▶│ Invitation Page │────▶│ Select Magic     │
│ Email Received │     │ Accept Link      │     │ Shows Details   │     │ Link Option      │
└────────────────┘     └──────────────────┘     └─────────────────┘     └────────┬─────────┘
                                                                                  │
                                                                                  ▼
┌────────────────┐     ┌──────────────────┐     ┌─────────────────┐     ┌──────────────────┐
│ Dashboard      │◀────│ User Logged In   │◀────│ Accept API Call │◀────│ Magic Link       │
│                │     │ (JWT Returned)   │     │ with ML Token   │     │ Verification     │
└────────────────┘     └──────────────────┘     └─────────────────┘     └──────────────────┘
```

---

## Gap Summary

### Backend Gaps (Addressed in Phase 4)

| Gap | Solution | Status |
|-----|----------|--------|
| No method to validate magic link for invitation | Added `ValidateAndConsumeMagicLinkForInvitation` | ✅ Completed |
| No passwordless user creation | Added `NewUserPasswordlessWithRole` | ✅ Completed |
| No cross-module integration | Created `MagicLinkValidator` interface | ✅ Completed |
| Accept endpoint doesn't support magic link | Extended `AcceptInvitationRequest` with `magic_link_token` | ✅ Completed |

### Frontend Gaps (To Address in Phase 5)

| Gap | Proposed Solution | Effort |
|-----|-------------------|--------|
| No magic link option on invitation page | Add "Use Magic Link" button/tab | Low |
| `MagicLinkVerifyView` redirects to wizard | Create `InvitationMagicLinkVerifyView` or parameterize existing | Medium |
| No invitation context preservation | Store invitation token in sessionStorage before requesting magic link | Low |
| Service expects auth response | Add `verifyMagicLinkForInvitation` method | Low |
| Composable auto-logs in | Add invitation-specific verify method | Low |

---

## Proposed Solution for Phase 5

### Option A: Create New View (Recommended)

Create a dedicated `InvitationMagicLinkVerifyView.vue` that:
1. Reads invitation token from sessionStorage
2. Verifies magic link token
3. Calls `/api/v1/invitations/accept` with both tokens
4. Handles auth response (store tokens, redirect to dashboard)

**Pros:**
- Clean separation of concerns
- No risk of breaking existing agency signup flow
- Clear code path for invitation acceptance

**Cons:**
- Some code duplication with existing magic link view

### Option B: Parameterize Existing View

Add a `mode` query parameter to `MagicLinkVerifyView.vue`:
- `?mode=signup` → Existing behavior (redirect to wizard)
- `?mode=invitation` → New behavior (submit to invitation accept)

**Pros:**
- Less code duplication
- Reuses existing component

**Cons:**
- More complex component logic
- Risk of regressions in existing flow

### Recommended Approach: Option A

Given the significant differences in the flows, **Option A (new view)** is recommended for:
1. Safety: No risk to existing agency signup
2. Clarity: Clear separation of flows
3. Maintainability: Each flow can evolve independently

---

## Implementation Plan for Phase 5

### New Files to Create

1. **`InvitationMagicLinkVerifyView.vue`**
   - Route: `/invitations/verify-magic-link`
   - Reads `invitation_token` from sessionStorage
   - Verifies magic link and accepts invitation in one flow

2. **Service Extension (`teamInvitation.service.ts`)**
   - Add `acceptWithMagicLink(invitationToken, magicLinkToken, firstName, lastName)` method

3. **Composable Extension (`useInvitationAcceptance.ts`)**
   - Add `requestMagicLink()` method
   - Add `acceptWithMagicLink()` method

### Modifications to Existing Files

1. **`InvitationAcceptanceView.vue`**
   - Add "Use Magic Link" tab/button
   - Store invitation context before redirecting to magic link request
   - Handle return from magic link verification

2. **Router (`index.ts`)**
   - Add route for `/invitations/verify-magic-link`

3. **Translations (`en/team.json`, `fr/team.json`)**
   - Add magic link option translations

### Session Storage Strategy

```typescript
// Before requesting magic link
sessionStorage.setItem('invitation_context', JSON.stringify({
  token: invitationToken,
  firstName: firstName,
  lastName: lastName,
  email: invitationEmail
}))

// After magic link verification
const context = JSON.parse(sessionStorage.getItem('invitation_context'))
// Use context.token + magic_link_token for acceptance
```

---

## Code Reuse Summary

### Can Reuse As-Is

- `POST /auth/magic-link/request` endpoint
- `magicLink.service.ts` → `requestMagicLink()` method
- `useMagicLink.ts` → State management pattern, `requestMagicLink()` method
- UI patterns from existing magic link components

### Need to Create New

- `InvitationMagicLinkVerifyView.vue` - New view for invitation flow
- `acceptWithMagicLink()` - Service method for combined acceptance
- Route for `/invitations/verify-magic-link`
- Invitation context storage/retrieval logic

### Backend Already Complete (Phase 4)

- `ValidateAndConsumeMagicLinkForInvitation` service method
- Extended `AcceptInvitationRequest` with `magic_link_token`
- `NewUserPasswordlessWithRole` domain function
- `MagicLinkValidator` interface for cross-module integration

---

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Breaking existing agency signup | Low | High | Use separate view (Option A) |
| Session storage cleared | Low | Medium | Clear error messaging, retry option |
| Magic link expires during flow | Low | Low | 15-minute expiry is sufficient |
| Email mismatch (magic link vs invitation) | Low | Medium | Backend validates email match |

---

## Next Steps

1. ✅ Document gap analysis (this document)
2. 🔲 Implement Phase 5 frontend components
3. 🔲 Add translations
4. 🔲 Test end-to-end flow
5. 🔲 Update progress report
