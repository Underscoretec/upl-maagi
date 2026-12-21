<!--
  OwnerStatementsTab — the Statements tab on owner details: preview any period
  (print, download, email, or save as the month's statement) and the owner's
  saved statements with their next action.
-->
<template>
  <div class="space-y-6" data-testid="owner-statements-tab">
    <section class="card p-6">
      <h2 class="text-lg font-semibold text-gray-900">{{ t('ownerStatements.tab.previewTitle') }}</h2>
      <p class="mb-4 mt-1 text-sm text-gray-600">{{ t('ownerStatements.tab.previewHint') }}</p>
      <OwnerStatementPreview :key="period || 'current'" :owner-id="ownerId" :initial-start="periodBounds?.start" :initial-end="periodBounds?.end" @saved="load" />
    </section>

    <section class="card overflow-x-auto">
      <div class="px-6 py-4">
        <h2 class="text-lg font-semibold text-gray-900">{{ t('ownerStatements.tab.savedTitle') }}</h2>
      </div>
      <p v-if="actionError" class="mx-6 mb-4 rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">{{ actionError }}</p>
      <div v-if="loading" class="flex justify-center py-8">
        <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div>
      </div>
      <p v-else-if="loadError" class="px-6 pb-6 text-sm text-red-700" role="alert">{{ loadError }}</p>
      <p v-else-if="statements.length === 0" class="px-6 pb-6 text-sm text-gray-500" data-testid="saved-statements-empty">{{ t('ownerStatements.tab.savedEmpty') }}</p>
      <table v-else class="min-w-full divide-y divide-gray-200 text-sm" data-testid="saved-statements-table">
        <thead class="bg-gray-50 text-left text-xs uppercase tracking-wider text-gray-500">
          <tr>
            <th scope="col" class="px-6 py-3 font-medium">{{ t('ownerStatements.tab.number') }}</th>
            <th scope="col" class="px-6 py-3 font-medium">{{ t('ownerStatements.tab.period') }}</th>
            <th scope="col" class="px-6 py-3 text-right font-medium">{{ t('ownerStatements.tab.netDue') }}</th>
            <th scope="col" class="px-6 py-3 font-medium">{{ t('ownerStatements.tab.status') }}</th>
            <th scope="col" class="px-6 py-3 text-right font-medium">{{ t('ownerStatements.tab.actions') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="s in statements" :key="s.id">
            <td class="px-6 py-3 font-medium text-gray-900">{{ s.statement_number }}</td>
            <td class="px-6 py-3 text-gray-700">{{ periodLabel(s) }}</td>
            <td class="px-6 py-3 text-right tabular-nums">{{ money(s.net_amount) }}</td>
            <td class="px-6 py-3">
              <span class="inline-block rounded-full px-2.5 py-0.5 text-xs font-semibold" :class="statementBadgeClass(s.status)">{{ statementStatusLabel(t, s.status) }}</span>
              <ul v-if="s.metadata?.review_reasons?.length && s.status === 'pending_review'" class="mt-1 space-y-0.5 text-xs text-amber-800">
                <li v-for="r in s.metadata.review_reasons" :key="r.code">{{ reviewReasonLabel(t, r) }}</li>
              </ul>
            </td>
            <td class="whitespace-nowrap px-6 py-2 text-right">
              <div class="inline-flex items-center gap-0.5">
                <template v-if="['draft', 'pending_review', 'reopened'].includes(s.status)">
                  <StatementIconAction :icon="PencilSquareIcon" :label="t('ownerStatements.actions.review')" :to="{ name: 'owner-statement-review', params: { id: ownerId, statement_id: s.id } }" />
                  <StatementIconAction v-if="s.status === 'pending_review'" :icon="CheckCircleIcon" :label="t('ownerStatements.actions.approve')" :disabled="busy" @click="act(() => ownerStatementsService.approve(ownerId, s.id))" />
                </template>
                <StatementIconAction
                  v-else-if="s.status === 'finalized' || s.status === 'sent'"
                  :icon="PaperAirplaneIcon"
                  :label="s.status === 'sent' ? t('ownerStatements.actions.resend') : t('ownerStatements.actions.send')"
                  :disabled="busy"
                  @click="act(() => ownerStatementsService.send(ownerId, s.id))"
                />
                <StatementIconAction :icon="ArrowDownTrayIcon" :label="t('ownerStatements.actions.pdf')" @click="pdf(s)" />
                <StatementIconAction
                  v-if="s.status === 'finalized'"
                  :icon="ArrowUturnLeftIcon"
                  :label="t('ownerStatements.actions.backToReview')"
                  :disabled="busy"
                  @click="correct(s, 'back')"
                />
                <StatementIconAction
                  v-else-if="s.status === 'sent'"
                  :icon="ArrowPathRoundedSquareIcon"
                  :label="t('ownerStatements.actions.amend')"
                  :disabled="busy"
                  @click="correct(s, 'amend')"
                />
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </section>

    <AvisPreviewModal :visible="pdfVisible" :title="pdfTitle" :filename="pdfTitle" :loader="pdfLoader" :error-text="t('ownerStatements.preview.pdfFailed')" @close="pdfVisible = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowDownTrayIcon,
  ArrowPathRoundedSquareIcon,
  ArrowUturnLeftIcon,
  CheckCircleIcon,
  PaperAirplaneIcon,
  PencilSquareIcon,
} from '@heroicons/vue/24/outline'
import { requestChangeReason } from '@/composables/useChangeReason'
import OwnerStatementPreview from '@/features/owners/components/statements/OwnerStatementPreview.vue'
import StatementIconAction from '@/features/owners/components/statements/StatementIconAction.vue'
import AvisPreviewModal from '@/features/financial/components/AvisPreviewModal.vue'
import { ownerStatementsService, type OwnerStatementRecord, type StatementMoney } from '@/services/ownerStatementsService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate, formatMonthYear } from '@/utils/date'
import {
  reviewReasonLabel,
  statementBadgeClass,
  statementErrorMessage,
  statementStatusLabel,
} from '@/features/owners/utils/ownerStatementLabels'

const props = defineProps<{ ownerId: string; /** Optional month (YYYY-MM) the preview opens on; defaults to the current month. */ period?: string | null }>()
const { t } = useI18n()

const periodBounds = computed(() => {
  const m = /^(\d{4})-(\d{2})$/.exec(props.period ?? '')
  if (!m) return undefined
  const last = new Date(Number(m[1]), Number(m[2]), 0).getDate()
  return { start: `${m[1]}-${m[2]}-01`, end: `${m[1]}-${m[2]}-${String(last).padStart(2, '0')}` }
})

const statements = ref<OwnerStatementRecord[]>([])
const loading = ref(false)
const loadError = ref('')
const actionError = ref('')
const busy = ref(false)

function money(m: StatementMoney | undefined): string {
  return m ? formatMoney(fromMinorUnits(m.amount, m.currency), m.currency) : '—'
}

function periodLabel(s: OwnerStatementRecord): string {
  const start = new Date(s.period.start_date)
  const end = new Date(s.period.end_date)
  if (start.getUTCDate() === 1 && end.getUTCMonth() === start.getUTCMonth()) {
    return formatMonthYear(s.period.start_date)
  }
  return `${formatCalendarDate(s.period.start_date)} – ${formatCalendarDate(s.period.end_date)}`
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    statements.value = await ownerStatementsService.listForOwner(props.ownerId)
  } catch {
    loadError.value = t('ownerStatements.tab.loadError')
  } finally {
    loading.value = false
  }
}

async function act(fn: () => Promise<void>) {
  busy.value = true
  actionError.value = ''
  try {
    await fn()
    await load()
  } catch (err) {
    actionError.value = statementErrorMessage(t, err)
  } finally {
    busy.value = false
  }
}

// Correcting: a ready statement goes back to review; a sent one is amended
// (kept as sent, a corrected revision waits for review). Both ask for a reason.
async function correct(s: OwnerStatementRecord, kind: 'back' | 'amend') {
  const key = kind === 'back' ? 'backToReview' : 'amend'
  const reason = await requestChangeReason({
    title: t(`ownerStatements.${key}.title`),
    summary: t(`ownerStatements.${key}.summary`, { number: s.statement_number }),
    confirmLabel: t(`ownerStatements.${key}.confirm`),
  })
  if (!reason) return
  await act(() => kind === 'back'
    ? ownerStatementsService.returnToReview(props.ownerId, s.id, reason)
    : ownerStatementsService.amend(props.ownerId, s.id, reason))
}

// Saved statement PDF: shown in place, with Download (as for renter statements).
const pdfVisible = ref(false)
const pdfTitle = ref('')
const pdfLoader = ref<(() => Promise<Blob>) | null>(null)
function pdf(s: OwnerStatementRecord) {
  const id = s.id
  pdfTitle.value = s.statement_number
  pdfLoader.value = () => ownerStatementsService.pdf(props.ownerId, id)
  pdfVisible.value = true
}

watch(() => props.ownerId, load)
onMounted(load)
</script>
