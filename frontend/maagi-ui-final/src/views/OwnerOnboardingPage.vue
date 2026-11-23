<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  CheckCircle,
  AlertCircle,
  User,
  Users as UsersIcon,
  Scale,
  Upload,
  FileText,
  CreditCard,
  X,
  Image as ImageIcon,
  Plus,
  Edit,
  Home,
} from 'lucide-vue-next'
import { ownerApi } from '@/services/ownerApi'
import type { CreateOwnerInput, OwnerAddress, OwnerDocument } from '@/types/owner'
import Button from '@/components/ui/Button.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import Icon from '@/components/ui/Icon.vue'
import RequiredField from '@/components/ui/RequiredField.vue'
import PhoneInputWithCountry from '@/components/owners/PhoneInputWithCountry.vue'
import { normalizePhoneNumber } from '@/utils/phone'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useOnboardingTourStore } from '@/stores/onboardingTour'

const router = useRouter()
const { t } = useTranslation()
const { record403Permission } = useRolePermissions()

// Step management
const currentStep = ref(1)
const totalSteps = 7

const breadcrumbItems = computed(() => [
  {
    label: t('features.navigation.propertyOwners', 'Property Owners'),
    to: { path: '/owner-management' },
  },
  { label: t('owners.onboarding.title', 'Onboard owner') },
])

// Form data
const formData = reactive<CreateOwnerInput>({
  first_name: '',
  last_name: '',
  company_name: '',
  manager_name: '',
  email: '',
  phone: '',
  owner_type: 'individual',
  status: 'active',
  verification_status: 'pending',
  address: {
    street: '',
    city: '',
    region: '',
    postal_code: '',
    country: '',
  } as OwnerAddress,
  tax_info: { tax_id: '', tax_type: '', tax_rate: undefined as number | undefined },
  documents: [],
  metadata: {},
})

const bankAccountData = reactive({
  account_holder_name: '',
  bank_name: '',
  account_number: '',
  bank_code: '',
  iban: '',
  swift: '',
  account_type: 'bank',
  currency: 'XOF',
  is_primary: true,
  notes: '',
})

const addBankAccount = ref(false)

// Document tracking
const documentFiles = reactive<Record<string, File | null>>({
  identity_card: null,
  title_deed: null,
  bank_statement: null,
  tax_assessment: null,
  electricity_bill: null,
  water_bill: null,
  insurance_policy: null,
})

// Country options for address (dropdown)
const countryOptions = [
  { value: '', label: '' },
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
  { value: 'France', label: 'France' },
  { value: 'United States', label: 'United States' },
  { value: 'United Kingdom', label: 'United Kingdom' },
  { value: 'Canada', label: 'Canada' },
  { value: 'Other', label: 'Other' },
]

// Required documents for verification
const requiredDocuments = ['identity_card', 'title_deed', 'bank_statement']

// Computed verification status based on documents
const canVerify = computed(() => {
  return requiredDocuments.every((doc) => documentFiles[doc] !== null)
})

// UI state
const isSubmitting = ref(false)
const showSuccess = ref(false)
const showError = ref(false)
const errorMessage = ref('')
const createdOwnerId = ref<string | null>(null)
const createdOwnerName = ref('')

// Document validation errors (for inline highlighting)
const documentErrors = reactive<Record<string, boolean>>({
  identity_card: false,
  title_deed: false,
  bank_statement: false,
})

// Validation for each step
const validateStep = (step: number): boolean => {
  switch (step) {
    case 1: // Owner Type Selection - only check if owner type is selected
      return !!formData.owner_type
    case 2: // Basic Information
      if (formData.owner_type === 'individual') {
        return !!(
          formData.first_name &&
          formData.last_name &&
          formData.email &&
          formData.phone
        )
      } else {
        return !!(
          formData.company_name &&
          formData.manager_name &&
          formData.email &&
          formData.phone
        )
      }
    case 3: // Address
      return !!(
        formData.address &&
        formData.address.street &&
        formData.address.city &&
        formData.address.country
      )
    case 4: // Tax Information (optional)
      return true
    case 5: // Bank Account (optional)
      return true
    case 6: // Documents (optional)
      return true
    case 7: // Review
      return true
    default:
      return true
  }
}

const canProceedToNext = computed(() => {
  // For documents step, check if required documents are missing
  if (currentStep.value === 5) {
    // Allow proceeding even if documents are missing (they're optional for submission)
    return true
  }
  return validateStep(currentStep.value)
})

// Check if can submit (for final step)
const canSubmit = computed(() => {
  // Basic validation for required fields
  if (formData.owner_type === 'individual') {
    return !!(
      formData.first_name &&
      formData.last_name &&
      formData.email &&
      formData.phone &&
      formData.address?.street &&
      formData.address?.city &&
      formData.address?.country
    )
  } else {
    return !!(
      formData.company_name &&
      formData.manager_name &&
      formData.email &&
      formData.phone &&
      formData.address?.street &&
      formData.address?.city &&
      formData.address?.country
    )
  }
})

const nextStep = () => {
  // Validate documents step before proceeding
  if (currentStep.value === 5) {
    // Highlight missing required documents
    requiredDocuments.forEach((doc) => {
      if (!documentFiles[doc]) {
        documentErrors[doc] = true
      }
    })
    // Still allow proceeding (documents are optional for submission)
  }

  if (canProceedToNext.value && currentStep.value < totalSteps) {
    currentStep.value++
    window.scrollTo({ top: 0, behavior: 'smooth' })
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
    router.push('/owner-management')
  }
}

const initializeTaxInfo = () => {
  if (!formData.tax_info) {
    formData.tax_info = { tax_id: '', tax_type: '', tax_rate: undefined }
  }
}

// Document upload handler
const handleFileUpload = (documentType: string, event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files[0]) {
    documentFiles[documentType] = target.files[0]
    // Clear error for this document
    if (documentErrors[documentType] !== undefined) {
      documentErrors[documentType] = false
    }

    // Add to formData.documents array
    const existingIndex = formData.documents!.findIndex((d) => d.document_type === documentType)
    const docData: OwnerDocument = {
      document_type: documentType as OwnerDocument['document_type'],
      title: target.files[0].name,
      file_size: target.files[0].size,
      mime_type: target.files[0].type,
    }

    if (existingIndex >= 0) {
      formData.documents![existingIndex] = docData
    } else {
      formData.documents!.push(docData)
    }
  }
}

