<template>
  <div class="card">
    <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-orange-100 rounded-lg">
          <BuildingStorefrontIcon class="h-6 w-6 text-orange-600" />
        </div>
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('dashboard.phase11.vendorPayables.title') }}
          </h3>
          <p class="text-sm text-gray-500">
            {{ t('dashboard.phase11.vendorPayables.subtitle') }}
          </p>
        </div>
      </div>
    </div>

    <div class="p-6">
      <!-- Loading -->
      <div v-if="isLoading" class="space-y-4">
        <div v-for="i in 4" :key="i" class="animate-pulse flex justify-between items-center">
          <div class="bg-gray-200 h-4 w-1/3 rounded"></div>
          <div class="bg-gray-200 h-4 w-1/4 rounded"></div>
        </div>
      </div>

      <!-- Error -->
      <div v-else-if="error" class="text-center py-8">
        <ExclamationCircleIcon class="h-10 w-10 text-red-400 mx-auto mb-2" />
        <p class="text-sm text-red-600">{{ t('dashboard.phase11.vendorPayables.errorLoading') }}</p>
      </div>

      <!-- No Data -->
      <div v-else-if="!report || report.total.amount === 0" class="text-center py-8">
        <CheckCircleIcon class="h-10 w-10 text-green-300 mx-auto mb-2" />
        <p class="text-sm text-gray-500">{{ t('dashboard.phase11.vendorPayables.noData') }}</p>
      </div>

      <!-- Content -->
      <div v-else class="space-y-5">
        <!-- Total banner -->
        <div class="flex items-center justify-between p-3 bg-orange-50 rounded-lg">
          <span class="text-sm font-medium text-orange-700">
            {{ t('dashboard.phase11.vendorPayables.total') }}
          </span>
          <span class="text-lg font-bold text-orange-900">
            {{ formatMoney(report.total) }}
          </span>
        </div>

        <!-- Aging buckets -->
        <div class="space-y-2">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.vendorPayables.current') }}</span>
            <span class="font-medium text-green-700">{{ formatMoney(report.current) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.vendorPayables.days31to60') }}</span>
            <span class="font-medium text-yellow-700">{{ formatMoney(report.days_31_60) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.vendorPayables.days61to90') }}</span>
            <span class="font-medium text-orange-700">{{ formatMoney(report.days_61_90) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.vendorPayables.days90plus') }}</span>
            <span class="font-medium text-red-700">{{ formatMoney(report.days_90_plus) }}</span>
          </div>
        </div>

        <!-- Top vendors -->
        <div v-if="report.by_vendor?.length">
          <p class="text-xs font-medium text-gray-500 uppercase tracking-wide mb-2">
            {{ t('dashboard.phase11.vendorPayables.topVendors') }}
          </p>
          <div class="space-y-1">
            <div
              v-for="vendor in topVendors"
              :key="vendor.vendor_id"
              class="flex items-center justify-between"
            >
              <span class="text-sm text-gray-700 truncate max-w-[60%]">{{ vendor.vendor_name }}</span>
              <span class="text-sm font-medium text-gray-900">{{ formatMoney(vendor.balance) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingStorefrontIcon,
  ExclamationCircleIcon,
  CheckCircleIcon,
} from '@heroicons/vue/24/outline'
import { createApiClient, handleApiResponse } from '@/services/apiClient'
import type { ApiResponse } from '@/types/api'
import type { VendorAgingReport, MoneyResponseDTO } from '@/features/expenses/types/expense'
import { formatMoney as sharedFormatMoney } from '@/utils/currency'

const { t } = useI18n()

const report = ref<VendorAgingReport | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

const topVendors = computed(() => (report.value?.by_vendor ?? []).slice(0, 5))

function formatMoney(money: MoneyResponseDTO | null | undefined): string {
  if (!money) return '—'
  return sharedFormatMoney(money.amount_major, money.currency)
}

async function load(): Promise<void> {
  isLoading.value = true
  error.value = null
  try {
    const client = createApiClient({ timeout: 20000 })
    const response = await client.get<ApiResponse<VendorAgingReport>>('/vendors/payables/aging')
    report.value = handleApiResponse(response)
  } catch (e) {
    error.value = String(e)
  } finally {
    isLoading.value = false
  }
}

onMounted(load)
</script>
