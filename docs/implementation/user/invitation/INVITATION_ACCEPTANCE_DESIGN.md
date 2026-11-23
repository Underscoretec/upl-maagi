# Invitation Acceptance Flow with Passwordless Authentication - Design Document

## Executive Summary

This document outlines the comprehensive design for implementing the invitation acceptance flow with passwordless authentication options (Passkey/WebAuthn and Magic Link). The design builds upon existing infrastructure while introducing new capabilities for secure, user-friendly account activation.

### Problem Statement
Users who receive team invitations currently encounter a 404 error when clicking invitation links (`/invitations/accept?token=...`). We need to implement:
1. A complete invitation acceptance flow
2. Passwordless authentication options
3. Seamless integration with existing auth and role systems

### Solution Overview
- **New Route**: `/invitations/accept?token=...`
- **Auth Options**: Passkey (WebAuthn), Magic Link, Traditional Password
- **Integration**: Existing `useTeamInvitations` composable, auth store, and backend API
- **User Flow**: Token validation → User details → Auth method selection → Account creation → Dashboard redirect

---

## Architecture Analysis

### Existing Infrastructure

#### 1. **Backend API Endpoints**
The backend provides these invitation-related endpoints:
```go
// Protected endpoints (require authentication)
POST   /api/v1/users/invitations/bulk    // Create bulk invitations
GET    /api/v1/users/invitations          // List invitations
POST   /api/v1/users/invitations/:id/resend  // Resend invitation
DELETE /api/v1/users/invitations/:id     // Revoke invitation

// Public endpoint (for accepting invitations)
POST   /api/v1/users/invitations/accept  // Accept invitation and create user
```

**Accept Invitation Payload** (`AcceptInvitationPayload`):
```typescript
{
  token: string
  firstName?: string
  lastName?: string
  password?: string
}
```

**Accept Invitation Response** (`AcceptInvitationResponse`):
```typescript
{
  user: User
  accessToken: string
  refreshToken?: string
  expiresIn?: number
}
```

#### 2. **Frontend Services & Composables**

**Existing Services**:
- `teamInvitationService` - Already implements `acceptInvitation(payload)`
- `magicLinkService` - Provides `requestMagicLink(email)` and `verifyMagicLink(token)`
- `authApi` - Handles authentication, token management, session storage

**Existing Composables**:
- `useTeamInvitations()` - State management for invitations (loading, accepting, error handling)
- `useMagicLink()` - State management for magic link authentication
- `useUserContext()` - User context, roles, permissions, UI profile
- `useRolePermissions()` - Permission checking

**Existing Components**:
- `InvitationAccept.vue` - Basic invitation acceptance form (needs enhancement)
- `EnhancedLoginForm.vue` - Multi-auth method login (reference for UX patterns)
- `MagicLinkVerifyView.vue` - Magic link verification flow (reference)

#### 3. **Router Configuration**

**Existing Route** (needs updating):
```typescript
{
  path: '/invitation/accept',
  name: 'invitation-accept',
  component: () => import('@/components/team/InvitationAccept.vue'),
  meta: {
    title: 'Accept Invitation',
    layout: 'guest'
  }
}
```

**Missing Route** (404 cause):
```typescript
{
  path: '/invitations/accept',  // Note the 's' in invitations
  // ... needs to be added
}
```

#### 4. **Auth Store Integration**

The `useAuthStore()` provides:
- `login(credentials)` - Traditional login
- `register(userData)` - User registration
- `initializeFromWizardSignup(user, accessToken, refreshToken, expiresIn)` - Wizard signup integration
- Session management (tokens, expiry, user data)

#### 5. **Type Definitions**

**Existing Types** (`src/types/teamInvitation.ts`):
```typescript
interface AcceptInvitationPayload {
  token: string
  firstName?: string
  lastName?: string
  password?: string
}

interface AcceptInvitationResponse {
  user: any
  accessToken: string
  refreshToken?: string
  expiresIn?: number
}
```

---

## Design Solution

### 1. Component Architecture

#### 1.1 Enhanced Invitation Acceptance View

**File**: `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue`

**Component Structure**:
```
InvitationAcceptanceView (Parent Container)
├── Loading State
│   └── Spinner + "Validating invitation..."
├── Error State
│   ├── Invalid/Expired Token
│   └── "Contact administrator" message
├── Invitation Details Panel
│   ├── Organization Name
│   ├── Role Assignment
│   ├── Invited By
│   └── Role Permissions List
└── Account Setup Flow
    ├── User Information Form
    │   ├── First Name (pre-filled if available)
    │   ├── Last Name (pre-filled if available)
    │   └── Email (read-only, from invitation)
    └── Authentication Method Selection
        ├── Passkey Option (WebAuthn)
        ├── Magic Link Option
        └── Password Option (fallback)
```

