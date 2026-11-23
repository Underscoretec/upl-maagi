<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
      <div class="flex">
        <svg class="h-5 w-5 text-red-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
        </svg>
        <div class="ml-3">
          <p class="text-sm text-red-800">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Agreement Details -->
    <div v-else-if="agreement" class="space-y-6">
      <!-- Header -->
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-4">
          <button
            @click="$router.go(-1)"
            class="inline-flex items-center p-2 border border-transparent rounded-full text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <svg class="h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
            </svg>
          </button>
          <div>
            <h1 class="text-2xl font-semibold text-gray-900">{{ agreement.agreementNumber }}</h1>
            <div class="flex items-center space-x-2 mt-1">
              <span
                :class="{
                  'bg-green-100 text-green-800': agreement.status === 'active',
                  'bg-yellow-100 text-yellow-800': agreement.status === 'pending_signature',
                  'bg-gray-100 text-gray-800': agreement.status === 'draft',
                  'bg-red-100 text-red-800': agreement.status === 'expired' || agreement.status === 'terminated',
                  'bg-purple-100 text-purple-800': agreement.status === 'cancelled'
                }"
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
              >
                {{ getStatusText(agreement.status) }}
              </span>
              <span
                v-if="agreement.requiresRenewal"
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-orange-100 text-orange-800"
              >
                {{ $t('agreement.requiresRenewal') }}
              </span>
            </div>
          </div>
        </div>
        <div class="flex items-center space-x-3">
          <button
            v-if="agreement.status === 'draft'"
            @click="editAgreement"
            class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <svg class="-ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
            </svg>
            {{ $t('common.edit') }}
          </button>
          <button
            v-if="agreement.status === 'draft'"
            @click="submitForSignature"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <svg class="-ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            {{ $t('agreement.submitForSignature') }}
          </button>
          <button
            v-if="agreement.status === 'pending_signature' && !agreement.signedByOwnerAt"
            @click="showSignOwnerModal = true"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500"
          >
            <svg class="-ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
            </svg>
            {{ $t('agreement.signAsOwner') }}
          </button>
          <button
            v-if="agreement.status === 'pending_signature' && !agreement.signedByAgencyAt"
            @click="showSignAgencyModal = true"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500"
          >
            <svg class="-ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
            </svg>
            {{ $t('agreement.signAsAgency') }}
          </button>
          <button
            v-if="agreement.status === 'active'"
            @click="showTerminateModal = true"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-red-600 hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
          >
            <svg class="-ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
            {{ $t('agreement.terminate') }}
          </button>
        </div>
      </div>

      <!-- Agreement Overview -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('agreement.overview') }}</h2>
        </div>
        <div class="px-6 py-4">
          <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.type.title') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ getTypeText(agreement.agreementType) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.startDate') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatDate(agreement.startDate) }}</dd>
            </div>
            <div v-if="agreement.endDate">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.endDate') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatDate(agreement.endDate) }}</dd>
            </div>
            <div v-if="agreement.daysUntilExpiry !== undefined">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.daysUntilExpiry') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.daysUntilExpiry }} {{ $t('common.days') }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.autoRenewal') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">
                <span
                  :class="{
                    'bg-green-100 text-green-800': agreement.autoRenewal,
                    'bg-gray-100 text-gray-800': !agreement.autoRenewal
                  }"
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                >
                  {{ agreement.autoRenewal ? $t('common.yes') : $t('common.no') }}
                </span>
              </dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.propertyScope') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ getPropertyScopeText(agreement.propertyScope) }}</dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Financial Terms -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('agreement.financialTerms') }}</h2>
        </div>
        <div class="px-6 py-4">
          <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.managementFeeType') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ getFeeTypeText(agreement.managementFeeType) }}</dd>
            </div>
            <div v-if="agreement.managementFeePercentage">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.managementFeePercentage') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.managementFeePercentage }}%</dd>
            </div>
            <div v-if="agreement.managementFeeFixedAmount">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.managementFeeFixed') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatCurrency(agreement.managementFeeFixedAmount, agreement.managementFeeCurrency) }}</dd>
            </div>
            <div v-if="agreement.lettingCommissionPercentage">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.lettingCommission') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.lettingCommissionPercentage }}%</dd>
            </div>
            <div v-if="agreement.renewalCommissionPercentage">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.renewalCommission') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.renewalCommissionPercentage }}%</dd>
            </div>
            <div v-if="agreement.saleCommissionPercentage">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.saleCommission') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.saleCommissionPercentage }}%</dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Payment Terms -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('agreement.paymentTerms') }}</h2>
        </div>
        <div class="px-6 py-4">
          <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.paymentFrequency') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ getFrequencyText(agreement.paymentFrequency) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.paymentDueDays') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.paymentDueDays }} {{ $t('common.days') }}</dd>
            </div>
            <div v-if="agreement.latePaymentFee">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.latePaymentFee') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatCurrency(agreement.latePaymentFee, agreement.managementFeeCurrency) }}</dd>
            </div>
          </dl>
        </div>
      </div>

      <!-- Termination Terms -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('agreement.terminationTerms') }}</h2>
        </div>
        <div class="px-6 py-4">
          <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.terminationNoticeDays') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.terminationNoticeDays }} {{ $t('common.days') }}</dd>
            </div>
            <div v-if="agreement.earlyTerminationFee">
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.earlyTerminationFee') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatCurrency(agreement.earlyTerminationFee, agreement.managementFeeCurrency) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.governingLaw') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ agreement.governingLaw }}</dd>
            </div>
          </dl>
          <div v-if="agreement.terminationConditions" class="mt-6">
            <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.terminationConditions') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ agreement.terminationConditions }}</dd>
          </div>
        </div>
      </div>

      <!-- Signature Status -->
      <div class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('agreement.signatureStatus') }}</h2>
        </div>
        <div class="px-6 py-4">
          <div class="space-y-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center">
                <div
                  :class="{
                    'bg-green-100': agreement.signedByOwnerAt,
                    'bg-gray-100': !agreement.signedByOwnerAt
                  }"
                  class="flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center"
                >
                  <svg
                    :class="{
                      'text-green-600': agreement.signedByOwnerAt,
                      'text-gray-400': !agreement.signedByOwnerAt
                    }"
                    class="w-5 h-5"
                    fill="currentColor"
                    viewBox="0 0 20 20"
                  >
                    <path
                      v-if="agreement.signedByOwnerAt"
                      fill-rule="evenodd"
                      d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                      clip-rule="evenodd"
                    />
                    <path
                      v-else
                      fill-rule="evenodd"
                      d="M10 18a8 8 0 100-16 8 8 0 000 16zm1-11a1 1 0 10-2 0v2H7a1 1 0 100 2h2v2a1 1 0 102 0v-2h2a1 1 0 100-2h-2V7z"
                      clip-rule="evenodd"
                    />
                  </svg>
                </div>
                <div class="ml-3">
                  <p class="text-sm font-medium text-gray-900">{{ $t('agreement.ownerSignature') }}</p>
                  <p class="text-sm text-gray-500">
                    {{ agreement.signedByOwnerAt ? formatDateTime(agreement.signedByOwnerAt) : $t('agreement.notSigned') }}
                  </p>
                </div>
              </div>
            </div>
            <div class="flex items-center justify-between">
              <div class="flex items-center">
                <div
                  :class="{
                    'bg-green-100': agreement.signedByAgencyAt,
                    'bg-gray-100': !agreement.signedByAgencyAt
                  }"
                  class="flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center"
                >
                  <svg
                    :class="{
                      'text-green-600': agreement.signedByAgencyAt,
                      'text-gray-400': !agreement.signedByAgencyAt
                    }"
                    class="w-5 h-5"
                    fill="currentColor"
                    viewBox="0 0 20 20"
                  >
                    <path
                      v-if="agreement.signedByAgencyAt"
                      fill-rule="evenodd"
                      d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z"
                      clip-rule="evenodd"
                    />
                    <path
                      v-else
                      fill-rule="evenodd"
                      d="M10 18a8 8 0 100-16 8 8 0 000 16zm1-11a1 1 0 10-2 0v2H7a1 1 0 100 2h2v2a1 1 0 102 0v-2h2a1 1 0 100-2h-2V7z"
                      clip-rule="evenodd"
                    />
                  </svg>
                </div>
                <div class="ml-3">
                  <p class="text-sm font-medium text-gray-900">{{ $t('agreement.agencySignature') }}</p>
                  <p class="text-sm text-gray-500">
                    {{ agreement.signedByAgencyAt ? formatDateTime(agreement.signedByAgencyAt) : $t('agreement.notSigned') }}
                  </p>
                </div>
              </div>
            </div>
            <div v-if="agreement.effectiveDate" class="mt-4 p-3 bg-green-50 rounded-md">
              <p class="text-sm text-green-800">
                <strong>{{ $t('agreement.effectiveDate') }}:</strong> {{ formatDate(agreement.effectiveDate) }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Notes and Special Terms -->
      <div v-if="agreement.notes || agreement.specialTerms" class="bg-white shadow rounded-lg">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">{{ $t('agreement.notesAndTerms') }}</h2>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div v-if="agreement.notes">
            <dt class="text-sm font-medium text-gray-500">{{ $t('common.notes') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ agreement.notes }}</dd>
          </div>
          <div v-if="agreement.specialTerms">
            <dt class="text-sm font-medium text-gray-500">{{ $t('agreement.specialTerms') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ agreement.specialTerms }}</dd>
          </div>
        </div>
      </div>
    </div>

    <!-- Sign Owner Modal -->
    <SignatureModal
      v-if="showSignOwnerModal"
      :title="$t('agreement.signAsOwner')"
      @close="showSignOwnerModal = false"
      @sign="signAsOwner"
    />

    <!-- Sign Agency Modal -->
    <SignatureModal
      v-if="showSignAgencyModal"
      :title="$t('agreement.signAsAgency')"
      @close="showSignAgencyModal = false"
      @sign="signAsAgency"
    />

    <!-- Terminate Modal -->
    <TerminateAgreementModal
      v-if="showTerminateModal"
      @close="showTerminateModal = false"
      @terminate="terminateAgreement"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAgreementStore } from '@/stores/agreement'