// Dropzone handlers
const handleDrop = (documentType: string, event: DragEvent) => {
  event.preventDefault()
  if (event.dataTransfer?.files && event.dataTransfer.files[0]) {
    const file = event.dataTransfer.files[0]
    documentFiles[documentType] = file
    if (documentErrors[documentType] !== undefined) {
      documentErrors[documentType] = false
    }
    // Add to formData.documents array
    const existingIndex = formData.documents!.findIndex((d) => d.document_type === documentType)
    const docData: OwnerDocument = {
      document_type: documentType as OwnerDocument['document_type'],
      title: file.name,
      file_size: file.size,
      mime_type: file.type,
    }
    if (existingIndex >= 0) {
      formData.documents![existingIndex] = docData
    } else {
      formData.documents!.push(docData)
    }
  }
}

const handleDragOver = (event: DragEvent) => {
  event.preventDefault()
}

// Get file icon based on type
const getFileIcon = (file: File | null) => {
  if (!file) return FileText
  if (file.type.includes('image')) return ImageIcon
  return FileText
}

// Remove document
const removeDocument = (documentType: string) => {
  documentFiles[documentType] = null
  const index = formData.documents!.findIndex((d) => d.document_type === documentType)
  if (index >= 0) {
    formData.documents!.splice(index, 1)
  }
}

// Navigate to specific step for editing
const goToStep = (step: number) => {
  currentStep.value = step
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

// Event-driven async submission
const handleComplete = async () => {
  isSubmitting.value = true

  try {
    // Set verification status based on document completeness
    formData.verification_status = canVerify.value ? 'verified' : 'pending'

    // Create owner asynchronously
    // Normalize phone number before sending (remove formatting characters)
    const normalizedFormData = {
      ...formData,
      phone: normalizePhoneNumber(formData.phone),
    }

    const owner = await ownerApi.createOwner(normalizedFormData)
    createdOwnerId.value = owner.id
    createdOwnerName.value = formData.owner_type === 'individual'
      ? `${formData.first_name} ${formData.last_name}`
      : formData.company_name || 'Owner'

    // Add bank account if provided (account_type must be one of: bank, mobile_money, cash, other)
    if (addBankAccount.value && bankAccountData.bank_name && bankAccountData.account_number) {
      const validAccountTypes = ['bank', 'mobile_money', 'cash', 'other'] as const
      const accountType = validAccountTypes.includes(bankAccountData.account_type as typeof validAccountTypes[number])
        ? bankAccountData.account_type
        : 'bank'
      await ownerApi.createBankAccount(owner.id, { ...bankAccountData, account_type: accountType })
    }

    // TODO: Upload document files to backend (when endpoint is available)
    // for (const [docType, file] of Object.entries(documentFiles)) {
    //   if (file) {
    //     await ownerApi.uploadDocument(owner.id, docType, file)
    //   }
    // }


    // Mark onboarding tour step complete
    useOnboardingTourStore().markStepComplete('create-owner')

    // Show success modal
    showSuccess.value = true
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } } }
    if (err?.response?.status === 403) {
      record403Permission('owners:write')
      errorMessage.value = t('common.noPermissionForAction', 'You don\'t have permission to perform this action.')
    } else {
      console.error(' Failed to create owner:', error)
      const apiDetails = err?.response?.data?.details
      const apiMessage = err?.response?.data?.message
      errorMessage.value = apiDetails || apiMessage || (error instanceof Error ? error.message : t('owners.onboarding.errors.createFailed', 'Failed to create owner. Please try again.'))
    }
    showError.value = true
  } finally {
    isSubmitting.value = false
  }
}

const closeErrorModal = () => {
  showError.value = false
  errorMessage.value = ''
}

// Computed property for step labels
const stepLabels = computed(() => [
  t('owners.onboarding.step1'),
  t('owners.onboarding.step2'),
  t('owners.onboarding.step3'),
  t('owners.onboarding.step4'),
  t('owners.onboarding.step5'),
  t('owners.onboarding.step6'),
])

const getOwnerTypeIcon = (type: string) => {
  switch (type) {
    case 'individual':
      return 'tabler:user-circle'
    case 'company':
      return 'tabler:building-skyscraper'
    case 'trust':
      return 'tabler:shield-checkered'
    case 'partnership':
      return 'tabler:users-group'
    default:
      return 'tabler:user-circle'
  }
}
</script>

