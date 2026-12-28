<script setup lang="ts">
import { computed, ref } from 'vue'
import { Banknote, BadgeCheck, CircleAlert, CircleDollarSign, Hourglass, Info } from '@lucide/vue'
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api/errors'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import MonthPicker from '@/features/statements/components/MonthPicker.vue'
import { currentMonth, isPickableMonth } from '@/features/statements/display'
import { formatDateTime, formatMoney, formatMonth, formatNumber, formatPercent } from '@/lib/format'
import { controlCenterErrorKey, controlCenterKeys, getControlCenter, toggleCloseTask } from '../api'
import CycleStepper from '../components/CycleStepper.vue'
import DeadlinesPanel from '../components/DeadlinesPanel.vue'
import ExceptionsPanel from '../components/ExceptionsPanel.vue'
import MonthEndClosePanel from '../components/MonthEndClosePanel.vue'
import QueuePanel, { type QueueRow } from '../components/QueuePanel.vue'
import { blockingCount, taskLabel } from '../display'
import type { CloseTask, ControlCenter } from '../types'

/**
 * Control center (old app: Finance → Control center): is the month's
 * collection-to-payout cycle under control? One read
 * (GET /reporting/control-center, financial:view) gives the figures, the
 * cycle, what is left to receive and to pay, the statements, the month-end
 * checklist, the exceptions and the deadlines; every figure links to the page
 * where it is handled. The month is kept in the URL (?month=, none for this
 * month).
 */
const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()
const { currency: agencyCurrency } = useAgencyCurrency()

const latest = currentMonth()
const single = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const month = computed<string>({
  get: () => {
    const raw = single(route.query.month)
    return isPickableMonth(raw, latest) ? raw : latest
  },
  set: (value) => {
    const query = { ...route.query }
    if (value === latest) delete query.month
    else query.month = value
    void router.replace({ query })
  },
})
/** '' asks for this month, as the old page. */
const asked = computed(() => (month.value === latest ? '' : month.value))

const cockpit = useQuery({
  queryKey: computed(() => controlCenterKeys.month(asked.value)),
  queryFn: ({ signal }) => getControlCenter(asked.value, signal),
  placeholderData: keepPreviousData,
})
const data = computed<ControlCenter | undefined>(() => cockpit.data.value)
const loading = computed(() => cockpit.isPending.value || cockpit.isPlaceholderData.value)
const monthLabel = computed(() => formatMonth(month.value, locale.value))
/** Trying again does not help a user without financial:view. */
const forbidden = computed(
  () => isApiError(cockpit.error.value) && cockpit.error.value.status === 403,
)

/* ---------------- money and links ---------------- */

const money = (value: { amount: number; currency: string } | undefined) =>
  formatMoney(
    { amount: value?.amount ?? 0, currency: value?.currency || agencyCurrency.value },
    locale.value,
  )
const count = (value: number) => formatNumber(value, locale.value)

/** A page's link, only for a user who can open it. */
const canCollections = computed(() => auth.can('collections:view'))
const canPayouts = computed(() => auth.can('disbursements:prepare'))
const canInvoices = computed(() => auth.can('financial:read'))
const canStatements = computed(() => auth.can('agency_financials:view'))

const collections = (tab?: string): RouteLocationRaw | undefined =>
  canCollections.value ? { name: 'agency.collections', query: tab ? { tab } : {} } : undefined
const payouts = (tab?: string): RouteLocationRaw | undefined =>
  canPayouts.value ? { name: 'agency.payouts', query: tab ? { tab } : {} } : undefined
const statements = (tab?: 'renter'): RouteLocationRaw | undefined => {
  if (!canStatements.value) return undefined
  const query: Record<string, string> = {}
  if (tab) query.tab = tab
  else if (asked.value) query.month = asked.value
  return { name: 'agency.statements', query }
}
const invoices = computed<RouteLocationRaw | undefined>(() =>
  canInvoices.value ? { name: 'agency.invoices' } : undefined,
)

/* ---------------- the four figures ---------------- */

