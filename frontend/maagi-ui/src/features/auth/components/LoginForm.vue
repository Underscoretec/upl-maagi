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
          {{ $t('auth.dontHaveAccount') }}
          <router-link
            :to="{ name: 'register' }"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            {{ $t('auth.signUp') }}
          </router-link>
        </p>
      </div>

      <form class="mt-8 space-y-6" @submit.prevent="handleSubmit">
        <div class="rounded-md shadow-sm -space-y-px">
          <div>
            <label for="email" class="sr-only">{{ $t('auth.email') }}</label>
            <input
              id="email"
              v-model="form.email"
              name="email"
              type="email"
              autocomplete="email"
              required
              class="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-t-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.email }"
              :placeholder="$t('auth.email')"
              :disabled="isLoading"
            />
            <div v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </div>
          </div>
          <div>
            <label for="password" class="sr-only">{{ $t('auth.password') }}</label>
            <input
              id="password"
              v-model="form.password"
              name="password"
              type="password"
              autocomplete="current-password"
              required
              class="appearance-none rounded-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-b-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.password }"
              :placeholder="$t('auth.password')"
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
            class="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span class="absolute left-0 inset-y-0 flex items-center pl-3">
              <LockClosedIcon
                class="h-5 w-5 text-primary-500 group-hover:text-primary-400"
                aria-hidden="true"
              />
            </span>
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
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { LockClosedIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import type { LoginCredentials } from '@/types/auth'
import { isSelfSignupEnabled } from '@/router'

const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()

const form = ref<LoginCredentials & { rememberMe: boolean }>({
  email: '',
  password: '',
  rememberMe: false
})

const errors = ref<Record<string, string>>({})
const authError = ref<string>('')
const isLoading = ref(false)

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

const isFormValid = computed(() => {
  return form.value.email.length > 0 && 
         form.value.password.length >= 6 &&
         Object.keys(errors.value).length === 0
})

const validateForm = () => {
  errors.value = {}
  
  // Email validation
  if (!form.value.email) {
    errors.value.email = t('validation.required', { field: t('auth.email') })
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.value.email)) {
    errors.value.email = t('validation.email')
  }
  
  // Password validation
  if (!form.value.password) {
    errors.value.password = t('validation.required', { field: t('auth.password') })
  } else if (form.value.password.length < 6) {
    errors.value.password = t('validation.minLength', { field: t('auth.password'), min: 6 })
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

    // Redirect based on user's UI profile
    const redirectRoute = getRedirectRouteForProfile(authStore.uiProfile)
    router.push(redirectRoute)
  } catch (error: any) {
    authError.value = error.message || t('auth.loginFailed')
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