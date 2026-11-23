# Passwordless Authentication Architecture with Passkey Support

**Date**: 2025-10-05
**Status**: Proposal
**Author**: System Architecture Team
**Priority**: High

## Executive Summary

This proposal outlines a migration to a **unified passwordless authentication system** using **WebAuthn Passkeys** as the primary authentication method with **Magic Link email fallback**. This approach provides superior security, better user experience, and aligns with modern authentication best practices while maintaining backward compatibility.

## Current State Analysis

### Authentication Flows (As-Is)

Currently, the system has **two inconsistent authentication paths**:

#### 1. Wizard Signups (Magic Link - Passwordless)
```
User → Request Magic Link → Email Sent → Click Link → Complete Wizard
→ Auto-Activated (Active Status) → JWT Tokens Generated → Dashboard Access
```
- **NO password** ever set
- Immediate activation on wizard completion
- Future logins require new magic link request

#### 2. Admin-Created Users (Password-Based)
```
Admin Creates User → Status: Pending → Activation Email Sent
→ User Clicks Link → Set Password → Status: Active → Login with Password
```
- Requires password creation
- Email verification step
- Traditional password-based authentication

### Problems with Current Architecture

1. **Inconsistent User Experience**
   - Wizard users: Passwordless (magic link)
   - Admin users: Password-based
   - Users don't know which method to use

2. **Security Concerns**
   - Passwords are vulnerable to:
     - Phishing attacks
     - Credential stuffing
     - Weak password choices
     - Password reuse across services
   - Magic links sent via email can be intercepted

3. **Authentication Confusion**
   - "How do I log in?" becomes a support burden
   - Users forget which account type they have
   - Login page must support multiple auth methods

4. **Incomplete Implementation**
   - Wizard flow is passwordless but isolated
   - No clear path for admin-created users to use magic links
   - No unified authentication strategy

## Proposed Solution: Unified Passwordless with Passkeys

### Architecture Overview

Implement a **three-tier passwordless authentication system**:

```
┌─────────────────────────────────────────────────────────────┐
│                  Authentication Hierarchy                    │
├─────────────────────────────────────────────────────────────┤
│  Tier 1 (Primary):   WebAuthn Passkeys (Device-Based)       │
│  Tier 2 (Fallback):  Magic Link Email (Time-Limited)        │
│  Tier 3 (Legacy):    Password (Deprecated, Migration Only)  │
└─────────────────────────────────────────────────────────────┘
```

### Why Passkeys?

#### Security Advantages
- **Phishing-Resistant**: Passkeys are bound to the origin domain
- **No Shared Secrets**: Private keys never leave the device
- **Replay Attack Protection**: Each authentication uses unique cryptographic challenge
- **No Password Database**: Eliminates password breach risk
- **Biometric Protection**: Face ID, Touch ID, Windows Hello, etc.

#### User Experience Benefits
- **Faster Login**: One tap/click authentication
- **Cross-Device Sync**: iCloud Keychain, Google Password Manager
- **No Password to Remember**: Eliminates "forgot password" scenarios
- **Platform Native UI**: Familiar biometric prompts
- **Works Offline**: Device-based authentication doesn't require network

#### Industry Adoption
- **FIDO Alliance Standard**: Backed by Apple, Google, Microsoft
- **Browser Support**: All modern browsers (Chrome, Safari, Firefox, Edge)
- **Platform Support**: iOS 16+, Android 9+, Windows 10+, macOS Ventura+
- **Enterprise Ready**: Used by Google, Microsoft, GitHub, PayPal

## Detailed Authentication Flows

### Flow 1: Wizard Signup (New Agency)

