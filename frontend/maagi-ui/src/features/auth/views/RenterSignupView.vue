<template>
  <div class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
    <div class="max-w-2xl mx-auto">
      <!-- Header -->
      <div class="text-center mb-8">
        <router-link :to="{ name: 'signup-landing' }" class="inline-flex items-center text-indigo-600 hover:text-indigo-500 mb-4">
          <svg class="h-4 w-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
          Back to user type selection
        </router-link>
        <h1 class="text-3xl font-bold text-gray-900">Renter Registration</h1>
        <p class="text-gray-600 mt-2">Connect with your property management agency</p>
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
                <div class="h-full bg-purple-600 rounded-full transition-all"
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
            <h2 class="text-xl font-semibold text-gray-900 mb-6">Your Information</h2>
            
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="firstName" class="block text-sm font-medium text-gray-700 mb-2">First Name</label>
                <input
                  id="firstName"
                  v-model="form.firstName"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="Enter your first name"
                />
              </div>
              <div>
                <label for="lastName" class="block text-sm font-medium text-gray-700 mb-2">Last Name</label>
                <input
                  id="lastName"
                  v-model="form.lastName"
                  type="text"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="Enter your last name"
                />
              </div>
            </div>

            <div>
              <label for="email" class="block text-sm font-medium text-gray-700 mb-2">Email Address</label>
              <input
                id="email"
                v-model="form.email"
                type="email"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                placeholder="Enter your email address"
              />
            </div>

            <div>
              <label for="phone" class="block text-sm font-medium text-gray-700 mb-2">Phone Number</label>
              <input
                id="phone"
                v-model="form.phone"
                type="tel"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                placeholder="Enter your phone number"
              />
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="password" class="block text-sm font-medium text-gray-700 mb-2">Password</label>
                <input
                  id="password"
                  v-model="form.password"
                  type="password"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="Create a password"
                />
              </div>
              <div>
                <label for="confirmPassword" class="block text-sm font-medium text-gray-700 mb-2">Confirm Password</label>
                <input
                  id="confirmPassword"
                  v-model="form.confirmPassword"
                  type="password"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="Confirm your password"
                />
              </div>
            </div>
          </div>

          <!-- Step 2: Enter Property Code -->
          <div v-if="currentStep === 1" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">Enter Your Property Code</h2>

            <div class="text-center">
              <p class="text-sm text-gray-600 mb-4">
                Enter the property code provided by your landlord or property manager
              </p>

              <!-- V2 Property Code Input (ABC12-XY345-K format) -->
              <div class="flex justify-center space-x-2">
                <input
                  id="propertyCodePart1"
                  v-model="propertyCodePart1"
                  type="text"
                  maxlength="5"
                  class="w-24 text-center text-xl font-mono uppercase px-3 py-2 border-2 border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="ABC12"
                  @input="handleCodeInput(1)"
                  @paste="handlePaste"
                />
                <span class="text-2xl text-gray-400 self-center">-</span>
                <input
                  id="propertyCodePart2"
                  v-model="propertyCodePart2"
                  type="text"
                  maxlength="5"
                  class="w-24 text-center text-xl font-mono uppercase px-3 py-2 border-2 border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="XY345"
                  @input="handleCodeInput(2)"
                />
                <span class="text-2xl text-gray-400 self-center">-</span>
                <input
                  id="propertyCodeChecksum"
                  v-model="propertyCodeChecksum"
                  type="text"
                  maxlength="1"
                  class="w-12 text-center text-xl font-mono uppercase px-3 py-2 border-2 border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="K"
                  @input="handleCodeInput(3)"
                />
              </div>

              <!-- Code format indicator -->
              <div v-if="propertyCode.length === 13" class="mt-2">
                <span class="text-green-600 text-sm">
                  ✓ Valid code format
                </span>
              </div>

              <!-- Property Details Display -->
              <div v-if="propertyDetails" class="mt-6 p-4 bg-green-50 rounded-lg">
                <h3 class="font-medium text-green-900">Property Found!</h3>
                <p class="text-sm text-green-700 mt-1">{{ propertyDetails.address }}</p>
                <p class="text-xs text-green-600 mt-1">Managed by: {{ propertyDetails.agencyName }}</p>
              </div>

              <!-- Loading state for property verification -->
              <div v-if="isVerifyingCode" class="mt-4">
                <div class="inline-flex items-center text-sm text-gray-600">
                  <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  Verifying property code...
                </div>
              </div>

              <!-- Code verification error -->
              <div v-if="codeVerificationError" class="mt-4 text-sm text-red-600">
                {{ codeVerificationError }}
              </div>
            </div>


            <!-- Can't Find Code -->
            <div class="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
              <div class="flex items-start">
                <svg class="h-5 w-5 text-yellow-600 mr-2 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.664-.833-2.464 0L3.34 16.5c-.77.833.192 2.5 1.732 2.5z" />
                </svg>
                <div class="text-sm">
                  <p class="font-medium text-yellow-900 mb-1">Don't have a property code?</p>
                  <p class="text-yellow-700">
                    Contact your property manager or landlord to get your unique property code. 
                    You can also <a href="#" class="underline">contact our support team</a> for assistance.
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 3: Lease Information -->
          <div v-if="currentStep === 2" class="space-y-6">
            <h2 class="text-xl font-semibold text-gray-900 mb-6">Your Lease Information</h2>
            
            <!-- Property Confirmation (if found) -->
            <div v-if="propertyDetails" class="bg-green-50 border border-green-200 rounded-lg p-4 mb-6">
              <div class="flex items-start">
                <svg class="h-5 w-5 text-green-600 mr-2 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <div>
                  <h3 class="font-medium text-green-900">Property Verified</h3>
                  <p class="text-sm text-green-700 mt-1">{{ propertyDetails.address }}</p>
                  <p class="text-xs text-green-600 mt-1">Managed by: {{ propertyDetails.agencyName }}</p>
                </div>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="leaseStartDate" class="block text-sm font-medium text-gray-700 mb-2">
                  Lease Start Date <span class="text-red-500">*</span>
                </label>
                <input
                  id="leaseStartDate"
                  v-model="form.leaseStartDate"
                  type="date"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                />
                <p class="text-xs text-gray-500 mt-1">When does your lease begin?</p>
              </div>
              <div>
                <label for="leaseEndDate" class="block text-sm font-medium text-gray-700 mb-2">
                  Lease End Date <span class="text-red-500">*</span>
                </label>
                <input
                  id="leaseEndDate"
                  v-model="form.leaseEndDate"
                  type="date"
                  required
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                />
                <p class="text-xs text-gray-500 mt-1">When does your lease end?</p>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label for="monthlyRent" class="block text-sm font-medium text-gray-700 mb-2">
                  Monthly Rent <span class="text-red-500">*</span>
                </label>
                <div class="relative">
                  <span class="absolute left-3 top-3 text-gray-400">$</span>
                  <input
                    id="monthlyRent"
                    v-model="form.monthlyRent"
                    type="number"
                    min="0"
                    step="0.01"
                    required
                    class="w-full pl-6 pr-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                    placeholder="0.00"
                  />
                </div>
              </div>
              <div>
                <label for="securityDeposit" class="block text-sm font-medium text-gray-700 mb-2">
                  Security Deposit (Optional)
                </label>
                <div class="relative">
                  <span class="absolute left-3 top-3 text-gray-400">$</span>
                  <input
                    id="securityDeposit"
                    v-model="form.securityDeposit"
                    type="number"
                    min="0"
                    step="0.01"
                    class="w-full pl-6 pr-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                    placeholder="0.00"
                  />
                </div>
              </div>
            </div>

            <div>
              <label for="moveInDate" class="block text-sm font-medium text-gray-700 mb-2">
                Move-in Date <span class="text-red-500">*</span>
              </label>
              <input
                id="moveInDate"
                v-model="form.moveInDate"
                type="date"
                required
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
              />
              <p class="text-xs text-gray-500 mt-1">When are you planning to move in?</p>
            </div>

            <div>
              <label for="emergencyContact" class="block text-sm font-medium text-gray-700 mb-2">
                Emergency Contact Information (Optional)
              </label>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <input
                  id="emergencyContactName"
                  v-model="form.emergencyContactName"
                  type="text"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="Full name"
                />
                <input
                  id="emergencyContactPhone"
                  v-model="form.emergencyContactPhone"
                  type="tel"
                  class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                  placeholder="Phone number"
                />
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
              class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-lg text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500"
            >
              <svg class="h-4 w-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
              </svg>
              Previous
            </button>
            <div v-else></div>

            <button
              type="submit"
              :disabled="isLoading || !canProceed"
              class="inline-flex items-center px-6 py-2 border border-transparent text-sm font-medium rounded-lg text-white bg-purple-600 hover:bg-purple-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 disabled:opacity-50"
            >
              <span v-if="!isLoading">
                {{ currentStep === steps.length - 1 ? 'Complete Registration' : 'Next' }}
              </span>
              <span v-else class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                Processing...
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

