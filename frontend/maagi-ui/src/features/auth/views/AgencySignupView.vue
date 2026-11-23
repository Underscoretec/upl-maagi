<template>
  <div class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-2xl mx-auto">
      <!-- Header -->
      <div class="text-center mb-8">
        <router-link :to="{ name: 'signup-landing' }" class="inline-flex items-center text-indigo-600 hover:text-indigo-500 mb-4">
          <svg class="h-4 w-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
          {{ t('signup.backToSelection') }}
        </router-link>
        <h1 class="text-3xl font-bold text-gray-900">{{ t('signup.agency.createYourAgency') }}</h1>
        <p class="text-gray-600 mt-2">{{ t('signup.agency.setupDescription') }}</p>
      </div>

      <!-- Progress Indicator -->
      <div class="mb-8">
        <div class="flex items-center justify-center">
          <template v-for="(step, index) in steps" :key="step.id">
            <div class="flex items-center">
              <div class="flex items-center justify-center w-8 h-8 rounded-full border-2 transition-colors"
                   :class="getStepClasses(index)">
                <span v-if="index < currentStep" class="text-white">
                  <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                  </svg>
                </span>
                <span v-else class="text-sm font-medium">{{ index + 1 }}</span>
              </div>
              <div v-if="index < steps.length - 1" class="w-16 h-1 mx-2 bg-gray-200 rounded-full">
                <div class="h-full bg-indigo-600 rounded-full transition-all"
                     :style="{ width: index < currentStep ? '100%' : '0%' }"></div>
              </div>
            </div>
          </template>
        </div>
        <div class="flex justify-center mt-2">
          <p class="text-sm text-gray-600">{{ steps[currentStep]?.title }}</p>
        </div>
      </div>

      <!-- Form Content -->
      <div class="bg-white rounded-xl shadow-lg p-8">
        <form @submit.prevent="handleNext">
          <!-- Step 1: Personal Information -->
          <div v-if="currentStep === 0" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('signup.steps.yourInformation') }}</h2>
            
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="firstName" class="block text-sm font-medium text-gray-700 mb-2">{{ t('auth.firstName') }}</label>
                <input
                  id="firstName"
                  v-model="form.firstName"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.firstName')"
                />
              </div>
              <div>
                <label for="lastName" class="block text-sm font-medium text-gray-700 mb-2">{{ t('auth.lastName') }}</label>
                <input
                  id="lastName"
                  v-model="form.lastName"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.lastName')"
                />
              </div>
            </div>

            <div>
              <label for="email" class="block text-sm font-medium text-gray-700 mb-2">{{ t('auth.email') }}</label>
              <input
                id="email"
                v-model="form.email"
                type="email"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.email')"
              />
            </div>

            <div>
              <label for="phone" class="block text-sm font-medium text-gray-700 mb-2">{{ t('auth.phone') }}</label>
              <input
                id="phone"
                v-model="form.phone"
                type="tel"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.phone')"
              />
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="password" class="block text-sm font-medium text-gray-700 mb-2">{{ t('auth.password') }}</label>
                <input
                  id="password"
                  v-model="form.password"
                  type="password"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.passwordPlaceholder')"
                />
                <p class="text-xs text-gray-500 mt-1">{{ t('auth.passwordRequirements') }}</p>
              </div>
              <div>
                <label for="confirmPassword" class="block text-sm font-medium text-gray-700 mb-2">{{ t('auth.confirmPassword') }}</label>
                <input
                  id="confirmPassword"
                  v-model="form.confirmPassword"
                  type="password"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.confirmPasswordPlaceholder')"
                />
              </div>
            </div>
          </div>

          <!-- Step 2: Agency Information -->
          <div v-if="currentStep === 1" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('signup.steps.agencyDetails') }}</h2>
            
            <div>
              <label for="agencyName" class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.agencyName') }}</label>
              <input
                id="agencyName"
                v-model="form.agencyName"
                type="text"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.agency.agencyNamePlaceholder')"
              />
            </div>

            <div>
              <label for="agencyDescription" class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.agencyDescription') }}</label>
              <textarea
                id="agencyDescription"
                v-model="form.agencyDescription"
                rows="3"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.agency.descriptionPlaceholder')"
              ></textarea>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="businessLicense" class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.businessLicense') }}</label>
                <input
                  id="businessLicense"
                  v-model="form.businessLicense"
                  type="text"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.agency.licensePlaceholder')"
                />
              </div>
              <div>
                <label for="website" class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.website') }}</label>
                <input
                  id="website"
                  v-model="form.website"
                  type="url"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.website')"
                />
              </div>
            </div>
          </div>

          <!-- Step 3: Business Contact -->
          <div v-if="currentStep === 2" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('signup.steps.businessContactInfo') }}</h2>
            
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="businessPhone" class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.businessPhone') }}</label>
                <input
                  id="businessPhone"
                  v-model="form.businessPhone"
                  type="tel"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.agency.businessPhonePlaceholder')"
                />
              </div>
              <div>
                <label for="businessEmail" class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.businessEmail') }}</label>
                <input
                  id="businessEmail"
                  v-model="form.businessEmail"
                  type="email"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('signup.agency.businessEmailPlaceholder')"
                />
              </div>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">{{ t('signup.agency.businessAddress') }}</label>
              <div class="space-y-4">
                <input
                  v-model="form.businessAddress.street"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.street')"
                />
                <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                  <input
                    v-model="form.businessAddress.city"
                    type="text"
                    required
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.city')"
                  />
                  <input
                    v-model="form.businessAddress.state"
                    type="text"
                    required
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.state')"
                  />
                  <input
                    v-model="form.businessAddress.postalCode"
                    type="text"
                    required
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500"
:placeholder="t('users.placeholders.postalCode')"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- Step 4: Subscription Plan -->
          <div v-if="currentStep === 3" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('signup.steps.chooseYourPlan') }}</h2>
            
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div 
                v-for="plan in subscriptionPlans" 
                :key="plan.id"
                class="border-2 rounded-lg p-6 cursor-pointer transition-colors"
                :class="form.subscriptionPlanId === plan.id ? 'border-indigo-500 bg-indigo-50' : 'border-gray-200'"
                @click="form.subscriptionPlanId = plan.id"
              >
                <div class="flex items-center justify-between mb-4">
                  <h3 class="text-lg font-semibold">{{ plan.name }}</h3>
                  <div class="text-right">
                    <p class="text-2xl font-bold">${{ plan.price }}</p>
                    <p class="text-sm text-gray-500">{{ plan.interval }}</p>
                  </div>
                </div>
                <ul class="space-y-2 text-sm text-gray-600">
                  <li v-for="feature in plan.features" :key="feature" class="flex items-center">
                    <svg class="h-4 w-4 text-green-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
                    </svg>
                    {{ feature }}
                  </li>
                </ul>
              </div>
            </div>
          </div>

          <!-- Step 5: Terms and Confirmation -->
          <div v-if="currentStep === 4" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('signup.steps.termsConfirmation') }}</h2>
            
            <div class="bg-gray-50 rounded-lg p-6">
              <h3 class="font-medium text-gray-900 mb-4">{{ t('signup.reviewInfo') }}</h3>
              <div class="space-y-2 text-sm">
                <p><strong>{{ t('signup.name') }}:</strong> {{ form.firstName }} {{ form.lastName }}</p>
                <p><strong>{{ t('auth.email') }}:</strong> {{ form.email }}</p>
                <p><strong>{{ t('signup.agency.title') }}:</strong> {{ form.agencyName }}</p>
                <p><strong>{{ t('signup.plan') }}:</strong> {{ selectedPlan?.name }} ({{ selectedPlan?.price }}/{{ selectedPlan?.interval }})</p>
              </div>
            </div>

            <div class="space-y-4">
              <div class="flex items-start">
                <input
                  id="acceptTerms"
                  v-model="form.acceptTerms"
                  type="checkbox"
                  required
                  class="mt-1 h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded"
                />
                <label for="acceptTerms" class="ml-2 text-sm text-gray-700">
                  {{ t('signup.landing.footer.agreement') }} <a href="#" class="text-indigo-600 hover:text-indigo-500">{{ t('signup.landing.footer.terms') }}</a> {{ t('common.and') }} 
                  <a href="#" class="text-indigo-600 hover:text-indigo-500">{{ t('signup.landing.footer.privacy') }}</a>
                </label>
              </div>

              <div class="flex items-start">
                <input
                  id="acceptMarketing"
                  v-model="form.acceptMarketing"
                  type="checkbox"
                  class="mt-1 h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded"
                />
                <label for="acceptMarketing" class="ml-2 text-sm text-gray-700">
                  {{ t('signup.acceptMarketing') }}
                </label>
              </div>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="errorMessage" class="mt-6 rounded-md bg-red-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400 mr-3" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
              </svg>
              <p class="text-sm text-red-800">{{ errorMessage }}</p>
            </div>
          </div>

          <!-- Navigation Buttons -->
          <div class="flex justify-between items-center mt-8 pt-6 border-t border-gray-200">
            <button
              v-if="currentStep > 0"
              type="button"
              @click="handlePrevious"
              class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-lg text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
            >
              <svg class="h-4 w-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
              </svg>
              {{ t('common.previous') }}
            </button>
            <div v-else></div>

            <button
              type="submit"
              :disabled="isLoading || !canProceed"
              class="inline-flex items-center px-6 py-2 border border-transparent text-sm font-medium rounded-lg text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
            >
              <span v-if="!isLoading">
                {{ currentStep === steps.length - 1 ? t('signup.agency.createAgency') : t('common.next') }}
              </span>
              <span v-else class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                {{ t('signup.creating') }}
              </span>
              <svg v-if="!isLoading && currentStep < steps.length - 1" class="h-4 w-4 ml-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
              </svg>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

