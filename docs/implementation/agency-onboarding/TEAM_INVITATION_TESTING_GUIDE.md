# Team Invitation Modal - Testing Guide

## Overview
This document provides comprehensive testing instructions for the newly implemented Team Invitation Modal feature as part of Phase 1 of the Agency Onboarding implementation plan.

## Implementation Summary

### Components Created/Modified
1. **TeamInvitationModal.vue** (New) - 4-step wizard for team invitations
2. **OnboardingWelcomeBanner.vue** (Modified) - Integrated modal trigger
3. **team.json** (en/fr) (Modified) - Added invitation translations

### Features Implemented
- ✅ 4-step wizard UI (Emails → Roles → Message → Review)
- ✅ Email parsing (comma and newline separated)
- ✅ Real-time email validation with count display
- ✅ Role assignment with permissions preview
- ✅ Optional custom welcome message
- ✅ Review screen before sending
- ✅ Success screen with next action options
- ✅ Bilingual support (English + French)
- ✅ Onboarding milestone tracking integration

## Prerequisites

### System Requirements
- Backend API running on `localhost:8080`
- Frontend dev server running on `localhost:5173`
- PostgreSQL database with migrations applied
- NATS JetStream for events
- Mail server (MailHog on `localhost:1025` for dev)

### Test Data
Use existing agency test account:
- **Email**: `agency009@maagi-demo.com`
- **Password**: `password123`
- **Role**: Agency Manager (has team invitation permissions)

## Manual Testing Procedure

### Test 1: Access the Modal

1. **Start both servers**:
   ```bash
   # Terminal 1: Backend
   make run-local

   # Terminal 2: Frontend
   cd frontend/maagi-ui && npm run dev
   ```

2. **Login as Agency Manager**:
   - Navigate to http://localhost:5173
   - Request magic link for `agency009@maagi-demo.com`
   - Check MailHog at http://localhost:1025
   - Click magic link to authenticate

3. **Verify Onboarding Banner Appears**:
   - After login, you should see the Onboarding Welcome Banner on the dashboard
   - Check that "Team Invited" milestone is displayed and **not** completed (checkmark absent)
   - Verify the "Go to Task" button is visible next to the milestone

4. **Open Team Invitation Modal**:
   - Click the "Go to Task" button for "Team Invited" milestone
   - Modal should open with overlay backdrop
   - Verify Step 1 (Emails) is displayed
   - Check that progress indicators show 4 steps at the top

**Expected Result**: Modal opens successfully showing Step 1 with email input textarea.

---

### Test 2: Step 1 - Email Input & Parsing

1. **Test Single Email**:
   - Enter: `john.doe@example.com`
   - Verify message appears: "Found 1 valid email address"

2. **Test Comma-Separated Emails**:
   - Clear and enter: `john.doe@example.com, jane.smith@example.com, bob.wilson@example.com`
   - Verify message: "Found 3 valid email addresses"

3. **Test Newline-Separated Emails**:
   - Clear and enter (press Enter after each):
     ```
     alice@example.com
     bob@example.com
     charlie@example.com
     david@example.com
     ```
   - Verify message: "Found 4 valid email addresses"

4. **Test Mixed Format**:
   - Enter: `john@example.com, jane@example.com\nbob@example.com\ncharlie@example.com, david@example.com`
   - Should parse all 5 emails correctly

5. **Test Invalid Emails**:
   - Enter: `invalidemail, @example.com, test@, good@example.com`
   - Should only count `good@example.com` as valid (1 email)

6. **Test Empty Input**:
   - Clear all text
   - "Next" button should be visible but clicking should show 0 emails found

7. **Navigate to Step 2**:
   - Enter at least 2 valid emails
   - Click "Next" button
   - Should transition to Step 2 (Role Assignment)

**Expected Result**: Email parsing works correctly for all formats, only counts valid emails, and navigation to Step 2 succeeds.

---

### Test 3: Step 2 - Role Assignment

1. **Verify Team Member List**:
   - Should see one card for each email entered in Step 1
   - Each card shows the email address
   - Each card has: First Name, Last Name, Role dropdown, Remove button