**State Management**:
```typescript
const isValidating = ref(true)
const isAccepting = ref(false)
const error = ref<string | null>(null)
const invitationValid = ref(false)
const invitation = ref<TeamInvitation | null>(null)

const userDetails = ref({
  firstName: '',
  lastName: ''
})

const selectedAuthMethod = ref<'passkey' | 'magicLink' | 'password'>('passkey')
const passwordFields = ref({
  password: '',
  confirmPassword: ''
})
```

**Flow States**:
1. **VALIDATING**: Token validation in progress
2. **INVALID**: Token invalid/expired - show error
3. **VALID_PENDING**: Show invitation details + account setup form
4. **ACCEPTING**: Account creation in progress
5. **SUCCESS**: Redirect to dashboard

#### 1.2 Passkey Registration Component

**File**: `frontend/maagi-ui/src/components/auth/PasskeyRegistration.vue`

**Purpose**: Handle WebAuthn credential creation for passwordless authentication

**WebAuthn Flow**:
```typescript
async function registerPasskey() {
  try {
    // 1. Check WebAuthn support
    if (!window.PublicKeyCredential) {
      throw new Error('WebAuthn not supported')
    }

    // 2. Request challenge from backend
    const challengeResponse = await authApi.getPasskeyChallenge({
      email: invitation.value.email
    })

    // 3. Create credential with WebAuthn API
    const credential = await navigator.credentials.create({
      publicKey: {
        challenge: Uint8Array.from(challengeResponse.challenge, c => c.charCodeAt(0)),
        rp: {
          name: 'MAAGI',
          id: window.location.hostname
        },
        user: {
          id: Uint8Array.from(challengeResponse.userId, c => c.charCodeAt(0)),
          name: invitation.value.email,
          displayName: `${userDetails.value.firstName} ${userDetails.value.lastName}`
        },
        pubKeyCredParams: [
          { alg: -7, type: 'public-key' },  // ES256
          { alg: -257, type: 'public-key' }  // RS256
        ],
        authenticatorSelection: {
          authenticatorAttachment: 'platform', // Prefer platform authenticators
          userVerification: 'required',
          requireResidentKey: false
        },
        timeout: 60000,
        attestation: 'none'
      }
    })

    // 4. Send credential to backend for verification and storage
    await authApi.registerPasskey({
      invitationToken: invitation.value.token,
      credential: credential,
      userDetails: userDetails.value
    })

    return true
  } catch (error) {
    console.error('Passkey registration failed:', error)
    return false
  }
}
```

**UI Components**:
- Passkey capability detection
- Browser compatibility messaging
- Touch ID / Face ID illustration
- Fallback to other auth methods

#### 1.3 Magic Link Request Component

**File**: `frontend/maagi-ui/src/components/auth/MagicLinkRequest.vue`

**Purpose**: Request magic link for passwordless authentication

**Flow**:
```typescript
async function requestMagicLink() {
  isRequesting.value = true
  error.value = null

  try {
    // 1. Request magic link
    await magicLinkService.requestMagicLink(invitation.value.email)

    // 2. Store invitation token for later use
    sessionStorage.setItem('pending_invitation_token', invitation.value.token)
    sessionStorage.setItem('pending_user_details', JSON.stringify(userDetails.value))

    // 3. Show "check your email" state
    showEmailSent.value = true
  } catch (err: any) {
    error.value = err.message || 'Failed to send magic link'
  } finally {
    isRequesting.value = false
  }
}
```

**Magic Link Verification Flow**:
When user clicks magic link → `/auth/verify?token=...`:
1. Verify magic link token
2. Retrieve invitation token from `sessionStorage`
3. Complete invitation acceptance with both tokens
4. Create user account
5. Authenticate user
6. Redirect to dashboard

---

### 2. Route Configuration

#### 2.1 New Routes

```typescript
// frontend/maagi-ui/src/router/index.ts

{
  path: '/invitations/accept',
  name: 'invitations-accept',
  component: () => import('@/features/auth/views/InvitationAcceptanceView.vue'),
  meta: {
    title: 'Accept Invitation',
    layout: 'guest',
    requiresAuth: false
  }
},
{
  path: '/invitations/verify-magic-link',
  name: 'invitations-verify-magic-link',
  component: () => import('@/features/auth/views/InvitationMagicLinkVerifyView.vue'),
  meta: {
    title: 'Verifying Magic Link',
    layout: 'guest',
    requiresAuth: false
  }
}
```

#### 2.2 Route Guard Logic

The invitation acceptance routes should:
- **NOT** require authentication (public routes)
- **NOT** redirect authenticated users (allow re-invitation)
- Use `guest` layout (minimal header, no navigation)

---

### 3. State Management

#### 3.1 Composable Enhancement

**File**: `frontend/maagi-ui/src/composables/useInvitationAcceptance.ts` (NEW)

