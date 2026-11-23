# Wizard Completion Auto-Login Fix - Validation Guide

## Issue Summary
**Problem:** After completing the wizard, users ended up in an invalid state where:
- User data existed in `localStorage` (`maagi_user_data`)
- Auth token was missing from `localStorage` (`maagi_access_token`)
- No redirect to dashboard occurred
- Error appeared: "Auth tokens missing from localStorage"

**Root Cause:** User's browser localStorage had user data from a previous session but the auth token had expired or been cleared, creating an inconsistent authentication state.

## Fix Applied
Modified `/Users/seby/Projects/MAAGI/frontend/maagi-ui/src/views/onboarding/SetupWizardView.vue`

### Changes Made (Lines 510-563)

1. **Flow Type Detection** - Added checks to determine wizard flow type:
   ```typescript
   const hasTokenInStorage = !!localStorage.getItem('maagi_access_token')
   const hasUserInStorage = !!localStorage.getItem('maagi_user_data')
   const hasAuthStoreAuth = authStore.isAuthenticated && authStore.user
   const hasExistingAuth = hasAuthStoreAuth || (hasTokenInStorage && hasUserInStorage)
   const hasMagicLinkToken = !!sessionStorage.getItem('magic_link_token')
   ```

2. **Authenticated Post-Login Flow** - Skip async signup if already authenticated:
   ```typescript
   if (hasExistingAuth && !hasMagicLinkToken) {
     console.log('✅ User already authenticated - redirecting to dashboard')
     await router.push({ name: 'dashboard' })
     return
   }
   ```

3. **Invalid State Cleanup** - Detect and clean up invalid authentication state:
   ```typescript
   if (hasUserInStorage && !hasTokenInStorage && !hasMagicLinkToken) {
     console.error('❌ Invalid state: User data exists but no token and no magic link')
     console.log('🧹 Clearing invalid localStorage and redirecting to start over...')

     localStorage.clear()
     sessionStorage.clear()

     error.value = 'Your session has expired. Please start the signup process again.'

     setTimeout(() => {
       window.location.href = '/'
     }, 2000)

     return
   }
   ```

## Validation Steps

### Scenario 1: Valid Authenticated User (Post-Login Wizard)
**Setup:**
1. User is logged in with valid tokens in localStorage
2. Navigate to wizard: `http://localhost:5173/onboarding/setup`

**Expected Behavior:**
- Console shows: `✅ User already authenticated - redirecting to dashboard`
- User is immediately redirected to `/dashboard`
- No wizard steps shown

**Validation:**
```javascript
// Browser Console
localStorage.getItem('maagi_access_token') // Should have value
localStorage.getItem('maagi_user_data') // Should have value
```

### Scenario 2: Invalid State (User Data Without Token) - PRIMARY FIX
**Setup:**
1. Open browser DevTools > Application > Local Storage
2. Set user data but NO token:
   ```javascript
   localStorage.setItem('maagi_user_data', JSON.stringify({
     id: 'test-user',
     email: 'test@example.com',
     firstName: 'Test',
     lastName: 'User'
   }))
   localStorage.removeItem('maagi_access_token')
   sessionStorage.clear()
   ```
3. Navigate to wizard: `http://localhost:5173/onboarding/setup`
4. Complete all wizard steps
5. Click "Complete Setup"

**Expected Behavior:**
- Console shows: `❌ Invalid state: User data exists but no token and no magic link`
- Console shows: `🧹 Clearing invalid localStorage and redirecting to start over...`
- Error message displays: "Your session has expired. Please start the signup process again."
- After 2 seconds, redirected to home page (`/`)
- localStorage and sessionStorage are completely cleared

**Validation:**
```javascript
// Browser Console (after redirect)
Object.keys(localStorage) // Should be empty []
Object.keys(sessionStorage) // Should be empty []
```

### Scenario 3: New Signup with Magic Link Token
**Setup:**
1. Clear all storage
2. Set magic link token:
   ```javascript
   sessionStorage.setItem('magic_link_token', 'test-token-123')
   sessionStorage.setItem('magic_link_email', 'newuser@example.com')
   localStorage.clear()
   ```
3. Navigate to wizard: `http://localhost:5173/onboarding/setup`
4. Complete all wizard steps
5. Click "Complete Setup"

**Expected Behavior:**
- Wizard loads normally
- User can complete all steps
- Async signup flow executes
- SSE connection established for progress updates
- After successful provisioning, user receives tokens and is redirected to dashboard

