<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-150"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div v-if="modelValue" class="fixed inset-0 z-40 bg-black/40" data-testid="owner-funds-backdrop" @click="close" />
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-200 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-150 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full"
    >
      <aside
        v-if="modelValue"
        class="fixed inset-y-0 right-0 z-50 flex w-full max-w-2xl flex-col overflow-y-auto bg-white shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.funds.sheet.ariaLabel')"
        data-testid="owner-funds-drawer"
        @keydown.esc="close"
      >
        <header class="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-gray-200 bg-white px-6 py-4">
          <div class="min-w-0 flex-1">
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.funds.sheet.title') }}</p>
            <h2 class="truncate text-lg font-semibold text-gray-900" data-testid="owner-funds-name">{{ titledName(sheet?.summary.ownerName, sheet?.summary.ownerSalutation, t) }}</h2>
            <p v-if="sheet?.summary.ownerCode" class="text-xs text-gray-500">{{ sheet.summary.ownerCode }}</p>
            <p v-if="sheet" class="mt-1 text-xs text-gray-500">
              {{ t('paymentCenter.funds.sheet.period', { from: formatCalendarDate(sheet.summary.periodStart), to: formatCalendarDate(sheet.asOf) }) }}
            </p>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
            :aria-label="t('paymentCenter.detail.close')"
            @click="close"
          >
            <XMarkIcon class="h-5 w-5" />
          </button>
        </header>

        <div v-if="loading" class="px-6 py-12 text-center text-sm text-gray-500">{{ t('paymentCenter.funds.loading') }}</div>
        <div v-else-if="error" class="m-6 rounded-md bg-red-50 p-4 text-sm text-red-700" data-testid="owner-funds-error">{{ t('paymentCenter.funds.loadFailed') }}</div>

        <div v-else-if="sheet" class="flex-1 space-y-6 px-6 py-5">
          <!-- The sheet: from what was brought forward to what is available. -->
          <section class="overflow-hidden rounded-lg border border-gray-200" data-testid="owner-funds-sheet">
            <dl class="divide-y divide-gray-100 text-sm">
              <div class="flex justify-between px-4 py-2.5"><dt>{{ t('paymentCenter.funds.sheet.broughtForward') }}</dt><dd class="tabular-nums">{{ money(s.broughtForward) }}</dd></div>
              <div class="flex justify-between px-4 py-2.5"><dt>{{ t('paymentCenter.funds.sheet.collected') }}</dt><dd class="tabular-nums">{{ money(s.collected) }}</dd></div>
              <div class="flex justify-between py-2 pl-8 pr-4 text-gray-600"><dt>{{ t('paymentCenter.funds.sheet.commission') }}</dt><dd class="tabular-nums">{{ money(-s.commission) }}</dd></div>
              <div class="flex justify-between py-2 pl-8 pr-4 text-gray-600"><dt>{{ t('paymentCenter.funds.sheet.otherDeductions') }}</dt><dd class="tabular-nums">{{ money(-(s.deductions - s.commission)) }}</dd></div>
              <div v-if="s.adjustments" class="flex justify-between py-2 pl-8 pr-4 text-gray-600"><dt>{{ t('paymentCenter.funds.sheet.adjustments') }}</dt><dd class="tabular-nums">{{ money(s.adjustments) }}</dd></div>
              <div class="flex justify-between bg-gray-50 px-4 py-2.5 font-semibold"><dt>{{ t('paymentCenter.funds.sheet.balance') }}</dt><dd class="tabular-nums">{{ money(s.balance) }}</dd></div>
              <div class="flex justify-between py-2 pl-8 pr-4 text-blue-700"><dt>{{ t('paymentCenter.funds.sheet.inProgress') }}</dt><dd class="tabular-nums">{{ money(-s.inProgress) }}</dd></div>
              <div class="flex items-baseline justify-between border-t-2 border-green-600 bg-green-50 px-4 py-3">
                <dt class="font-semibold text-green-800">{{ t('paymentCenter.funds.sheet.available') }}</dt>
                <dd class="text-lg font-bold tabular-nums" :class="s.available < 0 ? 'text-red-700' : 'text-green-800'" data-testid="owner-funds-available">{{ money(s.available) }}</dd>
              </div>
            </dl>
          </section>
          <p v-if="s.notCleared" class="rounded-md bg-amber-50 px-4 py-3 text-sm text-amber-800" data-testid="owner-funds-not-cleared">
            {{ t('paymentCenter.funds.sheet.notClearedNote', { amount: money(s.notCleared) }) }}
          </p>
          <p v-if="sheet.unexplained" class="rounded-md bg-red-50 px-4 py-3 text-sm text-red-700" data-testid="owner-funds-unexplained">
            {{ t('paymentCenter.funds.sheet.unexplained', { amount: money(sheet.unexplained) }) }}
          </p>

          <section v-if="collections.length" class="space-y-2">
            <h3 class="text-sm font-semibold text-gray-900">{{ t('paymentCenter.funds.sheet.collections') }}</h3>
            <div class="overflow-x-auto rounded-lg border border-gray-200">
              <table class="min-w-full divide-y divide-gray-200 text-sm">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.sheet.col.rentMonth') }}</th>
                    <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.sheet.col.renter') }}</th>
                    <th class="px-3 py-2 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.sheet.col.received') }}</th>
                    <th class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.sheet.col.gross') }}</th>
                    <th class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.sheet.col.commission') }}</th>
                    <th class="px-3 py-2 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.sheet.col.ownerShare') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100">
                  <tr v-for="line in collections" :key="line.id" :data-testid="`owner-funds-line-${line.id}`">
                    <td class="whitespace-nowrap px-3 py-2">{{ line.rentPeriodStart ? formatMonthYear(line.rentPeriodStart) : '-' }}</td>
                    <td class="px-3 py-2">
                      <div>{{ titledName(line.renterName, line.renterSalutation, t) || '-' }}</div>
                      <div class="text-xs text-gray-500">{{ unitLabel(line.propertyTitle, line.unitNumber) }}</div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-2">
                      <div>{{ formatCalendarDate(line.receivedOn ?? line.occurredAt) }}</div>
                      <div v-if="line.method" class="text-xs text-gray-500">{{ methodLabel(line.method) }}</div>
                    </td>
                    <td class="px-3 py-2 text-right tabular-nums">{{ money(line.gross) }}</td>
                    <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ money(-line.commission) }}</td>
                    <td class="px-3 py-2 text-right font-medium tabular-nums">{{ money(line.amount) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <section v-if="others.length" class="space-y-2">
            <h3 class="text-sm font-semibold text-gray-900">{{ t('paymentCenter.funds.sheet.otherMovements') }}</h3>
            <ul class="divide-y divide-gray-100 rounded-lg border border-gray-200 text-sm">
              <li v-for="line in others" :key="line.id" class="flex justify-between gap-4 px-4 py-2.5">
                <div class="min-w-0">
                  <p class="text-gray-900">{{ t(`paymentCenter.funds.lineKind.${line.kind}`) }}</p>
                  <p class="truncate text-xs text-gray-500">{{ formatCalendarDate(line.occurredAt) }}<template v-if="line.description"> · {{ line.description }}</template></p>
                </div>
                <span class="whitespace-nowrap tabular-nums" :class="line.amount < 0 ? 'text-gray-900' : 'text-green-700'">{{ money(line.amount) }}</span>
              </li>
            </ul>
          </section>

          <section v-if="sheet.openDisbursements.length" class="space-y-2">
            <h3 class="text-sm font-semibold text-gray-900">{{ t('paymentCenter.funds.sheet.openDisbursements') }}</h3>
            <ul class="divide-y divide-gray-100 rounded-lg border border-gray-200 text-sm">
              <li v-for="d in sheet.openDisbursements" :key="d.id" class="flex justify-between gap-4 px-4 py-2.5">
                <span>{{ formatCalendarDate(d.createdAt) }} · {{ t(`paymentCenter.filters.status.${d.status}`) }}</span>
                <span class="tabular-nums text-blue-700">{{ money(d.remaining) }}</span>
              </li>
            </ul>
          </section>

          <section v-if="sheet.unclearedPayments.length" class="space-y-2">
            <h3 class="text-sm font-semibold text-gray-900">{{ t('paymentCenter.funds.sheet.uncleared') }}</h3>
            <ul class="divide-y divide-gray-100 rounded-lg border border-gray-200 text-sm">
              <li v-for="p in sheet.unclearedPayments" :key="p.id" class="flex justify-between gap-4 px-4 py-2.5">
                <div class="min-w-0">
                  <p>{{ titledName(p.renterName, p.renterSalutation, t) || '-' }}</p>
                  <p class="text-xs text-gray-500">{{ formatCalendarDate(p.paymentDate) }}<template v-if="p.method"> · {{ methodLabel(p.method) }}</template></p>
                </div>
                <span class="tabular-nums text-amber-700">{{ money(p.amount) }}</span>
              </li>
            </ul>
          </section>
        </div>

        <footer v-if="sheet" class="sticky bottom-0 flex justify-end gap-3 border-t border-gray-200 bg-white px-6 py-4">
          <button type="button" class="btn-outline" @click="close">{{ t('paymentCenter.detail.close') }}</button>
          <button
            v-if="s.available > 0 && !asOf"
            type="button"
            class="btn-primary"
            data-testid="owner-funds-disburse"
            @click="emit('disburse', s)"
          >
            {{ t('paymentCenter.funds.sheet.disburse', { amount: money(s.available) }) }}
          </button>
        </footer>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { ownerFundsApi, type OwnerFundsSheet, type OwnerFundsSummary } from '@/services/ownerFundsApi'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate, formatMonthYear } from '@/utils/date'

// asOf is a past calendar day (YYYY-MM-DD) or '' for today; past sheets cannot be disbursed from.
const props = withDefaults(defineProps<{ modelValue: boolean; ownerId: string | null; asOf?: string }>(), { asOf: '' })
const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'disburse', owner: OwnerFundsSummary): void
}>()

const { t, te } = useI18n()

const sheet = ref<OwnerFundsSheet | null>(null)
const loading = ref(false)
const error = ref(false)

const s = computed(() => sheet.value!.summary)
const collections = computed(() => (sheet.value?.lines ?? []).filter(l => l.kind === 'collection'))
const others = computed(() => (sheet.value?.lines ?? []).filter(l => l.kind !== 'collection'))

function money(amount: number): string {
  return formatMoney(amount, sheet.value?.summary.currency ?? 'XOF')
}

function unitLabel(property: string, unit: string): string {
  return [property, unit].filter(Boolean).join(' · ')
}

function methodLabel(method: string): string {
  const key = `paymentCenter.method.${method}`
  return te(key) ? t(key) : method
}

function close(): void {
  emit('update:modelValue', false)
}

async function load(ownerId: string): Promise<void> {
  loading.value = true
  error.value = false
  sheet.value = null
  try {
    sheet.value = props.asOf ? await ownerFundsApi.sheet(ownerId, props.asOf) : await ownerFundsApi.sheet(ownerId)
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.modelValue, props.ownerId] as const,
  ([open, ownerId]) => {
    if (open && ownerId) void load(ownerId)
  },
  { immediate: true },
)
</script>