```typescript
import { ref, readonly } from 'vue'
import { useTeamInvitations } from '@/composables/useTeamInvitations'
import { useMagicLink } from '@/composables/useMagicLink'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
import type { TeamInvitation, AcceptInvitationPayload } from '@/types/teamInvitation'

export const useInvitationAcceptance = () => {
  const { acceptInvitation, isAccepting, error } = useTeamInvitations()
  const { requestMagicLink } = useMagicLink()
  const authStore = useAuthStore()
  const router = useRouter()

  const invitationToken = ref<string | null>(null)
  const invitation = ref<TeamInvitation | null>(null)
  const userDetails = ref({
    firstName: '',
    lastName: ''
  })
  const selectedAuthMethod = ref<'passkey' | 'magicLink' | 'password'>('passkey')

  /**
   * Validate invitation token
   */
  async function validateToken(token: string): Promise<boolean> {
    invitationToken.value = token

    try {
      // Backend validates token and returns invitation details
      const response = await teamInvitationService.getInvitation(token)
      invitation.value = response

      // Pre-fill user details if available
      if (response.firstName) userDetails.value.firstName = response.firstName
      if (response.lastName) userDetails.value.lastName = response.lastName

      return true
    } catch (err: any) {
      error.value = err.message || 'Invalid or expired invitation'
      return false
    }
  }

  /**
   * Accept invitation with password authentication
   */
  async function acceptWithPassword(password: string): Promise<void> {
    const payload: AcceptInvitationPayload = {
      token: invitationToken.value!,
      firstName: userDetails.value.firstName,
      lastName: userDetails.value.lastName,
      password
    }

    const response = await acceptInvitation(payload)

    // Initialize auth store
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )

    // Redirect to dashboard
    router.push({ name: 'dashboard' })
  }

  /**
   * Accept invitation with magic link
   */
  async function acceptWithMagicLink(): Promise<void> {
    // Store invitation context in session storage
    sessionStorage.setItem('pending_invitation_token', invitationToken.value!)
    sessionStorage.setItem('pending_user_details', JSON.stringify(userDetails.value))

    // Request magic link
    await requestMagicLink(invitation.value!.email)
  }

  /**
   * Complete invitation acceptance after magic link verification
   */
  async function completeAfterMagicLink(magicLinkToken: string): Promise<void> {
    // Retrieve stored invitation context
    const storedToken = sessionStorage.getItem('pending_invitation_token')
    const storedDetails = sessionStorage.getItem('pending_user_details')

    if (!storedToken || !storedDetails) {
      throw new Error('Invitation context lost')
    }

    const details = JSON.parse(storedDetails)

    const payload: AcceptInvitationPayload = {
      token: storedToken,
      firstName: details.firstName,
      lastName: details.lastName,
      magicLinkToken // Backend verifies both tokens
    }

    const response = await acceptInvitation(payload)

    // Clear session storage
    sessionStorage.removeItem('pending_invitation_token')
    sessionStorage.removeItem('pending_user_details')

    // Initialize auth store
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )

    // Redirect to dashboard
    router.push({ name: 'dashboard' })
  }

  /**
   * Accept invitation with passkey (WebAuthn)
   */
  async function acceptWithPasskey(): Promise<void> {
    // Implementation in PasskeyRegistration.vue
    // This method coordinates the flow
  }

  return {
    // State
    invitation: readonly(invitation),
    userDetails,
    selectedAuthMethod,
    isAccepting: readonly(isAccepting),
    error: readonly(error),

    // Methods
    validateToken,
    acceptWithPassword,
    acceptWithMagicLink,
    completeAfterMagicLink,
    acceptWithPasskey
  }
}
```

---

### 4. API Integration

#### 4.1 Service Enhancements

**File**: `frontend/maagi-ui/src/services/teamInvitation.service.ts`

**Add Method**:
```typescript
/**
 * Get invitation details by token (public endpoint)
 */
async getInvitationByToken(token: string): Promise<TeamInvitation> {
  try {
    const response = await this.client.get<ApiResponse<TeamInvitation>>(
      `/invitations/validate`,
      {
        params: { token },
        skipAuth: true
      } as any
    )

    return handleApiResponse(response)
  } catch (error: any) {
    const message =
      error.response?.data?.message || error.message || 'Invalid or expired invitation'
    throw new Error(message)
  }
}
```

#### 4.2 Auth API Extensions

**File**: `frontend/maagi-ui/src/services/authApi.ts`

