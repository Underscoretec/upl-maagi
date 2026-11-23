# Agency Onboarding Redirect Issue - Fix Proposal

**Date:** 2025-10-10
**Status:** Proposed
**Priority:** Critical
**Affects:** Agency signup flow

## Problem Statement

After clicking the magic link activation email and being redirected to `/auth/verify?token=...&email=...`, users are incorrectly redirected to `/login?redirect=/dashboard` instead of proceeding to the setup wizard (`/onboarding/setup`).

### Current Broken Flow

```
1. User clicks magic link: /auth/verify?token=ABC123&email=brody@cbs.com
2. MagicLinkVerification.vue loads and calls verifyMagicLink(token)
3. Backend returns: {code: "signup_incomplete", message: "Please complete the agency signup wizard"}
4. Component detects signup_incomplete and redirects to /onboarding/setup
5. ❌ PROBLEM: Router guards intercept and redirect to /login?redirect=/dashboard
```

### Expected Flow

```
1. User clicks magic link: /auth/verify?token=ABC123&email=brody@cbs.com
2. MagicLinkVerification.vue loads and calls verifyMagicLink(token)
3. Backend returns: {code: "signup_incomplete", message: "Please complete the agency signup wizard"}
4. Component detects signup_incomplete and redirects to /onboarding/setup
5. ✅ User lands on setup wizard and completes agency onboarding
```

## Root Cause Analysis

### Issue #1: Route Guard Interference

The `/onboarding/setup` route (name: `setup-wizard`) has **no authentication guard** configured:

```typescript
// frontend/maagi-ui/src/router/index.ts:240-248
{
  path: '/onboarding/setup',
  name: 'setup-wizard',
  component: () => import('@/views/onboarding/SetupWizardView.vue'),
  meta: {
    title: 'Setup Wizard',
    requiresAuth: false,  // ✅ Correct - should allow unauthenticated access
    layout: 'auth'
  }
}
```

**However**, the global `tenantGuard` (line 2385) runs on **every route** and checks:

```typescript
// frontend/maagi-ui/src/router/guards/tenantGuard.ts:16-27
export async function tenantGuard(to, from, next) {
  const authStore = useAuthStore()

  // Skip tenant checks for auth routes
  const authRoutes = ['login', 'register', 'forgot-password']
  if (authRoutes.includes(to.name as string)) {
    next()
    return
  }

  // ❌ PROBLEM: setup-wizard is NOT in the skip list
  // So it checks: if (!authStore.isAuthenticated) -> redirects to login
  if (!authStore.isAuthenticated) {
    next()  // Actually continues, but...
    return
  }
  // ...
}
```

### Issue #2: Auth Store State Not Initialized

When `MagicLinkVerification.vue` receives the `signup_incomplete` error:

1. It does **NOT** call `authStore.$patch()` or update any auth state
2. `authStore.isAuthenticated` remains `false`
3. When navigating to `/onboarding/setup`, the route guards check authentication
4. Since user is not authenticated, guards redirect to `/login?redirect=/dashboard`

**Current code in MagicLinkVerification.vue (lines 138-157):**

```typescript
} catch (err: any) {
  const errorMessage = err?.message || String(err)

  if (errorMessage.includes('complete') ||
      errorMessage.includes('signup_incomplete') ||
      errorMessage.includes('wizard') ||
      errorMessage.includes('agency signup')) {
    // Clear the error since this is expected for new signups
    localError.value = null

    // Store the token for the wizard to use
    sessionStorage.setItem('magic_link_token', token)
    sessionStorage.setItem('magic_link_email', route.query.email as string || '')

    // ❌ PROBLEM: Redirects WITHOUT updating auth state
    verified.value = true
    router.push({ name: 'setup-wizard' })
    return
  }
  // ...
}
```

### Issue #3: Auth API Error Handling

The backend correctly returns a `signup_incomplete` error with `details` field:

```go
// internal/modules/auth/application/services/magic_link_service.go:227-228
if magicLink.TenantID == nil {
  return nil, domain.NewBusinessLogicError("signup_incomplete",
    "Please complete the agency signup wizard to create your account")
}
```

But the frontend `magicLink.service.ts` (lines 83-112) tries to extract the details but the error structure might not match:

```typescript
// frontend/maagi-ui/src/services/magicLink.service.ts:83-111
} catch (error: any) {
  const originalData = error.response?.data || {}
  const transformedDetails = error.details || {}

  const detailsText = originalData.details || transformedDetails.details || ''
  const messageText = originalData.message || error.message || 'Invalid or expired magic link'

  // ❌ PROBLEM: Complex error parsing that might fail
  const fullMessage = detailsText ? `${messageText}: ${detailsText}` : messageText
  throw new Error(fullMessage)
}
```

## Proposed Solution

### Fix #1: Update tenantGuard to Skip Setup Wizard Routes

Add all onboarding-related routes to the skip list in `tenantGuard`:

