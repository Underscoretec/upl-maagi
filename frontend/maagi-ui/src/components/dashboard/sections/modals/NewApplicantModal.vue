<template>
  <TransitionRoot appear :show="show" as="template">
    <Dialog as="div" @close="$emit('close')" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="modal-panel">
              <!-- Modal Header -->
              <div class="modal-header">
                <div class="header-content">
                  <div class="header-icon">
                    <UserPlusIcon class="h-6 w-6 text-purple-600" />
                  </div>
                  <div>
                    <DialogTitle as="h3" class="modal-title">
                      {{ t('renters.actions.newApplicant') }}
                    </DialogTitle>
                    <p class="modal-subtitle">
                      {{ t('renters.newApplicant.subtitle') }}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  class="close-button"
                  @click="$emit('close')"
                  :aria-label="t('common.close')"
                >
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- Modal Content -->
              <form @submit.prevent="handleSubmit" class="modal-content">
                <!-- Step Indicator -->
                <div class="step-indicator">
                  <div
                    v-for="(step, index) in formSteps"
                    :key="step.id"
                    class="step-item"
                    :class="{
                      'step-completed': index < currentStep,
                      'step-active': index === currentStep,
                      'step-inactive': index > currentStep
                    }"
                  >
                    <div class="step-circle">
                      <CheckIcon v-if="index < currentStep" class="h-4 w-4" />
                      <span v-else class="step-number">{{ index + 1 }}</span>
                    </div>
                    <span class="step-label">{{ t(step.labelKey) }}</span>
                  </div>
                </div>

                <!-- Form Steps -->
                <div class="form-steps">
                  <!-- Step 1: Personal Information -->
                  <div v-if="currentStep === 0" class="form-step">
                    <h4 class="step-title">{{ t('renters.newApplicant.personalInfo') }}</h4>

                    <div class="form-grid">
                      <div class="form-group">
                        <label for="firstName" class="form-label">
                          {{ t('renters.fields.firstName') }} *
                        </label>
                        <input
                          id="firstName"
                          v-model="formData.firstName"
                          type="text"
                          required
                          class="form-input"
                          :class="{ 'error': errors.firstName }"
                          :placeholder="t('renters.placeholders.firstName')"
                          @blur="validateField('firstName')"
                        />
                        <p v-if="errors.firstName" class="error-message">
                          {{ errors.firstName }}
                        </p>
                      </div>

                      <div class="form-group">
                        <label for="lastName" class="form-label">
                          {{ t('renters.fields.lastName') }} *
                        </label>
                        <input
                          id="lastName"
                          v-model="formData.lastName"
                          type="text"
                          required
                          class="form-input"
                          :class="{ 'error': errors.lastName }"
                          :placeholder="t('renters.placeholders.lastName')"
                          @blur="validateField('lastName')"
                        />
                        <p v-if="errors.lastName" class="error-message">
                          {{ errors.lastName }}
                        </p>
                      </div>

                      <div class="form-group">
                        <label for="email" class="form-label">
                          {{ t('renters.fields.email') }} *
                        </label>
                        <input
                          id="email"
                          v-model="formData.email"
                          type="email"
                          required
                          class="form-input"
                          :class="{ 'error': errors.email }"
                          :placeholder="t('renters.placeholders.email')"
                          @blur="validateField('email')"
                        />
                        <p v-if="errors.email" class="error-message">
                          {{ errors.email }}
                        </p>
                      </div>

                      <div class="form-group">
                        <label for="phone" class="form-label">
                          {{ t('renters.fields.phone') }}
                        </label>
                        <input
                          id="phone"
                          v-model="formData.phone"
                          type="tel"
                          class="form-input"
                          :placeholder="t('renters.placeholders.phone')"
                          @blur="validateField('phone')"
                        />
                      </div>

                      <div class="form-group form-group-full">
                        <label for="dateOfBirth" class="form-label">
                          {{ t('renters.fields.dateOfBirth') }} *
                        </label>
                        <input
                          id="dateOfBirth"
                          v-model="formData.dateOfBirth"
                          type="date"
                          required
                          class="form-input"
                          :class="{ 'error': errors.dateOfBirth }"
                          @blur="validateField('dateOfBirth')"
                        />
                        <p v-if="errors.dateOfBirth" class="error-message">
                          {{ errors.dateOfBirth }}
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Step 2: Property Interest -->
                  <div v-if="currentStep === 1" class="form-step">
                    <h4 class="step-title">{{ t('renters.newApplicant.propertyInterest') }}</h4>

                    <div class="form-grid">
                      <div class="form-group form-group-full">
                        <label for="interestedProperty" class="form-label">
                          {{ t('renters.fields.interestedProperty') }}
                        </label>
                        <select
                          id="interestedProperty"
                          v-model="formData.interestedPropertyId"
                          class="form-select"
                        >
                          <option value="">{{ t('renters.placeholders.selectProperty') }}</option>
                          <option
                            v-for="property in availableProperties"
                            :key="property.id"
                            :value="property.id"
                          >
                            {{ property.title }} - {{ formatCurrency(property.price) }}
                          </option>
                        </select>
                      </div>

                      <div class="form-group">
                        <label for="moveInDate" class="form-label">
                          {{ t('renters.fields.desiredMoveInDate') }} *
                        </label>
                        <input
                          id="moveInDate"
                          v-model="formData.desiredMoveInDate"
                          type="date"
                          required
                          class="form-input"
                          :class="{ 'error': errors.desiredMoveInDate }"
                          :min="minMoveInDate"
                          @blur="validateField('desiredMoveInDate')"
                        />
                        <p v-if="errors.desiredMoveInDate" class="error-message">
                          {{ errors.desiredMoveInDate }}
                        </p>
                      </div>

                      <div class="form-group">
                        <label for="monthlyIncome" class="form-label">
                          {{ t('renters.fields.monthlyIncome') }} *
                        </label>
                        <input
                          id="monthlyIncome"
                          v-model="formData.monthlyIncome"
                          type="number"
                          required
                          min="0"
                          step="1000"
                          class="form-input"
                          :class="{ 'error': errors.monthlyIncome }"
                          :placeholder="t('renters.placeholders.monthlyIncome')"
                          @blur="validateField('monthlyIncome')"
                        />
                        <p v-if="errors.monthlyIncome" class="error-message">
                          {{ errors.monthlyIncome }}
                        </p>
                      </div>

                      <div class="form-group form-group-full">
                        <label for="employmentStatus" class="form-label">
                          {{ t('renters.fields.employmentStatus') }} *
                        </label>
                        <select
                          id="employmentStatus"
                          v-model="formData.employmentStatus"
                          required
                          class="form-select"
                          :class="{ 'error': errors.employmentStatus }"
                          @change="validateField('employmentStatus')"
                        >
                          <option value="">{{ t('renters.placeholders.selectEmployment') }}</option>
                          <option value="employed">{{ t('renters.employment.employed') }}</option>
                          <option value="self_employed">{{ t('renters.employment.selfEmployed') }}</option>
                          <option value="student">{{ t('renters.employment.student') }}</option>
                          <option value="retired">{{ t('renters.employment.retired') }}</option>
                          <option value="unemployed">{{ t('renters.employment.unemployed') }}</option>
                        </select>
                        <p v-if="errors.employmentStatus" class="error-message">
                          {{ errors.employmentStatus }}
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Step 3: Additional Information -->
                  <div v-if="currentStep === 2" class="form-step">
                    <h4 class="step-title">{{ t('renters.newApplicant.additionalInfo') }}</h4>

                    <div class="form-grid">
                      <div class="form-group">
                        <label for="numberOfOccupants" class="form-label">
                          {{ t('renters.fields.numberOfOccupants') }} *
                        </label>
                        <input
                          id="numberOfOccupants"
                          v-model="formData.numberOfOccupants"
                          type="number"
                          required
                          min="1"
                          max="10"
                          class="form-input"
                          :class="{ 'error': errors.numberOfOccupants }"
                          @blur="validateField('numberOfOccupants')"
                        />
                        <p v-if="errors.numberOfOccupants" class="error-message">
                          {{ errors.numberOfOccupants }}
                        </p>
                      </div>

                      <div class="form-group">
                        <label for="hasPets" class="form-label">
                          {{ t('renters.fields.pets') }}
                        </label>
                        <select
                          id="hasPets"
                          v-model="formData.hasPets"
                          class="form-select"
                        >
                          <option value="">{{ t('renters.placeholders.selectPets') }}</option>
                          <option value="none">{{ t('renters.pets.none') }}</option>
                          <option value="cats">{{ t('renters.pets.cats') }}</option>
                          <option value="dogs">{{ t('renters.pets.dogs') }}</option>
                          <option value="both">{{ t('renters.pets.both') }}</option>
                          <option value="other">{{ t('renters.pets.other') }}</option>
                        </select>
                      </div>

                      <div class="form-group form-group-full">
                        <label for="smokingPolicy" class="form-label">
                          {{ t('renters.fields.smokingPolicy') }}
                        </label>
                        <div class="radio-group">
                          <label class="radio-option">
                            <input
                              v-model="formData.smokingPolicy"
                              type="radio"
                              value="non_smoker"
                              class="radio-input"
                            />
                            <span class="radio-label">{{ t('renters.smoking.nonSmoker') }}</span>
                          </label>
                          <label class="radio-option">
                            <input
                              v-model="formData.smokingPolicy"
                              type="radio"
                              value="smoker"
                              class="radio-input"
                            />
                            <span class="radio-label">{{ t('renters.smoking.smoker') }}</span>
                          </label>
                        </div>
                      </div>

                      <div class="form-group form-group-full">
                        <label for="additionalNotes" class="form-label">
                          {{ t('renters.fields.additionalNotes') }}
                        </label>
                        <textarea
                          id="additionalNotes"
                          v-model="formData.additionalNotes"
                          rows="3"
                          class="form-textarea"
                          :placeholder="t('renters.placeholders.additionalNotes')"
                        />
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Form Actions -->
                <div class="form-actions">
                  <button
                    v-if="currentStep > 0"
                    type="button"
                    class="btn btn-secondary"
                    @click="previousStep"
                  >
                    {{ t('common.previous') }}
                  </button>

                  <div class="flex-1" />

                  <button
                    type="button"
                    class="btn btn-outline"
                    @click="$emit('close')"
                  >
                    {{ t('common.cancel') }}
                  </button>

                  <button
                    v-if="currentStep < formSteps.length - 1"
                    type="button"
                    class="btn btn-primary"
                    :disabled="!canProceedToNext"
                    @click="nextStep"
                  >
                    {{ t('common.next') }}
                  </button>

                  <button
                    v-else
                    type="submit"
                    class="btn btn-primary"
                    :disabled="isSubmitting || !isFormValid"
                  >
                    <span v-if="isSubmitting" class="spinner" />
                    {{ isSubmitting ? t('common.creating') : t('renters.actions.createApplicant') }}
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { propertyApi } from '@/services/propertyApi'
import { prospectApi } from '@/services/prospectApi'
import type { Property } from '@/types/property'
import type { Prospect, CreateProspectRequest } from '@/types/prospect'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  UserPlusIcon,
  XMarkIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'

