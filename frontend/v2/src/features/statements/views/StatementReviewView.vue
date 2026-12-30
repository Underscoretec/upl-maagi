<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  ArrowLeft,
  CheckCircle2,
  CircleAlert,
  FileDown,
  FileSearch,
  HandCoins,
  LoaderCircle,
  PenLine,
  RefreshCw,
  Send,
  Trash2,
  TriangleAlert,
  Undo2,
  type LucideIcon,
} from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api/errors'
import { formatDate, formatDateTime, formatMoney, formatMonth } from '@/lib/format'
import {
  approveStatement,
  getStatement,
  markStatementSent,
  openStatementReview,
  refreshStatement,
  sendStatement,
  statementErrorKey,
  statementKeys,
} from '../api'
import { getOwner, ownerKeys } from '@/features/owners/api'
import { ownerDisplayName } from '@/features/owners/display'
import { isPersonOwner } from '@/features/owners/types'
import StatementLines from '../components/StatementLines.vue'
import StatementPdfDialog from '../components/StatementPdfDialog.vue'
import StatementReasonDialog from '../components/StatementReasonDialog.vue'
import {
  ownerName,
  rentLinesTotal,
  reviewActions,
  reviewReasonText,
  statusLabel,
  statusVariant,
} from '../display'
import type { ReviewAction, StatementMoney } from '../types'

/**
 * One owner statement, line by line (Finance › Statements › a statement;
 * old app: the statement review page): its totals, rent by renter, expenses
 * and adjustments, why it was held for review and its history, with the steps
 * its status allows. Defer and annotate are left out: the backend stores them
 * but nothing uses them (not the totals, the PDF or the next statement).
 */
const props = defineProps<{ ownerId: string; statementId: string }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const toast = useToast()

const query = useQuery({
  queryKey: computed(() => statementKeys.detail(props.ownerId, props.statementId)),
  queryFn: ({ signal }) => getStatement(props.ownerId, props.statementId, signal),
})
const statement = computed(() => query.data.value ?? null)

const loadErrorKey = computed(() => {
  const error = query.error.value
  if (!error) return null
  // A mangled id in the link is answered 400 ("Invalid owner ID"): no such statement either.
  if (isApiError(error) && (error.status === 404 || error.status === 400))
    return 'statements.review.notFound'
  return statementErrorKey(error, te)
})

/**
 * The statement keeps the owner's name from when it was generated, and it is
 * blank for a company (the backend saves the person's name). The owner record
 * names them then.
 */
const savedName = computed(() => statement.value?.owner_name?.trim() ?? '')
const owner = useQuery({
  queryKey: computed(() => ownerKeys.detail(props.ownerId)),
  queryFn: ({ signal }) => getOwner(props.ownerId, signal),
  enabled: computed(() => !!statement.value && !savedName.value),
  retry: false,
})
const name = computed(() => {
  const s = statement.value
  if (!s) return ''
  if (savedName.value)
    return ownerName(t, { owner_name: savedName.value, salutation: s.owner_salutation })
  const record = owner.data.value
  return ownerName(t, {
    owner_name: record ? ownerDisplayName(record) : '',
    salutation:
      record && isPersonOwner(record.owner_type) ? (record.salutation ?? undefined) : undefined,
  })
})
const month = computed(() => statement.value?.period?.start_date?.slice(0, 7) ?? '')
const backTo = computed(() => ({
  name: 'agency.statements',
  query: month.value ? { month: month.value } : {},
}))
const monthLabel = computed(() => (month.value ? formatMonth(month.value, locale.value) : ''))

const money = (m?: StatementMoney | null) => (m ? formatMoney(m, locale.value) : '—')

/* ---------------- figures ---------------- */

const totals = computed(() => {
  const s = statement.value
  if (!s) return []
  const rows: { id: string; value: StatementMoney | null | undefined; strong?: boolean }[] = [
    { id: 'gross_rental_income', value: s.gross_rental_income },
    { id: 'agency_commission', value: s.agency_commission },
    { id: 'total_expenses', value: s.total_expenses },
    { id: 'net_amount', value: s.net_amount, strong: true },
  ]
  if (s.tax_withheld?.amount) {
    rows.push({ id: 'tax_withheld', value: s.tax_withheld })
    rows.push({ id: 'amount_due', value: s.amount_due, strong: true })
  }
  return rows
})

/** The rent lines are computed when read; the totals were saved when generated. */
const mismatch = computed(() => {
  const s = statement.value
  if (!s?.rental_incomes?.length) return null
  const lines = rentLinesTotal(s)
  if (lines === (s.gross_rental_income?.amount ?? 0)) return null
  const currency = s.gross_rental_income?.currency || 'XOF'
  return {
    lines: money({ amount: lines, currency }),
    saved: money({ amount: s.gross_rental_income?.amount ?? 0, currency }),
  }
})

const reasons = computed(() => {
  const s = statement.value
  if (!s || (s.status !== 'draft' && s.status !== 'pending_review')) return []
  return s.metadata?.review_reasons ?? []
})

