# Forgot Password - Testing Checklist

## Pre-requisites
- Backend API running with forgot password endpoints
- Email service configured (or console logging for development)
- Frontend development server running

## Test Cases

### 1. Forgot Password Page (`/forgot-password`)

#### Access
- [ ] Navigate to `/forgot-password`
- [ ] Verify page loads correctly
- [ ] Verify "MAAGI" logo is displayed
- [ ] Verify page title "Reset Your Password" is shown
- [ ] Verify description text is visible
- [ ] Verify "Back to Sign In" link is present

#### Form Validation
- [ ] Try submitting empty form - should show "Email address is required"
- [ ] Enter invalid email (e.g., "test") - should show "Please enter a valid email address"
- [ ] Enter valid email - should accept it

#### Form Submission
- [ ] Enter valid email: `test@example.com`
- [ ] Click "Send Reset Link"
- [ ] Verify loading state shows (spinner + "Sending..." text)
- [ ] Verify success state appears after submission
- [ ] Verify success message includes the email address
- [ ] Verify helpful tips are displayed (check spam, etc.)

#### Success State
- [ ] Verify "Check Your Email" title is shown
- [ ] Verify helpful tips section is visible
- [ ] Click "Send Another Link" - should reset form and allow new submission
- [ ] Click "Back to Sign In" - should navigate to login page

#### Error Handling
- [ ] Test with backend API down - should show error message
- [ ] Verify error message is user-friendly

#### Navigation
- [ ] Click "Back to Sign In" link - should navigate to `/login`
- [ ] Verify forgot password link exists on login page

### 2. Reset Password Page (`/reset-password?token=xxx`)

#### Token Validation
- [ ] Navigate to `/reset-password` without token - should redirect to `/forgot-password`
- [ ] Navigate with invalid token - should show "invalid token" error
- [ ] Navigate with expired token - should show "expired token" error
- [ ] Navigate with valid token - should show password reset form

#### Loading State
- [ ] Verify loading spinner shows while validating token
- [ ] Verify "Validating reset link..." message appears

#### Invalid Token State
- [ ] Verify error icon (red circle with X) is shown
- [ ] Verify error message "This password reset link is invalid or has expired" appears
- [ ] Verify "Request a new reset link" button is present
- [ ] Verify "Back to Sign In" button is present
- [ ] Click "Request a new reset link" - should navigate to `/forgot-password`
- [ ] Click "Back to Sign In" - should navigate to `/login`

#### Form Display (Valid Token)
- [ ] Verify masked email is displayed (if provided by backend)
- [ ] Verify "New Password" field is present and focused
- [ ] Verify "Confirm Password" field is present
- [ ] Verify password requirements text is shown
- [ ] Verify "Back to Sign In" link is present

#### Form Validation
- [ ] Try submitting with empty passwords - button should be disabled
- [ ] Enter password less than 8 characters - should show error
- [ ] Enter different passwords in new/confirm fields - should show "Passwords do not match"
- [ ] Enter matching passwords >= 8 characters - should accept

#### Password Reset Submission
- [ ] Enter valid new password: `TestPassword123`
- [ ] Enter same password in confirm field
- [ ] Click "Reset Password"
- [ ] Verify loading state shows (spinner + "Resetting..." text)
- [ ] Verify success state appears after submission

#### Success State
- [ ] Verify success icon (green circle with checkmark) is shown
- [ ] Verify "Password Reset Successfully" title appears
- [ ] Verify success message is displayed
- [ ] Verify "Sign In" button is present
- [ ] Click "Sign In" - should navigate to `/login`

#### Error Handling
- [ ] Test with backend API down - should show error message
- [ ] Test with weak password (backend validation) - should show error
- [ ] Verify error message is user-friendly

### 3. Integration Tests

#### Full Flow
- [ ] Start at login page
- [ ] Click "Forgot Password?" link
- [ ] Enter email and submit
- [ ] Check email inbox (or logs)
- [ ] Copy reset link from email
- [ ] Open reset link in browser
- [ ] Enter new password
- [ ] Submit password reset
- [ ] Click "Sign In" on success page
- [ ] Login with new password
- [ ] Verify login succeeds

#### Security Tests
- [ ] Try using same reset token twice - second attempt should fail
- [ ] Verify reset link expires after configured time
- [ ] Verify masked email doesn't reveal full address
- [ ] Verify forgot password doesn't reveal if email exists (always shows success)

### 4. Accessibility Tests

#### Keyboard Navigation
- [ ] Tab through all form fields
- [ ] Submit forms with Enter key
- [ ] Verify focus indicators are visible
- [ ] Verify auto-focus on email/password inputs works

#### Screen Reader
- [ ] Test with screen reader
- [ ] Verify all labels are announced
- [ ] Verify error messages are announced
- [ ] Verify success messages are announced

### 5. Responsive Design Tests

#### Mobile (< 640px)
- [ ] Verify layout is readable
- [ ] Verify buttons are touch-friendly
- [ ] Verify inputs are properly sized
- [ ] Verify no horizontal scrolling

#### Tablet (640px - 1024px)
- [ ] Verify layout adapts properly
- [ ] Verify all elements are accessible

#### Desktop (> 1024px)
- [ ] Verify centered card layout
- [ ] Verify proper spacing and padding

### 6. Internationalization Tests

#### English (en)
- [ ] Verify all text is in English
- [ ] Verify error messages are in English
- [ ] Verify success messages are in English

#### French (fr)
- [ ] Change language to French (if language switcher exists)
- [ ] Verify all text is in French
- [ ] Verify error messages are in French
- [ ] Verify success messages are in French

## Test Results

| Test Category | Status | Notes |
|---------------|--------|-------|
| Forgot Password Page | ⬜ | |
| Reset Password Page | ⬜ | |
| Integration Tests | ⬜ | |
| Accessibility | ⬜ | |
| Responsive Design | ⬜ | |
| Internationalization | ⬜ | |

## Known Issues
<!-- Document any known issues here -->

## Notes
<!-- Add any additional testing notes here -->
