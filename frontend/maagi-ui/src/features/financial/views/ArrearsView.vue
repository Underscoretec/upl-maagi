<!--
  ArrearsView — the Arrears (Impayés) case queue, case-oriented recovery
  (design: PMS companion pp.17/35). Read-only aggregation of overdue,
  still-outstanding invoices per lease (GET /api/v1/arrears), scoped to a
  selectable MONTH (invoices due that month) — the all-time cumulative view
  over-counts stale historical invoices, so the month cohort is the accurate
  per-month picture. Header KPIs + aging breakdown + a priority/next-action
  case table; a case opens a slide-over detail drawer with recovery actions.
  Gated server-side on collections:view, mirrored by PermissionGuard.

  Promises, disputes, communication history, assignees and reminder campaigns
  need their own data model — those actions are present but disabled; see backlog.
-->
<template>
  <PermissionGuard requires-permission="collections:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <!-- Header + month selector -->
        <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
          <div>
            <h1 class="text-3xl font-bold text-gray-900">{{ t('arrears.title') }}</h1>
            <p class="mt-2 text-gray-600">{{ t('arrears.subtitle') }}</p>
          </div>
          <div class="relative" v-click-outside="closeMonthPicker">
            <button
              type="button"
              class="inline-flex items-center gap-1.5 rounded-full bg-white px-3 py-1.5 text-xs font-medium text-gray-700 shadow-sm ring-1 ring-gray-200 hover:bg-gray-50"
              data-testid="arrears-month-button"
              @click="monthPickerOpen = !monthPickerOpen"
            >
              <CalendarIcon class="h-4 w-4 text-gray-400" />
              <span>{{ monthChipLabel }}</span>
              <ChevronDownIcon class="h-3 w-3 text-gray-500" />
            </button>
            <div v-if="monthPickerOpen" class="absolute right-0 z-10 mt-1 w-56 rounded-md border border-gray-200 bg-white py-1 shadow-lg" role="menu">
              <button
                v-for="opt in monthOptions"
                :key="opt.value"
                type="button"
                class="block w-full px-3 py-1.5 text-left text-xs text-gray-900 hover:bg-gray-50"
                :class="{ 'bg-primary-50 font-medium text-primary-700': opt.value === selectedMonth }"
                @click="selectMonth(opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading && cases.length === 0" class="flex items-center justify-center py-24">
          <div class="h-12 w-12 animate-spin rounded-full border-b-2 border-primary-600"></div>
        </div>

        <!-- Error -->
        <div v-else-if="error" class="card p-6">
          <div class="py-12 text-center">
            <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('common.error') }}</h3>
            <p class="mt-2 text-gray-500">{{ error }}</p>
            <button class="btn-primary mt-6" data-testid="arrears-retry" @click="load">{{ t('common.retry') }}</button>
          </div>
        </div>

        <template v-else>
          <!-- KPI cards -->
          <div class="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <div class="card p-4" data-testid="kpi-outstanding">
              <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.kpis.outstandingBalance') }}</p>
              <p class="mt-1 text-2xl font-semibold text-gray-900">{{ money(summary.total_outstanding, summary.currency) }}</p>
            </div>
            <div class="card p-4" data-testid="kpi-tenants">
              <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.kpis.tenantsConcerned') }}</p>
              <p class="mt-1 text-2xl font-semibold text-gray-900">{{ summary.tenants_concerned }}</p>
            </div>
            <div class="card p-4" data-testid="kpi-avg">
              <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.kpis.avgPerTenant') }}</p>
              <p class="mt-1 text-2xl font-semibold text-gray-900">{{ money(summary.avg_outstanding, summary.currency) }}</p>
            </div>
            <div class="card p-4" data-testid="kpi-aging">
              <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.kpis.avgAging') }}</p>
              <p class="mt-1 text-2xl font-semibold text-gray-900">{{ t('arrears.daysOverdue', { days: summary.avg_days_overdue }) }}</p>
            </div>
          </div>

          <!-- Aging breakdown -->
          <div class="card mb-6 p-5" data-testid="arrears-aging">
            <h2 class="mb-3 text-sm font-semibold text-gray-900">{{ t('arrears.aging.title') }}</h2>
            <div class="flex h-3 w-full overflow-hidden rounded-full bg-gray-100">
              <div v-for="b in agingBands" :key="b.key" :class="b.color" :style="{ width: b.pct + '%' }" :title="`${t(b.label)}: ${b.count}`"></div>
            </div>
            <div class="mt-3 flex flex-wrap gap-x-6 gap-y-2">
              <div v-for="b in agingBands" :key="b.key" class="flex items-center gap-2 text-sm">
                <span class="h-2.5 w-2.5 rounded-full" :class="b.dot"></span>
                <span class="text-gray-600">{{ t(b.label) }}</span>
                <span class="font-semibold text-gray-900">{{ b.pct }}%</span>
              </div>
            </div>
          </div>

          <!-- Search -->
          <div class="mb-4">
            <input
              v-model="search"
              type="text"
              class="w-full max-w-md rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
              :placeholder="t('arrears.searchPlaceholder')"
              data-testid="arrears-search"
              @keyup.enter="applySearch"
            />
          </div>

          <!-- Case table (full width) -->
          <div class="card overflow-hidden">
            <div v-if="cases.length === 0" class="py-16 text-center" data-testid="arrears-empty">
              <ShieldCheckIcon class="mx-auto h-12 w-12 text-green-400" />
              <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('arrears.empty') }}</h3>
              <p class="mt-1 text-sm text-gray-500">{{ t('arrears.emptyHintMonth', { month: monthChipLabel }) }}</p>
            </div>

            <div v-else class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200" data-testid="arrears-table">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.priority') }}</th>
                    <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.renter') }}</th>
                    <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.property') }}</th>
                    <th class="px-3 py-3 text-right text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.balance') }}</th>
                    <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.aging') }}</th>
                    <th class="px-3 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.nextAction') }}</th>
                    <th class="px-3 py-3 text-right text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.columns.action') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100">
                  <tr
                    v-for="(c, idx) in cases"
                    :key="`${c.renter_id}-${idx}`"
                    class="cursor-pointer hover:bg-gray-50"
                    :class="{ 'bg-primary-50': selected && selected.renter_id === c.renter_id }"
                    data-testid="arrears-row"
                    @click="selectCase(c)"
                  >
                    <td class="whitespace-nowrap px-3 py-3">
                      <span class="inline-block h-2.5 w-2.5 rounded-full" :class="priorityDot(c.days_overdue)" :title="t(priorityLabel(c.days_overdue))"></span>
                    </td>
                    <td class="px-3 py-3 text-sm font-medium text-gray-900">
                      <div class="max-w-[180px] truncate" :title="titledName(c.renter_name, c.renter_salutation, t)">{{ titledName(c.renter_name, c.renter_salutation, t) || t('arrears.unknownRenter') }}</div>
                      <div
                        v-if="c.active_promise"
                        class="mt-0.5 flex items-center gap-1 text-[11px] font-medium"
                        :class="promiseIndicatorClass(c.active_promise.status)"
                        :title="t('arrears.promise.indicatorTitle', { amount: money(c.active_promise.promised_amount, c.active_promise.currency), date: formatCalendarDate(c.active_promise.promised_date) })"
                      >
                        <BanknotesIcon class="h-3 w-3 shrink-0" />
                        <span class="truncate">{{ t('arrears.promise.indicator', { date: formatCalendarDate(c.active_promise.promised_date) }) }}</span>
                      </div>
                    </td>
                    <td class="px-3 py-3 text-sm text-gray-600">
                      <div class="max-w-[200px] truncate" :title="propertyUnit(c)">{{ propertyUnit(c) }}</div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-3 text-right text-sm font-semibold text-gray-900">{{ money(c.outstanding_amount, c.currency) }}</td>
                    <td class="whitespace-nowrap px-3 py-3 text-sm">
                      <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="agingClass(c.days_overdue)">
                        {{ t('arrears.daysOverdue', { days: c.days_overdue }) }}
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-3 text-sm text-gray-600">{{ t(nextActionLabel(c.days_overdue)) }}</td>
                    <td class="whitespace-nowrap px-3 py-3 text-right">
                      <button
                        type="button"
                        class="rounded-md p-1.5 text-gray-500 hover:bg-gray-100 hover:text-primary-600"
                        :title="t('arrears.view')"
                        :aria-label="t('arrears.view')"
                        data-testid="arrears-view"
                        @click.stop="selectCase(c)"
                      >
                        <EyeIcon class="h-5 w-5" />
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>

              <!-- Pagination — existing page-number + prev/next pattern (CollectionsView). -->
              <div
                v-if="pagination.totalPages > 1"
                class="flex items-center justify-between border-t border-gray-200 bg-white px-4 py-3 sm:px-6"
              >
                <p class="text-sm text-gray-700">
                  {{ t('common.showing') }} <span class="font-medium">{{ paginationStart }}</span>
                  {{ t('common.to') }} <span class="font-medium">{{ paginationEnd }}</span>
                  {{ t('common.of') }} <span class="font-medium">{{ total }}</span>
                  {{ t('common.results') }}
                </p>
                <div class="flex items-center gap-2">
                  <button class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="pagination.page === 1" @click="goToPage(1)">{{ t('common.first') }}</button>
                  <button class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="pagination.page === 1" @click="goToPage(pagination.page - 1)">{{ t('common.previous') }}</button>
                  <div class="flex items-center gap-1">
                    <button
                      v-for="p in visiblePages"
                      :key="p"
                      class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
                      :class="p === pagination.page ? 'bg-primary-600 text-white' : 'border border-gray-300 bg-white text-gray-700 hover:bg-gray-50'"
                      @click="goToPage(p)"
                    >{{ p }}</button>
                  </div>
                  <button class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="pagination.page >= pagination.totalPages" @click="goToPage(pagination.page + 1)">{{ t('common.next') }}</button>
                  <button class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="pagination.page >= pagination.totalPages" @click="goToPage(pagination.totalPages)">{{ t('common.last') }}</button>
                </div>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>

    <!-- Case detail — slide-over drawer -->
    <div v-if="selected" class="fixed inset-0 z-40" data-testid="arrears-detail">
      <div class="absolute inset-0 bg-black/30" @click="selected = null"></div>
      <aside class="absolute right-0 top-0 flex h-full w-full max-w-md flex-col overflow-y-auto bg-white shadow-xl">
        <div class="flex items-start justify-between gap-2 border-b border-gray-100 p-5">
          <div>
            <h2 class="text-sm font-semibold text-gray-900">{{ t('arrears.detail.title', { name: titledName(selected.renter_name, selected.renter_salutation, t) || t('arrears.unknownRenter') }) }}</h2>
            <p class="mt-0.5 text-xs text-gray-500">{{ propertyUnit(selected) }}</p>
          </div>
          <button type="button" class="text-gray-400 hover:text-gray-600" :aria-label="t('common.close')" @click="selected = null">
            <XMarkIcon class="h-5 w-5" />
          </button>
        </div>

        <div class="flex-1 p-5">
          <div class="rounded-lg bg-gray-50 p-3">
            <p class="text-xs text-gray-500">{{ t('arrears.detail.currentBalance') }}</p>
            <p class="mt-0.5 text-2xl font-bold text-red-600">{{ money(selected.outstanding_amount, selected.currency) }}</p>
          </div>

          <dl class="mt-4 space-y-2 text-sm">
            <div class="flex justify-between">
              <dt class="text-gray-500">{{ t('arrears.detail.overdueInvoices') }}</dt>
              <dd class="font-medium text-gray-900">{{ selected.overdue_invoice_count }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-gray-500">{{ t('arrears.detail.oldestDue') }}</dt>
              <dd class="font-medium text-gray-900">{{ formatCalendarDate(selected.oldest_due_date) }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-gray-500">{{ t('arrears.columns.aging') }}</dt>
              <dd class="font-medium text-gray-900">{{ t('arrears.daysOverdue', { days: selected.days_overdue }) }}</dd>
            </div>
          </dl>

          <div class="mt-5 space-y-2">
            <button type="button" class="btn-primary w-full justify-center" data-testid="detail-view-statement" @click="viewStatement(selected)">
              {{ t('arrears.detail.actions.viewStatement') }}
            </button>
            <button type="button" class="w-full justify-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50" data-testid="detail-follow-up" @click="followUp(selected)">
              {{ t('arrears.detail.actions.followUp') }}
            </button>
          </div>

          <!-- Payment promises (arrears case management) -->
          <div class="mt-6 border-t border-gray-100 pt-4" data-testid="promise-section">
            <p class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('arrears.promise.sectionTitle') }}</p>

            <div v-if="promisesLoading" class="py-2 text-sm text-gray-400">{{ t('common.loading') }}</div>
            <p v-else-if="promises.length === 0" class="py-1 text-sm text-gray-400">{{ t('arrears.promise.none') }}</p>
            <ul v-else class="space-y-2" data-testid="promise-list">
              <li v-for="p in promises" :key="p.id" class="rounded-md border border-gray-200 px-3 py-2">
                <div class="flex items-center justify-between">
                  <span class="text-sm font-semibold text-gray-900">{{ money(p.promised_amount, p.currency) }}</span>
                  <span class="rounded-full px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide" :class="promiseStatusClass(p.status)">{{ t(`arrears.promise.status.${p.status}`) }}</span>
                </div>
                <div class="mt-1 flex items-center justify-between text-xs text-gray-500">
                  <span>{{ t('arrears.promise.by', { date: formatCalendarDate(p.promised_date) }) }}</span>
                  <PermissionGuard v-if="isOpenPromise(p.status)" requires-permission="collections:manage">
                    <div class="flex items-center gap-3">
                      <button type="button" class="font-medium text-primary-600 hover:underline" @click="markPromiseKept(p)">{{ t('arrears.promise.markKept') }}</button>
                      <button type="button" class="font-medium text-gray-500 hover:underline" @click="cancelPromise(p)">{{ t('common.cancel') }}</button>
                    </div>
                  </PermissionGuard>
                </div>
                <p v-if="p.notes" class="mt-1 text-xs text-gray-400">{{ p.notes }}</p>
              </li>
            </ul>

            <PermissionGuard requires-permission="collections:manage">
              <form class="mt-3 space-y-2 rounded-md bg-gray-50 p-3" data-testid="promise-form" @submit.prevent="submitPromise">
                <p class="text-xs font-medium text-gray-600">{{ t('arrears.promise.recordTitle') }}</p>
                <div class="grid grid-cols-2 gap-2">
                  <label class="block">
                    <span class="text-[11px] text-gray-500">{{ t('arrears.promise.amount') }}</span>
                    <input v-model.number="promiseForm.amount" type="number" min="1" required class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1 text-sm" />
                  </label>
                  <label class="block">
                    <span class="text-[11px] text-gray-500">{{ t('arrears.promise.date') }}</span>
                    <input v-model="promiseForm.date" type="date" required class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1 text-sm" />
                  </label>
                </div>
                <label class="block">
                  <span class="text-[11px] text-gray-500">{{ t('arrears.promise.channel') }}</span>
                  <select v-model="promiseForm.channel" class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1 text-sm">
                    <option v-for="ch in channelOptions" :key="ch" :value="ch">{{ t(`arrears.promise.channels.${ch}`) }}</option>
                  </select>
                </label>
                <label class="block">
                  <span class="text-[11px] text-gray-500">{{ t('arrears.promise.notes') }}</span>
                  <textarea v-model="promiseForm.notes" rows="2" class="mt-0.5 w-full rounded-md border border-gray-300 px-2 py-1 text-sm"></textarea>
                </label>
                <p v-if="promiseError" class="text-xs text-red-600">{{ promiseError }}</p>
                <button type="submit" class="btn-primary w-full justify-center" :disabled="promiseSubmitting">{{ t('arrears.promise.record') }}</button>
              </form>
            </PermissionGuard>
          </div>

          <!-- Case-management actions pending their data model (disputes / comms
               log) — grouped + badged so they read clearly as not-yet-live. -->
          <div class="mt-6 border-t border-gray-100 pt-4">
            <p class="mb-2 text-xs font-medium uppercase tracking-wide text-gray-400">{{ t('arrears.detail.comingSoonSection') }}</p>
            <div class="space-y-2">
              <div v-for="a in comingSoonActions" :key="a" class="flex w-full items-center justify-between rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-400">
                <span>{{ t(`arrears.detail.actions.${a}`) }}</span>
                <span class="rounded-full bg-gray-200 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-gray-500">{{ t('arrears.detail.soon') }}</span>
              </div>
            </div>
          </div>
        </div>
      </aside>
    </div>

    <template #fallback>
      <div class="flex min-h-screen items-center justify-center bg-gray-50 px-4">
        <p class="text-gray-600">{{ t('errors.accessDenied', 'Access denied') }}</p>
      </div>
    </template>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, reactive, type DirectiveBinding } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRouter } from 'vue-router'
