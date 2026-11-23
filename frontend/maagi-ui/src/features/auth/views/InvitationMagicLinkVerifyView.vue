<template>
  <div class="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
    <div class="sm:mx-auto sm:w-full sm:max-w-md">
      <!-- MAAGI Logo -->
      <div class="flex justify-center">
        <div class="text-4xl font-bold text-primary-600">MAAGI</div>
      </div>
    </div>

    <div class="mt-8 sm:mx-auto sm:w-full sm:max-w-md">
      <div class="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
        <!-- Loading State - Verifying Magic Link -->
        <div v-if="isVerifying" class="text-center">
          <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mb-4"></div>
          <p class="text-gray-600">{{ t('team.invitations.accept.magicLink.verifying') }}</p>
        </div>

        <!-- Accepting State -->
        <div v-else-if="isAccepting" class="text-center">
          <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-green-600 mb-4"></div>
          <p class="text-gray-600">{{ t('team.invitations.accept.magicLink.accepting') }}</p>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="space-y-6">
          <div class="text-center">
            <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-red-100 mb-4">
              <svg
                class="h-6 w-6 text-red-600"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
                />
              </svg>
            </div>
            <h2 class="text-2xl font-bold text-gray-900 mb-2">
              {{ t('team.invitations.accept.magicLink.error') }}
            </h2>
            <p class="text-gray-600 mb-6">
              {{ error }}
            </p>
          </div>

          <div class="bg-blue-50 border border-blue-200 rounded-md p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <svg
                  class="h-5 w-5 text-blue-400"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path
                    fill-rule="evenodd"
                    d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z"
                    clip-rule="evenodd"
                  />
                </svg>
              </div>
              <div class="ml-3">
                <p class="text-sm text-blue-700">
                  {{ t('team.invitations.accept.magicLink.tryAgain') }}
                </p>
              </div>
            </div>
          </div>

          <div class="text-center">
            <a
              href="/login"
              class="text-primary-600 hover:text-primary-500 font-medium"
            >
              {{ t('team.invitations.accept.magicLink.backToLogin') }}
            </a>
          </div>
        </div>

        <!-- Success State -->
        <div v-else-if="success" class="text-center space-y-4">
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-green-100 mb-4">
            <svg
              class="h-6 w-6 text-green-600"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              />
            </svg>
          </div>
          <h2 class="text-2xl font-bold text-gray-900">
            {{ t('team.invitations.accept.success.title') }}
          </h2>
          <p class="text-gray-600">
            {{ t('team.invitations.accept.success.redirecting') }}
          </p>
        </div>

        <!-- No Context Error -->
        <div v-else-if="noContext" class="space-y-6">
          <div class="text-center">
            <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-yellow-100 mb-4">
              <svg
                class="h-6 w-6 text-yellow-600"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
                />
              </svg>
            </div>
            <h2 class="text-2xl font-bold text-gray-900 mb-2">
              {{ t('team.invitations.accept.magicLink.noContext') }}
            </h2>
            <p class="text-gray-600 mb-6">
              {{ t('team.invitations.accept.magicLink.noContextDescription') }}
            </p>
          </div>

          <div class="text-center">
            <a
              href="/login"
              class="text-primary-600 hover:text-primary-500 font-medium"
            >
              {{ t('team.invitations.accept.magicLink.backToLogin') }}
            </a>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useInvitationAcceptance } from '@/composables/useInvitationAcceptance'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()

const {
  isAccepting,
  acceptError,
  acceptWithMagicLink,
  getStoredInvitationContext,
  clearStoredInvitationContext
} = useInvitationAcceptance()

const isVerifying = ref(true)
const error = ref<string | null>(null)
const success = ref(false)
const noContext = ref(false)

onMounted(async () => {
  // Get magic link token from URL
  const magicLinkToken = route.query.token as string

  if (!magicLinkToken) {
    error.value = t('team.invitations.accept.magicLink.noToken')
    isVerifying.value = false
    return
  }

  // Get stored invitation context
  const context = getStoredInvitationContext()

  if (!context) {
    noContext.value = true
    isVerifying.value = false
    return
  }

  isVerifying.value = false

  // Accept the invitation with the magic link token
  const response = await acceptWithMagicLink(
    context.token,
    magicLinkToken,
    context.firstName,
    context.lastName
  )

  if (response) {
    // Clear stored context
    clearStoredInvitationContext()

    // Update auth store
    authStore.initializeFromWizardSignup(
      response.user,
      response.accessToken,
      response.refreshToken,
      response.expiresIn
    )

    success.value = true

    // Redirect based on UI profile
    const userUIProfile = authStore.uiProfile
    let redirectRoute = { name: 'dashboard' }

    switch (userUIProfile) {
      case 'OWNER_PORTAL':
        redirectRoute = { name: 'owner-portal-home' }
        break
      case 'ADMIN_DASHBOARD':
        redirectRoute = { name: 'system-overview' }
        break
      case 'AGENCY_DASHBOARD':
        redirectRoute = { name: 'agency-overview' }
        break
      case 'PROPERTY_DASHBOARD':
        redirectRoute = { name: 'property-overview' }
        break
      case 'FINANCIAL_DASHBOARD':
        redirectRoute = { name: 'financial-dashboard' }
        break
      case 'VENDOR_PORTAL':
        redirectRoute = { name: 'dashboard' }
        break
      case 'RENTER_PORTAL':
        redirectRoute = { name: 'renter-dashboard' }
        break
    }

    // Short delay to show success message
    setTimeout(() => {
      router.push(redirectRoute)
    }, 1500)
  } else {
    error.value = acceptError.value || t('team.invitations.accept.magicLink.acceptFailed')
  }
})
</script>