```typescript
// frontend/maagi-ui/src/router/guards/tenantGuard.ts
export async function tenantGuard(to, from, next) {
  const tenantStore = useTenantStore()
  const authStore = useAuthStore()

  // Skip tenant checks for auth and onboarding routes
  const skipRoutes = [
    'login',
    'register',
    'forgot-password',
    'setup-wizard',           // ✅ ADD THIS
    'magic-link-verify',      // ✅ ADD THIS
    'onboarding-welcome',     // ✅ ADD THIS (if exists)
    'signup-agency',          // ✅ ADD THIS
    'signup-agency-magic-link' // ✅ ADD THIS
  ]

  if (skipRoutes.includes(to.name as string)) {
    next()
    return
  }

  // Skip tenant checks if user is not authenticated
  if (!authStore.isAuthenticated) {
    next()
    return
  }
  // ... rest of tenant guard logic
}
```

### Fix #2: Simplify MagicLinkVerification Error Handling

Remove complex error detection and rely on the error code from the backend:

```typescript
// frontend/maagi-ui/src/components/auth/MagicLinkVerification.vue
const performVerification = async () => {
  const token = route.query.token as string

  if (!token) {
    localError.value = 'Missing verification token. Please use the link from your email.'
    return
  }

  try {
    const response = await verifyMagicLink(token)

    // Successful verification - user exists and is logging in
    if (response.accessToken && response.user) {
      authStore.$patch({
        accessToken: response.accessToken,
        refreshToken: response.refreshToken || null,
        user: response.user,
        sessionExpiresAt: response.expiresIn ? Date.now() + (response.expiresIn * 1000) : null
      })
    }

    verified.value = true
    setTimeout(() => {
      router.push({ name: 'setup-wizard' })
    }, 2000)

  } catch (err: any) {
    // ✅ SIMPLIFIED: Check for specific error code
    if (err?.code === 'signup_incomplete' ||
        err?.message?.includes('signup_incomplete')) {

      // Store session data for wizard
      sessionStorage.setItem('magic_link_token', token)
      sessionStorage.setItem('magic_link_email', route.query.email as string || '')

      // Redirect immediately to wizard
      verified.value = true
      router.push({ name: 'setup-wizard' })
      return
    }

    // Other errors are handled by composable
    console.error('Verification failed:', err)
  }
}
```

### Fix #3: Ensure Backend Error Structure is Consistent

Update `magicLinkService.verifyMagicLink()` to properly extract error code:

```typescript
// frontend/maagi-ui/src/services/magicLink.service.ts
async verifyMagicLink(token: string): Promise<MagicLinkVerifyResponse> {
  try {
    const payload: MagicLinkVerifyPayload = { token }

    const response = await this.client.post<ApiResponse<MagicLinkVerifyResponse>>(
      '/auth/magic-link/verify',
      payload,
      { skipAuth: true, skipAuthRedirect: true } as any
    )

    const data = handleApiResponse(response)

    // Store authentication tokens
    if (data.accessToken) {
      localStorage.setItem('maagi_access_token', data.accessToken)
      localStorage.setItem('token', data.accessToken)
    }

    if (data.refreshToken) {
      localStorage.setItem('maagi_refresh_token', data.refreshToken)
      localStorage.setItem('refreshToken', data.refreshToken)
    }

    if (data.user) {
      localStorage.setItem('maagi_user_data', JSON.stringify(data.user))
    }

    return data
  } catch (error: any) {
    // ✅ IMPROVED: Extract error code and preserve it
    const errorCode = error.response?.data?.code || error.code || 'unknown'
    const errorMessage = error.response?.data?.message || error.message || 'Invalid or expired magic link'
    const details = error.response?.data?.details || ''

    const enhancedError: any = new Error(errorMessage)
    enhancedError.code = errorCode  // ✅ Preserve error code
    enhancedError.details = details
    enhancedError.originalData = error.response?.data || {}

    throw enhancedError
  }
}
```

### Fix #4: Update Backend Error Response

Ensure the backend returns a consistent error structure with `code` field:

```go
// internal/modules/auth/interfaces/http/handlers/magic_link_handler.go:102-107
case *domain.BusinessLogicError:
  // Check if this is a new signup that needs to complete wizard
  if e.Code == "signup_incomplete" {
    // ✅ ENSURE: Error response includes both message and code
    c.JSON(http.StatusUnauthorized, gin.H{
      "error":   "Unauthorized",
      "code":    e.Code,           // ✅ Include error code
      "message": e.Message,
      "details": "Please complete the agency signup wizard to create your account",
    })
    return
  }
```

## Implementation Plan

### Phase 1: Router Guard Fixes (Priority: Critical)

1. **Update `tenantGuard.ts`** to skip setup wizard routes:
   - File: `frontend/maagi-ui/src/router/guards/tenantGuard.ts`
   - Add setup-wizard and related routes to skip list
   - Test: Navigate to `/onboarding/setup` without auth - should NOT redirect

