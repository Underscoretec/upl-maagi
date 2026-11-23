<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <!-- Header -->
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ t('auth.resetPassword.title') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ t('auth.resetPassword.description') }}
        </p>
      </div>

      <!-- Validating State -->
      <div v-if="isValidating" class="card p-6">
        <div class="text-center py-8">
          <svg class="animate-spin h-12 w-12 mx-auto text-primary-600" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <p class="mt-4 text-sm text-gray-600">
            {{ t('auth.resetPassword.validating') }}
          </p>
        </div>
      </div>

      <!-- Invalid Token State -->
      <div v-else-if="!tokenValid" class="card p-6">
        <div class="text-center">
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-red-100">
            <XCircleIcon class="h-6 w-6 text-red-600" />
          </div>
          <h3 class="mt-4 text-lg font-medium text-gray-900">
            {{ t('auth.resetPassword.errors.invalidToken') }}
          </h3>
          <p class="mt-2 text-sm text-gray-600">
            {{ maskedEmail ? t('auth.resetPassword.errors.requestNewLink') : '' }}
          </p>

          <!-- Actions -->
          <div class="mt-6 space-y-3">
            <router-link
              :to="{ name: 'forgot-password' }"
              class="w-full inline-flex justify-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              {{ t('auth.resetPassword.errors.requestNewLink') }}
            </router-link>
            <router-link
              :to="{ name: 'login' }"
              class="w-full inline-flex justify-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              {{ t('auth.resetPassword.backToLogin') }}
            </router-link>
          </div>
        </div>
      </div>

      <!-- Success State -->
      <div v-else-if="resetSuccess" class="card p-6">
        <div class="text-center">
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-green-100">
            <CheckCircleIcon class="h-6 w-6 text-green-600" />
          </div>
          <h3 class="mt-4 text-lg font-medium text-gray-900">
            {{ t('auth.resetPassword.success.title') }}
          </h3>
          <p class="mt-2 text-sm text-gray-600">
            {{ t('auth.resetPassword.success.message') }}
          </p>

          <!-- Login button -->
          <router-link
            :to="{ name: 'login' }"
            class="mt-6 w-full inline-flex justify-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            {{ t('auth.resetPassword.success.loginButton') }}
          </router-link>
        </div>
      </div>

      <!-- Reset Form -->
      <div v-else class="card p-6">
        <!-- Show masked email if available -->
        <div v-if="maskedEmail" class="mb-4 text-center text-sm text-gray-600">
          {{ maskedEmail }}
        </div>

        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- New Password Input -->
          <div>
            <label for="new-password" class="block text-sm font-medium text-gray-700">
              {{ t('auth.resetPassword.newPasswordLabel') }}
            </label>
            <div class="mt-1">
              <input
                id="new-password"
                ref="passwordInput"
                v-model="newPassword"
                type="password"
                autocomplete="new-password"
                required
                :disabled="isLoading"
                class="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': passwordError }"
                :placeholder="t('auth.resetPassword.newPasswordPlaceholder')"
                @input="clearError"
              />
            </div>
            <p v-if="passwordError" class="mt-2 text-sm text-red-600">
              {{ passwordError }}
            </p>
            <p v-else class="mt-2 text-sm text-gray-500">
              {{ t('auth.resetPassword.passwordStrength.requirements') }}
            </p>
          </div>

          <!-- Confirm Password Input -->
          <div>
            <label for="confirm-password" class="block text-sm font-medium text-gray-700">
              {{ t('auth.resetPassword.confirmPasswordLabel') }}
            </label>
            <div class="mt-1">
              <input
                id="confirm-password"
                v-model="confirmPassword"
                type="password"
                autocomplete="new-password"
                required
                :disabled="isLoading"
                class="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': confirmPasswordError }"
                :placeholder="t('auth.resetPassword.confirmPasswordPlaceholder')"
                @input="clearError"
              />
            </div>
            <p v-if="confirmPasswordError" class="mt-2 text-sm text-red-600">
              {{ confirmPasswordError }}
            </p>
          </div>

          <!-- Error Message -->
          <div v-if="errorMessage" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <XCircleIcon class="h-5 w-5 text-red-400" />
              </div>
              <div class="ml-3">
                <p class="text-sm text-red-800">{{ errorMessage }}</p>
              </div>
            </div>
          </div>

          <!-- Submit Button -->
          <button
            type="submit"
            :disabled="isLoading || !newPassword || !confirmPassword"
            class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="isLoading" class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ t('auth.resetPassword.submitting') }}
            </span>
            <span v-else>
              {{ t('auth.resetPassword.submitButton') }}
            </span>
          </button>

          <!-- Back to login -->
          <div class="text-center">
            <router-link
              :to="{ name: 'login' }"
              class="text-sm font-medium text-primary-600 hover:text-primary-500"
            >
              {{ t('auth.resetPassword.backToLogin') }}
            </router-link>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { CheckCircleIcon, XCircleIcon } from '@heroicons/vue/24/outline'
import { authApi } from '@/services/authApi'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const resetToken = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const maskedEmail = ref('')
const isLoading = ref(false)
const isValidating = ref(true)
const tokenValid = ref(false)
const resetSuccess = ref(false)
const errorMessage = ref('')
const passwordError = ref('')
const confirmPasswordError = ref('')
const passwordInput = ref<HTMLInputElement | null>(null)

onMounted(async () => {
  // Get token from URL query parameter
  resetToken.value = (route.query.token as string) || ''

  if (!resetToken.value) {
    // No token provided, redirect to forgot password
    await router.push({ name: 'forgot-password' })
    return
  }

  // Validate the token
  await validateToken()
})

const validateToken = async () => {
  isValidating.value = true

  try {
    const result = await authApi.validateResetToken(resetToken.value)
    tokenValid.value = result.valid
    maskedEmail.value = result.masked_email || ''

    // Focus password input if token is valid
    if (tokenValid.value) {
      setTimeout(() => {
        passwordInput.value?.focus()
      }, 100)
    }
  } catch (error) {
    console.error('Token validation error:', error)
    tokenValid.value = false
  } finally {
    isValidating.value = false
  }
}

const clearError = () => {
  errorMessage.value = ''
  passwordError.value = ''
  confirmPasswordError.value = ''
}

const validateForm = (): boolean => {
  clearError()

  // Validate new password
  if (!newPassword.value) {
    passwordError.value = t('auth.resetPassword.errors.passwordRequired')
    return false
  }

  if (newPassword.value.length < 8) {
    passwordError.value = t('auth.resetPassword.errors.passwordTooShort')
    return false
  }

  // Validate confirm password
  if (!confirmPassword.value) {
    confirmPasswordError.value = t('auth.resetPassword.errors.confirmPasswordRequired')
    return false
  }

  if (newPassword.value !== confirmPassword.value) {
    confirmPasswordError.value = t('auth.resetPassword.errors.passwordMismatch')
    return false
  }

  return true
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  isLoading.value = true

  try {
    await authApi.resetPassword(resetToken.value, newPassword.value)
    resetSuccess.value = true
  } catch (error) {
    console.error('Reset password error:', error)
    errorMessage.value = (error as Error).message || t('auth.resetPassword.errors.resetFailed')
  } finally {
    isLoading.value = false
  }
}
</script>
