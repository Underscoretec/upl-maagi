<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { CheckCircle, AlertCircle, User, MapPin, Briefcase, Phone, Heart, Home } from 'lucide-vue-next'
import { renterApi } from '@/services/renterApi'
import { propertyApi } from '@/services/propertyApi'
import { leaseApi, getLeaseDisplayLabel, type Lease } from '@/services/leaseApi'
import type { CreateRenterInput, RenterAddress } from '@/types/renter'
import type { Property } from '@/types'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import Input from '@/components/ui/input/Input.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'
import { normalizePhoneNumber } from '@/utils/phone'
import { useToast } from '@/composables/useToast'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useFeatureFlags } from '@/composables/useFeatureFlags'
import { useOnboardingTourStore } from '@/stores/onboardingTour'

const router = useRouter()
const { prospectManagementEnabled } = useFeatureFlags()
const { t } = useTranslation()
const toast = useToast()
const { record403Permission } = useRolePermissions()

const countryOptions = [
  { value: 'Côte d\'Ivoire', label: 'Côte d\'Ivoire' },
  { value: 'Senegal', label: 'Sénégal' },
  { value: 'Ghana', label: 'Ghana' },
  { value: 'Nigeria', label: 'Nigeria' },
  { value: 'Mali', label: 'Mali' },
  { value: 'Burkina Faso', label: 'Burkina Faso' },
  { value: 'Benin', label: 'Bénin' },
  { value: 'Togo', label: 'Togo' },
  { value: 'Niger', label: 'Niger' },
  { value: 'Guinea', label: 'Guinea' },
  { value: 'Cameroon', label: 'Cameroun' },
  { value: 'France', label: 'France' },
  { value: 'United States', label: 'United States' },
  { value: 'United Kingdom', label: 'United Kingdom' },
  { value: 'Canada', label: 'Canada' },
  { value: 'Other', label: 'Other' },
]

const relationshipOptions = [
  { value: 'spouse', labelKey: 'renters.onboarding.emergencyContact.relationships.spouse', fallback: 'Spouse' },
  { value: 'parent', labelKey: 'renters.onboarding.emergencyContact.relationships.parent', fallback: 'Parent' },
  { value: 'child', labelKey: 'renters.onboarding.emergencyContact.relationships.child', fallback: 'Child' },
  { value: 'sibling', labelKey: 'renters.onboarding.emergencyContact.relationships.sibling', fallback: 'Sibling' },
  { value: 'friend', labelKey: 'renters.onboarding.emergencyContact.relationships.friend', fallback: 'Friend' },
  { value: 'colleague', labelKey: 'renters.onboarding.emergencyContact.relationships.colleague', fallback: 'Colleague' },
  { value: 'guardian', labelKey: 'renters.onboarding.emergencyContact.relationships.guardian', fallback: 'Guardian' },
  { value: 'other', labelKey: 'renters.onboarding.emergencyContact.relationships.other', fallback: 'Other' },
]

// Step management
const currentStep = ref(1)
const totalSteps = 7 // Added one step for renter type and property selection

// Renter type and lease selection (lease required to attach renter; backend readonly — use AddLeaseParty)
const renterCategory = ref<'existing' | 'prospective'>('existing')
const selectedPropertyId = ref<string>('')
const selectedLeaseId = ref<string>('')
const properties = ref<Property[]>([])
const draftLeases = ref<Lease[]>([])
const isLoadingProperties = ref(false)
const isLoadingLeases = ref(false)

// Form data - property_id and status are handled separately, not part of CreateRenterInput
const formData = reactive<CreateRenterInput & { property_id?: string; status?: string }>({
  first_name: '',
  last_name: '',
  email: '',
  phone: '',
  renter_type: 'individual',
  company_name: '',
  tax_id: '',
  address: {
    street: '',
    city: '',
    district: '',
    region: '',
    country: '',
    postal_code: '',
  } as RenterAddress,
  date_of_birth: '' as string,
  nationality: '',
  id_type: '',
  id_number: '',
  id_expiry: '',
  employment_status: '',
  employer_name: '',
  employer_phone: '',
  monthly_income: 0,
  income_currency: 'XOF',
  emergency_contact: {
    name: '',
    relationship: '',
    phone: '',
    email: '',
  },
  preferences: {
    property_types: [],
    max_budget: 0,
    budget_currency: 'XOF',
    preferred_locations: [],
    move_in_date: '' as string,
    lease_duration: 12,
    number_of_occupants: 1,
    has_pets: false,
    pet_details: '',
  } as CreateRenterInput['preferences'],
  property_id: '',
  lease_id: '', // Required for attach: after create we call AddLeaseParty(lease_id, renter_id, primary_renter)
  status: 'active', // Default to active for existing renters
})

// Computed properties for v-model compatibility
const dateOfBirth = computed({
  get: () => formData.date_of_birth || '',
  set: (value: string) => {
    formData.date_of_birth = value
  },
})

const moveInDate = computed({
  get: () => formData.preferences?.move_in_date || '',
  set: (value: string) => {
    if (formData.preferences) {
      formData.preferences.move_in_date = value
    }
  },
})

