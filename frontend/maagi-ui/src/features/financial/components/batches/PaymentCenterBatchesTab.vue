<template>
  <div class="space-y-4" data-testid="batches-tab">
    <div v-if="loading" class="rounded-xl border border-gray-200 bg-white py-16 text-center text-sm text-gray-500" data-testid="batches-loading">{{ t('paymentCenter.batches.loading') }}</div>
    <div v-else-if="error" class="rounded-xl bg-red-50 p-4 text-sm text-red-700" data-testid="batches-error">{{ t('paymentCenter.batches.loadFailed') }}</div>
    <div v-else-if="batches.length === 0" class="rounded-xl border border-dashed border-gray-300 bg-white py-14 text-center" data-testid="batches-empty">
      <RectangleStackIcon class="mx-auto h-10 w-10 text-gray-300" aria-hidden="true" />
      <p class="mt-3 text-sm font-medium text-gray-900">{{ t('paymentCenter.batches.empty') }}</p>
      <p class="mt-1 text-sm text-gray-500">{{ t('paymentCenter.batches.emptyHint') }}</p>
    </div>

    <div v-else class="overflow-x-auto rounded-xl border border-gray-200 bg-white shadow-sm">
      <table class="w-full divide-y divide-gray-200" data-testid="batches-table">
        <thead class="bg-gray-50">
          <tr>
            <th scope="col" :class="th('left', 'px-4')">{{ t('paymentCenter.batches.col.batch') }}</th>
            <th scope="col" :class="th('right')">{{ t('paymentCenter.batches.col.owners') }}</th>
            <th scope="col" :class="th('right')">{{ t('paymentCenter.plan.fromFunds') }}</th>
            <th scope="col" :class="th('right')">{{ t('paymentCenter.plan.advances') }}</th>
            <th scope="col" :class="th('right')">{{ t('paymentCenter.plan.total') }}</th>
            <th scope="col" :class="th('left', 'px-4')">{{ t('paymentCenter.funds.col.status') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr
            v-for="b in batches"
            :key="b.id"
            class="cursor-pointer transition-colors hover:bg-primary-50/40"
            :data-testid="`batch-row-${b.id}`"
            @click="open(b.id)"
          >
            <td class="px-4 py-2.5">
              <p class="text-sm font-medium text-gray-900">{{ b.reference }}</p>
              <p class="text-xs text-gray-500">{{ formatCalendarDate(b.createdAt) }}<template v-if="b.createdByName"> · {{ b.createdByName }}</template></p>
            </td>
            <td :class="td">{{ b.rowsTotal }}</td>
            <td :class="td">{{ money(b.fromFundsTotal, b.currency) }}</td>
            <td :class="[td, b.advanceTotal ? 'text-amber-700' : '']">{{ b.advanceTotal ? money(b.advanceTotal, b.currency) : '—' }}</td>
            <td :class="[td, 'font-semibold text-gray-900']">{{ money(b.total, b.currency) }}</td>
            <td class="px-4 py-2.5">
              <span class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium" :class="statusStyle[b.status]" :data-testid="`batch-status-${b.id}`">
                {{ t(`paymentCenter.batches.status.${b.status}`) }}
              </span>
              <span v-if="b.hasIssues" class="ml-2 inline-flex items-center gap-1 text-xs text-red-700" :data-testid="`batch-issues-${b.id}`">
                <ExclamationTriangleIcon class="h-3.5 w-3.5" aria-hidden="true" />{{ t('paymentCenter.batches.issues') }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Teleport to="body">
      <div v-if="detailOpen" class="fixed inset-0 z-40 bg-black/40" @click="detailOpen = false" />
      <aside
        v-if="detailOpen"
        class="fixed inset-y-0 right-0 z-50 flex w-full max-w-3xl flex-col bg-white shadow-2xl"
        role="dialog"
        aria-modal="true"
        :aria-label="t('paymentCenter.batches.detailTitle')"
        data-testid="batch-detail"
        @keydown.esc="detailOpen = false"
      >
        <header class="flex items-start justify-between gap-3 border-b border-gray-200 px-6 py-4">
          <div>
            <p class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.batches.detailTitle') }}</p>
            <h2 class="text-lg font-semibold text-gray-900">{{ detail?.reference ?? '' }}</h2>
            <p v-if="detail?.notes" class="mt-0.5 text-sm text-gray-500">{{ detail.notes }}</p>
          </div>
          <button type="button" class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-600" :aria-label="t('paymentCenter.detail.close')" @click="detailOpen = false">
            <XMarkIcon class="h-5 w-5" />
          </button>
        </header>
        <div class="flex-1 overflow-y-auto">
          <p v-if="detailLoading" class="px-6 py-10 text-center text-sm text-gray-500">{{ t('paymentCenter.batches.loading') }}</p>
          <template v-else-if="detail">
            <div v-if="detail.rowsAwaitingApproval" class="mx-6 mt-4 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2.5 text-sm text-amber-900" data-testid="batch-detail-approval">
              {{ t('paymentCenter.batches.awaitingNote', { count: detail.rowsAwaitingApproval }, detail.rowsAwaitingApproval) }}
              <router-link :to="{ name: 'owner-advances' }" class="font-medium underline hover:no-underline">{{ t('paymentCenter.batches.openAdvances') }}</router-link>
            </div>
            <table class="mt-4 w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" :class="th('left', 'px-6')">{{ t('paymentCenter.funds.col.owner') }}</th>
                  <th scope="col" :class="th('right')">{{ t('paymentCenter.plan.fromFunds') }}</th>
                  <th scope="col" :class="th('right')">{{ t('paymentCenter.plan.advances') }}</th>
                  <th scope="col" :class="th('right')">{{ t('paymentCenter.batches.payment') }}</th>
                  <th scope="col" :class="th('left', 'px-6')">{{ t('paymentCenter.funds.col.status') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100">
                <tr v-for="row in detail.rows" :key="row.id" :data-testid="`batch-detail-row-${row.ownerId}`">
                  <td class="px-6 py-2.5">
                    <p class="text-sm font-medium text-gray-900">{{ titledName(row.ownerName, row.ownerSalutation, t) }}</p>
                    <p class="text-xs text-gray-500">{{ methodLabel(row.method) }}</p>
                  </td>
                  <td :class="td">{{ row.fromFunds ? money(row.fromFunds, row.currency) : '—' }}</td>
                  <td :class="[td, row.advance ? 'text-amber-700' : '']">{{ row.advance ? money(row.advance, row.currency) : '—' }}</td>
                  <td :class="[td, 'font-semibold text-gray-900']" :title="row.advance && row.fromFunds ? t('paymentCenter.batches.onePayment') : undefined">
                    {{ row.state === 'failed' ? '—' : money(row.fromFunds + row.advance, row.currency) }}
                  </td>
                  <td class="px-6 py-2.5 text-xs">
                    <p v-if="row.state === 'failed'" class="font-medium text-red-700">{{ errorText(row.errorCode) }}</p>
                    <template v-else>
                      <p v-if="row.disbursementStatus" class="text-gray-700">{{ t(`disbursement.status.${row.disbursementStatus}`) }}</p>
                      <p v-if="row.advanceStatus" :class="row.advanceStatus === 'rejected' ? 'text-red-700' : 'text-amber-800'">
                        {{ t(`paymentCenter.batches.advanceStatus.${row.advanceStatus}`) }}
                      </p>
                    </template>
                  </td>
                </tr>
              </tbody>
            </table>
            <BatchSendingInstructions :batch="detail" />
          </template>
        </div>
        <footer v-if="detail && (draftRows.length || sendableRows.length || actionMessage)" class="space-y-3 border-t border-gray-200 bg-gray-50 px-6 py-4" data-testid="batch-actions">
          <div v-if="actionMessage" class="rounded-lg px-4 py-2.5 text-sm" :class="actionFailed ? 'bg-red-50 text-red-700' : 'bg-green-50 text-green-800'" role="status" data-testid="batch-action-message">
            <p>{{ actionMessage }}</p>
            <template v-if="notDone.length">
              <p class="mt-1.5 font-medium">{{ t('paymentCenter.batches.notDoneTitle') }}</p>
              <ul class="mt-0.5 list-inside list-disc" data-testid="batch-action-not-done">
                <li v-for="issue in notDone" :key="issue.rowId">{{ titledName(issue.ownerName, issue.ownerSalutation, t) }}: {{ notDoneText(issue.code) }}</li>
              </ul>
            </template>
          </div>
          <div v-if="sendableRows.length" class="space-y-2">
            <p class="text-sm font-medium text-gray-900">{{ t('paymentCenter.batches.sendTitle') }}</p>
            <p class="text-xs text-gray-500">{{ t('paymentCenter.batches.sendHint') }}</p>
            <div class="flex flex-wrap items-end gap-2">
              <label class="min-w-0 flex-1 basis-60">
                <span class="block text-xs font-medium text-gray-700">{{ t('paymentCenter.batches.referenceLabel') }}</span>
                <input
                  id="batch-send-reference"
                  v-model="reference"
                  type="text"
                  class="mt-1 block w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
                  :placeholder="t('paymentCenter.batches.referencePlaceholder')"
                  data-testid="batch-send-reference"
                />
              </label>
              <button type="button" class="btn-primary text-sm" :disabled="acting || !reference.trim()" data-testid="batch-mark-sent" @click="markSent">
                {{ acting ? t('paymentCenter.batches.actions.working') : t('paymentCenter.batches.actions.markSent', { count: sendableRows.length }) }}
              </button>
            </div>
          </div>
          <div v-if="draftRows.length" class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-xs text-gray-500">{{ t('paymentCenter.batches.signatureHint') }}</p>
            <button type="button" class="btn-secondary text-sm" :disabled="acting" data-testid="batch-request-signature" @click="requestSignatures">
              {{ t('paymentCenter.batches.actions.requestSignature', { count: draftRows.length }) }}
            </button>
          </div>
        </footer>
      </aside>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ExclamationTriangleIcon, RectangleStackIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import {
  disbursementBatchesApi,
  type DisbursementBatch,
  type DisbursementBatchActionResult,
  type DisbursementBatchRow,
  type DisbursementBatchRowIssue,
  type DisbursementBatchStatus,
} from '@/services/disbursementBatchesApi'
import { formatMoney } from '@/utils/currency'
import BatchSendingInstructions from './BatchSendingInstructions.vue'
import { formatCalendarDate } from '@/utils/date'

const emit = defineEmits<{ (e: 'loaded', count: number): void }>()
const { t, te } = useI18n()

const batches = ref<DisbursementBatch[]>([])
const loading = ref(false)
const error = ref(false)
const detailOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<DisbursementBatch | null>(null)
const acting = ref(false)
const reference = ref('')
const actionMessage = ref('')
const actionFailed = ref(false)
const notDone = ref<DisbursementBatchRowIssue[]>([])

const prepared = (row: DisbursementBatchRow) => row.state !== 'failed'
// Rows whose disbursement still needs signing before it can be sent.
const draftRows = computed(() => (detail.value?.rows ?? []).filter(r => prepared(r) && r.disbursementStatus === 'draft'))
// Rows that can be recorded as sent now: signed (or advance only), and no advance waiting for approval.
const sendableRows = computed(() => (detail.value?.rows ?? []).filter(r => {
  if (!prepared(r) || r.advanceStatus === 'requested' || r.disbursementStatus === 'draft') return false
  return r.disbursementStatus === 'pending_signature' || (r.advanceId !== null && r.advanceStatus === 'approved')
}))

const td = 'whitespace-nowrap px-3 py-2.5 text-right text-sm tabular-nums text-gray-600'

function th(align: 'left' | 'right', x = 'px-3'): string {
  return `${x} py-2.5 text-${align} text-xs font-medium uppercase tracking-wider text-gray-500`
}

const statusStyle: Record<DisbursementBatchStatus, string> = {
  awaiting_approval: 'bg-amber-50 text-amber-800 ring-1 ring-inset ring-amber-600/20',
  ready: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-600/20',
  sending: 'bg-indigo-50 text-indigo-700 ring-1 ring-inset ring-indigo-600/20',
  completed: 'bg-green-50 text-green-700 ring-1 ring-inset ring-green-600/20',
  cancelled: 'bg-gray-50 text-gray-600 ring-1 ring-inset ring-gray-500/20',
  failed: 'bg-red-50 text-red-700 ring-1 ring-inset ring-red-600/20',
}

function money(value: number, currency: string): string {
  return formatMoney(value, currency)
}

function methodLabel(method: string): string {
  const key = `paymentCenter.method.${method}`
  return te(key) ? t(key) : method
}

function errorText(code: string): string {
  const key = `paymentCenter.plan.errors.${code}`
  return te(key) ? t(key) : t('paymentCenter.plan.errors.generic')
}

function notDoneText(code: string): string {
  const key = `paymentCenter.batches.notDone.${code}`
  return te(key) ? t(key) : t('paymentCenter.batches.notDone.generic')
}

function resetAction(): void {
  actionMessage.value = ''
  actionFailed.value = false
  notDone.value = []
}

async function runAction(kind: 'signature' | 'sent', call: () => Promise<DisbursementBatchActionResult>): Promise<void> {
  acting.value = true
  resetAction()
  try {
    const result = await call()
    detail.value = result.batch
    notDone.value = result.notDone
    actionMessage.value = result.done
      ? t(`paymentCenter.batches.result.${kind}`, { count: result.done }, result.done)
      : t('paymentCenter.batches.result.nothing')
    if (kind === 'sent' && result.done) reference.value = ''
    await load()
  } catch (err) {
    const code = (err as { code?: string })?.code ?? ''
    const key = `paymentCenter.batches.errors.${code}`
    actionFailed.value = true
    actionMessage.value = code && te(key) ? t(key) : t('paymentCenter.batches.errors.generic')
  } finally {
    acting.value = false
  }
}

function requestSignatures(): Promise<void> {
  const id = detail.value?.id
  return id ? runAction('signature', () => disbursementBatchesApi.requestSignatures(id)) : Promise.resolve()
}

function markSent(): Promise<void> {
  const id = detail.value?.id
  return id ? runAction('sent', () => disbursementBatchesApi.markSent(id, reference.value.trim())) : Promise.resolve()
}

async function load(): Promise<void> {
  loading.value = true
  error.value = false
  try {
    batches.value = await disbursementBatchesApi.list()
    emit('loaded', batches.value.length)
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function open(id: string): Promise<void> {
  detailOpen.value = true
  detailLoading.value = true
  detail.value = null
  reference.value = ''
  resetAction()
  try {
    detail.value = await disbursementBatchesApi.get(id)
  } catch {
    detailOpen.value = false
  } finally {
    detailLoading.value = false
  }
}

defineExpose({ reload: load, open })

onMounted(load)
</script>
