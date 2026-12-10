<!--
  RentNoticeCard — the official rent notice (avis d'échéance) issued for an
  invoice's period: its number, and the agency's actions on it: open the PDF,
  download it, tell the renter it is ready (email with a link to their portal),
  and render it again after a template or document settings change (it keeps
  its number). Renders nothing when the invoice has no notice (e.g. a one-off
  invoice). API: GET /rent-notices?invoice_id=, PATCH /rent-notices/:id.
-->
<template>
  <section v-if="notice" class="bg-white rounded-lg border p-6 mb-6" data-testid="rent-notice-card">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div class="flex items-start gap-3 min-w-0">
        <span class="w-9 h-9 rounded-lg bg-primary-50 text-primary-600 flex items-center justify-center flex-shrink-0">
          <DocumentTextIcon class="w-5 h-5" aria-hidden="true" />
        </span>
        <div class="min-w-0">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('invoices.notice.title') }}</h2>
          <p class="text-sm text-gray-600" data-testid="rent-notice-number">
            {{ notice.statement_number }}<template v-if="period"> · {{ period }}</template>
          </p>
          <p v-if="preparing" class="mt-0.5 inline-flex items-center gap-1.5 text-xs text-primary-700" role="status"
            data-testid="rent-notice-preparing">
            <ArrowPathIcon class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
            {{ t('documents.rendering.preparing') }}
          </p>
          <p v-else class="mt-0.5 text-xs text-gray-500">
            {{ notice.has_pdf ? t('invoices.notice.ready') : t('invoices.notice.notGenerated') }}
          </p>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="btn-outline inline-flex items-center gap-1.5" data-testid="rent-notice-open"
          :disabled="busy !== ''" @click="open">
          <EyeIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('invoices.notice.open') }}
        </button>
        <button type="button" class="btn-outline inline-flex items-center gap-1.5" data-testid="rent-notice-download"
          :disabled="busy !== ''" @click="download">
          <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('invoices.notice.download') }}
        </button>
        <PermissionGuard requires-permission="financial:update">
          <button type="button" class="btn-outline inline-flex items-center gap-1.5" data-testid="rent-notice-send"
            :disabled="busy !== '' || !notice.can_send" :title="notice.can_send ? '' : t('invoices.notice.noEmail')"
            @click="confirming = 'send'">
            <PaperAirplaneIcon class="h-4 w-4" aria-hidden="true" />
            {{ t('invoices.notice.send') }}
          </button>
        </PermissionGuard>
        <PermissionGuard requires-permission="financial:update">
          <button type="button" class="btn-outline inline-flex items-center gap-1.5" data-testid="rent-notice-regenerate"
            :disabled="busy !== '' || preparing" @click="confirming = 'regenerate'">
            <ArrowPathIcon class="h-4 w-4" :class="busy === 'regenerate' ? 'animate-spin' : ''" aria-hidden="true" />
            {{ t('invoices.notice.regenerate') }}
          </button>
        </PermissionGuard>
      </div>
    </div>

    <p v-if="!notice.can_send" class="mt-3 text-xs text-gray-500">{{ t('invoices.notice.noEmail') }}</p>

    <!-- Inline confirmation -->
    <div v-if="confirming" class="mt-4 rounded-md border border-gray-200 bg-gray-50 px-4 py-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
      data-testid="rent-notice-confirm">
      <p class="text-sm text-gray-700">
        {{ confirming === 'send'
          ? t('invoices.notice.sendConfirm', { email: notice.recipient_email || '' })
          : t('invoices.notice.regenerateConfirm') }}
      </p>
      <div class="flex gap-2 flex-shrink-0">
        <button type="button" class="btn-outline" @click="confirming = ''">{{ t('common.cancel') }}</button>
        <button type="button" class="btn-primary" data-testid="rent-notice-confirm-yes" @click="confirm">
          {{ confirming === 'send' ? t('invoices.notice.send') : t('invoices.notice.regenerate') }}
        </button>
      </div>
    </div>

    <p v-if="message" class="mt-3 text-sm text-green-700" data-testid="rent-notice-message">{{ message }}</p>
    <p v-if="errorText" class="mt-3 text-sm text-red-700" data-testid="rent-notice-error">{{ errorText }}</p>

    <!-- Version history: each render of the notice -->
    <div v-if="notice.document_id" class="mt-4 border-t border-gray-100 pt-3">
      <button type="button" class="text-xs font-medium text-primary-700 hover:text-primary-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 rounded"
        :aria-expanded="showHistory" data-testid="rent-notice-history-toggle" @click="toggleHistory">
        {{ showHistory ? t('documents.rendering.history.hide') : t('documents.rendering.history.show') }}
      </button>
      <p v-if="showHistory && historyError" class="mt-2 text-xs text-red-700">{{ historyError }}</p>
      <ol v-if="showHistory && revisions.length" class="mt-2 divide-y divide-gray-100" data-testid="rent-notice-history">
        <li v-for="(rev, i) in revisions" :key="rev.revision" class="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 py-1.5 text-xs">
          <span class="font-medium text-gray-900 tabular-nums">{{ t('documents.rendering.history.version', { n: rev.revision }) }}</span>
          <span v-if="i === 0 && rev.status === 'ready'" class="rounded bg-green-50 px-1.5 py-0.5 text-green-700">
            {{ t('documents.rendering.history.current') }}
          </span>
          <span v-else-if="rev.status !== 'ready'" class="rounded px-1.5 py-0.5"
            :class="rev.status === 'failed' ? 'bg-red-50 text-red-700' : 'bg-primary-50 text-primary-700'">
            {{ t(`documents.rendering.history.status.${rev.status}`) }}
          </span>
          <span class="text-gray-600">{{ t(`documents.rendering.history.reason.${rev.reason}`) }}</span>
          <span class="text-gray-500 tabular-nums">{{ formatDateTime(rev.created_at, String(locale)) }}</span>
          <span v-if="rev.status === 'failed' && rev.failure_code" class="basis-full text-red-700">
            {{ renderFailureMessage(rev.failure_code) }}
          </span>
        </li>
      </ol>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowDownTrayIcon,
  ArrowPathIcon,
  DocumentTextIcon,
  EyeIcon,
  PaperAirplaneIcon,
} from '@heroicons/vue/24/outline'
import { financialApi, type RenterStatementDTO } from '@/services/financialApi'
import {
  DocumentRenderFailedError,
  DocumentStillPreparingError,
  listDocumentRevisions,
  renderFailureMessage,
  waitForDocumentReady,
  type DocumentRevision,
} from '@/services/documentRender'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { formatDateTime, formatMonthYear } from '@/utils/date'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'

