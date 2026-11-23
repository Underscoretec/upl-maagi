<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ t('auth.signInToAccount') }}
        </h2>
        <p v-if="isSelfSignupEnabled" class="mt-2 text-center text-sm text-gray-600">
          {{ t('auth.noAccount') }}
          <router-link
            :to="{ name: 'signup' }"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            {{ t('auth.signUp') }}
          </router-link>
        </p>
      </div>

      <!-- Authentication Method Tabs -->
      <div class="border-b border-gray-200">
        <nav class="-mb-px flex" aria-label="Authentication methods">
          <button
            type="button"
            @click="authMethod = 'password'"
            class="flex-1 whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm text-center transition-colors"
            :class="[
              authMethod === 'password'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            ]"
          >
            {{ t('auth.multiAuth.signInWithPassword') }}
          </button>
          <button
            type="button"
            @click="authMethod = 'passkey'"
            :disabled="!passkeySupported"
            class="flex-1 whitespace-nowrap py-3 px-1 border-b-2 font-medium text-sm text-center transition-colors"
            :class="[
              authMethod === 'passkey'
                ? 'border-primary-500 text-primary-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              !passkeySupported ? 'opacity-50 cursor-not-allowed' : ''
            ]"
            :title="!passkeySupported ? t('auth.passkey.errors.notSupported') : ''"
          >
            {{ t('auth.multiAuth.continueWithPasskey') }}
          </button>
        </nav>
      </div>

      <!-- Password Login Form -->
      <form v-if="authMethod === 'password'" class="mt-8 space-y-6" @submit.prevent="handleSubmit">
        <div class="rounded-md shadow-sm -space-y-px">
          <div>
            <label for="email" class="sr-only">{{ t('auth.email') }}</label>
            <input
              id="email"
              v-model="form.email"
              name="email"
              type="email"
              autocomplete="email"
              required
              class="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-t-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.email }"
              :placeholder="t('auth.email')"
              :disabled="isLoading"
            />
            <div v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </div>
          </div>
          <div>
            <label for="password" class="sr-only">{{ t('auth.password') }}</label>
            <input
              id="password"
              v-model="form.password"
              name="password"
              type="password"
              autocomplete="current-password"
              required
              class="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-b-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.password }"
              :placeholder="t('auth.password')"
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
              name="remember-me"
              type="checkbox"
              class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
            />
            <label for="remember-me" class="ml-2 block text-sm text-gray-900">
              {{ t('auth.rememberMe') }}
            </label>
          </div>

          <div class="text-sm">
            <router-link
              :to="{ name: 'forgot-password' }"
              class="font-medium text-primary-600 hover:text-primary-500"
            >
              {{ t('auth.forgotPassword') }}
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
            class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span class="absolute left-0 inset-y-0 flex items-center pl-3">
              <LockClosedIcon
                class="h-5 w-5 text-primary-500 group-hover:text-primary-400"
                aria-hidden="true"
              />
            </span>
            <span v-if="!isLoading">{{ t('auth.signIn') }}</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ t('auth.signingIn') }}
            </span>
          </button>
        </div>

        <!-- Demo Account Info -->
        <div class="mt-4 p-4 bg-blue-50 rounded-md">
          <p class="text-sm text-blue-900 font-medium">{{ t('auth.multiAuth.demoCredentials') }}</p>
          <p class="text-sm text-blue-800">admin@maagi-demo.com / password123</p>
        </div>
      </form>

      <!-- Tenant Selection Modal -->
      <TenantSelectModal
        :visible="showTenantSelect"
        :tenants="tenantOptions"
        @select="handleTenantSelected"
        @cancel="showTenantSelect = false"
      />

      <!-- Passkey Login Form -->
      <div v-else-if="authMethod === 'passkey'" class="mt-8 space-y-6">
        <!-- Passkey Info Box -->
        <div class="bg-primary-50 border border-primary-200 rounded-lg p-4">
          <div class="flex">
            <FingerPrintIcon class="h-6 w-6 text-primary-600 flex-shrink-0" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-primary-800">{{ t('auth.passkey.title') }}</h3>
              <p class="mt-1 text-sm text-primary-700">{{ t('auth.passkey.description') }}</p>
            </div>
          </div>
        </div>

        <!-- Platform Authenticator Available Badge -->
        <div v-if="platformAuthenticatorAvailable" class="flex items-center justify-center">
          <span class="inline-flex items-center px-3 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800">
            <CheckCircleIcon class="h-4 w-4 mr-1" />
            {{ t('auth.passkey.platformAvailable') }}
          </span>
        </div>

        <!-- Email Input for Passkey -->
        <div>
          <label for="passkey-email" class="block text-sm font-medium text-gray-700">
            {{ t('auth.passkey.emailLabel') }}
          </label>
          <input
            id="passkey-email"
            v-model="passkeyEmail"
            type="email"
            autocomplete="email webauthn"
            class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            :class="{ 'border-red-300': passkeyEmailError }"
            :placeholder="t('auth.passkey.emailPlaceholder')"
            :disabled="isPasskeyLoading"
          />
          <p v-if="passkeyEmailError" class="mt-1 text-sm text-red-600">{{ passkeyEmailError }}</p>
          <p v-else class="mt-1 text-xs text-gray-500">{{ t('auth.passkey.emailHint') }}</p>
        </div>

        <!-- Passkey Error -->
        <div v-if="passkeyError" class="rounded-md bg-red-50 p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
            <div class="ml-3">
              <p class="text-sm text-red-800">{{ passkeyError }}</p>
            </div>
          </div>
        </div>

        <!-- Security Note -->
        <p class="text-xs text-gray-500 text-center">
          {{ t('auth.passkey.securityNote') }}
        </p>

        <!-- Passkey Login Button -->
        <button
          type="button"
          @click="handlePasskeyLogin"
          :disabled="isPasskeyLoading || !passkeyEmail"
          class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span class="absolute left-0 inset-y-0 flex items-center pl-3">
            <FingerPrintIcon
              class="h-5 w-5 text-primary-500 group-hover:text-primary-400"
              aria-hidden="true"
            />
          </span>
          <span v-if="!isPasskeyLoading">{{ t('auth.passkey.signInButton') }}</span>
          <span v-else class="flex items-center">
            <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ t('auth.passkey.signingIn') }}
          </span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  LockClosedIcon,
  ExclamationTriangleIcon,
  FingerPrintIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'
