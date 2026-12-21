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
      <div v-if="modelValue" class="fixed inset-0 z-40 bg-black/40" data-testid="batch-plan-backdrop" @click="close" />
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
        class="fixed inset-y-0 right-0 z-50 flex w-full max-w-4xl flex-col bg-white shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.plan.title')"
        data-testid="batch-plan-drawer"
        @keydown.esc="close"
      >
        <header class="flex items-start justify-between gap-3 border-b border-gray-200 px-6 py-4">
          <div>
            <h2 class="text-lg font-semibold text-gray-900">{{ t('paymentCenter.plan.title') }}</h2>
            <p class="mt-0.5 text-sm text-gray-500">{{ t('paymentCenter.plan.subtitle') }}</p>
          </div>
          <button type="button" class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600" :aria-label="t('paymentCenter.detail.close')" @click="close">
            <XMarkIcon class="h-5 w-5" />
          </button>
        </header>

        <!-- Result of a prepared batch -->
        <div v-if="result" class="flex-1 overflow-y-auto px-6 py-6" data-testid="batch-plan-result">
          <div class="rounded-xl border border-green-200 bg-green-50 p-4">
            <p class="text-sm font-semibold text-green-800">{{ t('paymentCenter.plan.done.title', { reference: result.reference }) }}</p>
            <p class="mt-1 text-sm text-green-800">
              {{ t('paymentCenter.plan.done.prepared', { count: result.rowsTotal - result.rowsFailed }, result.rowsTotal - result.rowsFailed) }}
              <template v-if="result.rowsAwaitingApproval"> {{ t('paymentCenter.plan.done.awaiting', { count: result.rowsAwaitingApproval }, result.rowsAwaitingApproval) }}</template>
            </p>
          </div>
          <div v-if="failedRows.length" class="mt-4 rounded-xl border border-red-200 bg-red-50 p-4" data-testid="batch-plan-failed">
            <p class="text-sm font-semibold text-red-800">{{ t('paymentCenter.plan.done.failed', { count: failedRows.length }, failedRows.length) }}</p>
            <ul class="mt-2 space-y-1 text-sm text-red-800">
              <li v-for="row in failedRows" :key="row.id">{{ titledName(row.ownerName, row.ownerSalutation, t) }} · {{ errorText(row.errorCode) }}</li>
            </ul>
          </div>
        </div>

        <template v-else>
          <div class="flex-1 overflow-y-auto">
            <div v-if="rows.length === 0" class="px-6 py-16 text-center" data-testid="batch-plan-empty">
              <BanknotesIcon class="mx-auto h-10 w-10 text-gray-300" aria-hidden="true" />
              <p class="mt-3 text-sm font-medium text-gray-900">{{ t('paymentCenter.plan.empty') }}</p>
            </div>

            <div v-else class="overflow-x-auto">
              <table class="w-full divide-y divide-gray-200" data-testid="batch-plan-table">
                <thead class="bg-gray-50">
                  <tr>
                    <th scope="col" class="px-6 py-2.5 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.col.owner') }}</th>
                    <th scope="col" class="px-3 py-2.5 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.funds.col.available') }}</th>
                    <th scope="col" class="px-3 py-2.5 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.plan.col.amount') }}</th>
                    <th scope="col" class="px-3 py-2.5 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('paymentCenter.plan.col.method') }}</th>
                    <th scope="col" class="px-6 py-2.5 text-right text-xs font-medium uppercase tracking-wider text-gray-500"><span class="sr-only">{{ t('paymentCenter.funds.col.actions') }}</span></th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100">
                  <tr v-for="row in rows" :key="row.owner.ownerId" class="align-top" :data-testid="`batch-plan-row-${row.owner.ownerId}`">
                    <td class="px-6 py-3">
                      <p class="text-sm font-medium text-gray-900">{{ titledName(row.owner.ownerName, row.owner.ownerSalutation, t) }}</p>
                      <p v-if="row.owner.ownerCode" class="text-xs text-gray-500">{{ row.owner.ownerCode }}</p>
                      <p v-if="row.method === 'bank_transfer' && !row.owner.hasPrimaryBank" class="mt-1 inline-flex items-center gap-1 text-xs text-amber-700" :data-testid="`batch-plan-nobank-${row.owner.ownerId}`">
                        <ExclamationTriangleIcon class="h-3.5 w-3.5" aria-hidden="true" />{{ t('paymentCenter.plan.noBank') }}
                      </p>
                      <p v-if="row.owner.notCleared" class="mt-1 text-xs text-gray-500">{{ t('paymentCenter.plan.notCleared', { amount: money(row.owner.notCleared) }) }}</p>
                    </td>
                    <td class="whitespace-nowrap px-3 py-3 text-right text-sm tabular-nums text-gray-600">{{ money(Math.max(row.owner.available, 0)) }}</td>
                    <td class="px-3 py-3 text-right">
                      <label :for="`batch-amount-${row.owner.ownerId}`" class="sr-only">{{ t('paymentCenter.plan.col.amount') }}</label>
                      <input
                        :id="`batch-amount-${row.owner.ownerId}`"
                        v-model.number="row.amount"
                        type="number"
                        min="0"
                        step="1"
                        inputmode="numeric"
                        class="w-36 rounded-md border border-gray-300 px-2 py-1.5 text-right text-sm tabular-nums focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        :class="advanceOf(row) > 0 ? 'border-amber-400 bg-amber-50' : ''"
                        :data-testid="`batch-plan-amount-${row.owner.ownerId}`"
                      >
                      <p v-if="row.owner.available <= 0 && advanceOf(row) === 0" class="mt-1.5 text-xs text-gray-500" :data-testid="`batch-plan-nothing-${row.owner.ownerId}`">
                        {{ t('paymentCenter.plan.nothingAvailable') }}
                      </p>
                      <div v-if="advanceOf(row) > 0" class="mt-1.5 text-xs" :data-testid="`batch-plan-advance-${row.owner.ownerId}`">
                        <p class="font-medium text-amber-800">{{ t('paymentCenter.plan.advance', { amount: money(advanceOf(row)) }) }}</p>
                        <p class="text-amber-700">{{ t('paymentCenter.plan.advanceHint') }}</p>
                        <button type="button" class="mt-0.5 font-medium text-primary-600 hover:text-primary-800" :data-testid="`batch-plan-pay-available-${row.owner.ownerId}`" @click="row.amount = Math.max(row.owner.available, 0)">
                          {{ t('paymentCenter.plan.payAvailable') }}
                        </button>
                      </div>
                    </td>
                    <td class="px-3 py-3">
                      <label :for="`batch-method-${row.owner.ownerId}`" class="sr-only">{{ t('paymentCenter.plan.col.method') }}</label>
                      <select
                        :id="`batch-method-${row.owner.ownerId}`"
                        v-model="row.method"
                        class="rounded-md border border-gray-300 py-1.5 pl-2 pr-8 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        :data-testid="`batch-plan-method-${row.owner.ownerId}`"
                      >
                        <option v-for="m in METHODS" :key="m" :value="m">{{ t(`paymentCenter.method.${m}`) }}</option>
                      </select>
                    </td>
                    <td class="px-6 py-3 text-right">
                      <button
                        type="button"
                        class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-700"
                        :title="t('paymentCenter.plan.defer')"
                        :aria-label="t('paymentCenter.plan.deferOwner', { name: row.owner.ownerName })"
                        :data-testid="`batch-plan-defer-${row.owner.ownerId}`"
                        @click="defer(row.owner.ownerId)"
                      >
                        <ClockIcon class="h-5 w-5" />
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Funding plan totals -->
          <div v-if="rows.length" class="border-t border-gray-200 bg-gray-50 px-6 py-4" data-testid="batch-plan-summary">
            <dl class="grid grid-cols-2 gap-x-6 gap-y-3 text-sm sm:grid-cols-[1fr_1fr_1fr_1.4fr]">
              <div>
                <dt class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.plan.fromFunds') }}</dt>
                <dd class="mt-0.5 font-semibold tabular-nums text-gray-900" data-testid="batch-plan-from-funds">{{ money(fromFundsTotal) }}</dd>
              </div>
              <div>
                <dt class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.plan.advances') }}</dt>
                <dd class="mt-0.5 font-semibold tabular-nums" :class="advanceTotal ? 'text-amber-700' : 'text-gray-900'" data-testid="batch-plan-advances">{{ money(advanceTotal) }}</dd>
              </div>
              <div>
                <dt class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.plan.total') }}</dt>
                <dd class="mt-0.5 font-semibold tabular-nums text-primary-700" data-testid="batch-plan-total">{{ money(fromFundsTotal + advanceTotal) }}</dd>
              </div>
              <div v-if="advanceTotal > 0 && agency">
                <dt class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.plan.agencyFunds') }}</dt>
                <dd class="mt-0.5 flex flex-wrap items-baseline gap-x-1 tabular-nums" data-testid="batch-plan-agency-funds">
                  <span class="text-gray-700">{{ money(agency.available) }}</span>
                  <span class="text-gray-400" aria-hidden="true">→</span>
                  <span class="font-semibold" :class="agencyAfter < 0 ? 'text-red-700' : 'text-gray-900'">{{ money(agencyAfter) }}</span>
                </dd>
              </div>
            </dl>
            <p v-if="advanceTotal > 0 && agency && agencyAfter < 0" class="mt-3 text-sm text-red-700" data-testid="batch-plan-agency-short">
              {{ t('paymentCenter.plan.agencyShort') }}
            </p>
            <div class="mt-4">
              <label for="batch-plan-notes" class="block text-xs font-medium text-gray-600">{{ t('paymentCenter.plan.notes') }}</label>
              <input id="batch-plan-notes" v-model="notes" type="text" maxlength="200" class="mt-1 block w-full rounded-md border border-gray-300 px-3 py-1.5 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500">
            </div>
            <p v-if="submitError" class="mt-3 text-sm text-red-700" data-testid="batch-plan-error">{{ submitError }}</p>
          </div>
        </template>

        <footer class="flex justify-end gap-3 border-t border-gray-200 bg-white px-6 py-4" style="padding-bottom: calc(1rem + env(safe-area-inset-bottom, 0px))">
          <template v-if="result">
            <button type="button" class="btn-outline" @click="close">{{ t('paymentCenter.detail.close') }}</button>
            <button type="button" class="btn-primary" data-testid="batch-plan-view" @click="emit('view', result)">{{ t('paymentCenter.plan.done.view') }}</button>
          </template>
          <template v-else>
            <button type="button" class="btn-outline" @click="close">{{ t('paymentCenter.plan.cancel') }}</button>
            <button
              type="button"
              class="btn-primary"
              :disabled="!canSubmit"
              data-testid="batch-plan-submit"
              @click="submit"
            >
              {{ submitting ? t('paymentCenter.plan.preparing') : t('paymentCenter.plan.submit', { count: rows.length, amount: money(fromFundsTotal + advanceTotal) }, rows.length) }}
            </button>
          </template>
        </footer>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { BanknotesIcon, ClockIcon, ExclamationTriangleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import type { OwnerFundsSummary } from '@/services/ownerFundsApi'
import {
  disbursementBatchesApi,
  type AgencyAdvanceFunds,
  type DisbursementBatch,
  type DisbursementBatchMethod,
} from '@/services/disbursementBatchesApi'
import { formatMoney } from '@/utils/currency'

const METHODS: DisbursementBatchMethod[] = ['bank_transfer', 'mobile_money', 'cash', 'check']

interface PlanRow {
  owner: OwnerFundsSummary
  amount: number
  method: DisbursementBatchMethod
}

// owners: who to pay. Each starts at what they have available (the default choice: pay what is
// available). Raising an amount adds an agency advance; deferring takes the owner out.
const props = defineProps<{ modelValue: boolean; owners: OwnerFundsSummary[] }>()
const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'created', batch: DisbursementBatch): void
  (e: 'view', batch: DisbursementBatch): void
}>()

