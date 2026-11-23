<template>
  <div class="bg-white rounded-lg border border-gray-200 p-4">
    <h3 class="text-sm font-medium text-gray-700 mb-3">
      {{ t('vendors.account.title') }}
    </h3>

    <div v-if="isLoading" class="flex items-center justify-center py-4" aria-live="polite">
      <div class="h-5 w-5 animate-spin rounded-full border-2 border-primary-500 border-t-transparent" />
    </div>

    <div v-else-if="error" class="text-sm text-red-600" role="alert">
      {{ error }}
    </div>

    <template v-else-if="account">
      <dl class="space-y-2">
        <div class="flex justify-between text-sm">
          <dt class="text-gray-500">{{ t('vendors.account.balance') }}</dt>
          <dd class="font-semibold text-gray-900">
            {{ formatMoney(account.balance.amount_major, account.balance.currency) }}
          </dd>
        </div>
        <div class="flex justify-between text-sm">
          <dt class="text-gray-500">{{ t('vendors.account.currency') }}</dt>
          <dd class="text-gray-700">{{ account.currency }}</dd>
        </div>
        <div class="flex justify-between text-sm">
          <dt class="text-gray-500">{{ t('vendors.account.status') }}</dt>
          <dd>
            <span
              :class="[
                'inline-flex px-2 py-0.5 rounded-full text-xs font-medium',
                account.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600',
              ]"
            >
              {{ t(`vendors.status.${account.status}`) }}
            </span>
          </dd>
        </div>
      </dl>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { vendorsApiClient } from '../services/vendorApi'
import type { VendorAccount } from '../types/vendor'

const props = defineProps<{
  vendorId: string
}>()

const { t } = useI18n()

const account = ref<VendorAccount | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

onMounted(async () => {
  isLoading.value = true
  try {
    account.value = await vendorsApiClient.getVendorAccount(props.vendorId)
  } catch (err: unknown) {
    error.value = err instanceof Error ? err.message : t('vendors.account.loadError')
  } finally {
    isLoading.value = false
  }
})

function formatMoney(amount: number, currency: string): string {
  return new Intl.NumberFormat(undefined, {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(amount)
}
</script>