**Add WebAuthn Support Methods**:
```typescript
/**
 * Get WebAuthn challenge for passkey registration
 */
async getPasskeyChallenge(data: { email: string }): Promise<{
  challenge: string
  userId: string
}> {
  try {
    const response = await this.client.post<ApiResponse<any>>(
      '/auth/passkey/challenge',
      data,
      { skipAuth: true } as any
    )

    return handleApiResponse(response)
  } catch (error: any) {
    throw new Error(error.response?.data?.message || 'Failed to get passkey challenge')
  }
}

/**
 * Register passkey credential
 */
async registerPasskey(data: {
  invitationToken: string
  credential: PublicKeyCredential
  userDetails: { firstName: string; lastName: string }
}): Promise<AcceptInvitationResponse> {
  try {
    const response = await this.client.post<ApiResponse<AcceptInvitationResponse>>(
      '/auth/passkey/register',
      {
        invitationToken: data.invitationToken,
        credential: {
          id: data.credential.id,
          rawId: Array.from(new Uint8Array(data.credential.rawId)),
          response: {
            clientDataJSON: Array.from(new Uint8Array(
              (data.credential.response as AuthenticatorAttestationResponse).clientDataJSON
            )),
            attestationObject: Array.from(new Uint8Array(
              (data.credential.response as AuthenticatorAttestationResponse).attestationObject
            ))
          },
          type: data.credential.type
        },
        userDetails: data.userDetails
      },
      { skipAuth: true } as any
    )

    const responseData = handleApiResponse(response)

    // Store tokens
    if (responseData.accessToken) {
      this.setAuthToken(responseData.accessToken)
    }

    if (responseData.refreshToken) {
      localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, responseData.refreshToken)
    }

    return responseData
  } catch (error: any) {
    throw new Error(error.response?.data?.message || 'Failed to register passkey')
  }
}
```

---

### 5. UI/UX Flow

#### 5.1 User Journey

```
User clicks invitation link
↓
STEP 1: Token Validation
- Show loading spinner
- Validate token with backend
- If invalid: Show error + "Contact admin"
- If valid: Proceed to Step 2
↓
STEP 2: Show Invitation Details
- Organization name
- Role assignment (e.g., "Property Manager")
- Invited by (admin name)
- List of permissions for role
↓
STEP 3: User Information
- First Name (pre-filled or empty)
- Last Name (pre-filled or empty)
- Email (read-only, from invitation)
↓
STEP 4: Authentication Method Selection
┌─────────────────────────────────┐
│ Choose sign-in method:          │
├─────────────────────────────────┤
│ [🔐] Passkey (Recommended)      │
│  ✓ No password needed           │
│  ✓ Face ID / Touch ID           │
│  ✓ Most secure                  │
├─────────────────────────────────┤
│ [📧] Magic Link                 │
│  ✓ Sent to your email           │
│  ✓ No password needed           │
│  ✓ Works on any device          │
├─────────────────────────────────┤
│ [🔒] Password                   │
│  ⚠  Less secure than passkey    │
│  Create password: [__________]  │
│  Confirm password: [__________] │
└─────────────────────────────────┘
↓
STEP 5: Account Creation
┌─ If Passkey ─────────────────┐
│ 1. Browser prompts for       │
│    Face ID / Touch ID        │
│ 2. Backend verifies          │
│ 3. User created             │
│ 4. Auto-login               │
│ 5. Redirect to dashboard    │
└────────────────────────────┘

┌─ If Magic Link ──────────────┐
│ 1. Email sent               │
│ 2. Show "Check email" page  │
│ 3. User clicks link         │
│ 4. Backend verifies         │
│ 5. User created            │
│ 6. Auto-login              │
│ 7. Redirect to dashboard   │
└────────────────────────────┘

┌─ If Password ────────────────┐
│ 1. Validate password        │
│ 2. Create user + hash pwd   │
│ 3. Auto-login               │
│ 4. Redirect to dashboard    │
└────────────────────────────┘
```

#### 5.2 Visual Design

**Layout**: Centered card on gray background (auth layout)

**Color Scheme**:
- Primary: Blue (primary-600)
- Success: Green (green-600)
- Error: Red (red-600)
- Neutral: Gray scale

**Components**:
- Spinner for loading states
- Alert boxes for errors (red background, red border)
- Success indicators (green checkmark)
- Card layout with rounded corners, shadow
- Button hierarchy: Primary (solid blue), Secondary (outline)

#### 5.3 Accessibility

**WCAG 2.1 AA Compliance**:
- Proper heading hierarchy (h1 → h2 → h3)
- Form labels associated with inputs
- Error messages with `role="alert"`
- Focus indicators on interactive elements
- Color contrast ratios ≥ 4.5:1
- Keyboard navigation support (Tab, Enter, Escape)
- Screen reader announcements for state changes

**ARIA Attributes**:
```html
<div role="status" aria-live="polite" aria-atomic="true">
  Validating your invitation...
</div>

<div role="alert" aria-live="assertive">
  Invalid or expired invitation
</div>

<button
  type="button"
  :aria-pressed="selectedAuthMethod === 'passkey'"
  @click="selectAuthMethod('passkey')">
  Passkey
</button>
```

**Keyboard Navigation**:
- Tab through all interactive elements
- Enter to activate buttons
- Arrow keys to navigate between auth method options
- Escape to cancel/go back

---

### 6. Translation Strategy

#### 6.1 Translation Keys