```
┌─────────────────────────────────────────────────────────────┐
│ Step 1: Email Magic Link Request                            │
├─────────────────────────────────────────────────────────────┤
│ User enters email → Backend sends magic link                │
│ Magic link TTL: 15 minutes                                  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 2: Magic Link Verification                             │
├─────────────────────────────────────────────────────────────┤
│ User clicks link → Backend validates token                  │
│ Creates temporary session (15 min) for wizard completion    │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 3: Complete Wizard (3-Step Quick Setup)                │
├─────────────────────────────────────────────────────────────┤
│ Agency Basics → Plan Selection → Team Size                  │
│ All data stored locally in wizard state                     │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 4: Async Tenant Provisioning                           │
├─────────────────────────────────────────────────────────────┤
│ Submit wizard → 202 Accepted + correlation_id               │
│ SSE/Polling for completion status                           │
│ User auto-activated with Active status                      │
│ JWT tokens generated and returned                           │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 5: Passkey Registration (Optional but Recommended)     │
├─────────────────────────────────────────────────────────────┤
│ Dashboard first-login prompt: "Secure your account"         │
│ User chooses: [Create Passkey] or [Skip for now]            │
│ If created: WebAuthn registration flow                      │
│ Passkey stored in device credential manager                 │
└─────────────────────────────────────────────────────────────┘
```

### Flow 2: Admin-Created User (First Login)

```
┌─────────────────────────────────────────────────────────────┐
│ Step 1: Admin Creates User Account                          │
├─────────────────────────────────────────────────────────────┤
│ Admin fills user details (name, email, role)                │
│ Backend creates user with Status: Pending                   │
│ No password field in creation form                          │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 2: Welcome Email with Magic Link                       │
├─────────────────────────────────────────────────────────────┤
│ Email: "Welcome to MAAGI! Get started →"                    │
│ Magic link TTL: 7 days (longer for onboarding)              │
│ Link contains activation token                              │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 3: First-Time Activation                               │
├─────────────────────────────────────────────────────────────┤
│ User clicks magic link → Backend validates token            │
│ User status changed: Pending → Active                       │
│ JWT tokens generated                                        │
│ User redirected to dashboard                                │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 4: Passkey Setup Prompt                                │
├─────────────────────────────────────────────────────────────┤
│ Modal: "Set up passkey for faster, secure login"            │
│ User creates passkey (Face ID, Touch ID, PIN, etc.)         │
│ Passkey credential stored in backend                        │
│ Future logins: One-tap authentication                       │
└─────────────────────────────────────────────────────────────┘
```

### Flow 3: Returning User Login

```
┌─────────────────────────────────────────────────────────────┐
│ Login Page: Unified Passwordless Interface                  │
├─────────────────────────────────────────────────────────────┤
│ User enters email address                                   │
│ Backend checks: Does user have passkey registered?          │
└─────────────────────────────────────────────────────────────┘
                            ↓
            ┌───────────────┴───────────────┐
            │                               │
   ┌────────▼────────┐           ┌─────────▼──────────┐
   │ Has Passkey     │           │ No Passkey         │
   └────────┬────────┘           └─────────┬──────────┘
            │                               │
   ┌────────▼────────────────────┐ ┌────────▼──────────────────┐
   │ WebAuthn Challenge Sent     │ │ Magic Link Email Sent     │
   │ User authenticates with     │ │ User clicks link in email │
   │ biometric/PIN on device     │ │ Temporary session created │
   │ Instant login to dashboard  │ │ Redirect to dashboard     │
   └─────────────────────────────┘ └───────────────────────────┘
```

### Flow 4: Invited User (Team Member)

```
┌─────────────────────────────────────────────────────────────┐
│ Step 1: User Invitation                                     │
├─────────────────────────────────────────────────────────────┤
│ Admin sends invitation with role assignment                 │
│ Email: "You've been invited to join [Agency] on MAAGI"      │
│ Invitation link TTL: 7 days                                 │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 2: Accept Invitation                                   │
├─────────────────────────────────────────────────────────────┤
│ User clicks invitation link                                 │
│ If new user: Create account (email + name confirmation)     │
│ If existing user: Add to organization                       │
│ User activated immediately                                  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ Step 3: Passkey Setup                                       │
├─────────────────────────────────────────────────────────────┤
│ Mandatory passkey creation for invited users                │
│ "Create your passkey to access [Agency]'s workspace"        │
│ WebAuthn registration flow                                  │
│ User redirected to organization dashboard                   │
└─────────────────────────────────────────────────────────────┘
```

