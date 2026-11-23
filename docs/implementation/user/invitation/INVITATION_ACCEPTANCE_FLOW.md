# Invitation Acceptance Flow - Phase 3

## User Journey

```
┌─────────────────────────────────────────────────────────────────────┐
│                     1. User Receives Email                          │
│  "You've been invited to join [Agency Name] as [Role Name]"        │
│                                                                     │
│  [Click Here to Accept Invitation] (contains ?token=xxx)           │
└─────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────┐
│              2. Invitation Acceptance View Loads                    │
│                                                                     │
│  ┌───────────────────────────────────────────────────────────┐    │
│  │  Loading: "Verifying invitation..."                        │    │
│  │  ⟳ Spinner animation                                       │    │
│  └───────────────────────────────────────────────────────────┘    │
│                                                                     │
│  Backend Call: GET /api/v1/invitations/validate?token=xxx          │
└─────────────────────────────────────────────────────────────────────┘
                                    │
                    ┌───────────────┴───────────────┐
                    │                               │
                 Valid                          Invalid
                    │                               │
                    ▼                               ▼
┌─────────────────────────────────────┐  ┌─────────────────────────┐
│    3. Show Acceptance Form          │  │   Show Error State      │
│                                     │  │                         │
│  ┌──────────────────────────────┐  │  │  ⚠  Invalid/Expired     │
│  │  Accept Team Invitation      │  │  │     Token               │
│  │                              │  │  │                         │
│  │  You've been invited to join │  │  │  Contact administrator  │
│  │  [Agency Name]               │  │  │  for new invitation     │
│  │                              │  │  │                         │
│  │  Role: [Property Manager]    │  │  │  [Back to Sign In]      │
│  │  Invited by: [John Doe]      │  │  └─────────────────────────┘
│  │  Email: user@example.com     │  │
│  │                              │  │
│  │  ┌────────────────────────┐  │  │
│  │  │ First Name *           │  │  │
│  │  │ [John____________]     │  │  │
│  │  └────────────────────────┘  │  │
│  │                              │  │
│  │  ┌────────────────────────┐  │  │
│  │  │ Last Name *            │  │  │
│  │  │ [Doe_____________]     │  │  │
│  │  └────────────────────────┘  │  │
│  │                              │  │
│  │  ┌────────────────────────┐  │  │
│  │  │ Email (read-only)      │  │  │
│  │  │ user@example.com       │  │  │
│  │  └────────────────────────┘  │  │
│  │                              │  │
│  │  ┌────────────────────────┐  │  │
│  │  │ Password * [👁]        │  │  │
│  │  │ [●●●●●●●●●●●●]        │  │  │
│  │  └────────────────────────┘  │  │
│  │  Password Strength: Strong   │  │
│  │  ▓▓▓▓▓▓▓▓▓▓▓▓▓▓░░░░░         │  │
│  │                              │  │
│  │  ┌────────────────────────┐  │  │
│  │  │ Confirm Password * [👁]│  │  │
│  │  │ [●●●●●●●●●●●●]        │  │  │
│  │  └────────────────────────┘  │  │
│  │                              │  │
│  │  [Accept Invitation & Join]  │  │
│  │         Team                 │  │
│  └──────────────────────────────┘  │
└─────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────────────────────────────────┐
│               4. User Fills Form & Submits                          │
│                                                                     │
│  Client-side validation:                                            │
│    ✓ First name required                                           │
│    ✓ Last name required                                            │
│    ✓ Password >= 8 characters                                      │
│    ✓ Passwords match                                               │
│                                                                     │
│  [Accept Invitation & Join Team]  →  [⟳ Accepting Invitation...]  │
└─────────────────────────────────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────────────────────────────────┐
│               5. Backend Processing                                 │
│                                                                     │
│  POST /api/v1/invitations/accept                                    │
│  {                                                                  │
│    "token": "invitation-token",                                     │
│    "firstName": "John",                                             │
│    "lastName": "Doe",                                              │
│    "password": "securePassword123"                                  │
│  }                                                                  │
└─────────────────────────────────────────────────────────────────────┘
                    │
        ┌───────────┴───────────┐
        │                       │
     Success                 Error
        │                       │
        ▼                       ▼
┌─────────────────────┐  ┌──────────────────────┐
│  6. Success Flow    │  │   Error Display      │
│                     │  │                      │
│  Response:          │  │  ⚠ [Error Message]   │
│  {                  │  │                      │
│    user: {...},     │  │  - Invalid token     │
│    accessToken,     │  │  - Server error      │
│    refreshToken     │  │  - Network issue     │
│  }                  │  │                      │
└─────────────────────┘  │  Auto-dismiss 5s     │
        │                └──────────────────────┘
        ▼
┌─────────────────────────────────────────────────────────────────────┐
│               7. Authentication Setup                               │
│                                                                     │
│  1. Store tokens in localStorage:                                   │
│     - maagi_access_token                                            │
│     - maagi_refresh_token                                           │
│     - maagi_user_data                                               │
│                                                                     │
│  2. Update Auth Store (Pinia):                                      │
│     authStore.initializeFromWizardSignup(                           │
│       user, accessToken, refreshToken, expiresIn                    │
│     )                                                                │
│                                                                     │
│  3. Sync authApi session state                                      │
└─────────────────────────────────────────────────────────────────────┘
        │
        ▼
┌─────────────────────────────────────────────────────────────────────┐
│               8. Dashboard Redirect                                 │
│                                                                     │
│  Determine UI Profile from user.primaryRole.uiProfile:              │
│                                                                     │
│  ┌─────────────────────────┬──────────────────────────────┐        │
│  │ UI Profile              │ Redirect Route               │        │
│  ├─────────────────────────┼──────────────────────────────┤        │
│  │ ADMIN_DASHBOARD         │ /system/overview             │        │
│  │ AGENCY_DASHBOARD        │ /agency/overview             │        │
│  │ PROPERTY_DASHBOARD      │ /properties/dashboard        │        │
│  │ FINANCIAL_DASHBOARD     │ /financial/dashboard         │        │
│  │ OWNER_PORTAL            │ /owner/overview              │        │
│  │ VENDOR_PORTAL           │ /dashboard                   │        │
│  │ RENTER_PORTAL           │ /renter/dashboard            │        │
│  └─────────────────────────┴──────────────────────────────┘        │
└─────────────────────────────────────────────────────────────────────┘
        │
        ▼
┌─────────────────────────────────────────────────────────────────────┐
│               9. User Lands on Dashboard                            │
│                                                                     │
│  ✓ Authenticated                                                    │
│  ✓ Proper role and permissions                                      │
│  ✓ UI adapted to role profile                                       │
│  ✓ Ready to use the system                                          │
└─────────────────────────────────────────────────────────────────────┘
```