const steps = [
  { id: 'personal', title: 'Personal Information' },
  { id: 'property-code', title: 'Enter Property Code' },
  { id: 'lease', title: 'Lease Information' }
]

// Property Code handling
const propertyCodePart1 = ref('')
const propertyCodePart2 = ref('')
const propertyCodeChecksum = ref('')
const isValidChecksum = ref(false)
const isVerifyingCode = ref(false)
const codeVerificationError = ref('')
const propertyDetails = ref<{ address: string; agencyName: string } | null>(null)

// Form data
const form = ref({
  // Personal info
  firstName: '',
  lastName: '',
  email: '',
  phone: '',
  password: '',
  confirmPassword: '',
  
  // Property code (new system)
  propertyCode: '',
  propertyId: '',
  
  // Lease information
  leaseStartDate: '',
  leaseEndDate: '',
  monthlyRent: '',
  securityDeposit: '',
  moveInDate: '',
  emergencyContactName: '',
  emergencyContactPhone: ''
})


// Computed property for full property code
const propertyCode = computed(() => {
  if (propertyCodePart1.value && propertyCodePart2.value && propertyCodeChecksum.value) {
    return `${propertyCodePart1.value}-${propertyCodePart2.value}-${propertyCodeChecksum.value}`
  }
  return ''
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0:
      return form.value.firstName && form.value.lastName && form.value.email && 
             form.value.password && form.value.password === form.value.confirmPassword
    case 1:
      return propertyCode.value.length === 13 // Allow any 13-character code for now
    case 2:
      return form.value.leaseStartDate && form.value.leaseEndDate && 
             form.value.monthlyRent && form.value.moveInDate &&
             form.value.emergencyContactName && form.value.emergencyContactPhone
    default:
      return false
  }
})