## Technical Implementation

### Backend Components

#### 1. WebAuthn Service (`internal/modules/auth/application/services/webauthn_service.go`)

```go
type WebAuthnService struct {
    webAuthn         *webauthn.WebAuthn
    credentialRepo   CredentialRepository
    challengeCache   ChallengeCache
    logger           Logger
}

// Registration flow
func (s *WebAuthnService) BeginRegistration(ctx context.Context, userID string) (*protocol.CredentialCreation, error)
func (s *WebAuthnService) FinishRegistration(ctx context.Context, userID string, response *protocol.CredentialCreationResponse) error

// Authentication flow
func (s *WebAuthnService) BeginLogin(ctx context.Context, email string) (*protocol.CredentialAssertion, error)
func (s *WebAuthnService) FinishLogin(ctx context.Context, email string, response *protocol.CredentialAssertionResponse) (*AuthTokens, error)

// Credential management
func (s *WebAuthnService) ListUserCredentials(ctx context.Context, userID string) ([]*WebAuthnCredential, error)
func (s *WebAuthnService) RevokeCredential(ctx context.Context, credentialID string) error
```

#### 2. Database Schema

```sql
-- WebAuthn credentials table
CREATE TABLE user_management.webauthn_credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    credential_id BYTEA NOT NULL UNIQUE, -- WebAuthn credential ID
    public_key BYTEA NOT NULL,           -- Public key for verification
    aaguid UUID NOT NULL,                -- Authenticator AAGUID
    sign_count BIGINT NOT NULL DEFAULT 0, -- Signature counter for replay protection

    -- Device information (for user credential management)
    device_type VARCHAR(50),             -- 'platform' or 'cross-platform'
    device_name VARCHAR(255),            -- User-friendly name (e.g., "iPhone 15 Pro")
    transport VARCHAR(50),               -- 'usb', 'nfc', 'ble', 'internal'

    -- Security metadata
    backup_eligible BOOLEAN DEFAULT FALSE,
    backup_state BOOLEAN DEFAULT FALSE,
    attestation_type VARCHAR(50),        -- 'none', 'basic', 'self', 'attca'

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMP,

    CONSTRAINT fk_webauthn_user FOREIGN KEY (user_id) REFERENCES user_management.users(id)
);

CREATE INDEX idx_webauthn_user_id ON user_management.webauthn_credentials(user_id);
CREATE INDEX idx_webauthn_credential_id ON user_management.webauthn_credentials(credential_id);

-- Challenge cache table (for WebAuthn ceremony)
CREATE TABLE user_management.webauthn_challenges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES user_management.users(id) ON DELETE CASCADE,
    challenge BYTEA NOT NULL,
    challenge_type VARCHAR(20) NOT NULL, -- 'registration' or 'authentication'
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_challenge_user FOREIGN KEY (user_id) REFERENCES user_management.users(id)
);

CREATE INDEX idx_webauthn_challenge_user ON user_management.webauthn_challenges(user_id);
CREATE INDEX idx_webauthn_challenge_expires ON user_management.webauthn_challenges(expires_at);

-- Add passkey support flag to users table
ALTER TABLE user_management.users
ADD COLUMN has_passkey BOOLEAN DEFAULT FALSE,
ADD COLUMN passkey_enrolled_at TIMESTAMP;
```

#### 3. API Endpoints