import { ExclamationTriangleIcon, ShieldCheckIcon, XMarkIcon, CalendarIcon, ChevronDownIcon, EyeIcon, BanknotesIcon } from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import { arrearsService } from '@/services/arrearsService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate, formatMonthYear } from '@/utils/date'
import type { ArrearsCase, ArrearsSummary, PaymentPromise, PromiseStatus, PromiseChannel } from '@/types/arrears'
import { EMPTY_ARREARS_SUMMARY } from '@/types/arrears'

const { t } = useI18n()
const router = useRouter()

// Close-on-outside-click directive for the month picker.
const vClickOutside = {
  mounted(el: HTMLElement, binding: DirectiveBinding<() => void>) {
    const handler = (e: MouseEvent) => {
      if (!el.contains(e.target as Node)) binding.value()
    }
    ;(el as HTMLElement & { _coh?: (e: MouseEvent) => void })._coh = handler
    document.addEventListener('click', handler)
  },
  unmounted(el: HTMLElement) {
    const h = (el as HTMLElement & { _coh?: (e: MouseEvent) => void })._coh
    if (h) document.removeEventListener('click', h)
  },
}

const cases = ref<ArrearsCase[]>([])
const summary = ref<ArrearsSummary>(EMPTY_ARREARS_SUMMARY)
const total = ref(0)
const page = ref(1)
const pageSize = 20
const search = ref('')
const loading = ref(false)
const error = ref('')
const selected = ref<ArrearsCase | null>(null)