**File**: `frontend/maagi-ui/src/locales/enhanced/en/auth.json`

```json
{
  "invitation": {
    "accept": {
      "title": "Accept Your Invitation",
      "subtitle": "Join {organizationName} as {roleName}",
      "validating": "Validating your invitation...",
      "invalidToken": "Invalid or Expired Invitation",
      "invalidTokenMessage": "This invitation link is invalid or has expired. Please contact your administrator for a new invitation.",
      "invitedBy": "Invited by {inviterName}",
      "rolePermissions": "Your Permissions:",
      "form": {
        "firstName": "First Name",
        "firstNamePlaceholder": "Enter your first name",
        "lastName": "Last Name",
        "lastNamePlaceholder": "Enter your last name",
        "email": "Email Address",
        "selectAuthMethod": "Choose how you want to sign in:",
        "acceptButton": "Accept Invitation & Join"
      },
      "authMethods": {
        "passkey": {
          "title": "Passkey (Recommended)",
          "description": "Use Face ID, Touch ID, or your device's passkey",
          "benefits": [
            "No password needed",
            "Face ID / Touch ID",
            "Most secure"
          ],
          "notSupported": "Your browser doesn't support passkeys. Please use Magic Link or Password."
        },
        "magicLink": {
          "title": "Magic Link",
          "description": "We'll send a secure link to your email",
          "benefits": [
            "Sent to your email",
            "No password needed",
            "Works on any device"
          ],
          "emailSent": "Check your email",
          "emailSentMessage": "We've sent a magic link to {email}. Click the link to complete your account setup."
        },
        "password": {
          "title": "Password",
          "description": "Create a password for your account",
          "warning": "Less secure than passkey",
          "passwordLabel": "Create Password",
          "passwordPlaceholder": "Enter a strong password",
          "confirmLabel": "Confirm Password",
          "confirmPlaceholder": "Confirm your password",
          "requirements": "At least 8 characters, including uppercase, lowercase, and numbers"
        }
      },
      "accepting": "Creating your account...",
      "success": {
        "title": "Welcome to {organizationName}!",
        "message": "Your account has been created successfully. Redirecting to your dashboard..."
      },
      "errors": {
        "passwordMismatch": "Passwords do not match",
        "passwordTooWeak": "Password must be at least 8 characters",
        "acceptFailed": "Failed to accept invitation. Please try again.",
        "passkeyFailed": "Passkey registration failed. Please try another method.",
        "magicLinkFailed": "Failed to send magic link. Please try again."
      }
    }
  }
}
```

**File**: `frontend/maagi-ui/src/locales/enhanced/fr/auth.json`

```json
{
  "invitation": {
    "accept": {
      "title": "Accepter votre invitation",
      "subtitle": "Rejoindre {organizationName} en tant que {roleName}",
      "validating": "Validation de votre invitation...",
      "invalidToken": "Invitation invalide ou expirée",
      "invalidTokenMessage": "Ce lien d'invitation est invalide ou a expiré. Veuillez contacter votre administrateur pour une nouvelle invitation.",
      "invitedBy": "Invité par {inviterName}",
      "rolePermissions": "Vos permissions:",
      "form": {
        "firstName": "Prénom",
        "firstNamePlaceholder": "Entrez votre prénom",
        "lastName": "Nom de famille",
        "lastNamePlaceholder": "Entrez votre nom de famille",
        "email": "Adresse e-mail",
        "selectAuthMethod": "Choisissez comment vous souhaitez vous connecter:",
        "acceptButton": "Accepter l'invitation et rejoindre"
      },
      "authMethods": {
        "passkey": {
          "title": "Clé d'accès (Recommandé)",
          "description": "Utilisez Face ID, Touch ID ou la clé d'accès de votre appareil",
          "benefits": [
            "Aucun mot de passe nécessaire",
            "Face ID / Touch ID",
            "Le plus sécurisé"
          ],
          "notSupported": "Votre navigateur ne prend pas en charge les clés d'accès. Veuillez utiliser le lien magique ou le mot de passe."
        },
        "magicLink": {
          "title": "Lien magique",
          "description": "Nous vous enverrons un lien sécurisé par e-mail",
          "benefits": [
            "Envoyé à votre e-mail",
            "Aucun mot de passe nécessaire",
            "Fonctionne sur n'importe quel appareil"
          ],
          "emailSent": "Vérifiez votre e-mail",
          "emailSentMessage": "Nous avons envoyé un lien magique à {email}. Cliquez sur le lien pour terminer la configuration de votre compte."
        },
        "password": {
          "title": "Mot de passe",
          "description": "Créez un mot de passe pour votre compte",
          "warning": "Moins sécurisé que la clé d'accès",
          "passwordLabel": "Créer un mot de passe",
          "passwordPlaceholder": "Entrez un mot de passe fort",
          "confirmLabel": "Confirmer le mot de passe",
          "confirmPlaceholder": "Confirmez votre mot de passe",
          "requirements": "Au moins 8 caractères, y compris majuscules, minuscules et chiffres"
        }
      },
      "accepting": "Création de votre compte...",
      "success": {
        "title": "Bienvenue chez {organizationName}!",
        "message": "Votre compte a été créé avec succès. Redirection vers votre tableau de bord..."
      },
      "errors": {
        "passwordMismatch": "Les mots de passe ne correspondent pas",
        "passwordTooWeak": "Le mot de passe doit contenir au moins 8 caractères",
        "acceptFailed": "Échec de l'acceptation de l'invitation. Veuillez réessayer.",
        "passkeyFailed": "L'enregistrement de la clé d'accès a échoué. Veuillez essayer une autre méthode.",
        "magicLinkFailed": "Échec de l'envoi du lien magique. Veuillez réessayer."
      }
    }
  }
}
```

