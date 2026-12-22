<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeftRight, Banknote, ChevronRight, CircleCheck, Send } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ListPagination from '@/components/ListPagination.vue'
import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { Paginated } from '@/lib/api'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { disbursementStatusVariant, recoveryPlanStatusVariant } from '../display'
import type {
  ApiDisbursement,
  ApiRecoveryPlan,
  OwnerFundsSummary,
  RecoveryPlanAction,
} from '../types'

/**
 * The "Disbursements" tab: four figures (available now, in progress, paid,
 * advance to recover), the recovery plan, and the payouts to this owner.
 * Figures that cannot be read (no permission, or their call failed) show "—"
 * and leave the others alone. A row opens the payout (detail, next steps,
 * partial payments); preparing a payout stays a Finance (Payment Center) job.
 */
const props = defineProps<{
  funds: OwnerFundsSummary | undefined
  fundsErrorKey: string | null
  /** The owner has no account yet (GET /accounts/owners/funds answered 404). */
  fundsNoAccount?: boolean
  /** Paid so far, minor units; undefined while unknown or not permitted. */
  paid: { amount: number; currency: string } | undefined
  paidCount: number | undefined
  /** null = too many advances to add up. */
  exposure: { amount: number; currency: string } | null | undefined
  page: Paginated<ApiDisbursement> | undefined
  loading: boolean
  errorKey: string | null
  plans: ApiRecoveryPlan[] | undefined
  plansErrorKey: string | null
  /** disbursements:prepare */
  canPrepare: boolean
  /** What the owner owes the agency, minor units. */
  owed: number
  hasOpenPlan: boolean
  /** financial:advance_approve: approve or reject a plan waiting for approval. */
  canApprovePlan?: boolean
  /** financial:update: cancel a plan (the backend checks who may). */
  canCancelPlan?: boolean
}>()
const emit = defineEmits<{
  'update:page': [page: number]
  plan: []
  retry: []
  /** Open one payout. */
  open: [disbursementId: string]
  planAction: [plan: ApiRecoveryPlan, action: RecoveryPlanAction]
}>()

const { t, te, locale } = useI18n()

const label = (group: string, value: string) =>
  te(`owners.disbursements.${group}.${value}`) ? t(`owners.disbursements.${group}.${value}`) : value
const money = (m: { amount: number; currency: string }) =>
  formatMoney({ amount: m.amount, currency: m.currency }, locale.value)
const dash = '—'

const cards = computed(() => {
  const f = props.funds
  return [
    {
      id: 'available',
      icon: Banknote,
      value: f ? money({ amount: f.available, currency: f.currency }) : dash,
      tone: f && f.available < 0 ? 'text-destructive' : '',
    },
    {
      id: 'inProgress',
      icon: Send,
      value: f ? money({ amount: f.in_progress, currency: f.currency }) : dash,
      tone: '',
    },
    {
      id: 'paid',
      icon: CircleCheck,
      value: props.paid ? money(props.paid) : dash,
      tone: '',
    },
    {
      id: 'advance',
      icon: ArrowLeftRight,
      value: props.exposure ? money(props.exposure) : dash,
      tone: '',
    },
  ]
})
const paidCaption = computed(() =>
  props.paidCount === undefined
    ? t('owners.disbursements.paidNone')
    : t(
        'owners.disbursements.paidCount',
        { n: formatNumber(props.paidCount, locale.value) },
        props.paidCount,
      ),
)

/** The plan to show: the open one, else the latest. */
const plan = computed(
  () =>
    props.plans?.find((p) => p.status === 'requested' || p.status === 'approved') ??
    props.plans?.[0],
)
const showCreate = computed(() => props.canPrepare && props.owed > 0 && !props.hasOpenPlan)
/** What may be decided on the shown plan, with the user's permissions. */
const planActions = computed<RecoveryPlanAction[]>(() => {
  const p = plan.value
  if (!p) return []
  if (p.status === 'requested') {
    return [
      ...(props.canApprovePlan ? (['approve', 'reject'] as const) : []),
      ...(props.canCancelPlan ? (['cancel'] as const) : []),
    ]
  }
  return p.status === 'approved' && props.canCancelPlan ? ['cancel'] : []
})
const reference = (d: ApiDisbursement) =>
  d.confirmation_reference || d.deposit_reference || d.reference || ''
</script>

