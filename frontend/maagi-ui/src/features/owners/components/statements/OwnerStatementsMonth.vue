<!--
  OwnerStatementsMonth — Finance › Statements › Owners: every active owner for a
  month with the state of their statement (Needs review / Ready to send / Sent),
  generate for all owners, send the ready ones. Owners without a statement offer
  Preview and Generate. See docs/proposals/agency/owner-statement-generation.md.
-->
<template>
  <div class="space-y-5" data-testid="owner-statements-month">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div class="flex flex-col gap-1">
        <label for="owner-statements-month" class="text-sm font-medium text-gray-700">{{ t('ownerStatements.month.monthLabel') }}</label>
        <input
          id="owner-statements-month"
          v-model="period"
          type="month"
          class="h-11 rounded-md border border-gray-300 px-3 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="owner-statements-month-input"
        />
      </div>
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          class="btn-secondary"
          :disabled="busy !== '' || counts.notGenerated === 0"
          data-testid="generate-all-button"
          @click="generateAll"
        >
          {{ busy === 'generate' ? t('ownerStatements.month.generating')
            : selected.size ? t('ownerStatements.month.generateSelected', { count: selected.size })
            : t('ownerStatements.month.generateAll') }}
        </button>
        <button
          type="button"
          class="btn-primary"
          :disabled="busy !== '' || counts.readyToSend === 0"
          data-testid="send-ready-button"
          @click="sendReady"
        >
          {{ busy === 'send' ? t('ownerStatements.month.sending') : t('ownerStatements.month.sendReady', { count: counts.readyToSend }) }}
        </button>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-3 rounded-lg border border-blue-200 bg-blue-50 px-4 py-3 text-sm text-blue-900">
      <ClockIcon class="h-5 w-5 flex-shrink-0 text-blue-600" aria-hidden="true" />
      <span class="min-w-0 flex-1">{{ t('ownerStatements.month.scheduleBanner') }}</span>
      <router-link :to="{ name: 'agency-configuration', query: { section: 'payouts' } }" class="font-semibold text-blue-700 hover:text-blue-900">
        {{ t('ownerStatements.month.changeSchedule') }}
      </router-link>
    </div>

    <p v-if="notice" class="rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800" role="status" data-testid="month-notice">{{ notice }}</p>
    <p v-if="actionError" class="rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert" data-testid="month-error">{{ actionError }}</p>

    <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
      <button
        v-for="c in countCards"
        :key="c.key"
        type="button"
        class="flex flex-col gap-1 rounded-lg border bg-white px-4 py-3 text-left"
        :class="statusFilter === c.filter ? 'border-primary-500 ring-1 ring-primary-500' : 'border-gray-200 hover:border-gray-300'"
        :aria-pressed="statusFilter === c.filter"
        :data-testid="`count-${c.key}`"
        @click="statusFilter = statusFilter === c.filter ? '' : c.filter"
      >
        <span class="text-xs uppercase tracking-wider text-gray-500">{{ c.label }}</span>
        <span class="text-2xl font-bold tabular-nums text-gray-900">{{ c.value }}</span>
      </button>
    </div>

    <div class="relative max-w-sm">
      <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" aria-hidden="true" />
      <label for="owner-statements-search" class="sr-only">{{ t('ownerStatements.month.searchPlaceholder') }}</label>
      <input
        id="owner-statements-search"
        v-model="search"
        type="search"
        class="w-full rounded-md border border-gray-300 py-2 pl-9 pr-3 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
        :placeholder="t('ownerStatements.month.searchPlaceholder')"
      />
    </div>

    <div v-if="loading" class="flex justify-center py-12">
      <div class="h-10 w-10 animate-spin rounded-full border-b-2 border-primary-600"></div>
    </div>
    <p v-else-if="loadError" class="rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">{{ loadError }}</p>
    <p v-else-if="rows.length === 0" class="py-12 text-center text-gray-500">{{ t('ownerStatements.month.empty') }}</p>
    <p v-else-if="visibleRows.length === 0" class="py-12 text-center text-gray-500">{{ t('ownerStatements.month.noMatches') }}</p>

    <div v-else class="card overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200 text-sm" data-testid="owner-statements-table">
        <thead class="bg-gray-50 text-left text-xs uppercase tracking-wider text-gray-500">
          <tr>
            <th scope="col" class="w-10 px-4 py-3">
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600"
                :checked="pageSelectable.length > 0 && pageSelectable.every((r) => selected.has(r.owner_id))"
                :disabled="pageSelectable.length === 0"
                :aria-label="t('ownerStatements.month.selectPage')"
                data-testid="select-page"
                @change="togglePage(($event.target as HTMLInputElement).checked)"
              />
            </th>
            <th scope="col" class="px-4 py-3 font-medium">{{ t('ownerStatements.month.table.owner') }}</th>
            <th scope="col" class="px-4 py-3 text-right font-medium">{{ t('ownerStatements.month.table.rentCollected') }}</th>
            <th scope="col" class="px-4 py-3 text-right font-medium">{{ t('ownerStatements.month.table.netDue') }}</th>
            <th scope="col" class="px-4 py-3 font-medium">{{ t('ownerStatements.month.table.status') }}</th>
            <th scope="col" class="px-4 py-3 text-right font-medium">{{ t('ownerStatements.month.table.actions') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="row in pageRows" :key="row.owner_id" :data-testid="`owner-row-${row.owner_id}`">
            <td class="px-4 py-3 align-top">
              <input
                v-if="!row.statement"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600"
                :checked="selected.has(row.owner_id)"
                :aria-label="t('ownerStatements.month.selectOwner', { name: row.owner_name })"
                :data-testid="`select-${row.owner_id}`"
                @change="toggle(row.owner_id)"
              />
            </td>
            <td class="px-4 py-3 align-top">
              <router-link :to="{ name: 'owners-detail', params: { id: row.owner_id }, query: { tab: 'statements' } }" class="font-medium text-gray-900 hover:text-primary-700">
                {{ withSalutation(row.salutation, row.owner_name, t) }}
              </router-link>
              <div v-if="row.owner_code"><CopyableCode :code="row.owner_code" /></div>
              <div class="text-gray-500">
                <span v-if="row.statement">{{ row.statement.statement_number }}</span>
                <span v-else>{{ t('ownerStatements.month.noStatementYet') }}</span>
                <span v-if="!row.has_email" class="ml-2 text-amber-700">· {{ t('ownerStatements.month.noEmail') }}</span>
              </div>
            </td>
            <td class="px-4 py-3 text-right align-top tabular-nums">
              <span v-if="row.statement">{{ money(row.statement.gross_rental_income) }}</span>
              <span v-else-if="estimates[row.owner_id]" class="text-gray-500" :title="t('ownerStatements.month.estimateHint')" :data-testid="`estimate-gross-${row.owner_id}`">{{ money(estimates[row.owner_id].gross_rental_income) }}</span>
              <span v-else class="text-gray-400">—</span>
            </td>
            <td class="px-4 py-3 text-right align-top font-semibold tabular-nums">
              <span v-if="row.statement">{{ money(row.statement.net_amount) }}</span>
              <span v-else-if="estimates[row.owner_id]" class="font-normal text-gray-500" :title="t('ownerStatements.month.estimateHint')">{{ money(estimates[row.owner_id].net_amount) }}</span>
              <span v-else class="font-normal text-gray-400">—</span>
            </td>
            <td class="px-4 py-3 align-top">
              <span class="inline-block rounded-full px-2.5 py-0.5 text-xs font-semibold" :class="statementBadgeClass(statusOf(row))">
                {{ statementStatusLabel(t, statusOf(row)) }}
              </span>
              <ul v-if="row.statement && row.statement.review_reasons.length" class="mt-1 space-y-0.5 text-xs text-amber-800">
                <li v-for="r in row.statement.review_reasons" :key="r.code">{{ reviewReasonLabel(t, r) }}</li>
              </ul>
            </td>
            <td class="whitespace-nowrap px-4 py-2 text-right align-top">
              <div class="inline-flex items-center gap-0.5">
                <template v-if="!row.statement">
                  <StatementIconAction :icon="EyeIcon" :label="t('ownerStatements.actions.preview')" :to="previewRoute(row.owner_id)" />
                  <StatementIconAction :icon="DocumentPlusIcon" :label="t('ownerStatements.actions.generate')" :disabled="busy !== ''" :data-testid="`generate-${row.owner_id}`" @click="generateOne(row)" />
                </template>
                <template v-else-if="statusOf(row) === 'pending_review' || statusOf(row) === 'draft' || statusOf(row) === 'reopened'">
                  <StatementIconAction :icon="PencilSquareIcon" :label="t('ownerStatements.actions.review')" :to="{ name: 'owner-statement-review', params: { id: row.owner_id, statement_id: row.statement.id } }" />
                  <StatementIconAction v-if="statusOf(row) === 'pending_review'" :icon="CheckCircleIcon" :label="t('ownerStatements.actions.approve')" :disabled="busy !== ''" :data-testid="`approve-${row.owner_id}`" @click="approve(row)" />
                  <StatementIconAction :icon="ArrowDownTrayIcon" :label="t('ownerStatements.actions.pdf')" @click="pdf(row)" />
                </template>
                <template v-else>
                  <StatementIconAction
                    :icon="PaperAirplaneIcon"
                    :label="statusOf(row) === 'sent' ? t('ownerStatements.actions.resend') : t('ownerStatements.actions.send')"
                    :disabled="busy !== '' || !row.has_email"
                    :data-testid="`send-${row.owner_id}`"
                    @click="sendOne(row)"
                  />
                  <StatementIconAction :icon="ArrowDownTrayIcon" :label="t('ownerStatements.actions.pdf')" @click="pdf(row)" />
                  <StatementIconAction
                    v-if="statusOf(row) === 'finalized'"
                    :icon="ArrowUturnLeftIcon"
                    :label="t('ownerStatements.actions.backToReview')"
                    :disabled="busy !== ''"
                    :data-testid="`back-to-review-${row.owner_id}`"
                    @click="backToReview(row)"
                  />
                  <StatementIconAction
                    v-else
                    :icon="ArrowPathRoundedSquareIcon"
                    :label="t('ownerStatements.actions.amend')"
                    :disabled="busy !== ''"
                    :data-testid="`amend-${row.owner_id}`"
                    @click="amend(row)"
                  />
                </template>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <StatementsPagination v-model:page="page" :page-size="PAGE_SIZE" :total="visibleRows.length" />
    </div>

    <AvisPreviewModal :visible="pdfVisible" :title="pdfTitle" :filename="pdfTitle" :loader="pdfLoader" :error-text="t('ownerStatements.preview.pdfFailed')" @close="pdfVisible = false" />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowDownTrayIcon,
  ArrowPathRoundedSquareIcon,
  ArrowUturnLeftIcon,
  CheckCircleIcon,
  ClockIcon,
  DocumentPlusIcon,
  EyeIcon,
  MagnifyingGlassIcon,
  PaperAirplaneIcon,
  PencilSquareIcon,
} from '@heroicons/vue/24/outline'
import StatementIconAction from './StatementIconAction.vue'
import CopyableCode from '@/components/common/CopyableCode.vue'
import AvisPreviewModal from '@/features/financial/components/AvisPreviewModal.vue'
import { requestChangeReason } from '@/composables/useChangeReason'
import StatementsPagination from './StatementsPagination.vue'
import {
  currentMonth,
  monthRange,
  ownerStatementsService,
  type OwnerMonthEstimate,
  type OwnerMonthRow,
  type StatementMoney,
} from '@/services/ownerStatementsService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { withSalutation } from '@/utils/salutation'
import {
  reviewReasonLabel,
  statementBadgeClass,
  statementErrorMessage,
  statementStatusLabel,
  type StatementDisplayStatus,
} from '@/features/owners/utils/ownerStatementLabels'

const { t } = useI18n()

const period = ref(currentMonth())
const rows = ref<OwnerMonthRow[]>([])
const loading = ref(false)
const loadError = ref('')
const actionError = ref('')
const notice = ref('')
const busy = ref<'' | 'generate' | 'send' | 'row'>('')
const search = ref('')
const statusFilter = ref<'' | 'none' | 'review' | 'ready' | 'sent'>('')

function statusOf(row: OwnerMonthRow): StatementDisplayStatus {
  return row.statement ? row.statement.status : 'none'
}

function bucket(row: OwnerMonthRow): 'none' | 'review' | 'ready' | 'sent' {
  const s = statusOf(row)
  if (s === 'none') return 'none'
  if (s === 'finalized') return 'ready'
  // Older statements: viewed and paid ones were delivered to the owner.
  if (s === 'sent' || s === 'viewed' || s === 'paid') return 'sent'
  return 'review'
}

const counts = computed(() => {
  const c = { notGenerated: 0, needsReview: 0, readyToSend: 0, sent: 0 }
  for (const r of rows.value) {
    const b = bucket(r)
    if (b === 'none') c.notGenerated++
    else if (b === 'review') c.needsReview++
    else if (b === 'ready') c.readyToSend++
    else c.sent++
  }
  return c
})

const countCards = computed(() => [
  { key: 'not-generated', filter: 'none' as const, label: t('ownerStatements.month.counts.notGenerated'), value: counts.value.notGenerated },
  { key: 'needs-review', filter: 'review' as const, label: t('ownerStatements.month.counts.needsReview'), value: counts.value.needsReview },
  { key: 'ready-to-send', filter: 'ready' as const, label: t('ownerStatements.month.counts.readyToSend'), value: counts.value.readyToSend },
  { key: 'sent', filter: 'sent' as const, label: t('ownerStatements.month.counts.sent'), value: counts.value.sent },
])

const visibleRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  return rows.value.filter((r) => {
    if (statusFilter.value && bucket(r) !== statusFilter.value) return false
    if (!q) return true
    return matchesSearch(r.owner_name, q) || matchesSearch(r.owner_code, q) || matchesSearch(r.statement?.statement_number, q)
  })
})