function getStepClasses(index: number) {
  if (index < currentStep.value) {
    return 'bg-purple-600 border-purple-600 text-white'
  } else if (index === currentStep.value) {
    return 'bg-purple-600 border-purple-600 text-white'
  } else {
    return 'bg-white border-gray-300 text-gray-500'
  }
}

// Property code validation functions
function calculateChecksum(code: string): string {
  const charset = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'
  let sum = 0
  
  for (let i = 0; i < code.length; i++) {
    const value = charset.indexOf(code[i])
    if (value === -1) return '' // Invalid character
    sum += value * (i + 1)
  }
  
  return charset[sum % 32]
}

function validateChecksum() {
  if (propertyCodePart1.value.length === 5 && propertyCodePart2.value.length === 5 && propertyCodeChecksum.value.length === 1) {
    // Update form property code
    form.value.propertyCode = propertyCode.value
    
    // Always set as valid for format check (we'll let the backend validate the actual code)
    isValidChecksum.value = true
    
    // Verify property via API
    verifyPropertyCode()
  } else {
    isValidChecksum.value = false
    propertyDetails.value = null
  }
}

function handleCodeInput(part: number) {
  // Auto-focus next input and convert to uppercase
  if (part === 1) {
    propertyCodePart1.value = propertyCodePart1.value.toUpperCase()
    if (propertyCodePart1.value.length === 5) {
      setTimeout(() => {
        const nextInput = document.getElementById('propertyCodePart2') as HTMLInputElement
        nextInput?.focus()
      }, 10)
    }
  } else if (part === 2) {
    propertyCodePart2.value = propertyCodePart2.value.toUpperCase()
    if (propertyCodePart2.value.length === 5) {
      setTimeout(() => {
        const nextInput = document.getElementById('propertyCodeChecksum') as HTMLInputElement
        nextInput?.focus()
      }, 10)
    }
  }
  
  if (part === 3) {
    propertyCodeChecksum.value = propertyCodeChecksum.value.toUpperCase()
  }
  
  validateChecksum()
}

function handlePaste(event: ClipboardEvent) {
  event.preventDefault()
  const pastedText = event.clipboardData?.getData('text') || ''
  
  // Handle pasted property code (with or without hyphens)
  const cleanCode = pastedText.replace(/-/g, '').toUpperCase()
  
  if (cleanCode.length === 11) {
    propertyCodePart1.value = cleanCode.substring(0, 5)
    propertyCodePart2.value = cleanCode.substring(5, 10)
    propertyCodeChecksum.value = cleanCode.substring(10, 11)
    validateChecksum()
  }
}

async function verifyPropertyCode() {
  if (!isValidChecksum.value) return
  
  isVerifyingCode.value = true
  codeVerificationError.value = ''
  
  try {
    // Call the property code validation API
    const response = await fetch(`http://localhost:8080/api/v1/properties/codes/${propertyCode.value}/validate`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      }
    })
    
    if (response.ok) {
      const data = await response.json()
      propertyDetails.value = {
        address: data.property.address,
        agencyName: data.property.agency_name
      }
      form.value.propertyId = data.property.id
    } else if (response.status === 404) {
      codeVerificationError.value = t('auth.signupWizard.propertyCodeNotFound')
    } else {
      codeVerificationError.value = t('auth.signupWizard.propertyCodeVerifyFailed')
    }
  } catch (error) {
    codeVerificationError.value = t('auth.signupWizard.networkError')
  } finally {
    isVerifyingCode.value = false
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
  
  if (currentStep.value < steps.length - 1) {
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
    
    // In real implementation, call the renter signup API
    console.log('Renter signup data:', form.value)
    
    // Navigate to success page
    router.push({ name: 'signup-success', query: { type: 'renter' } })
  } catch (error: any) {
    errorMessage.value = error.message || t('auth.signupWizard.registrationFailed')
  } finally {
    isLoading.value = false
  }
}
</script>