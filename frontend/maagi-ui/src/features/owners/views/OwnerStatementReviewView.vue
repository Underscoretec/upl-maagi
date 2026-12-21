<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8 max-w-5xl">

      <!-- Back navigation -->
      <div class="mb-6">
        <router-link
          :to="{ name: 'owner-statements', params: { id: ownerId } }"
          class="inline-flex items-center text-sm text-gray-500 hover:text-gray-700"
        >
          <svg class="h-4 w-4 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
          {{ t('common.back') }}
        </router-link>
      </div>

      <!-- Loading -->
      <div v-if="loading" class="flex justify-center py-16">
        <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600" />
      </div>

      <!-- Error -->
      <div v-else-if="error" class="rounded-md bg-red-50 p-6 text-center">
        <p class="text-red-700">{{ error }}</p>
        <button class="mt-4 btn-primary" @click="loadStatement">{{ t('common.retry') }}</button>
      </div>

      <template v-else-if="statement">

        <!-- Sent banner -->
        <div
          v-if="statement.status === 'sent'"
          class="mb-6 rounded-md bg-green-50 border border-green-200 p-4 flex items-start justify-between"
        >
          <p class="text-sm text-green-800">{{ t('statements.review.banner.sent') }}</p>
          <button
            class="ml-4 shrink-0 btn-secondary text-sm"
            @click="showReopenModal = true"
          >
            {{ t('statements.review.actions.reopen') }}
          </button>
        </div>

        <!-- Finalized banner -->
        <div
          v-if="statement.status === 'finalized'"
          class="mb-6 rounded-md bg-blue-50 border border-blue-200 p-4"
        >
          <p class="text-sm text-blue-800">{{ t('statements.review.banner.finalized') }}</p>
        </div>

        <!-- Header card -->
        <div class="card p-6 mb-6">
          <div class="flex items-start justify-between">
            <div>
              <h1 class="text-2xl font-bold text-gray-900">{{ t('statements.review.title') }}</h1>
              <p class="mt-1 text-gray-500">{{ t('statements.review.subtitle') }}</p>
            </div>
            <!-- Status badge -->
            <span :class="statusBadgeClass(statement.status)" class="px-3 py-1 rounded-full text-sm font-medium">
              {{ t(`statements.review.status.${statement.status}`, statement.status) }}
            </span>
          </div>

          <dl class="mt-6 grid grid-cols-2 gap-6 sm:grid-cols-4">
            <div>
              <dt class="text-xs font-medium text-gray-500 uppercase tracking-wide">{{ t('statements.review.header.owner') }}</dt>
              <dd class="mt-1 text-sm font-semibold text-gray-900">{{ titledName(statement.owner_name, statement.owner_salutation, t) }}</dd>
            </div>
            <div>
              <dt class="text-xs font-medium text-gray-500 uppercase tracking-wide">{{ t('statements.review.header.period') }}</dt>
              <dd class="mt-1 text-sm font-semibold text-gray-900">{{ formatPeriod() }}</dd>
            </div>
            <div>
              <dt class="text-xs font-medium text-gray-500 uppercase tracking-wide">{{ t('statements.review.header.netPayable') }}</dt>
              <dd class="mt-1 text-sm font-semibold text-gray-900">{{ formatMoneyValue(statement.amount_due) }}</dd>
            </div>
            <div>
              <dt class="text-xs font-medium text-gray-500 uppercase tracking-wide">{{ t('statements.review.header.lastRefreshed') }}</dt>
              <dd class="mt-1 text-sm text-gray-600">{{ formatDate(statement.updated_at) }}</dd>
            </div>
          </dl>
        </div>

        <!-- Top-level actions (only when editable) -->
        <div v-if="isEditable" class="flex flex-wrap gap-3 mb-6">
          <button class="btn-secondary" :disabled="actionLoading" @click="refreshFromLedger">
            {{ t('statements.review.actions.refresh') }}
          </button>
          <button
            v-if="statement.status === 'draft'"
            class="btn-primary"
            :disabled="actionLoading"
            @click="openForReview"
          >
            {{ t('statements.review.actions.openReview') }}
          </button>
          <button
            v-if="statement.status === 'pending_review'"
            class="btn-primary"
            :disabled="actionLoading"
            @click="showFinalizeModal = true"
          >
            {{ t('statements.review.actions.finalize') }}
          </button>
          <button
            v-if="statement.status === 'pending_review'"
            class="btn-danger"
            :disabled="actionLoading"
            @click="showDiscardModal = true"
          >
            {{ t('statements.review.actions.discard') }}
          </button>
        </div>

        <!-- Mark as sent (when finalized) -->
        <div v-if="statement.status === 'finalized'" class="flex gap-3 mb-6">
          <button class="btn-primary" :disabled="actionLoading" @click="markSent">
            {{ t('statements.review.actions.markSent') }}
          </button>
          <button class="btn-danger" :disabled="actionLoading" @click="showDiscardModal = true">
            {{ t('statements.review.actions.discard') }}
          </button>
        </div>

        <!-- Rent income (read-only) -->
        <section class="card mb-4">
          <div class="p-4 border-b border-gray-100">
            <h2 class="text-base font-semibold text-gray-900">{{ t('statements.review.sections.rentIncome') }}</h2>
          </div>
          <div v-if="statement.rental_incomes?.length" class="divide-y divide-gray-50">
            <div
              v-for="income in statement.rental_incomes"
              :key="income.id"
              class="px-4 py-3 flex items-center justify-between"
            >
              <div>
                <p class="text-sm font-medium text-gray-900">{{ income.property_address }}</p>
                <p class="text-xs text-gray-500">{{ income.rent_period }}</p>
              </div>
              <span class="text-sm font-semibold text-green-700">{{ formatMoneyValue(income.rent_received) }}</span>
            </div>
          </div>
          <p v-else class="px-4 py-6 text-sm text-gray-400 text-center">{{ t('statements.review.empty.income') }}</p>
        </section>

        <!-- Commissions (read-only) -->
        <section class="card mb-4">
          <div class="p-4 border-b border-gray-100">
            <h2 class="text-base font-semibold text-gray-900">{{ t('statements.review.sections.commissions') }}</h2>
          </div>
          <div v-if="statement.rental_incomes?.length" class="divide-y divide-gray-50">
            <div
              v-for="income in statement.rental_incomes"
              :key="income.id"
              class="px-4 py-3 flex items-center justify-between"
            >
              <p class="text-sm text-gray-700">{{ income.property_address }}</p>
              <span class="text-sm font-semibold text-red-700">{{ formatMoneyValue(income.commission_amount) }}</span>
            </div>
          </div>
          <p v-else class="px-4 py-6 text-sm text-gray-400 text-center">{{ t('statements.review.empty.income') }}</p>
        </section>

        <!-- Expenses (editable) -->
        <section class="card mb-4">
          <div class="p-4 border-b border-gray-100">
            <h2 class="text-base font-semibold text-gray-900">{{ t('statements.review.sections.expenses') }}</h2>
          </div>
          <div v-if="statement.expenses?.length" class="divide-y divide-gray-50">
            <div
              v-for="expense in statement.expenses"
              :key="expense.id"
              class="px-4 py-3 flex items-center justify-between"
              :class="{ 'opacity-40': isDeferredEntry(expense.id) }"
            >
              <div class="flex-1 min-w-0 mr-4">
                <p class="text-sm font-medium text-gray-900">{{ expense.description }}</p>
                <p class="text-xs text-gray-500">{{ expense.category }}</p>
                <!-- Annotation display -->
                <p v-if="getAnnotation(expense.id)" class="mt-1 text-xs text-blue-600 italic">
                  {{ getAnnotation(expense.id) }}
                </p>
                <span v-if="isDeferredEntry(expense.id)" class="mt-1 inline-block text-xs bg-yellow-100 text-yellow-800 px-2 py-0.5 rounded">
                  Deferred
                </span>
              </div>
              <div class="flex items-center gap-3 shrink-0">
                <span class="text-sm font-semibold text-red-700">{{ formatMoneyValue(expense.amount) }}</span>
                <!-- Inline actions only in pending_review -->
                <template v-if="statement.status === 'pending_review'">
                  <button
                    class="text-xs text-blue-600 hover:text-blue-800"
                    @click="startAnnotate(expense.id)"
                  >{{ t('statements.review.actions.annotate') }}</button>
                  <button
                    class="text-xs text-yellow-600 hover:text-yellow-800"
                    @click="startDefer(expense.id)"
                  >{{ t('statements.review.actions.defer') }}</button>
                </template>
              </div>
            </div>
          </div>
          <p v-else class="px-4 py-6 text-sm text-gray-400 text-center">{{ t('statements.review.empty.expenses') }}</p>
        </section>

        <!-- Adjustments (read-only) -->
        <section class="card mb-4">
          <div class="p-4 border-b border-gray-100">
            <h2 class="text-base font-semibold text-gray-900">{{ t('statements.review.sections.adjustments') }}</h2>
          </div>
          <div v-if="statement.adjustments?.length" class="divide-y divide-gray-50">
            <div
              v-for="adj in statement.adjustments"
              :key="adj.id"
              class="px-4 py-3 flex items-center justify-between"
            >
              <p class="text-sm text-gray-700">{{ adj.description }}</p>
              <span :class="adj.is_credit ? 'text-green-700' : 'text-red-700'" class="text-sm font-semibold">
                {{ adj.is_credit ? '+' : '-' }}{{ formatMoneyValue(adj.amount) }}
              </span>
            </div>
          </div>
          <p v-else class="px-4 py-6 text-sm text-gray-400 text-center">{{ t('statements.review.empty.adjustments') }}</p>
        </section>

        <!-- Advance Recoupments (read-only) -->
        <section class="card mb-4">
          <div class="p-4 border-b border-gray-100">
            <h2 class="text-base font-semibold text-gray-900">{{ t('statements.review.sections.advanceRecoupments', 'Advance Recoupments') }}</h2>
          </div>
          <div v-if="statement.advance_recoupments?.length" class="divide-y divide-gray-50">
            <div
              v-for="rec in statement.advance_recoupments"
              :key="rec.id"
              class="px-4 py-3 flex items-center justify-between"
            >
              <div>
                <p class="text-sm font-medium text-gray-900">{{ rec.description || t('statements.review.recoupment.defaultLabel', 'Advance recoupment') }}</p>
                <p class="text-xs text-gray-500">{{ t('statements.review.recoupment.remaining', 'Remaining after this period') }}: {{ formatMoneyValue(rec.outstanding_after) }}</p>
              </div>
              <span class="text-sm font-semibold text-red-700">-{{ formatMoneyValue(rec.recouped_amount) }}</span>
            </div>
          </div>
          <p v-else class="px-4 py-6 text-sm text-gray-400 text-center">{{ t('statements.review.empty.advanceRecoupments', 'No advance recoupments this period') }}</p>
        </section>

      </template>

      <!-- ========== Modals ========== -->

      <!-- Finalize confirmation -->
      <TransitionRoot :show="showFinalizeModal" as="template">
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <div class="bg-white rounded-xl shadow-xl max-w-md w-full p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('statements.review.modals.finalizeTitle') }}</h3>
            <p class="text-sm text-gray-600 mb-6">{{ t('statements.review.modals.finalizeMessage') }}</p>
            <div class="flex justify-end gap-3">
              <button class="btn-secondary" @click="showFinalizeModal = false">{{ t('statements.review.actions.cancel') }}</button>
              <button class="btn-primary" :disabled="actionLoading" @click="finalizeStatement">{{ t('statements.review.actions.finalize') }}</button>
            </div>
          </div>
        </div>
      </TransitionRoot>

      <!-- Discard modal -->
      <TransitionRoot :show="showDiscardModal" as="template">
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <div class="bg-white rounded-xl shadow-xl max-w-md w-full p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('statements.review.modals.discardTitle') }}</h3>
            <p class="text-sm text-gray-600 mb-4">{{ t('statements.review.modals.discardMessage') }}</p>
            <textarea
              v-model="discardReason"
              rows="3"
              class="input w-full"
              :placeholder="t('statements.review.modals.discardReason')"
            />
            <div class="flex justify-end gap-3 mt-4">
              <button class="btn-secondary" @click="showDiscardModal = false">{{ t('statements.review.actions.cancel') }}</button>
              <button class="btn-danger" :disabled="actionLoading" @click="discardStatement">{{ t('statements.review.actions.discard') }}</button>
            </div>
          </div>
        </div>
      </TransitionRoot>

      <!-- Reopen modal -->
      <TransitionRoot :show="showReopenModal" as="template">
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <div class="bg-white rounded-xl shadow-xl max-w-md w-full p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('statements.review.modals.reopenTitle') }}</h3>
            <p class="text-sm text-gray-600 mb-4">{{ t('statements.review.modals.reopenMessage') }}</p>
            <textarea
              v-model="reopenReason"
              rows="3"
              class="input w-full"
              :placeholder="t('statements.review.modals.reopenReason')"
            />
            <div class="flex justify-end gap-3 mt-4">
              <button class="btn-secondary" @click="showReopenModal = false">{{ t('statements.review.actions.cancel') }}</button>
              <button class="btn-primary" :disabled="actionLoading || !reopenReason" @click="reopenStatement">{{ t('statements.review.actions.reopen') }}</button>
            </div>
          </div>
        </div>
      </TransitionRoot>

      <!-- Defer line item modal -->
      <TransitionRoot :show="showDeferModal" as="template">
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <div class="bg-white rounded-xl shadow-xl max-w-md w-full p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('statements.review.modals.deferTitle') }}</h3>
            <p class="text-sm text-gray-600 mb-4">{{ t('statements.review.modals.deferMessage') }}</p>
            <textarea
              v-model="deferReason"
              rows="2"
              class="input w-full"
              :placeholder="t('statements.review.modals.deferReason')"
            />
            <div class="flex justify-end gap-3 mt-4">
              <button class="btn-secondary" @click="showDeferModal = false">{{ t('statements.review.actions.cancel') }}</button>
              <button class="btn-primary" :disabled="actionLoading" @click="deferLineItem">{{ t('statements.review.actions.defer') }}</button>
            </div>
          </div>
        </div>
      </TransitionRoot>

      <!-- Annotate line item modal -->
      <TransitionRoot :show="showAnnotateModal" as="template">
        <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <div class="bg-white rounded-xl shadow-xl max-w-md w-full p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ t('statements.review.modals.annotateTitle') }}</h3>
            <textarea
              v-model="annotateNote"
              rows="3"
              class="input w-full"
              :placeholder="t('statements.review.modals.annotateNote')"
            />
            <div class="flex justify-end gap-3 mt-4">
              <button class="btn-secondary" @click="showAnnotateModal = false">{{ t('statements.review.actions.cancel') }}</button>
              <button class="btn-primary" :disabled="actionLoading" @click="annotateLineItem">{{ t('statements.review.actions.save') }}</button>
            </div>
          </div>
        </div>
      </TransitionRoot>

    </div>
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatMoney as sharedFormatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

