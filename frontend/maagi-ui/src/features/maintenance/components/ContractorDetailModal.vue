<template>
  <Teleport to="body">
    <div
      v-if="show"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="modal-title"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        <!-- Backdrop -->
        <div
          class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
          @click="$emit('close')"
        ></div>

        <!-- Modal Panel -->
        <span class="hidden sm:inline-block sm:align-middle sm:h-screen">&#8203;</span>
        <div
          class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full"
        >
          <!-- Header -->
          <div class="bg-blue-600 px-6 py-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center">
                <div class="flex-shrink-0 h-12 w-12 rounded-full bg-white flex items-center justify-center">
                  <span class="text-blue-600 font-bold text-lg">
                    {{ getInitials(contractor.name) }}
                  </span>
                </div>
                <div class="ml-4">
                  <h3 class="text-lg font-semibold text-white">{{ contractor.name }}</h3>
                  <p v-if="contractor.company" class="text-sm text-blue-100">{{ contractor.company }}</p>
                </div>
              </div>
              <button
                @click="$emit('close')"
                class="text-white hover:text-blue-100 focus:outline-none"
              >
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>
          </div>

          <!-- Content -->
          <div class="px-6 py-4 max-h-[60vh] overflow-y-auto">
            <!-- Status Badge -->
            <div class="mb-4">
              <span
                class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
                :class="getStatusClasses(contractor.status)"
              >
                {{ formatStatus(contractor.status) }}
              </span>
              <span
                v-if="contractor.emergencyAvailable"
                class="ml-2 inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-red-100 text-red-800"
              >
                24/7 Emergency Available
              </span>
            </div>

            <!-- Contact Information -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.contactInfo") }}</h4>
              <div class="grid grid-cols-2 gap-4">
                <div class="flex items-center text-sm text-gray-600">
                  <EnvelopeIcon class="h-4 w-4 mr-2 text-gray-400" />
                  <a :href="`mailto:${contractor.email}`" class="hover:text-blue-600">
                    {{ contractor.email }}
                  </a>
                </div>
                <div class="flex items-center text-sm text-gray-600">
                  <PhoneIcon class="h-4 w-4 mr-2 text-gray-400" />
                  <a :href="`tel:${contractor.phone}`" class="hover:text-blue-600">
                    {{ contractor.phone }}
                  </a>
                </div>
                <div v-if="contractor.address" class="col-span-2 flex items-start text-sm text-gray-600">
                  <MapPinIcon class="h-4 w-4 mr-2 text-gray-400 mt-0.5" />
                  {{ contractor.address }}
                </div>
              </div>
            </div>

            <!-- Specialties -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.specialties") }}</h4>
              <div class="flex flex-wrap gap-2">
                <span
                  v-for="specialty in contractor.specialties"
                  :key="specialty"
                  class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800"
                >
                  {{ formatSpecialty(specialty) }}
                </span>
              </div>
            </div>

            <!-- Performance Stats -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.performance") }}</h4>
              <div class="grid grid-cols-3 gap-4">
                <div class="bg-gray-50 rounded-lg p-3 text-center">
                  <div class="flex items-center justify-center mb-1">
                    <StarIcon class="h-5 w-5 text-yellow-400" />
                  </div>
                  <p class="text-lg font-semibold text-gray-900">
                    {{ contractor.averageRating ? contractor.averageRating.toFixed(1) : 'N/A' }}
                  </p>
                  <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.rating") }}</p>
                </div>
                <div class="bg-gray-50 rounded-lg p-3 text-center">
                  <p class="text-lg font-semibold text-gray-900">{{ contractor.completedJobs }}</p>
                  <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.completedJobs") }}</p>
                </div>
                <div class="bg-gray-50 rounded-lg p-3 text-center">
                  <p class="text-lg font-semibold text-gray-900">{{ contractor.totalJobs }}</p>
                  <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.totalJobs") }}</p>
                </div>
              </div>
            </div>

            <!-- Rates -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.rates") }}</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.hourlyRate") }}</p>
                    <p class="text-lg font-semibold text-gray-900">
                      {{ formatCurrency(contractor.rates?.hourlyRate || 0) }}/hr
                    </p>
                  </div>
                  <div v-if="contractor.rates?.emergencyRate">
                    <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.emergencyRate") }}</p>
                    <p class="text-lg font-semibold text-gray-900">
                      {{ formatCurrency(contractor.rates.emergencyRate) }}/hr
                    </p>
                  </div>
                  <div v-if="contractor.rates?.minimumCharge">
                    <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.minimumCharge") }}</p>
                    <p class="text-sm font-medium text-gray-700">
                      {{ formatCurrency(contractor.rates.minimumCharge) }}
                    </p>
                  </div>
                  <div v-if="contractor.rates?.travelFee">
                    <p class="text-xs text-gray-500">{{ t("maintenance.contractor.detail.travelFee") }}</p>
                    <p class="text-sm font-medium text-gray-700">
                      {{ formatCurrency(contractor.rates.travelFee) }}
                    </p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Availability -->
            <div class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.availability") }}</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <div class="flex justify-between items-center mb-2">
                  <span class="text-sm text-gray-600">{{ t("maintenance.contractor.detail.workingHours") }}</span>
                  <span class="text-sm font-medium text-gray-900">
                    {{ contractor.availability?.startTime }} - {{ contractor.availability?.endTime }}
                  </span>
                </div>
                <div class="flex gap-1">
                  <span
                    v-for="(day, key) in daysOfWeek"
                    :key="key"
                    class="flex-1 text-center py-1 rounded text-xs font-medium"
                    :class="contractor.availability?.[key] ? 'bg-green-100 text-green-800' : 'bg-gray-200 text-gray-500'"
                  >
                    {{ day }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Certifications -->
            <div v-if="contractor.certifications?.length" class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.certifications") }}</h4>
              <div class="space-y-2">
                <div
                  v-for="cert in contractor.certifications"
                  :key="cert.id"
                  class="flex items-center justify-between bg-gray-50 rounded-lg p-3"
                >
                  <div>
                    <p class="text-sm font-medium text-gray-900">{{ cert.name }}</p>
                    <p class="text-xs text-gray-500">{{ cert.issuingBody }}</p>
                  </div>
                  <div class="text-right">
                    <span
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                      :class="cert.verified ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800'"
                    >
                      {{ cert.verified ? 'Verified' : 'Pending' }}
                    </span>
                    <p class="text-xs text-gray-500 mt-1">{{ t("maintenance.contractor.detail.expires") }}: {{ formatDate(cert.expiryDate) }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Insurance -->
            <div v-if="contractor.insuranceInfo" class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.insurance") }}</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <div class="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <p class="text-gray-500">{{ t("maintenance.contractor.detail.liabilityInsurance") }}</p>
                    <p class="font-medium text-gray-900">
                      {{ contractor.insuranceInfo.hasLiabilityInsurance ? 'Yes' : 'No' }}
                      <span v-if="contractor.insuranceInfo.liabilityAmount">
                        ({{ formatCurrency(contractor.insuranceInfo.liabilityAmount) }})
                      </span>
                    </p>
                  </div>
                  <div>
                    <p class="text-gray-500">{{ t("maintenance.contractor.detail.workersComp") }}</p>
                    <p class="font-medium text-gray-900">
                      {{ contractor.insuranceInfo.hasWorkerCompensation ? 'Yes' : 'No' }}
                    </p>
                  </div>
                  <div v-if="contractor.insuranceInfo.insuranceCompany">
                    <p class="text-gray-500">{{ t("maintenance.contractor.detail.insuranceCompany") }}</p>
                    <p class="font-medium text-gray-900">{{ contractor.insuranceInfo.insuranceCompany }}</p>
                  </div>
                  <div v-if="contractor.insuranceInfo.expiryDate">
                    <p class="text-gray-500">{{ t("maintenance.contractor.detail.expires") }}</p>
                    <p class="font-medium text-gray-900">{{ formatDate(contractor.insuranceInfo.expiryDate) }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Notes -->
            <div v-if="contractor.notes" class="mb-6">
              <h4 class="text-sm font-semibold text-gray-900 mb-2">{{ t("maintenance.contractor.detail.notes") }}</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <p class="text-sm text-gray-700">{{ contractor.notes }}</p>
              </div>
            </div>
          </div>

          <!-- Footer Actions -->
          <div class="bg-gray-50 px-6 py-4 flex justify-end space-x-3">
            <button
              @click="$emit('close')"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              {{ t("common.close") }}
            </button>
            <button
              @click="$emit('edit', contractor)"
              class="px-4 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              {{ t("maintenance.contractor.detail.editContractor") }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Contractor, ContractorStatus } from '@/types/maintenance'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import {
  XMarkIcon,
  EnvelopeIcon,
  PhoneIcon,
  MapPinIcon,
  StarIcon
} from '@heroicons/vue/24/outline'

const { t } = useI18n()

const props = defineProps<{
  contractor: Contractor
  show: boolean
}>()

defineEmits<{
  close: []
  edit: [contractor: Contractor]
}>()

const daysOfWeek = {
  monday: 'Mon',
  tuesday: 'Tue',
  wednesday: 'Wed',
  thursday: 'Thu',
  friday: 'Fri',
  saturday: 'Sat',
  sunday: 'Sun'
}

function getInitials(name: string): string {
  return name
    .split(' ')
    .map(n => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
}

function formatSpecialty(specialty: string): string {
  // Use i18n translation for specialty categories
  const translationKey = `maintenance.${specialty}`
  const translated = t(translationKey)
  // Fall back to formatted string if translation not found
  if (translated === translationKey) {
    return specialty
      .split('_')
      .map(word => word.charAt(0).toUpperCase() + word.slice(1))
      .join(' ')
  }
  return translated
}

function formatStatus(status: ContractorStatus): string {
  const statusMap: Record<ContractorStatus, string> = {
    active: 'Active',
    inactive: 'Inactive',
    suspended: 'Suspended',
    pending_approval: 'Pending Approval',
    pending: 'Pending',
    declined: 'Declined',
    blacklisted: 'Blacklisted'
  }
  return statusMap[status] || status
}

function getStatusClasses(status: ContractorStatus): string {
  const classMap: Record<ContractorStatus, string> = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800',
    pending_approval: 'bg-yellow-100 text-yellow-800',
    pending: 'bg-yellow-100 text-yellow-800',
    declined: 'bg-red-100 text-red-800',
    blacklisted: 'bg-black text-white'
  }
  return classMap[status] || 'bg-gray-100 text-gray-800'
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } }) || 'N/A'
}
</script>
