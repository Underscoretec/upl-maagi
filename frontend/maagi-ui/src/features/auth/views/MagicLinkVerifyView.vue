<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isVerifying" class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        <h2 class="mt-6 text-center text-2xl font-bold text-gray-900">
          {{ $t('auth.magicLink.verifying') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ $t('auth.magicLink.verifyingMessage') }}
        </p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="text-center">
        <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-red-100">
          <svg class="h-6 w-6 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </div>
        <h2 class="mt-6 text-center text-2xl font-bold text-gray-900">
          {{ $t('auth.magicLink.verifyError') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ error }}
        </p>
        <div class="mt-6">
          <router-link
            :to="{ name: 'login' }"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            {{ $t('auth.magicLink.backToLogin') }}
          </router-link>
        </div>
      </div>

      <!-- Success State (should redirect automatically) -->
      <div v-else-if="isSuccess" class="text-center">
        <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-green-100">
          <svg class="h-6 w-6 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
          </svg>
        </div>
        <h2 class="mt-6 text-center text-2xl font-bold text-gray-900">
          {{ $t('auth.magicLink.verifySuccess') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ $t('auth.magicLink.redirecting') }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'
import { authApi } from '@/services/authApi'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const tenantStore = useTenantStore()

const isVerifying = ref(true)
const isSuccess = ref(false)
const error = ref<string>('')

onMounted(async () => {
  // Get token from query parameter
  const token = route.query.token as string

  if (!token) {
    error.value = 'No verification token provided'
    isVerifying.value = false
    return
  }

  try {
    // Verify the magic link token
    const loginResponse = await authApi.verifyMagicLink(token)

    // Update auth store with user data
    authStore.setUser(loginResponse.user)
    authStore.setAuthenticated(true)

    // Propagate tenant name from magic link response
    if (loginResponse.tenantName) {
      tenantStore.setTenantNameFromLogin(loginResponse.tenantName, loginResponse.user?.tenantId)
    }

    // Mark success
    isSuccess.value = true
    isVerifying.value = false

    // Redirect to onboarding wizard after a brief delay
    setTimeout(() => {
      router.push({ name: 'setup-wizard' })
    }, 1500)
  } catch (err: any) {
    // Debug: Log full error structure to understand what backend returns
    console.log('Magic link verification error - FULL DEBUG:', {
      error: err,
      errorType: err?.constructor?.name,
      errorCode: err?.code,
      errorStatus: err?.status,
      errorMessage: err?.message,
      errorDetails: err?.details,
      allKeys: Object.keys(err || {})
    })

    // Check for incomplete signup - backend returns 401 with specific message
    // Since backend doesn't return error codes yet, check status + message pattern
    const is401 = err?.status === 401
    const messageIndicatesIncompleteSignup = err?.message?.toLowerCase().includes('signup wizard') ||
                                             err?.message?.toLowerCase().includes('complete the agency')

    if (is401 && messageIndicatesIncompleteSignup) {
      console.log('✓ Detected incomplete signup - redirecting to wizard')

      // Store the token and email for the wizard to use
      sessionStorage.setItem('magic_link_token', token)
      sessionStorage.setItem('magic_link_email', route.query.email as string || '')

      // Mark as success and redirect to setup wizard immediately
      isSuccess.value = true
      isVerifying.value = false
      router.push({ name: 'setup-wizard' })
      return
    }

    // Show error for other cases (expired token, invalid token, etc.)
    console.error('Magic link verification failed:', err)
    error.value = err.message || 'Invalid or expired magic link. Please request a new one.'
    isVerifying.value = false
  }
})
</script>