// Simple placeholder for TransitionRoot — in real usage, import from @headlessui/vue
const TransitionRoot = defineComponent({
  props: { show: Boolean },
  setup(props, { slots }) {
    return () => props.show ? slots.default?.() : null
  }
})

const { t } = useI18n()
const route = useRoute()

const ownerId = computed(() => route.params.id as string)
const statementId = computed(() => route.params.statement_id as string)

// ========== State ==========
const statement = ref<Record<string, any> | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)
const actionLoading = ref(false)

const showFinalizeModal = ref(false)
const showDiscardModal = ref(false)
const showReopenModal = ref(false)
const showDeferModal = ref(false)
const showAnnotateModal = ref(false)

const discardReason = ref('')
const reopenReason = ref('')
const deferReason = ref('')
const annotateNote = ref('')
const selectedEntryId = ref<string | null>(null)

// ========== Computed ==========
const isEditable = computed(() =>
  statement.value?.status === 'draft' || statement.value?.status === 'pending_review'
)

// ========== API helpers ==========
const apiBase = computed(() =>
  `/api/v1/owners/${ownerId.value}/statements/${statementId.value}`
)

async function apiFetch(path: string, options: RequestInit = {}): Promise<any> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' },
    ...options
  })
  const json = await res.json()
  if (!res.ok) throw new Error(json.message || t('statements.review.errors.actionFailed'))
  return json.data
}

