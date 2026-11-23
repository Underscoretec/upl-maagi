<template>
  <div class="magic-link-verification min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <!-- Loading State -->
      <div v-if="isVerifying" class="text-center">
        <div class="inline-flex items-center justify-center w-16 h-16 mb-4">
          <svg
            class="animate-spin h-16 w-16 text-blue-600"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            aria-label="Loading"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
        </div>
        <h2 class="text-2xl font-bold text-gray-900 mb-2">
          {{ $t('onboarding.verification.verifying') }}
        </h2>
        <p class="text-gray-600">
          {{ $t('onboarding.verification.pleaseWait') }}
        </p>
      </div>

      <!-- Success State -->
      <div v-else-if="verified" class="text-center">
        <div class="inline-flex items-center justify-center w-16 h-16 bg-green-100 rounded-full mb-4">
          <svg
            class="w-10 h-10 text-green-600"
            fill="currentColor"
            viewBox="0 0 20 20"
            aria-label="Success"
          >
            <path
              fill-rule="evenodd"
              d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
              clip-rule="evenodd"
            />
          </svg>
        </div>
        <h2 class="text-2xl font-bold text-gray-900 mb-2">
          {{ $t('onboarding.verification.success') }}
        </h2>
        <p class="text-gray-600 mb-6">
          {{ $t('onboarding.verification.redirecting') }}
        </p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="text-center">
        <div class="inline-flex items-center justify-center w-16 h-16 bg-red-100 rounded-full mb-4">
          <svg
            class="w-10 h-10 text-red-600"
            fill="currentColor"
            viewBox="0 0 20 20"
            aria-label="Error"
          >
            <path
              fill-rule="evenodd"
              d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
              clip-rule="evenodd"
            />
          </svg>
        </div>
        <h2 class="text-2xl font-bold text-gray-900 mb-2">
          {{ $t('onboarding.verification.failed') }}
        </h2>
        <p class="text-red-600 mb-6">{{ error }}</p>
        <button
          @click="handleRetry"
          class="inline-flex items-center px-6 py-3 border border-transparent text-base font-medium rounded-lg text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
        >
          {{ $t('onboarding.verification.retry') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMagicLink } from '@/composables/useMagicLink'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const tenantStore = useTenantStore()

const { isVerifying, error: magicLinkError, verifyMagicLink } = useMagicLink()

const verified = ref(false)
const localError = ref<string | null>(null)

// Combine errors from magic link service and local validation
const error = computed(() => localError.value || magicLinkError.value)

const performVerification = async () => {
  const token = route.query.token as string

  if (!token) {
    localError.value = 'Missing verification token. Please use the link from your email.'
    return
  }

  try {
    const response = await verifyMagicLink(token)

    console.log('🔍 Magic link verification response:', {
      hasResponse: !!response,
      responseKeys: response ? Object.keys(response) : [],
      hasAccessToken: !!response?.accessToken,
      hasUser: !!response?.user,
      accessTokenPreview: response?.accessToken ? response.accessToken.substring(0, 20) + '...' : 'MISSING',
      userEmail: response?.user?.email || 'MISSING'
    })

    // Update auth store with tokens and user data
    if (response.accessToken && response.user) {
      // CRITICAL: Use initializeFromWizardSignup instead of $patch
      // This method updates both Pinia store and authApi sessionData,
      // AND sets isInitialized=true to prevent router guards from calling initialize()
      // which could clear the auth state when trying to fetch fresh user data
      authStore.initializeFromWizardSignup(
        response.user,
        response.accessToken,
        response.refreshToken,
        response.expiresIn
      )

      // Propagate tenant name from magic link response
      if (response.tenantName) {
        tenantStore.setTenantNameFromLogin(response.tenantName, response.user?.tenant_id || response.user?.tenantId)
      }

      // Wait for Vue's reactivity to process all updates
      await nextTick()

      // Verify authentication is set before showing success and navigating
      console.log('🔍 Auth state after magic link verification:', {
        isAuthenticated: authStore.isAuthenticated,
        hasUser: !!authStore.user,
        hasToken: !!authStore.accessToken,
        isInitialized: authStore.isInitialized
      })
    }

    verified.value = true

    // Redirect to dashboard after short delay to show success message
    setTimeout(() => {
      router.push({ name: 'dashboard' })
    }, 1500)
  } catch (err: any) {
    // Check if this is a new signup that needs to complete wizard
    // Use error code from backend (following MAAGI API pattern)
    const errorCode = err?.code || ''

    console.log('Magic link verification error:', {
      code: errorCode,
      message: err?.message,
      details: err?.details
    })

    // Check for signup_incomplete error code
    if (errorCode === 'signup_incomplete') {
      // Clear the error since this is expected for new signups
      localError.value = null

      // Store the token for the wizard to use
      sessionStorage.setItem('magic_link_token', token)
      sessionStorage.setItem('magic_link_email', route.query.email as string || '')

      // Immediately redirect to setup wizard
      verified.value = true
      router.push({ name: 'setup-wizard' })
      return
    }

    // Error is handled by composable for other cases
    console.error('Verification failed:', err)
  }
}

const handleRetry = () => {
  router.push({ name: 'signup-agency' })
}

onMounted(() => {
  performVerification()
})
</script>

<style scoped>
.magic-link-verification {
  min-height: 100vh;
}
</style>