// Case-management actions not yet backed by a data model — shown as "Soon".
// (Payment promises are now live — see the promise section below.)
const comingSoonActions = ['sendReminder', 'openDispute'] as const

// ── Payment promises ─────────────────────────────────────────────────────────
const promises = ref<PaymentPromise[]>([])
const promisesLoading = ref(false)
const promiseError = ref('')
const promiseSubmitting = ref(false)
const channelOptions: PromiseChannel[] = ['phone', 'email', 'in_person', 'sms', 'other']
const promiseForm = reactive<{ amount: number | null; date: string; channel: PromiseChannel; notes: string }>({
  amount: null,
  date: '',
  channel: 'phone',
  notes: '',
})

function isOpenPromise(status: PromiseStatus): boolean {
  return status === 'pending' || status === 'partially_kept'
}
function promiseStatusClass(status: PromiseStatus): string {
  switch (status) {
    case 'kept':
      return 'bg-teal-100 text-teal-800'
    case 'broken':
      return 'bg-red-100 text-red-800'
    case 'partially_kept':
      return 'bg-amber-100 text-amber-800'
    case 'cancelled':
      return 'bg-gray-100 text-gray-500'
    default:
      return 'bg-blue-50 text-blue-700'
  }
}
function promiseIndicatorClass(status: PromiseStatus): string {
  return status === 'partially_kept' ? 'text-amber-600' : 'text-teal-600'
}