```
POST   /api/v1/auth/webauthn/register/begin        # Start passkey registration
POST   /api/v1/auth/webauthn/register/finish       # Complete passkey registration
POST   /api/v1/auth/webauthn/login/begin           # Start passkey login
POST   /api/v1/auth/webauthn/login/finish          # Complete passkey login
GET    /api/v1/auth/webauthn/credentials           # List user's passkeys
DELETE /api/v1/auth/webauthn/credentials/:id       # Revoke a passkey

# Existing magic link endpoints (unchanged)
POST   /api/v1/auth/magic-link/request             # Request magic link
POST   /api/v1/auth/magic-link/verify              # Verify magic link
POST   /api/v1/auth/magic-link/complete-signup     # Complete wizard signup
GET    /api/v1/auth/wizard-status/:correlation_id  # Poll wizard status
GET    /api/v1/auth/wizard-status/:correlation_id/stream # SSE wizard status
```

### Frontend Components

#### 1. Passkey Composable (`src/composables/usePasskey.ts`)

```typescript
export const usePasskey = () => {
  const isPasskeySupported = ref(false)
  const hasPasskey = ref(false)
  const isRegistering = ref(false)
  const isAuthenticating = ref(false)
  const error = ref<string | null>(null)

  // Check browser support
  const checkPasskeySupport = async () => {
    isPasskeySupported.value =
      window?.PublicKeyCredential !== undefined &&
      await PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()
  }

  // Register new passkey
  const registerPasskey = async (deviceName?: string) => {
    isRegistering.value = true
    error.value = null

    try {
      // Step 1: Get registration options from backend
      const options = await passkeyService.beginRegistration()

      // Step 2: Create credential using WebAuthn API
      const credential = await navigator.credentials.create({
        publicKey: options.publicKey
      }) as PublicKeyCredential

      // Step 3: Send credential to backend for verification
      await passkeyService.finishRegistration(credential, deviceName)

      hasPasskey.value = true
      return true
    } catch (err: any) {
      error.value = err.message || 'Failed to create passkey'
      return false
    } finally {
      isRegistering.value = false
    }
  }

  // Authenticate with passkey
  const authenticateWithPasskey = async () => {
    isAuthenticating.value = true
    error.value = null

    try {
      // Step 1: Get authentication challenge from backend
      const options = await passkeyService.beginLogin()

      // Step 2: Get credential from authenticator
      const credential = await navigator.credentials.get({
        publicKey: options.publicKey
      }) as PublicKeyCredential

      // Step 3: Send credential to backend for verification
      const tokens = await passkeyService.finishLogin(credential)

      return tokens
    } catch (err: any) {
      error.value = err.message || 'Authentication failed'
      return null
    } finally {
      isAuthenticating.value = false
    }
  }

  return {
    isPasskeySupported,
    hasPasskey,
    isRegistering,
    isAuthenticating,
    error,
    checkPasskeySupport,
    registerPasskey,
    authenticateWithPasskey
  }
}
```

#### 2. Login Page Enhancement

```vue
<template>
  <div class="login-container">
    <!-- Email input (always shown) -->
    <input
      v-model="email"
      type="email"
      placeholder="Enter your email"
      @keyup.enter="handleLogin"
    />

    <!-- Primary: Passkey login button -->
    <button
      v-if="isPasskeySupported && hasPasskeyForEmail"
      @click="loginWithPasskey"
      class="btn-primary"
    >
      <FingerprintIcon />
      Sign in with Passkey
    </button>

    <!-- Fallback: Magic link button -->
    <button
      @click="sendMagicLink"
      :class="hasPasskeyForEmail ? 'btn-secondary' : 'btn-primary'"
    >
      <EmailIcon />
      {{ hasPasskeyForEmail ? 'Use Email Instead' : 'Send Magic Link' }}
    </button>

    <!-- Passkey setup prompt for existing users -->
    <div v-if="isPasskeySupported && !hasPasskeyForEmail" class="setup-prompt">
      <InfoIcon />
      <span>Set up a passkey for faster, more secure login</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePasskey } from '@/composables/usePasskey'
import { useAuth } from '@/composables/useAuth'

const email = ref('')
const {
  isPasskeySupported,
  authenticateWithPasskey
} = usePasskey()
const { sendMagicLinkEmail } = useAuth()

const hasPasskeyForEmail = computed(() => {
  // Backend will tell us if this email has passkey registered
  // via a lightweight check endpoint
  return false // TODO: implement
})

const loginWithPasskey = async () => {
  const tokens = await authenticateWithPasskey()
  if (tokens) {
    // Redirect to dashboard
  }
}

const sendMagicLink = async () => {
  await sendMagicLinkEmail(email.value)
  // Show "Check your email" message
}

onMounted(async () => {
  await checkPasskeySupport()
})
</script>
```