import { passkeyService } from '@/services/passkey.service'
import { MultiTenantLoginError } from '@/services/authApi'
import { setLocale } from '@/i18n/enhancedI18n'
import type { LoginCredentials, TenantOption } from '@/types/auth'
import { isSelfSignupEnabled } from '@/router'
import TenantSelectModal from './TenantSelectModal.vue'

const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()
const tenantStore = useTenantStore()

// Authentication method selection
const authMethod = ref<'password' | 'passkey'>('password')

// Password form state
const form = ref<LoginCredentials & { rememberMe: boolean }>({
  email: '',
  password: '',
  rememberMe: false
})

const errors = ref<Record<string, string>>({})
const authError = ref<string>('')
const isLoading = ref(false)

// Tenant selection state
const showTenantSelect = ref(false)
const tenantOptions = ref<TenantOption[]>([])

// Passkey state
const platformAuthenticatorAvailable = ref(false)
const passkeyEmail = ref('')
const passkeyError = ref<string>('')
const passkeyEmailError = ref<string>('')
const isPasskeyLoading = ref(false)

// Use computed for passkey support to ensure immediate reactivity
const passkeySupported = computed(() => {
  return passkeyService.isSupported()
})

const isFormValid = computed(() => {
  return form.value.email.length > 0 &&
         form.value.password.length >= 6 &&
         Object.keys(errors.value).length === 0
})

