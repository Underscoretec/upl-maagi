<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Download, LoaderCircle, TriangleAlert } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useToast } from '@/composables/useToast'
import { currencyDigits } from '@/features/properties/create/units'
import { isApiError } from '@/lib/api'
import { downloadBlob } from '@/lib/download'
import { formatDateTime, formatMoney, formatNumber } from '@/lib/format'
import { getBatch, payoutErrorKey, payoutKeys, runBatchAction } from '../api'
import {
  batchDraftRows,
  batchFileName,
  batchInstructionGroups,
  batchInstructionsCsv,
  batchRowPayment,
  batchSendableRows,
  batchVariant,
  disbursementVariant,
  methodNeedsAccount,
  titledName,
} from '../display'
import type { ApiBatchRow, BatchActionResult, BatchRowIssue } from '../types'
import BatchSentDialog from './BatchSentDialog.vue'

/**
 * One payment batch in a wide side panel (old app: the Batches tab's detail
 * drawer): its totals, each owner's row with where their disbursement and
 * advance stand, and the sending instructions by method (each list downloads
 * as a CSV). The footer sends the drafts for signature and records the signed
 * payments as sent (PATCH /payment-batches/{id}, financial:create).
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ batchId: string | null; canAct: boolean }>()

const { t, te, locale } = useI18n()
const queryClient = useQueryClient()

const detail = useQuery({
  queryKey: computed(() => payoutKeys.batch(props.batchId ?? '')),
  queryFn: ({ signal }) => getBatch(props.batchId ?? '', signal),
  enabled: computed(() => open.value && !!props.batchId),
})
const b = computed(() => detail.data.value)
const notFound = computed(() => isApiError(detail.error.value) && detail.error.value.status === 404)

const rows = computed(() => b.value?.rows ?? [])
const draftRows = computed(() => (b.value ? batchDraftRows(b.value) : []))
const sendableRows = computed(() => (b.value ? batchSendableRows(b.value) : []))
const groups = computed(() => (b.value ? batchInstructionGroups(b.value) : []))

const money = (amount: number, currency = b.value?.currency ?? 'XOF') =>
  formatMoney({ amount, currency }, locale.value)
const label = (prefix: string, key: string | undefined) =>
  key && te(`${prefix}.${key}`) ? t(`${prefix}.${key}`) : (key ?? '')
const ownerName = (row: { owner_name: string; owner_salutation?: string | null }) =>
  titledName(t, row.owner_name, row.owner_salutation ?? undefined) || '—'
const rowError = (code: string | undefined) =>
  code && te(`payouts.errors.codes.${code}`)
    ? t(`payouts.errors.codes.${code}`)
    : t('payouts.batches.detail.notPrepared')
const issueText = (issue: BatchRowIssue) =>
  te(`payouts.batches.notDone.${issue.code}`)
    ? t(`payouts.batches.notDone.${issue.code}`)
    : te(`payouts.errors.codes.${issue.code}`)
      ? t(`payouts.errors.codes.${issue.code}`)
      : t('payouts.batches.notDone.generic')

/* ---------------- the actions ---------------- */

const toast = useToast()

/**
 * What an action did, as a toast: a success when every row moved; a warning
 * that lists the owners it could not move, and why, and stays until closed.
 */
async function applied(kind: 'signature' | 'sent', result: BatchActionResult) {
  if (props.batchId) queryClient.setQueryData(payoutKeys.batch(props.batchId), result.batch)
  const message = result.done
    ? t(`payouts.batches.result.${kind}`, { count: result.done }, result.done)
    : t('payouts.batches.result.nothing')
  const issues = result.not_done ?? []
  if (result.done && issues.length === 0) {
    toast.success(message, { testId: 'batch-sheet-outcome' })
  } else {
    toast.warning(message, {
      description: issues.length
        ? [
            t('payouts.batches.result.notDoneTitle'),
            ...issues.map((issue) =>
              t('payouts.batches.result.issueLine', {
                name: ownerName(issue),
                reason: issueText(issue),
              }),
            ),
          ].join('\n')
        : undefined,
      classes: { description: 'whitespace-pre-line' },
      testId: 'batch-sheet-outcome',
    })
  }
  // The batch list, Payables, the KPIs and the owners' funds all move with it.
  await queryClient.invalidateQueries({ queryKey: payoutKeys.all })
}

const requestSignature = useMutation({
  mutationFn: (id: string) => runBatchAction(id, { action: 'request_signature' }),
  onSuccess: (result) => applied('signature', result),
  onError: (e) => toast.error(t(payoutErrorKey(e, te)), { testId: 'batch-sheet-action-error' }),
})
function sendForSignature() {
  if (b.value && !requestSignature.isPending.value) requestSignature.mutate(b.value.id)
}

