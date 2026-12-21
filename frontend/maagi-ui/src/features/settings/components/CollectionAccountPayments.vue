<template>
  <div class="mt-3 rounded-lg border border-gray-200 bg-gray-50 p-3" :data-testid="`collection-payments-${accountId}`">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <label :for="`collection-payments-month-${accountId}`" class="mb-1 block text-xs font-medium text-gray-600">
          {{ t('configuration.collectionAccounts.payments.month') }}
        </label>
        <input
          :id="`collection-payments-month-${accountId}`"
          v-model="month"
          type="month"
          class="rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500"
        />
      </div>
      <div v-if="result" class="text-right text-sm" data-testid="collection-payments-total">
        <div class="text-xs text-gray-500">{{ t('configuration.collectionAccounts.payments.totalReceived') }}</div>
        <div class="font-semibold tabular-nums text-gray-900">
          <template v-if="result.total_received.length">
            <span v-for="(m, i) in result.total_received" :key="m.currency">{{ i ? ' · ' : '' }}{{ money(m) }}</span>
          </template>
          <template v-else>{{ money({ amount: 0, currency: defaultCurrency }) }}</template>
        </div>
        <div v-if="result.pending_count" class="text-xs text-amber-700">
          {{ t('configuration.collectionAccounts.payments.pending', { count: result.pending_count }) }}
        </div>
      </div>
    </div>

    <p v-if="loading" class="py-4 text-center text-sm italic text-gray-500">{{ t('configuration.collectionAccounts.payments.loading') }}</p>
    <p v-else-if="error" class="py-4 text-center text-sm text-red-600" role="alert">{{ error }}</p>
    <p v-else-if="result && !result.items.length" class="py-4 text-center text-sm text-gray-500">
      {{ t('configuration.collectionAccounts.payments.empty') }}
    </p>
    <div v-else-if="result" class="mt-3 overflow-x-auto">
      <table class="w-full text-sm">
        <thead>
          <tr class="text-left text-[11px] font-semibold uppercase tracking-wide text-gray-400">
            <th class="py-1.5 pr-3">{{ t('configuration.collectionAccounts.payments.date') }}</th>
            <th class="py-1.5 pr-3">{{ t('configuration.collectionAccounts.payments.payer') }}</th>
            <th class="py-1.5 pr-3">{{ t('configuration.collectionAccounts.payments.reference') }}</th>
            <th class="py-1.5 pr-3 text-right">{{ t('configuration.collectionAccounts.payments.amount') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200">
          <tr v-for="p in result.items" :key="p.id" :data-testid="`collection-payment-${p.id}`">
            <td class="py-1.5 pr-3 whitespace-nowrap">{{ date(p.payment_date) }}</td>
            <td class="py-1.5 pr-3">{{ titledName(p.payer_name, p.payer_salutation, t) || '—' }}</td>
            <td class="py-1.5 pr-3">
              {{ p.invoice_number || p.receipt_ref || p.payment_number }}
              <span v-if="p.status !== 'completed'" class="ml-1 rounded bg-amber-50 px-1 py-0.5 text-[11px] text-amber-700">
                {{ t('configuration.collectionAccounts.payments.awaitingClearance') }}
              </span>
            </td>
            <td class="py-1.5 pr-3 text-right tabular-nums whitespace-nowrap">{{ money(p.amount) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * What one collection account received in a month: the payments to tick off
 * against the bank or Mobile Money statement, with the total received.
 */
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { paymentDestinationApi, type CollectionAccountPayments } from '@/services/paymentDestinationApi'
import { formatMoney, fromMinorUnits, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

const props = defineProps<{ accountId: string }>()
const { t, locale } = useI18n()

const now = new Date()
const month = ref(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`)
const result = ref<CollectionAccountPayments | null>(null)
const loading = ref(false)
const error = ref('')
const defaultCurrency = getDefaultCurrency()

function money(m: { amount: number; currency: string }) {
  return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency)
}

function date(value: string) {
  return formatCalendarDate(value, { locale: locale.value })
}

async function load() {
  const [y, m] = month.value.split('-').map(Number)
  if (!y || !m) return
  const last = new Date(Date.UTC(y, m, 0)).getUTCDate()
  loading.value = true
  error.value = ''
  try {
    result.value = await paymentDestinationApi.listPayments(
      props.accountId, `${month.value}-01`, `${month.value}-${String(last).padStart(2, '0')}`)
  } catch {
    error.value = t('configuration.collectionAccounts.payments.loadFailed')
  } finally {
    loading.value = false
  }
}

watch(month, load, { immediate: true })
</script>
