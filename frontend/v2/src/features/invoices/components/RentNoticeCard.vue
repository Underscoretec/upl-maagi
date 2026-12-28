<script setup lang="ts">
import { computed, ref } from 'vue'
import { Download, Eye, FileText, RefreshCw, Send } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api/errors'
import { downloadBlob } from '@/lib/download'
import { formatDateTime, formatMonth } from '@/lib/format'
import {
  getRentNotice,
  invoiceErrorKey,
  invoiceKeys,
  listRevisions,
  rentNoticeAction,
  rentNoticePdf,
} from '../api'
import type { RentNotice } from '../types'
import NoticePdfDialog from './NoticePdfDialog.vue'

/**
 * The rent notice (avis d'échéance) issued for the invoice's period (old app:
 * RentNoticeCard): its number, open or download its PDF, tell the renter it is
 * ready (an email pointing to their portal) and render it again after a
 * template change (it keeps its number), with each render listed. Nothing
 * shows when the invoice has no notice (a one-off invoice). Results are told
 * by toast.
 */
const props = defineProps<{ invoiceId: string; canManage: boolean }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const OUTCOME = { testId: 'notice-outcome' }

const query = useQuery({
  queryKey: computed(() => invoiceKeys.notice(props.invoiceId)),
  queryFn: ({ signal }) => getRentNotice(props.invoiceId, signal),
  retry: false,
})
const notice = computed(() => (query.isError.value ? null : (query.data.value ?? null)))
const period = computed(() =>
  notice.value?.period_start
    ? formatMonth(notice.value.period_start.slice(0, 7), locale.value)
    : '',
)

/** Keeps the notice shown in step with what an action answered. */
function remember(next: RentNotice) {
  const before = notice.value
  // An action's answer doesn't resolve the renter's contact: keep what we had.
  queryClient.setQueryData(invoiceKeys.notice(props.invoiceId), {
    ...next,
    can_send: before?.can_send ?? next.can_send,
    recipient_email: before?.recipient_email ?? next.recipient_email,
  })
}

/* ---------------- waiting for a PDF being prepared ---------------- */

/** How long the card waits for a PDF being rendered, and how often it looks. */
const WAIT_MS = 60_000
const POLL_MS = 3_000
class StillPreparing extends Error {}
class RenderFailed extends Error {}

const preparing = ref(false)
const sleep = (ms: number, signal?: AbortSignal) =>
  new Promise<void>((resolve, reject) => {
    const timer = setTimeout(resolve, ms)
    signal?.addEventListener('abort', () => {
      clearTimeout(timer)
      reject(new DOMException('Aborted', 'AbortError'))
    })
  })

/** Asks for the notice's first PDF when it has none, then waits until it is there. */
async function ensurePdf(signal?: AbortSignal) {
  const current = notice.value
  if (!current || current.has_pdf) return
  const generated = await rentNoticeAction(current.id, 'generate')
  remember(generated)
  if (generated.has_pdf && generated.pdf_status !== 'rendering') return
  preparing.value = true
  try {
    const deadline = Date.now() + WAIT_MS
    while (Date.now() < deadline) {
      await sleep(POLL_MS, signal)
      const latest = await getRentNotice(props.invoiceId, signal)
      if (latest?.has_pdf) return remember(latest)
    }
    throw new StillPreparing()
  } finally {
    preparing.value = false
  }
}

/** The notice's PDF, rendered first when it has none. */
async function loadPdf(signal: AbortSignal) {
  await ensurePdf(signal)
  return rentNoticePdf(notice.value!.id, signal)
}

/** Waits until the newest render of the document is done. */
async function awaitRender(documentId: string) {
  preparing.value = true
  try {
    const deadline = Date.now() + WAIT_MS
    while (Date.now() < deadline) {
      await sleep(POLL_MS)
      const [latest] = await listRevisions(documentId)
      if (latest?.status === 'ready') return
      if (latest?.status === 'failed') throw new RenderFailed()
    }
    throw new StillPreparing()
  } finally {
    preparing.value = false
    void queryClient.invalidateQueries({ queryKey: invoiceKeys.revisions(documentId) })
  }
}

