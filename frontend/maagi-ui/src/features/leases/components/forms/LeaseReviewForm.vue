<template>
  <div class="lease-review-form">
    <div class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900 mb-1">
        {{ t('leases.wizard.steps.review.title') }}
      </h2>
      <p class="text-sm text-gray-600 mb-6">
        {{ t('leases.wizard.review.reviewDescription') }}
      </p>

      <div class="space-y-6">
        <!-- Property Details Section -->
        <div class="border border-gray-200 rounded-lg">
          <div
            class="flex items-center justify-between bg-gray-50 px-4 py-3 border-b border-gray-200 rounded-t-lg"
          >
            <h3 class="font-medium text-gray-900">
              {{ t('leases.wizard.review.propertyDetails') }}
            </h3>
            <button
              type="button"
              @click="$emit('edit-step', 0)"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ t('leases.wizard.review.editSection') }}
            </button>
          </div>
          <div class="p-4 space-y-3">
            <div class="grid grid-cols-2 gap-4">
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.property') }}</p>
                <p class="font-medium text-gray-900">{{ propertyName || '-' }}</p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.unit') }}</p>
                <p class="font-medium text-gray-900">
                  {{ unitName || t('leases.wizard.basicInfo.singleUnit') }}
                </p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.leaseType') }}</p>
                <p class="font-medium text-gray-900">{{ formData.type || '-' }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Lease Details Section -->
        <div class="border border-gray-200 rounded-lg">
          <div
            class="flex items-center justify-between bg-gray-50 px-4 py-3 border-b border-gray-200 rounded-t-lg"
          >
            <h3 class="font-medium text-gray-900">{{ t('leases.wizard.review.leaseDetails') }}</h3>
            <button
              type="button"
              @click="$emit('edit-step', 0)"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ t('leases.wizard.review.editSection') }}
            </button>
          </div>
          <div class="p-4 space-y-3">
            <div class="grid grid-cols-2 gap-4">
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.startDate') }}</p>
                <p class="font-medium text-gray-900">{{ formatDate(formData.startDate) }}</p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.endDate') }}</p>
                <p class="font-medium text-gray-900">{{ formatDate(formData.endDate) }}</p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.duration') }}</p>
                <p class="font-medium text-gray-900">
                  {{ leaseDuration }} {{ t('common.duration.months') }}
                </p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.status') }}</p>
                <p class="font-medium text-gray-900">
                  <span :class="['px-2 py-1 rounded-full text-xs font-medium', statusClass]">
                    {{ t(`leases.${formData.status || 'draft'}`) }}
                  </span>
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Financial Details Section -->
        <div class="border border-gray-200 rounded-lg">
          <div
            class="flex items-center justify-between bg-gray-50 px-4 py-3 border-b border-gray-200 rounded-t-lg"
          >
            <h3 class="font-medium text-gray-900">
              {{ t('leases.wizard.review.financialDetails') }}
            </h3>
            <button
              type="button"
              @click="$emit('edit-step', 0)"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ t('leases.wizard.review.editSection') }}
            </button>
          </div>
          <div class="p-4 space-y-3">
            <div class="grid grid-cols-2 md:grid-cols-3 gap-4">
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.rentAmount') }}</p>
                <p class="font-medium text-gray-900">{{ formatCurrency(formData.rentAmount) }}</p>
              </div>
              <div>
                <p class="text-sm text-gray-500">
                  {{ t('leases.wizard.basicInfo.securityDeposit') }}
                </p>
                <p class="font-medium text-gray-900">
                  {{ formatCurrency(formData.securityDeposit) }}
                </p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.basicInfo.paymentDay') }}</p>
                <p class="font-medium text-gray-900">
                  {{ t('leases.wizard.review.paymentDayOfMonth', { day: formData.paymentDay }) }}
                </p>
              </div>
            </div>

            <!-- First-invoice composition preview (config-resolved) -->
            <div v-if="(formData.rentAmount || 0) > 0" class="mt-4">
              <LeaseFirstInvoicePreview
                :rent="formData.rentAmount || 0"
                :lease-type="formData.type"
                :composition-choice="formData.compositionChoice"
                :security-deposit="formData.securityDeposit"
                :term-months="formData.terms?.duration"
              />
            </div>

            <!-- Recurring Fees -->
            <div
              v-if="formData.fees?.recurringFees && formData.fees.recurringFees.length > 0"
              class="col-span-full pt-3 border-t border-gray-200"
            >
              <p class="text-sm font-medium text-gray-700 mb-2">
                {{ t('leases.wizard.review.recurringFees') }}
              </p>
              <div class="space-y-1">
                <div
                  v-for="(fee, index) in formData.fees.recurringFees"
                  :key="index"
                  class="flex justify-between text-sm"
                >
                  <span class="text-gray-600">{{ fee.name }}</span>
                  <span class="font-medium text-gray-900">{{ formatCurrency(fee.amount) }}</span>
                </div>
              </div>
              <div
                class="flex justify-between text-sm font-semibold text-gray-900 mt-2 pt-2 border-t border-gray-100"
              >
                <span>{{ t('leases.wizard.review.totalMonthly') }}</span>
                <span>{{ formatCurrency(totalMonthly) }}</span>
              </div>
            </div>

            <!-- One-Time Fees -->
            <div
              v-if="formData.fees?.oneTimeFees && formData.fees.oneTimeFees.length > 0"
              class="col-span-full pt-3 border-t border-gray-200"
            >
              <p class="text-sm font-medium text-gray-700 mb-2">
                {{ t('leases.wizard.review.oneTimeFees') }}
              </p>
              <div class="space-y-1">
                <div
                  v-for="(fee, index) in formData.fees.oneTimeFees"
                  :key="index"
                  class="flex justify-between text-sm"
                >
                  <span class="text-gray-600">{{ fee.name }}</span>
                  <span class="font-medium text-gray-900">{{ formatCurrency(fee.amount) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Terms Section -->
        <div class="border border-gray-200 rounded-lg">
          <div
            class="flex items-center justify-between bg-gray-50 px-4 py-3 border-b border-gray-200 rounded-t-lg"
          >
            <h3 class="font-medium text-gray-900">{{ t('leases.wizard.review.termsDetails') }}</h3>
            <button
              type="button"
              @click="$emit('edit-step', 1)"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ t('leases.wizard.review.editSection') }}
            </button>
          </div>
          <div class="p-4 space-y-3">
            <div class="grid grid-cols-2 gap-4">
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.terms.autoRenewal') }}</p>
                <p class="font-medium text-gray-900">
                  {{ formData.terms?.autoRenewal ? t('common.yes') : t('common.no') }}
                </p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.terms.noticePeriod') }}</p>
                <p class="font-medium text-gray-900">
                  {{ formData.terms?.noticePeriod || 30 }} {{ t('common.days') }}
                </p>
              </div>
              <div>
                <p class="text-sm text-gray-500">{{ t('leases.wizard.terms.petsAllowed') }}</p>
                <p class="font-medium text-gray-900">
                  {{ formData.terms?.pets?.allowed ? t('common.yes') : t('common.no') }}
                </p>
              </div>
              <div>
                <p class="text-sm text-gray-500">
                  {{ t('leases.wizard.terms.sublettingAllowed') }}
                </p>
                <p class="font-medium text-gray-900">
                  {{ formData.terms?.subletting?.allowed ? t('common.yes') : t('common.no') }}
                </p>
              </div>
            </div>

            <!-- Utilities -->
            <div v-if="formData.terms?.utilities?.included?.length > 0">
              <p class="text-sm text-gray-500 mb-1">
                {{ t('leases.wizard.terms.utilitiesIncluded') }}
              </p>
              <div class="flex flex-wrap gap-2">
                <span
                  v-for="utility in formData.terms.utilities.included"
                  :key="utility"
                  class="px-2 py-1 bg-blue-100 text-blue-800 text-xs rounded-full"
                >
                  {{ t(`leases.wizard.terms.utilities.${utility}`) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Parties Section -->
        <div class="border border-gray-200 rounded-lg">
          <div
            class="flex items-center justify-between bg-gray-50 px-4 py-3 border-b border-gray-200 rounded-t-lg"
          >
            <h3 class="font-medium text-gray-900">
              {{ t('leases.wizard.review.partiesDetails') }}
            </h3>
            <button
              type="button"
              @click="$emit('edit-step', 2)"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ t('leases.wizard.review.editSection') }}
            </button>
          </div>
          <div class="p-4 space-y-3">
            <div>
              <p class="text-sm text-gray-500">{{ t('leases.wizard.parties.primaryRenter') }}</p>
              <p class="font-medium text-gray-900">{{ renterName || '-' }}</p>
            </div>

            <div v-if="formData.parties && formData.parties.length > 0">
              <p class="text-sm text-gray-500 mb-2">
                {{ t('leases.wizard.parties.additionalParties') }}
              </p>
              <div class="space-y-2">
                <div
                  v-for="(party, index) in formData.parties"
                  :key="index"
                  class="flex items-center justify-between p-2 bg-gray-50 rounded"
                >
                  <span class="text-sm text-gray-900">{{
                    t('leases.wizard.parties.partyNumber', { number: index + 1 })
                  }}</span>
                  <span class="text-sm text-gray-600">{{
                    t(`leases.wizard.parties.roles.${party.role}`)
                  }}</span>
                </div>
              </div>
            </div>

            <div class="flex items-center mt-2">
              <span class="text-sm text-gray-500 mr-2"
                >{{ t('leases.wizard.parties.sendPortalInvite') }}:</span
              >
              <span class="font-medium text-gray-900">{{
                formData.sendPortalInvite ? t('common.yes') : t('common.no')
              }}</span>
            </div>
          </div>
        </div>

        <!-- Summary Box -->
        <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
          <h3 class="font-medium text-blue-900 mb-3">
            {{ t('leases.wizard.review.moveInSummary') }}
          </h3>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <p class="text-sm text-blue-700">{{ t('leases.wizard.review.firstMonthRent') }}</p>
              <p class="font-bold text-blue-900">{{ formatCurrency(formData.rentAmount) }}</p>
            </div>
            <div>
              <p class="text-sm text-blue-700">{{ t('leases.wizard.review.securityDeposit') }}</p>
              <p class="font-bold text-blue-900">{{ formatCurrency(formData.securityDeposit) }}</p>
            </div>
            <div class="col-span-2 pt-2 border-t border-blue-200">
              <div class="flex justify-between">
                <p class="text-blue-700">{{ t('leases.wizard.review.totalDueAtMoveIn') }}</p>
                <p class="font-bold text-blue-900 text-lg">{{ formatCurrency(totalMoveIn) }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { CreateLeaseRequest } from '@/types/lease'
import LeaseFirstInvoicePreview from '../LeaseFirstInvoicePreview.vue'

const { t, locale } = useI18n()

interface Props {
  modelValue: Partial<CreateLeaseRequest> // Use modelValue for consistency with other forms
  propertyName?: string
  unitName?: string
  renterName?: string
  isEditMode?: boolean
  errors?: Record<string, string>
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: () => ({}),
  propertyName: '',
  unitName: '',
  renterName: '',
  isEditMode: false,
  errors: () => ({}),
})