---

### 7. WebAuthn Implementation Details

#### 7.1 Browser Support Detection

```typescript
// frontend/maagi-ui/src/utils/webauthn.ts

export function isWebAuthnSupported(): boolean {
  return !!(
    window.PublicKeyCredential &&
    navigator.credentials &&
    navigator.credentials.create
  )
}

export function isPlatformAuthenticatorAvailable(): Promise<boolean> {
  if (!window.PublicKeyCredential) {
    return Promise.resolve(false)
  }

  return PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()
}

export async function getWebAuthnCapabilities(): Promise<{
  supported: boolean
  platformAuthenticator: boolean
  conditionalUI: boolean
}> {
  return {
    supported: isWebAuthnSupported(),
    platformAuthenticator: await isPlatformAuthenticatorAvailable(),
    conditionalUI: !!(window.PublicKeyCredential &&
      PublicKeyCredential.isConditionalMediationAvailable &&
      await PublicKeyCredential.isConditionalMediationAvailable())
  }
}
```

#### 7.2 Error Handling

**WebAuthn Errors**:
```typescript
function handleWebAuthnError(error: Error): string {
  if (error.name === 'NotAllowedError') {
    return 'Authentication was cancelled. Please try again.'
  }
  if (error.name === 'InvalidStateError') {
    return 'A passkey for this account already exists.'
  }
  if (error.name === 'NotSupportedError') {
    return 'Your browser doesn\'t support passkeys. Please use another method.'
  }
  if (error.name === 'SecurityError') {
    return 'Passkey registration failed due to security restrictions.'
  }
  return 'Passkey registration failed. Please try another authentication method.'
}
```

#### 7.3 Backend Requirements

The backend must implement:
1. **Challenge Generation** (`POST /api/v1/auth/passkey/challenge`):
   - Generate cryptographic challenge
   - Store challenge temporarily (Redis, 5 min TTL)
   - Return challenge + user ID

2. **Credential Verification** (`POST /api/v1/auth/passkey/register`):
   - Verify attestation response
   - Validate challenge
   - Store credential public key
   - Create user account
   - Return auth tokens

3. **Credential Storage**:
   - Table: `user_management.passkey_credentials`
   - Columns: `id`, `user_id`, `credential_id`, `public_key`, `counter`, `created_at`

---

### 8. Security Considerations

#### 8.1 Token Validation

- **Invitation token**: Cryptographically secure, URL-safe (base64)
- **Expiration**: 7 days (backend enforced)
- **Single-use**: Token invalidated after acceptance
- **Rate limiting**: Prevent token brute-force attacks

#### 8.2 Authentication Security

**Passkey (WebAuthn)**:
- Most secure option
- Resistant to phishing
- No password storage
- Device-bound credentials

**Magic Link**:
- Time-limited tokens (15 minutes)
- Single-use tokens
- HTTPS required
- Secure email delivery

**Password**:
- Minimum 8 characters
- Complexity requirements
- Bcrypt hashing (backend)
- Password breach detection (optional)

#### 8.3 Session Management

- JWT tokens with short expiration (1 hour)
- Refresh tokens for extended sessions
- Token rotation on refresh
- Secure storage (httpOnly cookies preferred, localStorage fallback)

#### 8.4 CSRF Protection

- SameSite cookies
- CSRF tokens for state-changing operations
- Origin validation

---

### 9. Performance Optimization

#### 9.1 Code Splitting

```typescript
// Lazy load authentication method components
const PasskeyRegistration = defineAsyncComponent(
  () => import('@/components/auth/PasskeyRegistration.vue')
)

const MagicLinkRequest = defineAsyncComponent(
  () => import('@/components/auth/MagicLinkRequest.vue')
)
```

#### 9.2 Loading States

- **Skeleton screens** for invitation validation
- **Optimistic UI** for form submissions
- **Progressive enhancement** for WebAuthn (fallback if not supported)

#### 9.3 Caching

- **Translation caching**: Load once, cache in memory
- **API response caching**: Cache invitation details (5 min)
- **Service worker**: Offline error pages

