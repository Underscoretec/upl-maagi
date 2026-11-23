<template>
  <div class="setup-wizard-view min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-4xl mx-auto">
      <!-- Progress Indicator -->
      <div class="mb-8">
        <div class="flex items-center justify-between mb-4">
          <h1 class="text-2xl font-bold text-gray-900">
            {{ $t('onboarding.setupWizard.title') }}
          </h1>
          <span class="text-sm font-medium text-gray-600">
            {{ completionProgress }}% {{ $t('common.complete') }}
          </span>
        </div>

        <!-- Progress Bar -->
        <div class="w-full bg-gray-200 rounded-full h-2 overflow-hidden" role="progressbar" :aria-valuenow="completionProgress" aria-valuemin="0" aria-valuemax="100">
          <div
            class="h-full bg-blue-600 transition-all duration-500 ease-out"
            :style="{ width: `${completionProgress}%` }"
          ></div>
        </div>

        <!-- Step Indicators -->
        <div class="flex justify-between mt-6">
          <div
            v-for="(step, index) in steps"
            :key="step.key"
            class="flex flex-col items-center flex-1"
          >
            <div
              class="flex items-center justify-center w-10 h-10 rounded-full border-2 transition-all"
              :class="{
                'bg-blue-600 border-blue-600 text-white': isStepCompleted(step.key),
                'bg-blue-100 border-blue-600 text-blue-600': currentStep === step.key && !isStepCompleted(step.key),
                'bg-gray-100 border-gray-300 text-gray-400': currentStep !== step.key && !isStepCompleted(step.key)
              }"
            >
              <svg
                v-if="isStepCompleted(step.key)"
                class="w-5 h-5"
                fill="currentColor"
                viewBox="0 0 20 20"
                aria-hidden="true"
              >
                <path
                  fill-rule="evenodd"
                  d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                  clip-rule="evenodd"
                />
              </svg>
              <span v-else>{{ index + 1 }}</span>
            </div>
            <span
              class="mt-2 text-xs font-medium text-center"
              :class="{
                'text-blue-600': currentStep === step.key || isStepCompleted(step.key),
                'text-gray-500': currentStep !== step.key && !isStepCompleted(step.key)
              }"
            >
              {{ $t(step.label) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Error Message -->
      <div
        v-if="error"
        class="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg"
        role="alert"
      >
        <div class="flex items-start">
          <svg
            class="w-5 h-5 text-red-600 mt-0.5 mr-3 flex-shrink-0"
            fill="currentColor"
            viewBox="0 0 20 20"
            aria-hidden="true"
          >
            <path
              fill-rule="evenodd"
              d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
              clip-rule="evenodd"
            />
          </svg>
          <p class="text-sm font-medium text-red-800">{{ error }}</p>
        </div>
      </div>

      <!-- Provisioning Status (Async Signup Progress) -->
      <div
        v-if="provisioningStatus"
        class="mb-6 p-6 bg-blue-50 border border-blue-200 rounded-lg"
        role="status"
      >
        <div class="flex items-start mb-4">
          <svg
            v-if="provisioningProgress < 100"
            class="animate-spin h-6 w-6 text-blue-600 mr-3 flex-shrink-0"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
            aria-hidden="true"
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
          <svg
            v-else
            class="h-6 w-6 text-green-600 mr-3 flex-shrink-0"
            fill="currentColor"
            viewBox="0 0 20 20"
            aria-hidden="true"
          >
            <path
              fill-rule="evenodd"
              d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
              clip-rule="evenodd"
            />
          </svg>
          <div class="flex-1">
            <p class="text-base font-semibold text-blue-900">{{ provisioningStatus }}</p>
            <p class="text-sm text-blue-700 mt-1">
              {{ provisioningProgress }}% complete
            </p>
          </div>
        </div>

        <!-- Progress Bar for Provisioning -->
        <div class="w-full bg-blue-200 rounded-full h-2.5 overflow-hidden">
          <div
            class="h-full bg-blue-600 transition-all duration-500 ease-out"
            :style="{ width: `${provisioningProgress}%` }"
          ></div>
        </div>
      </div>

      <!-- Step Content -->
      <div class="bg-white rounded-xl shadow-lg p-8 mb-6">
        <!-- Step 1: Agency Basics -->
        <div v-if="currentStep === 'agency_basics'" class="space-y-6">
          <h2 class="text-xl font-bold text-gray-900 mb-6">
            {{ $t('onboarding.setupWizard.agencyBasics.title') }}
          </h2>

          <div>
            <label for="agencyName" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('onboarding.setupWizard.agencyBasics.agencyName') }}
              <span class="text-red-500">*</span>
            </label>
            <input
              id="agencyName"
              v-model="agencyBasics.agencyName"
              type="text"
              required
              class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              :placeholder="$t('onboarding.setupWizard.agencyBasics.agencyNamePlaceholder')"
            />
          </div>

          <div class="grid md:grid-cols-2 gap-6">
            <div>
              <label for="firstName" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('onboarding.setupWizard.agencyBasics.firstName') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="firstName"
                v-model="agencyBasics.firstName"
                type="text"
                required
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :placeholder="$t('onboarding.setupWizard.agencyBasics.firstNamePlaceholder')"
              />
            </div>

            <div>
              <label for="lastName" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('onboarding.setupWizard.agencyBasics.lastName') }}
                <span class="text-red-500">*</span>
              </label>
              <input
                id="lastName"
                v-model="agencyBasics.lastName"
                type="text"
                required
                class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :placeholder="$t('onboarding.setupWizard.agencyBasics.lastNamePlaceholder')"
              />
            </div>
          </div>
        </div>

        <!-- Step 2: Plan Selection -->
        <div v-else-if="currentStep === 'plan_selection'" class="space-y-6">
          <h2 class="text-xl font-bold text-gray-900 mb-6">
            {{ $t('onboarding.setupWizard.planSelection.title') }}
          </h2>

          <div class="grid md:grid-cols-3 gap-6">
            <!-- Starter Plan -->
            <button
              @click="selectedPlan = 'starter'"
              class="border-2 rounded-lg p-6 text-left transition-all focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
              :class="{
                'border-blue-500 bg-blue-50': selectedPlan === 'starter',
                'border-gray-200 hover:border-blue-300': selectedPlan !== 'starter'
              }"
            >
              <h3 class="text-lg font-bold text-gray-900 mb-4">
                {{ $t('onboarding.setupWizard.planSelection.starter.title') }}
              </h3>
              <ul class="space-y-2 text-sm text-gray-600">
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.starter.feature1') }}
                </li>
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.starter.feature2') }}
                </li>
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.starter.feature3') }}
                </li>
              </ul>
            </button>

            <!-- Professional Plan -->
            <button
              @click="selectedPlan = 'professional'"
              class="border-2 rounded-lg p-6 text-left transition-all focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 relative"
              :class="{
                'border-blue-500 bg-blue-50': selectedPlan === 'professional',
                'border-gray-200 hover:border-blue-300': selectedPlan !== 'professional'
              }"
            >
              <span class="absolute top-0 right-0 bg-blue-600 text-white text-xs font-bold px-3 py-1 rounded-bl-lg rounded-tr-lg">
                {{ $t('common.recommended') }}
              </span>
              <h3 class="text-lg font-bold text-gray-900 mb-4">
                {{ $t('onboarding.setupWizard.planSelection.professional.title') }}
              </h3>
              <ul class="space-y-2 text-sm text-gray-600">
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.professional.feature1') }}
                </li>
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.professional.feature2') }}
                </li>
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.professional.feature3') }}
                </li>
              </ul>
            </button>

            <!-- Enterprise Plan -->
            <button
              @click="selectedPlan = 'enterprise'"
              class="border-2 rounded-lg p-6 text-left transition-all focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
              :class="{
                'border-blue-500 bg-blue-50': selectedPlan === 'enterprise',
                'border-gray-200 hover:border-blue-300': selectedPlan !== 'enterprise'
              }"
            >
              <h3 class="text-lg font-bold text-gray-900 mb-4">
                {{ $t('onboarding.setupWizard.planSelection.enterprise.title') }}
              </h3>
              <ul class="space-y-2 text-sm text-gray-600">
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.enterprise.feature1') }}
                </li>
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.enterprise.feature2') }}
                </li>
                <li class="flex items-start">
                  <svg class="w-5 h-5 text-green-500 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                  {{ $t('onboarding.setupWizard.planSelection.enterprise.feature3') }}
                </li>
              </ul>
            </button>
          </div>
        </div>

        <!-- Step 3: Team Size -->
        <div v-else-if="currentStep === 'team_size'" class="space-y-6">
          <h2 class="text-xl font-bold text-gray-900 mb-6">
            {{ $t('onboarding.setupWizard.teamSize.title') }}
          </h2>

          <div class="space-y-4">
            <!-- Team Size Selection -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-3">
                {{ $t('onboarding.setupWizard.teamSize.question') }}
              </label>
              <div class="space-y-3">
                <label
                  v-for="size in teamSizeOptions"
                  :key="size"
                  class="flex items-center p-4 border-2 rounded-lg cursor-pointer transition-all"
                  :class="{
                    'border-blue-500 bg-blue-50': setupPreferences.teamSize === size,
                    'border-gray-200 hover:border-blue-300': setupPreferences.teamSize !== size
                  }"
                >
                  <input
                    type="radio"
                    v-model="setupPreferences.teamSize"
                    :value="size"
                    class="w-4 h-4 mr-3 text-blue-600"
                  />
                  <span class="font-medium text-gray-900">{{ $t(`onboarding.setupWizard.teamSize.options.${size}`) }}</span>
                </label>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Navigation Buttons -->
      <div class="flex justify-between">
        <button
          v-if="canGoPrevious"
          @click="handlePrevious"
          :disabled="isLoading"
          class="px-6 py-3 border border-gray-300 text-gray-700 font-medium rounded-lg hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {{ $t('common.previous') }}
        </button>
        <div v-else></div>

        <button
          v-if="currentStep === 'team_size'"
          @click="handleComplete"
          :disabled="!canProceed || isLoading"
          class="px-6 py-3 bg-green-600 hover:bg-green-700 disabled:bg-gray-400 text-white font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 transition-colors disabled:cursor-not-allowed flex items-center"
        >
          <span v-if="isLoading" class="flex items-center">
            <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" aria-hidden="true">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ $t('common.processing') }}
          </span>
          <span v-else>{{ $t('onboarding.setupWizard.completeSetup') }}</span>
        </button>

        <button
          v-else
          @click="handleNext"
          :disabled="!canProceed || isLoading"
          class="px-6 py-3 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-400 text-white font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors disabled:cursor-not-allowed flex items-center"
        >
          <span v-if="isLoading" class="flex items-center">
            <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" aria-hidden="true">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ $t('common.processing') }}
          </span>
          <span v-else>{{ $t('common.next') }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useOnboarding } from '@/composables/useOnboarding'