#### 3. Passkey Setup Modal (`src/components/auth/PasskeySetupModal.vue`)

```vue
<template>
  <Modal v-model:open="isOpen" :closable="!required">
    <div class="passkey-setup">
      <div class="header">
        <FingerprintIcon class="icon" />
        <h2>{{ required ? 'Create Your Passkey' : 'Set Up Faster Login' }}</h2>
      </div>

      <div class="benefits">
        <div class="benefit">
          <ShieldIcon />
          <span>More secure than passwords</span>
        </div>
        <div class="benefit">
          <ZapIcon />
          <span>One-tap authentication</span>
        </div>
        <div class="benefit">
          <DeviceIcon />
          <span>Works across your devices</span>
        </div>
      </div>

      <div class="device-name">
        <label>Name this device (optional)</label>
        <input
          v-model="deviceName"
          placeholder="e.g., MacBook Pro, iPhone 15"
        />
      </div>

      <div class="actions">
        <button @click="createPasskey" class="btn-primary" :disabled="isRegistering">
          <Spinner v-if="isRegistering" />
          {{ isRegistering ? 'Creating...' : 'Create Passkey' }}
        </button>
        <button
          v-if="!required"
          @click="skip"
          class="btn-secondary"
        >
          Skip for Now
        </button>
      </div>

      <div v-if="error" class="error">
        {{ error }}
      </div>
    </div>
  </Modal>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { usePasskey } from '@/composables/usePasskey'

const props = defineProps<{
  open: boolean
  required?: boolean // For invited users
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  'success': []
  'skip': []
}>()

const deviceName = ref('')
const { registerPasskey, isRegistering, error } = usePasskey()

const createPasskey = async () => {
  const success = await registerPasskey(deviceName.value)
  if (success) {
    emit('success')
    emit('update:open', false)
  }
}

const skip = () => {
  emit('skip')
  emit('update:open', false)
}
</script>
```

## Migration Strategy

### Phase 1: Passkey Infrastructure (Week 1-2)
- [ ] Install WebAuthn library: `github.com/go-webauthn/webauthn`
- [ ] Create database schema for credentials and challenges
- [ ] Implement `WebAuthnService` with begin/finish flows
- [ ] Add WebAuthn API endpoints
- [ ] Write unit tests for WebAuthn service

### Phase 2: Frontend Passkey Support (Week 2-3)
- [ ] Create `usePasskey` composable
- [ ] Build `PasskeySetupModal` component
- [ ] Update login page with passkey option
- [ ] Add passkey management in user settings
- [ ] Implement browser compatibility checks

### Phase 3: Integration & Testing (Week 3-4)
- [ ] Integrate passkey flow with wizard signup
- [ ] Update admin user creation to prompt for passkey
- [ ] Test across browsers (Chrome, Safari, Firefox, Edge)
- [ ] Test across platforms (macOS, iOS, Android, Windows)
- [ ] Security audit of WebAuthn implementation

### Phase 4: User Migration (Week 4-5)
- [ ] Add "Set up passkey" banner for existing users
- [ ] Send email campaign: "Secure your account with passkey"
- [ ] Track passkey adoption metrics
- [ ] Provide fallback for users who decline