## Technical Data Flow

```
Frontend                      Backend                     Database
   │                            │                            │
   │  GET /invitations/validate │                            │
   ├───────────────────────────>│                            │
   │                            │  SELECT invitation         │
   │                            ├───────────────────────────>│
   │                            │<───────────────────────────┤
   │<───────────────────────────┤  (invitation details)      │
   │  {invitation details}      │                            │
   │                            │                            │
   │  [User fills form]         │                            │
   │                            │                            │
   │  POST /invitations/accept  │                            │
   ├───────────────────────────>│                            │
   │  {token, name, password}   │                            │
   │                            │  BEGIN TRANSACTION         │
   │                            │                            │
   │                            │  1. Validate token         │
   │                            ├───────────────────────────>│
   │                            │<───────────────────────────┤
   │                            │                            │
   │                            │  2. Create user            │
   │                            ├───────────────────────────>│
   │                            │<───────────────────────────┤
   │                            │                            │
   │                            │  3. Assign role            │
   │                            ├───────────────────────────>│
   │                            │<───────────────────────────┤
   │                            │                            │
   │                            │  4. Mark invitation used   │
   │                            ├───────────────────────────>│
   │                            │<───────────────────────────┤
   │                            │                            │
   │                            │  COMMIT                    │
   │                            │                            │
   │                            │  Generate JWT tokens       │
   │<───────────────────────────┤                            │
   │  {user, accessToken,       │                            │
   │   refreshToken}            │                            │
   │                            │                            │
   │  Store in localStorage     │                            │
   │  Update auth store         │                            │
   │  Redirect to dashboard     │                            │
   │                            │                            │
```

## Component Architecture

```
InvitationAcceptanceView.vue
├── Uses: useInvitationAcceptance (composable)
│   ├── isValidating: ref<boolean>
│   ├── isAccepting: ref<boolean>
│   ├── error: ref<string | null>
│   ├── acceptError: ref<string | null>
│   ├── invitation: ref<InvitationDetails | null>
│   ├── validateToken(token): Promise<boolean>
│   └── acceptWithPassword(token, firstName, lastName, password): Promise<AcceptInvitationResponse>
│
├── Uses: useAuthStore (Pinia)
│   ├── initializeFromWizardSignup(user, accessToken, refreshToken, expiresIn)
│   └── uiProfile: computed<UIProfile>
│
├── Uses: teamInvitationService
│   ├── getInvitationByToken(token): Promise<InvitationDetails>
│   └── acceptInvitation(payload): Promise<AcceptInvitationResponse>
│
└── Local State
    ├── formData: { firstName, lastName, password, confirmPassword }
    ├── validationErrors: Record<string, string>
    ├── showPassword: boolean
    ├── showConfirmPassword: boolean
    └── passwordStrength: computed<{level, label, color}>
```

## Error Handling

```
┌─────────────────────────────────────────────────────────────┐
│                   Error Scenarios                           │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  1. Invalid/Missing Token                                   │
│     └─> Show error state with contact admin message        │
│                                                             │
│  2. Token Already Used/Expired                              │
│     └─> Show error state with "get new invitation"         │
│                                                             │
│  3. Validation Errors (client-side)                         │
│     ├─> First name required                                │
│     ├─> Last name required                                 │
│     ├─> Password too short                                 │
│     └─> Passwords don't match                              │
│                                                             │
│  4. Server Errors                                           │
│     ├─> Display acceptError in red banner                  │
│     ├─> Auto-dismiss after 5 seconds                       │
│     └─> Form remains editable for retry                    │
│                                                             │
│  5. Network Errors                                          │
│     └─> Show "Please check connection and try again"       │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```
