<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ t('auth.signInToAccount') }}
        </h2>
      </div>
      <form class="mt-8 space-y-6" @submit.prevent="handleSubmit">
        <div class="rounded-md shadow-sm -space-y-px">
          <div>
            <label for="email" class="sr-only">{{ t('auth.email') }}</label>
            <input
              id="email"
              v-model="form.email"
              name="email"
              type="email"
              required
              class="relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-t-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
              :placeholder="t('auth.email')"
              @input="clearError"
            />
          </div>
          <div>
            <label for="password" class="sr-only">{{ t('auth.password') }}</label>
            <input
              id="password"
              v-model="form.password"
              name="password"
              type="password"
              required
              class="relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-b-md focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 focus:z-10 sm:text-sm"
              :placeholder="t('auth.password')"
              @input="clearError"
            />
          </div>
        </div>

        <!-- Error Message -->
        <div v-if="errorMessage" class="rounded-md bg-red-50 p-4">
          <div class="flex">
            <div class="flex-shrink-0">
              <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
              </svg>
            </div>
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">
                {{ t('auth.loginFailed') }}
              </h3>
              <div class="mt-2 text-sm text-red-700">
                {{ errorMessage }}
              </div>
            </div>
            <div class="ml-auto pl-3">
              <div class="-mx-1.5 -my-1.5">
                <button
                  @click="clearError"
                  type="button"
                  class="inline-flex bg-red-50 rounded-md p-1.5 text-red-500 hover:bg-red-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-red-50 focus:ring-red-600"
                >
                  <span class="sr-only">Dismiss</span>
                  <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                    <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>

        <div>
          <button
            type="submit"
            :disabled="isLoading"
            class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
          >
            {{ isLoading ? t('auth.signingIn') : t('auth.signIn') }}
          </button>
        </div>

        <div class="text-center space-y-3">
          <p class="text-sm text-gray-600">
            Demo: demo@maagi.com / demo123
          </p>
          
          <div v-if="isSelfSignupEnabled" class="border-t border-gray-200 pt-4">
            <p class="text-sm text-gray-600">
              {{ t('auth.newToMAAGI') }}
              <router-link
                :to="{ name: 'signup-landing' }"
                class="font-medium text-indigo-600 hover:text-indigo-500 ml-1"
              >
                {{ t('auth.getStarted') }}
              </router-link>
            </p>
            <p class="text-xs text-gray-500 mt-2">
              {{ t('auth.joinAs') }}
            </p>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { isSelfSignupEnabled } from '@/router'
import { mapAuthError } from '@/features/auth/utils/authErrorMessage'

const router = useRouter()
const authStore = useAuthStore()
const { t } = useI18n()

const form = ref({
  email: '',
  password: ''
})

const isLoading = ref(false)
const errorMessage = ref('')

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

async function handleSubmit() {
  isLoading.value = true
  errorMessage.value = '' // Clear any previous errors
  
  try {
    // Demo authentication
    if (form.value.email === 'demo@maagi.com' && form.value.password === 'demo123') {
      const demoUser = {
        id: 'demo-user',
        email: 'demo@maagi.com',
        firstName: 'John',
        lastName: 'Doe',
        phone: '+1234567890',
        userType: 'owner' as const,
        status: 'active' as const,
        tenantId: 'demo-tenant',
        preferredLanguage: 'en',
        roles: [
          {
            id: 'owner-role',
            name: 'Property Owner',
            description: 'Can manage own properties',
            permissions: [
              {
                id: 'prop-read',
                name: 'Read Properties',
                resource: 'properties',
                action: 'read',
                scope: 'own'
              }
            ]
          }
        ],
        permissions: {
          properties: ['read', 'create', 'update', 'delete'],
          users: ['read'],
          reports: ['read']
        }
      }
      
      // Set demo credentials using the auth store method
      authStore.setDemoCredentials(demoUser, 'demo-token-123')

      // Navigate based on user's UI profile
      router.push(getRedirectRouteForProfile(authStore.uiProfile))
    } else {
      // Try actual login through auth store
      await authStore.login({
        email: form.value.email,
        password: form.value.password
      })

      // Navigate based on user's UI profile
      router.push(getRedirectRouteForProfile(authStore.uiProfile))
    }
  } catch (error: any) {
    console.error('Login error:', error)
    // Show proper error message to user
    errorMessage.value = mapAuthError(error, t) || t('auth.loginFailed')
  } finally {
    isLoading.value = false
  }
}

function clearError() {
  errorMessage.value = ''
}
</script>