async function loadPromises(renterId: string): Promise<void> {
  promisesLoading.value = true
  promiseError.value = ''
  try {
    promises.value = await arrearsService.listPromises(renterId)
  } catch {
    promises.value = []
  } finally {
    promisesLoading.value = false
  }
}

function resetPromiseForm(c: ArrearsCase | null): void {
  promiseForm.amount = c ? c.outstanding_amount : null
  promiseForm.date = ''
  promiseForm.channel = 'phone'
  promiseForm.notes = ''
  promiseError.value = ''
}

async function submitPromise(): Promise<void> {
  if (!selected.value || !promiseForm.amount || promiseForm.amount <= 0 || !promiseForm.date) {
    promiseError.value = t('arrears.promise.invalid')
    return
  }
  promiseSubmitting.value = true
  promiseError.value = ''
  try {
    await arrearsService.createPromise({
      renter_id: selected.value.renter_id,
      promised_amount: promiseForm.amount,
      currency: selected.value.currency,
      promised_date: promiseForm.date,
      channel: promiseForm.channel,
      notes: promiseForm.notes || undefined,
    })
    resetPromiseForm(selected.value)
    await loadPromises(selected.value.renter_id)
    await load() // refresh the row's active-promise indicator
  } catch (err: unknown) {
    const axiosErr = err as { response?: { data?: { message?: string } } }
    promiseError.value = axiosErr?.response?.data?.message || t('arrears.promise.saveFailed')
  } finally {
    promiseSubmitting.value = false
  }
}