2. **Update route meta** to explicitly disable auth guards:
   - File: `frontend/maagi-ui/src/router/index.ts`
   - Ensure `requiresAuth: false` is set on setup-wizard route
   - Consider adding `skipTenantGuard: true` meta flag

### Phase 2: Error Handling Improvements (Priority: High)

3. **Simplify MagicLinkVerification error detection**:
   - File: `frontend/maagi-ui/src/components/auth/MagicLinkVerification.vue`
   - Replace string matching with error code check
   - Remove setTimeout delay before redirect (immediate redirect is better UX)

4. **Enhance magicLink.service error extraction**:
   - File: `frontend/maagi-ui/src/services/magicLink.service.ts`
   - Preserve `error.code` field in thrown error
   - Simplify error structure for easier consumption

### Phase 3: Backend Consistency (Priority: Medium)

5. **Standardize error response format**:
   - File: `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`
   - Ensure all error responses include `code`, `message`, and `details` fields
   - Document error codes in API documentation

### Phase 4: Testing (Priority: High)

6. **End-to-End Testing**:
   - Test magic link flow from email → verification → wizard → dashboard
   - Test with existing users (should authenticate directly)
   - Test with new signups (should redirect to wizard)
   - Test expired/invalid tokens (should show error)
   - Test navigation guards don't interfere

## Testing Checklist

- [ ] New agency signup flow:
  - [ ] Click magic link from email
  - [ ] Verify redirect to `/onboarding/setup` (NOT `/login`)
  - [ ] Complete wizard steps
  - [ ] Verify redirect to dashboard after completion
  - [ ] Verify user is authenticated after wizard

- [ ] Existing user login flow:
  - [ ] Click magic link from email
  - [ ] Verify direct authentication (no wizard redirect)
  - [ ] Verify redirect to appropriate dashboard based on role

- [ ] Error scenarios:
  - [ ] Expired magic link shows error message
  - [ ] Invalid token shows error message
  - [ ] Already-used magic link shows error message

- [ ] Route guard behavior:
  - [ ] Unauthenticated users can access `/onboarding/setup`
  - [ ] Unauthenticated users can access `/auth/verify`
  - [ ] Authenticated users are redirected from onboarding routes

## Success Criteria

1. ✅ Users can click magic link and reach setup wizard without login redirect
2. ✅ Setup wizard is accessible without authentication
3. ✅ After completing wizard, users are properly authenticated
4. ✅ Existing users can still use magic links for direct login
5. ✅ Error messages are clear and actionable
6. ✅ No console errors during the flow

## Rollback Plan

If issues arise after deployment:

1. **Immediate**: Revert `tenantGuard.ts` changes (restore original skip list)
2. **Temporary**: Disable magic link signup (force email/password signup)
3. **Communication**: Notify users via email about temporary login issues
4. **Investigation**: Review server logs and frontend errors
5. **Hotfix**: Deploy targeted fix within 24 hours

## Related Files

### Frontend
- `frontend/maagi-ui/src/router/guards/tenantGuard.ts` - Route guard that needs updating
- `frontend/maagi-ui/src/components/auth/MagicLinkVerification.vue` - Verification component
- `frontend/maagi-ui/src/services/magicLink.service.ts` - Magic link API service
- `frontend/maagi-ui/src/router/index.ts` - Route definitions
- `frontend/maagi-ui/src/composables/useOnboarding.ts` - Onboarding state management

### Backend
- `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go` - HTTP handlers
- `internal/modules/auth/application/services/magic_link_service.go` - Business logic
- `internal/shared/domain/errors.go` - Error definitions

## Additional Considerations

### Security
- Ensure setup wizard routes don't expose sensitive data to unauthenticated users
- Validate magic link token on every wizard step submission
- Prevent CSRF attacks with proper token validation

### Performance
- Consider caching wizard state in sessionStorage to prevent data loss on refresh
- Add loading states during async operations
- Implement retry logic for network failures

### User Experience
- Show clear progress indicators during provisioning
- Provide helpful error messages with recovery options
- Allow users to restart wizard if they navigate away
- Save partial wizard progress (consideration for future enhancement)

## Timeline

- **Investigation & Documentation**: 1 day (✅ Complete)
- **Implementation**: 2 days
  - Day 1: Router guard fixes + error handling
  - Day 2: Backend consistency + testing
- **QA Testing**: 1 day
- **Deployment**: 0.5 days
- **Monitoring**: 3 days post-deployment

**Total Estimated Time**: 4.5 days

## Conclusion

The redirect issue is caused by route guards intercepting navigation to the setup wizard when users are not authenticated. The fix requires:

1. Updating route guards to skip authentication checks for onboarding routes
2. Simplifying error detection in MagicLinkVerification component
3. Ensuring consistent error structure from backend to frontend

This is a **critical bug** that blocks the primary signup flow for new agencies. The proposed solution is low-risk and maintains backward compatibility with existing magic link flows for authenticated users.