const { t, te } = useI18n()

const rows = ref<PlanRow[]>([])
const notes = ref('')
const agency = ref<AgencyAdvanceFunds | null>(null)
const submitting = ref(false)
const submitError = ref('')
const result = ref<DisbursementBatch | null>(null)

const currency = computed(() => rows.value[0]?.owner.currency ?? props.owners[0]?.currency ?? 'XOF')

function money(value: number): string {
  return formatMoney(value, currency.value)
}

function fromFundsOf(row: PlanRow): number {
  const amount = Number.isFinite(row.amount) ? Math.max(row.amount, 0) : 0
  return Math.min(amount, Math.max(row.owner.available, 0))
}

function advanceOf(row: PlanRow): number {
  const amount = Number.isFinite(row.amount) ? Math.max(row.amount, 0) : 0
  return amount - fromFundsOf(row)
}

const fromFundsTotal = computed(() => rows.value.reduce((sum, r) => sum + fromFundsOf(r), 0))
const advanceTotal = computed(() => rows.value.reduce((sum, r) => sum + advanceOf(r), 0))
const agencyAfter = computed(() => (agency.value?.available ?? 0) - advanceTotal.value)
const failedRows = computed(() => result.value?.rows.filter(r => r.state === 'failed') ?? [])

const canSubmit = computed(() =>
  !submitting.value
  && rows.value.length > 0
  && rows.value.every(r => Number.isFinite(r.amount) && r.amount > 0))