async function markPromiseKept(p: PaymentPromise): Promise<void> {
  try {
    await arrearsService.markPromiseKept(p.id)
    if (selected.value) await loadPromises(selected.value.renter_id)
    await load()
  } catch {
    /* non-fatal; the list reload will reflect the true state */
  }
}
async function cancelPromise(p: PaymentPromise): Promise<void> {
  try {
    await arrearsService.cancelPromise(p.id)
    if (selected.value) await loadPromises(selected.value.renter_id)
    await load()
  } catch {
    /* non-fatal */
  }
}

// When a case is opened, load its promises and seed the record form.
watch(selected, (c) => {
  promises.value = []
  if (c) {
    resetPromiseForm(c)
    loadPromises(c.renter_id)
  }
})

// ── Month selector ───────────────────────────────────────────────────────────
function monthKey(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}
const currentMonthKey = monthKey(new Date())
const selectedMonth = ref(currentMonthKey)
const monthPickerOpen = ref(false)
function closeMonthPicker(): void {
  monthPickerOpen.value = false
}
const monthOptions = computed(() => {
  const opts: { value: string; label: string }[] = []
  const now = new Date()
  for (let i = 0; i < 12; i++) {
    const d = new Date(now.getFullYear(), now.getMonth() - i, 1)
    const value = monthKey(d)
    const plain = formatMonthYear(`${value}-01`)
    opts.push({ value, label: value === currentMonthKey ? t('arrears.currentMonth', { month: plain }) : plain })
  }
  return opts
})
const monthChipLabel = computed(() => formatMonthYear(`${selectedMonth.value}-01`))
function selectMonth(value: string): void {
  selectedMonth.value = value
  monthPickerOpen.value = false
  page.value = 1
  selected.value = null
  load()
}

