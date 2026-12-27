<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, FileText, HandCoins, ListChecks } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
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
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { formatDate, formatMoney } from '@/lib/format'
import { arrearsErrorKey, arrearsKeys, closePromise, listPromises } from '../api'
import {
  agingVariant,
  isOpenPromise,
  nextActionOf,
  promiseChannelLabel,
  promiseStatusLabel,
  promiseVariant,
  propertyLabel,
  renterName,
} from '../display'
import type { ArrearsCase, PaymentPromise, PromiseAction } from '../types'
import PromiseDialog from './PromiseDialog.vue'

/**
 * A renter's arrears case (old app: the case drawer): what they owe, since
 * when, the promises taken from them and what to do. Promises are read with
 * collections:view; recording one, marking one kept or cancelling one needs
 * collections:manage. Reminders and disputes have no backend yet.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  row: ArrearsCase | null
  canManage: boolean
  canViewStatement: boolean
}>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const OUTCOME = { testId: 'arrears-outcome' }

const name = computed(() => (props.row ? renterName(t, props.row) : ''))
const money = (amount: number, currency: string) => formatMoney({ amount, currency }, locale.value)

const promises = useQuery({
  queryKey: computed(() => arrearsKeys.promises(props.row?.renter_id ?? '')),
  queryFn: ({ signal }) => listPromises(props.row!.renter_id, signal),
  enabled: computed(() => open.value && !!props.row),
})

const recording = ref(false)

/** A promise to close, waiting for the user's yes. */
const closing = ref<{ promise: PaymentPromise; action: PromiseAction } | null>(null)
const close = useMutation({
  mutationFn: (v: { promise: PaymentPromise; action: PromiseAction }) =>
    closePromise(v.promise.id, v.action),
  onSuccess: async (_, v) => {
    await queryClient.invalidateQueries({ queryKey: arrearsKeys.all })
    toast.success(
      t(v.action === 'mark_kept' ? 'arrears.promise.keptDone' : 'arrears.promise.cancelDone', {
        amount: money(v.promise.promised_amount, v.promise.currency),
      }),
      OUTCOME,
    )
    closing.value = null
  },
  onError: (error) => {
    toast.error(t(arrearsErrorKey(error, te, 'arrears.promise.closeFailed')), OUTCOME)
    closing.value = null
  },
})

