<template>
  <div class="property-creation-wizard">
    <!-- Header with Step Indicator -->
    <div class="wizard-header mb-8">
      <h1 class="text-2xl font-bold text-gray-900 mb-2">
        {{ $t('properties.wizard.title') }}
      </h1>
      <p class="text-sm text-gray-600 mb-6">
        {{ $t('properties.wizard.description') }}
      </p>

      <!-- Step Progress Indicator -->
      <nav aria-label="Progress" class="mb-8">
        <ol role="list" class="flex items-center justify-between">
          <li
            v-for="(step, index) in steps"
            :key="step.id"
            :class="[
              index !== steps.length - 1 ? 'pr-8 sm:pr-20' : '',
              'relative'
            ]"
            class="flex-1"
          >
            <!-- Step Line (between steps) - positioned to align with circle centers -->
            <div
              v-if="index !== steps.length - 1"
              class="absolute left-0 right-0 top-5 flex items-center"
              aria-hidden="true"
            >
              <div
                :class="[
                  currentStepIndex > index ? 'bg-blue-600' : 'bg-gray-200',
                  'h-0.5 w-full'
                ]"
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
                canNavigateToStep(index) ? 'cursor-pointer hover:border-blue-500' : 'cursor-not-allowed',
                'relative flex h-10 w-10 items-center justify-center rounded-full border-2 transition-colors'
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
                  'text-sm font-semibold'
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
                  'text-xs sm:text-sm'
                ]"
              >
                {{ $t(`properties.wizard.steps.${step.id}.title`) }}
              </p>
            </div>
          </li>
        </ol>
      </nav>
    </div>

    <!-- Step Content -->
    <div class="wizard-content">
      <!-- Auto-save indicator -->
      <div v-if="autoSaveEnabled && lastSaved" class="mb-4 flex items-center justify-end text-sm text-gray-500">
        <ClockIcon class="h-4 w-4 mr-1" />
        <span>{{ $t('properties.wizard.lastSaved') }}: {{ formatTime(lastSaved) }}</span>
      </div>

      <!-- Step Forms -->
      <transition name="fade" mode="out-in">
        <component
          :is="currentStepComponent"
          :key="currentStep.id"
          v-model="formData"
          :errors="validationErrors"
          :preselected-owner-id="preselectedOwnerId"
          @update:model-value="handleFormUpdate"
          @valid="handleStepValidation"
          @edit-step="handleEditStep"
        />
      </transition>
    </div>

    <!-- Navigation Controls -->
    <div class="wizard-navigation mt-8 flex justify-between items-center border-t border-gray-200 pt-6">
      <!-- Left Actions -->
      <div class="flex space-x-3">
        <button
          v-if="currentStepIndex > 0"
          type="button"
          @click="previousStep"
          class="btn-outline flex items-center"
        >
          <ChevronLeftIcon class="h-5 w-5 mr-1" />
          {{ $t('common.back') }}
        </button>
      </div>

      <!-- Right Actions -->
      <div class="flex space-x-3">
        <!-- Save as Draft -->
        <button
          v-if="!isLastStep"
          type="button"
          @click="saveDraft"
          :disabled="isSaving"
          class="btn-outline text-gray-700"
        >
          <DocumentIcon class="h-5 w-5 mr-2" />
          {{ $t('properties.wizard.saveDraft') }}
        </button>

        <!-- Cancel -->
        <button
          type="button"
          @click="handleCancel"
          class="btn-outline text-red-600 hover:bg-red-50"
        >
          {{ $t('common.cancel') }}
        </button>

        <!-- Next / Submit -->
        <button
          v-if="!isLastStep"
          type="button"
          @click="nextStep"
          :disabled="!isCurrentStepValid"
          class="btn-primary flex items-center"
        >
          {{ $t('common.next') }}
          <ChevronRightIcon class="h-5 w-5 ml-1" />
        </button>

        <button
          v-else
          type="button"
          @click="submitProperty"
          :disabled="!isFormValid || isSubmitting"
          class="btn-primary flex items-center"
        >
          <span v-if="!isSubmitting">
            <CheckIcon class="h-5 w-5 mr-2 inline" />
            {{ $t('properties.wizard.submit') }}
          </span>
          <span v-else class="flex items-center">
            <svg class="animate-spin h-5 w-5 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ $t('properties.wizard.submitting') }}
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
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-yellow-100 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-yellow-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900">
                      {{ $t('properties.wizard.unsavedChanges.title') }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500">
                        {{ $t('properties.wizard.unsavedChanges.message') }}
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
                    {{ $t('properties.wizard.unsavedChanges.discard') }}
                  </button>
                  <button
                    type="button"
                    @click="saveDraftAndCancel"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:mt-0 sm:w-auto"
                  >
                    {{ $t('properties.wizard.unsavedChanges.saveDraft') }}
                  </button>
                  <button
                    type="button"
                    @click="showUnsavedWarning = false"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50 sm:mt-0 sm:w-auto"
                  >
                    {{ $t('common.cancel') }}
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
import { ref, computed, onMounted, onBeforeUnmount, watch, shallowRef } from 'vue'
import { useRouter, useRoute, onBeforeRouteLeave } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  CheckIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClockIcon,
  DocumentIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { usePropertyStore } from '@/stores/property'
import type { CreatePropertyRequest } from '@/types/property'

// Import step components
import PropertyBasicsForm from './forms/PropertyBasicsForm.vue'
import OwnerStructureForm from './forms/OwnerStructureForm.vue'
import PropertyFeaturesForm from './forms/PropertyFeaturesForm.vue'
import PropertyReviewForm from './forms/PropertyReviewForm.vue'

interface Props {
  ownerId?: string
}

const props = defineProps<Props>()

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const propertyStore = usePropertyStore()

// Wizard state
const currentStepIndex = ref(0)
const stepValidation = ref<Record<string, boolean>>({
  basics: false,
  ownerStructure: false,
  features: false,
  review: false
})
const validationErrors = ref<Record<string, string>>({})
const preselectedOwnerId = ref<string | undefined>(props.ownerId || (route.params.ownerId as string))

// Form data
const formData = ref<Partial<CreatePropertyRequest>>({
  title: '',
  description: '',
  type: '' as any,
  status: 'draft',
  ownerId: preselectedOwnerId.value || '',
  address: '',
  city: '',
  region: '',
  postalCode: '',
  bedrooms: 0,
  bathrooms: 0,
  area: 0,
  yearBuilt: new Date().getFullYear(),
  characteristics: {
    hasParking: false,
    hasGarden: false,
    hasBalcony: false,
    hasPool: false,
    hasElevator: false,
    hasAirConditioning: false,
    hasHeating: false,
    hasFireplace: false,
    hasBasement: false,
    hasAttic: false,
    furnished: false
  },
  images: [],
  // Multi-unit property fields
  isMultiUnit: false,
  ownershipModel: 'single_owner',
  units: []
})

// Auto-save
const autoSaveEnabled = ref(true)
const autoSaveInterval = ref<number | null>(null)
const lastSaved = ref<Date | null>(null)
const isSaving = ref(false)
const isSubmitting = ref(false)
const hasUnsavedChanges = ref(false)
const showUnsavedWarning = ref(false)

// Step definitions (4-step wizard: property is a physical asset, engagements handle purpose/financials)
const steps = [
  { id: 'basics', component: PropertyBasicsForm },
  { id: 'ownerStructure', component: OwnerStructureForm },
  { id: 'features', component: PropertyFeaturesForm },
  { id: 'review', component: PropertyReviewForm }
]

// Filter steps based on conditions
const activeSteps = computed(() => {
  // All steps are always active in the new combined flow
  // The ownerStructure step handles both owner selection and units internally
  return [...steps]
})

// Current step
const currentStep = computed(() => activeSteps.value[currentStepIndex.value])
const currentStepComponent = shallowRef(currentStep.value.component)

// Navigation helpers
const isFirstStep = computed(() => currentStepIndex.value === 0)
const isLastStep = computed(() => currentStepIndex.value === activeSteps.value.length - 1)
const isCurrentStepValid = computed(() => {
  const stepId = currentStep.value.id
  return stepValidation.value[stepId] === true
})
const isFormValid = computed(() => {
  return Object.values(stepValidation.value).every(v => v === true)
})

// Methods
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

function handleFormUpdate(data: Partial<CreatePropertyRequest>) {
  formData.value = { ...formData.value, ...data }
  hasUnsavedChanges.value = true
}

function handleStepValidation({ stepId, isValid, errors }: { stepId: string; isValid: boolean; errors?: Record<string, string> }) {
  stepValidation.value[stepId] = isValid
  if (errors) {
    validationErrors.value = { ...validationErrors.value, ...errors }
  }
}

function handleEditStep(stepIndex: number) {
  // Navigate to the specified step
  currentStepIndex.value = stepIndex
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

async function saveDraft() {
  if (isSaving.value) return

  isSaving.value = true
  try {
    // TODO: Implement draft save in property store
    // await propertyStore.createPropertyDraft(formData.value)
    lastSaved.value = new Date()
    hasUnsavedChanges.value = false

    // Show success notification
    // TODO: Add notification system
    console.log('Draft saved successfully')
  } catch (error) {
    console.error('Failed to save draft:', error)
    // TODO: Show error notification
  } finally {
    isSaving.value = false
  }
}

async function saveDraftAndCancel() {
  await saveDraft()
  showUnsavedWarning.value = false
  router.push({ name: 'properties-list' })
}

function handleCancel() {
  if (hasUnsavedChanges.value) {
    showUnsavedWarning.value = true
  } else {
    router.push({ name: 'properties-list' })
  }
}

function confirmCancel() {
  showUnsavedWarning.value = false
  router.push({ name: 'properties-list' })
}

async function submitProperty() {
  if (!isFormValid.value || isSubmitting.value) return

  isSubmitting.value = true
  try {
    const propertyData: CreatePropertyRequest = {
      ...formData.value as CreatePropertyRequest,
      status: 'available' // Change from draft to available on submit
    }

    const newProperty = await propertyStore.createProperty(propertyData)
    hasUnsavedChanges.value = false

    // Redirect to property detail page so user can add engagements
    router.push({ name: 'properties-detail', params: { id: newProperty.id } })
  } catch (error) {
    console.error('Failed to create property:', error)
    // TODO: Show error notification
  } finally {
    isSubmitting.value = false
  }
}

function formatTime(date: Date): string {
  return formatTimestamp(date, { format: { hour: 'numeric', minute: 'numeric', hour12: true } })
}

// Auto-save setup
function setupAutoSave() {
  if (autoSaveEnabled.value) {
    autoSaveInterval.value = window.setInterval(() => {
      if (hasUnsavedChanges.value && !isSaving.value && !isSubmitting.value) {
        saveDraft()
      }
    }, 30000) // Auto-save every 30 seconds
  }
}

function cleanupAutoSave() {
  if (autoSaveInterval.value) {
    clearInterval(autoSaveInterval.value)
    autoSaveInterval.value = null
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
onMounted(() => {
  setupAutoSave()

  // If owner is preselected, mark ownerStructure step as potentially valid
  // The actual validation will be done by the OwnerStructureForm component
  if (preselectedOwnerId.value) {
    formData.value.ownerId = preselectedOwnerId.value
  }
})

onBeforeUnmount(() => {
  cleanupAutoSave()
})

// Watch for step changes - update component when index OR activeSteps change
watch(
  [currentStepIndex, activeSteps],
  () => {
    const step = activeSteps.value[currentStepIndex.value]
    if (step) {
      currentStepComponent.value = step.component
    }
  },
  { immediate: true }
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
</style>
