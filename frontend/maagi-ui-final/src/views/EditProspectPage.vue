<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import { prospectApi } from '@/services/prospectApi'
import { propertyApi } from '@/services/propertyApi'
import { prospectSchema } from '@/utils/validation'
import { normalizePhoneNumber } from '@/utils/phone'
import type { Property } from '@/types/property'
import type { Prospect } from '@/services/prospectApi'
import { ArrowLeft, Lock } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import { toast } from '@/utils/toast'
import { useRolePermissions } from '@/composables/useRolePermissions'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const { record403Permission, isDenied } = useRolePermissions()

const prospectId = route.params.id as string
const prospect = ref<Prospect | null>(null)
const properties = ref<Property[]>([])
const isSubmitting = ref(false)
const isLoading = ref(true)

const breadcrumbItems = computed(() => [
  { label: t('prospects.list.title', 'Prospect Management'), path: '/prospect-management' },
  { label: prospect.value ? `${prospect.value.first_name} ${prospect.value.last_name}` : t('prospects.edit.title', 'Edit Prospect'), path: `/prospect-management/${prospectId}` },
  { label: t('common.edit', 'Edit') },
])

// Form validation with vee-validate
const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(prospectSchema),
  initialValues: {
    first_name: '',
    last_name: '',
    email: '',
    phone_number: '',
    // property_id and prospect_type removed - not part of UpdateProspectInput
    notes: '',
  },
})

// Form fields with validation
const { value: firstName, errorMessage: firstNameError } = useField<string>('first_name')
const { value: lastName, errorMessage: lastNameError } = useField<string>('last_name')
const { value: email, errorMessage: emailError } = useField<string>('email')
const { value: phoneNumber, errorMessage: phoneNumberError } = useField<string>('phone_number')
// property_id removed - use interested_properties instead
const propertyId = ref('')
const propertyIdError = ref('')
// prospect_type removed - not part of UpdateProspectInput
const prospectType = ref('client')
const prospectTypeError = ref('')
const { value: notes } = useField<string>('notes')

// Extra fields (not in the yup schema, mirror CreateProspectPage):
// desired move date, budget range, source. These drive proforma generation
// (assembler reads them) so editing must include them.
const desiredMoveDate = ref('')
const budgetMinAmount = ref('')
const budgetMaxAmount = ref('')
const budgetCurrency = ref('XOF')
const source = ref<'website' | 'agent' | 'referral' | 'walk_in' | 'social_media' | 'advertisement' | 'unknown'>('unknown')

// Load prospect data
const loadProspect = async () => {
  try {
    const data = await prospectApi.getProspectById(prospectId)
    prospect.value = data

    // Populate form with existing data
    resetForm({
      values: {
        first_name: data.first_name || '',
        last_name: data.last_name || '',
        email: data.email || '',
        phone_number: data.phone_number || data.phone || (data as { PhoneNumber?: string }).PhoneNumber || '',
        notes: data.notes || '',
      },
    })
    // Pre-select first interested property if any
    const ids = (data as { interested_properties?: string[] }).interested_properties
    const firstId = ids?.[0]
    if (firstId) propertyId.value = firstId

    // Hydrate the extra fields from the loaded prospect.
    if (data.desired_move_date) {
      desiredMoveDate.value = String(data.desired_move_date).slice(0, 10)
    }
    const br = data.budget_range as { min?: { amount?: number }; max?: { amount?: number }; currency?: string } | undefined
    if (br) {
      if (br.min?.amount != null) budgetMinAmount.value = String(br.min.amount)
      if (br.max?.amount != null) budgetMaxAmount.value = String(br.max.amount)
      if (br.currency) budgetCurrency.value = br.currency
    }
    if (data.source) source.value = data.source as typeof source.value
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('prospects:read')
      toast.error(t('common.noPermissionForAction', 'You don\'t have permission to perform this action.'), { timeout: 5000 })
    } else {
      console.error('Failed to load prospect:', error)
      toast.error({
        key: 'toasts.prospect.loadFailed',
        fallback: 'Failed to load prospect details',
      }, { timeout: 5000 })
    }
    router.push('/prospect-management')
  }
}