const SOON = ['sendReminder', 'openDispute'] as const
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent class="w-full gap-0 data-[side=right]:sm:max-w-2xl" data-testid="arrears-case">
      <SheetHeader class="border-b px-6 py-5">
        <p class="text-xs tracking-wide text-muted-foreground uppercase">
          {{ t('arrears.case.title') }}
        </p>
        <SheetTitle data-testid="arrears-case-name">{{ name }}</SheetTitle>
        <SheetDescription>
          {{ row ? propertyLabel(row) || t('arrears.case.noProperty') : '' }}
        </SheetDescription>
      </SheetHeader>

      <div
        v-if="row"
        class="grid min-h-0 flex-1 auto-rows-max content-start gap-6 overflow-y-auto px-6 py-5"
      >
        <div class="grid gap-4 rounded-xl border p-4 sm:grid-cols-2">
          <div>
            <p class="text-xs text-muted-foreground">{{ t('arrears.case.owed') }}</p>
            <p
              class="text-3xl tracking-tight text-destructive tabular-nums"
              data-testid="arrears-case-owed"
            >
              {{ money(row.outstanding_amount, row.currency) }}
            </p>
          </div>
          <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-sm">
            <dt class="text-muted-foreground">{{ t('arrears.case.invoices') }}</dt>
            <dd class="text-right font-medium tabular-nums">{{ row.overdue_invoice_count }}</dd>
            <dt class="text-muted-foreground">{{ t('arrears.case.oldestDue') }}</dt>
            <dd class="text-right font-medium tabular-nums">
              {{ formatDate(row.oldest_due_date, locale) }}
            </dd>
            <dt class="text-muted-foreground">{{ t('arrears.table.late') }}</dt>
            <dd class="text-right">
              <Badge :variant="agingVariant(row.days_overdue)">
                {{ t('arrears.daysLate', row.days_overdue) }}
              </Badge>
            </dd>
            <dt class="text-muted-foreground">{{ t('arrears.table.nextAction') }}</dt>
            <dd class="text-right font-medium" data-testid="arrears-case-next">
              {{ t(`arrears.nextAction.${nextActionOf(row.days_overdue)}`) }}
            </dd>
          </dl>
        </div>

        <section class="grid gap-3" data-testid="arrears-promises">
          <div class="flex items-center justify-between gap-2">
            <h3 class="text-sm font-medium">{{ t('arrears.promise.sectionTitle') }}</h3>
            <Button
              v-if="canManage"
              variant="outline"
              size="sm"
              shape="pill"
              data-testid="arrears-record-promise"
              @click="recording = true"
            >
              <HandCoins />
              {{ t('arrears.promise.recordTitle') }}
            </Button>
          </div>

          <Alert v-if="promises.isError.value" variant="destructive" role="alert">
            <CircleAlert />
            <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
              {{ t(arrearsErrorKey(promises.error.value, te, 'arrears.promise.loadFailed')) }}
              <Button variant="outline" size="sm" @click="promises.refetch()">
                {{ t('common.retry') }}
              </Button>
            </AlertDescription>
          </Alert>
          <div v-else-if="promises.isPending.value" class="grid gap-2" aria-busy="true">
            <Skeleton v-for="n in 2" :key="n" class="h-16 w-full" />
          </div>
          <p
            v-else-if="!promises.data.value?.length"
            class="rounded-lg bg-muted px-3 py-3 text-sm text-muted-foreground"
            data-testid="arrears-promises-none"
          >
            {{ t('arrears.promise.none') }}
          </p>
          <ul v-else class="grid gap-2">
            <li
              v-for="p in promises.data.value"
              :key="p.id"
              class="grid gap-1 rounded-lg border px-3 py-2.5"
              :data-testid="`arrears-promise-item-${p.id}`"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="font-medium tabular-nums">
                  {{ money(p.promised_amount, p.currency) }}
                </span>
                <Badge
                  :variant="promiseVariant(p.status)"
                  :data-testid="`arrears-promise-status-${p.id}`"
                >
                  {{ promiseStatusLabel(t, te, p.status) }}
                </Badge>
              </div>
              <p class="text-xs text-muted-foreground">
                {{ t('arrears.promise.by', { date: formatDate(p.promised_date, locale) }) }}
                <template v-if="p.channel">
                  · {{ promiseChannelLabel(t, te, p.channel) }}
                </template>
                <template v-if="p.outstanding_at_creation != null">
                  ·
                  {{
                    t('arrears.promise.owedThen', {
                      amount: money(p.outstanding_at_creation, p.currency),
                    })
                  }}
                </template>
              </p>
              <p v-if="p.notes" class="text-sm whitespace-pre-line">{{ p.notes }}</p>
              <div v-if="canManage && isOpenPromise(p.status)" class="flex gap-2 pt-1">
                <Button
                  variant="outline"
                  size="sm"
                  shape="pill"
                  :data-testid="`arrears-promise-kept-${p.id}`"
                  @click="closing = { promise: p, action: 'mark_kept' }"
                >
                  {{ t('arrears.promise.markKept') }}
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  shape="pill"
                  :data-testid="`arrears-promise-cancel-${p.id}`"
                  @click="closing = { promise: p, action: 'cancel' }"
                >
                  {{ t('arrears.promise.cancel') }}
                </Button>
              </div>
            </li>
          </ul>
        </section>

        <section class="grid gap-2">
          <h3 class="text-sm font-medium text-muted-foreground">{{ t('arrears.case.soon') }}</h3>
          <div
            v-for="id in SOON"
            :key="id"
            class="flex items-center justify-between rounded-lg border border-dashed px-3 py-2 text-sm text-muted-foreground"
          >
            {{ t(`arrears.case.${id}`) }}
            <Badge variant="muted">{{ t('arrears.case.soonBadge') }}</Badge>
          </div>
        </section>
      </div>

      <SheetFooter class="mt-0 flex-row flex-wrap justify-end gap-2 border-t px-6 py-4">
        <Button variant="outline" shape="pill" class="mr-auto" @click="open = false">
          {{ t('arrears.case.close') }}
        </Button>
        <Button
          v-if="row"
          variant="outline"
          shape="pill"
          as-child
          data-testid="arrears-case-collections"
        >
          <RouterLink :to="{ name: 'agency.collections', query: { q: row.renter_name } }">
            <ListChecks />
            {{ t('arrears.case.followUp') }}
          </RouterLink>
        </Button>
        <Button
          v-if="row && canViewStatement"
          shape="pill"
          as-child
          data-testid="arrears-case-statement"
        >
          <RouterLink :to="{ name: 'agency.renters.statement', params: { id: row.renter_id } }">
            <FileText />
            {{ t('arrears.case.viewStatement') }}
          </RouterLink>
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>

  <PromiseDialog
    v-if="row"
    v-model:open="recording"
    :renter-id="row.renter_id"
    :renter-name="name"
    :currency="row.currency"
    :owed="row.outstanding_amount"
  />

  <AlertDialog
    :open="!!closing"
    @update:open="!$event && !close.isPending.value && (closing = null)"
  >
    <AlertDialogContent class="sm:max-w-md" data-testid="arrears-promise-confirm">
      <AlertDialogHeader>
        <AlertDialogTitle>
          {{
            closing?.action === 'mark_kept'
              ? t('arrears.promise.keptTitle')
              : t('arrears.promise.cancelTitle')
          }}
        </AlertDialogTitle>
        <AlertDialogDescription v-if="closing">
          {{
            t(
              closing.action === 'mark_kept'
                ? 'arrears.promise.keptDescription'
                : 'arrears.promise.cancelDescription',
              {
                amount: money(closing.promise.promised_amount, closing.promise.currency),
                date: formatDate(closing.promise.promised_date, locale),
              },
            )
          }}
        </AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialogCancel class="rounded-full" :disabled="close.isPending.value">
          {{ t('arrears.promise.keepOpen') }}
        </AlertDialogCancel>
        <Button
          :variant="closing?.action === 'cancel' ? 'destructive' : 'default'"
          class="rounded-full"
          :disabled="close.isPending.value"
          data-testid="arrears-promise-confirm-yes"
          @click="closing && close.mutate(closing)"
        >
          <Spinner v-if="close.isPending.value" />
          {{
            closing?.action === 'mark_kept'
              ? t('arrears.promise.markKept')
              : t('arrears.promise.cancel')
          }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