2. **Test Role Selection**:
   - Click role dropdown for first team member
   - Verify 5 roles appear:
     - Agency Manager
     - Property Manager
     - Finance Manager
     - Maintenance Coordinator
     - Leasing Agent
   - Select "Property Manager"

3. **Verify Permissions Display**:
   - After selecting role, permissions section should appear below
   - Should show 4 key permissions for the selected role
   - For Property Manager, verify permissions like:
     - "Manage assigned properties and units"
     - "Handle tenant applications and lease agreements"
     - "Create and track maintenance requests"
     - "View property financial summaries"

4. **Test Different Roles**:
   - Change role to "Finance Manager"
   - Verify permissions update to show finance-related permissions
   - Try all 5 roles to ensure permissions display correctly

5. **Test Optional Name Fields**:
   - Enter "John" in First Name for first team member
   - Enter "Doe" in Last Name
   - Leave second team member's name fields empty (should be optional)

6. **Test Remove Button**:
   - Click "Remove" on second team member
   - Card should be removed from list
   - Count of team members should decrease

7. **Test Validation**:
   - Try clicking "Next" without selecting roles for all members
   - Should not proceed (or show error)
   - Select roles for all remaining team members

8. **Navigate to Step 3**:
   - Ensure all team members have roles assigned
   - Click "Next"
   - Should transition to Step 3 (Message)

**Expected Result**: Role assignment works correctly, permissions display properly, optional fields work, and navigation succeeds.

---

### Test 4: Step 3 - Custom Welcome Message

1. **Verify Message Textarea**:
   - Should see large textarea with placeholder text
   - Placeholder suggests example message format
   - Help text should explain "This message will be included in the invitation email"

2. **Test Optional Message**:
   - Leave textarea empty and click "Next"
   - Should proceed to Step 4 (message is optional)
   - Go back to Step 3

3. **Test Custom Message**:
   - Enter a personalized message:
     ```
     Welcome to our team! We're excited to have you join us at MAAGI Properties.

     Please complete your profile setup at your earliest convenience. If you have
     any questions, feel free to reach out to me directly.

     Looking forward to working with you!
     ```
   - Message should be accepted without validation errors

4. **Navigate to Step 4**:
   - Click "Next"
   - Should transition to Step 4 (Review)

**Expected Result**: Custom message textarea works correctly, optional behavior is respected, and navigation succeeds.

---

### Test 5: Step 4 - Review & Send

1. **Verify Review Screen**:
   - Should see "Ready to Send" heading
   - Message: "You're about to send {count} invitations"
   - Count should match number of team members

2. **Verify Team Member Summary**:
   - Each team member should be displayed with:
     - Email address
     - Full name (if provided) or "No name provided"
     - Assigned role displayed clearly

3. **Verify Custom Message Preview**:
   - If custom message was entered, should see "Custom Message" section
   - Message content should be displayed in preview

4. **Test Back Navigation**:
   - Click "Back" button
   - Should return to Step 3
   - Navigate forward again to Step 4
   - All data should be preserved

5. **Test Cancel**:
   - Click "Cancel" button at bottom
   - Modal should close
   - Reopen modal - should start fresh at Step 1

6. **Send Invitations**:
   - Complete all steps again with at least 2 team members
   - Reach Step 4 (Review)
   - Click "Send Invitations" button
   - Button text should change to "Sending..."
   - Loading state should be visible

**Expected Result**: Review screen displays all data correctly, navigation works, and send action initiates properly.

---

### Test 6: Success State & API Integration

1. **Wait for API Response**:
   - After clicking "Send", wait for backend processing
   - Should see success screen replace wizard steps

2. **Verify Success Screen**:
   - Green checkmark icon displayed
   - Title: "Invitations Sent Successfully!"
   - Message showing count of invitations sent
   - Two action buttons:
     - "Next: Import Your Data"
     - "Go to Dashboard"

3. **Verify Backend Processing**:
   - Check backend logs for API calls:
     ```bash
     # Should see logs like:
     # "Creating bulk team invitations"
     # "Sending team invitation emails"
     # "Team invitation emails sent successfully"
     ```