// ========== Load ==========
async function loadStatement() {
  loading.value = true
  error.value = null
  try {
    statement.value = await apiFetch(`${apiBase.value}`)
  } catch (e: any) {
    error.value = e.message ?? t('statements.review.errors.loadFailed')
  } finally {
    loading.value = false
  }
}

// ========== Actions ==========
async function performAction(action: string, body?: Record<string, any>) {
  actionLoading.value = true
  try {
    statement.value = await apiFetch(`${apiBase.value}/${action}`, {
      method: 'POST',
      body: body ? JSON.stringify(body) : undefined
    })
  } catch (e: any) {
    notify.error(t('common.notice.actionFailed'))
  } finally {
    actionLoading.value = false
  }
}

async function openForReview() {
  await performAction('open-review')
}

async function refreshFromLedger() {
  await performAction('refresh')
}

async function finalizeStatement() {
  await performAction('finalize')
  showFinalizeModal.value = false
}

async function markSent() {
  await performAction('mark-sent')
}

async function discardStatement() {
  await performAction('discard', { reason: discardReason.value })
  showDiscardModal.value = false
  discardReason.value = ''
}

async function reopenStatement() {
  if (!reopenReason.value) return
  await performAction('reopen', { reason: reopenReason.value })
  showReopenModal.value = false
  reopenReason.value = ''
}