interface Props {
  show?: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'created', prospect: Prospect): void
}

const props = withDefaults(defineProps<Props>(), {
  show: true
})

const emit = defineEmits<Emits>()

const { t } = useRoleAwareI18n()

// State
const currentStep = ref(0)
const isSubmitting = ref(false)
const availableProperties = ref<Property[]>([])
const errors = reactive<Record<string, string>>({})

const formSteps = [
  { id: 'personal', labelKey: 'renters.newApplicant.steps.personal' },
  { id: 'property', labelKey: 'renters.newApplicant.steps.property' },
  { id: 'additional', labelKey: 'renters.newApplicant.steps.additional' }
]

const formData = reactive({
  firstName: '',
  lastName: '',
  email: '',
  phone: '',
  dateOfBirth: '',
  interestedPropertyId: '',
  desiredMoveInDate: '',
  monthlyIncome: '',
  employmentStatus: '',
  numberOfOccupants: 1,
  hasPets: '',
  smokingPolicy: 'non_smoker',
  additionalNotes: ''
})

// Computed properties
const minMoveInDate = computed(() => {
  const tomorrow = new Date()
  tomorrow.setDate(tomorrow.getDate() + 1)
  return tomorrow.toISOString().split('T')[0]
})

const canProceedToNext = computed(() => {
  switch (currentStep.value) {
    case 0:
      return formData.firstName && formData.lastName && formData.email && formData.dateOfBirth
    case 1:
      return formData.desiredMoveInDate && formData.monthlyIncome && formData.employmentStatus
    case 2:
      return formData.numberOfOccupants > 0
    default:
      return false
  }
})