### Phase 5: Password Deprecation (Week 6+)
- [ ] Announce password deprecation timeline
- [ ] Migrate remaining password users to passkey/magic link
- [ ] Archive password-related code
- [ ] Remove password fields from database (optional, keep for legacy)

## Security Considerations

### 1. Passkey Security
- **Relying Party ID**: Must match the domain (e.g., `maagi.com`)
- **Challenge Timeout**: 5 minutes for registration, 2 minutes for authentication
- **Signature Counter**: Validate and increment to prevent cloned credentials
- **Attestation**: Verify authenticator attestation when required
- **User Verification**: Always require user verification (biometric/PIN)

### 2. Magic Link Security
- **Short TTL**: 15 minutes for login, 7 days for onboarding
- **Single Use**: Invalidate after one successful use
- **Rate Limiting**: Max 3 magic links per email per hour
- **Email Validation**: Verify email deliverability before sending
- **Correlation Tracking**: Log magic link usage for security audit

### 3. Session Management
- **JWT Expiry**: 1 hour access token, 7 days refresh token
- **Token Rotation**: Issue new refresh token on each refresh
- **Device Tracking**: Log passkey usage by device
- **Concurrent Sessions**: Limit to 5 active sessions per user
- **Revocation**: Support instant session revocation

### 4. Compliance
- **GDPR**: Passkey credentials are personal data - provide export/deletion
- **SOC 2**: Audit logs for all authentication events
- **FIDO Certification**: Consider FIDO Alliance certification
- **Accessibility**: Ensure passkey flows meet WCAG 2.1 AA

## User Experience Guidelines

### 1. Passkey Setup Prompts
- **Timing**: Show after first successful login (not during signup)
- **Frequency**: Max 3 times before hiding permanently
- **Dismissal**: Easy to skip, with "Don't show again" option
- **Education**: Brief explanation of passkey benefits

### 2. Device Naming
- **Auto-Detection**: Prefill with detected device name
- **User-Friendly**: "MacBook Pro" not "Mozilla/5.0..."
- **Editable**: Allow users to customize names
- **Icons**: Show platform icons (Apple, Android, Windows)

### 3. Error Handling
- **User-Friendly Messages**: No technical jargon
- **Fallback Options**: Always offer magic link alternative
- **Help Links**: Link to passkey troubleshooting docs
- **Support Contact**: Easy access to customer support

### 4. Multi-Device Experience
- **Sync Indicator**: Show which devices have passkeys
- **Primary Device**: Let users set preferred authenticator
- **Cross-Platform**: Support both platform and cross-platform authenticators
- **QR Code**: Allow passkey creation via QR scan from mobile

## Monitoring & Analytics

### Metrics to Track
- Passkey adoption rate (% of users with passkeys)
- Authentication success rate (passkey vs magic link)
- Average login time (passkey vs magic link)
- Failed authentication attempts
- Passkey revocation rate
- Browser/platform distribution
- Magic link fallback usage

### Alerts
- Spike in failed passkey authentications
- High magic link request rate (possible abuse)
- Credential cloning detected (signature counter anomaly)
- Unsupported browser usage increase

## Cost-Benefit Analysis

### Benefits
- **Reduced Support Costs**: No "forgot password" tickets
- **Improved Security**: 99% reduction in phishing success rate
- **Better Conversion**: 30-50% faster login (industry average)
- **User Satisfaction**: Modern, frictionless experience
- **Competitive Advantage**: Few competitors offer passkey login

### Costs
- **Development Time**: ~4-6 weeks full implementation
- **Infrastructure**: Minimal (challenge cache in Redis)
- **Maintenance**: Lower than password infrastructure
- **User Education**: Initial onboarding communications

## Alternatives Considered

### 1. Password + 2FA
**Rejected**: More complex UX, still vulnerable to phishing