const router = useRouter()
const { t } = useI18n()

// Wizard state
const currentStep = ref(0)
const isLoading = ref(false)
const errorMessage = ref('')

const steps = computed(() => [
  { id: 'personal', title: t('signup.steps.personalInfo') },
  { id: 'agency', title: t('signup.steps.agencyDetails') },
  { id: 'contact', title: t('signup.steps.businessContact') },
  { id: 'plan', title: t('signup.steps.subscriptionPlan') },
  { id: 'confirm', title: t('signup.steps.confirmation') }
])

// Form data
const form = ref({
  // Personal info
  firstName: '',
  lastName: '',
  email: '',
  phone: '',
  password: '',
  confirmPassword: '',
  
  // Agency info
  agencyName: '',
  agencyDescription: '',
  businessLicense: '',
  website: '',
  
  // Business contact
  businessPhone: '',
  businessEmail: '',
  businessAddress: {
    street: '',
    city: '',
    state: '',
    postalCode: ''
  },
  
  // Subscription
  subscriptionPlanId: '',
  
  // Terms
  acceptTerms: false,
  acceptMarketing: false
})

// Subscription plans
const subscriptionPlans = [
  {
    id: 'starter',
    name: 'Starter',
    price: '29',
    interval: 'month',
    features: [
      'Up to 50 properties',
      'Basic reporting',
      'Email support',
      'Mobile app access'
    ]
  },
  {
    id: 'professional',
    name: 'Professional',
    price: '99',
    interval: 'month',
    features: [
      'Up to 500 properties',
      'Advanced reporting',
      'Priority support',
      'API access',
      'Custom branding'
    ]
  }
]

