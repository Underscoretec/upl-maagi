# Forgot Password Implementation

This document describes the forgot password and reset password functionality implemented in the MAAGI frontend.

## Overview

The forgot password flow consists of two main pages:
1. **Forgot Password** (`/forgot-password`) - Request password reset email
2. **Reset Password** (`/reset-password?token=xxx`) - Reset password with token

## Implementation Details

### Backend API Endpoints

The implementation uses the following backend endpoints:
- `POST /api/v1/auth/forgot-password` - Request password reset email
- `GET /api/v1/auth/reset-password/validate?token=xxx` - Validate reset token
- `POST /api/v1/auth/reset-password` - Reset password with token

### Files Modified/Created

#### 1. Auth API Service
**File**: `src/services/authApi.ts`

Added three methods:
- `forgotPassword(email: string)` - Request password reset
- `validateResetToken(token: string)` - Validate reset token
- `resetPassword(token: string, newPassword: string)` - Reset password with token

All methods use `skipAuth: true` and `skipAuthRedirect: true` to prevent authentication-related redirects during password reset flow.

#### 2. Forgot Password View
**File**: `src/features/auth/views/ForgotPasswordView.vue`

Features:
- Email input with validation
- Success state showing instructions to check email
- Helpful tips for users (check spam, wait a few minutes, etc.)
- Option to resend reset link
- Security: Always shows success message (no email enumeration)
- Bilingual support (English/French)

#### 3. Reset Password View
**File**: `src/features/auth/views/ResetPasswordView.vue` (NEW)

Features:
- Token validation on page load
- Loading state while validating token
- Invalid token error state with link to request new reset
- Password reset form with:
  - New password field
  - Confirm password field
  - Password requirements display
  - Real-time validation
- Success state with link to login
- Masked email display (if provided by backend)
- Bilingual support (English/French)

#### 4. Router Configuration
**File**: `src/router/index.ts`

Added route:
```typescript
{
  path: '/reset-password',
  name: 'reset-password',
  component: () => import('@/features/auth/views/ResetPasswordView.vue'),
  beforeEnter: requireGuest,
  meta: {
    title: 'Reset Password',
    layout: 'auth'
  }
}
```

Note: The forgot-password route already existed but was updated with proper meta information.

#### 5. Translations
**Files**:
- `src/locales/enhanced/en/auth.json`
- `src/locales/enhanced/fr/auth.json`

Added translation keys:
- `auth.forgotPasswordPage.*` - All strings for forgot password page
- `auth.resetPassword.*` - All strings for reset password page

## User Flow

### Forgot Password Flow

1. User clicks "Forgot Password?" link on login page
2. Redirected to `/forgot-password`
3. User enters email address and clicks "Send Reset Link"
4. Success message displayed (always shows success for security)
5. User checks email and clicks reset link
6. Link redirects to `/reset-password?token=xxx`

### Reset Password Flow

1. User lands on `/reset-password?token=xxx` from email link
2. Page validates token with backend
3. If valid:
   - Shows password reset form
   - User enters new password and confirmation
   - User submits form
   - Success message shown with link to login
4. If invalid:
   - Shows error message
   - Provides link to request new reset link
   - Provides link back to login

## Security Features

1. **No Email Enumeration**: Forgot password always shows success message regardless of whether email exists
2. **Token Validation**: Reset token is validated before showing password form
3. **Password Requirements**: Enforces minimum 8 characters
4. **Masked Email**: Shows masked email (e.g., `u***@example.com`) on reset page for user verification
5. **Guest-Only Access**: Both pages are only accessible to non-authenticated users

## Accessibility

- Proper HTML semantic elements
- Focus management (auto-focus on email/password inputs)
- ARIA labels via i18n
- Keyboard navigation support
- Clear error messages
- Loading states with spinners

## Responsive Design

- Mobile-first approach with Tailwind CSS
- Centered card layout
- Proper spacing and padding for all screen sizes
- Touch-friendly button sizes

## Integration with Existing Code

The implementation follows existing patterns:
- Uses `authApi` service for all API calls
- Follows Vue 3 Composition API with TypeScript
- Uses existing Tailwind CSS utility classes
- Matches styling of other auth pages (login, signup)
- Uses Heroicons for icons
- Integrates with Vue Router guard system

## Testing Recommendations

1. **Happy Path**:
   - Request password reset with valid email
   - Receive email and click link
   - Reset password successfully
   - Login with new password

2. **Error Cases**:
   - Invalid email format
   - Expired reset token
   - Mismatched passwords
   - Password too short

3. **Edge Cases**:
   - Token without proper URL parameter
   - Multiple reset requests
   - Using reset link after password already reset

4. **Localization**:
   - Test in both English and French
   - Verify all error messages are translated

## Future Enhancements

Potential improvements:
1. Add password strength indicator with visual feedback
2. Add rate limiting feedback for multiple reset requests
3. Add countdown timer for token expiration
4. Add option to cancel password reset
5. Add password visibility toggle
6. Add more detailed password requirements (uppercase, numbers, special chars)