const cards = computed(() => {
  const d = data.value
  return [
    {
      id: 'expected_income',
      icon: CircleDollarSign,
      value: money(d?.expected_income),
      hint: t('controlCenter.kpi.expectedIncomeHint'),
      to: invoices.value,
    },
    {
      id: 'reconciled_receipts',
      icon: BadgeCheck,
      value: money(d?.reconciled_receipts),
      hint: t('controlCenter.kpi.rate', {
        rate: formatPercent(d?.reconciled_receipts.rate_percent ?? 0, locale.value),
      }),
      to: collections('reconciliation'),
    },
    {
      id: 'funds_in_transit',
      icon: Hourglass,
      value: money(d?.funds_in_transit),
      hint: t(
        'controlCenter.kpi.payments',
        { count: count(d?.funds_in_transit.count ?? 0) },
        d?.funds_in_transit.count ?? 0,
      ),
      to: collections('follow_up'),
    },
    {
      id: 'amount_to_pay',
      icon: Banknote,
      value: money(d?.amount_to_pay),
      hint: t(
        'controlCenter.kpi.beneficiaries',
        { count: count(d?.amount_to_pay.count ?? 0) },
        d?.amount_to_pay.count ?? 0,
      ),
      to: payouts('payables'),
    },
  ]
})

/* ---------------- the panels ---------------- */

const receivables = computed<QueueRow[]>(() => {
  const r = data.value?.receivables
  return [
    {
      id: 'to-process',
      label: t('controlCenter.receivables.toProcess'),
      value: count(r?.to_process ?? 0),
      to: collections('follow_up'),
    },
    {
      id: 'to-match',
      label: t('controlCenter.receivables.toMatch'),
      value: `${money(r?.to_match)} (${count(r?.to_match.count ?? 0)})`,
      to: collections('partial'),
    },
    {
      id: 'awaiting',
      label: t('controlCenter.receivables.awaitingReconciliation'),
      value: count(r?.awaiting_reconciliation ?? 0),
      to: collections('reconciliation'),
    },
  ]
})
const payables = computed<QueueRow[]>(() => {
  const p = data.value?.payables
  return [
    {
      id: 'owners',
      label: t('controlCenter.payables.ownersReady'),
      value: count(p?.owners_ready ?? 0),
      to: payouts(),
    },
    {
      id: 'suppliers',
      label: t('controlCenter.payables.suppliersReady'),
      value: count(p?.suppliers_ready ?? 0),
      to: payouts('payables'),
    },
    {
      id: 'batches',
      label: t('controlCenter.payables.batchesAwaitingApproval'),
      value: count(p?.batches_awaiting_approval ?? 0),
      to: payouts('approvals'),
    },
    {
      id: 'blocked',
      label: t('controlCenter.payables.blocked'),
      value: `${money(p?.blocked)} (${count(p?.blocked.count ?? 0)})`,
      to: payouts('approvals'),
      tone: (p?.blocked.count ?? 0) > 0 ? 'destructive' : undefined,
    },
  ]
})
const statementRows = computed<QueueRow[]>(() => {
  const s = data.value?.statements
  return [
    {
      id: 'verified',
      label: t('controlCenter.statements.ownerVerified'),
      value: count(s?.owner_verified ?? 0),
      to: statements(),
      tone: 'success',
    },
    {
      id: 'to-correct',
      label: t('controlCenter.statements.ownerToCorrect'),
      value: count(s?.owner_to_correct ?? 0),
      to: statements(),
      tone: (s?.owner_to_correct ?? 0) > 0 ? 'warning' : undefined,
    },
    {
      id: 'errors',
      label: t('controlCenter.statements.ownerErrors'),
      value: count(s?.owner_errors ?? 0),
      to: statements(),
      tone: (s?.owner_errors ?? 0) > 0 ? 'destructive' : undefined,
    },
    {
      id: 'renters',
      label: t('controlCenter.statements.renterTotal'),
      value: count(s?.renter_total ?? 0),
      to: statements('renter'),
    },
  ]
})

/* ---------------- month-end close ---------------- */

const close = computed(
  () =>
    data.value?.month_end_close ?? {
      enabled: true,
      period_month: '',
      percent_complete: 0,
      tasks: [],
    },
)
const blocking = computed(() => blockingCount(data.value?.exceptions_count ?? 0, close.value.tasks))
/** The backend keeps the tasks for the current month only. */
const editable = computed(() => !!data.value?.is_current_month && !asked.value)
const busy = ref('')