function startDefer(entryId: string) {
  selectedEntryId.value = entryId
  deferReason.value = ''
  showDeferModal.value = true
}

async function deferLineItem() {
  if (!selectedEntryId.value) return
  await performAction('defer-line', {
    ledger_entry_id: selectedEntryId.value,
    reason: deferReason.value
  })
  showDeferModal.value = false
  deferReason.value = ''
}

function startAnnotate(entryId: string) {
  selectedEntryId.value = entryId
  annotateNote.value = getAnnotation(entryId) ?? ''
  showAnnotateModal.value = true
}

async function annotateLineItem() {
  if (!selectedEntryId.value) return
  await performAction('annotate-line', {
    ledger_entry_id: selectedEntryId.value,
    note: annotateNote.value
  })
  showAnnotateModal.value = false
  annotateNote.value = ''
}

// ========== Display helpers ==========
function formatPeriod(): string {
  if (!statement.value?.period) return ''
  const { start_date, end_date } = statement.value.period
  if (!start_date || !end_date) return ''
  const fmt = (d: string) => formatCalendarDate(d)
  return `${fmt(start_date)} – ${fmt(end_date)}`
}

function formatDate(d: string | null): string {
  if (!d) return '—'
  return new Date(d).toLocaleString()
}

// Use the shared utility which respects the currency's ISO 4217 exponent.
// The old code hardcoded / 100 which was wrong for XOF (exponent=0).
function formatMoneyValue(m: { amount: number; amount_major?: number; currency: string } | null): string {
  if (!m) return '—'
  return sharedFormatMoney(m.amount_major ?? m.amount, m.currency)
}

function statusBadgeClass(status: string): string {
  const map: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-700',
    pending_review: 'bg-yellow-100 text-yellow-800',
    finalized: 'bg-blue-100 text-blue-800',
    sent: 'bg-green-100 text-green-800',
    discarded: 'bg-red-100 text-red-800',
    reopened: 'bg-purple-100 text-purple-800'
  }
  return map[status] ?? 'bg-gray-100 text-gray-700'
}

function isDeferredEntry(entryId: string): boolean {
  return !!statement.value?.deferred_line_item_ids?.[entryId]
}

function getAnnotation(entryId: string): string | null {
  const ann = statement.value?.line_item_annotations?.[entryId]
  return ann?.note ?? null
}

// ========== Lifecycle ==========
onMounted(loadStatement)

// defineComponent helper for inline component
import { defineComponent } from 'vue'

const notify = useToast()
</script>