const PAGE_SIZE = 25
const page = ref(1)
const pageRows = computed(() => visibleRows.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))
// A new month, search or filter starts again at the first page.
watch([period, search, statusFilter], () => { page.value = 1 })

function money(m: StatementMoney): string {
  return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency)
}

function previewRoute(ownerId: string) {
  const range = monthRange(period.value)
  return { name: 'owner-statement-preview', params: { id: ownerId }, query: { start: range.start, end: range.end } }
}

async function load() {
  if (!/^\d{4}-\d{2}$/.test(period.value)) return
  loading.value = true
  loadError.value = ''
  try {
    rows.value = (await ownerStatementsService.month(period.value)).owners
  } catch {
    loadError.value = t('ownerStatements.month.loadError')
  } finally {
    loading.value = false
  }
}

async function run(kind: 'generate' | 'send' | 'row', fn: () => Promise<string | void>) {
  busy.value = kind
  actionError.value = ''
  notice.value = ''
  try {
    const message = await fn()
    if (message) notice.value = message
    await load()
  } catch (err) {
    actionError.value = statementErrorMessage(t, err)
  } finally {
    busy.value = ''
  }
}

function generateAll() {
  return run('generate', async () => {
    const r = await ownerStatementsService.generateMonth(period.value, [...selected.value])
    selected.value = new Set()
    let msg = t('ownerStatements.month.generated', {
      generated: r.generated, ready: r.ready_to_send, review: r.needs_review, skipped: r.skipped,
    })
    if (r.failed > 0) msg += ' ' + t('ownerStatements.month.generatedFailed', { failed: r.failed })
    return msg
  })
}