### 2. Magic Link Only
**Partial Adoption**: Good but not as fast as passkeys

### 3. OAuth/SSO (Google, Microsoft)
**Complementary**: Could add later, but not primary method

### 4. SMS OTP
**Rejected**: Expensive, SIM swapping risks, poor UX

## References

- **FIDO Alliance**: https://fidoalliance.org/passkeys/
- **WebAuthn Spec**: https://w3c.github.io/webauthn/
- **go-webauthn Library**: https://github.com/go-webauthn/webauthn
- **SimpleWebAuthn (Frontend)**: https://simplewebauthn.dev/
- **Passkeys.dev**: https://passkeys.dev/

## Appendix A: User Flow Diagrams

### Wizard Signup with Passkey Setup
```
Email → Magic Link → Wizard → Tenant Provisioning → Auto-Login
→ Passkey Setup Prompt → Create Passkey → Dashboard
```

### Admin User First Login
```
Welcome Email → Magic Link → Auto-Activation → Login → Passkey Setup
→ Create Passkey → Dashboard
```

### Returning User with Passkey
```
Login Page → Enter Email → Passkey Prompt → Biometric Auth → Dashboard
(Total time: ~3 seconds)
```

### Returning User without Passkey
```
Login Page → Enter Email → Magic Link Sent → Check Email → Click Link
→ Dashboard → Passkey Setup Prompt
(Total time: ~30-60 seconds)
```

## Appendix B: Error Scenarios

### Scenario 1: Passkey Creation Failed
- **User Action**: Clicks "Create Passkey"
- **Error**: Browser cancels, device locked, no biometric
- **System Response**: Show friendly error, offer magic link alternative
- **User Recovery**: "Try Again" or "Use Email Instead"

### Scenario 2: Lost Device with Passkey
- **User Action**: Tries to login from new device
- **System Response**: No passkey found for this device
- **User Recovery**: Use magic link, add passkey for new device

### Scenario 3: Passkey Authentication Failed
- **User Action**: Authenticates with passkey
- **Error**: Signature verification fails, counter rollback
- **System Response**: Security alert, require magic link
- **Admin Alert**: Possible credential cloning attempt

## Appendix C: Implementation Checklist

### Backend Tasks
- [ ] Install `github.com/go-webauthn/webauthn` library
- [ ] Create WebAuthn configuration (`rpID`, `rpOrigin`)
- [ ] Database migration for credentials and challenges tables
- [ ] Implement `WebAuthnService` with all methods
- [ ] Add WebAuthn API handlers
- [ ] Integrate with existing auth middleware
- [ ] Write comprehensive unit tests
- [ ] Add integration tests for WebAuthn flow
- [ ] Security audit and penetration testing
- [ ] Performance testing (concurrent authentications)

### Frontend Tasks
- [ ] Install `@simplewebauthn/browser` library
- [ ] Create `usePasskey` composable
- [ ] Build `PasskeySetupModal` component
- [ ] Update login page UI
- [ ] Add passkey management to settings
- [ ] Implement browser feature detection
- [ ] Create user education tooltips
- [ ] Add error handling and retry logic
- [ ] Cross-browser testing
- [ ] Mobile device testing (iOS, Android)

### DevOps Tasks
- [ ] Update environment variables (WebAuthn config)
- [ ] Configure HTTPS (required for WebAuthn)
- [ ] Set up proper domain for RP ID
- [ ] Add monitoring for WebAuthn endpoints
- [ ] Configure alerts for failed authentications
- [ ] Update security policies
- [ ] Document rollback procedures

### Documentation Tasks
- [ ] User guide: "How to set up a passkey"
- [ ] FAQ: Passkey troubleshooting
- [ ] Developer docs: WebAuthn integration
- [ ] API documentation update
- [ ] Security documentation
- [ ] Admin guide: User authentication management

---

**Next Steps**: Review and approval of this proposal, then proceed with Phase 1 implementation.