/* ---------------- actions ---------------- */

const busy = ref<'' | 'download' | 'send' | 'regenerate'>('')
const showPdf = ref(false)
const confirming = ref<'' | 'send' | 'regenerate'>('')
/** The action asked for: kept when the confirmation closes, which can come before its click. */
const asked = ref<'send' | 'regenerate'>('send')
function ask(action: 'send' | 'regenerate') {
  asked.value = action
  confirming.value = action
}

function pdfError(error: unknown) {
  if (error instanceof StillPreparing)
    return toast.warning(t('invoices.notice.stillPreparing'), OUTCOME)
  toast.error(t(invoiceErrorKey(error, te, 'invoices.notice.openFailed')), OUTCOME)
}

async function download() {
  if (!notice.value) return
  busy.value = 'download'
  try {
    const blob = await loadPdf(new AbortController().signal)
    downloadBlob(
      new Blob([blob], { type: 'application/pdf' }),
      `${notice.value.statement_number}.pdf`,
    )
  } catch (error) {
    pdfError(error)
  } finally {
    busy.value = ''
  }
}

async function confirm() {
  const action = asked.value
  confirming.value = ''
  const current = notice.value
  if (!action || !current) return
  busy.value = action
  try {
    if (action === 'send') {
      remember(await rentNoticeAction(current.id, 'send'))
      toast.success(t('invoices.notice.sent', { email: current.recipient_email ?? '' }), OUTCOME)
      return
    }
    const updated = await rentNoticeAction(current.id, 'regenerate')
    remember(updated)
    busy.value = ''
    if (updated.pdf_status === 'rendering' && updated.document_id) {
      await awaitRender(updated.document_id)
    }
    toast.success(t('invoices.notice.regenerated'), OUTCOME)
  } catch (error) {
    if (error instanceof StillPreparing) toast.warning(t('invoices.notice.stillPreparing'), OUTCOME)
    else if (error instanceof RenderFailed) toast.error(t('invoices.notice.renderFailed'), OUTCOME)
    else if (action === 'send' && isApiError(error) && error.code === 'RENTER_NO_EMAIL')
      toast.error(t('invoices.notice.noEmail'), OUTCOME)
    else
      toast.error(
        t(
          invoiceErrorKey(
            error,
            te,
            action === 'send' ? 'invoices.notice.sendFailed' : 'invoices.notice.regenerateFailed',
          ),
        ),
        OUTCOME,
      )
  } finally {
    busy.value = ''
  }
}

/* ---------------- each render ---------------- */

const showHistory = ref(false)
const history = useQuery({
  queryKey: computed(() => invoiceKeys.revisions(notice.value?.document_id ?? '')),
  queryFn: ({ signal }) => listRevisions(notice.value!.document_id!, signal),
  enabled: computed(() => showHistory.value && !!notice.value?.document_id),
})
function revisionReason(reason: string) {
  const key = `invoices.notice.history.reasons.${reason}`
  return te(key) ? t(key) : reason
}
</script>