---

### 10. Testing Strategy

#### 10.1 Unit Tests

**Composable Tests** (`useInvitationAcceptance.spec.ts`):
```typescript
describe('useInvitationAcceptance', () => {
  it('validates token and fetches invitation', async () => {
    const { validateToken, invitation } = useInvitationAcceptance()

    await validateToken('valid-token')

    expect(invitation.value).toBeDefined()
    expect(invitation.value?.email).toBe('user@example.com')
  })

  it('handles invalid token', async () => {
    const { validateToken, error } = useInvitationAcceptance()

    const result = await validateToken('invalid-token')

    expect(result).toBe(false)
    expect(error.value).toContain('Invalid')
  })
})
```

**Component Tests** (`InvitationAcceptanceView.spec.ts`):
```typescript
describe('InvitationAcceptanceView', () => {
  it('renders loading state initially', () => {
    const wrapper = mount(InvitationAcceptanceView)
    expect(wrapper.find('[data-testid="loading-spinner"]').exists()).toBe(true)
  })

  it('shows error for invalid token', async () => {
    const wrapper = mount(InvitationAcceptanceView)
    await wrapper.vm.validateToken('invalid')

    expect(wrapper.find('[role="alert"]').text()).toContain('Invalid')
  })

  it('pre-fills user details from invitation', async () => {
    const wrapper = mount(InvitationAcceptanceView)
    await wrapper.vm.validateToken('valid-token')

    expect(wrapper.find('input[name="firstName"]').element.value).toBe('John')
    expect(wrapper.find('input[name="lastName"]').element.value).toBe('Doe')
  })
})
```

#### 10.2 Integration Tests

**API Integration**:
```typescript
describe('Invitation API Integration', () => {
  it('accepts invitation and creates user', async () => {
    const payload: AcceptInvitationPayload = {
      token: 'valid-token',
      firstName: 'Jane',
      lastName: 'Smith',
      password: 'SecurePass123!'
    }

    const response = await teamInvitationService.acceptInvitation(payload)

    expect(response.user).toBeDefined()
    expect(response.accessToken).toBeDefined()
    expect(response.user.email).toBe('jane.smith@example.com')
  })
})
```

#### 10.3 E2E Tests (Playwright)

**File**: `frontend/maagi-ui/tests/e2e/invitation-acceptance.spec.ts`

```typescript
import { test, expect } from '@playwright/test'

test.describe('Invitation Acceptance Flow', () => {
  test('accepts invitation with password', async ({ page }) => {
    // Navigate to invitation link
    await page.goto('/invitations/accept?token=test-token-123')

    // Wait for validation
    await expect(page.locator('text=Join')).toBeVisible()

    // Fill user details
    await page.fill('input[name="firstName"]', 'New')
    await page.fill('input[name="lastName"]', 'User')

    // Select password method
    await page.click('button:has-text("Password")')

    // Enter password
    await page.fill('input[name="password"]', 'SecurePass123!')
    await page.fill('input[name="confirmPassword"]', 'SecurePass123!')

    // Submit
    await page.click('button:has-text("Accept Invitation")')

    // Verify redirect to dashboard
    await expect(page).toHaveURL('/dashboard')
    await expect(page.locator('text=Welcome')).toBeVisible()
  })

  test('shows error for invalid token', async ({ page }) => {
    await page.goto('/invitations/accept?token=invalid-token')

    await expect(page.locator('[role="alert"]')).toBeVisible()
    await expect(page.locator('text=Invalid or expired')).toBeVisible()
  })

  test('WebAuthn capability detection', async ({ page, browserName }) => {
    await page.goto('/invitations/accept?token=test-token-123')

    // Check if passkey option is shown (browser-dependent)
    const passkeyButton = page.locator('button:has-text("Passkey")')

    if (browserName === 'chromium') {
      await expect(passkeyButton).toBeVisible()
    } else {
      // Fallback message might be shown
      const fallbackMessage = page.locator('text=doesn\'t support passkeys')
      const buttonVisible = await passkeyButton.isVisible()
      const messageVisible = await fallbackMessage.isVisible()

      expect(buttonVisible || messageVisible).toBe(true)
    }
  })
})
```

#### 10.4 Accessibility Tests

```typescript
import { test, expect } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

test('invitation page is accessible', async ({ page }) => {
  await page.goto('/invitations/accept?token=test-token-123')

  const accessibilityScanResults = await new AxeBuilder({ page }).analyze()

  expect(accessibilityScanResults.violations).toEqual([])
})
```

---

### 11. Implementation Phases

#### Phase 1: Foundation (Days 1-2)
- **Router**: Add `/invitations/accept` route
- **Composable**: Create `useInvitationAcceptance` composable
- **Types**: Extend types for WebAuthn, magic link integration
- **Basic View**: Create skeleton `InvitationAcceptanceView.vue`
- **Translations**: Add English and French translation keys