<template>
  <div class="grid gap-4" data-testid="owner-disbursements">
    <section
      class="grid grid-cols-2 gap-3 lg:grid-cols-4"
      :aria-label="t('owners.disbursements.figures')"
      data-testid="owner-disbursement-kpis"
    >
      <StatCard
        v-for="card in cards"
        :key="card.id"
        :label="t(`owners.disbursements.cards.${card.id}`)"
        :value="card.value"
        :icon="card.icon"
        :class="card.tone"
        :data-testid="`owner-disbursement-kpi-${card.id}`"
      >
        <template #action>
          <span class="text-muted-foreground">
            {{ card.id === 'paid' ? paidCaption : t(`owners.disbursements.captions.${card.id}`) }}
          </span>
        </template>
      </StatCard>
    </section>
    <p
      v-if="fundsNoAccount"
      class="text-xs text-muted-foreground"
      data-testid="owner-disbursement-no-account"
    >
      {{ t('owners.disbursements.noAccount') }}
    </p>
    <p v-else-if="fundsErrorKey" class="text-xs text-destructive" role="alert">
      {{ t(fundsErrorKey) }}
    </p>

    <section
      class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
      data-testid="owner-recovery-plan"
    >
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid gap-1">
          <h2 class="text-sm font-medium">{{ t('owners.disbursements.plan.title') }}</h2>
          <p class="text-xs text-muted-foreground">
            {{ t('owners.disbursements.plan.description') }}
          </p>
        </div>
        <Button
          v-if="showCreate"
          size="sm"
          class="rounded-full"
          data-testid="owner-recovery-plan-create"
          @click="emit('plan')"
        >
          {{ t('owners.disbursements.plan.create') }}
        </Button>
      </div>
      <p v-if="plansErrorKey" class="text-xs text-destructive" role="alert">
        {{ t(plansErrorKey) }}
      </p>
      <p
        v-else-if="!plan"
        class="text-sm text-muted-foreground"
        data-testid="owner-recovery-plan-none"
      >
        {{ t('owners.disbursements.plan.none') }}
      </p>
      <div v-else class="grid gap-2 text-sm" data-testid="owner-recovery-plan-summary">
        <div class="flex flex-wrap items-center gap-2">
          <Badge :variant="recoveryPlanStatusVariant(plan.status)">
            {{ label('plan.statuses', plan.status) }}
          </Badge>
          <span class="tabular-nums">{{
            money({ amount: plan.total, currency: plan.currency })
          }}</span>
          <span class="text-muted-foreground">
            {{
              t('owners.disbursements.plan.progress', {
                done: plan.instalments_due,
                total: plan.instalments_total,
              })
            }}
          </span>
          <span v-if="plan.next_due_on && plan.status === 'approved'" class="text-muted-foreground">
            {{
              t('owners.disbursements.plan.next', { date: formatDate(plan.next_due_on, locale) })
            }}
          </span>
        </div>
        <p v-if="plan.agreement_ref" class="text-xs text-muted-foreground">
          {{ t('owners.disbursements.plan.reference', { ref: plan.agreement_ref }) }}
        </p>
        <div
          v-if="planActions.length > 0"
          class="flex flex-wrap gap-2"
          data-testid="owner-plan-actions"
        >
          <Button
            v-for="action in planActions"
            :key="action"
            size="sm"
            class="rounded-full"
            :variant="action === 'approve' ? 'default' : 'outline-destructive'"
            :data-testid="`owner-plan-${action}`"
            @click="emit('planAction', plan, action)"
          >
            {{ t(`owners.disbursements.plan.actions.${action}`) }}
          </Button>
        </div>
      </div>
    </section>

    <Alert
      v-if="errorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-disbursements-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <div v-if="loading && !page" class="grid gap-2" data-testid="owner-disbursements-loading">
        <Skeleton v-for="n in 4" :key="n" class="h-12 rounded-lg" />
      </div>

      <p
        v-else-if="!page || page.items.length === 0"
        class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
        data-testid="owner-disbursements-empty"
      >
        {{ t('owners.disbursements.empty') }}
      </p>

      <template v-else>
        <div class="overflow-x-auto rounded-xl border" data-testid="owner-disbursements-table">
          <Table class="text-table!">
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="pl-4 text-muted-foreground uppercase">{{
                  t('owners.disbursements.columns.date')
                }}</TableHead>
                <TableHead class="text-right text-muted-foreground uppercase">{{
                  t('owners.disbursements.columns.amount')
                }}</TableHead>
                <TableHead class="text-right text-muted-foreground uppercase">{{
                  t('owners.disbursements.columns.advance')
                }}</TableHead>
                <TableHead class="text-muted-foreground uppercase">{{
                  t('owners.disbursements.columns.method')
                }}</TableHead>
                <TableHead class="hidden text-muted-foreground uppercase md:table-cell">{{
                  t('owners.disbursements.columns.reference')
                }}</TableHead>
                <TableHead class="text-muted-foreground uppercase">{{
                  t('owners.disbursements.columns.status')
                }}</TableHead>
                <TableHead class="w-10 pr-4"
                  ><span class="sr-only">{{ t('owners.payout.open') }}</span></TableHead
                >
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="d in page.items"
                :key="d.id"
                class="cursor-pointer"
                data-testid="owner-disbursement-row"
                @click="emit('open', d.id)"
              >
                <TableCell class="pl-4 whitespace-nowrap">
                  {{ formatDate(d.created_at, locale) || dash }}
                </TableCell>
                <TableCell class="text-right font-medium tabular-nums whitespace-nowrap">
                  {{ money(d.amount) }}
                </TableCell>
                <TableCell class="text-right tabular-nums whitespace-nowrap">
                  {{
                    d.funding && d.funding.advance > 0
                      ? money({ amount: d.funding.advance, currency: d.amount.currency })
                      : dash
                  }}
                </TableCell>
                <TableCell>{{ label('methods', d.method) }}</TableCell>
                <TableCell class="hidden md:table-cell">{{ reference(d) || dash }}</TableCell>
                <TableCell>
                  <Badge :variant="disbursementStatusVariant(d.status)">
                    {{ label('statuses', d.status) }}
                  </Badge>
                </TableCell>
                <TableCell class="pr-4">
                  <!-- The keyboard way in: the row click is a shortcut for the mouse. -->
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    :aria-label="
                      t('owners.payout.openOne', {
                        amount: money(d.amount),
                        date: formatDate(d.created_at, locale),
                      })
                    "
                    data-testid="owner-disbursement-open"
                    @click.stop="emit('open', d.id)"
                  >
                    <ChevronRight />
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <ListPagination
          :page="page.page"
          :page-size="page.pageSize"
          :total="page.total"
          :total-pages="page.totalPages"
          @update:page="emit('update:page', $event)"
        />
      </template>
    </template>
  </div>
</template>