// Check platform authenticator on mount
onMounted(async () => {
  if (passkeySupported.value) {
    platformAuthenticatorAvailable.value = await passkeyService.isPlatformAuthenticatorAvailable()
  }
})

const validateForm = () => {
  errors.value = {}

  // Email validation
  if (!form.value.email) {
    errors.value.email = t('auth.activation.errors.emailRequired')
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.value.email)) {
    errors.value.email = t('auth.activation.errors.emailInvalid')
  }

  // Password validation
  if (!form.value.password) {
    errors.value.password = t('auth.activation.errors.passwordRequired')
  } else if (form.value.password.length < 6) {
    errors.value.password = t('auth.activation.errors.passwordTooShort')
  }
}

// Determine redirect route based on UI profile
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

const redirectAfterLogin = () => {
  const userUIProfile = authStore.uiProfile ?? 'AGENCY_DASHBOARD'

  if (import.meta.env.DEV) {
    console.log('Redirecting based on UI profile:', userUIProfile)
  }

  router.push(getRedirectRoute(userUIProfile))
}

const handleTenantSelected = async (tenantId: string) => {
  showTenantSelect.value = false
  isLoading.value = true
  authError.value = ''

  try {
    await authStore.login({
      email: form.value.email,
      password: form.value.password,
      tenant_id: tenantId
    })

    redirectAfterLogin()
  } catch (error: any) {
    authError.value = error.message || t('auth.loginFailed')
  } finally {
    isLoading.value = false
  }
}

const handleSubmit = async () => {
  authError.value = ''
  validateForm()

  if (Object.keys(errors.value).length > 0) {
    return
  }

  isLoading.value = true

  try {
    await authStore.login({
      email: form.value.email,
      password: form.value.password
    })

    redirectAfterLogin()
  } catch (error: any) {
    if (error instanceof MultiTenantLoginError) {
      // Apply preferred language before showing tenant select modal
      if (error.preferred_language && ['en', 'fr'].includes(error.preferred_language)) {
        setLocale(error.preferred_language as 'en' | 'fr')
      }
      tenantOptions.value = error.tenants
      showTenantSelect.value = true
    } else {
      authError.value = error.message || t('auth.loginFailed')
    }
  } finally {
    isLoading.value = false
  }
}

const handlePasskeyLogin = async () => {
  passkeyError.value = ''
  passkeyEmailError.value = ''

  // Validate email
  if (!passkeyEmail.value) {
    passkeyEmailError.value = t('auth.passkey.errors.emailRequired')
    return
  }

  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(passkeyEmail.value)) {
    passkeyEmailError.value = t('auth.activation.errors.emailInvalid')
    return
  }

  isPasskeyLoading.value = true

  try {
    if (import.meta.env.DEV) {
      console.log('🔐 Starting passkey login for:', passkeyEmail.value)
    }

    // Use the passkey service to login
    const response = await passkeyService.loginWithPasskey({
      email: passkeyEmail.value
    })

    if (import.meta.env.DEV) {
      console.log('🚀 Passkey login successful')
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

    // Redirect based on UI profile
    const userUIProfile = authStore.uiProfile ?? 'AGENCY_DASHBOARD'
    const redirectRoute = getRedirectRoute(userUIProfile)

    if (import.meta.env.DEV) {
      console.log('🎯 Redirecting to:', redirectRoute)
    }

    router.push(redirectRoute)
  } catch (error: any) {
    console.error('Passkey login error:', error)
    passkeyError.value = error.message || t('auth.passkey.errors.failed')
  } finally {
    isPasskeyLoading.value = false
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

// Clear passkey errors when switching methods or typing
watch(authMethod, () => {
  passkeyError.value = ''
  passkeyEmailError.value = ''
  authError.value = ''
})

watch(passkeyEmail, () => {
  if (passkeyError.value) {
    passkeyError.value = ''
  }
  if (passkeyEmailError.value) {
    passkeyEmailError.value = ''
  }
})
</script>