<script setup lang="ts">
/** The tax instalments a payment to the tax authority pays: owner, asset, instalment, amount from the reserve, status. */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { DsBadge, DsButton } from '@/shared/components/ds'
import type { DsBadgeTone } from '@/shared/components/ds'
import type { TaxPaymentAllocation } from '@/services/taxPaymentApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { titledName } from '@/utils/partyName'
import { useTaxPermissions } from '@/features/property-tax/composables/useTaxPermissions'
import { prefillQuery } from '@/features/property-tax/utils/taxReceipts'

const props = defineProps<{ allocations: TaxPaymentAllocation[] }>()
const { t } = useI18n()
const router = useRouter()
const { canManageTax } = useTaxPermissions()

const TONES: Record<TaxPaymentAllocation['status'], DsBadgeTone> = { planned: 'info', sent: 'success', released: 'neutral' }

function fmt(minor: number, currency: string): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}
/** Released parts no longer count in the total. */
const total = computed(() => props.allocations.filter(a => a.status !== 'released').reduce((s, a) => s + a.from_reserve, 0))
/** Sent parts no receipt proves yet: what "Record a receipt" opens the receipt page with. */
const withoutReceipt = computed(() => props.allocations.filter(a => a.status === 'sent' && a.receipt_status === 'missing'))

function recordReceipt(): void {
  const list = withoutReceipt.value
  if (list.length === 0) return
  void router.push({
    name: 'property-tax-receipt-new',
    query: prefillQuery({ post: list.find(a => a.accounting_post)?.accounting_post, allocations: list.map(a => a.id) })
  })
}
const currency = computed(() => props.allocations[0]?.currency ?? '')
</script>

<template>
  <section data-testid="disbursement-tax-allocations">
    <h3 class="mb-2 text-sm font-medium text-gray-900">{{ t('paymentCenter.detail.taxAllocations.title') }}</h3>
    <ul class="divide-y divide-gray-200 rounded-md border border-gray-200">
      <li v-for="a in allocations" :key="a.id" class="space-y-0.5 p-3 text-sm" :data-testid="`tax-allocation-${a.id}`">
        <div class="flex items-baseline justify-between gap-3">
          <span class="font-medium text-gray-900">{{ titledName(a.owner_name, a.owner_salutation, t) }}</span>
          <span class="shrink-0 tabular-nums" :class="a.status === 'released' ? 'text-gray-400 line-through' : 'text-gray-900'">{{ fmt(a.from_reserve, a.currency) }}</span>
        </div>
        <p class="text-gray-600">{{ a.asset_label }}</p>
        <p class="flex flex-wrap items-center gap-2 text-xs text-gray-500">
          <span>{{ t('paymentCenter.detail.taxAllocations.instalment', { number: a.instalment_number, year: a.fiscal_year }) }}</span>
          <DsBadge :tone="TONES[a.status]" size="sm" :data-testid="`tax-allocation-status-${a.id}`">{{ t(`paymentCenter.detail.taxAllocations.status.${a.status}`) }}</DsBadge>
          <template v-if="a.status === 'sent'">
            <DsBadge :tone="a.receipt_status === 'missing' ? 'warning' : 'success'" size="sm" :data-testid="`tax-allocation-receipt-${a.id}`">{{ t(`paymentCenter.detail.taxAllocations.receipt.${a.receipt_status}`) }}</DsBadge>
            <router-link v-if="a.receipt_id" :to="{ name: 'property-tax-receipt', params: { id: a.receipt_id } }" class="text-primary-700 hover:underline">{{ t('paymentCenter.detail.taxAllocations.receiptNo', { number: a.receipt_number || '' }) }}</router-link>
          </template>
        </p>
      </li>
    </ul>
    <div v-if="canManageTax && withoutReceipt.length" class="mt-2 flex justify-end">
      <DsButton size="sm" variant="secondary" data-testid="tax-allocations-record-receipt" @click="recordReceipt">{{ t('paymentCenter.detail.taxAllocations.recordReceipt') }}</DsButton>
    </div>
    <p class="mt-2 text-right text-sm font-semibold text-gray-900" data-testid="tax-allocations-total">
      {{ t('paymentCenter.detail.taxAllocations.total') }} {{ fmt(total, currency) }}
    </p>
  </section>
</template>
