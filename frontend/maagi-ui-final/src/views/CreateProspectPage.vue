<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import { prospectApi } from '@/services/prospectApi'
import { propertyApi } from '@/services/propertyApi'
import { prospectSchema } from '@/utils/validation'
import { normalizePhoneNumber } from '@/utils/phone'
import type { Property } from '@/types/property'
import { ArrowLeft, X, Plus, Lock } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import PhoneInputWithCountry from '@/components/owners/PhoneInputWithCountry.vue'

const router = useRouter()
const { t } = useTranslation()
const { record403Permission, isDenied } = useRolePermissions()

// Step management
const currentStep = ref(1)
const totalSteps = 5

// Data loading
const properties = ref<Property[]>([])
const isLoading = ref(true)
const isSubmitting = ref(false)

// Form validation with vee-validate
const { handleSubmit, errors } = useForm({
  validationSchema: toTypedSchema(prospectSchema),
  initialValues: {
    first_name: '',
    last_name: '',
    email: '',
    phone_number: '',
    interested_properties: [] as string[],
    desired_move_date: '',
    budget_range: undefined,
    source: 'unknown' as 'website' | 'agent' | 'referral' | 'walk_in' | 'social_media' | 'advertisement' | 'unknown',
    source_details: {},
    referrer_id: '',
    notes: '',
    tags: [] as string[],
  },
})

// Form fields with validation
const { value: firstName, errorMessage: firstNameError } = useField<string>('first_name')
const { value: lastName, errorMessage: lastNameError } = useField<string>('last_name')
const { value: email, errorMessage: emailError } = useField<string>('email')
const { value: phoneNumber, errorMessage: phoneNumberError } = useField<string>('phone_number')
const { value: interestedProperties, errorMessage: interestedPropertiesError } = useField<string[]>('interested_properties')
const { value: desiredMoveDate } = useField<string>('desired_move_date')
const { value: budgetRange } = useField<any>('budget_range')
const { value: source } = useField<string>('source')
// `referrer_id` stays in the form schema so the payload contract is intact,
// but no input renders for it any more — the manual UUID entry was confusing
// for operators (Serge feedback). If an internal-only screen wants to set it,
// re-add a useField binding there.
const { value: notes } = useField<string>('notes')
const { value: tags } = useField<string[]>('tags')

// Local state for UI
const selectedPropertyId = ref<string>('')
const budgetMinAmount = ref<string>('')
const budgetMaxAmount = ref<string>('')
const budgetCurrency = ref<string>('XOF')
const tagInput = ref<string>('')

const breadcrumbItems = computed(() => [
  { label: t('prospects.list.title', 'Prospect Management'), path: '/prospect-management' },
  { label: t('prospects.create.title', 'Create Prospect') },
])

// Step validation
const validateStep = (step: number): boolean => {
  switch (step) {
    case 1: // Basic Information
      return !!(
        firstName.value &&
        lastName.value &&
        email.value &&
        phoneNumber.value
      )
    case 2: // Property & Preferences (optional - can always proceed)
      return true
    case 3: // Budget & Source (optional - can always proceed)
      return true
    case 4: // Additional Info (optional - can always proceed)
      return true
    case 5: // Review (can proceed)
      return true
    default:
      return true
  }
}

const canProceedToNext = computed(() => {
  return validateStep(currentStep.value)
})

const nextStep = () => {
  if (canProceedToNext.value && currentStep.value < totalSteps) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
}

// Load properties — uses getLeasableProperties so we only show properties
// with an active rental engagement (Serge's mandate on issue #512). This
// keeps the dropdown clean of sale-only / unmanaged properties the prospect
// could never actually be assigned to.
const loadProperties = async () => {
  isLoading.value = true
  try {
    properties.value = await propertyApi.getLeasableProperties({ page_size: 100 })
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('properties:read')
    else console.error('Failed to load properties:', error)
    properties.value = []
  } finally {
    isLoading.value = false
  }
}

// Add property to interested properties
const addProperty = () => {
  if (selectedPropertyId.value && !interestedProperties.value.includes(selectedPropertyId.value)) {
    interestedProperties.value = [...interestedProperties.value, selectedPropertyId.value]
    selectedPropertyId.value = ''
  }
}