// UI state
const isSubmitting = ref(false)
const showSuccess = ref(false)
const showError = ref(false)
const errorMessage = ref('')

// Load properties and draft leases (lease required to attach renter)
const loadProperties = async () => {
  isLoadingProperties.value = true
  try {
    properties.value = await propertyApi.getLeasableProperties()
  } catch (error) {
    console.error('Failed to load properties:', error)
    toast.error({
      key: 'renters.onboarding.errors.loadProperties',
      fallback: 'Failed to load properties',
    })
  } finally {
    isLoadingProperties.value = false
  }
}

const loadDraftLeases = async () => {
  isLoadingLeases.value = true
  try {
    const { leases } = await leaseApi.listLeases({ status: 'draft', page_size: 100 })
    draftLeases.value = leases || []
  } catch (error) {
    console.error('Failed to load draft leases:', error)
    toast.error({
      key: 'renters.onboarding.errors.loadLeases',
      fallback: 'Failed to load draft leases',
    })
  } finally {
    isLoadingLeases.value = false
  }
}

onMounted(() => {
  Promise.all([loadProperties(), loadDraftLeases()])
})

// When prospect module is off, only allow existing renter
watch(prospectManagementEnabled, (enabled) => {
  if (!enabled && renterCategory.value === 'prospective') {
    renterCategory.value = 'existing'
  }
}, { immediate: true })

// Watch renter category to update status
watch(renterCategory, (category) => {
  if (category === 'existing') {
    formData.status = 'active'
  } else {
    formData.status = 'pending'
  }
})

// Watch property and lease selection
watch(selectedPropertyId, (propertyId) => {
  formData.property_id = propertyId
})
watch(selectedLeaseId, (leaseId) => {
  formData.lease_id = leaseId
})

// Validation for each step
const validateStep = (step: number): boolean => {
  switch (step) {
    case 1: // Renter Type & Lease (lease required to attach renter; no renter without a lease)
      return !!selectedLeaseId.value
    case 2: // Personal Information
      return !!(
        formData.first_name &&
        formData.last_name &&
        formData.email &&
        formData.phone
      )
    case 3: // Address
      return !!(
        formData.address &&
        formData.address.street &&
        formData.address.city &&
        formData.address.country
      )
    case 4: // Employment & Income
      return !!(
        formData.employment_status
      )
    case 5: // Emergency Contact
      return !!(
        formData.emergency_contact &&
        formData.emergency_contact.name &&
        formData.emergency_contact.phone
      )
    case 6: // Preferences (optional)
      return true
    case 7: // Review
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
    router.push('/renter-management')
  }
}

// Backend POST /rental/renters (CreateRenterProfileRequest) payload and options:
// - user_id (optional; we send a new UUID)
// - renter_type: "individual" | "company" | "association" | "government" (default individual)
// - first_name, last_name (required for individual)
// - company_name, registration_number, contact_person_name (for non-individual)
// - email (required), phone (required), secondary_phone, date_of_birth
// Follow-up: PUT /rental/renters/:id/financial, PUT .../preferences, POST .../references (done by renterApi.createRenter).
// "Existing" vs "Prospective" is frontend-only (status active/pending); not in create payload.
const handleComplete = async () => {
  isSubmitting.value = true

  try {
    // Prepare data asynchronously
    const prepareDataPromise = new Promise<void>((resolve) => {
      // Clean up empty fields
      if (formData.renter_type === 'individual') {
        delete formData.company_name
        delete formData.tax_id
      }
      resolve()
    })

    await prepareDataPromise

    // Normalize phone numbers before sending (remove formatting characters). Do not send lease_id to API.
    const { lease_id: _leaseId, ...restForm } = formData
    const normalizedFormData: CreateRenterInput = {
      ...restForm,
      phone: normalizePhoneNumber(formData.phone),
      employer_phone: formData.employer_phone ? normalizePhoneNumber(formData.employer_phone) : undefined,
    }

    // Only include emergency_contact if all required fields are present
    if (
      formData.emergency_contact &&
      formData.emergency_contact.name &&
      formData.emergency_contact.relationship &&
      formData.emergency_contact.phone
    ) {
      normalizedFormData.emergency_contact = {
        name: formData.emergency_contact.name,
        relationship: formData.emergency_contact.relationship,
        phone: normalizePhoneNumber(formData.emergency_contact.phone),
        email: formData.emergency_contact.email || undefined,
      }
    }

    // Create renter asynchronously
    // Note: property_id and status are handled separately if needed by the API
    const renterPromise = renterApi.createRenter(normalizedFormData)

    // Wait for creation
    const renter = await renterPromise

    if (formData.lease_id && renter?.id) {
      try {
        await leaseApi.addLeaseParty(formData.lease_id, {
          renter_id: renter.id,
          role: 'primary_renter',
        })
        toast.success({
          key: 'renters.onboarding.success.addedToLease',
          fallback: 'Renter added to the lease. They will appear under the lease parties and on their profile.',
        })
      } catch (err) {
        console.error('Failed to attach renter to lease:', err)
        toast.error({
          key: 'renters.onboarding.errors.attachToLease',
          fallback: 'Renter created but could not be attached to the lease. You can add them from the lease detail page.',
        })
      }
    }

    // Mark onboarding tour step complete
    useOnboardingTourStore().markStepComplete('add-renter')

    // Show success modal with appropriate message
    showSuccess.value = true

    // For existing renters, mention that activation email was sent
    if (renterCategory.value === 'existing') {
      toast.success({
        key: 'renters.onboarding.success.existing',
        fallback: 'Renter created and account activated. Activation email has been sent.',
      })
    } else {
      toast.success({
        key: 'renters.onboarding.success.prospective',
        fallback: 'Prospective renter created. Account will be activated after screening and first invoice is issued.',
      })
    }
  } catch (error: unknown) {
    const apiError = error as {
      response?: {
        status?: number
        data?: { message?: string; error?: string; errors?: Record<string, string[]> }
      }
      message?: string
    }
    if (apiError?.response?.status === 403) {
      record403Permission('renters:write')
      errorMessage.value = t('common.noPermissionForAction', 'You don\'t have permission to perform this action.')
    } else {
      console.error(' Failed to create renter:', error)
      let errorDetails = 'Failed to create renter. Please try again.'
      if (error && typeof error === 'object') {
        if (apiError.response?.data?.message) {
          errorDetails = apiError.response.data.message
        } else if (apiError.response?.data?.error) {
          errorDetails = apiError.response.data.error
        } else if (apiError.response?.data?.errors) {
          const errors = apiError.response.data.errors
          const errorList = Object.entries(errors)
            .map(
              ([field, messages]) =>
                `${field}: ${Array.isArray(messages) ? messages.join(', ') : messages}`,
            )
            .join('\n')
          errorDetails = `Validation errors:\n${errorList}`
        } else if (apiError.message) {
          errorDetails = apiError.message
        }
      } else if (error instanceof Error) {
        errorDetails = error.message
      }
      errorMessage.value = errorDetails
    }
    showError.value = true
  } finally {
    isSubmitting.value = false
  }
}