import type { SignAgreementRequest, TerminateAgreementRequest } from '@/stores/agreement'
import SignatureModal from '../components/SignatureModal.vue'
import TerminateAgreementModal from '../components/TerminateAgreementModal.vue'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const agreementStore = useAgreementStore()

// State
const showSignOwnerModal = ref(false)
const showSignAgencyModal = ref(false)
const showTerminateModal = ref(false)

// Computed
const agreement = computed(() => agreementStore.currentAgreement)
const loading = computed(() => agreementStore.loading)
const error = computed(() => agreementStore.error)

// Methods
const fetchAgreement = async () => {
  const agreementId = route.params.id as string
  await agreementStore.getAgreementById(agreementId)
}

const editAgreement = () => {
  router.push(`/agreements/${agreement.value?.id}/edit`)
}

const submitForSignature = async () => {
  if (agreement.value) {
    await agreementStore.submitAgreementForSignature(agreement.value.id)
  }
}

const signAsOwner = async (signatureData: SignAgreementRequest) => {
  if (agreement.value) {
    await agreementStore.signAgreementByOwner(agreement.value.id, signatureData)
    showSignOwnerModal.value = false
  }
}

const signAsAgency = async (signatureData: SignAgreementRequest) => {
  if (agreement.value) {
    await agreementStore.signAgreementByAgency(agreement.value.id, signatureData)
    showSignAgencyModal.value = false
  }
}

