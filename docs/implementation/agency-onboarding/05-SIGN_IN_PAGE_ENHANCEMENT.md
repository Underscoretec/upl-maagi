# Sign-In Page Enhancement - Multi-Method Authentication

## Overview
Enhance the existing sign-in page to support multiple authentication methods (Magic Link, Passkey, Email/Password) to address the re-login issue where users who onboarded via magic link cannot sign back in.

## Problem Statement
**Current Issue**: After completing onboarding via magic link, users cannot re-login because:
- No password was set during magic link signup
- Current login page only supports email/password
- Users are effectively locked out after first session expires

**User Impact**: High - prevents returning users from accessing their accounts

---

## Authentication Methods to Support

### 1. Magic Link (Passwordless Email)
**Flow**:
1. User enters email
2. System sends magic link to email
3. User clicks link
4. Instant authentication (no password needed)

**Use Cases**:
- Users who onboarded via magic link
- Users who prefer passwordless authentication
- Users who forgot their password

### 2. Passkey (WebAuthn)
**Flow**:
1. User clicks "Sign in with Passkey"
2. Browser prompts for biometric (Face ID/Touch ID) or security key
3. Instant authentication

**Use Cases**:
- Users with passkey-capable devices
- Maximum security requirements
- Fastest authentication method

### 3. Email/Password (Traditional)
**Flow**:
1. User enters email and password
2. System validates credentials
3. Authentication success

**Use Cases**:
- Users who set up password during signup
- Users familiar with traditional login
- Already implemented (current default)

---

## Implementation Plan

### Frontend Changes

#### 1. Enhanced Login Component
**File**: `frontend/maagi-ui/src/features/auth/components/EnhancedLoginForm.vue`