#### Phase 2: Password Flow (Day 3)
- **Component**: Complete password-based acceptance flow
- **Validation**: Password strength validation
- **API**: Integrate with `teamInvitationService.acceptInvitation()`
- **Auth Store**: Initialize session after acceptance
- **Testing**: Unit tests for password flow

#### Phase 3: Magic Link Flow (Days 4-5)
- **Component**: Create `MagicLinkRequest.vue`
- **Flow**: Implement magic link request and verification
- **Session Storage**: Store invitation context
- **View**: Create `InvitationMagicLinkVerifyView.vue`
- **Integration**: Complete flow from invitation → magic link → dashboard
- **Testing**: E2E tests for magic link flow

#### Phase 4: Passkey (WebAuthn) Flow (Days 6-8)
- **Utils**: Create WebAuthn helper functions
- **Component**: Create `PasskeyRegistration.vue`
- **API**: Implement passkey challenge and registration endpoints (backend)
- **Frontend**: Integrate WebAuthn API
- **Capability Detection**: Browser support and fallback
- **Testing**: WebAuthn integration tests (Chrome, Safari)

#### Phase 5: Polish & Accessibility (Days 9-10)
- **UI**: Refine visual design, animations, loading states
- **Accessibility**: ARIA attributes, keyboard navigation, screen reader testing
- **i18n**: Verify all translations, context-aware text
- **Error Handling**: Comprehensive error messages
- **Documentation**: Update user guides

#### Phase 6: Testing & QA (Days 11-12)
- **Unit Tests**: Complete coverage for composables
- **Component Tests**: All view and component tests
- **E2E Tests**: Full user journey tests
- **Accessibility**: Axe tests, manual screen reader testing
- **Cross-browser**: Test on Chrome, Firefox, Safari, Edge
- **Mobile**: Test responsive design on mobile devices

#### Phase 7: Deployment (Day 13)
- **Staging**: Deploy to staging environment
- **Smoke Tests**: Verify all flows work in staging
- **Production**: Feature flag rollout to production
- **Monitoring**: Set up error tracking, analytics

---

### 12. Success Metrics

#### User Experience Metrics
- **Invitation acceptance rate**: >80%
- **Average time to accept**: <5 minutes
- **Passwordless adoption**: >60% choose passkey or magic link
- **Error rate**: <5%

#### Technical Metrics
- **Page load time**: <2 seconds
- **API response time**: <500ms (p95)
- **WebAuthn success rate**: >95% (on supported browsers)
- **Magic link delivery time**: <30 seconds

#### Accessibility Metrics
- **WCAG 2.1 AA compliance**: 100%
- **Keyboard navigation**: 100% functional
- **Screen reader compatibility**: NVDA, JAWS, VoiceOver tested

---

### 13. Risk Mitigation

#### Risk: WebAuthn Browser Incompatibility
**Mitigation**:
- Feature detection before rendering passkey option
- Clear fallback messaging
- Always offer magic link and password alternatives

#### Risk: Email Delivery Failures (Magic Link)
**Mitigation**:
- Retry mechanism (backend)
- Alternative email providers
- Show "didn't receive email?" with resend option
- Fallback to password method

#### Risk: Token Expiration During Acceptance
**Mitigation**:
- Clear expiration messaging
- "Request new invitation" button
- Notify admin automatically

#### Risk: Session Loss (Magic Link Flow)
**Mitigation**:
- Use `sessionStorage` for invitation context
- Implement session recovery
- Clear error messages if context lost

---

### 14. Future Enhancements

#### Short-term (Next Quarter)
- **Social Auth**: Google, Microsoft OAuth integration
- **SMS Verification**: Phone-based authentication
- **Biometric Auth**: Enhanced WebAuthn with biometric preferences

#### Medium-term (6 Months)
- **Invitation Analytics**: Track acceptance rates, time-to-accept
- **Bulk Re-invite**: Allow admins to resend expired invitations
- **Custom Branding**: Per-tenant invitation email templates

#### Long-term (1 Year)
- **Passwordless by Default**: Remove password option entirely
- **Advanced WebAuthn**: Security keys, multi-device sync
- **Invitation Workflows**: Approval chains, conditional invitations

---

## Conclusion

This design provides a comprehensive, production-ready solution for invitation acceptance with modern passwordless authentication options. The architecture leverages existing infrastructure while introducing new capabilities that enhance security, user experience, and accessibility.

### Key Highlights:
- **Security-First**: WebAuthn (passkey) as recommended option
- **User-Friendly**: Magic link for frictionless authentication
- **Accessible**: WCAG 2.1 AA compliant
- **Maintainable**: Built on existing patterns and composables
- **Testable**: Comprehensive testing strategy
- **Scalable**: Designed for future enhancements

The implementation can be executed in phases over 2-3 weeks with minimal risk and maximum impact on user onboarding experience.