4. **Verify Email Delivery**:
   - Open MailHog at http://localhost:1025
   - Should see invitation emails for each team member
   - Verify email subject: contains "Team Invitation" or similar
   - Open email and verify:
     - Recipient email is correct
     - Custom message is included (if provided)
     - Role information is present
     - Invitation link is present

5. **Verify Milestone Update**:
   - Click "Go to Dashboard" on success screen
   - Modal should close
   - Onboarding banner should refresh automatically
   - "Team Invited" milestone should now show green checkmark (completed)
   - Progress percentage should increase

6. **Verify Database State**:
   - Check database for invitation records:
     ```sql
     SELECT email, role, status, created_at
     FROM user_management.team_invitations
     ORDER BY created_at DESC LIMIT 5;
     ```
   - Should see new invitation records with status 'pending'

**Expected Result**: Invitations sent successfully, emails delivered, milestone marked complete, UI updates correctly.

---

### Test 7: Error Handling

1. **Test Network Error** (Simulate by stopping backend):
   - Stop the backend server
   - Complete all wizard steps
   - Click "Send Invitations" in Step 4
   - Should see error message displayed
   - Error message should be user-friendly
   - Should be able to retry after restarting backend

2. **Test API Error** (Invalid data):
   - This requires modifying the component temporarily to send invalid data
   - Or test with already-invited emails if backend validates this
   - Should display appropriate error message

3. **Test Loading State**:
   - Network throttling can be simulated in browser DevTools
   - Verify loading spinner/state is visible during long requests

**Expected Result**: Errors are caught and displayed gracefully, user can retry, no crashes occur.

---

### Test 8: Internationalization (French)

1. **Switch to French**:
   - Change browser language to French (or use language switcher if available)
   - Refresh application