const isFormValid = computed(() => {
  return canProceedToNext.value && Object.keys(errors).length === 0
})

// Methods
const loadAvailableProperties = async () => {
  try {
    const response = await propertyApi.getProperties({ status: 'available' })
    availableProperties.value = response.properties
  } catch (error) {
    console.error('Failed to load available properties:', error)
  }
}

const validateField = (field: string) => {
  delete errors[field]

  switch (field) {
    case 'firstName':
    case 'lastName':
      if (!formData[field]) {
        errors[field] = t('validation.required')
      }
      break
    case 'email':
      if (!formData.email) {
        errors.email = t('validation.required')
      } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.email)) {
        errors.email = t('validation.invalidEmail')
      }
      break
    case 'dateOfBirth':
      if (!formData.dateOfBirth) {
        errors.dateOfBirth = t('validation.required')
      } else {
        const age = calculateAge(formData.dateOfBirth)
        if (age < 18) {
          errors.dateOfBirth = t('validation.minimumAge')
        }
      }
      break
    case 'desiredMoveInDate':
      if (!formData.desiredMoveInDate) {
        errors.desiredMoveInDate = t('validation.required')
      }
      break
    case 'monthlyIncome':
      if (!formData.monthlyIncome) {
        errors.monthlyIncome = t('validation.required')
      } else if (Number(formData.monthlyIncome) < 0) {
        errors.monthlyIncome = t('validation.positiveNumber')
      }
      break
    case 'employmentStatus':
      if (!formData.employmentStatus) {
        errors.employmentStatus = t('validation.required')
      }
      break
    case 'numberOfOccupants':
      if (!formData.numberOfOccupants || formData.numberOfOccupants < 1) {
        errors.numberOfOccupants = t('validation.minimumOccupants')
      }
      break
  }
}