<template>
  <Card v-if="notice" class="gap-0 py-0" data-testid="rent-notice-card">
    <CardContent class="grid gap-4 p-5">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div class="flex min-w-0 items-start gap-3">
          <span
            class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary"
          >
            <FileText class="size-5" aria-hidden="true" />
          </span>
          <div class="min-w-0">
            <h2 class="text-sm font-semibold">{{ t('invoices.notice.title') }}</h2>
            <p class="text-sm text-muted-foreground" data-testid="rent-notice-number">
              {{ notice.statement_number }}<template v-if="period"> · {{ period }}</template>
            </p>
            <p
              v-if="preparing"
              class="mt-0.5 flex items-center gap-1.5 text-xs text-primary"
              role="status"
              data-testid="rent-notice-preparing"
            >
              <Spinner class="size-3.5" />
              {{ t('invoices.notice.preparing') }}
            </p>
            <p v-else class="mt-0.5 text-xs text-muted-foreground">
              {{ notice.has_pdf ? t('invoices.notice.ready') : t('invoices.notice.notGenerated') }}
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            shape="pill"
            :disabled="busy !== ''"
            data-testid="rent-notice-open"
            @click="showPdf = true"
          >
            <Eye />
            {{ t('invoices.notice.open') }}
          </Button>
          <Button
            variant="outline"
            shape="pill"
            :disabled="busy !== ''"
            data-testid="rent-notice-download"
            @click="download"
          >
            <Spinner v-if="busy === 'download'" />
            <Download v-else />
            {{ t('invoices.notice.download') }}
          </Button>
          <template v-if="canManage">
            <Button
              variant="outline"
              shape="pill"
              :disabled="busy !== '' || !notice.can_send"
              :title="notice.can_send ? undefined : t('invoices.notice.noEmail')"
              data-testid="rent-notice-send"
              @click="ask('send')"
            >
              <Spinner v-if="busy === 'send'" />
              <Send v-else />
              {{ t('invoices.notice.send') }}
            </Button>
            <Button
              variant="outline"
              shape="pill"
              :disabled="busy !== '' || preparing"
              data-testid="rent-notice-regenerate"
              @click="ask('regenerate')"
            >
              <Spinner v-if="busy === 'regenerate'" />
              <RefreshCw v-else />
              {{ t('invoices.notice.regenerate') }}
            </Button>
          </template>
        </div>
      </div>

      <p
        v-if="canManage && !notice.can_send"
        class="text-xs text-muted-foreground"
        data-testid="rent-notice-no-email"
      >
        {{ t('invoices.notice.noEmail') }}
      </p>

      <div v-if="notice.document_id" class="border-t pt-3">
        <Button
          variant="link"
          size="sm"
          class="h-auto p-0 text-xs"
          :aria-expanded="showHistory"
          data-testid="rent-notice-history-toggle"
          @click="showHistory = !showHistory"
        >
          {{ showHistory ? t('invoices.notice.history.hide') : t('invoices.notice.history.show') }}
        </Button>
        <template v-if="showHistory">
          <p v-if="history.isError.value" class="mt-2 text-xs text-destructive">
            {{ t('invoices.notice.history.failed') }}
          </p>
          <ol v-else class="mt-2 divide-y" data-testid="rent-notice-history">
            <li
              v-for="(rev, i) in history.data.value ?? []"
              :key="rev.revision"
              class="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 py-1.5 text-xs"
            >
              <span class="font-medium tabular-nums">
                {{ t('invoices.notice.history.version', { n: rev.revision }) }}
              </span>
              <Badge v-if="i === 0 && rev.status === 'ready'" variant="success">
                {{ t('invoices.notice.history.current') }}
              </Badge>
              <Badge
                v-else-if="rev.status !== 'ready'"
                :variant="rev.status === 'failed' ? 'destructive' : 'info'"
              >
                {{ t(`invoices.notice.history.status.${rev.status}`) }}
              </Badge>
              <span class="text-muted-foreground">{{ revisionReason(rev.reason) }}</span>
              <span class="text-muted-foreground tabular-nums">
                {{ formatDateTime(rev.created_at, locale) }}
              </span>
            </li>
          </ol>
        </template>
      </div>
    </CardContent>

    <NoticePdfDialog
      v-if="showPdf"
      v-model:open="showPdf"
      :number="notice.statement_number"
      :period="period"
      :load="loadPdf"
    />

    <AlertDialog
      :open="confirming !== ''"
      @update:open="(value) => (value ? null : (confirming = ''))"
    >
      <AlertDialogContent data-testid="rent-notice-confirm">
        <AlertDialogHeader>
          <AlertDialogTitle>
            {{
              asked === 'send'
                ? t('invoices.notice.sendTitle')
                : t('invoices.notice.regenerateTitle')
            }}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {{
              asked === 'send'
                ? t('invoices.notice.sendConfirm', { email: notice.recipient_email ?? '' })
                : t('invoices.notice.regenerateConfirm')
            }}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel class="rounded-full">{{ t('common.cancel') }}</AlertDialogCancel>
          <AlertDialogAction
            class="rounded-full"
            data-testid="rent-notice-confirm-yes"
            @click="confirm"
          >
            {{ asked === 'send' ? t('invoices.notice.send') : t('invoices.notice.regenerate') }}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </Card>
</template>