2. **Verify French Translations**:
   - Open Team Invitation Modal
   - Verify all UI text is in French:
     - Step labels (Emails, Rôles, Message, Révision)
     - Button labels (Suivant, Retour, Annuler, Envoyer les Invitations)
     - Role names (Gestionnaire d'Agence, Gestionnaire Immobilier, etc.)
     - Permissions descriptions in French
     - Success message in French

3. **Test Full Flow in French**:
   - Complete entire wizard in French
   - Verify all steps work identically to English version

**Expected Result**: All text displays correctly in French, functionality identical to English.

---

### Test 9: Responsive Design (Mobile)

1. **Desktop View** (1920x1080):
   - Modal should be centered and max-width ~768px
   - All content visible without scrolling (per step)
   - Progress indicators clearly visible at top

2. **Tablet View** (768x1024):
   - Modal should adjust width appropriately
   - All buttons and inputs should be touch-friendly
   - No horizontal scrolling

3. **Mobile View** (375x667):
   - Modal should be full-width or near-full-width
   - Step content should stack vertically
   - Buttons should be full-width
   - Virtual keyboard should not obscure inputs

**Expected Result**: Modal is fully responsive and usable on all screen sizes.

---

### Test 10: Accessibility

1. **Keyboard Navigation**:
   - Tab through all form fields
   - Tab order should be logical (top to bottom, left to right)
   - "Next", "Back", "Cancel" buttons should be reachable via Tab
   - Enter key should submit current step/form
   - Escape key should close modal

2. **Screen Reader** (if available):
   - Enable VoiceOver (Mac) or NVDA (Windows)
   - Navigate through modal
   - Verify all labels are announced correctly
   - Verify role permissions are announced
   - Verify success state is announced

3. **Focus Management**:
   - When modal opens, focus should move to first input (email textarea)
   - When navigating steps, focus should move to first input of new step
   - When modal closes, focus should return to trigger button

4. **Color Contrast**:
   - Verify text is readable against backgrounds
   - Check that primary action buttons have sufficient contrast

**Expected Result**: Modal is fully accessible via keyboard and screen readers.

---

## API Endpoint Testing (cURL)

For backend-only testing without UI:

```bash
# 1. Login and get JWT token
curl -X POST http://localhost:8080/api/v1/auth/magic-link/request \
  -H "Content-Type: application/json" \
  -d '{"email": "agency009@maagi-demo.com"}'

# Check MailHog for magic link, extract token from URL
# Use token to authenticate (verify endpoint)

# 2. Get current onboarding progress
curl -X GET http://localhost:8080/api/v1/users/me/onboarding-progress \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# 3. Send team invitations
curl -X POST http://localhost:8080/api/v1/team/invitations/bulk \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "email": "john.doe@example.com",
      "role": "property_manager"
    },
    {
      "email": "jane.smith@example.com",
      "role": "finance_manager"
    }
  ]'

# 4. Verify milestone completion
curl -X GET http://localhost:8080/api/v1/users/me/onboarding-progress \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
# Should show teamInvited: true
```

---

## Known Issues / Limitations

### Current Implementation
- ✅ No known blocking issues
- ⚠️ Bulk import modal not yet implemented (shows TODO comment)
- ⚠️ Email validation is client-side only (backend should also validate)

### Future Enhancements
1. **Email Duplication Check**: Warn if email already invited/exists
2. **Invitation Templates**: Allow saving message templates for reuse
3. **Batch Progress**: Show real-time progress for large invitation batches
4. **Invitation Preview**: Preview actual email before sending
5. **Resend Invitations**: UI to resend expired/failed invitations

---

## Test Results Documentation

### Test Execution Checklist

| Test | Status | Notes | Tester | Date |
|------|--------|-------|--------|------|
| Test 1: Access Modal | ⬜ Pass ⬜ Fail | | | |
| Test 2: Email Parsing | ⬜ Pass ⬜ Fail | | | |
| Test 3: Role Assignment | ⬜ Pass ⬜ Fail | | | |
| Test 4: Custom Message | ⬜ Pass ⬜ Fail | | | |
| Test 5: Review & Send | ⬜ Pass ⬜ Fail | | | |
| Test 6: Success & API | ⬜ Pass ⬜ Fail | | | |
| Test 7: Error Handling | ⬜ Pass ⬜ Fail | | | |
| Test 8: French i18n | ⬜ Pass ⬜ Fail | | | |
| Test 9: Responsive | ⬜ Pass ⬜ Fail | | | |
| Test 10: Accessibility | ⬜ Pass ⬜ Fail | | | |

### Bug Report Template

When filing bugs, please include:

```markdown
**Bug Title**: [Concise description]

**Steps to Reproduce**:
1.
2.
3.

**Expected Behavior**:


**Actual Behavior**:


**Environment**:
- Browser: [Chrome 120, Firefox 121, Safari 17, etc.]
- OS: [macOS 14, Windows 11, etc.]
- Screen Size: [1920x1080, 375x667, etc.]
- Language: [English, French]

**Screenshots/Videos**:
[Attach if applicable]

**Console Errors**:
```
[Paste any browser console errors]
```

**Severity**: [Critical, High, Medium, Low]
```

---

## Success Criteria

Phase 1 is considered complete when:

- ✅ All 10 manual tests pass without critical issues
- ✅ Team invitations are successfully sent via API
- ✅ Emails are delivered and contain correct information
- ✅ Onboarding milestone updates correctly
- ✅ Both English and French translations work
- ✅ Modal is responsive on mobile/tablet/desktop
- ✅ Keyboard navigation and accessibility work
- ✅ No console errors during normal operation

---

## Next Steps

After Phase 1 testing is complete:

1. **Address any bugs** found during testing
2. **Proceed to Phase 2**: Bulk Import System implementation
3. **Update implementation plan** with Phase 1 completion date
4. **Document lessons learned** for future phases

---

## Support & Questions

- **Implementation Plan**: See `13-IMPLEMENTATION_PLAN_TEAM_AND_IMPORT.md`
- **API Documentation**: Check Swagger UI at http://localhost:8080/swagger/index.html
- **Component Source**: `frontend/maagi-ui/src/components/team/TeamInvitationModal.vue`
- **Translations**: `frontend/maagi-ui/src/locales/enhanced/{en|fr}/team.json`