function sendReady() {
  return run('send', async () => {
    const r = await ownerStatementsService.sendReady(period.value)
    let msg = t('ownerStatements.month.sent', { sent: r.sent })
    if (r.no_email > 0) msg += ' ' + t('ownerStatements.month.sentNoEmail', { count: r.no_email })
    if (r.failed > 0) msg += ' ' + t('ownerStatements.month.sentFailed', { count: r.failed })
    return msg
  })
}

function generateOne(row: OwnerMonthRow) {
  return run('row', async () => {
    await ownerStatementsService.generateForOwner(row.owner_id, monthRange(period.value))
  })
}

function approve(row: OwnerMonthRow) {
  if (!row.statement) return
  const id = row.statement.id
  return run('row', () => ownerStatementsService.approve(row.owner_id, id))
}

// Correcting: a ready statement goes back to review; a sent one is amended
// (kept as sent, a corrected revision waits for review). Both ask for a reason.
async function backToReview(row: OwnerMonthRow) {
  if (!row.statement) return
  const { id, statement_number: number } = row.statement
  const reason = await requestChangeReason({
    title: t('ownerStatements.backToReview.title'),
    summary: t('ownerStatements.backToReview.summary', { number }),
    confirmLabel: t('ownerStatements.backToReview.confirm'),
  })
  if (!reason) return
  return run('row', async () => {
    await ownerStatementsService.returnToReview(row.owner_id, id, reason)
    return t('ownerStatements.backToReview.done')
  })
}