const selectedPlan = computed(() => {
  return subscriptionPlans.find(plan => plan.id === form.value.subscriptionPlanId)
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0:
      return form.value.firstName && form.value.lastName && form.value.email && 
             form.value.password && form.value.password === form.value.confirmPassword
    case 1:
      return form.value.agencyName
    case 2:
      return form.value.businessPhone && form.value.businessEmail && 
             form.value.businessAddress.street && form.value.businessAddress.city
    case 3:
      return form.value.subscriptionPlanId
    case 4:
      return form.value.acceptTerms
    default:
      return false
  }
})

function getStepClasses(index: number) {
  if (index < currentStep.value) {
    return 'bg-indigo-600 border-indigo-600 text-white'
  } else if (index === currentStep.value) {
    return 'bg-indigo-600 border-indigo-600 text-white'
  } else {
    return 'bg-white border-gray-300 text-gray-500'
  }
}

function handlePrevious() {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

async function handleNext() {
  errorMessage.value = ''
  
  if (!canProceed.value) {
    errorMessage.value = t('auth.signupWizard.fillRequiredFields')
    return
  }
  
  if (currentStep.value < steps.value.length - 1) {
    currentStep.value++
  } else {
    // Final submission
    await submitForm()
  }
}

async function submitForm() {
  isLoading.value = true
  
  try {
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 2000))
    
    // In real implementation, call the agency signup API
    console.log('Agency signup data:', form.value)
    
    // Navigate to success page or dashboard
    router.push({ name: 'signup-success', query: { type: 'agency' } })
  } catch (error: any) {
    errorMessage.value = error.message || t('auth.signupWizard.agencyCreateFailed')
  } finally {
    isLoading.value = false
  }
}
</script>