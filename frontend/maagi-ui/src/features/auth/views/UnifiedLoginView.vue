<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <!-- Header -->
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ t('auth.signInToAccount') }}
        </h2>
      </div>

      <!-- Step 1: Identifier Entry -->
      <div v-if="step === 'identifier'" class="mt-8 space-y-6">
        <form @submit.prevent="handleIdentifierSubmit">
          <div class="rounded-md shadow-sm -space-y-px">
            <div class="flex gap-2">
              <!-- A phone number: its country, guessed and one tap to change. -->
              <template v-if="isPhoneEntry">
                <label for="sign-in-phone-country" class="sr-only">{{ t('phoneInput.countryLabel') }}</label>
                <!-- As in the forms' phone field: the closed picker shows only the flag
                     and dial code; the list underneath keeps the full country names. -->
                <div
                  class="relative flex flex-none items-center gap-1 whitespace-nowrap rounded-md border border-gray-300 bg-white pl-3 pr-2 text-sm text-gray-900 focus-within:border-primary-500 focus-within:ring-1 focus-within:ring-primary-500"
                  :title="phoneCountryInfo ? displayName(phoneCountryInfo) : t('phoneInput.international')"
                >
                  <span aria-hidden="true" data-testid="sign-in-phone-country-display">
                    {{ phoneCountryInfo ? `${phoneCountryInfo.flag} ${phoneCountryInfo.dialCode}` : '🌐 +' }}
                  </span>
                  <svg class="h-4 w-4 text-gray-400" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path fill-rule="evenodd" d="M5.23 7.21a.75.75 0 011.06.02L10 11.17l3.71-3.94a.75.75 0 111.08 1.04l-4.25 4.5a.75.75 0 01-1.08 0l-4.25-4.5a.75.75 0 01.02-1.06z" clip-rule="evenodd" />
                  </svg>
                  <select
                    id="sign-in-phone-country"
                    v-model="phoneCountry"
                    class="absolute inset-0 h-full w-full cursor-pointer opacity-0"
                    data-testid="sign-in-phone-country"
                    @change="countryChosen = true; clearError()"
                  >
                    <option value="">🌐 {{ t('phoneInput.international') }}</option>
                    <optgroup v-if="preferredCountries.length" :label="t('phoneInput.preferred')">
                      <option v-for="c in preferredCountries" :key="`p-${c.iso2}`" :value="c.iso2">{{ c.flag }} {{ displayName(c) }} ({{ c.dialCode }})</option>
                    </optgroup>
                    <optgroup :label="t('phoneInput.allCountries')">
                      <option v-for="c in sortedCountries" :key="c.iso2" :value="c.iso2">{{ c.flag }} {{ displayName(c) }} ({{ c.dialCode }})</option>
                    </optgroup>
                  </select>
                </div>
              </template>
              <label for="identifier" class="sr-only">
                {{ t('auth.unifiedLogin.identifierLabel') }}
              </label>
              <input
                id="identifier"
                v-model="identifier"
                type="text"
                autocomplete="email tel"
                class="appearance-none rounded-md relative block w-full min-w-0 px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
                :placeholder="t('auth.unifiedLogin.identifierPlaceholder')"
                data-testid="sign-in-identifier"
                @input="clearError"
              />
            </div>
          </div>

          <!-- Error Message -->
          <ErrorAlert v-if="errorMessage" :message="errorMessage" @dismiss="clearError" class="mt-4" />

          <div class="mt-6">
            <button
              type="submit"
              :disabled="isLoading || !identifier.trim()"
              class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="isLoading" class="absolute left-0 inset-y-0 flex items-center pl-3">
                <svg class="animate-spin h-5 w-5 text-primary-300" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
              </span>
              {{ isLoading ? t('auth.unifiedLogin.checking') : t('auth.unifiedLogin.continue') }}
            </button>
          </div>
        </form>

        <!-- Passkey Option (always available) -->
        <div v-if="passkeySupported" class="mt-4">
          <div class="relative">
            <div class="absolute inset-0 flex items-center">
              <div class="w-full border-t border-gray-300"></div>
            </div>
            <div class="relative flex justify-center text-sm">
              <span class="px-2 bg-gray-50 text-gray-500">{{ t('auth.unifiedLogin.or') }}</span>
            </div>
          </div>

          <button
            type="button"
            @click="handlePasskeyLogin"
            :disabled="isLoading"
            class="mt-4 group relative w-full flex justify-center py-2 px-4 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
          >
            <span class="absolute left-0 inset-y-0 flex items-center pl-3">
              <svg class="h-5 w-5 text-gray-400 group-hover:text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 008 11a4 4 0 118 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0015.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 008 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4" />
              </svg>
            </span>
            {{ t('auth.unifiedLogin.signInWithPasskey') }}
          </button>
        </div>

        <!-- Sign up link (hidden when self-signup is disabled) -->
        <div v-if="isSelfSignupEnabled" class="text-center mt-6">
          <p class="text-sm text-gray-600">
            {{ t('auth.noAccount') }}
            <router-link
              :to="{ name: 'signup-landing' }"
              class="font-medium text-primary-600 hover:text-primary-500 ml-1"
            >
              {{ t('auth.signUp') }}
            </router-link>
          </p>
        </div>
      </div>

      <!-- Step 2: Email - Password Entry with Alternatives -->
      <div v-else-if="step === 'password'" class="mt-8 space-y-6">
        <form @submit.prevent="handlePasswordSubmit">
          <!-- Welcome back header -->
          <div class="text-center mb-6">
            <p class="text-lg font-medium text-gray-900">
              {{ t('auth.unifiedLogin.welcomeBack') }}
            </p>
            <p class="text-sm text-gray-600 mt-1">{{ identifier }}</p>
            <button
              type="button"
              @click="goBack"
              class="mt-1 text-sm text-primary-600 hover:text-primary-500"
            >
              {{ t('auth.unifiedLogin.notYou') }}
            </button>
          </div>

          <!-- Password field -->
          <div class="rounded-md shadow-sm -space-y-px">
            <div>
              <label for="password" class="sr-only">{{ t('auth.password') }}</label>
              <input
                id="password"
                ref="passwordInput"
                v-model="password"
                type="password"
                required
                autocomplete="current-password"
                class="appearance-none rounded-md relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
                :placeholder="t('auth.password')"
                :disabled="isLoading"
                @input="clearError"
              />
            </div>
          </div>

          <!-- Remember me and Forgot password -->
          <div class="flex items-center justify-between mt-4">
            <div class="flex items-center">
              <input
                id="remember-me"
                v-model="rememberMe"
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

          <!-- Error Message -->
          <ErrorAlert v-if="errorMessage" :message="errorMessage" @dismiss="clearError" class="mt-4" />

          <!-- Sign in button -->
          <div class="mt-6">
            <button
              type="submit"
              :disabled="isLoading || !password"
              class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="isLoading" class="absolute left-0 inset-y-0 flex items-center pl-3">
                <svg class="animate-spin h-5 w-5 text-primary-300" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
              </span>
              {{ isLoading ? t('auth.signingIn') : t('auth.signIn') }}
            </button>
          </div>
        </form>

        <!-- Alternative sign-in methods -->
        <div class="mt-4">
          <div class="relative">
            <div class="absolute inset-0 flex items-center">
              <div class="w-full border-t border-gray-300"></div>
            </div>
            <div class="relative flex justify-center text-sm">
              <span class="px-2 bg-gray-50 text-gray-500">{{ t('auth.unifiedLogin.or') }}</span>
            </div>
          </div>

          <div class="mt-4 space-y-3">
            <!-- Magic Link Option -->
            <button
              v-if="discoveryResult?.hasMagicLink"
              type="button"
              @click="sendMagicLink"
              :disabled="isLoading"
              class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <svg class="h-5 w-5 text-gray-400 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
              </svg>
              {{ t('auth.unifiedLogin.emailMagicLink') }}
            </button>

            <!-- Passkey Option -->
            <button
              v-if="passkeySupported"
              type="button"
              @click="handlePasskeyLogin"
              :disabled="isLoading"
              class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <svg class="h-5 w-5 text-gray-400 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 008 11a4 4 0 118 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0015.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 008 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4" />
              </svg>
              {{ t('auth.unifiedLogin.usePasskey') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Step 3: Phone - OTP Entry -->
      <div v-else-if="step === 'otp'" class="mt-8 space-y-6">
        <OTPVerificationForm
          :phone-number="phoneE164"
          @verified="handleOTPVerified"
          @back="goBack"
          @error="handleOTPError"
        />
      </div>

      <!-- Step 4: Magic Link Sent -->
      <div v-else-if="step === 'magic-link-sent'" class="mt-8 space-y-6 text-center">
        <div class="rounded-full bg-primary-100 p-3 mx-auto w-16 h-16 flex items-center justify-center">
          <svg class="h-8 w-8 text-primary-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
          </svg>
        </div>
        <h3 class="text-lg font-medium text-gray-900">
          {{ t('auth.unifiedLogin.checkYourEmail') }}
        </h3>
        <p class="text-sm text-gray-600">
          {{ t('auth.unifiedLogin.magicLinkSentTo') }}
        </p>
        <p class="font-medium text-gray-900">{{ identifier }}</p>
        <p class="text-xs text-gray-500 mt-2">
          {{ t('auth.unifiedLogin.linkExpiresIn') }}
        </p>

        <!-- Alternative options -->
        <div class="mt-6 pt-4 border-t border-gray-200">
          <div class="relative mb-4">
            <div class="absolute inset-0 flex items-center">
              <div class="w-full border-t border-gray-300"></div>
            </div>
            <div class="relative flex justify-center text-sm">
              <span class="px-2 bg-gray-50 text-gray-500">{{ t('auth.unifiedLogin.or') }}</span>
            </div>
          </div>

          <div class="space-y-3">
            <button
              type="button"
              @click="step = 'password'"
              class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <svg class="h-5 w-5 text-gray-400 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
              </svg>
              {{ t('auth.unifiedLogin.usePassword') }}
            </button>
            <button
              v-if="passkeySupported"
              type="button"
              @click="handlePasskeyLoginDiscoverable"
              class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 shadow-sm rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <svg class="h-5 w-5 text-gray-400 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 008 11a4 4 0 118 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0015.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 008 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4" />
              </svg>
              {{ t('auth.unifiedLogin.usePasskey') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Tenant Selection Modal -->
    <TenantSelectModal
      :visible="showTenantSelect"
      :tenants="tenantOptions"
      @select="handleTenantSelected"
      @cancel="showTenantSelect = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'
import { authDiscoveryService, type AuthMethodDiscoveryResult } from '@/services/authDiscovery.service'
import { passkeyService } from '@/services/passkey.service'
import { magicLinkService } from '@/services/magicLink.service'
import ErrorAlert from '@/shared/components/ErrorAlert.vue'
import OTPVerificationForm from '../components/OTPVerificationForm.vue'
import type { OTPVerificationResult } from '@/services/otp.service'
import TenantSelectModal from '../components/TenantSelectModal.vue'
import { MultiTenantLoginError } from '@/services/authApi'
import { setLocale } from '@/i18n/enhancedI18n'
import type { TenantOption } from '@/types/auth'
import { isSelfSignupEnabled } from '@/router'
import { mapAuthError } from '@/features/auth/utils/authErrorMessage'
import { isTenantNotActiveCode } from '@/services/apiClient'
import { useCountries, type Country } from '@/composables/useCountries'
import {
  usePhoneDefaults,
  lastSignInPhoneCountry,
  rememberSignInPhoneCountry,
} from '@/composables/usePhoneDefaults'
import { countryOfNumber, looksLikePhone, phoneProblem, toE164 } from '@/utils/phone'

type LoginStep = 'identifier' | 'password' | 'otp' | 'magic-link-sent'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const tenantStore = useTenantStore()
const { t } = useI18n()

// State
const step = ref<LoginStep>('identifier')
const identifier = ref('')
const password = ref('')
const rememberMe = ref(false)
const isLoading = ref(false)
const errorMessage = ref('')
const discoveryResult = ref<AuthMethodDiscoveryResult | null>(null)
const passkeySupported = ref(false)
const passwordInput = ref<HTMLInputElement | null>(null)
const showTenantSelect = ref(false)
const tenantOptions = ref<TenantOption[]>([])
const selectedTenantId = ref<string | null>(null)

// Phone sign-in: the number's country is guessed (the last phone sign-in on
// this device, else the platform's default) and shown in front of the number,
// so a local number needs no "+". The browser's region is not used: phones in
// francophone Africa are often set to fr-FR, which would guess France.
const { sortedCountries, getByIso, getByDialCode, displayName } = useCountries()
const platformPhone = usePhoneDefaults('platform')
const phoneCountry = ref('')
const countryChosen = ref(false)
const phoneE164 = ref('')
const isPhoneEntry = computed(() => looksLikePhone(identifier.value))
const preferredCountries = computed<Country[]>(() =>
  platformPhone.defaults.value.preferred_countries.map((iso) => getByIso(iso)).filter((c): c is Country => !!c),
)
const phoneCountryInfo = computed(() => (phoneCountry.value ? getByIso(phoneCountry.value) : undefined))

// The same messages as the forms' phone field.
function phoneErrorMessage(): string {
  const country = phoneCountryInfo.value ? displayName(phoneCountryInfo.value) : ''
  switch (phoneProblem(identifier.value, phoneCountry.value || undefined)) {
    case 'country_required':
      return t('phoneInput.errors.countryRequired')
    case 'too_short':
      return t('phoneInput.errors.tooShort')
    case 'too_long':
      return t('phoneInput.errors.tooLong')
    default:
      return country ? t('phoneInput.errors.invalidForCountry', { country }) : t('phoneInput.errors.invalid')
  }
}

function guessPhoneCountry(): string {
  const last = lastSignInPhoneCountry()
  if (last && getByIso(last)) return last.toUpperCase()
  return getByDialCode(platformPhone.defaults.value.dial_code)?.iso2 ?? ''
}
phoneCountry.value = guessPhoneCountry()
platformPhone.ready.then(() => {
  if (!countryChosen.value && !phoneCountry.value) phoneCountry.value = guessPhoneCountry()
})
// A number typed with its own "+…" or "00…" shows that country.
watch(identifier, (value) => {
  const own = countryOfNumber(value)
  if (own && getByIso(own)) phoneCountry.value = own
})

// Check passkey support on mount
onMounted(async () => {
  passkeySupported.value = passkeyService.isSupported()
  // Signed out because the organization is suspended or deactivated (see apiClient).
  const reason = route.query.reason
  if (isTenantNotActiveCode(reason)) {
    errorMessage.value = mapAuthError({ code: reason }, t) || t('auth.loginFailed')
  }
})

// Helper function to determine redirect route based on UI profile
function getRedirectRouteForProfile(uiProfile: string | null) {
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

function clearError() {
  errorMessage.value = ''
}

function goBack() {
  step.value = 'identifier'
  discoveryResult.value = null
  password.value = ''
  selectedTenantId.value = null
  clearError()
}

async function handleIdentifierSubmit() {
  clearError()

  // A phone number goes on in international form, read in its country.
  if (isPhoneEntry.value) {
    const e164 = toE164(identifier.value, phoneCountry.value || undefined)
    if (!e164) {
      errorMessage.value = phoneErrorMessage()
      return
    }
    phoneE164.value = e164
  }

  // Validate identifier
  const validation = authDiscoveryService.validateIdentifier(isPhoneEntry.value ? phoneE164.value : identifier.value)
  if (!validation.valid) {
    errorMessage.value = validation.error || t('auth.invalidCredentials')
    return
  }

  isLoading.value = true

  try {
    // Discover available methods
    discoveryResult.value = await authDiscoveryService.discover(isPhoneEntry.value ? phoneE164.value : identifier.value)

    // Route based on identifier type
    if (discoveryResult.value.identifierType === 'phone') {
      // Phone: go directly to OTP
      step.value = 'otp'
    } else if (discoveryResult.value.tenants && discoveryResult.value.tenants.length > 1) {
      // Multi-tenant user: auto-select last-used tenant (or first) and go to password.
      // Tenant selection happens AFTER login via the TenantSwitcher in the portal header.
      const lastTenantId = localStorage.getItem('maagi_last_tenant_id')
      const tenants = discoveryResult.value.tenants
      const match = lastTenantId && tenants.find(t => t.tenantId === lastTenantId)
      selectedTenantId.value = match ? match.tenantId : tenants[0].tenantId
      // Store tenant options for fallback 409 handling
      tenantOptions.value = tenants.map(t => ({
        tenant_id: t.tenantId,
        tenant_name: t.tenantName,
        user_role: t.userRole || '',
        user_role_slug: t.userRoleSlug || ''
      }))
      step.value = 'password'
      nextTick(() => {
        passwordInput.value?.focus()
      })
    } else {
      // Single tenant or no account: go to password entry
      if (discoveryResult.value.tenants?.length === 1) {
        selectedTenantId.value = discoveryResult.value.tenants[0].tenantId
      }
      step.value = 'password'
      // Focus password field after transition
      nextTick(() => {
        passwordInput.value?.focus()
      })
    }
  } catch (error: any) {
    errorMessage.value = mapAuthError(error, t) || t('auth.loginFailed')
  } finally {
    isLoading.value = false
  }
}

async function handlePasswordSubmit() {
  clearError()
  isLoading.value = true

  try {
    const credentials: any = {
      email: identifier.value,
      password: password.value
    }
    // Include tenant_id if pre-selected (from discover or tenant selector)
    if (selectedTenantId.value) {
      credentials.tenant_id = selectedTenantId.value
    }

    await authStore.login(credentials)

    router.push(getRedirectRouteForProfile(authStore.uiProfile ?? null))
  } catch (error: any) {
    if (error instanceof MultiTenantLoginError) {
      // Apply preferred language before showing tenant select modal
      if (error.preferred_language && ['en', 'fr'].includes(error.preferred_language)) {
        setLocale(error.preferred_language as 'en' | 'fr')
      }
      // Fallback: if backend still returns 409 (e.g., discover didn't detect multi-tenant)
      tenantOptions.value = error.tenants
      showTenantSelect.value = true
    } else {
      errorMessage.value = mapAuthError(error, t) || t('auth.loginFailed')
    }
  } finally {
    isLoading.value = false
  }
}

function handleTenantSelected(tenantId: string) {
  showTenantSelect.value = false
  selectedTenantId.value = tenantId
  localStorage.setItem('maagi_last_tenant_id', tenantId)

  // If password already entered (legacy 409 flow), submit immediately
  if (password.value) {
    handlePasswordSubmit()
    return
  }

  // Otherwise, proceed to password step
  step.value = 'password'
  nextTick(() => {
    passwordInput.value?.focus()
  })
}

async function handlePasskeyLogin() {
  clearError()
  isLoading.value = true

  try {
    const response = await passkeyService.loginWithPasskey({
      email: identifier.value || undefined
    })

    if (response.user) {
      // Initialize auth store directly with the response data
      // Using initializeFromWizardSignup instead of initialize() to avoid API verification
      // which could fail if the token is not yet recognized
      authStore.initializeFromWizardSignup(
        response.user,
        response.accessToken,
        response.refreshToken,
        response.expiresIn
      )
      if (response.tenantName) {
        tenantStore.setTenantNameFromLogin(response.tenantName, authStore.user?.tenantId)
      }
      router.push(getRedirectRouteForProfile(authStore.uiProfile ?? null))
    }
  } catch (error: any) {
    errorMessage.value = mapAuthError(error, t) || t('auth.passkey.errors.failed')
  } finally {
    isLoading.value = false
  }
}

// Passkey login using discoverable credentials (no email required)
async function handlePasskeyLoginDiscoverable() {
  clearError()
  isLoading.value = true

  try {
    // Don't pass email - use discoverable credentials
    const response = await passkeyService.loginWithPasskey({})

    if (response.user) {
      // Initialize auth store directly with the response data
      authStore.initializeFromWizardSignup(
        response.user,
        response.accessToken,
        response.refreshToken,
        response.expiresIn
      )
      if (response.tenantName) {
        tenantStore.setTenantNameFromLogin(response.tenantName, authStore.user?.tenantId)
      }
      router.push(getRedirectRouteForProfile(authStore.uiProfile ?? null))
    }
  } catch (error: any) {
    errorMessage.value = mapAuthError(error, t) || t('auth.passkey.errors.failed')
  } finally {
    isLoading.value = false
  }
}

async function sendMagicLink() {
  clearError()
  isLoading.value = true

  try {
    await magicLinkService.requestMagicLink(identifier.value)
    step.value = 'magic-link-sent'
  } catch (error: any) {
    errorMessage.value = mapAuthError(error, t) || t('auth.magicLink.errors.failed')
  } finally {
    isLoading.value = false
  }
}

async function handleOTPVerified(result: OTPVerificationResult) {
  if (result.user && result.accessToken) {
    // Next time on this device, the same country is pre-selected.
    rememberSignInPhoneCountry(countryOfNumber(phoneE164.value))
    // Hand the session to the store directly, as passkey sign-in does:
    // initialize() returns at once when the store has already started (it has,
    // on this page), so it would never pick up the new session.
    authStore.initializeFromWizardSignup(
      result.user,
      result.accessToken,
      result.refreshToken,
      result.expiresIn
    )
    if (result.tenantName) {
      tenantStore.setTenantNameFromLogin(result.tenantName, authStore.user?.tenantId)
    }
    router.push(getRedirectRouteForProfile(authStore.uiProfile ?? null))
  }
}

function handleOTPError(error: string) {
  errorMessage.value = error
}
</script>