const history = computed(() =>
  [...(statement.value?.status_history ?? [])].sort((a, b) =>
    b.timestamp.localeCompare(a.timestamp),
  ),
)

/* ---------------- actions ---------------- */

const actions = computed<ReviewAction[]>(() =>
  statement.value ? reviewActions(statement.value) : [],
)

const ICONS: Record<ReviewAction, LucideIcon> = {
  openReview: FileSearch,
  refresh: RefreshCw,
  approve: CheckCircle2,
  discard: Trash2,
  send: Send,
  markSent: HandCoins,
  backToReview: Undo2,
  amend: PenLine,
  pdf: FileDown,
}
const actionLabel = (action: ReviewAction) =>
  action === 'send' && statement.value?.status !== 'finalized'
    ? t('statements.actions.resend')
    : t(`statements.review.actions.${action}`)

const refresh = () => queryClient.invalidateQueries({ queryKey: statementKeys.all })

type Direct = 'openReview' | 'refresh' | 'approve' | 'send' | 'markSent'
const act = useMutation({
  mutationFn: (action: Direct) => {
    const { ownerId, statementId } = props
    switch (action) {
      case 'openReview':
        return openStatementReview(ownerId, statementId)
      case 'refresh':
        return refreshStatement(ownerId, statementId)
      case 'approve':
        return approveStatement(ownerId, statementId)
      case 'send':
        return sendStatement(ownerId, statementId)
      case 'markSent':
        return markStatementSent(ownerId, statementId)
    }
  },
  onSuccess: (_data, action) => {
    toast.success(t(`statements.done.${action}`, { name: name.value }), {
      testId: 'statements-outcome',
    })
  },
  onError: (error) =>
    toast.error(t(statementErrorKey(error, te)), { testId: 'statements-outcome' }),
  onSettled: refresh,
})

const confirm = ref<'send' | 'markSent' | null>(null)
const reason = ref<'backToReview' | 'amend' | 'discard' | null>(null)
const pdfOpen = ref(false)

function onAction(action: ReviewAction) {
  if (act.isPending.value && action !== 'pdf') return
  switch (action) {
    case 'pdf':
      pdfOpen.value = true
      return
    case 'send':
    case 'markSent':
      confirm.value = action
      return
    case 'backToReview':
    case 'amend':
    case 'discard':
      reason.value = action
      return
    default:
      act.mutate(action)
  }
}
function confirmed() {
  const action = confirm.value
  confirm.value = null
  if (action) act.mutate(action)
}
function onReasonDone() {
  const mode = reason.value
  if (!mode) return
  toast.success(t(`statements.${mode}.done`, { name: name.value }), {
    testId: 'statements-outcome',
  })
  void refresh()
  // A discarded statement is gone, and an amendment is a new statement: back to the month.
  if (mode === 'discard' || mode === 'amend') void router.push(backTo.value)
}
</script>

