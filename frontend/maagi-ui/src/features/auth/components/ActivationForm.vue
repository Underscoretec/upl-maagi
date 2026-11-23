<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ $t('auth.activation.title') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ $t('auth.activation.subtitle') }}
        </p>
      </div>

      <!-- Success State -->
      <div v-if="activationSuccess" class="rounded-md bg-green-50 p-4">
        <div class="flex">
          <CheckCircleIcon class="h-5 w-5 text-green-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-green-800">
              {{ $t('auth.activation.success.title') }}
            </h3>
            <div class="mt-2 text-sm text-green-700">
              <p>{{ $t('auth.activation.success.message') }}</p>
            </div>
            <div class="mt-4">
              <div class="-mx-2 -my-1.5 flex">
                <button
                  type="button"
                  @click="redirectToLogin"
                  class="bg-green-50 px-2 py-1.5 rounded-md text-sm font-medium text-green-800 hover:bg-green-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-green-50 focus:ring-green-600"
                >
                  {{ $t('auth.activation.success.loginButton') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Activation Form -->
      <form v-else class="mt-8 space-y-6" @submit.prevent="handleSubmit">
        <div class="rounded-md shadow-sm space-y-4">
          <div>
            <label for="email" class="block text-sm font-medium text-gray-700">
              {{ $t('auth.activation.form.email') }}
            </label>
            <input
              id="email"
              v-model="form.email"
              name="email"
              type="email"
              autocomplete="email"
              required
              class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.email }"
              :placeholder="$t('auth.activation.form.emailPlaceholder')"
              :disabled="isLoading"
            />
            <div v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </div>
          </div>

          <div>
            <label for="activationCode" class="block text-sm font-medium text-gray-700">
              {{ $t('auth.activation.form.code') }}
            </label>
            <input
              id="activationCode"
              v-model="form.activationCode"
              name="activationCode"
              type="text"
              autocomplete="off"
              required
              maxlength="9"
              class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm font-mono text-center text-lg tracking-widest uppercase"
              :class="{ 'border-red-300': errors.activationCode }"
              :placeholder="$t('auth.activation.form.codePlaceholder')"
              :disabled="isLoading"
              @input="formatActivationCode"
            />
            <div v-if="errors.activationCode" class="mt-1 text-sm text-red-600">
              {{ errors.activationCode }}
            </div>
            <p class="mt-2 text-sm text-gray-500">
              {{ $t('auth.activation.form.codeHint') }}
            </p>
          </div>

          <div>
            <label for="password" class="block text-sm font-medium text-gray-700">
              {{ $t('auth.activation.form.password') }}
            </label>
            <input
              id="password"
              v-model="form.password"
              name="password"
              type="password"
              autocomplete="new-password"
              required
              class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.password }"
              :placeholder="$t('auth.activation.form.passwordPlaceholder')"
              :disabled="isLoading"
            />
            <div v-if="errors.password" class="mt-1 text-sm text-red-600">
              {{ errors.password }}
            </div>
          </div>

          <div>
            <label for="confirmPassword" class="block text-sm font-medium text-gray-700">
              {{ $t('auth.activation.form.confirmPassword') }}
            </label>
            <input
              id="confirmPassword"
              v-model="form.confirmPassword"
              name="confirmPassword"
              type="password"
              autocomplete="new-password"
              required
              class="mt-1 appearance-none relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 rounded-md focus:outline-none focus:ring-primary-500 focus:border-primary-500 focus:z-10 sm:text-sm"
              :class="{ 'border-red-300': errors.confirmPassword }"
              :placeholder="$t('auth.activation.form.confirmPasswordPlaceholder')"
              :disabled="isLoading"
            />
            <div v-if="errors.confirmPassword" class="mt-1 text-sm text-red-600">
              {{ errors.confirmPassword }}
            </div>
          </div>
        </div>

        <div v-if="activationError" class="rounded-md bg-red-50 p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
            <div class="ml-3">
              <p class="text-sm text-red-800">{{ activationError }}</p>
              <div v-if="shouldShowResendOption" class="mt-2">
                <button
                  type="button"
                  @click="resendActivationCode"
                  :disabled="resendLoading"
                  class="text-sm font-medium text-red-800 hover:text-red-600 focus:outline-none focus:underline"
                >
                  {{ resendLoading ? $t('auth.activation.resending') : $t('auth.activation.resendCode') }}
                </button>
              </div>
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
              <KeyIcon class="h-5 w-5 text-primary-500 group-hover:text-primary-400" />
            </span>
            <Spinner v-if="isLoading" class="mr-2" />
            {{ isLoading ? $t('auth.activation.activating') : $t('auth.activation.form.submitButton') }}
          </button>
        </div>

        <div class="text-center">
          <router-link
            :to="{ name: 'login' }"
            class="font-medium text-primary-600 hover:text-primary-500 text-sm"
          >
            {{ $t('auth.activation.backToLogin') }}
          </router-link>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ExclamationTriangleIcon, CheckCircleIcon, KeyIcon } from '@heroicons/vue/24/outline'