// ── Pagination (existing pattern) ────────────────────────────────────────────
const pagination = computed(() => ({
  page: page.value,
  total: total.value,
  totalPages: Math.max(1, Math.ceil(total.value / pageSize)),
}))
const paginationStart = computed(() => (total.value === 0 ? 0 : (page.value - 1) * pageSize + 1))
const paginationEnd = computed(() => Math.min(page.value * pageSize, total.value))
const visiblePages = computed(() => {
  const pages: number[] = []
  const totalP = pagination.value.totalPages
  const current = pagination.value.page
  const start = Math.max(1, current - 2)
  const end = Math.min(totalP, start + 4)
  for (let p = start; p <= end; p++) pages.push(p)
  return pages
})

// ── Aging breakdown ──────────────────────────────────────────────────────────
const agingBands = computed(() => {
  const a = summary.value.aging
  const tot = summary.value.tenants_concerned || 0
  const pct = (n: number) => (tot > 0 ? Math.round((n / tot) * 100) : 0)
  return [
    { key: 'd1_7', label: 'arrears.aging.b1_7', count: a.d1_7, pct: pct(a.d1_7), color: 'bg-teal-500', dot: 'bg-teal-500' },
    { key: 'd8_30', label: 'arrears.aging.b8_30', count: a.d8_30, pct: pct(a.d8_30), color: 'bg-teal-300', dot: 'bg-teal-300' },
    { key: 'd31_60', label: 'arrears.aging.b31_60', count: a.d31_60, pct: pct(a.d31_60), color: 'bg-amber-400', dot: 'bg-amber-400' },
    { key: 'd60_plus', label: 'arrears.aging.b60_plus', count: a.d60_plus, pct: pct(a.d60_plus), color: 'bg-red-500', dot: 'bg-red-500' },
  ]
})