// Load properties
const loadProperties = async () => {
  try {
    const response = await propertyApi.getProperties({ page_size: 100 })
    properties.value = response.data.properties || []
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('properties:read')
    else console.error('Failed to load properties:', error)
    properties.value = []
  }
}

// Form submission handler
const onSubmit = handleSubmit(async (values) => {
  isSubmitting.value = true
  try {
    // Normalize phone number before sending
    const normalizedPhone = normalizePhoneNumber(values.phone_number)

    // Build budget range only when at least one bound is set.
    let budgetRange: { min?: { amount: number; currency: string }; max?: { amount: number; currency: string }; currency: string } | undefined
    if (budgetMinAmount.value || budgetMaxAmount.value) {
      budgetRange = { currency: budgetCurrency.value || 'XOF' }
      if (budgetMinAmount.value) {
        budgetRange.min = { amount: parseInt(budgetMinAmount.value, 10), currency: budgetCurrency.value || 'XOF' }
      }
      if (budgetMaxAmount.value) {
        budgetRange.max = { amount: parseInt(budgetMaxAmount.value, 10), currency: budgetCurrency.value || 'XOF' }
      }
    }

    await prospectApi.updateProspect(prospectId, {
      first_name: values.first_name,
      last_name: values.last_name,
      email: values.email,
      phone_number: normalizedPhone,
      interested_properties: propertyId.value ? [propertyId.value] : undefined,
      desired_move_date: desiredMoveDate.value ? new Date(desiredMoveDate.value).toISOString() : undefined,
      budget_range: budgetRange,
      source: source.value !== 'unknown' ? source.value : undefined,
      notes: values.notes || undefined,
    })
    router.push(`/prospect-management/${prospectId}`)
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('prospects:write')
      toast.error(t('common.noPermissionForAction', 'You don\'t have permission to perform this action.'), { timeout: 5000 })
    } else {
      console.error('Failed to update prospect:', error)
      toast.error({
        key: 'toasts.prospect.updateFailed',
        fallback: 'Failed to update prospect',
      }, { timeout: 5000 })
    }
  } finally {
    isSubmitting.value = false
  }
})

const handleCancel = () => {
  router.push(`/prospect-management/${prospectId}`)
}