async function amend(row: OwnerMonthRow) {
  if (!row.statement) return
  const { id, statement_number: number } = row.statement
  const reason = await requestChangeReason({
    title: t('ownerStatements.amend.title'),
    summary: t('ownerStatements.amend.summary', { number }),
    confirmLabel: t('ownerStatements.amend.confirm'),
  })
  if (!reason) return
  return run('row', async () => {
    await ownerStatementsService.amend(row.owner_id, id, reason)
    return t('ownerStatements.amend.done')
  })
}

function sendOne(row: OwnerMonthRow) {
  if (!row.statement) return
  const id = row.statement.id
  return run('row', () => ownerStatementsService.send(row.owner_id, id))
}

// Saved statement PDF: shown in place, with Download (as for renter statements).
const pdfVisible = ref(false)
const pdfTitle = ref('')
const pdfLoader = ref<(() => Promise<Blob>) | null>(null)
function pdf(row: OwnerMonthRow) {
  if (!row.statement) return
  const { owner_id: ownerId } = row
  const { id, statement_number: number } = row.statement
  pdfTitle.value = number
  pdfLoader.value = () => ownerStatementsService.pdf(ownerId, id)
  pdfVisible.value = true
}

// Selection: owners without a statement, to generate for some of them only.
const selected = ref<Set<string>>(new Set())
const pageSelectable = computed(() => pageRows.value.filter((r) => !r.statement))
function toggle(ownerId: string) {
  const next = new Set(selected.value)
  if (next.has(ownerId)) next.delete(ownerId)
  else next.add(ownerId)
  selected.value = next
}
function togglePage(on: boolean) {
  const next = new Set(selected.value)
  for (const r of pageSelectable.value) {
    if (on) next.add(r.owner_id)
    else next.delete(r.owner_id)
  }
  selected.value = next
}

// Figures for owners without a statement: computed for the page on screen.
const estimates = ref<Record<string, OwnerMonthEstimate>>({})
let estimateToken = 0
async function loadEstimates() {
  const ids = pageSelectable.value.map((r) => r.owner_id).filter((id) => !estimates.value[id])
  if (ids.length === 0) return
  const token = ++estimateToken
  const forPeriod = period.value
  try {
    const got = await ownerStatementsService.estimates(forPeriod, ids)
    if (token === estimateToken && forPeriod === period.value) {
      estimates.value = { ...estimates.value, ...got }
    }
  } catch {
    // Figures stay "—"; the preview still computes them.
  }
}
watch(pageRows, loadEstimates)
watch(period, () => { estimates.value = {}; selected.value = new Set() })

watch(period, load)
onMounted(load)
</script>