```vue
<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <!-- Header -->
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          Sign in to your account
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          Don't have an account?
          <router-link :to="{ name: 'signup' }" class="font-medium text-primary-600 hover:text-primary-500">
            Sign up
          </router-link>
        </p>
      </div>

      <!-- Authentication Method Selection -->
      <div class="mt-8">
        <!-- Primary Methods (Recommended) -->
        <div class="space-y-3">
          <!-- Magic Link Button -->
          <button
            type="button"
            @click="authMethod = 'magic-link'"
            class="w-full flex items-center justify-center px-4 py-3 border-2 rounded-lg hover:bg-gray-50 transition-colors"
            :class="{
              'border-primary-600 bg-primary-50': authMethod === 'magic-link',
              'border-gray-300': authMethod !== 'magic-link'
            }"
          >
            <span class="mr-2 text-xl">📧</span>
            <span class="font-medium">Continue with Magic Link</span>
            <span class="ml-auto text-xs text-gray-500">(No password)</span>
          </button>

          <!-- Passkey Button -->
          <button
            v-if="isPasskeySupported"
            type="button"
            @click="handlePasskeyLogin"
            class="w-full flex items-center justify-center px-4 py-3 border-2 rounded-lg hover:bg-gray-50 transition-colors"
            :class="{
              'border-primary-600 bg-primary-50': authMethod === 'passkey',
              'border-gray-300': authMethod !== 'passkey'
            }"
          >
            <span class="mr-2 text-xl">🔐</span>
            <span class="font-medium">Continue with Passkey</span>
            <span class="ml-auto text-xs text-gray-500">(Face ID / Touch ID)</span>
          </button>

          <!-- Divider -->
          <div class="relative my-6">
            <div class="absolute inset-0 flex items-center">
              <div class="w-full border-t border-gray-300"></div>
            </div>
            <div class="relative flex justify-center text-sm">
              <span class="px-2 bg-gray-50 text-gray-500">or</span>
            </div>
          </div>

          <!-- Email/Password Toggle -->
          <button
            type="button"
            @click="authMethod = 'password'"
            class="w-full text-sm text-primary-600 hover:text-primary-700 font-medium"
          >
            Sign in with password instead →
          </button>
        </div>

        <!-- Magic Link Form -->
        <form v-if="authMethod === 'magic-link'" @submit.prevent="handleMagicLinkRequest" class="mt-6 space-y-4">
          <div>
            <label for="magic-link-email" class="block text-sm font-medium text-gray-700">
              Email address
            </label>
            <input
              id="magic-link-email"
              v-model="magicLinkEmail"
              type="email"
              required
              class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500"
              placeholder="you@example.com"
              :disabled="magicLinkSent"
            />
          </div>

          <div v-if="!magicLinkSent">
            <button
              type="submit"
              :disabled="isLoading || !magicLinkEmail"
              class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <span v-if="!isLoading">Send Magic Link</span>
              <span v-else class="flex items-center">
                <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                Sending...
              </span>
            </button>
          </div>

          <!-- Magic Link Sent Success -->
          <div v-else class="rounded-md bg-green-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
              </svg>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-green-800">Check your email!</h3>
                <div class="mt-2 text-sm text-green-700">
                  <p>We've sent a magic link to <strong>{{ magicLinkEmail }}</strong></p>
                  <p class="mt-1">Click the link in the email to sign in. The link expires in 15 minutes.</p>
                </div>
                <div class="mt-4">
                  <button
                    type="button"
                    @click="resetMagicLink"
                    class="text-sm font-medium text-green-800 hover:text-green-700"
                  >
                    Didn't receive it? Send again →
                  </button>
                </div>
              </div>
            </div>
          </div>
        </form>

        <!-- Password Form (Existing) -->
        <form v-if="authMethod === 'password'" @submit.prevent="handlePasswordLogin" class="mt-6 space-y-4">
          <div>
            <label for="password-email" class="block text-sm font-medium text-gray-700">
              Email address
            </label>
            <input
              id="password-email"
              v-model="passwordForm.email"
              type="email"
              required
              class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500"
              placeholder="you@example.com"
            />
          </div>

          <div>
            <label for="password" class="block text-sm font-medium text-gray-700">
              Password
            </label>
            <input
              id="password"
              v-model="passwordForm.password"
              type="password"
              required
              class="mt-1 block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500"
              placeholder="Enter your password"
            />
          </div>

          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <input
                id="remember-me"
                v-model="passwordForm.rememberMe"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <label for="remember-me" class="ml-2 block text-sm text-gray-900">
                Remember me
              </label>
            </div>

            <div class="text-sm">
              <button
                type="button"
                @click="authMethod = 'magic-link'"
                class="font-medium text-primary-600 hover:text-primary-500"
              >
                Forgot password?
              </button>
            </div>
          </div>

          <div v-if="authError" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
              </svg>
              <div class="ml-3">
                <p class="text-sm text-red-800">{{ authError }}</p>
              </div>
            </div>
          </div>

          <button
            type="submit"
            :disabled="isLoading || !isPasswordFormValid"
            class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
          >
            <span v-if="!isLoading">Sign in</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              Signing in...
            </span>
          </button>

          <!-- Back to methods -->
          <button
            type="button"
            @click="authMethod = null"
            class="w-full text-sm text-gray-600 hover:text-gray-700"
          >
            ← Back to sign-in options
          </button>
        </form>
      </div>

      <!-- Demo Account Info -->
      <div class="mt-4 p-4 bg-blue-50 rounded-md">
        <p class="text-sm text-blue-900 font-medium">Demo Account:</p>
        <p class="text-sm text-blue-800">admin@maagi-demo.com / password123</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { authService } from '@/services/auth.service'

const router = useRouter()
const authStore = useAuthStore()

const authMethod = ref<'magic-link' | 'passkey' | 'password' | null>(null)
const isLoading = ref(false)
const authError = ref('')

// Magic Link state
const magicLinkEmail = ref('')
const magicLinkSent = ref(false)

// Password state
const passwordForm = ref({
  email: '',
  password: '',
  rememberMe: false
})

// Check if passkey is supported
const isPasskeySupported = computed(() => {
  return window.PublicKeyCredential !== undefined &&
         typeof window.PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable === 'function'
})

const isPasswordFormValid = computed(() => {
  return passwordForm.value.email.length > 0 && passwordForm.value.password.length >= 6
})

async function handleMagicLinkRequest() {
  isLoading.value = true
  authError.value = ''

  try {
    await authService.requestMagicLink(magicLinkEmail.value)
    magicLinkSent.value = true
  } catch (error: any) {
    authError.value = error.message || 'Failed to send magic link'
  } finally {
    isLoading.value = false
  }
}

function resetMagicLink() {
  magicLinkSent.value = false
}

async function handlePasskeyLogin() {
  isLoading.value = true
  authError.value = ''

  try {
    const result = await authService.loginWithPasskey()
    authStore.setToken(result.accessToken)
    authStore.setUser(result.user)
    router.push({ name: 'dashboard' })
  } catch (error: any) {
    authError.value = error.message || 'Passkey authentication failed'
  } finally {
    isLoading.value = false
  }
}

async function handlePasswordLogin() {
  isLoading.value = true
  authError.value = ''

  try {
    await authStore.login({
      email: passwordForm.value.email,
      password: passwordForm.value.password
    })
    router.push({ name: 'dashboard' })
  } catch (error: any) {
    authError.value = error.message || 'Login failed. Please check your credentials.'
  } finally {
    isLoading.value = false
  }
}
</script>
```

