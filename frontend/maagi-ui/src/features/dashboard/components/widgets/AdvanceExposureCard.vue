<template>
  <div class="card">
    <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-purple-100 rounded-lg">
          <ArrowTrendingUpIcon class="h-6 w-6 text-purple-600" />
        </div>
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('dashboard.phase11.advanceExposure.title') }}
          </h3>
          <p class="text-sm text-gray-500">
            {{ t('dashboard.phase11.advanceExposure.subtitle') }}
          </p>
        </div>
      </div>
    </div>

    <div class="p-6">
      <!-- Loading -->
      <div v-if="isLoading" class="space-y-4">
        <div v-for="i in 3" :key="i" class="animate-pulse flex justify-between items-center">
          <div class="bg-gray-200 h-4 w-2/5 rounded"></div>
          <div class="bg-gray-200 h-4 w-1/4 rounded"></div>
        </div>
      </div>

      <!-- Error -->
      <div v-else-if="error" class="text-center py-8">
        <ExclamationCircleIcon class="h-10 w-10 text-red-400 mx-auto mb-2" />
        <p class="text-sm text-red-600">{{ t('dashboard.phase11.advanceExposure.errorLoading') }}</p>
      </div>

      <!-- No Data -->
      <div v-else-if="!summary || summary.advance_count === 0" class="text-center py-8">
        <CheckCircleIcon class="h-10 w-10 text-green-300 mx-auto mb-2" />
        <p class="text-sm text-gray-500">{{ t('dashboard.phase11.advanceExposure.noData') }}</p>
      </div>

      <!-- Content -->
      <div v-else class="space-y-5">
        <!-- Header KPIs -->
        <div class="grid grid-cols-2 gap-4">
          <div class="bg-purple-50 rounded-lg p-3">
            <p class="text-xs font-medium text-purple-600 uppercase tracking-wide">
              {{ t('dashboard.phase11.advanceExposure.totalOutstanding') }}
            </p>
            <p class="mt-1 text-xl font-bold text-purple-900">
              {{ formatMoney(summary.total_outstanding) }}
            </p>
          </div>
          <div class="bg-gray-50 rounded-lg p-3">
            <p class="text-xs font-medium text-gray-600 uppercase tracking-wide">
              {{ t('dashboard.phase11.advanceExposure.advanceCount') }}
            </p>
            <p class="mt-1 text-xl font-bold text-gray-900">
              {{ summary.advance_count }}
            </p>
          </div>
        </div>

        <!-- Aging buckets -->
        <div class="space-y-2">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.advanceExposure.bucket0to30') }}</span>
            <span class="font-medium text-green-700">{{ formatMoney(summary.aging_buckets.bucket_0_30) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.advanceExposure.bucket31to60') }}</span>
            <span class="font-medium text-yellow-700">{{ formatMoney(summary.aging_buckets.bucket_31_60) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.advanceExposure.bucket61to90') }}</span>
            <span class="font-medium text-orange-700">{{ formatMoney(summary.aging_buckets.bucket_61_90) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ t('dashboard.phase11.advanceExposure.bucket90plus') }}</span>
            <span class="font-medium text-red-700">{{ formatMoney(summary.aging_buckets.bucket_90_plus) }}</span>
          </div>
        </div>

        <!-- Top owners -->
        <div v-if="summary.top_owners_by_balance?.length">
          <p class="text-xs font-medium text-gray-500 uppercase tracking-wide mb-2">
            {{ t('dashboard.phase11.advanceExposure.topOwners') }}
          </p>
          <div class="space-y-1">
            <div
              v-for="(owner, idx) in summary.top_owners_by_balance.slice(0, 5)"
              :key="owner.owner_id"
              class="flex items-center justify-between"
            >
              <div class="flex items-center gap-2">
                <span class="text-xs text-gray-400 w-4">{{ idx + 1 }}.</span>
                <span class="text-sm text-gray-700 font-mono text-xs truncate max-w-[140px]">
                  {{ owner.owner_id.slice(0, 8) }}…
                </span>
              </div>
              <div class="text-right">
                <span class="text-sm font-medium text-gray-900">{{ formatMoney(owner.total_amount) }}</span>
                <span class="text-xs text-gray-400 ml-1">({{ owner.count }})</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowTrendingUpIcon,
  ExclamationCircleIcon,
  CheckCircleIcon,
} from '@heroicons/vue/24/outline'
import { createApiClient, handleApiResponse } from '@/services/apiClient'
import type { ApiResponse } from '@/types/api'
import type { AdvanceExposureSummary, MoneyResponseDTO } from '@/features/expenses/types/expense'
import { formatMoney as sharedFormatMoney } from '@/utils/currency'

const { t } = useI18n()

const summary = ref<AdvanceExposureSummary | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

function formatMoney(money: MoneyResponseDTO | null | undefined): string {
  if (!money) return '—'
  return sharedFormatMoney(money.amount_major, money.currency)
}

async function load(): Promise<void> {
  isLoading.value = true
  error.value = null
  try {
    const client = createApiClient({ timeout: 20000 })
    const response = await client.get<ApiResponse<AdvanceExposureSummary>>(
      '/owners/advances/exposure-summary'
    )
    summary.value = handleApiResponse(response)
  } catch (e) {
    error.value = String(e)
  } finally {
    isLoading.value = false
  }
}

onMounted(load)
</script>