const calculateAge = (dateOfBirth: string): number => {
  const today = new Date()
  const birthDate = new Date(dateOfBirth)
  let age = today.getFullYear() - birthDate.getFullYear()
  const monthDiff = today.getMonth() - birthDate.getMonth()

  if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
    age--
  }

  return age
}

const nextStep = () => {
  if (canProceedToNext.value && currentStep.value < formSteps.length - 1) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const handleSubmit = async () => {
  // Validate all fields
  Object.keys(formData).forEach(field => {
    if (['firstName', 'lastName', 'email', 'dateOfBirth', 'desiredMoveInDate', 'monthlyIncome', 'employmentStatus', 'numberOfOccupants'].includes(field)) {
      validateField(field)
    }
  })

  if (!isFormValid.value) {
    return
  }

  try {
    isSubmitting.value = true

    const prospectData: CreateProspectRequest = {
      email: formData.email,
      first_name: formData.firstName,
      last_name: formData.lastName,
      phone_number: formData.phone,
      source: 'agent',
      ...(formData.interestedPropertyId && {
        interested_properties: [formData.interestedPropertyId]
      }),
      ...(formData.desiredMoveInDate && {
        desired_move_date: formData.desiredMoveInDate
      }),
      ...(formData.monthlyIncome && {
        budget_range: {
          min: { amount: Number(formData.monthlyIncome) * 12 * 0.25, currency: getDefaultCurrency() },
          max: { amount: Number(formData.monthlyIncome) * 12 * 0.35, currency: getDefaultCurrency() },
          currency: getDefaultCurrency()
        }
      }),
      notes: [
        formData.additionalNotes,
        `Employment: ${formData.employmentStatus}`,
        `Occupants: ${formData.numberOfOccupants}`,
        formData.hasPets ? `Pets: ${formData.hasPets}` : '',
        `Smoking: ${formData.smokingPolicy}`,
        formData.dateOfBirth ? `DOB: ${formData.dateOfBirth}` : ''
      ]
        .filter(Boolean)
        .join(' | ') || undefined,
      tags: [formData.employmentStatus, formData.smokingPolicy].filter(Boolean)
    }

    const newProspect = await prospectApi.createProspect(prospectData)
    emit('created', newProspect)
  } catch (error) {
    console.error('Failed to create prospect:', error)
    // Handle error - show notification
  } finally {
    isSubmitting.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadAvailableProperties()
})
</script>

<style scoped>
.modal-panel {
  @apply w-full max-w-4xl transform overflow-hidden rounded-2xl bg-white p-0 text-left align-middle shadow-xl transition-all;
}

.modal-header {
  @apply flex items-center justify-between p-6 border-b border-gray-200;
}

.header-content {
  @apply flex items-center space-x-4;
}

.header-icon {
  @apply flex items-center justify-center h-12 w-12 rounded-full bg-purple-100 flex-shrink-0;
}

.modal-title {
  @apply text-xl font-semibold text-gray-900;
}

.modal-subtitle {
  @apply mt-1 text-sm text-gray-600;
}

.close-button {
  @apply p-2 text-gray-400 hover:text-gray-600 rounded-lg hover:bg-gray-100 transition-colors;
}

.modal-content {
  @apply p-6;
}

/* Step Indicator */
.step-indicator {
  @apply flex items-center justify-between mb-8;
}

.step-item {
  @apply flex flex-col items-center space-y-2 flex-1;
}

.step-circle {
  @apply flex items-center justify-center h-8 w-8 rounded-full border-2 transition-colors;
}

.step-completed .step-circle {
  @apply bg-purple-600 border-purple-600 text-white;
}

.step-active .step-circle {
  @apply bg-white border-purple-600 text-purple-600;
}

.step-inactive .step-circle {
  @apply bg-white border-gray-300 text-gray-400;
}

.step-number {
  @apply text-sm font-medium;
}

.step-label {
  @apply text-sm font-medium text-center;
}

.step-completed .step-label {
  @apply text-purple-600;
}

.step-active .step-label {
  @apply text-purple-600;
}

.step-inactive .step-label {
  @apply text-gray-400;
}

/* Form Steps */
.form-steps {
  @apply min-h-[400px] mb-6;
}

.form-step {
  @apply space-y-6;
}

.step-title {
  @apply text-lg font-semibold text-gray-900 mb-4;
}

.form-grid {
  @apply grid grid-cols-1 md:grid-cols-2 gap-6;
}

.form-group-full {
  @apply md:col-span-2;
}

.form-group {
  @apply space-y-2;
}

.form-label {
  @apply block text-sm font-medium text-gray-700;
}

.form-input,
.form-select,
.form-textarea {
  @apply w-full px-3 py-2 border border-gray-300 rounded-lg shadow-sm;
  @apply focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-purple-500;
}

.form-input.error,
.form-select.error {
  @apply border-red-300 focus:ring-red-500 focus:border-red-500;
}

.form-textarea {
  @apply resize-none;
}

.radio-group {
  @apply flex space-x-6;
}

.radio-option {
  @apply flex items-center space-x-2;
}

.radio-input {
  @apply h-4 w-4 text-purple-600 border-gray-300 focus:ring-purple-500;
}

.radio-label {
  @apply text-sm text-gray-700;
}

.error-message {
  @apply text-sm text-red-600;
}

/* Form Actions */
.form-actions {
  @apply flex items-center justify-end space-x-3 pt-6 border-t border-gray-200;
}

/* Button Styles */
.btn {
  @apply px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-purple-600 text-white hover:bg-purple-700 focus:ring-purple-500 disabled:bg-gray-300 disabled:cursor-not-allowed;
}

.btn-secondary {
  @apply bg-gray-600 text-white hover:bg-gray-700 focus:ring-gray-500;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-purple-500;
}

.spinner {
  @apply inline-block h-4 w-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2;
}

/* Mobile Responsive */
@media (max-width: 768px) {
  .modal-panel {
    @apply max-w-full m-2 max-h-[90vh] overflow-y-auto;
  }

  .form-grid {
    @apply grid-cols-1;
  }

  .form-group-full {
    @apply col-span-1;
  }

  .step-indicator {
    @apply space-x-2;
  }

  .step-label {
    @apply text-xs;
  }

  .form-actions {
    @apply flex-col space-x-0 space-y-3;
  }

  .form-actions > .flex-1 {
    @apply hidden;
  }
}
</style>