#### 2. Auth Service Enhancements
**File**: `frontend/maagi-ui/src/services/auth.service.ts`

Add magic link and passkey methods:

```typescript
class AuthService {
  // ... existing methods ...

  /**
   * Request magic link for passwordless login
   */
  async requestMagicLink(email: string): Promise<{ message: string }> {
    try {
      const response = await this.client.post('/auth/magic-link/request', {
        email,
        purpose: 'login' // 'login' vs 'signup'
      }, {
        skipAuth: true
      } as any)
      return handleApiResponse(response)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Failed to send magic link')
    }
  }

  /**
   * Verify magic link token and authenticate
   */
  async verifyMagicLink(token: string): Promise<{
    accessToken: string
    refreshToken: string
    user: User
  }> {
    try {
      const response = await this.client.post('/auth/magic-link/verify', {
        token
      }, {
        skipAuth: true
      } as any)
      return handleApiResponse(response)
    } catch (error: any) {
      throw new Error(error.response?.data?.message || 'Invalid or expired magic link')
    }
  }

  /**
   * Login with WebAuthn passkey
   */
  async loginWithPasskey(): Promise<{
    accessToken: string
    user: User
  }> {
    try {
      // Step 1: Get authentication options from server
      const optionsResponse = await this.client.get('/auth/passkey/login/begin', {
        skipAuth: true
      } as any)
      const options = handleApiResponse(optionsResponse)

      // Step 2: Use WebAuthn API to get credential
      const credential = await navigator.credentials.get({
        publicKey: options.publicKey
      })

      if (!credential) {
        throw new Error('Passkey authentication cancelled')
      }

      // Step 3: Verify credential with server
      const verifyResponse = await this.client.post('/auth/passkey/login/finish', {
        credential: {
          id: credential.id,
          type: credential.type,
          rawId: arrayBufferToBase64(credential.rawId),
          response: {
            authenticatorData: arrayBufferToBase64(credential.response.authenticatorData),
            clientDataJSON: arrayBufferToBase64(credential.response.clientDataJSON),
            signature: arrayBufferToBase64(credential.response.signature),
            userHandle: arrayBufferToBase64(credential.response.userHandle)
          }
        }
      }, {
        skipAuth: true
      } as any)

      return handleApiResponse(verifyResponse)
    } catch (error: any) {
      throw new Error(error.message || 'Passkey login failed')
    }
  }
}

// Helper function
function arrayBufferToBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return window.btoa(binary)
}
```

#### 3. Magic Link Verification Page
**File**: `frontend/maagi-ui/src/views/auth/MagicLinkVerifyView.vue`

```vue
<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <div class="max-w-md w-full text-center p-8">
      <div v-if="isVerifying" class="space-y-4">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
        <p class="text-gray-600">Verifying your magic link...</p>
      </div>

      <div v-else-if="error" class="space-y-4">
        <div class="text-red-600 text-6xl">⚠️</div>
        <h2 class="text-2xl font-bold text-gray-900">Invalid Link</h2>
        <p class="text-gray-600">{{ error }}</p>
        <button @click="router.push({ name: 'login' })" class="btn-primary">
          Back to Sign In
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { authService } from '@/services/auth.service'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isVerifying = ref(true)
const error = ref('')

onMounted(async () => {
  const token = route.query.token as string

  if (!token) {
    error.value = 'No verification token provided'
    isVerifying.value = false
    return
  }

  try {
    const result = await authService.verifyMagicLink(token)

    // Store auth tokens
    authStore.setToken(result.accessToken)
    if (result.refreshToken) {
      localStorage.setItem('maagi_refresh_token', result.refreshToken)
    }
    authStore.setUser(result.user)

    // Redirect to dashboard
    router.push({ name: 'dashboard' })
  } catch (err: any) {
    error.value = err.message || 'This magic link is invalid or has expired'
    isVerifying.value = false
  }
})
</script>
```