const emit = defineEmits<{
  'edit-step': [stepIndex: number]
  valid: [isValid: boolean]
}>()

// Alias for backward compatibility with template
const formData = computed(() => props.modelValue || {})

// Review step is always valid - just showing a summary
function validate(): boolean {
  emit('valid', true)
  return true
}

// Expose validate method for consistency
defineExpose({ validate })

// Computed
const leaseDuration = computed(() => {
  if (!formData.value.startDate || !formData.value.endDate) return 0
  const start = new Date(formData.value.startDate)
  const end = new Date(formData.value.endDate)
  const months =
    (end.getFullYear() - start.getFullYear()) * 12 + (end.getMonth() - start.getMonth())
  return Math.max(0, months)
})

const totalMoveIn = computed(() => {
  return (formData.value.rentAmount || 0) + (formData.value.securityDeposit || 0)
})

const totalMonthly = computed(() => {
  const recurringSum = (formData.value.fees?.recurringFees ?? []).reduce(
    (sum, fee) => sum + (fee.amount || 0),
    0,
  )
  return (formData.value.rentAmount || 0) + recurringSum
})

const statusClass = computed(() => {
  const statusClasses: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-800',
    pending: 'bg-yellow-100 text-yellow-800',
    active: 'bg-green-100 text-green-800',
    expired: 'bg-red-100 text-red-800',
    terminated: 'bg-gray-100 text-gray-800',
  }
  return statusClasses[formData.value.status || 'draft'] || 'bg-gray-100 text-gray-800'
})

function formatDate(dateString?: string): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

function formatCurrency(amount?: number): string {
  if (amount === undefined || amount === null) return '-'
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(amount)
}
</script>

<style scoped>
.card {
  @apply bg-white rounded-lg shadow;
}
</style>
