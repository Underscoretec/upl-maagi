<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md mx-auto">
      <!-- Header -->
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">{{ $t('tenants.activation.title') }}</h1>
        <p class="text-sm text-gray-600">{{ $t('tenants.activation.subtitle') }}</p>
      </div>

      <!-- Main Card -->
      <div class="bg-white rounded-lg shadow-xl p-6 sm:p-8">
        <!-- Step 1: Activation Code Entry -->
        <div v-show="currentStep === 1" class="space-y-6">
          <div class="text-center mb-6">
            <div class="w-16 h-16 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
              <LockClosedIcon class="w-8 h-8 text-blue-600" />
            </div>
            <h2 class="text-xl font-bold text-gray-900 mb-2">{{ $t('tenants.activation.step1.heading') }}</h2>
            <p class="text-sm text-gray-600">
              {{ $t('tenants.activation.step1.description') }}
            </p>
          </div>

          <!-- Info Box -->
          <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div class="flex items-start">
              <svg class="w-5 h-5 text-blue-600 mt-0.5 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd"/>
              </svg>
              <p class="text-sm text-blue-700">
                {{ $t('tenants.activation.step1.infoBox') }}
              </p>
            </div>
          </div>

          <!-- Activation Code Input -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('tenants.activation.step1.codeLabel') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="activationCode"
              type="text"
              maxlength="9"
              class="w-full px-4 py-3 border rounded-lg text-center text-lg font-mono tracking-widest uppercase focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.activationCode ? 'border-red-500' : 'border-gray-300'"
              :placeholder="$t('tenants.activation.step1.codePlaceholder')"
              @input="formatActivationCode"
              @blur="validateActivationCode"
            />
            <p v-if="errors.activationCode" class="mt-2 text-sm text-red-600 flex items-center">
              <ExclamationCircleIcon class="w-4 h-4 mr-1" />
              {{ errors.activationCode }}
            </p>
            <p v-else class="mt-2 text-xs text-gray-500 text-center">
              {{ $t('tenants.activation.step1.codeFormatHint') }}
            </p>
          </div>

          <!-- Verify Code Button -->
          <button
            type="button"
            class="w-full px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium disabled:bg-gray-400 disabled:cursor-not-allowed flex items-center justify-center gap-2"
            :disabled="isVerifying || !isCodeValid"
            @click="verifyActivationCode"
          >
            <span v-if="isVerifying" class="inline-block w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            <span>{{ isVerifying ? $t('tenants.activation.step1.verifying') : $t('tenants.activation.step1.verifyButton') }}</span>
          </button>

          <!-- Resend Code Link -->
          <div class="text-center">
            <button
              type="button"
              class="text-sm text-blue-600 hover:text-blue-700 font-medium"
              @click="resendActivationCode"
            >
              {{ $t('tenants.activation.step1.resendPrompt') }}
            </button>
          </div>
        </div>

        <!-- Step 2: Password Setup -->
        <div v-show="currentStep === 2" class="space-y-6">
          <div class="text-center mb-6">
            <div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
              <CheckCircleIcon class="w-8 h-8 text-green-600" />
            </div>
            <h2 class="text-xl font-bold text-gray-900 mb-2">{{ $t('tenants.activation.step2.heading') }}</h2>
            <p class="text-sm text-gray-600">
              {{ $t('tenants.activation.step2.description') }}
            </p>
          </div>

          <!-- First Name -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('tenants.activation.step2.firstName') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.firstName"
              type="text"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.firstName ? 'border-red-500' : 'border-gray-300'"
              :placeholder="$t('tenants.activation.step2.firstNamePlaceholder')"
              @blur="validateField('firstName')"
            />
            <p v-if="errors.firstName" class="mt-1 text-sm text-red-600">
              {{ errors.firstName }}
            </p>
          </div>

          <!-- Last Name -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('tenants.activation.step2.lastName') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.lastName"
              type="text"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.lastName ? 'border-red-500' : 'border-gray-300'"
              :placeholder="$t('tenants.activation.step2.lastNamePlaceholder')"
              @blur="validateField('lastName')"
            />
            <p v-if="errors.lastName" class="mt-1 text-sm text-red-600">
              {{ errors.lastName }}
            </p>
          </div>

          <!-- Password -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('tenants.activation.step2.password') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.password"
              type="password"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.password ? 'border-red-500' : 'border-gray-300'"
              :placeholder="$t('tenants.activation.step2.passwordPlaceholder')"
              @input="updatePasswordStrength"
              @blur="validateField('password')"
            />
            <p v-if="errors.password" class="mt-1 text-sm text-red-600">
              {{ errors.password }}
            </p>

            <!-- Password Strength Indicator -->
            <div v-if="formData.password" class="mt-2">
              <div class="flex items-center justify-between mb-1">
                <span class="text-xs font-medium text-gray-600">{{ $t('tenants.activation.step2.passwordStrengthLabel') }}</span>
                <span
                  class="text-xs font-semibold"
                  :class="passwordStrengthColor"
                >
                  {{ passwordStrengthLabel }}
                </span>
              </div>
              <div class="w-full bg-gray-200 rounded-full h-2">
                <div
                  class="h-2 rounded-full transition-all duration-300"
                  :class="passwordStrengthColor"
                  :style="{ width: `${passwordStrength * 20}%` }"
                ></div>
              </div>
            </div>

            <!-- Password Requirements -->
            <div class="mt-3 space-y-1">
              <p class="text-xs font-medium text-gray-600 mb-1">{{ $t('tenants.activation.step2.requirementsTitle') }}</p>
              <div class="space-y-1">
                <div class="flex items-center text-xs">
                  <CheckIcon
                    v-if="passwordRequirements.minLength"
                    class="w-4 h-4 text-green-500 mr-1"
                  />
                  <ExclamationCircleIcon
                    v-else
                    class="w-4 h-4 text-gray-400 mr-1"
                  />
                  <span :class="passwordRequirements.minLength ? 'text-green-600' : 'text-gray-500'">
                    {{ $t('tenants.activation.step2.requirements.minLength') }}
                  </span>
                </div>
                <div class="flex items-center text-xs">
                  <CheckIcon
                    v-if="passwordRequirements.hasUpperCase"
                    class="w-4 h-4 text-green-500 mr-1"
                  />
                  <ExclamationCircleIcon
                    v-else
                    class="w-4 h-4 text-gray-400 mr-1"
                  />
                  <span :class="passwordRequirements.hasUpperCase ? 'text-green-600' : 'text-gray-500'">
                    {{ $t('tenants.activation.step2.requirements.upperCase') }}
                  </span>
                </div>
                <div class="flex items-center text-xs">
                  <CheckIcon
                    v-if="passwordRequirements.hasLowerCase"
                    class="w-4 h-4 text-green-500 mr-1"
                  />
                  <ExclamationCircleIcon
                    v-else
                    class="w-4 h-4 text-gray-400 mr-1"
                  />
                  <span :class="passwordRequirements.hasLowerCase ? 'text-green-600' : 'text-gray-500'">
                    {{ $t('tenants.activation.step2.requirements.lowerCase') }}
                  </span>
                </div>
                <div class="flex items-center text-xs">
                  <CheckIcon
                    v-if="passwordRequirements.hasNumber"
                    class="w-4 h-4 text-green-500 mr-1"
                  />
                  <ExclamationCircleIcon
                    v-else
                    class="w-4 h-4 text-gray-400 mr-1"
                  />
                  <span :class="passwordRequirements.hasNumber ? 'text-green-600' : 'text-gray-500'">
                    {{ $t('tenants.activation.step2.requirements.number') }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Confirm Password -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('tenants.activation.step2.confirmPassword') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.confirmPassword"
              type="password"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              :class="errors.confirmPassword ? 'border-red-500' : 'border-gray-300'"
              :placeholder="$t('tenants.activation.step2.confirmPasswordPlaceholder')"
              @blur="validateField('confirmPassword')"
            />
            <p v-if="errors.confirmPassword" class="mt-1 text-sm text-red-600">
              {{ errors.confirmPassword }}
            </p>
            <p v-else-if="formData.confirmPassword && formData.password === formData.confirmPassword" class="mt-1 text-sm text-green-600 flex items-center">
              <CheckIcon class="w-4 h-4 mr-1" />
              {{ $t('tenants.activation.step2.passwordsMatch') }}
            </p>
          </div>

          <!-- Complete Activation Button -->
          <button
            type="button"
            class="w-full px-6 py-3 bg-green-600 text-white rounded-lg hover:bg-green-700 transition-colors font-medium disabled:bg-gray-400 disabled:cursor-not-allowed flex items-center justify-center gap-2"
            :disabled="isActivating || !isFormValid"
            @click="completeActivation"
          >
            <span v-if="isActivating" class="inline-block w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
            <span>{{ isActivating ? $t('tenants.activation.step2.activating') : $t('tenants.activation.step2.submitButton') }}</span>
          </button>
        </div>

        <!-- Success State -->
        <div v-if="activationSuccess" class="text-center space-y-6">
          <div class="w-20 h-20 bg-green-100 rounded-full flex items-center justify-center mx-auto">
            <CheckCircleIcon class="w-12 h-12 text-green-600" />
          </div>
          <div>
            <h2 class="text-2xl font-bold text-gray-900 mb-2">{{ $t('tenants.activation.success.heading') }}</h2>
            <p class="text-gray-600 mb-6">
              {{ $t('tenants.activation.success.message', { name: formData.firstName }) }}
            </p>
          </div>
          <div class="bg-green-50 border border-green-200 rounded-lg p-4 text-left">
            <h4 class="font-semibold text-gray-900 mb-2">{{ $t('tenants.activation.success.whatsNext') }}</h4>
            <ul class="space-y-2 text-sm text-gray-700">
              <li class="flex items-start">
                <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0 mt-0.5" />
                <span>{{ $t('tenants.activation.success.next1') }}</span>
              </li>
              <li class="flex items-start">
                <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0 mt-0.5" />
                <span>{{ $t('tenants.activation.success.next2') }}</span>
              </li>
              <li class="flex items-start">
                <CheckIcon class="w-5 h-5 text-green-500 mr-2 flex-shrink-0 mt-0.5" />
                <span>{{ $t('tenants.activation.success.next3') }}</span>
              </li>
            </ul>
          </div>
          <button
            type="button"
            class="w-full px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
            @click="goToLogin"
          >
            {{ $t('tenants.activation.success.goToLogin') }}
          </button>
        </div>

        <!-- Error Display -->
        <div v-if="activationError && !activationSuccess" class="mt-6">
          <div class="bg-red-50 border border-red-200 rounded-lg p-4">
            <div class="flex items-start">
              <ExclamationCircleIcon class="w-5 h-5 text-red-600 mr-3 flex-shrink-0 mt-0.5" />
              <div class="flex-1">
                <h4 class="text-sm font-semibold text-red-900 mb-1">{{ $t('tenants.activation.error.title') }}</h4>
                <p class="text-sm text-red-700">{{ activationError }}</p>
              </div>
            </div>
            <button
              type="button"
              class="mt-3 w-full px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition-colors text-sm font-medium"
              @click="resetError"
            >
              {{ $t('tenants.activation.error.tryAgain') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="mt-6 text-center">
        <p class="text-sm text-gray-600">
          {{ $t('tenants.activation.footer.needHelp') }}
          <a href="#" class="text-blue-600 hover:text-blue-700 font-medium">{{ $t('tenants.activation.footer.contactSupport') }}</a>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { CheckIcon, CheckCircleIcon, ExclamationCircleIcon, LockClosedIcon } from '@heroicons/vue/24/solid'

const notify = useToast()

const { t } = useI18n()

// TypeScript Interface
interface ActivationData {
  activationCode: string
  firstName: string
  lastName: string
  password: string
  confirmPassword: string
}

// Form Data
const formData = ref<ActivationData>({
  activationCode: '',
  firstName: '',
  lastName: '',
  password: '',
  confirmPassword: ''
})

// State Management
const currentStep = ref(1) // 1 = Code Entry, 2 = Password Setup
const activationCode = ref('')
const isVerifying = ref(false)
const isActivating = ref(false)
const activationSuccess = ref(false)
const activationError = ref('')

// Error State
const errors = ref<Partial<Record<keyof ActivationData, string>>>({})

// Password Strength State
const passwordStrength = ref(0) // 0-5
const passwordRequirements = ref({
  minLength: false,
  hasUpperCase: false,
  hasLowerCase: false,
  hasNumber: false
})

// Activation Code Validation
const isCodeValid = computed(() => {
  const codePattern = /^[A-Z0-9]{4}-[A-Z0-9]{4}$/
  return codePattern.test(activationCode.value)
})

// Form Validation
const isFormValid = computed(() => {
  return (
    formData.value.firstName.trim() !== '' &&
    formData.value.lastName.trim() !== '' &&
    formData.value.password.length >= 8 &&
    formData.value.password === formData.value.confirmPassword &&
    passwordStrength.value >= 3 // Require at least medium strength
  )
})

// Password Strength Calculation
const passwordStrengthLabel = computed(() => {
  const labels = [
    t('tenants.activation.step2.passwordStrength.veryWeak'),
    t('tenants.activation.step2.passwordStrength.weak'),
    t('tenants.activation.step2.passwordStrength.fair'),
    t('tenants.activation.step2.passwordStrength.good'),
    t('tenants.activation.step2.passwordStrength.strong')
  ]
  return labels[Math.max(0, passwordStrength.value - 1)] || t('tenants.activation.step2.passwordStrength.veryWeak')
})

const passwordStrengthColor = computed(() => {
  const colors = ['bg-red-500 text-red-700', 'bg-orange-500 text-orange-700', 'bg-yellow-500 text-yellow-700', 'bg-blue-500 text-blue-700', 'bg-green-500 text-green-700']
  return colors[Math.max(0, passwordStrength.value - 1)] || 'bg-gray-500 text-gray-700'
})

// Format Activation Code
const formatActivationCode = (event: Event) => {
  const input = event.target as HTMLInputElement
  let value = input.value.toUpperCase().replace(/[^A-Z0-9]/g, '')

  if (value.length > 4) {
    value = value.slice(0, 4) + '-' + value.slice(4, 8)
  }

  activationCode.value = value
  input.value = value

  // Clear error when user starts typing
  if (errors.value.activationCode) {
    errors.value.activationCode = ''
  }
}

// Validate Activation Code
const validateActivationCode = () => {
  errors.value.activationCode = ''

  if (!activationCode.value) {
    errors.value.activationCode = t('tenants.activation.step1.errors.required')
    return false
  }

  if (!isCodeValid.value) {
    errors.value.activationCode = t('tenants.activation.step1.errors.invalidFormat')
    return false
  }

  return true
}

// Verify Activation Code
const verifyActivationCode = async () => {
  if (!validateActivationCode()) {
    return
  }

  isVerifying.value = true
  activationError.value = ''

  try {
    // Mock API call with 2-second delay
    await new Promise<void>((resolve, reject) => {
      setTimeout(() => {
        // Accept any valid format code or specific test code
        if (isCodeValid.value) {
          resolve()
        } else {
          reject(new Error(t('tenants.activation.step1.errors.invalidOrExpired')))
        }
      }, 2000)
    })

    // Success - move to password setup step
    formData.value.activationCode = activationCode.value
    currentStep.value = 2
  } catch (error) {
    activationError.value = error instanceof Error ? error.message : t('tenants.activation.step1.errors.verifyFailedDefault')
  } finally {
    isVerifying.value = false
  }
}

// Resend Activation Code
const resendActivationCode = () => {
  activationError.value = ''
  // Mock resend action
  notify.info(t('tenants.activation.step1.resendConfirmation'))
}

// Update Password Strength
const updatePasswordStrength = () => {
  const password = formData.value.password

  // Check requirements
  passwordRequirements.value = {
    minLength: password.length >= 8,
    hasUpperCase: /[A-Z]/.test(password),
    hasLowerCase: /[a-z]/.test(password),
    hasNumber: /[0-9]/.test(password)
  }

  // Calculate strength (0-5)
  let strength = 0

  if (password.length >= 8) strength++
  if (password.length >= 12) strength++
  if (passwordRequirements.value.hasUpperCase) strength++
  if (passwordRequirements.value.hasLowerCase) strength++
  if (passwordRequirements.value.hasNumber) strength++

  passwordStrength.value = strength

  // Clear error when user starts typing
  if (errors.value.password) {
    errors.value.password = ''
  }
}

// Field Validation
const validateField = (field: keyof ActivationData) => {
  errors.value[field] = ''

  switch (field) {
    case 'firstName':
      if (!formData.value.firstName.trim()) {
        errors.value[field] = t('tenants.activation.step2.errors.firstNameRequired')
      }
      break
    case 'lastName':
      if (!formData.value.lastName.trim()) {
        errors.value[field] = t('tenants.activation.step2.errors.lastNameRequired')
      }
      break
    case 'password':
      if (!formData.value.password) {
        errors.value[field] = t('tenants.activation.step2.errors.passwordRequired')
      } else if (formData.value.password.length < 8) {
        errors.value[field] = t('tenants.activation.step2.errors.passwordTooShort')
      } else if (passwordStrength.value < 3) {
        errors.value[field] = t('tenants.activation.step2.errors.passwordTooWeak')
      }
      break
    case 'confirmPassword':
      if (!formData.value.confirmPassword) {
        errors.value[field] = t('tenants.activation.step2.errors.confirmPasswordRequired')
      } else if (formData.value.password !== formData.value.confirmPassword) {
        errors.value[field] = t('tenants.activation.step2.errors.passwordMismatch')
      }
      break
  }
}

// Complete Activation
const completeActivation = async () => {
  // Validate all fields
  validateField('firstName')
  validateField('lastName')
  validateField('password')
  validateField('confirmPassword')

  // Check if there are any errors
  const hasErrors = Object.values(errors.value).some(error => error !== '')
  if (hasErrors || !isFormValid.value) {
    return
  }

  isActivating.value = true
  activationError.value = ''

  try {
    // Mock API call with 2-second delay
    await new Promise<void>((resolve, reject) => {
      setTimeout(() => {
        // Simulate 90% success rate
        if (Math.random() > 0.1) {
          resolve()
        } else {
          reject(new Error(t('tenants.activation.step2.errors.networkError')))
        }
      }, 2000)
    })

    // Success
    activationSuccess.value = true
  } catch (error) {
    activationError.value = error instanceof Error ? error.message : t('tenants.activation.step2.errors.activateFailedDefault')
  } finally {
    isActivating.value = false
  }
}

// Reset Error
const resetError = () => {
  activationError.value = ''
}

// Go to Login
const goToLogin = () => {
  // In a real application, this would navigate to the login page
  window.location.href = '/login'
}
</script>

<style scoped>
.animate-spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