import { useAuthStore } from '@/stores/auth'
import type { AgencyBasics, SetupPreferences, SubscriptionPlan } from '@/types/onboarding'

const router = useRouter()
const authStore = useAuthStore()

const {
  currentStep,
  completionProgress,
  isLoading,
  error,
  canGoNext,
  canGoPrevious,
  provisioningStatus,
  provisioningProgress,
  updateAgencyBasics,
  selectSubscriptionPlan,
  savePreferences,
  completeOnboarding,
  nextStep,
  previousStep,
  clearError
} = useOnboarding()

// Step definitions (3-step quick setup)
const steps = [
  { key: 'agency_basics', label: 'onboarding.setupWizard.steps.basics' },
  { key: 'plan_selection', label: 'onboarding.setupWizard.steps.plan' },
  { key: 'team_size', label: 'onboarding.setupWizard.steps.team' }
]

// Form data
const agencyBasics = ref<AgencyBasics>({
  agencyName: '',
  firstName: '',
  lastName: ''
})

const selectedPlan = ref<SubscriptionPlan>('professional')

const teamSizeOptions: Array<'solo' | '2-10' | '10+'> = ['solo', '2-10', '10+']

const setupPreferences = ref<SetupPreferences>({
  teamSize: 'solo',
  hasMigrationData: false
})