function money(amount: number, currency: string): string {
  return formatMoney(fromMinorUnits(amount, currency), currency)
}
function propertyUnit(c: ArrearsCase): string {
  if (!c.property_title) return ''
  return c.property_count > 1 ? `${c.property_title} +${c.property_count - 1}` : c.property_title
}
function priorityDot(days: number): string {
  if (days > 60) return 'bg-red-500'
  if (days >= 31) return 'bg-amber-400'
  return 'bg-gray-300'
}
function priorityLabel(days: number): string {
  if (days > 60) return 'arrears.priority.high'
  if (days >= 31) return 'arrears.priority.medium'
  return 'arrears.priority.low'
}
function agingClass(days: number): string {
  if (days > 90) return 'bg-red-100 text-red-800'
  if (days >= 30) return 'bg-amber-100 text-amber-800'
  return 'bg-yellow-50 text-yellow-700'
}
function nextActionLabel(days: number): string {
  if (days > 60) return 'arrears.nextAction.escalate'
  if (days >= 31) return 'arrears.nextAction.call'
  if (days >= 8) return 'arrears.nextAction.remind'
  return 'arrears.nextAction.monitor'
}

function selectCase(c: ArrearsCase): void {
  selected.value = c
}
function viewStatement(c: ArrearsCase): void {
  router.push({ name: 'statements-workspace', query: { tab: 'renter', search: c.renter_name } })
}
function followUp(c: ArrearsCase): void {
  router.push({ name: 'collections', query: { search: c.renter_name } })
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const resp = await arrearsService.list({
      search: search.value || undefined,
      month: selectedMonth.value,
      page: page.value,
      pageSize,
    })
    cases.value = resp.cases
    summary.value = resp.summary
    total.value = resp.total
    page.value = resp.page
  } catch (err: unknown) {
    const axiosErr = err as { response?: { data?: { message?: string } }; message?: string }
    error.value = axiosErr?.response?.data?.message || axiosErr?.message || t('arrears.loadFailed')
  } finally {
    loading.value = false
  }
}
function applySearch(): void {
  page.value = 1
  selected.value = null
  load()
}
function goToPage(target: number): void {
  if (target >= 1 && target <= pagination.value.totalPages && target !== page.value) {
    page.value = target
    selected.value = null
    load()
  }
}

onMounted(load)
</script>
