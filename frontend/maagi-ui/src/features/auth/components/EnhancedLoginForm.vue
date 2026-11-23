<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ $t('auth.signInToAccount') }}
        </h2>
        <p v-if="isSelfSignupEnabled" class="mt-2 text-center text-sm text-gray-600">
          {{ $t('auth.noAccount') }}
          <router-link
            :to="{ name: 'signup-landing' }"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            {{ $t('auth.signUp') }}
          </router-link>
        </p>
      </div>

      <!-- Magic Link Success Message -->
      <div v-if="magicLinkSent" class="rounded-md bg-green-50 p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-green-800">{{ $t('auth.magicLink.success.title') }}</h3>
            <p class="mt-1 text-sm text-green-700">
              {{ $t('auth.magicLink.success.message', { email: form.email }) }}
            </p>
          </div>
        </div>
      </div>

      <!-- Authentication Method Selection (if not magic link sent) -->
      <div v-if="!magicLinkSent">
        <!-- Magic Link Button -->
        <div v-if="authMethod === 'select'">
          <div class="space-y-3">
            <button
              type="button"
              @click="authMethod = 'magic-link'"
              class="group relative w-full flex justify-center py-3 px-4 border-2 border-gray-300 text-sm font-medium rounded-lg text-gray-700 bg-white hover:bg-gray-50 hover:border-primary-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-all"
            >
              <span class="absolute left-0 inset-y-0 flex items-center pl-4">
                <svg class="h-6 w-6 text-gray-400 group-hover:text-primary-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                </svg>
              </span>
              <span class="font-medium">{{ $t('auth.multiAuth.continueWithMagicLink') }}</span>
            </button>

            <!-- Passkey Button (if supported) -->
            <button
              v-if="isPasskeySupported"
              type="button"
              @click="handlePasskeyLogin"
              class="group relative w-full flex justify-center py-3 px-4 border-2 border-gray-300 text-sm font-medium rounded-lg text-gray-700 bg-white hover:bg-gray-50 hover:border-primary-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-all"
            >
              <span class="absolute left-0 inset-y-0 flex items-center pl-4">
                <svg class="h-6 w-6 text-gray-400 group-hover:text-primary-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
                </svg>
              </span>
              <span class="font-medium">{{ $t('auth.multiAuth.continueWithPasskey') }}</span>
            </button>

            <!-- Password Option -->
            <button
              type="button"
              @click="authMethod = 'password'"
              class="group relative w-full flex justify-center py-3 px-4 border-2 border-gray-300 text-sm font-medium rounded-lg text-gray-700 bg-white hover:bg-gray-50 hover:border-primary-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-all"
            >
              <span class="absolute left-0 inset-y-0 flex items-center pl-4">
                <LockClosedIcon class="h-6 w-6 text-gray-400 group-hover:text-primary-500" />
              </span>
              <span class="font-medium">{{ $t('auth.multiAuth.signInWithPassword') }}</span>
            </button>
          </div>
        </div>

        <!-- Magic Link Form -->
        <form v-if="authMethod === 'magic-link'" @submit.prevent="handleMagicLinkRequest" class="space-y-6">
          <div>
            <label for="magic-link-email" class="block text-sm font-medium text-gray-700">
              {{ $t('auth.magicLink.emailLabel') }}
            </label>
            <input
              id="magic-link-email"
              v-model="form.email"
              type="email"
              autocomplete="email"
              required
              class="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              :class="{ 'border-red-300': errors.email }"
              :placeholder="$t('auth.magicLink.emailPlaceholder')"
              :disabled="isLoading"
            />
            <div v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </div>
          </div>

          <div v-if="authError" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
              <div class="ml-3">
                <p class="text-sm text-red-800">{{ authError }}</p>
              </div>
            </div>
          </div>

          <div>
            <button
              type="submit"
              :disabled="isLoading || !form.email"
              class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="!isLoading">{{ $t('auth.magicLink.sendButton') }}</span>
              <span v-else class="flex items-center">
                <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('auth.magicLink.sending') }}
              </span>
            </button>
          </div>

          <div class="text-center">
            <button
              type="button"
              @click="resetAuthMethod"
              class="text-sm font-medium text-primary-600 hover:text-primary-500"
            >
              {{ $t('auth.magicLink.backToOptions') }}
            </button>
          </div>
        </form>

        <!-- Password Form -->
        <form v-if="authMethod === 'password'" @submit.prevent="handlePasswordLogin" class="space-y-6">
          <div class="space-y-4">
            <div>
              <label for="email" class="block text-sm font-medium text-gray-700">
                {{ $t('auth.email') }}
              </label>
              <input
                id="email"
                v-model="form.email"
                type="email"
                autocomplete="email"
                required
                class="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.email }"
                :placeholder="$t('auth.magicLink.emailPlaceholder')"
                :disabled="isLoading"
              />
              <div v-if="errors.email" class="mt-1 text-sm text-red-600">
                {{ errors.email }}
              </div>
            </div>

            <div>
              <label for="password" class="block text-sm font-medium text-gray-700">
                {{ $t('auth.password') }}
              </label>
              <input
                id="password"
                v-model="form.password"
                type="password"
                autocomplete="current-password"
                required
                class="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': errors.password }"
                placeholder="••••••••"
                :disabled="isLoading"
              />
              <div v-if="errors.password" class="mt-1 text-sm text-red-600">
                {{ errors.password }}
              </div>
            </div>
          </div>

          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <input
                id="remember-me"
                v-model="form.rememberMe"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <label for="remember-me" class="ml-2 block text-sm text-gray-900">
                {{ $t('auth.rememberMe') }}
              </label>
            </div>

            <div class="text-sm">
              <router-link
                :to="{ name: 'forgot-password' }"
                class="font-medium text-primary-600 hover:text-primary-500"
              >
                {{ $t('auth.forgotPassword') }}
              </router-link>
            </div>
          </div>

          <div v-if="authError" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
              <div class="ml-3">
                <p class="text-sm text-red-800">{{ authError }}</p>
              </div>
            </div>
          </div>

          <div>
            <button
              type="submit"
              :disabled="isLoading || !isFormValid"
              class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="!isLoading">{{ $t('auth.signIn') }}</span>
              <span v-else class="flex items-center">
                <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('auth.signingIn') }}
              </span>
            </button>
          </div>

          <div class="text-center">
            <button
              type="button"
              @click="resetAuthMethod"
              class="text-sm font-medium text-primary-600 hover:text-primary-500"
            >
              {{ $t('auth.magicLink.backToOptions') }}
            </button>
          </div>
        </form>

        <!-- Passkey Form -->
        <form v-if="authMethod === 'passkey'" @submit.prevent="handlePasskeyLogin" class="space-y-6">
          <!-- Passkey Info Box -->
          <div class="bg-primary-50 border border-primary-200 rounded-lg p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <svg class="h-6 w-6 text-primary-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
                </svg>
              </div>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-primary-800">{{ $t('auth.passkey.title') }}</h3>
                <p class="mt-1 text-sm text-primary-700">{{ $t('auth.passkey.description') }}</p>
              </div>
            </div>
          </div>

          <!-- Platform Authenticator Badge -->
          <div v-if="platformAuthenticatorAvailable" class="flex items-center justify-center space-x-2 text-sm text-green-600">
            <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <span>{{ $t('auth.passkey.platformAvailable') }}</span>
          </div>

          <!-- Email Input -->
          <div>
            <label for="passkey-email" class="block text-sm font-medium text-gray-700">
              {{ $t('auth.passkey.emailLabel') }}
            </label>
            <input
              id="passkey-email"
              v-model="form.email"
              type="email"
              autocomplete="email webauthn"
              required
              class="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              :class="{ 'border-red-300': errors.email }"
              :placeholder="$t('auth.passkey.emailPlaceholder')"
              :disabled="isLoading"
            />
            <p class="mt-1 text-xs text-gray-500">{{ $t('auth.passkey.emailHint') }}</p>
            <div v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </div>
          </div>

          <!-- Security Note -->
          <div class="flex items-start space-x-2 text-xs text-gray-500">
            <svg class="h-4 w-4 text-gray-400 flex-shrink-0 mt-0.5" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clip-rule="evenodd" />
            </svg>
            <span>{{ $t('auth.passkey.securityNote') }}</span>
          </div>

          <!-- Error Display -->
          <div v-if="authError" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
              <div class="ml-3">
                <p class="text-sm text-red-800">{{ authError }}</p>
              </div>
            </div>
          </div>

          <!-- Passkey Login Button -->
          <div>
            <button
              type="submit"
              :disabled="isLoading || !form.email"
              class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="!isLoading" class="flex items-center">
                <svg class="h-5 w-5 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
                </svg>
                {{ $t('auth.passkey.signInButton') }}
              </span>
              <span v-else class="flex items-center">
                <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ $t('auth.passkey.signingIn') }}
              </span>
            </button>
          </div>

          <!-- Back Button -->
          <div class="text-center">
            <button
              type="button"
              @click="resetAuthMethod"
              class="text-sm font-medium text-primary-600 hover:text-primary-500"
            >
              {{ $t('auth.magicLink.backToOptions') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { LockClosedIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'
import { authApi } from '@/services/authApi'
import { passkeyService } from '@/services/passkey.service'
import type { LoginCredentials } from '@/types/auth'
import { isSelfSignupEnabled } from '@/router'
import { mapAuthError } from '@/features/auth/utils/authErrorMessage'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const authStore = useAuthStore()
const tenantStore = useTenantStore()

type AuthMethod = 'select' | 'magic-link' | 'passkey' | 'password'

const authMethod = ref<AuthMethod>('select')
const form = ref<LoginCredentials & { rememberMe: boolean }>({
  email: '',
  password: '',
  rememberMe: false
})

const errors = ref<Record<string, string>>({})
const authError = ref<string>('')
const isLoading = ref(false)
const magicLinkSent = ref(false)
const platformAuthenticatorAvailable = ref(false)

// Check if WebAuthn/Passkey is supported - use computed for immediate reactivity
const isPasskeySupported = computed(() => {
  // This will be evaluated every render, ensuring the button shows correctly
  return passkeyService.isSupported()
})

// Check platform authenticator on mount
onMounted(async () => {
  if (isPasskeySupported.value) {
    platformAuthenticatorAvailable.value = await passkeyService.isPlatformAuthenticatorAvailable()
  }
})

const isFormValid = computed(() => {
  return form.value.email.length > 0 &&
         form.value.password.length >= 6 &&
         Object.keys(errors.value).length === 0
})

const resetAuthMethod = () => {
  authMethod.value = 'select'
  authError.value = ''
  errors.value = {}
  magicLinkSent.value = false
}

const validateEmail = () => {
  if (!form.value.email) {
    errors.value.email = t('auth.activation.errors.emailRequired')
    return false
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.value.email)) {
    errors.value.email = t('auth.activation.errors.emailInvalid')
    return false
  }
  delete errors.value.email
  return true
}

const validatePassword = () => {
  if (!form.value.password) {
    errors.value.password = t('auth.activation.errors.passwordRequired')
    return false
  } else if (form.value.password.length < 6) {
    errors.value.password = t('auth.activation.errors.passwordTooShort')
    return false
  }
  delete errors.value.password
  return true
}

const handleMagicLinkRequest = async () => {
  authError.value = ''

  if (!validateEmail()) {
    return
  }

  isLoading.value = true

  try {
    await authApi.requestMagicLink(form.value.email)
    magicLinkSent.value = true
  } catch (error: any) {
    authError.value = mapAuthError(error, t) || t('auth.magicLink.errors.failed')
  } finally {
    isLoading.value = false
  }
}

const handlePasswordLogin = async () => {
  authError.value = ''

  if (!validateEmail() || !validatePassword()) {
    return
  }

  isLoading.value = true

  try {
    await authStore.login({
      email: form.value.email,
      password: form.value.password
    })

    // Check for redirect query parameter first
    const redirectPath = route.query.redirect as string | undefined
    if (redirectPath) {
      if (import.meta.env.DEV) {
        console.log('🚀 Login successful, redirecting to:', redirectPath)
      }
      router.push(redirectPath)
      return
    }

    // Redirect based on UI profile
    const userUIProfile = authStore.uiProfile

    if (import.meta.env.DEV) {
      console.log('🚀 Login successful, redirecting based on UI profile:', userUIProfile)
    }

    const redirectRoute = getRedirectRoute(userUIProfile ?? 'AGENCY_DASHBOARD')

    if (import.meta.env.DEV) {
      console.log('🎯 Redirecting to:', redirectRoute)
    }

    router.push(redirectRoute)
  } catch (error: any) {
    authError.value = mapAuthError(error, t) || t('auth.loginFailed')
  } finally {
    isLoading.value = false
  }
}

// Helper function to determine redirect route based on UI profile
const getRedirectRoute = (uiProfile: string) => {
  switch (uiProfile) {
    case 'OWNER_PORTAL':
      return { name: 'owner-portal-home' }
    case 'ADMIN_DASHBOARD':
      return { name: 'system-overview' }
    case 'AGENCY_DASHBOARD':
      return { name: 'agency-overview' }
    case 'PROPERTY_DASHBOARD':
      return { name: 'property-overview' }
    case 'FINANCIAL_DASHBOARD':
      return { name: 'financial-dashboard' }
    case 'VENDOR_PORTAL':
      return { name: 'dashboard' }
    case 'RENTER_PORTAL':
      return { name: 'renter-dashboard' }
    default:
      return { name: 'dashboard' }
  }
}

const handlePasskeyLogin = async () => {
  authError.value = ''
  isLoading.value = true

  try {
    // If no email, use discoverable credentials (passkey will identify the user)
    const email = form.value.email || undefined

    if (import.meta.env.DEV) {
      console.log('🔐 Starting passkey login', email ? `for: ${email}` : '(discoverable)')
    }

    // Use the passkey service to login
    const response = await passkeyService.loginWithPasskey({
      email: email
    })

    if (import.meta.env.DEV) {
      console.log('🚀 Passkey login successful', response)
    }

    // Initialize the auth store with the response
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )

    // Propagate tenant name from passkey response
    if (response.tenantName) {
      tenantStore.setTenantNameFromLogin(response.tenantName, authStore.user?.tenantId)
    }

    // Check for redirect query parameter first
    const redirectPath = route.query.redirect as string | undefined
    if (redirectPath) {
      if (import.meta.env.DEV) {
        console.log('🎯 Redirecting to (from query):', redirectPath)
      }
      router.push(redirectPath)
      return
    }

    // Redirect based on UI profile
    const userUIProfile = authStore.uiProfile ?? 'AGENCY_DASHBOARD'
    const redirectRoute = getRedirectRoute(userUIProfile)

    if (import.meta.env.DEV) {
      console.log('🎯 Redirecting to:', redirectRoute)
    }

    router.push(redirectRoute)
  } catch (error: any) {
    console.error('Passkey login error:', error)
    authError.value = mapAuthError(error, t) || t('auth.passkey.errors.failed')
  } finally {
    isLoading.value = false
  }
}

// Clear error messages when user starts typing
watch(form, () => {
  if (authError.value) {
    authError.value = ''
  }
}, { deep: true })

watch(() => form.value.email, () => {
  if (errors.value.email) {
    delete errors.value.email
  }
})

watch(() => form.value.password, () => {
  if (errors.value.password) {
    delete errors.value.password
  }
})
</script>