// Computed
const canProceed = computed(() => {
  switch (currentStep.value) {
    case 'agency_basics':
      return !!(
        agencyBasics.value.agencyName &&
        agencyBasics.value.firstName &&
        agencyBasics.value.lastName
      )
    case 'plan_selection':
      return !!selectedPlan.value
    case 'team_size':
      return !!setupPreferences.value.teamSize
    default:
      return true
  }
})

const isStepCompleted = (stepKey: string): boolean => {
  const stepIndex = steps.findIndex(s => s.key === stepKey)
  const currentStepIndex = steps.findIndex(s => s.key === currentStep.value)
  return stepIndex < currentStepIndex
}

// Navigation handlers
const handleNext = async () => {
  clearError()

  try {
    // Save data for current step
    switch (currentStep.value) {
      case 'agency_basics':
        await updateAgencyBasics(agencyBasics.value)
        break
      case 'plan_selection':
        await selectSubscriptionPlan(selectedPlan.value)
        break
      case 'team_size':
        await savePreferences(setupPreferences.value)
        break
    }

    // Move to next step
    nextStep()
  } catch (err) {
    console.error('Failed to save step data:', err)
  }
}

const handlePrevious = () => {
  clearError()
  previousStep()
}

const handleComplete = async () => {
  clearError()

  try {
    // Save team size preferences first
    await savePreferences(setupPreferences.value)

    // Check if user is already authenticated (post-login wizard flow)
    // Check BOTH auth store AND localStorage because auth store might not be initialized yet
    const hasTokenInStorage = !!localStorage.getItem('maagi_access_token')
    const hasUserInStorage = !!localStorage.getItem('maagi_user_data')
    const hasAuthStoreAuth = authStore.isAuthenticated && authStore.user
    const hasExistingAuth = hasAuthStoreAuth || (hasTokenInStorage && hasUserInStorage)
    const hasMagicLinkToken = !!sessionStorage.getItem('magic_link_token')

    console.log('🔍 Checking onboarding flow type:', {
      hasTokenInStorage,
      hasUserInStorage,
      hasAuthStoreAuth,
      hasExistingAuth,
      hasMagicLinkToken,
      authStoreState: {
        isAuthenticated: authStore.isAuthenticated,
        hasUser: !!authStore.user,
        hasToken: !!authStore.accessToken
      }
    })

    if (hasExistingAuth && !hasMagicLinkToken) {
      // User is already logged in - this is post-login tenant onboarding
      // Just redirect to dashboard, skip async signup flow
      console.log('✅ User already authenticated - redirecting to dashboard')
      await router.push({ name: 'dashboard' })
      return
    }

    // If user has user data but NO token, this is an error state
    // The user somehow got to the wizard without proper authentication
    // This can happen if localStorage was partially cleared or token expired
    if (hasUserInStorage && !hasTokenInStorage && !hasMagicLinkToken) {
      console.error('❌ Invalid state: User data exists but no token and no magic link')
      console.log('🧹 Clearing invalid localStorage and redirecting to start over...')

      // Clear the invalid state
      localStorage.clear()
      sessionStorage.clear()

      // Show error message and redirect to login
      error.value = 'Your session has expired. Please start the signup process again.'

      // Redirect to home/login after a moment so user can see the error
      setTimeout(() => {
        window.location.href = '/'
      }, 2000)

      return
    }

    // Initial signup flow - user needs async provisioning
    console.log('🚀 Starting async signup flow...')
    await completeOnboarding()

    console.log('🎯 Wizard complete - ensuring Vue reactivity has processed...')

    // CRITICAL FIX: Use nextTick to ensure Vue's reactivity system has processed all updates
    // The auth store's reactive properties (accessToken, user, isInitialized) need to propagate
    // through Vue's reactivity system before the route navigation happens
    await nextTick()
    await nextTick() // Double nextTick for extra safety

    // Wait a small additional time for any asynchronous reactivity updates
    await new Promise(resolve => setTimeout(resolve, 300))

    // Validate auth state is ready before redirecting
    console.log('🔍 Validating auth state before redirect:', {
      hasLocalStorageToken: !!localStorage.getItem('maagi_access_token'),
      hasLocalStorageUser: !!localStorage.getItem('maagi_user_data'),
      authStoreIsAuthenticated: authStore.isAuthenticated,
      authStoreIsInitialized: authStore.isInitialized,
      authStoreHasUser: !!authStore.user,
      authStoreHasToken: !!authStore.accessToken
    })

    // Ensure auth store is initialized
    if (!authStore.isInitialized || !authStore.isAuthenticated) {
      console.warn('⚠️ Auth store not ready - manually initializing...')

      // Manually trigger initialization from localStorage
      const token = localStorage.getItem('maagi_access_token')
      const userData = localStorage.getItem('maagi_user_data')

      if (token && userData) {
        // Force store initialization if data exists but store isn't ready
        await authStore.initialize()
        await nextTick()

        console.log('✅ Manual initialization complete:', {
          isAuthenticated: authStore.isAuthenticated,
          isInitialized: authStore.isInitialized
        })
      } else {
        throw new Error('Auth tokens missing from localStorage')
      }
    }

    console.log('✅ Auth state validated - redirecting to dashboard')

    // Redirect to dashboard - auth guards should now pass
    await router.push({ name: 'dashboard' })
  } catch (err) {
    console.error('❌ Failed to complete onboarding:', err)
  }
}
</script>

<style scoped>
.setup-wizard-view {
  min-height: 100vh;
}
</style>
