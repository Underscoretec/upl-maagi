<template>
  <div class="lease-creation-wizard">
    <!-- Header with Step Indicator -->
    <div class="wizard-header mb-8">
      <h1 class="text-2xl font-bold text-gray-900 mb-2">
        {{ isEditMode ? t('leases.wizard.editTitle') : t('leases.wizard.title') }}
      </h1>
      <p class="text-sm text-gray-600 mb-6">
        {{ t('leases.wizard.description') }}
      </p>

      <!-- Step Progress Indicator -->
      <nav aria-label="Progress" class="mb-8">
        <ol role="list" class="flex items-center justify-between">
          <li
            v-for="(step, index) in steps"
            :key="step.id"
            :class="[index !== steps.length - 1 ? 'pr-8 sm:pr-20' : '', 'relative']"
            class="flex-1"
          >
            <!-- Step Line (between steps) -->
            <div
              v-if="index !== steps.length - 1"
              class="absolute left-0 right-0 top-5 flex items-center"
              aria-hidden="true"
            >
              <div
                :class="[currentStepIndex > index ? 'bg-blue-600' : 'bg-gray-200', 'h-0.5 w-full']"
              ></div>
            </div>

            <!-- Step Circle -->
            <button
              type="button"
              @click="canNavigateToStep(index) && goToStep(index)"
              :disabled="!canNavigateToStep(index)"
              :class="[
                currentStepIndex === index
                  ? 'border-blue-600 bg-white'
                  : currentStepIndex > index
                    ? 'bg-blue-600 border-blue-600'
                    : 'border-gray-300 bg-white',
                canNavigateToStep(index)
                  ? 'cursor-pointer hover:border-blue-500'
                  : 'cursor-not-allowed',
                'relative flex h-10 w-10 items-center justify-center rounded-full border-2 transition-colors',
              ]"
              :aria-current="currentStepIndex === index ? 'step' : undefined"
            >
              <span
                v-if="currentStepIndex > index"
                class="flex items-center justify-center text-white"
              >
                <CheckIcon class="h-5 w-5" />
              </span>
              <span
                v-else
                :class="[
                  currentStepIndex === index ? 'text-blue-600' : 'text-gray-500',
                  'text-sm font-semibold',
                ]"
              >
                {{ index + 1 }}
              </span>
            </button>

            <!-- Step Label -->
            <div class="mt-2 text-center">
              <p
                :class="[
                  currentStepIndex === index ? 'text-blue-600 font-semibold' : 'text-gray-500',
                  'text-xs sm:text-sm',
                ]"
              >
                {{ t(`leases.wizard.steps.${step.id}.title`) }}
              </p>
            </div>
          </li>
        </ol>
      </nav>
    </div>

    <!-- Step Content -->
    <div class="wizard-content">
      <!-- Loading State for Edit Mode -->
      <div v-if="isLoadingLease" class="text-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
      </div>

      <!-- Step Forms -->
      <transition v-else name="fade" mode="out-in">
        <component
          :is="currentStepComponent"
          :key="`${currentStep.id}-${isLoadingLease}`"
          :model-value="getStepModelValue(currentStep.id)"
          :errors="validationErrors"
          :is-edit-mode="isEditMode"
          :property-name="selectedPropertyName"
          :unit-name="selectedUnitName"
          :renter-name="selectedRenterName"
          @update:model-value="handleFormUpdate"
          @valid="handleStepValidation"
          @edit-step="handleEditStep"
        />
      </transition>
    </div>

    <!-- Navigation Controls -->
    <div
      class="wizard-navigation mt-8 flex justify-between items-center border-t border-gray-200 pt-6"
    >
      <!-- Left Actions -->
      <div class="flex space-x-3">
        <button
          v-if="currentStepIndex > 0"
          type="button"
          @click="previousStep"
          class="btn-outline flex items-center"
        >
          <ChevronLeftIcon class="h-5 w-5 mr-1" />
          {{ t('common.back') }}
        </button>
      </div>

      <!-- Right Actions -->
      <div class="flex space-x-3">
        <!-- Cancel -->
        <button
          type="button"
          @click="handleCancel"
          class="btn-outline text-red-600 hover:bg-red-50"
        >
          {{ t('common.cancel') }}
        </button>

        <!-- Next / Submit -->
        <button
          v-if="!isLastStep"
          type="button"
          @click="nextStep"
          :disabled="!isCurrentStepValid"
          class="btn-primary flex items-center"
        >
          {{ t('common.next') }}
          <ChevronRightIcon class="h-5 w-5 ml-1" />
        </button>

        <button
          v-else
          type="button"
          @click="submitLease"
          :disabled="!isFormValid || isSubmitting"
          class="btn-primary flex items-center"
        >
          <span v-if="!isSubmitting">
            <CheckIcon class="h-5 w-5 mr-2 inline" />
            {{ isEditMode ? t('leases.wizard.update') : t('leases.wizard.submit') }}
          </span>
          <span v-else class="flex items-center">
            <svg
              class="animate-spin h-5 w-5 mr-2"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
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
            {{ t('leases.wizard.submitting') }}
          </span>
        </button>
      </div>
    </div>

    <!-- Unsaved Changes Warning Modal -->
    <TransitionRoot :show="showUnsavedWarning" as="template">
      <Dialog as="div" class="relative z-50" @close="showUnsavedWarning = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div
            class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0"
          >
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel
                class="relative transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6"
              >
                <div class="sm:flex sm:items-start">
                  <div
                    class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-yellow-100 sm:mx-0 sm:h-10 sm:w-10"
                  >
                    <ExclamationTriangleIcon class="h-6 w-6 text-yellow-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900">
                      {{ t('leases.wizard.unsavedChanges.title') }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500">
                        {{ t('leases.wizard.unsavedChanges.message') }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    @click="confirmCancel"
                    class="inline-flex w-full justify-center rounded-md bg-red-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-red-500 sm:ml-3 sm:w-auto"
                  >
                    {{ t('leases.wizard.unsavedChanges.discard') }}
                  </button>
                  <button
                    type="button"
                    @click="showUnsavedWarning = false"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:mt-0 sm:w-auto"
                  >
                    {{ t('common.cancel') }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, shallowRef } from 'vue'
import { useRouter, onBeforeRouteLeave } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  CheckIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ExclamationTriangleIcon,
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { useLeaseStore } from '@/stores/leaseStore'
import { useToast } from '@/composables/useToast'
import type { CreateLeaseRequest, LeaseTerms, RentalFees } from '@/types/lease'

// Import step components
import LeaseBasicInfoForm from './forms/LeaseBasicInfoForm.vue'
import LeaseTermsForm from './forms/LeaseTermsForm.vue'
import LeasePartiesForm from './forms/LeasePartiesForm.vue'
import LeaseReviewForm from './forms/LeaseReviewForm.vue'
import LeaseFeeManager from '@/components/leases/LeaseFeeManager.vue'

interface Props {
  leaseId?: string
  propertyId?: string
  unitId?: string
  renterId?: string
  prospectId?: string
  // When true, the wizard does not persist or navigate on submit — it emits the
  // assembled lease payload for the parent to route (e.g. a prospect's
  // create_lease transition) and emits `cancel` on dismissal. The parent owns
  // the success/error UX and closing the wizard.
  externalSubmit?: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'submit', payload: CreateLeaseRequest): void
  (e: 'cancel'): void
}>()

const { t } = useI18n()
const router = useRouter()
const leaseStore = useLeaseStore()
const toast = useToast()

// Wizard state
const currentStepIndex = ref(0)
const stepValidation = ref<Record<string, boolean>>({
  basicInfo: false,
  terms: true, // Terms are optional, so always valid by default
  fees: true, // Fees are optional, so always valid by default
  parties: false,
  review: true, // Review is always valid
})
const validationErrors = ref<Record<string, string>>({})

// Edit mode
const isEditMode = computed(() => !!props.leaseId)

// Form data
const formData = ref<Partial<CreateLeaseRequest>>({
  propertyId: props.propertyId || '',
  unitId: props.unitId || '',
  renterId: props.renterId || '',
  prospectId: props.prospectId || undefined,
  type: '' as any,
  status: 'draft',
  startDate: '',
  endDate: '',
  rentAmount: 0,
  securityDeposit: 0,
  paymentDay: 1,
  sendPortalInvite: false,
  terms: {
    duration: 12,
    autoRenewal: false,
    noticePeriod: 30,
    rentIncreaseRate: 0,
    rentIncreaseFrequency: 'annual',
    lateFeeAmount: 0,
    lateFeeGracePeriod: 5,
    utilities: {
      included: [],
      tenantResponsible: [],
    },
    maintenance: {
      landlordResponsible: [],
      tenantResponsible: [],
    },
    pets: {
      allowed: false,
      deposit: 0,
      monthlyFee: 0,
      restrictions: [],
    },
    subletting: {
      allowed: false,
      requiresApproval: true,
    },
    parkingSpaces: 0,
    storageUnit: false,
  },
  fees: {
    oneTimeFees: [],
    recurringFees: [],
  } as RentalFees,
  parties: [],
})

// Display names for review
const selectedPropertyName = ref('')
const selectedUnitName = ref('')
const selectedRenterName = ref('')

// Submission state
const isSubmitting = ref(false)
const isLoadingLease = ref(!!props.leaseId) // Start loading if editing
const hasUnsavedChanges = ref(false)
const showUnsavedWarning = ref(false)

// Step definitions
// Party-first order per the consolidation proposal (flows A/B): choose/enter the
// renter (or carried-in prospect) BEFORE property/unit and terms.
const steps = [
  { id: 'parties', component: LeasePartiesForm },
  { id: 'basicInfo', component: LeaseBasicInfoForm },
  { id: 'terms', component: LeaseTermsForm },
  { id: 'fees', component: LeaseFeeManager },
  { id: 'review', component: LeaseReviewForm },
]

// Current step
const currentStep = computed(() => steps[currentStepIndex.value])
const currentStepComponent = shallowRef(currentStep.value.component)

// Navigation helpers
const isFirstStep = computed(() => currentStepIndex.value === 0)
const isLastStep = computed(() => currentStepIndex.value === steps.length - 1)
const isCurrentStepValid = computed(() => {
  const stepId = currentStep.value.id
  return stepValidation.value[stepId] === true
})
const isFormValid = computed(() => {
  // For form submission, we need basicInfo and parties to be valid
  return stepValidation.value.basicInfo && stepValidation.value.parties
})

// Methods
function getStepModelValue(stepId: string) {
  if (stepId === 'terms') {
    return formData.value.terms || {}
  }
  if (stepId === 'fees') {
    return formData.value.fees || { oneTimeFees: [], recurringFees: [] }
  }
  return formData.value
}

function canNavigateToStep(index: number): boolean {
  // Can always go back
  if (index < currentStepIndex.value) {
    return true
  }

  // Can go forward only if current step is valid
  if (index === currentStepIndex.value + 1) {
    return isCurrentStepValid.value
  }

  // Can't skip steps
  return false
}

function goToStep(index: number) {
  if (canNavigateToStep(index)) {
    currentStepIndex.value = index
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function previousStep() {
  if (!isFirstStep.value) {
    currentStepIndex.value--
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function nextStep() {
  if (!isLastStep.value && isCurrentStepValid.value) {
    currentStepIndex.value++
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function handleFormUpdate(data: Partial<CreateLeaseRequest> | LeaseTerms | RentalFees) {
  const stepId = currentStep.value.id

  if (stepId === 'terms') {
    formData.value.terms = data as LeaseTerms
  } else if (stepId === 'fees') {
    formData.value.fees = data as RentalFees
  } else {
    // Extract display name metadata from child forms before merging
    const { _propertyName, _unitName, _renterName, _renterType, ...formFields } = data as any
    if (_propertyName !== undefined) selectedPropertyName.value = _propertyName
    if (_unitName !== undefined) selectedUnitName.value = _unitName
    if (_renterName !== undefined) selectedRenterName.value = _renterName
    void _renterType
    formData.value = { ...formData.value, ...formFields }
  }

  hasUnsavedChanges.value = true
}

function handleStepValidation(isValid: boolean) {
  const stepId = currentStep.value.id
  stepValidation.value[stepId] = isValid
}

function handleEditStep(stepIndex: number) {
  currentStepIndex.value = stepIndex
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function dismissWizard() {
  // In external-submit mode the parent owns the surrounding modal, so dismissal
  // is an emit; standalone, the wizard navigates back to the leases list.
  if (props.externalSubmit) {
    emit('cancel')
  } else {
    router.push({ name: 'leases' })
  }
}

function handleCancel() {
  if (hasUnsavedChanges.value) {
    showUnsavedWarning.value = true
  } else {
    dismissWizard()
  }
}

function confirmCancel() {
  showUnsavedWarning.value = false
  hasUnsavedChanges.value = false // Reset this so navigation guard allows leaving
  dismissWizard()
}

async function submitLease() {
  if (!isFormValid.value || isSubmitting.value) return

  isSubmitting.value = true
  try {
    // Use the status selected in step 1; only default to 'draft' if not set
    const leaseStatus = formData.value.status || 'draft'

    const leaseData: CreateLeaseRequest = {
      propertyId: formData.value.propertyId!,
      unitId: formData.value.unitId!, // Unit is now required
      // Party — exactly one of these is set by the unified Parties step.
      renterId: formData.value.renterId || undefined, // existing renter / draft
      newRenter: formData.value.newRenter || undefined, // inline new party
      prospectId: formData.value.prospectId || undefined, // approved prospect
      type: formData.value.type!,
      compositionChoice: formData.value.compositionChoice || undefined,
      commissionOverride: formData.value.commissionOverride || undefined,
      status: leaseStatus,
      startDate: formData.value.startDate!,
      endDate: formData.value.endDate!,
      rentAmount: formData.value.rentAmount!,
      securityDeposit: formData.value.securityDeposit || 0,
      depositCustody: formData.value.depositCustody || undefined,
      paymentDay: formData.value.paymentDay || 1,
      sendPortalInvite: formData.value.sendPortalInvite ?? false,
      terms: formData.value.terms!,
      fees: formData.value.fees,
      parties: formData.value.parties,
    }

    // External-submit mode (e.g. a prospect's create_lease transition): hand the
    // assembled payload to the parent and let it persist, report, and close the
    // wizard. The wizard itself neither calls the store nor navigates.
    if (props.externalSubmit) {
      hasUnsavedChanges.value = false
      emit('submit', leaseData)
      return
    }

    if (isEditMode.value && props.leaseId) {
      await leaseStore.updateLease(props.leaseId, leaseData)
    } else {
      await leaseStore.createLease(leaseData)
    }

    hasUnsavedChanges.value = false
    toast.success(
      isEditMode.value ? t('leases.messages.updateSuccess') : t('leases.messages.createSuccess'),
    )
    router.push({ name: 'leases' })
  } catch (error: any) {
    console.error('Failed to save lease:', error)
    // Show user-facing error toast
    const errorMessage = error?.response?.data?.message || error?.message || 'Unknown error'
    toast.error(
      isEditMode.value
        ? t('leases.errors.updateFailed') + ': ' + errorMessage
        : t('leases.errors.createFailed') + ': ' + errorMessage,
    )
  } finally {
    isSubmitting.value = false
  }
}

async function loadLeaseForEdit() {
  if (!props.leaseId) return

  isLoadingLease.value = true
  try {
    const lease = await leaseStore.fetchLeaseById(props.leaseId)
    if (lease) {
      // Format dates for HTML date input (YYYY-MM-DD)
      const formatDate = (dateStr: string) => {
        if (!dateStr) return ''
        const date = new Date(dateStr)
        return date.toISOString().split('T')[0]
      }

      formData.value = {
        propertyId: lease.propertyId,
        unitId: lease.unitId,
        renterId: lease.renterId || lease.tenantId,
        type: lease.type,
        status: lease.status || 'draft',
        startDate: formatDate(lease.startDate),
        endDate: formatDate(lease.endDate),
        rentAmount: lease.rentAmount,
        securityDeposit: lease.securityDeposit,
        paymentDay: lease.paymentDay,
        terms: lease.terms,
        fees: lease.recurringCharges?.length
          ? {
              oneTimeFees: [],
              recurringFees: lease.recurringCharges.map((c) => ({
                name: c.name,
                amount: c.amount,
                feeType: 'recurring' as const,
                frequency: (c.frequency || 'monthly') as any,
                mandatory: true,
                refundable: false,
              })),
            }
          : { oneTimeFees: [], recurringFees: [] },
        parties: lease.parties,
      }

      // Set display names from loaded lease
      // Note: Backend should ideally include property_name and unit_number in lease response
      selectedPropertyName.value =
        lease.propertyName || lease.propertyAddress || t('leases.unknownProperty')
      selectedUnitName.value = lease.unitNumber || t('leases.unit')
      selectedRenterName.value = titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t) || t('leases.unknownRenter')

      // Mark steps as valid since we loaded existing data
      stepValidation.value.basicInfo = true
      stepValidation.value.parties = true
    }
  } catch (error) {
    console.error('Failed to load lease:', error)
    router.push({ name: 'leases' })
  } finally {
    isLoadingLease.value = false
  }
}

// Navigation guard
onBeforeRouteLeave((to, from, next) => {
  if (hasUnsavedChanges.value && !showUnsavedWarning.value) {
    showUnsavedWarning.value = true
    next(false)
  } else {
    next()
  }
})

// Lifecycle hooks
onMounted(async () => {
  if (isEditMode.value) {
    await loadLeaseForEdit()
  }
})

// Watch for step changes
watch(
  currentStepIndex,
  () => {
    const step = steps[currentStepIndex.value]
    if (step) {
      currentStepComponent.value = step.component
    }
  },
  { immediate: true },
)
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.btn-primary {
  @apply px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed;
}

.btn-outline {
  @apply px-4 py-2 border border-gray-300 rounded-md hover:bg-gray-50;
}
</style>