<template>
  <div
    class="sticky -top-6 z-10 bg-white border-b border-zinc-200 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 pt-6"
  >
    <PageTitle
      :title="t('owners.onboarding.title')"
      size="md"
    >
      <template #breadcrumb>
        <Breadcrumb :items="breadcrumbItems" />
      </template>
      <template #actions>
        <button
          @click="handleCancel"
          class="px-4 py-2 text-sm font-medium text-zinc-500 bg-white border border-zinc-200 rounded-lg hover:bg-zinc-50 hover:text-zinc-900 transition-colors"
        >
          {{ t('common.buttons.cancel') }}
        </button>
      </template>
    </PageTitle>
  </div>
  <div class="bg-zinc-50">
    <!-- Header -->

    <!-- Main Content Area: single unified card per step -->
    <div class="max-w-4xl mx-auto px-6 py-8 pb-32">
      <!-- Step 1: Owner Type Selection -->
      <div v-if="currentStep === 1" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-6 border-b border-zinc-100">
          <h2 class="text-xl font-bold text-zinc-900">
            {{ t('owners.onboarding.step1') }}
          </h2>
        </div>
        <div class="p-6">
        <div data-tour="create-owner" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <button
            v-for="type in ['individual', 'company', 'trust', 'partnership']"
            :key="type"
            @click="formData.owner_type = type as any"
            :class="[
              'p-6 border-2 rounded-lg text-left transition-all',
              formData.owner_type === type
                ? 'border-zinc-900 bg-zinc-50'
                : 'border-zinc-200 hover:border-zinc-300',
            ]"
          >
            <Icon
              :icon="getOwnerTypeIcon(type) as string"
              :size="32"
              :class="`mb-3 ${formData.owner_type === type ? 'text-primary' : 'text-zinc-400'}`"
            />
            <h3 class="font-semibold text-zinc-900 mb-1">
              {{ t(`owners.onboarding.ownerTypeSelect.${type}.title`) }}
            </h3>
            <p class="text-sm text-zinc-500">
              {{ t(`owners.onboarding.ownerTypeSelect.${type}.description`) }}
            </p>
          </button>
        </div>
        </div>
      </div>

      <!-- Step 2: Basic Information - single card, section divider, pro labels -->
      <div v-if="currentStep === 2" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-5 border-b border-zinc-100">
          <h2 class="text-xl font-bold text-zinc-900">
            {{ t('owners.onboarding.step2') }}
          </h2>
        </div>
        <div class="p-6 space-y-6">
          <!-- Individual -->
          <template v-if="formData.owner_type === 'individual'">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.basicInfo.firstName') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.first_name"
                  type="text"
                  required
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                  {{ t('owners.onboarding.basicInfo.lastName') }}
                  <RequiredField :required="true" />
                </label>
                <input
                  v-model="formData.last_name"
                  type="text"
                  required
                  class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
              </div>
            </div>
          </template>

          <!-- Company / Trust / Partnership -->
          <template v-else>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.basicInfo.companyName') }}
                <RequiredField :required="true" />
              </label>
              <input
                v-model="formData.company_name"
                type="text"
                required
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.basicInfo.managerName') }}
                <RequiredField :required="true" />
              </label>
              <input
                v-model="formData.manager_name"
                type="text"
                required
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
          </template>

          <!-- Common fields -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.basicInfo.email') }}
                <RequiredField :required="true" />
              </label>
              <input
                v-model="formData.email"
                type="email"
                required
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.basicInfo.phone') }}
                <RequiredField :required="true" />
              </label>
              <PhoneInputWithCountry
                v-model="formData.phone"
                :required="true"
              />
            </div>
          </div>

          <div class="pt-2 border-t border-zinc-100">
            <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
              {{ t('owners.onboarding.basicInfo.status') }}
              <RequiredField :required="true" />
            </label>
            <select
              v-model="formData.status"
              class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
            >
              <option value="active">{{ t('owners.status.active') }}</option>
              <option value="inactive">{{ t('owners.status.inactive') }}</option>
              <option value="suspended">{{ t('owners.status.suspended') }}</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Step 3: Contact & Address - single card, 3-col for city/region/postal -->
      <div v-if="currentStep === 3" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-5 border-b border-zinc-100">
          <h2 class="text-xl font-bold text-zinc-900">
            {{ t('owners.onboarding.step3') }}
          </h2>
        </div>
        <div class="p-6 space-y-6">
          <div>
            <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
              {{ t('owners.onboarding.contactInfo.street') }}
              <RequiredField :required="true" />
            </label>
            <input
              v-model="formData.address!.street"
              type="text"
              required
              class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.contactInfo.city') }}
                <RequiredField :required="true" />
              </label>
              <input
                v-model="formData.address!.city"
                type="text"
                required
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.contactInfo.region') }}
              </label>
              <input
                v-model="formData.address!.region"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.contactInfo.postalCode') }}
              </label>
              <input
                v-model="formData.address!.postal_code"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
          </div>

          <div class="pt-2 border-t border-zinc-100">
            <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
              {{ t('owners.onboarding.contactInfo.country') }}
              <RequiredField :required="true" />
            </label>
            <select
              v-model="formData.address!.country"
              required
              class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white min-h-[42px]"
            >
              <option value="" disabled>
                {{ t('owners.onboarding.contactInfo.selectCountry') }}
              </option>
              <option
                v-for="opt in countryOptions.filter((o) => o.value !== '')"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </option>
            </select>
          </div>
        </div>
      </div>

      <!-- Step 4: Tax Information - single card, 3-col grid, inline % suffix -->
      <div v-if="currentStep === 4" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-5 border-b border-zinc-100">
          <h2 class="text-xl font-bold text-zinc-900">
            {{ t('owners.onboarding.step4') }}
          </h2>
          <p class="text-sm text-zinc-500 mt-1">
            {{ t('owners.onboarding.taxInfo.optional') }}
          </p>
        </div>
        <div class="p-6">
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-6">
            <div class="sm:col-span-2">
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.taxInfo.taxId') }}
              </label>
              <input
                v-model="formData.tax_info!.tax_id"
                type="text"
                @focus="initializeTaxInfo"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.taxInfo.taxType') }}
              </label>
              <select
                v-model="formData.tax_info!.tax_type"
                @focus="initializeTaxInfo"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              >
                <option value="">{{ t('owners.onboarding.taxInfo.selectTaxType', 'Select tax type') }}</option>
                <option value="income_tax">{{ t('owners.onboarding.taxInfo.types.incomeTax', 'Income Tax') }}</option>
                <option value="property_tax">{{ t('owners.onboarding.taxInfo.types.propertyTax', 'Property Tax') }}</option>
                <option value="corporate_tax">{{ t('owners.onboarding.taxInfo.types.corporateTax', 'Corporate Tax') }}</option>
                <option value="vat">{{ t('owners.onboarding.taxInfo.types.vat', 'VAT') }}</option>
                <option value="withholding_tax">{{ t('owners.onboarding.taxInfo.types.withholdingTax', 'Withholding Tax') }}</option>
                <option value="capital_gains_tax">{{ t('owners.onboarding.taxInfo.types.capitalGainsTax', 'Capital Gains Tax') }}</option>
                <option value="other">{{ t('owners.onboarding.taxInfo.types.other', 'Other') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.taxInfo.taxRate') }}
              </label>
              <div class="relative">
                <input
                  v-model.number="formData.tax_info!.tax_rate"
                  type="number"
                  step="0.01"
                  min="0"
                  max="100"
                  @focus="initializeTaxInfo"
                  class="onboarding-input w-full px-4 py-2.5 pr-9 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
                />
                <span class="absolute right-3 top-1/2 -translate-y-1/2 text-sm text-zinc-500 pointer-events-none">%</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Step 5: Documents & Verification - single card -->
      <div v-if="currentStep === 5" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-5 border-b border-zinc-100">
          <h2 class="text-xl font-bold text-zinc-900">
            {{ t('owners.onboarding.step5') }}
          </h2>
          <p class="text-sm text-zinc-500 mt-1">
            {{ t('owners.onboarding.documents.description') }}
          </p>
        </div>
        <div class="p-6">

        <!-- Verification Status Alert -->
        <div
          v-if="canVerify"
          class="mb-6 p-4 bg-green-50 border border-green-200 rounded-lg flex items-start"
        >
          <CheckCircle class="w-5 h-5 text-green-600 mt-0.5 mr-3 shrink-0" />
          <div>
            <p class="text-sm font-medium text-green-900">
              {{ t('owners.onboarding.documents.allRequired') }}
            </p>
            <p class="text-sm text-green-700 mt-1">
              {{ t('owners.onboarding.documents.willBeVerified') }}
            </p>
          </div>
        </div>

        <div
          v-else
          class="mb-6 p-4 bg-yellow-50 border border-yellow-200 rounded-lg flex items-start"
        >
          <AlertCircle class="w-5 h-5 text-yellow-600 mt-0.5 mr-3 shrink-0" />
          <div>
            <p class="text-sm font-medium text-yellow-900">
              {{ t('owners.onboarding.documents.missingRequired') }}
            </p>
            <p class="text-sm text-yellow-700 mt-1">
              {{ t('owners.onboarding.documents.pendingVerification') }}
            </p>
          </div>
        </div>

        <!-- Document Upload Grid -->
        <div class="space-y-4 pt-2">
          <!-- Identity Card (Required) - Dropzone -->
          <div
            :class="[
              'border-2 rounded-xl p-4 transition-all',
              documentErrors.identity_card
                ? 'border-red-500 bg-red-50'
                : documentFiles.identity_card
                  ? 'border-green-500 bg-green-50'
                  : 'border-dashed border-zinc-200 bg-zinc-50 hover:border-primary hover:bg-zinc-50/30',
            ]"
            @drop="(e) => handleDrop('identity_card', e)"
            @dragover="handleDragOver"
          >
            <div class="flex items-center justify-between mb-3">
              <div class="flex items-center gap-2">
                <component
                  :is="getFileIcon(documentFiles.identity_card || null)"
                  :class="[
                    'w-5 h-5',
                    documentFiles.identity_card ? 'text-green-600' : 'text-zinc-400',
                  ]"
                />
                <label class="text-sm font-semibold text-zinc-900">
                  {{ t('owners.onboarding.documents.identityCard') }}
                  <RequiredField :required="true" />
                </label>
              </div>
              <div v-if="documentFiles.identity_card" class="flex items-center gap-2">
                <CheckCircle class="w-5 h-5 text-green-600" />
                <span class="text-xs text-green-600 font-medium">{{ t('common.uploaded') }}</span>
            </div>
            </div>
            <div v-if="!documentFiles.identity_card" class="text-center py-6">
              <div
                class="mx-auto w-12 h-12 rounded-full bg-zinc-50 flex items-center justify-center mb-3"
              >
                <Upload class="w-6 h-6 text-primary" />
              </div>
              <p class="text-sm text-zinc-500 mb-2">
                {{ t('common.dragAndDrop', 'Drag and drop a file here, or') }}
              </p>
              <label class="inline-flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors cursor-pointer text-sm font-medium">
                <Upload class="w-4 h-4" />
                {{ t('common.chooseFile', 'Choose File') }}
              <input
                type="file"
                @change="(e) => handleFileUpload('identity_card', e)"
                accept=".pdf,.jpg,.jpeg,.png"
                  class="hidden"
              />
              </label>
            </div>
            <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
              <div class="flex items-center gap-3">
                <component :is="getFileIcon(documentFiles.identity_card)" class="w-5 h-5 text-green-600" />
                <span class="text-sm font-medium text-zinc-900">{{ documentFiles.identity_card.name }}</span>
              </div>
              <button
                @click="removeDocument('identity_card')"
                class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Title Deed (Required) -->
          <div class="border border-zinc-300 rounded-lg p-4">
            <div class="flex items-center justify-between mb-2">
              <div class="flex items-center">
                <FileText class="w-5 h-5 text-zinc-400 mr-2" />
                <label class="text-sm font-medium text-zinc-900">
                  {{ t('owners.onboarding.documents.titleDeed') }}
                  <RequiredField :required="true" />
                </label>
              </div>
              <span v-if="documentFiles.title_deed" class="text-xs text-green-600 font-medium">
                {{ t('common.uploaded') }}
              </span>
            </div>
            <div v-if="!documentFiles.title_deed" class="mt-2">
              <label class="inline-flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors cursor-pointer text-sm font-medium">
                <Upload class="w-4 h-4" />
                {{ t('common.chooseFile', 'Choose File') }}
                <input
                  type="file"
                  @change="(e) => handleFileUpload('title_deed', e)"
                  accept=".pdf,.jpg,.jpeg,.png"
                  class="hidden"
                />
              </label>
            </div>
            <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
              <div class="flex items-center gap-3">
                <FileText class="w-5 h-5 text-green-600" />
                <span class="text-sm font-medium text-zinc-900">{{ documentFiles.title_deed.name }}</span>
              </div>
              <button
                @click="removeDocument('title_deed')"
                class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Bank Statement (Required) -->
          <div class="border border-zinc-300 rounded-lg p-4">
            <div class="flex items-center justify-between mb-2">
              <div class="flex items-center">
                <FileText class="w-5 h-5 text-zinc-400 mr-2" />
                <label class="text-sm font-medium text-zinc-900">
                  {{ t('owners.onboarding.documents.bankStatement') }}
                  <RequiredField :required="true" />
                </label>
              </div>
              <span v-if="documentFiles.bank_statement" class="text-xs text-green-600 font-medium">
                {{ t('common.uploaded') }}
              </span>
            </div>
            <div v-if="!documentFiles.bank_statement" class="mt-2">
              <label class="inline-flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors cursor-pointer text-sm font-medium">
                <Upload class="w-4 h-4" />
                {{ t('common.chooseFile', 'Choose File') }}
                <input
                  type="file"
                  @change="(e) => handleFileUpload('bank_statement', e)"
                  accept=".pdf,.jpg,.jpeg,.png"
                  class="hidden"
                />
              </label>
            </div>
            <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
              <div class="flex items-center gap-3">
                <FileText class="w-5 h-5 text-green-600" />
                <span class="text-sm font-medium text-zinc-900">{{ documentFiles.bank_statement.name }}</span>
              </div>
              <button
                @click="removeDocument('bank_statement')"
                class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Optional Documents -->
          <div class="mt-6">
            <h3 class="text-sm font-semibold text-zinc-900 mb-4">
              {{ t('owners.onboarding.documents.optional') }}
            </h3>

            <div class="space-y-4">
              <!-- Tax Assessment -->
              <div class="border border-zinc-200 rounded-lg p-4">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center">
                    <FileText class="w-5 h-5 text-zinc-400 mr-2" />
                    <label class="text-sm font-medium text-zinc-700">
                      {{ t('owners.onboarding.documents.taxAssessment') }}
                    </label>
                  </div>
                  <span
                    v-if="documentFiles.tax_assessment"
                    class="text-xs text-green-600 font-medium"
                  >
                    {{ t('common.uploaded') }}
                  </span>
                </div>
                <div v-if="!documentFiles.tax_assessment" class="mt-2">
                  <label class="inline-flex items-center gap-2 px-3 py-1.5 bg-zinc-100 text-zinc-700 rounded-lg hover:bg-zinc-200 transition-colors cursor-pointer text-sm font-medium">
                    <Upload class="w-4 h-4" />
                    {{ t('common.chooseFile', 'Choose File') }}
                    <input
                      type="file"
                      @change="(e) => handleFileUpload('tax_assessment', e)"
                      accept=".pdf,.jpg,.jpeg,.png"
                      class="hidden"
                    />
                  </label>
                </div>
                <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
                  <div class="flex items-center gap-3">
                    <FileText class="w-5 h-5 text-green-600" />
                    <span class="text-sm font-medium text-zinc-900">{{ documentFiles.tax_assessment.name }}</span>
                  </div>
                  <button
                    @click="removeDocument('tax_assessment')"
                    class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
              </div>

              <!-- Electricity Bill -->
              <div class="border border-zinc-200 rounded-lg p-4">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center">
                    <FileText class="w-5 h-5 text-zinc-400 mr-2" />
                    <label class="text-sm font-medium text-zinc-700">
                      {{ t('owners.onboarding.documents.electricityBill') }}
                    </label>
                  </div>
                  <span
                    v-if="documentFiles.electricity_bill"
                    class="text-xs text-green-600 font-medium"
                  >
                    {{ t('common.uploaded') }}
                  </span>
                </div>
                <div v-if="!documentFiles.electricity_bill" class="mt-2">
                  <label class="inline-flex items-center gap-2 px-3 py-1.5 bg-zinc-100 text-zinc-700 rounded-lg hover:bg-zinc-200 transition-colors cursor-pointer text-sm font-medium">
                    <Upload class="w-4 h-4" />
                    {{ t('common.chooseFile', 'Choose File') }}
                    <input
                      type="file"
                      @change="(e) => handleFileUpload('electricity_bill', e)"
                      accept=".pdf,.jpg,.jpeg,.png"
                      class="hidden"
                    />
                  </label>
                </div>
                <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
                  <div class="flex items-center gap-3">
                    <FileText class="w-5 h-5 text-green-600" />
                    <span class="text-sm font-medium text-zinc-900">{{ documentFiles.electricity_bill.name }}</span>
                  </div>
                  <button
                    @click="removeDocument('electricity_bill')"
                    class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
              </div>

              <!-- Water Bill -->
              <div class="border border-zinc-200 rounded-lg p-4">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center">
                    <FileText class="w-5 h-5 text-zinc-400 mr-2" />
                    <label class="text-sm font-medium text-zinc-700">
                      {{ t('owners.onboarding.documents.waterBill') }}
                    </label>
                  </div>
                  <span v-if="documentFiles.water_bill" class="text-xs text-green-600 font-medium">
                    {{ t('common.uploaded') }}
                  </span>
                </div>
                <div v-if="!documentFiles.water_bill" class="mt-2">
                  <label class="inline-flex items-center gap-2 px-3 py-1.5 bg-zinc-100 text-zinc-700 rounded-lg hover:bg-zinc-200 transition-colors cursor-pointer text-sm font-medium">
                    <Upload class="w-4 h-4" />
                    {{ t('common.chooseFile', 'Choose File') }}
                    <input
                      type="file"
                      @change="(e) => handleFileUpload('water_bill', e)"
                      accept=".pdf,.jpg,.jpeg,.png"
                      class="hidden"
                    />
                  </label>
                </div>
                <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
                  <div class="flex items-center gap-3">
                    <FileText class="w-5 h-5 text-green-600" />
                    <span class="text-sm font-medium text-zinc-900">{{ documentFiles.water_bill.name }}</span>
                  </div>
                  <button
                    @click="removeDocument('water_bill')"
                    class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
              </div>

              <!-- Insurance Policy -->
              <div class="border border-zinc-200 rounded-lg p-4">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center">
                    <FileText class="w-5 h-5 text-zinc-400 mr-2" />
                    <label class="text-sm font-medium text-zinc-700">
                      {{ t('owners.onboarding.documents.insurancePolicy') }}
                    </label>
                  </div>
                  <span
                    v-if="documentFiles.insurance_policy"
                    class="text-xs text-green-600 font-medium"
                  >
                    {{ t('common.uploaded') }}
                  </span>
                </div>
                <div v-if="!documentFiles.insurance_policy" class="mt-2">
                  <label class="inline-flex items-center gap-2 px-3 py-1.5 bg-zinc-100 text-zinc-700 rounded-lg hover:bg-zinc-200 transition-colors cursor-pointer text-sm font-medium">
                    <Upload class="w-4 h-4" />
                    {{ t('common.chooseFile', 'Choose File') }}
                    <input
                      type="file"
                      @change="(e) => handleFileUpload('insurance_policy', e)"
                      accept=".pdf,.jpg,.jpeg,.png"
                      class="hidden"
                    />
                  </label>
                </div>
                <div v-else class="flex items-center justify-between p-3 bg-white rounded-lg border border-green-100">
                  <div class="flex items-center gap-3">
                    <FileText class="w-5 h-5 text-green-600" />
                    <span class="text-sm font-medium text-zinc-900">{{ documentFiles.insurance_policy.name }}</span>
                  </div>
                  <button
                    @click="removeDocument('insurance_policy')"
                    class="p-1.5 text-zinc-500 hover:text-red-500 hover:bg-red-50 rounded transition-colors"
                  >
                    <X class="w-4 h-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
        </div>
      </div>

      <!-- Step 6: Bank Account (Optional) - single card -->
      <div v-if="currentStep === 6" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-5 border-b border-zinc-100">
          <h2 class="text-xl font-bold text-zinc-900">
            {{ t('owners.onboarding.step6') }}
          </h2>
          <p class="text-sm text-zinc-500 mt-1">
            {{ t('owners.onboarding.bankAccount.optional') }}
          </p>
        </div>
        <div class="p-6">

        <!-- Card Link Toggle -->
        <div
          v-if="!addBankAccount"
          @click="addBankAccount = true"
          class="p-6 border-2 border-dashed border-zinc-200 rounded-xl cursor-pointer hover:border-primary hover:bg-zinc-50/30 transition-all group"
        >
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-4">
              <div class="p-3 bg-zinc-50 rounded-lg group-hover:bg-primary/10 transition-colors">
                <CreditCard class="w-6 h-6 text-primary" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-zinc-900 mb-1">
              {{ t('owners.onboarding.bankAccount.title') }}
                </h3>
                <p class="text-sm text-zinc-500">
                  {{ t('owners.onboarding.bankAccount.helperText', 'Used for automated payouts.') }}
                </p>
              </div>
            </div>
            <Plus class="w-5 h-5 text-zinc-500 group-hover:text-primary transition-colors" />
          </div>
        </div>

        <!-- Skip for Now Button -->
        <div v-if="!addBankAccount" class="mb-6">
          <button
            @click="nextStep()"
            class="text-sm text-zinc-500 hover:text-primary underline"
          >
            {{ t('common.skipForNow', 'Skip for now') }}
          </button>
        </div>

        <!-- Bank Account Form - Smooth Slide Down -->
        <Transition name="slide-down">
        <div v-if="addBankAccount" class="space-y-6">
            <div class="flex items-center justify-between mb-4">
              <h3 class="text-lg font-semibold text-zinc-900">
                {{ t('owners.onboarding.bankAccount.title') }}
              </h3>
              <button
                @click="addBankAccount = false"
                class="p-2 text-zinc-500 hover:text-zinc-900 hover:bg-zinc-50 rounded-lg transition-colors"
              >
                <X class="w-5 h-5" />
              </button>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.accountHolderName') }}
              </label>
              <input
                v-model="bankAccountData.account_holder_name"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.bankName') }}
              </label>
              <input
                v-model="bankAccountData.bank_name"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
          </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.accountNumber') }}
              </label>
              <input
                v-model="bankAccountData.account_number"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white font-mono"
              />
            </div>
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.bankCode') }}
              </label>
              <input
                v-model="bankAccountData.bank_code"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
          </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.iban') }}
              </label>
              <input
                v-model="bankAccountData.iban"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white font-mono"
              />
            </div>
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.swift') }}
              </label>
              <input
                v-model="bankAccountData.swift"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white font-mono"
              />
            </div>
          </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.accountType') }}
              </label>
              <select
                v-model="bankAccountData.account_type"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              >
                <option value="bank">{{ t('owners.onboarding.bankAccount.accountTypeBank') }}</option>
                <option value="mobile_money">{{ t('owners.onboarding.bankAccount.accountTypeMobileMoney') }}</option>
                <option value="cash">{{ t('owners.onboarding.bankAccount.accountTypeCash') }}</option>
                <option value="other">{{ t('owners.onboarding.bankAccount.accountTypeOther') }}</option>
              </select>
            </div>
            <div>
                <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
                {{ t('owners.onboarding.bankAccount.currency') }}
              </label>
              <input
                v-model="bankAccountData.currency"
                type="text"
                class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white"
              />
            </div>
          </div>

            <div class="pt-2 border-t border-zinc-100">
              <label class="block text-xs font-semibold uppercase tracking-wider text-zinc-500 mb-1.5">
              {{ t('owners.onboarding.bankAccount.notes') }}
            </label>
            <textarea
              v-model="bankAccountData.notes"
              rows="3"
              class="onboarding-input w-full px-4 py-2.5 border border-zinc-200 rounded-lg focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all bg-white resize-y"
            ></textarea>
          </div>
        </div>
        </Transition>
        </div>
      </div>

      <!-- Step 7: Review & Submit - single card -->
      <div v-if="currentStep === 7" class="bg-white border border-zinc-200 rounded-xl shadow-sm overflow-hidden">
        <div class="px-6 py-6 border-b border-zinc-100 text-center">
          <div
            class="inline-flex items-center justify-center w-14 h-14 rounded-full bg-zinc-50 mb-4"
          >
            <CheckCircle class="w-7 h-7 text-primary" />
          </div>
          <h2 class="text-xl font-bold text-zinc-900 mb-2">
            {{ t('owners.onboarding.step6') }}
          </h2>
          <p class="text-sm text-zinc-500 max-w-2xl mx-auto">
            {{ t('owners.onboarding.review.description') }}
          </p>
        </div>

        <div class="p-6 space-y-6">
          <!-- Owner Type -->
          <div
            class="bg-gradient-to-br from-card via-card to-primary/5 border border-zinc-200/60 rounded-xl shadow-sm overflow-hidden"
          >
            <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
              <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                <component
                  :icon="getOwnerTypeIcon(formData.owner_type) as string"
                  :size="20"
                  class="text-primary"
                />
                {{ t('owners.onboarding.review.ownerType') }}
              </h3>
              <button
                @click="goToStep(1)"
                class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
              >
                <Edit class="w-3.5 h-3.5" />
                {{ t('common.edit', 'Edit') }}
              </button>
            </div>
            <div class="p-6">
              <div
                class="inline-flex items-center px-4 py-2 rounded-lg bg-primary/10 border border-primary/20"
              >
                <span class="text-sm font-semibold text-primary">
                  {{ t(`owners.ownerType.${formData.owner_type}`) }}
                </span>
              </div>
            </div>
          </div>

          <!-- Basic Info -->
          <div
            class="bg-gradient-to-br from-card via-card to-blue-50/20 dark:to-blue-950/20 border border-zinc-200/60 rounded-xl shadow-sm overflow-hidden"
          >
            <div class="px-6 py-4 border-b border-zinc-200 bg-zinc-50 flex items-center justify-between">
              <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                <User class="w-5 h-5 text-primary" />
                {{ t('owners.onboarding.review.basicInfo') }}
              </h3>
              <button
                @click="goToStep(2)"
                class="text-sm text-primary hover:text-primary underline flex items-center gap-1"
              >
                <Edit class="w-3.5 h-3.5" />
                {{ t('common.edit', 'Edit') }}
              </button>
            </div>
            <div class="p-6 space-y-3">
              <template v-if="formData.owner_type === 'individual'">
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{
                    t('owners.onboarding.basicInfo.firstName')
                  }}</span>
                  <span class="text-sm font-bold text-zinc-900">{{
                    formData.first_name
                  }}</span>
                </div>
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{
                    t('owners.onboarding.basicInfo.lastName')
                  }}</span>
                  <span class="text-sm font-bold text-zinc-900">{{
                    formData.last_name
                  }}</span>
                </div>
              </template>
              <template v-else>
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{
                    t('owners.onboarding.basicInfo.companyName')
                  }}</span>
                  <span class="text-sm font-bold text-zinc-900">{{
                    formData.company_name
                  }}</span>
                </div>
                <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                  <span class="text-sm text-zinc-500">{{
                    t('owners.onboarding.basicInfo.managerName')
                  }}</span>
                  <span class="text-sm font-bold text-zinc-900">{{
                    formData.manager_name
                  }}</span>
                </div>
              </template>
              <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                <span class="text-sm text-zinc-500">{{
                  t('owners.onboarding.basicInfo.email')
                }}</span>
                <span class="text-sm font-bold text-zinc-900 break-all text-right">{{
                  formData.email
                }}</span>
              </div>
              <div class="flex items-start justify-between py-2 border-b border-zinc-100">
                <span class="text-sm text-zinc-500">{{
                  t('owners.onboarding.basicInfo.phone')
                }}</span>
                <span class="text-sm font-bold text-zinc-900">{{ formData.phone }}</span>
              </div>
            </div>
          </div>

          <!-- Address -->
          <div
            class="bg-gradient-to-br from-card via-card to-purple-50/20 dark:to-purple-950/20 border border-zinc-200/60 rounded-xl shadow-sm overflow-hidden"
          >
            <div class="px-6 py-4 border-b border-border bg-card/50">
              <h3 class="text-base font-bold text-foreground flex items-center gap-2">
                <Icon icon="mdi:map-marker-outline" :size="20" class="text-primary" />
                {{ t('owners.onboarding.review.contactInfo') }}
              </h3>
            </div>
            <div class="p-6">
              <div class="space-y-1 text-sm text-foreground leading-relaxed">
                <p class="font-medium">{{ formData.address?.street }}</p>
                <p>
                  {{ formData.address?.city }}, {{ formData.address?.region }}
                  {{ formData.address?.postal_code }}
                </p>
                <p class="text-muted-foreground">{{ formData.address?.country }}</p>
              </div>
            </div>
          </div>

          <!-- Tax Info -->
          <div
            v-if="formData.tax_info?.tax_id"
            class="bg-gradient-to-br from-card via-card to-orange-50/20 dark:to-orange-950/20 border border-zinc-200/60 rounded-xl shadow-sm overflow-hidden"
          >
            <div class="px-6 py-4 border-b border-border bg-card/50">
              <h3 class="text-base font-bold text-foreground flex items-center gap-2">
                <Scale class="w-5 h-5 text-primary" />
                {{ t('owners.onboarding.review.taxInfo') }}
              </h3>
            </div>
            <div class="p-6 space-y-4">
              <div class="flex items-start justify-between p-3 bg-accent/30 rounded-lg">
                <span class="text-sm font-medium text-muted-foreground">{{
                  t('owners.onboarding.taxInfo.taxId')
                }}</span>
                <span class="text-sm font-semibold text-foreground">{{
                  formData.tax_info?.tax_id
                }}</span>
              </div>
              <div class="flex items-start justify-between p-3 bg-accent/30 rounded-lg">
                <span class="text-sm font-medium text-muted-foreground">{{
                  t('owners.onboarding.taxInfo.taxType')
                }}</span>
                <span class="text-sm font-semibold text-foreground">{{
                  formData.tax_info?.tax_type ? t(`owners.onboarding.taxInfo.types.${formData.tax_info.tax_type}`, formData.tax_info.tax_type.replace(/_/g, ' ')) : '—'
                }}</span>
              </div>
              <div
                v-if="formData.tax_info?.tax_rate"
                class="flex items-start justify-between p-3 bg-accent/30 rounded-lg"
              >
                <span class="text-sm font-medium text-muted-foreground">{{
                  t('owners.onboarding.taxInfo.taxRate')
                }}</span>
                <span class="text-sm font-semibold text-foreground"
                  >{{ formData.tax_info?.tax_rate }}%</span
                >
              </div>
            </div>
          </div>

          <!-- Documents & Verification Status -->
          <div
            class="bg-gradient-to-br from-card via-card to-green-50/20 dark:to-green-950/20 border border-zinc-200/60 rounded-xl shadow-sm overflow-hidden"
          >
            <div class="px-6 py-4 border-b border-border bg-card/50">
              <h3 class="text-base font-bold text-foreground flex items-center gap-2">
                <FileText class="w-5 h-5 text-primary" />
                {{ t('owners.onboarding.review.documents') }}
              </h3>
            </div>
            <div class="p-6 space-y-6">
              <!-- Verification Status Badge -->
              <div
                class="flex items-center justify-between p-4 bg-accent/30 rounded-lg border border-zinc-200/60"
              >
                <span class="text-sm font-medium text-foreground">{{
                  t('owners.onboarding.review.verificationStatus')
                }}</span>
                <span
                  v-if="canVerify"
                  class="inline-flex items-center px-3 py-1.5 rounded-full text-xs font-semibold bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-200 border border-green-200 dark:border-green-800"
                >
                  <CheckCircle class="w-3.5 h-3.5 mr-1.5" />
                  {{ t('owners.verificationStatus.verified') }}
                </span>
                <span
                  v-else
                  class="inline-flex items-center px-3 py-1.5 rounded-full text-xs font-semibold bg-yellow-100 dark:bg-yellow-900/30 text-yellow-800 dark:text-yellow-200 border border-yellow-200 dark:border-yellow-800"
                >
                  <AlertCircle class="w-3.5 h-3.5 mr-1.5" />
                  {{ t('owners.verificationStatus.pending') }}
                </span>
              </div>

              <!-- Uploaded Documents List -->
              <div>
                <div
                  class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3"
                >
                  {{ t('owners.onboarding.review.uploadedDocuments') }}:
                </div>
                <div class="space-y-2.5">
                  <div
                    v-if="documentFiles.identity_card"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.identityCard') }}
                    </span>
                  </div>
                  <div
                    v-if="documentFiles.title_deed"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.titleDeed') }}
                    </span>
                  </div>
                  <div
                    v-if="documentFiles.bank_statement"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.bankStatement') }}
                    </span>
                  </div>
                  <div
                    v-if="documentFiles.tax_assessment"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.taxAssessment') }}
                    </span>
                  </div>
                  <div
                    v-if="documentFiles.electricity_bill"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.electricityBill') }}
                    </span>
                  </div>
                  <div
                    v-if="documentFiles.water_bill"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.waterBill') }}
                    </span>
                  </div>
                  <div
                    v-if="documentFiles.insurance_policy"
                    class="flex items-center gap-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg border border-green-200 dark:border-green-800"
                  >
                    <CheckCircle class="w-5 h-5 text-green-600 dark:text-green-400 flex-shrink-0" />
                    <span class="text-sm font-medium text-green-900 dark:text-green-100">
                      {{ t('owners.onboarding.documents.insurancePolicy') }}
                    </span>
                  </div>
                </div>

                <!-- Warning for missing documents -->
                <div
                  v-if="!canVerify"
                  class="mt-4 p-4 bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-lg"
                >
                  <div class="flex items-start gap-3">
                    <AlertCircle
                      class="w-5 h-5 text-yellow-600 dark:text-yellow-400 flex-shrink-0 mt-0.5"
                    />
                    <div class="flex-1">
                      <p class="text-sm font-medium text-yellow-900 dark:text-yellow-100 mb-1">
                        {{ t('owners.onboarding.review.missingDocumentsTitle', 'Missing Required Documents') }}
                      </p>
                      <p class="text-xs text-yellow-700 dark:text-yellow-300">
                        {{ t('owners.onboarding.review.missingDocumentsWarning') }}
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Bank Account -->
          <div
            v-if="addBankAccount && bankAccountData.bank_name"
            class="bg-gradient-to-br from-card via-card to-indigo-50/20 dark:to-indigo-950/20 border border-zinc-200/60 rounded-xl shadow-sm overflow-hidden"
          >
            <div class="px-6 py-4 border-b border-border bg-card/50">
              <h3 class="text-base font-bold text-foreground flex items-center gap-2">
                <CreditCard class="w-5 h-5 text-primary" />
                {{ t('owners.onboarding.review.bankAccount') }}
              </h3>
            </div>
            <div class="p-6 space-y-4">
              <div class="flex items-start justify-between p-3 bg-accent/30 rounded-lg">
                <span class="text-sm font-medium text-muted-foreground">{{
                  t('owners.onboarding.bankAccount.bankName')
                }}</span>
                <span class="text-sm font-semibold text-foreground">{{
                  bankAccountData.bank_name
                }}</span>
              </div>
              <div class="flex items-start justify-between p-3 bg-accent/30 rounded-lg">
                <span class="text-sm font-medium text-muted-foreground">{{
                  t('owners.onboarding.bankAccount.accountNumber')
                }}</span>
                <span class="text-sm font-semibold text-foreground font-mono">{{
                  bankAccountData.account_number
                }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <FormFixedFooter
      :left-label="t('common.buttons.back')"
      :show-left="currentStep > 1"
      :right-label="
        isSubmitting
          ? t('common.labels.loading')
          : currentStep === totalSteps
            ? t('common.buttons.submit', 'Submit')
            : t('common.buttons.next')
      "
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting || (currentStep === totalSteps && !canSubmit) || (!canProceedToNext && currentStep !== totalSteps)"
      :progress="{ totalSteps, currentStep, stepLabels }"
      @left-click="previousStep"
      @right-click="currentStep === totalSteps ? handleComplete() : nextStep()"
    />

    <!-- Success Modal - With Next Best Actions -->
    <Transition name="bounce">
      <div
        v-if="showSuccess"
        class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-900/30 backdrop-blur-sm p-4"
      >
        <div
          class="bg-white rounded-2xl shadow-2xl p-8 max-w-md w-full text-center relative overflow-hidden border border-zinc-100"
        >
          <div
            class="absolute inset-x-0 top-0 h-32 bg-gradient-to-br from-zinc-50 to-green-100 -z-10"
          ></div>
          <div
            class="w-24 h-24 rounded-full bg-green-500 flex items-center justify-center mx-auto -mt-12 shadow-lg relative"
          >
            <CheckCircle class="w-12 h-12 text-white" stroke-width="2.5" />
          </div>
          <h3 class="text-2xl font-bold text-zinc-900 mt-6 mb-2">
            {{ t('owners.messages.createSuccess', 'Owner created successfully!') }}
          </h3>
          <p class="text-sm text-zinc-500 mb-8">
            {{ createdOwnerName }} {{ t('owners.onboarding.success.subtext', 'is now registered. What would you like to do next?') }}
          </p>

          <!-- Next Best Actions -->
          <div class="space-y-3 mb-6">
            <!-- Primary Action: Add Property -->
          <button
              @click="router.push(`/properties/create?owner_id=${createdOwnerId}`)"
              class="w-full flex items-center justify-center gap-2 px-6 py-3 bg-primary text-white rounded-lg hover:bg-primary-700 transition-colors font-medium text-sm"
            >
              <Home class="w-4 h-4" />
              {{ t('owners.onboarding.success.addProperty', 'Add a property') }}
            </button>

            <!-- Secondary Action: View Profile -->
            <button
              @click="router.push(`/owner-management/${createdOwnerId}`)"
              class="w-full flex items-center justify-center gap-2 px-6 py-3 border-2 border-zinc-200 text-primary rounded-lg hover:bg-zinc-50 transition-colors font-medium text-sm"
            >
              <User class="w-4 h-4" />
              {{ t('owners.onboarding.success.viewProfile', 'View profile') }}
            </button>

            <!-- Tertiary Action: Onboard Another -->
            <button
              @click="router.push('/owner-management/onboard')"
              class="w-full text-sm text-zinc-500 hover:text-primary underline py-2"
            >
              {{ t('owners.onboarding.success.onboardAnother', 'Onboard another owner') }}
          </button>
          </div>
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
          class="bg-white rounded-2xl shadow-xl p-8 max-w-sm w-full text-center border border-zinc-100"
        >
          <div
            class="w-12 h-12 rounded-full bg-red-50 flex items-center justify-center mx-auto mb-4"
          >
            <AlertCircle class="w-6 h-6 text-red-500" />
          </div>
          <h3 class="text-lg font-semibold text-zinc-900 mb-2">{{ t('common.labels.error', 'Error') }}</h3>
          <p class="text-sm text-zinc-500 mb-6">
            {{ errorMessage }}
          </p>
          <button
            @click="closeErrorModal"
            class="w-full bg-zinc-900 text-white px-5 py-3 rounded-xl text-sm font-medium hover:bg-zinc-800 transition-colors"
          >
            {{ t('common.buttons.close') }}
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.onboarding-input:focus {
  outline: none;
  box-shadow: 0 0 0 2px rgb(6 44 37 / 0.2);
  border-color: #2563EB;
}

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

.slide-down-enter-active {
  transition: all 0.3s ease-out;
}
.slide-down-leave-active {
  transition: all 0.3s ease-in;
}
.slide-down-enter-from {
  opacity: 0;
  transform: translateY(-10px);
  max-height: 0;
}
.slide-down-leave-to {
  opacity: 0;
  transform: translateY(-10px);
  max-height: 0;
}
.slide-down-enter-to,
.slide-down-leave-from {
  opacity: 1;
  transform: translateY(0);
  max-height: 2000px;
}
</style>
