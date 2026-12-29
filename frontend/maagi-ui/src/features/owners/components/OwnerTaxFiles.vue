<script setup lang="ts">
/**
 * The owner's property tax files: per property and year what the tax authority assessed, what is paid and by whom,
 * what remains, the next instalment due and the payments with their receipt. A verified receipt can be opened.
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsBadge, DsButton } from '@/shared/components/ds'
import type { DsBadgeTone } from '@/shared/components/ds'
import { ownerTaxFilesApi, type OwnerTaxFile } from '@/services/ownerTaxFilesApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { canViewReceipt, paidParts, receiptKey, yearOptions } from '../utils/ownerTaxFiles'

const { t } = useI18n()
const toast = useToast()

const ALL = 0
const loading = ref(false)
const failed = ref(false)
const files = ref<OwnerTaxFile[]>([])
const year = ref<number>(new Date().getFullYear())
const opening = ref('')

const years = computed(() => yearOptions(files.value, new Date().getFullYear()))
const shown = computed(() => (year.value === ALL ? files.value : files.value.filter((f) => f.fiscal_year === year.value)))

const RECEIPT_TONES: Record<string, DsBadgeTone> = { missing: 'warning', received: 'info', verified: 'success', statement: 'neutral' }

function fmt(minor: number, currency: string): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}

async function load(): Promise<void> {
  loading.value = true
  failed.value = false
  try {
    files.value = await ownerTaxFilesApi.files()
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function viewReceipt(id: string): Promise<void> {
  opening.value = id
  try {
    const url = await ownerTaxFilesApi.receiptUrl(id)
    if (!url) throw new Error('no url')
    window.open(url, '_blank', 'noopener')
  } catch {
    toast.error(t('owner.taxCenter.files.receiptError'))
  } finally {
    opening.value = ''
  }
}

onMounted(load)
</script>

<template>
  <section class="rounded-lg border border-gray-200 bg-white shadow-sm" data-testid="owner-tax-files">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-4 py-4 sm:px-6">
      <div>
        <h2 class="text-base font-semibold text-gray-900">{{ t('owner.taxCenter.files.title') }}</h2>
        <p class="text-xs text-gray-500">{{ t('owner.taxCenter.files.subtitle') }}</p>
      </div>
      <label class="flex items-center gap-2 text-sm text-gray-600">
        {{ t('owner.taxCenter.files.year') }}
        <select v-model.number="year" class="rounded-md border border-gray-300 bg-white px-2 py-1.5 text-sm" data-testid="owner-tax-year">
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
          <option :value="ALL">{{ t('owner.taxCenter.files.allYears') }}</option>
        </select>
      </label>
    </div>

    <div v-if="loading" class="flex justify-center p-8"><div class="h-6 w-6 animate-spin rounded-full border-b-2 border-blue-600"></div></div>
    <div v-else-if="failed" class="p-6 text-center" role="alert">
      <p class="text-sm text-red-700">{{ t('owner.taxCenter.files.loadError') }}</p>
      <DsButton class="mt-3" size="sm" variant="secondary" @click="load">{{ t('owner.portal.retry') }}</DsButton>
    </div>
    <div v-else-if="shown.length === 0" class="p-8 text-center" data-testid="owner-tax-files-empty">
      <p class="text-sm font-medium text-gray-500">{{ t('owner.taxCenter.files.empty') }}</p>
      <p class="mt-1 text-xs text-gray-400">{{ t('owner.taxCenter.files.emptyDescription') }}</p>
    </div>

    <ul v-else class="divide-y divide-gray-100">
      <li v-for="f in shown" :key="f.id" class="space-y-3 px-4 py-4 sm:px-6" :data-testid="`owner-tax-file-${f.id}`">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <h3 class="text-sm font-semibold text-gray-900">{{ f.property_label || f.asset_label }} <span class="font-normal text-gray-500">· {{ f.fiscal_year }}</span></h3>
          <p v-if="f.next_due && f.remaining > 0" class="text-xs text-gray-600" data-testid="owner-tax-next-due">
            {{ t('owner.taxCenter.files.nextDue') }}:
            {{ t('owner.taxCenter.files.nextDueValue', { amount: fmt(f.next_due.amount, f.currency), date: formatCalendarDate(f.next_due.due_date) }) }}
          </p>
          <p v-else class="text-xs text-green-700">{{ t('owner.taxCenter.files.nothingDue') }}</p>
        </div>

        <dl class="grid grid-cols-1 gap-2 text-sm sm:grid-cols-3">
          <div class="rounded-md bg-gray-50 p-3"><dt class="text-xs text-gray-500">{{ t('owner.taxCenter.files.assessed') }}</dt><dd class="font-semibold tabular-nums text-gray-900">{{ fmt(f.assessed, f.currency) }}</dd></div>
          <div class="rounded-md bg-gray-50 p-3"><dt class="text-xs text-gray-500">{{ t('owner.taxCenter.files.paidTotal') }}</dt><dd class="font-semibold tabular-nums text-gray-900">{{ fmt(f.paid.total, f.currency) }}</dd></div>
          <div class="rounded-md bg-gray-50 p-3"><dt class="text-xs text-gray-500">{{ t('owner.taxCenter.files.remaining') }}</dt><dd class="font-semibold tabular-nums text-gray-900" data-testid="owner-tax-remaining">{{ fmt(f.remaining, f.currency) }}</dd></div>
        </dl>

        <ul v-if="paidParts(f.paid).length" class="flex flex-wrap gap-x-4 gap-y-1 text-xs text-gray-600" data-testid="owner-tax-paid-parts">
          <li v-for="p in paidParts(f.paid)" :key="p.key">{{ t(`owner.taxCenter.files.paid.${p.key}`) }}: <span class="tabular-nums font-medium">{{ fmt(p.amount, f.currency) }}</span></li>
        </ul>

        <div>
          <h4 class="mb-1 text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('owner.taxCenter.files.payments') }}</h4>
          <p v-if="f.payments.length === 0" class="text-sm text-gray-500">{{ t('owner.taxCenter.files.noPayments') }}</p>
          <ul v-else class="divide-y divide-gray-100 rounded-md border border-gray-100">
            <li v-for="p in f.payments" :key="p.id" class="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-sm" :data-testid="`owner-tax-payment-${p.id}`">
              <div class="min-w-0">
                <p class="text-gray-900">{{ formatCalendarDate(p.date) }} · <span class="tabular-nums">{{ fmt(p.amount, f.currency) }}</span></p>
                <p class="text-xs text-gray-500">{{ t(`owner.taxCenter.files.source.${p.source}`, t('owner.taxCenter.files.payment')) }}<template v-if="p.instalment_number"> · {{ t('owner.taxCenter.files.instalment', { number: p.instalment_number }) }}</template></p>
              </div>
              <div class="flex items-center gap-2">
                <DsBadge :tone="RECEIPT_TONES[receiptKey(p)]" size="sm">{{ t(`owner.taxCenter.files.receipt.${receiptKey(p)}`) }}</DsBadge>
                <DsButton v-if="canViewReceipt(p)" size="sm" variant="secondary" :loading="opening === p.receipt_id" data-testid="owner-tax-view-receipt" @click="viewReceipt(p.receipt_id as string)">{{ t('owner.taxCenter.files.viewReceipt') }}</DsButton>
              </div>
            </li>
          </ul>
        </div>
      </li>
    </ul>
  </section>
</template>