onMounted(async () => {
  isLoading.value = true
  await Promise.all([loadProspect(), loadProperties()])
  isLoading.value = false
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('prospects.edit.title', 'Edit Prospect')"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <button
          @click="handleCancel"
          class="inline-flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          {{ t('common.buttons.back', 'Back') }}
        </button>
      </template>
    </PageHeader>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div
        class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
      ></div>
    </div>

    <!-- Form -->
    <div v-else class="max-w-2xl mx-auto">
      <div class="bg-card border border-zinc-200/60 rounded-lg p-6">

        <form @submit="onSubmit" class="space-y-6">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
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
              <label class="block text-sm font-medium text-foreground mb-2">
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

            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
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
              <label class="block text-sm font-medium text-foreground mb-2">
                {{ t('prospects.form.phone', 'Phone Number') }} <span class="text-red-500">*</span>
              </label>
              <input
                v-model="phoneNumber"
                type="tel"
                :placeholder="t('prospects.form.phonePlaceholder', 'Enter phone number')"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="phoneNumberError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
              />
              <p v-if="phoneNumberError" class="text-sm text-red-500 mt-1">{{ phoneNumberError }}</p>
            </div>

            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                {{ t('prospects.form.property', 'Interested Property') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
              </label>
              <div
                v-if="isDenied('properties:read')"
                class="flex items-center gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2.5 text-sm text-amber-800"
              >
                <Lock class="h-4 w-4 shrink-0 text-amber-600" aria-hidden />
                <span>{{ t('common.askManagerToSetUp', 'You don\'t have access to this. Ask your manager to set it up.') }}</span>
              </div>
              <select
                v-else
                v-model="propertyId"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="propertyIdError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
              >
                <option value="">{{ t('prospects.form.selectProperty', 'Select a property') }}</option>
                <option v-for="property in properties" :key="property.id" :value="property.id">
                  {{ property.title || property.property_code || property.id }}
                </option>
              </select>
              <p v-if="propertyIdError" class="text-sm text-red-500 mt-1">{{ propertyIdError }}</p>
            </div>

            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                {{ t('prospects.form.prospectType', 'Prospect Type') }} <span class="text-red-500">*</span>
              </label>
              <select
                v-model="prospectType"
                class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
                :class="prospectTypeError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
              >
                <option value="client">{{ t('prospects.form.types.client', 'Client') }}</option>
                <option value="agent">{{ t('prospects.form.types.agent', 'Agent') }}</option>
                <option value="registered_agency">{{ t('prospects.form.types.registeredAgency', 'Registered Agency') }}</option>
                <option value="unregistered_agency">{{ t('prospects.form.types.unregisteredAgency', 'Unregistered Agency') }}</option>
              </select>
              <p v-if="prospectTypeError" class="text-sm text-red-500 mt-1">{{ prospectTypeError }}</p>
            </div>

            <!-- Desired move date -->
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                {{ t('prospects.form.desiredMoveDate', 'Desired move date') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
              </label>
              <input
                v-model="desiredMoveDate"
                type="date"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              />
            </div>

            <!-- Source -->
            <div>
              <label class="block text-sm font-medium text-foreground mb-2">
                {{ t('prospects.form.source', 'Source') }}
                <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
              </label>
              <select
                v-model="source"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              >
                <option value="unknown">{{ t('prospects.sources.unknown', 'Unknown') }}</option>
                <option value="website">{{ t('prospects.sources.website', 'Website') }}</option>
                <option value="agent">{{ t('prospects.sources.agent', 'Agent') }}</option>
                <option value="referral">{{ t('prospects.sources.referral', 'Referral') }}</option>
                <option value="walk_in">{{ t('prospects.sources.walk_in', 'Walk-in') }}</option>
                <option value="social_media">{{ t('prospects.sources.social_media', 'Social media') }}</option>
                <option value="advertisement">{{ t('prospects.sources.advertisement', 'Advertisement') }}</option>
              </select>
            </div>
          </div>

          <!-- Budget range — three inputs: min, max, currency -->
          <div>
            <label class="block text-sm font-medium text-foreground mb-2">
              {{ t('prospects.form.budgetRange', 'Budget range') }}
              <span class="text-xs text-zinc-500 ml-2">({{ t('common.optional', 'Optional') }})</span>
            </label>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <input
                v-model="budgetMinAmount"
                type="number"
                min="0"
                :placeholder="t('prospects.form.budgetMin', 'Min')"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              />
              <input
                v-model="budgetMaxAmount"
                type="number"
                min="0"
                :placeholder="t('prospects.form.budgetMax', 'Max')"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              />
              <select
                v-model="budgetCurrency"
                class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
              >
                <option value="XOF">XOF</option>
                <option value="USD">USD</option>
                <option value="EUR">EUR</option>
                <option value="GBP">GBP</option>
              </select>
            </div>
            <p class="mt-1.5 text-xs text-muted-foreground">
              {{ t('prospects.form.budgetHint', 'Used by document generation (proforma, first invoice). Leave blank if not yet known.') }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-foreground mb-2">
              {{ t('prospects.form.notes', 'Notes') }}
            </label>
            <textarea
              v-model="notes"
              rows="4"
              :placeholder="t('prospects.form.notesPlaceholder', 'Enter any additional notes...')"
              class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
            ></textarea>
          </div>

          <div class="flex items-center justify-end gap-3 pt-4 border-t border-zinc-200/60">
            <button
              type="button"
              @click="handleCancel"
              class="px-6 py-2 border border-zinc-200/60 rounded-md text-foreground bg-background hover:bg-accent transition-colors"
            >
              {{ t('common.buttons.cancel', 'Cancel') }}
            </button>
            <button
              type="submit"
              :disabled="isSubmitting"
              class="px-6 py-2 bg-primary text-white rounded-md hover:bg-primary/90 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ isSubmitting ? t('common.buttons.saving', 'Saving...') : t('common.buttons.save', 'Save Changes') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