**Validation:**
```javascript
// Browser Console (after successful completion)
localStorage.getItem('maagi_access_token') // Should have new token
localStorage.getItem('maagi_user_data') // Should have new user data
sessionStorage.getItem('magic_link_token') // Should be cleared
```

## Testing Checklist

- [ ] Test Scenario 1: Authenticated user redirects to dashboard immediately
- [ ] Test Scenario 2: Invalid state is detected, cleaned up, and user is redirected
- [ ] Test Scenario 3: New signup with magic link token works normally
- [ ] Verify console messages match expected output
- [ ] Verify localStorage/sessionStorage state after each scenario
- [ ] Verify no JavaScript errors in console
- [ ] Test with hard refresh (Cmd+Shift+R / Ctrl+Shift+R) to ensure latest code

## Browser Console Commands for Testing

```javascript
// Check current storage state
console.log('Token:', !!localStorage.getItem('maagi_access_token'))
console.log('User:', !!localStorage.getItem('maagi_user_data'))
console.log('Magic Link:', !!sessionStorage.getItem('magic_link_token'))

// Create invalid state for testing
localStorage.setItem('maagi_user_data', JSON.stringify({id:'test'}))
localStorage.removeItem('maagi_access_token')
sessionStorage.clear()

// Clear all storage
localStorage.clear()
sessionStorage.clear()

// Create valid authenticated state
localStorage.setItem('maagi_access_token', 'test-token')
localStorage.setItem('maagi_user_data', JSON.stringify({
  id: 'test-user',
  email: 'test@example.com',
  roles: ['agency_admin'],
  uiProfile: 'AGENCY_DASHBOARD'
}))
```

## Expected Console Output Examples

### Valid Authenticated User:
```
🔍 Checking onboarding flow type: {
  hasTokenInStorage: true,
  hasUserInStorage: true,
  hasExistingAuth: true,
  hasMagicLinkToken: false
}
✅ User already authenticated - redirecting to dashboard
```

### Invalid State (User Data Without Token):
```
🔍 Checking onboarding flow type: {
  hasTokenInStorage: false,
  hasUserInStorage: true,
  hasExistingAuth: false,
  hasMagicLinkToken: false
}
❌ Invalid state: User data exists but no token and no magic link
🧹 Clearing invalid localStorage and redirecting to start over...
```

### New Signup with Magic Link:
```
🔍 Checking onboarding flow type: {
  hasTokenInStorage: false,
  hasUserInStorage: false,
  hasExistingAuth: false,
  hasMagicLinkToken: true
}
🚀 Initiating async signup flow...
```

## Files Modified

1. **Primary Fix:**
   - `/Users/seby/Projects/MAAGI/frontend/maagi-ui/src/views/onboarding/SetupWizardView.vue` (Lines 510-563)

2. **Test Files Created:**
   - `/Users/seby/Projects/MAAGI/frontend/maagi-ui/tests/e2e/wizard-completion.spec.ts`
   - `/Users/seby/Projects/MAAGI/frontend/maagi-ui/tests/e2e/wizard-invalid-state.spec.ts`

3. **Configuration Updated:**
   - `/Users/seby/Projects/MAAGI/frontend/maagi-ui/playwright.config.ts` (Added standalone wizard-tests project)

## Known Limitations

1. E2E tests have authentication setup issues that prevent full automated validation
2. Manual testing is currently the most reliable validation method
3. Browser cache may prevent latest code from loading - always use hard refresh

## Troubleshooting

### Issue: Fix doesn't appear to work
**Solution:** Hard refresh the browser (Cmd+Shift+R or Ctrl+Shift+R) to clear cache

### Issue: Still seeing old error messages
**Solution:** Check browser console - if you see old error text, clear browser cache completely

### Issue: Wizard doesn't load at all
**Solution:** Verify backend is running (`make run-local`) and frontend dev server is running (`npm run dev`)

### Issue: Can't reproduce invalid state
**Solution:** Use browser DevTools to manually set localStorage/sessionStorage as shown in validation steps

## Success Criteria

✅ Invalid authentication state is detected and cleaned up automatically
✅ User sees clear error message explaining session expired
✅ User is redirected to start signup process again
✅ No "Auth tokens missing from localStorage" error in stuck state
✅ Authenticated users can complete wizard and redirect properly
✅ New signups with magic link tokens work correctly

## Additional Notes

- This fix prevents users from getting stuck in an invalid authentication state
- The cleanup is automatic and requires no user intervention beyond restarting signup
- All three wizard flows (authenticated post-login, invalid state, new signup) are now properly handled
- Console logging has been added for debugging and validation purposes
