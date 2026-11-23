<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <!-- Header -->
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ t('auth.forgotPasswordPage.title') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ t('auth.forgotPasswordPage.description') }}
        </p>
      </div>

      <!-- Success State -->
      <div v-if="emailSent" class="card p-6">
        <div class="text-center">
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-green-100">
            <CheckCircleIcon class="h-6 w-6 text-green-600" />
          </div>
          <h3 class="mt-4 text-lg font-medium text-gray-900">
            {{ t('auth.forgotPasswordPage.success.title') }}
          </h3>
          <p class="mt-2 text-sm text-gray-600">
            {{ t('auth.forgotPasswordPage.success.message', { email: submittedEmail }) }}
          </p>

          <!-- Helpful tips -->
          <div class="mt-6 text-left bg-blue-50 border border-blue-200 rounded-md p-4">
            <h4 class="text-sm font-medium text-blue-900">
              {{ t('auth.forgotPasswordPage.success.noteTitle') }}
            </h4>
            <ul class="mt-2 text-sm text-blue-800 list-disc list-inside space-y-1">
              <li v-for="(item, index) in tm('auth.forgotPasswordPage.success.noteItems')" :key="index">
                {{ t(`auth.forgotPasswordPage.success.noteItems.${index}`) }}
              </li>
            </ul>
          </div>

          <!-- Resend button -->
          <button
            type="button"
            @click="resetForm"
            class="mt-6 w-full inline-flex justify-center items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            {{ t('auth.forgotPasswordPage.success.resendButton') }}
          </button>
        </div>

        <!-- Back to login -->
        <div class="mt-4 text-center">
          <router-link
            :to="{ name: 'login' }"
            class="text-sm font-medium text-primary-600 hover:text-primary-500"
          >
            {{ t('auth.forgotPasswordPage.backToLogin') }}
          </router-link>
        </div>
      </div>

      <!-- Form State -->
      <div v-else class="card p-6">
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- Email Input -->
          <div>
            <label for="email" class="block text-sm font-medium text-gray-700">
              {{ t('auth.forgotPasswordPage.emailLabel') }}
            </label>
            <div class="mt-1">
              <input
                id="email"
                ref="emailInput"
                v-model="email"
                type="email"
                autocomplete="email"
                required
                :disabled="isLoading"
                class="appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                :class="{ 'border-red-300': validationError }"
                :placeholder="t('auth.forgotPasswordPage.emailPlaceholder')"
                @input="clearError"
              />
            </div>
            <p v-if="validationError" class="mt-2 text-sm text-red-600">
              {{ validationError }}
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
            :disabled="isLoading || !email.trim()"
            class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="isLoading" class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ t('auth.forgotPasswordPage.sending') }}
            </span>
            <span v-else>
              {{ t('auth.forgotPasswordPage.sendButton') }}
            </span>
          </button>

          <!-- Back to login -->
          <div class="text-center">
            <router-link
              :to="{ name: 'login' }"
              class="text-sm font-medium text-primary-600 hover:text-primary-500"
            >
              {{ t('auth.forgotPasswordPage.backToLogin') }}
            </router-link>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckCircleIcon, XCircleIcon } from '@heroicons/vue/24/outline'
import { authApi } from '@/services/authApi'

const { t, tm } = useI18n()

const email = ref('')
const submittedEmail = ref('')
const isLoading = ref(false)
const emailSent = ref(false)
const errorMessage = ref('')
const validationError = ref('')
const emailInput = ref<HTMLInputElement | null>(null)

onMounted(() => {
  // Focus email input on mount
  emailInput.value?.focus()
})

const validateEmail = (email: string): boolean => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email)
}

const clearError = () => {
  errorMessage.value = ''
  validationError.value = ''
}

const handleSubmit = async () => {
  clearError()

  // Validate email
  if (!email.value.trim()) {
    validationError.value = t('auth.forgotPasswordPage.errors.emailRequired')
    return
  }

  if (!validateEmail(email.value)) {
    validationError.value = t('auth.forgotPasswordPage.errors.emailInvalid')
    return
  }

  isLoading.value = true

  try {
    await authApi.forgotPassword(email.value)
    submittedEmail.value = email.value
    emailSent.value = true
  } catch (error) {
    console.error('Forgot password error:', error)
    errorMessage.value = (error as Error).message || t('auth.forgotPasswordPage.errors.sendFailed')
  } finally {
    isLoading.value = false
  }
}

const resetForm = () => {
  emailSent.value = false
  email.value = ''
  submittedEmail.value = ''
  clearError()
  // Focus email input after reset
  setTimeout(() => {
    emailInput.value?.focus()
  }, 100)
}
</script>