function defer(ownerId: string): void {
  rows.value = rows.value.filter(r => r.owner.ownerId !== ownerId)
}

function errorText(code: string): string {
  const key = `paymentCenter.plan.errors.${code}`
  return te(key) ? t(key) : t('paymentCenter.plan.errors.generic')
}

async function submit(): Promise<void> {
  if (!canSubmit.value) return
  submitting.value = true
  submitError.value = ''
  try {
    const batch = await disbursementBatchesApi.create(
      rows.value.map(r => ({ ownerId: r.owner.ownerId, amount: r.amount, advance: advanceOf(r), method: r.method })),
      currency.value,
      notes.value,
    )
    result.value = batch
    emit('created', batch)
  } catch (err: unknown) {
    // The API client raises a MAAGIApiError carrying the backend code.
    const e = err as { code?: unknown; response?: { data?: { code?: string } } }
    submitError.value = errorText(typeof e?.code === 'string' ? e.code : e?.response?.data?.code ?? '')
  } finally {
    submitting.value = false
  }
}

async function loadAgencyFunds(): Promise<void> {
  try {
    agency.value = await disbursementBatchesApi.agencyFunds()
  } catch {
    agency.value = null
  }
}

function close(): void {
  emit('update:modelValue', false)
}

watch(
  () => props.modelValue,
  (open) => {
    if (!open) return
    result.value = null
    submitError.value = ''
    notes.value = ''
    // Owners who owe the agency cannot be paid; an owner with nothing available starts at 0 and
    // whatever is entered is an agency advance.
    rows.value = props.owners
      .filter(o => o.balance + o.deferred >= 0) // a debt on a recovery plan only counts for what is due
      .map(o => ({ owner: o, amount: Math.max(o.available, 0), method: o.hasPrimaryBank ? 'bank_transfer' : 'mobile_money' }))
    void loadAgencyFunds()
  },
  { immediate: true },
)
</script>
