<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div>
        <div class="mx-auto h-12 w-auto flex items-center justify-center">
          <span class="text-2xl font-bold text-primary-600">MAAGI</span>
        </div>
        <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">
          {{ $t('auth.createAccount') }}
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          {{ $t('auth.alreadyHaveAccount') }}
          <router-link
            :to="{ name: 'login' }"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            {{ $t('auth.signIn') }}
          </router-link>
        </p>
      </div>

      <form class="mt-8 space-y-6" @submit.prevent="handleSubmit">
        <div class="space-y-4">
          <!-- First Name & Last Name -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="firstName" class="label">{{ $t('auth.firstName') }}</label>
              <input
                id="firstName"
                v-model="form.firstName"
                name="firstName"
                type="text"
                autocomplete="given-name"
                required
                class="input"
                :class="{ 'input-error': errors.firstName }"
                :placeholder="$t('auth.firstName')"
                :disabled="isLoading"
              />
              <div v-if="errors.firstName" class="mt-1 text-sm text-red-600">
                {{ errors.firstName }}
              </div>
            </div>
            <div>
              <label for="lastName" class="label">{{ $t('auth.lastName') }}</label>
              <input
                id="lastName"
                v-model="form.lastName"
                name="lastName"
                type="text"
                autocomplete="family-name"
                required
                class="input"
                :class="{ 'input-error': errors.lastName }"
                :placeholder="$t('auth.lastName')"
                :disabled="isLoading"
              />
              <div v-if="errors.lastName" class="mt-1 text-sm text-red-600">
                {{ errors.lastName }}
              </div>
            </div>
          </div>

          <!-- Email -->
          <div>
            <label for="email" class="label">{{ $t('auth.email') }}</label>
            <input
              id="email"
              v-model="form.email"
              name="email"
              type="email"
              autocomplete="email"
              required
              class="input"
              :class="{ 'input-error': errors.email }"
              :placeholder="$t('auth.email')"
              :disabled="isLoading"
            />
            <div v-if="errors.email" class="mt-1 text-sm text-red-600">
              {{ errors.email }}
            </div>
          </div>

          <!-- Phone -->
          <div>
            <label for="phone" class="label">{{ $t('auth.phone') }}</label>
            <input
              id="phone"
              v-model="form.phone"
              name="phone"
              type="tel"
              autocomplete="tel"
              class="input"
              :class="{ 'input-error': errors.phone }"
              :placeholder="$t('auth.phone')"
              :disabled="isLoading"
            />
            <div v-if="errors.phone" class="mt-1 text-sm text-red-600">
              {{ errors.phone }}
            </div>
          </div>

          <!-- User Type -->
          <div>
            <label for="userType" class="label">{{ $t('auth.userType') }}</label>
            <select
              id="userType"
              v-model="form.userType"
              name="userType"
              required
              class="input"
              :class="{ 'input-error': errors.userType }"
              :disabled="isLoading"
            >
              <option value="">{{ $t('auth.selectUserType') }}</option>
              <option value="tenant">{{ $t('user.types.tenant') }}</option>
              <option value="landlord">{{ $t('user.types.landlord') }}</option>
              <option value="property_manager">{{ $t('user.types.propertyManager') }}</option>
              <option value="maintenance_staff">{{ $t('user.types.maintenanceStaff') }}</option>
            </select>
            <div v-if="errors.userType" class="mt-1 text-sm text-red-600">
              {{ errors.userType }}
            </div>
          </div>

          <!-- Password -->
          <div>
            <label for="password" class="label">{{ $t('auth.password') }}</label>
            <input
              id="password"
              v-model="form.password"
              name="password"
              type="password"
              autocomplete="new-password"
              required
              class="input"
              :class="{ 'input-error': errors.password }"
              :placeholder="$t('auth.password')"
              :disabled="isLoading"
            />
            <div v-if="errors.password" class="mt-1 text-sm text-red-600">
              {{ errors.password }}
            </div>
            <p class="mt-1 text-sm text-gray-500">
              {{ $t('auth.passwordRequirements') }}
            </p>
          </div>

          <!-- Confirm Password -->
          <div>
            <label for="confirmPassword" class="label">{{ $t('auth.confirmPassword') }}</label>
            <input
              id="confirmPassword"
              v-model="form.confirmPassword"
              name="confirmPassword"
              type="password"
              autocomplete="new-password"
              required
              class="input"
              :class="{ 'input-error': errors.confirmPassword }"
              :placeholder="$t('auth.confirmPassword')"
              :disabled="isLoading"
            />
            <div v-if="errors.confirmPassword" class="mt-1 text-sm text-red-600">
              {{ errors.confirmPassword }}
            </div>
          </div>

          <!-- Terms and Conditions -->
          <div class="flex items-center">
            <input
              id="acceptTerms"
              v-model="form.acceptTerms"
              name="acceptTerms"
              type="checkbox"
              class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
            />
            <label for="acceptTerms" class="ml-2 block text-sm text-gray-900">
              {{ $t('auth.iAgreeToThe') }}
              <a href="#" class="font-medium text-primary-600 hover:text-primary-500">
                {{ $t('auth.termsAndConditions') }}
              </a>
            </label>
          </div>
          <div v-if="errors.acceptTerms" class="text-sm text-red-600">
            {{ errors.acceptTerms }}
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
              <UserPlusIcon
                class="h-5 w-5 text-primary-500 group-hover:text-primary-400"
                aria-hidden="true"
              />
            </span>
            <span v-if="!isLoading">{{ $t('auth.createAccount') }}</span>
            <span v-else class="flex items-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ $t('auth.creatingAccount') }}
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
import { UserPlusIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/solid'
import { useAuthStore } from '@/stores/auth'
import type { RegisterRequest } from '@/types/auth'

const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()

const form = ref<RegisterRequest & { confirmPassword: string; acceptTerms: boolean }>({
  firstName: '',
  lastName: '',
  email: '',
  phone: '',
  userType: 'tenant',
  password: '',
  confirmPassword: '',
  acceptTerms: false
})

const errors = ref<Record<string, string>>({})
const authError = ref<string>('')
const isLoading = ref(false)

const isFormValid = computed(() => {
  return form.value.firstName.length > 0 &&
         form.value.lastName.length > 0 &&
         form.value.email.length > 0 &&
         form.value.userType.length > 0 &&
         form.value.password.length >= 8 &&
         form.value.confirmPassword === form.value.password &&
         form.value.acceptTerms &&
         Object.keys(errors.value).length === 0
})

const validateForm = () => {
  errors.value = {}
  
  // First name validation
  if (!form.value.firstName.trim()) {
    errors.value.firstName = t('validation.required', { field: t('auth.firstName') })
  }
  
  // Last name validation
  if (!form.value.lastName.trim()) {
    errors.value.lastName = t('validation.required', { field: t('auth.lastName') })
  }
  
  // Email validation
  if (!form.value.email) {
    errors.value.email = t('validation.required', { field: t('auth.email') })
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.value.email)) {
    errors.value.email = t('validation.email')
  }
  
  // Phone validation (optional but validate format if provided)
  if (form.value.phone && !/^\+?[\d\s\-\(\)]+$/.test(form.value.phone)) {
    errors.value.phone = t('validation.phone')
  }
  
  // User type validation
  if (!form.value.userType) {
    errors.value.userType = t('validation.required', { field: t('auth.userType') })
  }
  
  // Password validation
  if (!form.value.password) {
    errors.value.password = t('validation.required', { field: t('auth.password') })
  } else if (form.value.password.length < 8) {
    errors.value.password = t('validation.minLength', { field: t('auth.password'), min: 8 })
  } else if (!/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/.test(form.value.password)) {
    errors.value.password = t('validation.passwordStrength')
  }
  
  // Confirm password validation
  if (!form.value.confirmPassword) {
    errors.value.confirmPassword = t('validation.required', { field: t('auth.confirmPassword') })
  } else if (form.value.password !== form.value.confirmPassword) {
    errors.value.confirmPassword = t('validation.passwordMatch')
  }
  
  // Terms acceptance validation
  if (!form.value.acceptTerms) {
    errors.value.acceptTerms = t('validation.acceptTerms')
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
    const registerData: RegisterRequest = {
      firstName: form.value.firstName.trim(),
      lastName: form.value.lastName.trim(),
      email: form.value.email,
      phone: form.value.phone || undefined,
      userType: form.value.userType,
      password: form.value.password
    }
    
    await authStore.register(registerData)
    
    // Redirect to dashboard on successful registration
    router.push({ name: 'dashboard' })
  } catch (error: any) {
    authError.value = error.message || t('auth.registrationFailed')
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

// Clear individual field errors when user starts typing
const clearFieldError = (field: string) => {
  if (errors.value[field]) {
    delete errors.value[field]
  }
}

watch(() => form.value.firstName, () => clearFieldError('firstName'))
watch(() => form.value.lastName, () => clearFieldError('lastName'))
watch(() => form.value.email, () => clearFieldError('email'))
watch(() => form.value.phone, () => clearFieldError('phone'))
watch(() => form.value.userType, () => clearFieldError('userType'))
watch(() => form.value.password, () => clearFieldError('password'))
watch(() => form.value.confirmPassword, () => clearFieldError('confirmPassword'))
watch(() => form.value.acceptTerms, () => clearFieldError('acceptTerms'))
</script>