const sentOpen = ref(false)
function recordSent() {
  sentOpen.value = true
}

/* ---------------- sending instructions ---------------- */

function download(group: { method: string; rows: ApiBatchRow[] }) {
  if (!b.value) return
  const csv = batchInstructionsCsv(t, b.value, group.rows, currencyDigits)
  // The mark at the start makes Excel read the accents.
  downloadBlob(
    new Blob(['\uFEFF', csv], { type: 'text/csv;charset=utf-8' }),
    batchFileName(b.value.reference, group.method),
  )
}
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent class="w-full gap-0 data-[side=right]:sm:max-w-4xl" data-testid="batch-sheet">
      <SheetHeader class="border-b px-6 py-5">
        <p class="text-xs tracking-wide text-muted-foreground uppercase">
          {{ t('payouts.batches.detail.title') }}
        </p>
        <SheetTitle class="flex flex-wrap items-center gap-2" data-testid="batch-sheet-reference">
          <Skeleton v-if="detail.isPending.value && open" class="h-6 w-40" />
          <template v-else>
            <span class="font-mono">{{ b?.reference ?? '—' }}</span>
            <Badge v-if="b" :variant="batchVariant(b.status)" data-testid="batch-sheet-status">
              {{ label('payouts.batches.status', b.status) }}
            </Badge>
            <Badge v-if="b?.has_issues" variant="destructive" data-testid="batch-sheet-issues">
              <TriangleAlert aria-hidden="true" />
              {{ t('payouts.batches.issues') }}
            </Badge>
          </template>
        </SheetTitle>
        <SheetDescription v-if="b">
          {{ formatDateTime(b.created_at, locale) }}
          <template v-if="b.created_by_name">
            · {{ t('payouts.batches.detail.createdBy', { name: b.created_by_name }) }}
          </template>
          <span v-if="b.notes" class="block whitespace-pre-line">{{ b.notes }}</span>
        </SheetDescription>
        <SheetDescription v-else class="sr-only">{{
          t('payouts.batches.detail.loading')
        }}</SheetDescription>
      </SheetHeader>

      <div class="grid min-h-0 flex-1 auto-rows-max content-start gap-6 overflow-y-auto px-6 py-5">
        <Alert v-if="detail.isError.value" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{
              notFound
                ? t('payouts.batches.detail.notFound')
                : t('payouts.batches.detail.loadFailed')
            }}
            <Button v-if="!notFound" variant="outline" size="sm" @click="detail.refetch()">{{
              t('common.retry')
            }}</Button>
          </AlertDescription>
        </Alert>

        <div v-else-if="detail.isPending.value" class="grid gap-2" aria-busy="true">
          <Skeleton v-for="n in 6" :key="n" class="h-8 w-full" />
        </div>

        <template v-else-if="b">
          <!-- The totals. -->
          <dl
            class="grid grid-cols-2 gap-px overflow-hidden rounded-xl border bg-border text-sm sm:grid-cols-4"
            data-testid="batch-sheet-totals"
          >
            <div class="bg-background px-4 py-3">
              <dt class="text-xs text-muted-foreground">
                {{ t('payouts.batches.detail.owners') }}
              </dt>
              <dd class="text-lg tabular-nums">
                {{ formatNumber(b.rows_total, locale) }}
              </dd>
              <dd v-if="b.rows_paid" class="text-xs text-success">
                {{
                  t(
                    'payouts.batches.detail.paid',
                    { count: formatNumber(b.rows_paid, locale) },
                    b.rows_paid,
                  )
                }}
              </dd>
            </div>
            <div class="bg-background px-4 py-3">
              <dt class="text-xs text-muted-foreground">
                {{ t('payouts.batches.table.fromFunds') }}
              </dt>
              <dd class="text-lg tabular-nums">{{ money(b.from_funds_total) }}</dd>
            </div>
            <div class="bg-background px-4 py-3">
              <dt class="text-xs text-muted-foreground">
                {{ t('payouts.batches.table.advances') }}
              </dt>
              <dd class="text-lg tabular-nums" :class="b.advance_total > 0 && 'text-warning'">
                {{ b.advance_total > 0 ? money(b.advance_total) : '—' }}
              </dd>
            </div>
            <div class="bg-background px-4 py-3">
              <dt class="text-xs text-muted-foreground">{{ t('payouts.batches.table.total') }}</dt>
              <dd class="text-lg font-medium tabular-nums" data-testid="batch-sheet-total">
                {{ money(b.total) }}
              </dd>
            </div>
          </dl>

          <Alert
            v-if="b.rows_awaiting_approval"
            class="border-warning/30 bg-warning/10 *:[svg]:text-warning"
            data-testid="batch-sheet-awaiting"
          >
            <TriangleAlert />
            <AlertDescription class="text-foreground">
              {{
                t(
                  'payouts.batches.detail.awaitingNote',
                  { count: b.rows_awaiting_approval },
                  b.rows_awaiting_approval,
                )
              }}
            </AlertDescription>
          </Alert>

          <!-- One row per owner. -->
          <section class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('payouts.batches.detail.rowsTitle') }}</h3>
            <div class="overflow-hidden rounded-xl border">
              <Table data-testid="batch-sheet-rows">
                <TableHeader class="bg-muted/50">
                  <TableRow class="hover:bg-transparent">
                    <TableHead scope="col" class="pl-4 text-muted-foreground">{{
                      t('payouts.batches.detail.owner')
                    }}</TableHead>
                    <TableHead
                      scope="col"
                      class="hidden text-right whitespace-normal text-muted-foreground sm:table-cell"
                      >{{ t('payouts.batches.table.fromFunds') }}</TableHead
                    >
                    <TableHead
                      scope="col"
                      class="hidden text-right whitespace-normal text-muted-foreground sm:table-cell"
                      >{{ t('payouts.batches.table.advances') }}</TableHead
                    >
                    <TableHead scope="col" class="text-right text-muted-foreground">{{
                      t('payouts.batches.detail.payment')
                    }}</TableHead>
                    <TableHead scope="col" class="pr-4 text-muted-foreground">{{
                      t('payouts.batches.detail.status')
                    }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow
                    v-for="row in rows"
                    :key="row.id"
                    class="align-top"
                    :data-testid="`batch-sheet-row-${row.owner_id}`"
                  >
                    <TableCell class="pl-4 whitespace-normal">
                      <p class="font-medium">{{ ownerName(row) }}</p>
                      <p class="text-xs text-muted-foreground">
                        {{ label('payouts.methods', row.method) }}
                        <template v-if="row.destination_label">
                          · {{ row.destination_label }}</template
                        >
                      </p>
                    </TableCell>
                    <TableCell class="hidden text-right tabular-nums sm:table-cell">
                      {{ row.from_funds ? money(row.from_funds, row.currency) : '—' }}
                    </TableCell>
                    <TableCell
                      class="hidden text-right tabular-nums sm:table-cell"
                      :class="row.advance > 0 && 'text-warning'"
                    >
                      {{ row.advance ? money(row.advance, row.currency) : '—' }}
                    </TableCell>
                    <TableCell
                      class="text-right font-medium whitespace-nowrap tabular-nums"
                      :title="
                        row.advance && row.from_funds
                          ? t('payouts.batches.detail.onePayment')
                          : undefined
                      "
                      :data-testid="`batch-sheet-payment-${row.owner_id}`"
                    >
                      {{ row.state === 'failed' ? '—' : money(batchRowPayment(row), row.currency) }}
                    </TableCell>
                    <TableCell class="min-w-44 pr-4 whitespace-normal">
                      <p
                        v-if="row.state === 'failed'"
                        class="text-sm text-destructive"
                        :data-testid="`batch-sheet-error-${row.owner_id}`"
                      >
                        {{ rowError(row.error_code) }}
                      </p>
                      <div v-else class="grid justify-items-start gap-1">
                        <Badge
                          v-if="row.disbursement_status"
                          :variant="disbursementVariant(row.disbursement_status)"
                          :data-testid="`batch-sheet-row-status-${row.owner_id}`"
                        >
                          {{ label('payouts.disbursementStatus', row.disbursement_status) }}
                        </Badge>
                        <span
                          v-if="row.advance_status"
                          class="text-xs"
                          :class="
                            row.advance_status === 'rejected' ? 'text-destructive' : 'text-warning'
                          "
                        >
                          {{ label('payouts.payables.advanceStatus', row.advance_status) }}
                        </span>
                        <RouterLink
                          v-if="row.advance_id"
                          :to="{
                            name: 'agency.owners.advance',
                            params: { id: row.owner_id, advanceId: row.advance_id },
                          }"
                          class="text-xs text-primary hover:underline"
                          :data-testid="`batch-sheet-advance-${row.owner_id}`"
                          >{{ t('payouts.batches.detail.openAdvance') }}</RouterLink
                        >
                      </div>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </section>

          <!-- What to do to send what is still to go, by method. -->
          <section v-if="groups.length" class="grid gap-3" data-testid="batch-sheet-instructions">
            <div>
              <h3 class="text-sm font-medium">{{ t('payouts.batches.instructions.title') }}</h3>
              <p class="text-xs text-muted-foreground">
                {{ t('payouts.batches.instructions.hint') }}
              </p>
            </div>
            <div
              v-for="group in groups"
              :key="group.method"
              class="overflow-hidden rounded-xl border"
              :data-testid="`batch-sheet-instructions-${group.method}`"
            >
              <div
                class="flex flex-wrap items-center justify-between gap-2 border-b bg-muted/50 px-4 py-2"
              >
                <p class="text-sm font-medium">
                  {{ label('payouts.batches.instructions.method', group.method) }}
                  <span class="font-normal text-muted-foreground">
                    ·
                    {{
                      t(
                        'payouts.batches.instructions.count',
                        { count: group.rows.length },
                        group.rows.length,
                      )
                    }}
                    · {{ money(group.total) }}
                  </span>
                </p>
                <Button
                  variant="ghost"
                  size="sm"
                  class="text-primary"
                  :aria-label="
                    t('payouts.batches.instructions.downloadMethod', {
                      method: label('payouts.batches.instructions.method', group.method),
                    })
                  "
                  :data-testid="`batch-sheet-download-${group.method}`"
                  @click="download(group)"
                >
                  <Download aria-hidden="true" />
                  {{ t('payouts.batches.instructions.download') }}
                </Button>
              </div>
              <p
                v-if="te(`payouts.batches.instructions.how.${group.method}`)"
                class="px-4 pt-2 text-xs text-muted-foreground"
              >
                {{ t(`payouts.batches.instructions.how.${group.method}`) }}
              </p>
              <ul class="divide-y px-4 pb-1">
                <li
                  v-for="row in group.rows"
                  :key="row.id"
                  class="flex items-center justify-between gap-3 py-2 text-sm"
                >
                  <span class="min-w-0">
                    <span class="block truncate font-medium">{{ ownerName(row) }}</span>
                    <span
                      v-if="row.destination_label"
                      class="block truncate text-xs text-muted-foreground"
                      >{{ row.destination_label }}</span
                    >
                    <RouterLink
                      v-else-if="methodNeedsAccount(group.method)"
                      :to="{ name: 'agency.owners.detail', params: { id: row.owner_id } }"
                      class="block text-xs text-warning hover:underline"
                      :data-testid="`batch-sheet-no-account-${row.owner_id}`"
                      >{{ t('payouts.batches.instructions.noAccount') }}</RouterLink
                    >
                  </span>
                  <span class="font-medium whitespace-nowrap tabular-nums">{{
                    money(batchRowPayment(row), row.currency)
                  }}</span>
                </li>
              </ul>
            </div>
          </section>
        </template>
      </div>

      <SheetFooter class="mt-0 flex-row flex-wrap justify-end gap-2 border-t px-6 py-4">
        <p
          v-if="b && canAct && draftRows.length === 0 && sendableRows.length === 0"
          class="mr-auto self-center text-xs text-muted-foreground"
        >
          {{ t('payouts.batches.actions.none') }}
        </p>
        <Button variant="outline" shape="pill" @click="open = false">{{
          t('payouts.actions.close')
        }}</Button>
        <template v-if="b && canAct">
          <Button
            v-if="draftRows.length"
            :variant="sendableRows.length ? 'outline-primary' : 'default'"
            shape="pill"
            :disabled="requestSignature.isPending.value"
            data-testid="batch-sheet-request-signature"
            @click="sendForSignature"
          >
            <LoaderCircle
              v-if="requestSignature.isPending.value"
              class="animate-spin"
              aria-hidden="true"
            />
            {{ t('payouts.batches.actions.requestSignature', { count: draftRows.length }) }}
          </Button>
          <Button
            v-if="sendableRows.length"
            shape="pill"
            :disabled="requestSignature.isPending.value"
            data-testid="batch-sheet-mark-sent"
            @click="recordSent"
          >
            {{ t('payouts.batches.actions.markSent', { count: sendableRows.length }) }}
          </Button>
        </template>
      </SheetFooter>
    </SheetContent>
  </Sheet>

  <BatchSentDialog
    v-if="sentOpen && b"
    v-model:open="sentOpen"
    :batch="b"
    @done="applied('sent', $event)"
  />
</template>