const tick = useMutation({
  mutationFn: ({ task, done }: { task: CloseTask; done: boolean }) =>
    toggleCloseTask(task.key, done),
  onMutate: ({ task }) => {
    busy.value = task.key
  },
  onSuccess: (_close, { task, done }) => {
    const name = taskLabel(t, te, task.key)
    toast.success(
      done
        ? t('controlCenter.close.ticked', { task: name })
        : t('controlCenter.close.unticked', { task: name }),
      { testId: 'control-outcome' },
    )
    void queryClient.invalidateQueries({ queryKey: controlCenterKeys.all })
  },
  onError: (error) => {
    toast.error(t(controlCenterErrorKey(error, 'controlCenter.errors.tick')), {
      testId: 'control-outcome',
    })
  },
  onSettled: () => {
    busy.value = ''
  },
})
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="control-center-view">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="grid gap-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-lg font-semibold">{{ t('controlCenter.title') }}</h1>
          <Badge variant="violet">{{ t('controlCenter.restricted') }}</Badge>
        </div>
        <p class="text-sm text-muted-foreground">{{ t('controlCenter.subtitle') }}</p>
      </div>
      <div class="flex flex-col items-end gap-1">
        <MonthPicker v-model="month" testid="control-month" />
        <p
          v-if="data?.last_updated"
          class="text-xs text-muted-foreground"
          data-testid="control-updated"
        >
          {{ t('controlCenter.updated', { time: formatDateTime(data.last_updated, locale) }) }}
        </p>
      </div>
    </div>

    <Alert
      v-if="cockpit.isError.value && !data"
      variant="destructive"
      role="alert"
      data-testid="control-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(controlCenterErrorKey(cockpit.error.value, 'controlCenter.errors.load')) }}
        <Button
          v-if="!forbidden"
          variant="outline"
          size="sm"
          data-testid="control-retry"
          @click="cockpit.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <Alert v-if="data && !data.is_current_month" data-testid="control-past-month">
        <Info />
        <AlertDescription>
          {{ t('controlCenter.pastMonth', { month: monthLabel }) }}
        </AlertDescription>
      </Alert>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4" data-testid="control-kpis">
        <template v-for="card in cards" :key="card.id">
          <Skeleton v-if="loading" class="h-[6.5rem] rounded-xl" />
          <StatCard
            v-else
            :label="t(`controlCenter.kpi.${card.id}`)"
            :value="card.value"
            :icon="card.icon"
            :hint="card.hint"
            :hint-testid="`control-kpi-${card.id}-hint`"
            :link-text="card.to ? t('controlCenter.open') : undefined"
            :to="card.to"
            :link-label="t('controlCenter.openThis', { name: t(`controlCenter.kpi.${card.id}`) })"
            :data-testid="`control-kpi-${card.id}`"
          />
        </template>
      </div>

      <CycleStepper :steps="data?.cycle_stepper ?? []" :loading="loading" />

      <div class="grid grid-cols-1 gap-5 lg:grid-cols-3">
        <div class="grid gap-5 lg:col-span-2">
          <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
            <QueuePanel
              :title="t('controlCenter.receivables.title')"
              :rows="receivables"
              :action="
                collections('reconciliation')
                  ? {
                      label: t('controlCenter.receivables.open'),
                      to: collections('reconciliation')!,
                    }
                  : undefined
              "
              :loading="loading"
              testid="control-receivables"
            />
            <QueuePanel
              :title="t('controlCenter.payables.title')"
              :rows="payables"
              :action="
                payouts('payables')
                  ? { label: t('controlCenter.payables.open'), to: payouts('payables')! }
                  : undefined
              "
              :loading="loading"
              testid="control-payables"
            />
          </div>
          <div class="grid grid-cols-1 gap-5" :class="close.enabled && 'md:grid-cols-2'">
            <QueuePanel
              :title="t('controlCenter.statements.title')"
              :rows="statementRows"
              :action="
                statements()
                  ? { label: t('controlCenter.statements.open'), to: statements()! }
                  : undefined
              "
              :loading="loading"
              testid="control-statements"
            />
            <MonthEndClosePanel
              v-if="close.enabled"
              :close="close"
              :blocking="blocking"
              :editable="editable"
              :busy="busy"
              :loading="loading"
              @toggle="(task, done) => tick.mutate({ task, done })"
            />
          </div>
          <ExceptionsPanel
            :rows="data?.exceptions ?? []"
            :total="data?.exceptions_count ?? 0"
            :loading="loading"
          />
        </div>
        <div class="grid content-start gap-5">
          <DeadlinesPanel :rows="data?.upcoming_deadlines ?? []" :loading="loading" />
          <Card class="gap-0 bg-info/5 py-0" data-testid="control-good-to-know">
            <CardContent class="grid gap-2 p-5">
              <h2 class="flex items-center gap-1.5 text-sm font-semibold">
                <Info class="size-4 text-info" aria-hidden="true" />
                {{ t('controlCenter.goodToKnow.title') }}
              </h2>
              <p class="text-sm text-muted-foreground">{{ t('controlCenter.goodToKnow.note') }}</p>
            </CardContent>
          </Card>
        </div>
      </div>
    </template>
  </div>
</template>