### Backend Requirements

#### API Endpoints Needed

**Already Implemented** (per corrections summary):
```
✅ POST /api/v1/auth/magic-link/request
✅ POST /api/v1/auth/magic-link/verify
```

**May Need Implementation** (check backend):
```
⏳ GET  /api/v1/auth/passkey/login/begin
⏳ POST /api/v1/auth/passkey/login/finish
```

### Router Configuration

Update `frontend/maagi-ui/src/router/index.ts`:

```typescript
{
  path: '/auth/magic-link/verify',
  name: 'magic-link-verify',
  component: () => import('@/views/auth/MagicLinkVerifyView.vue'),
  meta: { requiresAuth: false, public: true }
}
```

---

## Testing Plan

### Manual Testing Scenarios

**Scenario 1: Magic Link Login**
1. Navigate to login page
2. Click "Continue with Magic Link"
3. Enter email
4. Check email for magic link
5. Click link
6. Verify auto-login and redirect to dashboard

**Scenario 2: Passkey Login** (if device supports)
1. Navigate to login page
2. Click "Continue with Passkey"
3. Biometric prompt appears
4. Authenticate with Face ID/Touch ID
5. Verify instant login and redirect

**Scenario 3: Password Login** (existing flow)
1. Navigate to login page
2. Click "Sign in with password instead"
3. Enter email/password
4. Verify login and redirect

**Scenario 4: Forgot Password Flow**
1. Click "Forgot password?"
2. Redirects to magic link option
3. User receives magic link
4. Can login without password

### E2E Tests

```typescript
// tests/e2e/auth/multi-method-login.spec.ts
test.describe('Multi-Method Authentication', () => {
  test('allows magic link login', async ({ page }) => {
    await page.goto('/login')
    await page.click('text=Continue with Magic Link')
    await page.fill('input[type="email"]', 'test@example.com')
    await page.click('button:has-text("Send Magic Link")')

    await expect(page.locator('text=Check your email!')).toBeVisible()
  })

  test('shows all three authentication options', async ({ page }) => {
    await page.goto('/login')

    await expect(page.locator('text=Continue with Magic Link')).toBeVisible()

    // Only show passkey if supported
    const isPasskeySupported = await page.evaluate(() => {
      return window.PublicKeyCredential !== undefined
    })

    if (isPasskeySupported) {
      await expect(page.locator('text=Continue with Passkey')).toBeVisible()
    }

    await expect(page.locator('text=Sign in with password instead')).toBeVisible()
  })

  test('switches between auth methods', async ({ page }) => {
    await page.goto('/login')

    // Start with magic link
    await page.click('text=Continue with Magic Link')
    await expect(page.locator('input#magic-link-email')).toBeVisible()

    // Switch to password
    await page.click('text=Sign in with password instead')
    await expect(page.locator('input#password')).toBeVisible()

    // Back to methods
    await page.click('text=Back to sign-in options')
    await expect(page.locator('text=Continue with Magic Link')).toBeVisible()
  })
})
```

---

## Rollout Plan

### Phase 1: Magic Link Enhancement (Priority: High)
- Update LoginView to use EnhancedLoginForm
- Implement magic link request/verify frontend
- Test with existing backend endpoints
- Deploy to production

### Phase 2: Passkey Support (Priority: Medium)
- Implement passkey login frontend
- Backend passkey endpoints (if not exists)
- Test on supported devices
- Gradual rollout

### Phase 3: UX Improvements (Priority: Low)
- Add "Remember this device" option
- Social login providers (Google, Microsoft)
- Account recovery flows

---

## Success Metrics

- ✅ All users can re-login after magic link onboarding
- ✅ <5s login time with magic link
- ✅ <2s login time with passkey
- ✅ Zero user lockouts due to forgotten passwords
- ✅ 80%+ users choose passwordless methods

---

## Related Documents
- Previous: `04-IMPLEMENTATION_ROADMAP.md`
- Reference: `06-CORRECTIONS_SUMMARY.md` (API conventions)