// Remove property from interested properties
const removeProperty = (propertyId: string) => {
  interestedProperties.value = interestedProperties.value.filter(id => id !== propertyId)
}

/**
 * Rich-text property option (PoC parity, issue #512 comment). Each row shows:
 *   • Title (or code if untitled)
 *   • Street/city line for visual disambiguation
 *   • Property code + type as a secondary description chip
 * Properties with the same name in different neighborhoods now read clearly.
 */
function buildPropertyLabel(p: Property): string {
  const title = (p.title || p.property_code || t('prospects.form.untitledProperty', 'Untitled property')).trim()
  const addr = p.address as { street?: string; city?: string; region?: string } | undefined
  const cityRaw = addr?.city || (p as Property & { city?: string }).city || ''
  const locality = [addr?.street, cityRaw, addr?.region].filter(Boolean).join(', ').trim()
  return locality ? `${title} — ${locality}` : title
}

function buildPropertyDescription(p: Property): string | undefined {
  const code = p.property_code
  const typeKey = p.property_type ? `features.properties.${p.property_type}` : ''
  const type = typeKey ? t(typeKey, { defaultValue: p.property_type ?? '' }) : ''
  const bits = [code, type].filter(Boolean) as string[]
  return bits.length ? bits.join(' · ') : undefined
}

const propertyOptions = computed(() =>
  properties.value.map((p) => ({
    value: p.id,
    label: buildPropertyLabel(p),
    description: buildPropertyDescription(p),
  }))
)

const getPropertyName = (propertyId: string) => {
  const property = properties.value.find(p => p.id === propertyId)
  return property ? buildPropertyLabel(property) : propertyId
}

// Add tag
const addTag = () => {
  if (tagInput.value.trim() && !tags.value.includes(tagInput.value.trim())) {
    tags.value = [...tags.value, tagInput.value.trim()]
    tagInput.value = ''
  }
}

// Remove tag
const removeTag = (tag: string) => {
  tags.value = tags.value.filter(t => t !== tag)
}

// Update budget range
const updateBudgetRange = () => {
  const range: any = {
    currency: budgetCurrency.value,
  }
  if (budgetMinAmount.value) {
    range.min = {
      amount: parseInt(budgetMinAmount.value),
      currency: budgetCurrency.value,
    }
  }
  if (budgetMaxAmount.value) {
    range.max = {
      amount: parseInt(budgetMaxAmount.value),
      currency: budgetCurrency.value,
    }
  }
  budgetRange.value = range
}

// Form submission handler
const onSubmit = handleSubmit(
  async (values) => {
    isSubmitting.value = true
    try {
      // Normalize phone number before sending
      const normalizedPhone = normalizePhoneNumber(values.phone_number)

      // Build budget range if amounts are provided
      let finalBudgetRange = values.budget_range
      if (budgetMinAmount.value || budgetMaxAmount.value) {
        finalBudgetRange = {
          currency: budgetCurrency.value,
        }
        if (budgetMinAmount.value) {
          finalBudgetRange.min = {
            amount: parseInt(budgetMinAmount.value),
            currency: budgetCurrency.value,
          }
        }
        if (budgetMaxAmount.value) {
          finalBudgetRange.max = {
            amount: parseInt(budgetMaxAmount.value),
            currency: budgetCurrency.value,
          }
        }
      }

      // Build payload
      const payload: any = {
        first_name: values.first_name,
        last_name: values.last_name,
        email: values.email,
        phone_number: normalizedPhone,
      }

      // Add optional fields only if they have values
      if (values.interested_properties && values.interested_properties.length > 0) {
        payload.interested_properties = values.interested_properties
      }
      if (values.desired_move_date) {
        payload.desired_move_date = new Date(values.desired_move_date).toISOString()
      }
      if (finalBudgetRange && (finalBudgetRange.min || finalBudgetRange.max)) {
        if (finalBudgetRange.currency) {
          payload.budget_range = finalBudgetRange
        } else {
          payload.budget_range = {
            ...finalBudgetRange,
            currency: budgetCurrency.value || 'XOF',
          }
        }
      }
      if (values.source && values.source !== 'unknown') {
        payload.source = values.source
      }
      if (values.referrer_id) {
        payload.referrer_id = values.referrer_id
      }
      if (values.notes) {
        payload.notes = values.notes
      }
      if (values.tags && values.tags.length > 0) {
        payload.tags = values.tags
      }

      await prospectApi.createProspect(payload)
      // Toast is fired by prospectApi.createProspect itself — don't double it
      // here (issue #510). The page only handles the 403 case explicitly so
      // we can record the permission for the lock overlay; the generic
      // failure toast is also already shown by the API layer.
      router.push('/prospect-management')
    } catch (error: unknown) {
      const err = error as { response?: { status?: number } }
      if (err?.response?.status === 403) {
        record403Permission('prospects:write')
      } else {
        console.error('Failed to create prospect:', error)
      }
    } finally {
      isSubmitting.value = false
    }
  },
  ({ errors }) => {
    const errorMessages = Object.entries(errors).map(([field, message]) => `${field}: ${message}`).join(', ')
      toast.error({
        key: 'toasts.prospect.validationFailed',
      fallback: errorMessages || 'Please fix the form errors',
      }, { timeout: 5000 })
  }
)