const props = defineProps<{ invoiceId: string }>()
const emit = defineEmits<{ (e: 'open-pdf', pdf: Blob): void }>()

const { t, locale } = useI18n()
const notice = ref<RenterStatementDTO | null>(null)
const busy = ref<'' | 'open' | 'download' | 'send' | 'regenerate'>('')
const confirming = ref<'' | 'send' | 'regenerate'>('')
const message = ref('')
const errorText = ref('')
const preparing = ref(false)
const showHistory = ref(false)
const revisions = ref<DocumentRevision[]>([])
const historyError = ref('')

async function loadHistory(): Promise<void> {
  if (!notice.value?.document_id) return
  historyError.value = ''
  try {
    revisions.value = await listDocumentRevisions(notice.value.document_id)
  } catch {
    historyError.value = t('documents.rendering.history.loadFailed')
  }
}

function toggleHistory(): void {
  showHistory.value = !showHistory.value
  if (showHistory.value) void loadHistory()
}

/** Waits for a new PDF of the notice that is still being prepared. */
async function awaitNewPdf(documentId: string): Promise<void> {
  preparing.value = true
  try {
    await waitForDocumentReady({ documentId, documentNumber: notice.value?.statement_number })
    feedback(t('invoices.notice.regenerated'))
  } catch (err) {
    if (err instanceof DocumentStillPreparingError) feedback(t('documents.rendering.stillPreparing'))
    else if (err instanceof DocumentRenderFailedError) feedback('', renderFailureMessage(err.code))
    else feedback('', t('invoices.notice.regenerateFailed'))
  } finally {
    preparing.value = false
    if (showHistory.value) void loadHistory()
  }
}

const period = computed(() =>
  notice.value?.period_start ? formatMonthYear(notice.value.period_start, { locale: String(locale.value) }) : ''
)