const closeSuccessModal = () => {
  showSuccess.value = false
  router.push('/renter-management')
}

const closeErrorModal = () => {
  showError.value = false
  errorMessage.value = ''
}

// Computed property for step labels
const stepLabels = computed(() => [
  t('renters.onboarding.step0', 'Select Lease'),
  t('renters.onboarding.step1', 'Personal Information'),
  t('renters.onboarding.step2', 'Address'),
  t('renters.onboarding.step3', 'Employment & Income'),
  t('renters.onboarding.step4', 'Emergency Contact'),
  t('renters.onboarding.step5', 'Preferences'),
  t('renters.onboarding.step6', 'Review'),
])
</script>

<template>
  <div class="bg-zinc-50">
    <!-- Header -->
    <div
      class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6 pb-4 flex items-center justify-between"
    >
      <PageTitle
        :title="t('renters.onboarding.title')"
        size="md"
      >
        <template #actions>
          <button
            @click="handleCancel"
            class="px-4 py-2 text-sm font-medium text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
          >
            {{ t('common.buttons.cancel') }}
          </button>
        </template>
      </PageTitle>
    </div>

    <!-- Main Content Area -->
    <div class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <Transition name="step-fade" mode="out-in">
        <!-- Step 1: Select a draft lease (required — no renter without a lease) -->
        <div v-if="currentStep === 1" :key="1">
          <h2 data-tour="add-renter" class="text-xl font-semibold text-zinc-900 mb-6">
            {{ t('renters.onboarding.step0Lease', 'Select a lease') }}
          </h2>

          <div class="space-y-6">
            <!-- "Prospective Renter" path intentionally removed (Serge): the
                 product no longer surfaces prospective onboarding here.
                 Prospects live in the Prospect Management flow which has its
                 own approve → record_payment → create_lease path; activating a
                 renter from this screen is for the "existing renter" case
                 only. We keep `renterCategory` pinned to 'existing' in the
                 watcher above so any downstream branching stays valid. -->

            <!-- Lease Selection (required — renter will be attached to this draft lease) -->
            <div>
              <label class="block text-sm font-medium text-zinc-700 mb-2">
                {{ t('renters.onboarding.lease', 'Lease') }}
                <RequiredField :required="true" />
              </label>
              <SearchableSelect
                v-model="selectedLeaseId"
                :options="
                  draftLeases.map((lease) => ({
                    value: lease.id,
                    label: getLeaseDisplayLabel(lease),
                  }))
                "
                :placeholder="t('renters.onboarding.selectLease', 'Select a draft lease')"
                :loading="isLoadingLeases"
              />
              <p class="mt-1 text-sm text-zinc-500">
                {{ t('renters.onboarding.leaseHint', 'Create a draft lease first from Leases if none appear. This renter will be attached to the selected lease.') }}
              </p>
              <p v-if="!selectedLeaseId" class="mt-1 text-sm text-red-500">
                {{ t('renters.onboarding.leaseRequired', 'Please select a draft lease') }}
              </p>
            </div>
          </div>
        </div>

        <!-- Step 2: Personal Information -->
        <div v-else-if="currentStep === 2" :key="2">
        <h2 class="text-xl font-semibold text-zinc-900 mb-6">
          {{ t('renters.onboarding.step1', 'Personal Information') }}
        </h2>

        <div class="space-y-6">
          <!-- Renter Type -->
          <div>
            <label class="block text-sm font-medium text-zinc-700 mb-2">
              {{ t('renters.onboarding.personalInfo.renterType') }}
            </label>
            <div class="grid grid-cols-2 gap-4">
              <button
                @click="formData.renter_type = 'individual'"
                :class="[
                  'px-4 py-3 border rounded-lg text-sm font-medium transition-colors',
                  formData.renter_type === 'individual'
                    ? 'bg-zinc-900 text-white border-zinc-900'
                    : 'bg-white text-zinc-700 border-zinc-300 hover:bg-zinc-50',
                ]"
              >
                {{ t('renters.renterType.individual') }}
              </button>
              <button
                @click="formData.renter_type = 'corporate'"
                :class="[
                  'px-4 py-3 border rounded-lg text-sm font-medium transition-colors',
                  formData.renter_type === 'corporate'
                    ? 'bg-zinc-900 text-white border-zinc-900'
                    : 'bg-white text-zinc-700 border-zinc-300 hover:bg-zinc-50',
                ]"
              >
                {{ t('renters.renterType.corporate') }}
              </button>
            </div>
          </div>

          <!-- First & Last Name -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="firstName" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.firstName') }}
                <RequiredField :required="true" />
              </label>
              <Input
                id="firstName"
                v-model="formData.first_name"
                type="text"
                required
                :placeholder="t('renters.onboarding.personalInfo.firstNamePlaceholder')"
              />
            </div>
            <div>
              <label for="lastName" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.lastName') }}
                <RequiredField :required="true" />
              </label>
              <Input
                id="lastName"
                v-model="formData.last_name"
                type="text"
                required
                :placeholder="t('renters.onboarding.personalInfo.lastNamePlaceholder')"
              />
            </div>
          </div>

          <!-- Email & Phone -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="email" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.email') }}
                <RequiredField :required="true" />
              </label>
              <Input
                id="email"
                v-model="formData.email"
                type="email"
                required
                :placeholder="t('renters.onboarding.personalInfo.emailPlaceholder')"
              />
            </div>
            <div>
              <label for="phone" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.phone') }}
                <RequiredField :required="true" />
              </label>
              <Input
                id="phone"
                v-model="formData.phone"
                type="tel"
                required
                :placeholder="t('renters.onboarding.personalInfo.phonePlaceholder')"
              />
            </div>
          </div>

          <!-- Corporate fields -->
          <div v-if="formData.renter_type === 'corporate'" class="grid grid-cols-2 gap-4">
            <div>
              <label for="companyName" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.companyName') }}
              </label>
              <Input
                id="companyName"
                v-model="formData.company_name"
                type="text"
                :placeholder="t('renters.onboarding.personalInfo.companyNamePlaceholder')"
              />
            </div>
            <div>
              <label for="taxId" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.taxId') }}
              </label>
              <Input
                id="taxId"
                v-model="formData.tax_id"
                type="text"
                :placeholder="t('renters.onboarding.personalInfo.taxIdPlaceholder')"
              />
            </div>
          </div>

          <!-- Date of Birth & Nationality -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="dob" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.dateOfBirth') }}
              </label>
              <DatePicker
                id="dob"
                v-model="dateOfBirth"
                :placeholder="t('renters.onboarding.personalInfo.dateOfBirthPlaceholder', 'Select date of birth')"
              />
            </div>
            <div>
              <label for="nationality" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.personalInfo.nationality') }}
              </label>
              <select
                id="nationality"
                v-model="formData.nationality"
                class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 bg-white text-sm"
              >
                <option value="" disabled>{{ t('renters.onboarding.personalInfo.nationalityPlaceholder', 'Select nationality') }}</option>
                <option v-for="opt in countryOptions" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </select>
            </div>
          </div>
        </div>
      </div>

        <!-- Step 3: Contact & Address -->
        <div v-else-if="currentStep === 3" :key="3">
        <h2 class="text-xl font-semibold text-zinc-900 mb-6">
          {{ t('renters.onboarding.step2') }}
        </h2>

        <div class="space-y-6">
          <div>
            <label for="street" class="block text-sm font-medium text-foreground mb-2">
              {{ t('renters.onboarding.contactInfo.street') }}
            </label>
            <Input
              id="street"
              v-model="formData.address!.street"
              type="text"
              :placeholder="t('renters.onboarding.contactInfo.streetPlaceholder')"
            />
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="city" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.contactInfo.city') }}
              </label>
              <Input
                id="city"
                v-model="formData.address!.city"
                type="text"
                :placeholder="t('renters.onboarding.contactInfo.cityPlaceholder')"
              />
            </div>
            <div>
              <label for="district" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.contactInfo.district') }}
              </label>
              <Input
                id="district"
                v-model="formData.address!.district"
                type="text"
                :placeholder="t('renters.onboarding.contactInfo.districtPlaceholder')"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="region" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.contactInfo.region') }}
              </label>
              <Input
                id="region"
                v-model="formData.address!.region"
                type="text"
                :placeholder="t('renters.onboarding.contactInfo.regionPlaceholder')"
              />
            </div>
            <div>
              <label for="country" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.contactInfo.country') }}
              </label>
              <select
                id="country"
                v-model="formData.address!.country"
                class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 bg-white text-sm"
              >
                <option value="" disabled>{{ t('renters.onboarding.contactInfo.countryPlaceholder', 'Select country') }}</option>
                <option v-for="opt in countryOptions" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </select>
            </div>
          </div>

          <div>
            <label for="postalCode" class="block text-sm font-medium text-foreground mb-2">
              {{ t('renters.onboarding.contactInfo.postalCode') }}
            </label>
            <Input
              id="postalCode"
              v-model="formData.address!.postal_code"
              type="text"
              :placeholder="t('renters.onboarding.contactInfo.postalCodePlaceholder')"
            />
          </div>
        </div>
      </div>

        <!-- Step 4: Employment & Income -->
        <div v-else-if="currentStep === 4" :key="4">
        <h2 class="text-xl font-semibold text-zinc-900 mb-6">
          {{ t('renters.onboarding.step3') }}
        </h2>

        <div class="space-y-6">
          <div>
            <label for="employmentStatus" class="block text-sm font-medium text-foreground mb-2">
              {{ t('renters.onboarding.employment.employmentStatus') }}
            </label>
            <select
              id="employmentStatus"
              v-model="formData.employment_status"
              class="flex w-full h-10 rounded-lg border border-zinc-200/60 bg-background px-3 py-2 text-sm placeholder:text-muted-foreground transition-all duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:border-primary hover:border-primary/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 text-foreground"
            >
              <option value="">{{ t('common.placeholders.select') }}</option>
              <option value="employed">{{ t('renters.employmentStatus.employed') }}</option>
              <option value="self_employed">
                {{ t('renters.employmentStatus.self_employed') }}
              </option>
              <option value="unemployed">{{ t('renters.employmentStatus.unemployed') }}</option>
              <option value="student">{{ t('renters.employmentStatus.student') }}</option>
              <option value="retired">{{ t('renters.employmentStatus.retired') }}</option>
            </select>
          </div>

          <div
            v-if="
              formData.employment_status === 'employed' ||
              formData.employment_status === 'self_employed'
            "
          >
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div>
                <label for="employerName" class="block text-sm font-medium text-foreground mb-2">
                  {{ t('renters.onboarding.employment.employerName') }}
                </label>
                <Input
                  id="employerName"
                  v-model="formData.employer_name"
                  type="text"
                  :placeholder="t('renters.onboarding.employment.employerNamePlaceholder')"
                />
              </div>
              <div>
                <label for="employerPhone" class="block text-sm font-medium text-foreground mb-2">
                  {{ t('renters.onboarding.employment.employerPhone') }}
                </label>
                <Input
                  id="employerPhone"
                  v-model="formData.employer_phone"
                  type="tel"
                  :placeholder="t('renters.onboarding.employment.employerPhonePlaceholder')"
                />
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="monthlyIncome" class="block text-sm font-medium text-foreground mb-2">
                  {{ t('renters.onboarding.employment.monthlyIncome') }}
                </label>
                <Input
                  id="monthlyIncome"
                  v-model="formData.monthly_income"
                  type="number"
                  min="0"
                  :placeholder="t('renters.onboarding.employment.monthlyIncomePlaceholder')"
                />
              </div>
              <div>
                <label for="currency" class="block text-sm font-medium text-foreground mb-2">
                  {{ t('renters.onboarding.employment.currency') }}
                </label>
                <select
                  id="currency"
                  v-model="formData.income_currency"
                  class="flex w-full h-10 rounded-lg border border-zinc-200/60 bg-background px-3 py-2 text-sm placeholder:text-muted-foreground transition-all duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:border-primary hover:border-primary/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 text-foreground"
                >
                  <option value="XOF">XOF</option>
                  <option value="USD">USD</option>
                  <option value="EUR">EUR</option>
                </select>
              </div>
            </div>
          </div>
        </div>
      </div>

        <!-- Step 5: Emergency Contact -->
        <div v-else-if="currentStep === 5" :key="5">
        <h2 class="text-xl font-semibold text-zinc-900 mb-6">
          {{ t('renters.onboarding.step4') }}
        </h2>

        <div class="space-y-6">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="emergencyName" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.emergencyContact.name') }}
              </label>
              <Input
                id="emergencyName"
                v-model="formData.emergency_contact!.name"
                type="text"
                :placeholder="t('renters.onboarding.emergencyContact.namePlaceholder')"
              />
            </div>
            <div>
              <label
                for="emergencyRelationship"
                class="block text-sm font-medium text-foreground mb-2"
              >
                {{ t('renters.onboarding.emergencyContact.relationship') }}
              </label>
              <select
                id="emergencyRelationship"
                v-model="formData.emergency_contact!.relationship"
                class="w-full px-4 py-3 border border-zinc-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/20 bg-white text-sm"
              >
                <option value="" disabled>{{ t('renters.onboarding.emergencyContact.relationshipPlaceholder', 'Select relationship') }}</option>
                <option v-for="opt in relationshipOptions" :key="opt.value" :value="opt.value">
                  {{ t(opt.labelKey as any, opt.fallback) }}
                </option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="emergencyPhone" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.emergencyContact.phone') }}
              </label>
              <Input
                id="emergencyPhone"
                v-model="formData.emergency_contact!.phone"
                type="tel"
                :placeholder="t('renters.onboarding.emergencyContact.phonePlaceholder')"
              />
            </div>
            <div>
              <label for="emergencyEmail" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.emergencyContact.email') }}
              </label>
              <Input
                id="emergencyEmail"
                v-model="formData.emergency_contact!.email"
                type="email"
                :placeholder="t('renters.onboarding.emergencyContact.emailPlaceholder')"
              />
            </div>
          </div>
        </div>
      </div>

        <!-- Step 6: Preferences -->
        <div v-else-if="currentStep === 6" :key="6">
        <h2 class="text-xl font-semibold text-zinc-900 mb-6">
          {{ t('renters.onboarding.step5') }}
        </h2>

        <div class="space-y-6">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="maxBudget" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.preferences.maxBudget') }}
              </label>
              <Input
                id="maxBudget"
                v-model="formData.preferences!.max_budget"
                type="number"
                min="0"
                :placeholder="t('renters.onboarding.preferences.maxBudgetPlaceholder')"
              />
            </div>
            <div>
              <label for="moveInDate" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.preferences.moveInDate') }}
              </label>
              <DatePicker
                id="moveInDate"
                v-model="moveInDate"
                :disable-past="true"
                :placeholder="t('renters.onboarding.preferences.moveInDatePlaceholder', 'Select move-in date')"
              />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="leaseDuration" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.preferences.leaseDuration') }}
              </label>
              <Input
                id="leaseDuration"
                v-model="formData.preferences!.lease_duration"
                type="number"
                min="1"
                :placeholder="t('renters.onboarding.preferences.leaseDurationPlaceholder')"
              />
            </div>
            <div>
              <label for="occupants" class="block text-sm font-medium text-foreground mb-2">
                {{ t('renters.onboarding.preferences.numberOfOccupants') }}
              </label>
              <Input
                id="occupants"
                v-model="formData.preferences!.number_of_occupants"
                type="number"
                min="1"
                :placeholder="t('renters.onboarding.preferences.numberOfOccupantsPlaceholder')"
              />
            </div>
          </div>

          <div>
            <label class="flex items-center gap-2">
              <input
                v-model="formData.preferences!.has_pets"
                type="checkbox"
                class="form-checkbox h-5 w-5 text-zinc-900 rounded focus:ring-primary/20"
              />
              <span class="text-sm font-medium text-zinc-700">
                {{ t('renters.onboarding.preferences.hasPets') }}
              </span>
            </label>
          </div>

          <div v-if="formData.preferences!.has_pets">
            <label for="petDetails" class="block text-sm font-medium text-foreground mb-2">
              {{ t('renters.onboarding.preferences.petDetails') }}
            </label>
            <textarea
              id="petDetails"
              v-model="formData.preferences!.pet_details"
              rows="3"
              :placeholder="t('renters.onboarding.preferences.petDetailsPlaceholder')"
              class="flex w-full rounded-lg border border-zinc-200/60 bg-background px-3 py-2 text-sm placeholder:text-muted-foreground transition-all duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:border-primary hover:border-primary/50 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 text-foreground"
            ></textarea>
          </div>
        </div>
      </div>

        <!-- Step 7: Review & Submit -->
        <div v-else-if="currentStep === 7" :key="7">
        <h2 class="text-2xl font-bold text-zinc-900 mb-2">
          {{ t('renters.onboarding.step6') }}
        </h2>
        <p class="text-zinc-600 mb-8">{{ t('renters.onboarding.reviewHint', 'Please review all information before submitting') }}</p>

        <div class="space-y-6">
          <!-- Personal Information Card -->
          <div class="bg-white rounded-xl border border-zinc-200 shadow-sm overflow-hidden transition-shadow">
            <div class="bg-primary/5 px-6 py-4 border-b border-zinc-200">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-primary flex items-center justify-center">
                  <User class="w-5 h-5 text-white" />
                </div>
                <h3 class="text-lg font-semibold text-zinc-900">
                  {{ t('renters.details.personalInfo') }}
                </h3>
              </div>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div class="space-y-4">
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.firstName') }}
                    </p>
                    <p class="text-base font-medium text-zinc-900">{{ formData.first_name || '-' }}</p>
                  </div>
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.email') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.email || '-' }}</p>
                  </div>
                  <div v-if="formData.date_of_birth">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.dateOfBirth') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.date_of_birth }}</p>
                  </div>
                  <div v-if="formData.renter_type === 'corporate' && formData.company_name">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.companyName') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.company_name }}</p>
                  </div>
                </div>
                <div class="space-y-4">
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.lastName') }}
                    </p>
                    <p class="text-base font-medium text-zinc-900">{{ formData.last_name || '-' }}</p>
                  </div>
                  <div>
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.phone') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.phone || '-' }}</p>
                  </div>
                  <div v-if="formData.nationality">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.nationality') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.nationality }}</p>
                  </div>
                  <div v-if="formData.renter_type === 'corporate' && formData.tax_id">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.personalInfo.taxId') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.tax_id }}</p>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Address Information Card -->
          <div v-if="formData.address && (formData.address.street || formData.address.city)" class="bg-white rounded-xl border border-zinc-200 shadow-sm overflow-hidden transition-shadow">
            <div class="bg-primary/5 px-6 py-4 border-b border-zinc-200">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-primary flex items-center justify-center">
                  <MapPin class="w-5 h-5 text-white" />
                </div>
                <h3 class="text-lg font-semibold text-zinc-900">
                  {{ t('renters.onboarding.contactInfo.title', 'Contact & Address') }}
                </h3>
              </div>
            </div>
            <div class="p-6">
              <div class="space-y-4">
                <div v-if="formData.address.street">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.contactInfo.street') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.address.street }}</p>
                </div>
                <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                  <div v-if="formData.address.city">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.contactInfo.city') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.address.city }}</p>
                  </div>
                  <div v-if="formData.address.district">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.contactInfo.district') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.address.district }}</p>
                  </div>
                  <div v-if="formData.address.region">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.contactInfo.region') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.address.region }}</p>
                  </div>
                  <div v-if="formData.address.country">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.contactInfo.country') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.address.country }}</p>
                  </div>
                  <div v-if="formData.address.postal_code">
                    <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                      {{ t('renters.onboarding.contactInfo.postalCode') }}
                    </p>
                    <p class="text-base text-zinc-900">{{ formData.address.postal_code }}</p>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Employment & Income Card -->
          <div v-if="formData.employment_status || formData.monthly_income" class="bg-white rounded-xl border border-zinc-200 shadow-sm overflow-hidden transition-shadow">
            <div class="bg-primary/5 px-6 py-4 border-b border-zinc-200">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-primary flex items-center justify-center">
                  <Briefcase class="w-5 h-5 text-white" />
                </div>
                <h3 class="text-lg font-semibold text-zinc-900">
                  {{ t('renters.onboarding.step3') }}
                </h3>
              </div>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div v-if="formData.employment_status">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.employment.employmentStatus') }}
                  </p>
                  <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-purple-100 text-purple-800">
                    {{ t(`renters.employmentStatus.${formData.employment_status}`) || formData.employment_status }}
                  </span>
                </div>
                <div v-if="formData.monthly_income">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.employment.monthlyIncome') }}
                  </p>
                  <p class="text-lg font-semibold text-zinc-900">
                    {{ formData.monthly_income.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }} {{ formData.income_currency }}
                  </p>
                </div>
                <div v-if="formData.employer_name">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.employment.employerName') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.employer_name }}</p>
                </div>
                <div v-if="formData.employer_phone">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.employment.employerPhone') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.employer_phone }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Emergency Contact Card -->
          <div v-if="formData.emergency_contact && (formData.emergency_contact.name || formData.emergency_contact.phone)" class="bg-white rounded-xl border border-zinc-200 shadow-sm overflow-hidden transition-shadow">
            <div class="bg-primary/5 px-6 py-4 border-b border-zinc-200">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-primary flex items-center justify-center">
                  <Phone class="w-5 h-5 text-white" />
                </div>
                <h3 class="text-lg font-semibold text-zinc-900">
                  {{ t('renters.onboarding.step4') }}
                </h3>
              </div>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div v-if="formData.emergency_contact.name">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.emergencyContact.name') }}
                  </p>
                  <p class="text-base font-medium text-zinc-900">{{ formData.emergency_contact.name }}</p>
                </div>
                <div v-if="formData.emergency_contact.relationship">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.emergencyContact.relationship') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.emergency_contact.relationship }}</p>
                </div>
                <div v-if="formData.emergency_contact.phone">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.emergencyContact.phone') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.emergency_contact.phone }}</p>
                </div>
                <div v-if="formData.emergency_contact.email">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.emergencyContact.email') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.emergency_contact.email }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Preferences Card -->
          <div v-if="formData.preferences" class="bg-white rounded-xl border border-zinc-200 shadow-sm overflow-hidden transition-shadow">
            <div class="bg-primary/5 px-6 py-4 border-b border-zinc-200">
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-primary flex items-center justify-center">
                  <Home class="w-5 h-5 text-white" />
                </div>
                <h3 class="text-lg font-semibold text-zinc-900">
                  {{ t('renters.onboarding.step5') }}
                </h3>
              </div>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div v-if="formData.preferences.max_budget">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.preferences.maxBudget') }}
                  </p>
                  <p class="text-lg font-semibold text-zinc-900">
                    {{ formData.preferences.max_budget.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') }} {{ formData.preferences.budget_currency }}
                  </p>
                </div>
                <div v-if="formData.preferences.move_in_date">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.preferences.moveInDate') }}
                  </p>
                  <p class="text-base text-zinc-900">{{ formData.preferences.move_in_date }}</p>
                </div>
                <div v-if="formData.preferences.lease_duration">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.preferences.leaseDuration') }}
                  </p>
                  <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-amber-100 text-amber-800">
                    {{ formData.preferences.lease_duration }} {{ t('common.months', 'months') }}
                  </span>
                </div>
                <div v-if="formData.preferences.number_of_occupants">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.preferences.numberOfOccupants') }}
                  </p>
                  <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-primary-100 text-primary-700">
                    {{ formData.preferences.number_of_occupants }} {{ formData.preferences.number_of_occupants === 1 ? 'person' : 'people' }}
                  </span>
                </div>
                <div v-if="formData.preferences.has_pets" class="col-span-2">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.preferences.hasPets') }}
                  </p>
                  <div class="flex items-center gap-2">
                    <Heart class="w-5 h-5 text-red-500" />
                    <span class="text-base font-medium text-zinc-900">
                      {{ formData.preferences.has_pets ? t('common.yes', 'Yes') : t('common.no', 'No') }}
                    </span>
                  </div>
                </div>
                <div v-if="formData.preferences.has_pets && formData.preferences.pet_details" class="col-span-2">
                  <p class="text-xs font-medium text-zinc-500 uppercase tracking-wide mb-1">
                    {{ t('renters.onboarding.preferences.petDetails') }}
                  </p>
                  <div class="bg-zinc-50 rounded-lg p-4 border border-zinc-200">
                    <p class="text-sm text-zinc-700">{{ formData.preferences.pet_details }}</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
        </div>
      </Transition>
    </div>

    <FormFixedFooter
      :left-label="t('common.buttons.back')"
      :show-left="currentStep > 1"
      :right-label="
        isSubmitting
          ? t('common.labels.loading')
          : currentStep === totalSteps
            ? t('common.buttons.submit')
            : t('common.buttons.next')
      "
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting || (!canProceedToNext && currentStep !== totalSteps)"
      :progress="{ totalSteps, currentStep, stepLabels }"
      @left-click="previousStep"
      @right-click="currentStep === totalSteps ? handleComplete() : nextStep()"
    />

    <!-- Success Modal -->
    <Transition name="bounce">
      <div
        v-if="showSuccess"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-800/50 backdrop-blur-sm p-4"
      >
        <div
          class="bg-white rounded-lg shadow-xl p-8 max-w-sm w-full text-center relative overflow-hidden"
        >
          <div
            class="absolute inset-x-0 top-0 h-24 bg-gradient-to-br from-green-100 to-green-50 -z-10"
          ></div>
          <div
            class="w-20 h-20 rounded-full bg-green-500 flex items-center justify-center mx-auto -mt-10 shadow-lg relative"
          >
            <CheckCircle class="w-10 h-10 text-white" />
          </div>
          <h3 class="text-2xl font-bold text-zinc-900 mt-6 mb-3">
            {{ t('renters.messages.createSuccess') }}
          </h3>
          <p class="text-zinc-600 mb-6">{{ t('renters.onboarding.successMessage', 'Renter has been successfully onboarded!') }}</p>
          <button
            @click="closeSuccessModal"
            class="w-full bg-zinc-900 text-white px-5 py-3 rounded-lg font-medium hover:bg-zinc-800 transition-colors"
          >
            {{ t('common.buttons.close') }}
          </button>
        </div>
      </div>
    </Transition>

    <!-- Error Modal -->
    <Transition name="bounce">
      <div
        v-if="showError"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      >
        <div
          class="bg-white rounded-lg shadow-xl p-8 max-w-sm w-full text-center relative overflow-hidden"
        >
          <div
            class="absolute inset-x-0 top-0 h-24 bg-gradient-to-br from-red-100 to-red-50 -z-10"
          ></div>
          <div
            class="w-20 h-20 rounded-full bg-red-500 flex items-center justify-center mx-auto -mt-10 shadow-lg relative"
          >
            <AlertCircle class="w-10 h-10 text-white" />
          </div>
          <h3 class="text-2xl font-bold text-zinc-900 mt-6 mb-3">{{ t('renters.onboarding.errorTitle', 'Error Creating Renter') }}</h3>
          <div class="text-zinc-600 mb-6 text-sm">
            <pre
              class="whitespace-pre-wrap text-left bg-zinc-50 p-3 rounded border border-zinc-200 max-h-64 overflow-y-auto"
              >{{ errorMessage }}</pre
            >
          </div>
          <button
            @click="closeErrorModal"
            class="w-full bg-zinc-900 text-white px-5 py-3 rounded-lg font-medium hover:bg-zinc-800 transition-colors"
          >
            {{ t('common.buttons.close') }}
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
/* Step transition animations */
.step-fade-enter-active {
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}

.step-fade-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.step-fade-enter-from {
  opacity: 0;
  transform: translateX(20px);
}

.step-fade-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

.step-fade-enter-to,
.step-fade-leave-from {
  opacity: 1;
  transform: translateX(0);
}

/* Success modal bounce animation */
.bounce-enter-active {
  animation: bounce-in 0.5s;
}
.bounce-leave-active {
  animation: bounce-in 0.5s reverse;
}
@keyframes bounce-in {
  0% {
    transform: scale(0.8);
    opacity: 0;
  }
  50% {
    transform: scale(1.05);
    opacity: 1;
  }
  100% {
    transform: scale(1);
  }
}
</style>