const handleCancel = async () => {
  const confirmed = await customConfirm(
    t('common.confirmCancel', 'All progress will be lost.'),
    {
      title: t('common.buttons.cancel', 'Cancel'),
      type: 'warning',
      confirmText: t('common.buttons.leave', 'Leave'),
      cancelText: t('common.buttons.stay', 'Stay'),
    }
  )
  if (confirmed) {
    router.push('/prospect-management')
  }
}

// Step labels
const stepLabels = computed(() => [
  t('prospects.create.steps.basicInfo', 'Basic Information'),
  t('prospects.create.steps.propertyPreferences', 'Property & Preferences'),
  t('prospects.create.steps.budgetSource', 'Budget & Source'),
  t('prospects.create.steps.additionalInfo', 'Additional Info'),
  t('prospects.create.steps.review', 'Review & Submit'),
])

onMounted(() => {
  loadProperties()
})
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Header -->
    <div
      class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4"
    >
      <PageHeader
        :title="t('prospects.create.title', 'Create Prospect')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <button
            @click="handleCancel"
            class="px-4 py-2 text-sm font-medium text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
        </template>
      </PageHeader>
    </div>

    <!-- Steps Container -->
    <div class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <Transition name="slide-fade" mode="out-in">
        <div :key="currentStep">
          <!-- Step 1: Basic Information -->
          <div v-if="currentStep === 1" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('prospects.create.steps.basicInfo', 'Basic Information') }}
            </h2>
            <p class="text-zinc-600">
              {{ t('prospects.create.steps.basicInfoDescription', 'Enter the prospect\'s basic contact information') }}
            </p>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('prospects.form.firstName', 'First Name') }} <span class="text-red-500">*</span>
              </label>
              <input
                v-model="firstName"
                type="text"
                :placeholder="t('prospects.form.firstNamePlaceholder', 'Enter first name')"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="firstNameError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
              />
              <p v-if="firstNameError" class="text-sm text-red-500 mt-1">{{ firstNameError }}</p>
            </div>

            <div>
                <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('prospects.form.lastName', 'Last Name') }} <span class="text-red-500">*</span>
              </label>
              <input
                v-model="lastName"
                type="text"
                :placeholder="t('prospects.form.lastNamePlaceholder', 'Enter last name')"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="lastNameError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
              />
              <p v-if="lastNameError" class="text-sm text-red-500 mt-1">{{ lastNameError }}</p>
            </div>
          </div>

          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.email', 'Email') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="email"
              type="email"
              :placeholder="t('prospects.form.emailPlaceholder', 'Enter email address')"
              class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
              :class="emailError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
            />
            <p v-if="emailError" class="text-sm text-red-500 mt-1">{{ emailError }}</p>
          </div>

          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.phone', 'Phone') }} <span class="text-red-500">*</span>
            </label>
            <PhoneInputWithCountry
              v-model="phoneNumber"
              required
            />
            <p v-if="phoneNumberError" class="text-sm text-red-500 mt-1">{{ phoneNumberError }}</p>
          </div>
          </div>

          <!-- Step 2: Property & Preferences -->
          <div v-if="currentStep === 2" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('prospects.create.steps.propertyPreferences', 'Property & Preferences') }}
            </h2>
            <p class="text-zinc-600">
              {{ t('prospects.create.steps.propertyPreferencesDescription', 'Select properties of interest and preferred move date') }}
            </p>

            <!-- Interested Properties (ask manager when no access to property list) -->
          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.interestedProperties', 'Interested Properties') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <div
              v-if="isDenied('properties:read')"
              class="flex items-center gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2.5 text-sm text-amber-800"
            >
              <Lock class="h-4 w-4 shrink-0 text-amber-600" aria-hidden />
              <span>{{ t('common.askManagerToSetUp', 'You don\'t have access to this. Ask your manager to set it up.') }}</span>
            </div>
            <template v-else>
              <div class="flex gap-2 mb-2">
                <SearchableSelect
                  v-model="selectedPropertyId"
                  :options="propertyOptions"
                  :placeholder="isLoading ? t('common.labels.loading', 'Loading properties...') : t('prospects.form.selectProperty', 'Select a property')"
                  :search-placeholder="t('prospects.form.searchProperty', 'Search properties...')"
                  :disabled="isLoading"
                  class="flex-1 min-w-0"
                />
                <button
                  type="button"
                  @click="addProperty"
                  :disabled="!selectedPropertyId || isLoading"
                  class="shrink-0 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  <Plus class="w-4 h-4" />
                </button>
              </div>
              <div v-if="interestedProperties.length > 0" class="flex flex-wrap gap-2 mt-2">
                <span
                  v-for="propertyId in interestedProperties"
                  :key="propertyId"
                  class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm bg-primary/10 text-primary border border-primary/20"
                >
                  {{ getPropertyName(propertyId) }}
                  <button
                    type="button"
                    @click="removeProperty(propertyId)"
                    class="hover:text-destructive transition-colors"
                  >
                    <X class="w-3 h-3" />
                  </button>
                </span>
              </div>
            </template>
          </div>

          <!-- Desired Move Date -->
          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.desiredMoveDate', 'Desired Move Date') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <DatePicker
              v-model="desiredMoveDate"
              :disable-past="true"
              :placeholder="t('prospects.form.selectDesiredMoveDate', 'Select desired move-in date')"
            />
          </div>
          </div>

          <!-- Step 3: Budget & Source -->
          <div v-if="currentStep === 3" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('prospects.create.steps.budgetSource', 'Budget & Source') }}
            </h2>
            <p class="text-zinc-600">
              {{ t('prospects.create.steps.budgetSourceDescription', 'Set budget range and source information') }}
            </p>

          <!-- Budget Range -->
          <div class="space-y-3">
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.budgetRange', 'Budget Range') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <div class="grid grid-cols-3 gap-2">
              <div>
                  <label class="block text-xs text-zinc-600 mb-1">{{ t('prospects.form.minAmount', 'Min Amount') }}</label>
                <input
                  v-model="budgetMinAmount"
                  @input="updateBudgetRange"
                  type="number"
                  min="0"
                  :placeholder="t('prospects.form.minAmountPlaceholder', 'Min')"
                  class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
                />
              </div>
              <div>
                  <label class="block text-xs text-zinc-600 mb-1">{{ t('prospects.form.maxAmount', 'Max Amount') }}</label>
                <input
                  v-model="budgetMaxAmount"
                  @input="updateBudgetRange"
                  type="number"
                  min="0"
                  :placeholder="t('prospects.form.maxAmountPlaceholder', 'Max')"
                  class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
                />
              </div>
              <div>
                  <label class="block text-xs text-zinc-600 mb-1">{{ t('prospects.form.currency', 'Currency') }}</label>
                <select
                  v-model="budgetCurrency"
                  @change="updateBudgetRange"
                  class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
                >
                  <option value="XOF">XOF</option>
                  <option value="USD">USD</option>
                  <option value="EUR">EUR</option>
                  <option value="GBP">GBP</option>
                </select>
              </div>
            </div>
          </div>

          <!-- Source -->
          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.source', 'Source') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <select
              v-model="source"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
            >
              <option value="unknown">{{ t('prospects.form.sourceUnknown', 'Unknown') }}</option>
              <option value="website">{{ t('prospects.form.sourceWebsite', 'Website') }}</option>
              <option value="agent">{{ t('prospects.form.sourceAgent', 'Agent') }}</option>
              <option value="referral">{{ t('prospects.form.sourceReferral', 'Referral') }}</option>
              <option value="walk_in">{{ t('prospects.form.sourceWalkIn', 'Walk In') }}</option>
              <option value="social_media">{{ t('prospects.form.sourceSocialMedia', 'Social Media') }}</option>
              <option value="advertisement">{{ t('prospects.form.sourceAdvertisement', 'Advertisement') }}</option>
            </select>
          </div>

          <!-- Referrer ID field removed (Serge feedback): operators were
               being asked to paste an internal UUID. The field stayed in the
               form model and payload so the API contract is unchanged — we
               just no longer surface it. If a future internal-only screen
               needs to set it, wire it from there. -->
          </div>

          <!-- Step 4: Additional Info -->
          <div v-if="currentStep === 4" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('prospects.create.steps.additionalInfo', 'Additional Info') }}
            </h2>
            <p class="text-zinc-600">
              {{ t('prospects.create.steps.additionalInfoDescription', 'Add tags and notes for this prospect') }}
            </p>

          <!-- Tags -->
          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.tags', 'Tags') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <div class="flex gap-2 mb-2">
              <input
                v-model="tagInput"
                @keyup.enter="addTag"
                type="text"
                :placeholder="t('prospects.form.tagsPlaceholder', 'Enter tag and press Enter')"
                class="flex-1 px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              />
              <button
                type="button"
                @click="addTag"
                :disabled="!tagInput.trim()"
                class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                <Plus class="w-4 h-4" />
              </button>
            </div>
            <div v-if="tags.length > 0" class="flex flex-wrap gap-2 mt-2">
              <span
                v-for="tag in tags"
                :key="tag"
                class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm bg-primary/10 text-primary border border-primary/20"
              >
                {{ tag }}
                <button
                  type="button"
                  @click="removeTag(tag)"
                  class="hover:text-destructive transition-colors"
                >
                  <X class="w-3 h-3" />
                </button>
              </span>
            </div>
          </div>

            <!-- Notes -->
          <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('prospects.form.notes', 'Notes') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <textarea
              v-model="notes"
                rows="4"
                :placeholder="t('prospects.form.notesPlaceholder', 'Add any notes about this prospect...')"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors resize-y"
            ></textarea>
            </div>
          </div>

          <!-- Step 5: Review & Submit -->
          <div v-if="currentStep === 5" class="space-y-8">
            <h2 class="text-3xl font-bold text-zinc-900">
              {{ t('prospects.create.steps.review', 'Review & Submit') }}
            </h2>
            <p class="text-zinc-600">
              {{ t('prospects.create.steps.reviewDescription', 'Review all information before creating the prospect') }}
            </p>

            <!-- Basic Information Review -->
            <div class="bg-white border border-zinc-200 rounded-lg p-6">
              <h3 class="text-lg font-semibold text-zinc-900 mb-4">
                {{ t('prospects.create.steps.basicInfo', 'Basic Information') }}
              </h3>
              <div class="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-zinc-600">{{ t('prospects.form.firstName', 'First Name') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">{{ firstName }}</span>
                </div>
                <div>
                  <span class="text-zinc-600">{{ t('prospects.form.lastName', 'Last Name') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">{{ lastName }}</span>
                </div>
                <div>
                  <span class="text-zinc-600">{{ t('prospects.form.email', 'Email') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">{{ email }}</span>
                </div>
                <div>
                  <span class="text-zinc-600">{{ t('prospects.form.phone', 'Phone') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">{{ phoneNumber }}</span>
                </div>
              </div>
            </div>

            <!-- Property & Preferences Review -->
            <div v-if="interestedProperties.length > 0 || desiredMoveDate" class="bg-white border border-zinc-200 rounded-lg p-6">
              <h3 class="text-lg font-semibold text-zinc-900 mb-4">
                {{ t('prospects.create.steps.propertyPreferences', 'Property & Preferences') }}
              </h3>
              <div class="space-y-2 text-sm">
                <div v-if="interestedProperties.length > 0">
                  <span class="text-zinc-600">{{ t('prospects.form.interestedProperties', 'Interested Properties') }}:</span>
                  <div class="mt-1 flex flex-wrap gap-2">
                    <span
                      v-for="propertyId in interestedProperties"
                      :key="propertyId"
                      class="px-2 py-1 bg-primary/10 text-primary rounded text-xs"
                    >
                      {{ getPropertyName(propertyId) }}
                    </span>
                  </div>
                </div>
                <div v-if="desiredMoveDate">
                  <span class="text-zinc-600">{{ t('prospects.form.desiredMoveDate', 'Desired Move Date') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">{{ desiredMoveDate }}</span>
                </div>
              </div>
            </div>

            <!-- Budget & Source Review -->
            <div v-if="(budgetMinAmount || budgetMaxAmount) || (source && source !== 'unknown')" class="bg-white border border-zinc-200 rounded-lg p-6">
              <h3 class="text-lg font-semibold text-zinc-900 mb-4">
                {{ t('prospects.create.steps.budgetSource', 'Budget & Source') }}
              </h3>
              <div class="space-y-2 text-sm">
                <div v-if="budgetMinAmount || budgetMaxAmount">
                  <span class="text-zinc-600">{{ t('prospects.form.budgetRange', 'Budget Range') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">
                    {{ budgetMinAmount || '0' }} - {{ budgetMaxAmount || '∞' }} {{ budgetCurrency }}
                  </span>
                </div>
                <div v-if="source && source !== 'unknown'">
                  <span class="text-zinc-600">{{ t('prospects.form.source', 'Source') }}:</span>
                  <span class="ml-2 font-medium text-zinc-900">
                    {{ source === 'website' ? t('prospects.form.sourceWebsite', 'Website') :
                       source === 'agent' ? t('prospects.form.sourceAgent', 'Agent') :
                       source === 'referral' ? t('prospects.form.sourceReferral', 'Referral') :
                       source === 'walk_in' ? t('prospects.form.sourceWalkIn', 'Walk In') :
                       source === 'social_media' ? t('prospects.form.sourceSocialMedia', 'Social Media') :
                       source === 'advertisement' ? t('prospects.form.sourceAdvertisement', 'Advertisement') :
                       source }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Additional Info Review -->
            <div v-if="tags.length > 0 || notes" class="bg-white border border-zinc-200 rounded-lg p-6">
              <h3 class="text-lg font-semibold text-zinc-900 mb-4">
                {{ t('prospects.create.steps.additionalInfo', 'Additional Info') }}
              </h3>
              <div class="space-y-2 text-sm">
                <div v-if="tags.length > 0">
                  <span class="text-zinc-600">{{ t('prospects.form.tags', 'Tags') }}:</span>
                  <div class="mt-1 flex flex-wrap gap-2">
                    <span
                      v-for="tag in tags"
                      :key="tag"
                      class="px-2 py-1 bg-primary/10 text-primary rounded text-xs"
                    >
                      {{ tag }}
                    </span>
                  </div>
                </div>
                <div v-if="notes">
                  <span class="text-zinc-600">{{ t('prospects.form.notes', 'Notes') }}:</span>
                  <p class="mt-1 text-zinc-900 whitespace-pre-wrap">{{ notes }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </div>

    <FormFixedFooter
      :left-label="t('common.buttons.back', 'Back')"
      :show-left="currentStep > 1"
      :right-label="
        isSubmitting
          ? t('prospects.create.submitting', 'Creating...')
          : currentStep === totalSteps
            ? t('prospects.create.submit', 'Create Prospect')
            : t('common.buttons.next', 'Next')
      "
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting || !canProceedToNext"
      :progress="{ totalSteps, currentStep }"
      @left-click="previousStep"
      @right-click="currentStep === totalSteps ? onSubmit() : nextStep()"
    />
  </div>
</template>

<style scoped>
.slide-fade-enter-active {
  transition: all 0.3s ease-out;
}

.slide-fade-leave-active {
  transition: all 0.3s ease-in;
}

.slide-fade-enter-from {
  transform: translateX(20px);
  opacity: 0;
}

.slide-fade-leave-to {
  transform: translateX(-20px);
  opacity: 0;
}
</style>