async function load(): Promise<void> {
  try {
    notice.value = await financialApi.getRentNoticeForInvoice(props.invoiceId)
  } catch {
    notice.value = null
  }
}

function feedback(ok: string, err = ''): void {
  message.value = ok
  errorText.value = err
}

/** How long opening a notice waits for its first PDF, and how often it looks. */
const FIRST_PDF_WAIT_MS = 60_000
const FIRST_PDF_POLL_MS = 3_000

class StillPreparing extends Error {}

/**
 * Waits for the notice's first PDF, prepared by a background job: reads the
 * notice until it has its PDF. Throws StillPreparing after FIRST_PDF_WAIT_MS.
 */
async function awaitFirstPdf(): Promise<void> {
  preparing.value = true
  try {
    const deadline = Date.now() + FIRST_PDF_WAIT_MS
    while (Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, FIRST_PDF_POLL_MS))
      const current = await financialApi.getRentNoticeForInvoice(props.invoiceId)
      if (current?.has_pdf) {
        notice.value = { ...current, can_send: notice.value?.can_send ?? current.can_send, recipient_email: notice.value?.recipient_email ?? current.recipient_email }
        return
      }
    }
    throw new StillPreparing()
  } finally {
    preparing.value = false
  }
}

async function pdf(): Promise<Blob> {
  if (notice.value && !notice.value.has_pdf) {
    // The first PDF renders as a job: ask for it, then wait if it needs more
    // than a moment.
    const generated = await financialApi.generateRenterStatement(notice.value.id)
    if (generated.pdf_status === 'rendering') await awaitFirstPdf()
  }
  const blob = await financialApi.getRenterStatementDocumentBlob(notice.value!.id)
  if (notice.value && !notice.value.has_pdf) notice.value = { ...notice.value, has_pdf: true }
  return blob
}

/** The message for a notice PDF that couldn't be opened. */
function openError(err: unknown): string {
  if (err instanceof StillPreparing) return t('documents.rendering.stillPreparing')
  return apiErrorMessage(err, t, 'invoices.notice.openFailed')
}

async function open(): Promise<void> {
  busy.value = 'open'
  feedback('')
  try {
    emit('open-pdf', await pdf())
  } catch (err) {
    if (err instanceof StillPreparing) feedback(openError(err))
    else feedback('', openError(err))
  } finally {
    busy.value = ''
  }
}

async function download(): Promise<void> {
  busy.value = 'download'
  feedback('')
  try {
    const url = URL.createObjectURL(await pdf())
    const a = document.createElement('a')
    a.href = url
    a.download = `${notice.value!.statement_number}.pdf`
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err) {
    if (err instanceof StillPreparing) feedback(openError(err))
    else feedback('', openError(err))
  } finally {
    busy.value = ''
  }
}

async function confirm(): Promise<void> {
  const action = confirming.value
  confirming.value = ''
  if (!action || !notice.value) return
  busy.value = action
  feedback('')
  try {
    if (action === 'send') {
      notice.value = await financialApi.sendRenterStatement(notice.value.id)
      feedback(t('invoices.notice.sent', { email: notice.value.recipient_email || '' }))
    } else {
      const prev = notice.value
      const updated = await financialApi.regenerateRenterStatement(prev.id)
      // The response doesn't resolve the renter's contact; keep what we had.
      notice.value = { ...updated, can_send: prev.can_send, recipient_email: prev.recipient_email }
      if (updated.pdf_status === 'rendering' && updated.document_id) {
        busy.value = ''
        await awaitNewPdf(updated.document_id)
      } else {
        feedback(t('invoices.notice.regenerated'))
        if (showHistory.value) void loadHistory()
      }
    }
  } catch (err: any) {
    if (action === 'send') {
      feedback('', err?.code === 'RENTER_NO_EMAIL' ? t('invoices.notice.noEmail') : apiErrorMessage(err, t, 'invoices.notice.sendFailed'))
    } else {
      feedback('', apiErrorMessage(err, t, 'invoices.notice.regenerateFailed'))
    }
  } finally {
    busy.value = ''
  }
}

onMounted(load)
watch(() => props.invoiceId, () => {
  showHistory.value = false
  revisions.value = []
  void load()
})
</script>