import Spinner from '@/shared/components/Spinner.vue'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()

interface ActivationForm {
  email: string
  activationCode: string
  password: string
  confirmPassword: string
}

const form = reactive<ActivationForm>({
  email: '',
  activationCode: '',
  password: '',
  confirmPassword: ''
})

const errors = reactive({
  email: '',
  activationCode: '',
  password: '',
  confirmPassword: ''
})

const isLoading = ref(false)
const resendLoading = ref(false)
const activationError = ref('')
const activationSuccess = ref(false)
const shouldShowResendOption = ref(false)

const isFormValid = computed(() => {
  return form.email &&
         form.activationCode &&
         form.password &&
         form.confirmPassword &&
         form.password === form.confirmPassword &&
         form.password.length >= 6 &&
         form.activationCode.replace('-', '').length === 8
})

// Extract email and code from URL parameters if provided
onMounted(() => {
  if (route.query.email) {
    form.email = route.query.email as string
  }
  if (route.query.code) {
    form.activationCode = formatCode(route.query.code as string)
  }
})

function formatCode(code: string): string {
  // Remove any existing formatting and convert to uppercase
  const cleanCode = code.replace(/[^A-Z0-9]/g, '').toUpperCase()

  // Format as XXXX-XXXX
  if (cleanCode.length <= 4) {
    return cleanCode
  } else if (cleanCode.length <= 8) {
    return `${cleanCode.slice(0, 4)}-${cleanCode.slice(4)}`
  }

  return cleanCode.slice(0, 8) // Limit to 8 characters
}

function formatActivationCode(event: Event) {
  const input = event.target as HTMLInputElement
  const formatted = formatCode(input.value)
  form.activationCode = formatted
}

function validateForm(): boolean {
  // Reset errors
  Object.keys(errors).forEach(key => {
    errors[key as keyof typeof errors] = ''
  })

  let isValid = true

  // Email validation
  if (!form.email) {
    errors.email = t('auth.activation.errors.emailRequired')
    isValid = false
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errors.email = t('auth.activation.errors.emailInvalid')
    isValid = false
  }

  // Activation code validation
  const cleanCode = form.activationCode.replace('-', '')
  if (!form.activationCode) {
    errors.activationCode = t('auth.activation.errors.codeRequired')
    isValid = false
  } else if (cleanCode.length !== 8) {
    errors.activationCode = t('auth.activation.errors.codeInvalid')
    isValid = false
  }

  // Password validation
  if (!form.password) {
    errors.password = t('auth.activation.errors.passwordRequired')
    isValid = false
  } else if (form.password.length < 6) {
    errors.password = t('auth.activation.errors.passwordTooShort')
    isValid = false
  }

  // Confirm password validation
  if (!form.confirmPassword) {
    errors.confirmPassword = t('auth.activation.errors.confirmPasswordRequired')
    isValid = false
  } else if (form.password !== form.confirmPassword) {
    errors.confirmPassword = t('auth.activation.errors.passwordMismatch')
    isValid = false
  }

  return isValid
}

async function handleSubmit() {
  if (!validateForm()) {
    return
  }

  isLoading.value = true
  activationError.value = ''
  shouldShowResendOption.value = false

  try {
    // Call activation API
    const response = await fetch('/api/v1/auth/activate', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        email: form.email,
        activation_code: form.activationCode.replace('-', ''),
        password: form.password
      })
    })

    if (!response.ok) {
      const errorData = await response.json()
      throw new Error(errorData.message || t('auth.activation.errors.activationFailed'))
    }

    // Success!
    activationSuccess.value = true
  } catch (error: any) {
    console.error('Activation failed:', error)
    activationError.value = error.message || t('auth.activation.errors.activationFailed')

    // Show resend option for certain error types
    if (error.message && (
      error.message.includes('expired') ||
      error.message.includes('invalid') ||
      error.message.includes('not found')
    )) {
      shouldShowResendOption.value = true
    }
  } finally {
    isLoading.value = false
  }
}

async function resendActivationCode() {
  if (!form.email) {
    activationError.value = t('auth.activation.errors.emailRequired')
    return
  }

  resendLoading.value = true

  try {
    const response = await fetch('/api/v1/auth/resend-activation', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        email: form.email
      })
    })

    if (!response.ok) {
      const errorData = await response.json()
      throw new Error(errorData.message || t('auth.activation.errors.resendFailed'))
    }

    // Success
    activationError.value = ''
    shouldShowResendOption.value = false

    // Show success message temporarily
    const originalError = activationError.value
    activationError.value = t('auth.activation.resendSuccess')
    setTimeout(() => {
      activationError.value = originalError
    }, 5000)
  } catch (error: any) {
    console.error('Resend activation failed:', error)
    activationError.value = error.message || t('auth.activation.errors.resendFailed')
  } finally {
    resendLoading.value = false
  }
}

function redirectToLogin() {
  router.push({ name: 'login' })
}
</script>