<template>
  <div
    class="mx-auto grid w-full max-w-screen-2xl min-w-0 grid-cols-1 gap-4 py-2"
    data-testid="statement-review"
  >
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="backTo" data-testid="statement-review-back">
        <ArrowLeft />
        {{
          monthLabel
            ? t('statements.review.backTo', { month: monthLabel })
            : t('statements.review.back')
        }}
      </RouterLink>
    </Button>

    <div v-if="query.isPending.value" class="grid gap-3" data-testid="statement-review-loading">
      <Skeleton class="h-10 w-2/3" />
      <Skeleton class="h-28 rounded-xl" />
      <Skeleton class="h-48 rounded-xl" />
    </div>

    <Alert
      v-else-if="loadErrorKey"
      variant="destructive"
      role="alert"
      data-testid="statement-review-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(loadErrorKey) }}
        <Button
          v-if="loadErrorKey !== 'statements.review.notFound'"
          variant="outline"
          size="sm"
          @click="query.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="statement">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid min-w-0 gap-1">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="text-lg font-medium wrap-break-word" data-testid="statement-review-number">
              {{ statement.statement_number }}
            </h1>
            <Badge :variant="statusVariant(statement.status)" data-testid="statement-review-status">
              {{ statusLabel(t, statement.status) }}
            </Badge>
          </div>
          <p class="text-sm text-muted-foreground">
            <RouterLink
              :to="{
                name: 'agency.owners.detail',
                params: { id: statement.owner_id },
                query: { tab: 'statements' },
              }"
              class="font-medium text-foreground hover:underline"
              data-testid="statement-review-owner"
            >
              {{ name }}
            </RouterLink>
            <template v-if="monthLabel"> · {{ monthLabel }}</template>
            <template v-if="statement.issued_date">
              ·
              {{
                t('statements.review.issued', { date: formatDate(statement.issued_date, locale) })
              }}
            </template>
          </p>
          <p
            v-if="!statement.owner_email"
            class="text-xs text-warning"
            data-testid="statement-review-no-email"
          >
            {{ t('statements.table.noEmail') }}
          </p>
        </div>

        <div
          v-if="actions.length"
          class="flex flex-wrap items-center gap-2"
          data-testid="statement-review-actions"
        >
          <Button
            v-for="(action, i) in actions"
            :key="action"
            shape="pill"
            :variant="i === 0 ? 'default' : action === 'discard' ? 'destructive' : 'outline'"
            class="px-3"
            :disabled="act.isPending.value && action !== 'pdf'"
            :data-testid="`statement-review-${action}`"
            @click="onAction(action)"
          >
            <LoaderCircle
              v-if="act.isPending.value && act.variables.value === action"
              class="animate-spin"
              aria-hidden="true"
            />
            <component :is="ICONS[action]" v-else />
            {{ actionLabel(action) }}
          </Button>
        </div>
      </header>

      <Alert
        v-if="reasons.length"
        class="border-warning/30 bg-warning/10 *:[svg]:text-warning"
        data-testid="statement-review-reasons"
      >
        <TriangleAlert />
        <AlertTitle>{{ t('statements.review.heldBecause') }}</AlertTitle>
        <AlertDescription class="text-foreground">
          <ul class="list-disc pl-4">
            <li v-for="(r, i) in reasons" :key="`${r.code}-${i}`">
              {{ reviewReasonText(t, r, locale) }}
            </li>
          </ul>
        </AlertDescription>
      </Alert>

      <Alert v-if="mismatch" variant="destructive" data-testid="statement-review-mismatch">
        <CircleAlert />
        <AlertTitle>{{ t('statements.review.mismatch.title') }}</AlertTitle>
        <AlertDescription>
          {{ t('statements.review.mismatch.body', mismatch) }}
        </AlertDescription>
      </Alert>

      <section
        class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
        data-testid="statement-review-totals"
      >
        <h2 class="text-sm font-medium">{{ t('statements.review.totals') }}</h2>
        <dl class="grid grid-cols-2 gap-4 text-sm lg:grid-cols-4">
          <div v-for="row in totals" :key="row.id" class="grid min-w-0 gap-1">
            <dt class="text-xs text-muted-foreground uppercase">
              {{ t(`statements.review.figures.${row.id}`) }}
            </dt>
            <dd
              class="tabular-nums"
              :class="row.strong ? 'text-lg font-medium' : ''"
              :data-testid="`statement-review-${row.id}`"
            >
              {{ money(row.value) }}
            </dd>
          </div>
        </dl>
      </section>

      <StatementLines :statement="statement" />

      <section
        v-if="history.length"
        class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
        data-testid="statement-review-history"
      >
        <h2 class="text-sm font-medium">{{ t('statements.review.history') }}</h2>
        <ol class="grid gap-3 text-sm">
          <li
            v-for="(entry, i) in history"
            :key="`${entry.timestamp}-${i}`"
            class="grid gap-0.5 border-l-2 pl-3"
          >
            <span class="flex flex-wrap items-center gap-2">
              <Badge :variant="statusVariant(entry.status)">
                {{ statusLabel(t, entry.status) }}
              </Badge>
              <span class="text-xs text-muted-foreground">
                {{ formatDateTime(entry.timestamp, locale) }}
              </span>
            </span>
            <span v-if="entry.details" class="wrap-break-word">{{ entry.details }}</span>
          </li>
        </ol>
      </section>

      <StatementPdfDialog
        v-if="pdfOpen"
        v-model:open="pdfOpen"
        :owner-id="statement.owner_id"
        :statement="statement"
        :name="name"
      />
      <StatementReasonDialog
        v-if="reason"
        :open="!!reason"
        :mode="reason"
        :owner-id="statement.owner_id"
        :statement="statement"
        :name="name"
        @update:open="!$event && (reason = null)"
        @done="onReasonDone"
      />

      <AlertDialog :open="!!confirm" @update:open="!$event && (confirm = null)">
        <AlertDialogContent class="sm:max-w-md" data-testid="statement-review-confirm">
          <AlertDialogHeader>
            <AlertDialogTitle>
              {{
                confirm === 'markSent'
                  ? t('statements.review.markSentConfirm.title')
                  : t('statements.sendConfirm.oneTitle')
              }}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {{
                confirm === 'markSent'
                  ? t('statements.review.markSentConfirm.description', {
                      number: statement.statement_number,
                    })
                  : t('statements.sendConfirm.oneDescription', {
                      name,
                      number: statement.statement_number,
                    })
              }}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel class="rounded-full">{{ t('common.cancel') }}</AlertDialogCancel>
            <Button
              class="rounded-full"
              data-testid="statement-review-confirm-ok"
              @click="confirmed"
            >
              <component :is="confirm === 'markSent' ? HandCoins : Send" />
              {{
                confirm === 'markSent'
                  ? t('statements.review.markSentConfirm.confirm')
                  : t('statements.sendConfirm.confirm')
              }}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </template>
  </div>
</template>