const terminateAgreement = async (terminationData: TerminateAgreementRequest) => {
  if (agreement.value) {
    await agreementStore.terminateAgreement(agreement.value.id, terminationData)
    showTerminateModal.value = false
  }
}

// startDate, endDate are calendar dates
const formatDate = (dateString: string | null | undefined) => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

// signedByOwnerAt, signedByAgencyAt are real instants — shown in viewer's local time
const formatDateTime = (dateString: string | null | undefined) => _formatDateTime(dateString, locale.value)

const formatCurrency = (amount: number, currency: string) => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || 'XOF'
  }).format(amount)
}

const getStatusText = (status: string) => {
  return agreementStore.getAgreementStatusText(status as any)
}

const getTypeText = (type: string) => {
  return agreementStore.getAgreementTypeText(type as any)
}

const getPropertyScopeText = (scope: string) => {
  const scopeMap: Record<string, string> = {
    all_current: t('agreement.propertyScope.allCurrent'),
    all_future: t('agreement.propertyScope.allFuture'),
    specific: t('agreement.propertyScope.specific'),
    portfolio: t('agreement.propertyScope.portfolio')
  }
  return scopeMap[scope] || scope
}

const getFeeTypeText = (feeType: string) => {
  const feeTypeMap: Record<string, string> = {
    percentage: t('agreement.feeType.percentage'),
    fixed: t('agreement.feeType.fixed'),
    hybrid: t('agreement.feeType.hybrid')
  }
  return feeTypeMap[feeType] || feeType
}

const getFrequencyText = (frequency: string) => {
  const frequencyMap: Record<string, string> = {
    monthly: t('agreement.frequency.monthly'),
    quarterly: t('agreement.frequency.quarterly'),
    annually: t('agreement.frequency.annually'),
    per_transaction: t('agreement.frequency.perTransaction')
  }
  return frequencyMap[frequency] || frequency
}

// Lifecycle
onMounted(() => {
  fetchAgreement()
})
</script>