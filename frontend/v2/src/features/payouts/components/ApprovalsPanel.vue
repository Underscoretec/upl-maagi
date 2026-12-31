<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  CircleAlert,
  CircleCheck,
  Ellipsis,
  Eye,
  Info,
  MessageSquareText,
  RotateCcw,
  Trash2,
  UserRound,
  UsersRound,
  CalendarClock,
  XCircle,
  Check,
} from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter, type RouteLocationRaw } from 'vue-router'

import FilterPill from '@/components/FilterPill.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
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
import { Card } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import {
  listExceptions,
  listTeamMembers,
  payoutErrorKey,
  payoutKeys,
  runExceptionAction,
} from '../api'
import {
  EXCEPTION_SECTIONS,
  canClose,
  exceptionVariant,
  handledBy,
  sectionKinds,
  titledName,
  type ExceptionSection,
} from '../display'
import type { ApiException, ExceptionAction, ExceptionGroup, ExceptionList } from '../types'
import { createRecoveryPlan, ownerKeys } from '@/features/owners/api'
import OwnerRecoveryPlanDialog from '@/features/owners/components/OwnerRecoveryPlanDialog.vue'
import { ownerErrorKey } from '@/features/owners/composables/useOwnerDetails'
import type { CreateRecoveryPlanPayload } from '@/features/owners/types'
import AdvanceDecisionDialog from './AdvanceDecisionDialog.vue'
import RecoveryPlanReviewDialog from './RecoveryPlanReviewDialog.vue'
import SortOutSheet from './SortOutSheet.vue'
import ExceptionAssignDialog from './ExceptionAssignDialog.vue'
import ExceptionNoteDialog from './ExceptionNoteDialog.vue'

/**
 * Approvals and exceptions (old app: PaymentCenterApprovalsTab). "To handle"
 * is the work queue: approvals (advances, recovery plans, signatures) and
 * exceptions (missing bank details, failed payments, statement lines to sort
 * out). "Monitoring" is apart: owners who owe the agency (recovered from their
 * next collections) and money not cleared yet, watched rather than worked.
 * "Resolved" lists what someone resolved or dismissed; an item comes back by
 * itself when its amount changes. Each item's main button opens the screen
 * that fixes it; the menu assigns it, notes it, closes or reopens it.
 */
const props = defineProps<{
  list: ExceptionList | undefined
  loading: boolean
  error: boolean
  /** PATCH /payment-exceptions and the advance decisions need financial:update. */
  canAct: boolean
  /** Sorting out a statement line needs financial:review_decide. */
  canSortOut: boolean
  /** Approving or rejecting a recovery plan needs financial:advance_approve. */
  canDecidePlan: boolean
  /** Proposing a recovery plan needs disbursements:prepare. */
  canProposePlan: boolean
}>()
const section = defineModel<ExceptionSection>('section', { required: true })
const group = defineModel<ExceptionGroup | null>('group', { required: true })
const handler = defineModel<string | null>('handler', { required: true })
const emit = defineEmits<{
  retry: []
  openDisbursement: [id: string]
  openFunds: [ownerId: string]
  viewBatch: [id: string]
}>()

const { t, te, locale } = useI18n()
const router = useRouter()
const auth = useAuthStore()
const queryClient = useQueryClient()
const toast = useToast()

const me = computed(() => auth.user?.id ?? '')

const closed = useQuery({
  queryKey: payoutKeys.exceptionList('closed'),
  queryFn: ({ signal }) => listExceptions(true, signal),
  enabled: computed(() => section.value === 'closed'),
})
const team = useQuery({
  queryKey: payoutKeys.team(),
  queryFn: ({ signal }) => listTeamMembers(signal),
  staleTime: 5 * 60_000,
})
const members = computed(() => team.data.value ?? [])

/* ---------------- what is shown ---------------- */

const kind = ref<string | null>(null)

const source = computed(() =>
  section.value === 'closed' ? (closed.data.value?.items ?? []) : (props.list?.items ?? []),
)
const rows = computed(() =>
  source.value
    .filter((i) =>
      section.value === 'closed'
        ? true
        : section.value === 'monitoring'
          ? i.group === 'monitoring'
          : i.group !== 'monitoring',
    )
    .filter((i) => section.value !== 'queue' || !group.value || i.group === group.value)
    .filter((i) => !kind.value || i.kind === kind.value)
    .filter((i) => handledBy(i, handler.value ?? '', me.value)),
)
const pending = computed(() =>
  section.value === 'closed' ? closed.isPending.value : props.loading,
)
const failed = computed(() => (section.value === 'closed' ? closed.isError.value : props.error))
const narrowed = computed(() => !!(group.value || kind.value || handler.value))

const sectionCount = (s: ExceptionSection) => {
  const g = props.list?.group_counts ?? {}
  if (s === 'monitoring') return g.monitoring ?? 0
  if (s === 'closed') return props.list?.closed_total ?? 0
  return (g.approval ?? 0) + (g.exception ?? 0)
}

const kindOptions = computed(() =>
  sectionKinds(section.value).map((value) => ({
    value,
    label: t(`payouts.approvals.kind.${value}`),
  })),
)
const handlerOptions = computed(() => [
  { value: 'queue', label: t('payouts.approvals.agencyQueue') },
  ...(me.value ? [{ value: 'me', label: t('payouts.approvals.me') }] : []),
  ...members.value.filter((m) => m.id !== me.value).map((m) => ({ value: m.id, label: m.name })),
])

// A new section starts with its own filters; a kind from another section would hide everything.
watch(section, () => {
  kind.value = null
  selected.value = new Set()
})
watch([group, kind, handler], () => (selected.value = new Set()))

function setSection(value: unknown) {
  if (typeof value === 'string' && (EXCEPTION_SECTIONS as readonly string[]).includes(value)) {
    section.value = value as ExceptionSection
    group.value = null
  }
}
function clearFilters() {
  group.value = null
  kind.value = null
  handler.value = null
}

/* ---------------- how an item reads ---------------- */

const name = (i: ApiException) =>
  titledName(t, i.payee_name, i.payee_salutation) || t('payouts.approvals.unknownPayee')
const money = (i: ApiException) =>
  i.amount ? formatMoney({ amount: i.amount, currency: i.currency }, locale.value) : '—'
const hint = (i: ApiException) => {
  if (i.kind === 'statement_line') return i.description ?? ''
  const n = Number(i.detail) || 0
  return t(`payouts.approvals.hint.${i.kind}`, { count: n }, n)
}
/** Why a statement line waits, from the import's review reason. */
/** A held payout's reason is a code; one without wording shows as sent. */
function detailText(i: ApiException) {
  const known = i.kind === 'payout_held' && te(`payouts.approvals.reason.${i.detail}`)
  return known ? t(`payouts.approvals.reason.${i.detail}`) : i.detail
}

const reason = (code: string) =>
  te(`payouts.approvals.reason.${code}`)
    ? t(`payouts.approvals.reason.${code}`)
    : t('payouts.approvals.reason.other')
/** A failure reason is shown as is; a plan's detail is its instalment count (in the hint). */
const showDetail = (i: ApiException) =>
  !!i.detail && i.kind !== 'recovery_plan' && i.kind !== 'statement_line'
const status = (i: ApiException) =>
  i.resolution
    ? t(`payouts.approvals.resolution.${i.resolution}`)
    : t(`payouts.approvals.status.${i.kind}`)
function assignee(i: ApiException) {
  if (!i.assignee_id) return t('payouts.approvals.agencyQueue')
  if (i.assignee_id === me.value) return t('payouts.approvals.me')
  return i.assignee_name || members.value.find((m) => m.id === i.assignee_id)?.name || '—'
}

/* ---------------- where an item is fixed ---------------- */

const ownerPage = (i: ApiException, tab: string): RouteLocationRaw | null =>
  i.payee_type === 'owner' && i.payee_id
    ? { name: 'agency.owners.detail', params: { id: i.payee_id }, query: { tab } }
    : null
const advancePage = (i: ApiException): RouteLocationRaw | null =>
  i.payee_id && i.entity_id
    ? { name: 'agency.owners.advance', params: { id: i.payee_id, advanceId: i.entity_id } }
    : null

/**
 * Where an item is looked at: the advance, the plan's review, the owner's
 * bank details or funds, the disbursement, or (for whoever may decide) the
 * statement line's sorting out.
 */
type Target =
  | { to: RouteLocationRaw }
  | { disbursement: string }
  | { funds: string }
  | { plan: ApiException }
  | { sortOut: ApiException }
  | null
function viewTarget(i: ApiException): Target {
  switch (i.kind) {
    case 'statement_line':
      return props.canSortOut && i.entity_id ? { sortOut: i } : null
    case 'advance_approval': {
      const to = advancePage(i)
      return to ? { to } : null
    }
    case 'recovery_plan':
      return i.payee_id && i.entity_id ? { plan: i } : null
    case 'owes_agency':
    case 'waiting_clearance':
      return i.payee_id ? { funds: i.payee_id } : null
    case 'payout_held': {
      const to = ownerPage(i, 'overview')
      return to ? { to } : null
    }
    case 'missing_bank': {
      const to = ownerPage(i, 'bank-accounts')
      return to ? { to } : i.entity_id ? { disbursement: i.entity_id } : null
    }
    default:
      return i.entity_id ? { disbursement: i.entity_id } : null
  }
}
function go(target: Target) {
  if (!target) return
  if ('to' in target) void router.push(target.to)
  else if ('plan' in target) openPlan(target.plan)
  else if ('sortOut' in target) openSortOut(target.sortOut)
  else if ('funds' in target) emit('openFunds', target.funds)
  else emit('openDisbursement', target.disbursement)
}

/** The main button: approve an advance here, else open where the item is fixed. */
function primary(i: ApiException) {
  if (i.kind === 'advance_approval' && props.canAct) {
    decide(i, 'approve')
    return
  }
  go(viewTarget(i))
}
const hasPrimary = (i: ApiException) =>
  section.value !== 'closed' &&
  ((i.kind === 'advance_approval' && props.canAct) || viewTarget(i) !== null)
const primaryLabel = (i: ApiException) =>
  i.kind === 'advance_approval' && !props.canAct
    ? t('payouts.approvals.menu.view')
    : t(`payouts.approvals.primary.${i.kind}`)

/* ---------------- selection ---------------- */

const selected = ref<Set<string>>(new Set())
const selectedItems = computed(() => rows.value.filter((i) => selected.value.has(i.key)))
const allState = computed<boolean | 'indeterminate'>(() => {
  const n = selectedItems.value.length
  return n === 0 ? false : n === rows.value.length ? true : 'indeterminate'
})
function toggle(key: string, on: boolean) {
  const next = new Set(selected.value)
  if (on) next.add(key)
  else next.delete(key)
  selected.value = next
}
function toggleAll(on: boolean) {
  selected.value = on ? new Set(rows.value.map((i) => i.key)) : new Set()
}

/* ---------------- writes ---------------- */

async function refresh() {
  await queryClient.invalidateQueries({ queryKey: payoutKeys.exceptions() })
}

/**
 * One PATCH per item, each on its own: what went through stays done. Says how
 * it went in a toast (the app's one way to report an action).
 */
const run = useMutation({
  mutationFn: async (vars: { items: ApiException[]; action: ExceptionAction }) => {
    const results = await Promise.allSettled(
      vars.items.map((i) => runExceptionAction(i.key, vars.action)),
    )
    const failures = results.flatMap((r, n) =>
      r.status === 'rejected' ? [{ item: vars.items[n]!, error: r.reason as unknown }] : [],
    )
    return { done: vars.items.length - failures.length, failures }
  },
  onSuccess: async ({ done, failures }, { items, action }) => {
    await refresh()
    const verb = action.action === 'unassign' ? 'assign' : action.action
    if (failures.length === 0) {
      selected.value = new Set()
      toast.success(
        items.length === 1
          ? t(`payouts.approvals.done.${verb}`, { name: name(items[0]!) })
          : t(`payouts.approvals.done.${verb}Many`, { count: done }, done),
        { testId: 'approvals-outcome' },
      )
      return
    }
    selected.value = new Set(failures.map((f) => f.item.key))
    toast.error(
      done > 0
        ? t('payouts.approvals.done.partly', { done, failed: failures.length }, failures.length)
        : t(payoutErrorKey(failures[0]!.error, te)),
      {
        testId: 'approvals-outcome',
        description: failures
          .map((f) =>
            t('payouts.batches.result.issueLine', {
              name: name(f.item),
              reason: t(payoutErrorKey(f.error, te)),
            }),
          )
          .join('\n'),
        classes: { description: 'whitespace-pre-line' },
      },
    )
  },
})

function act(items: ApiException[], action: ExceptionAction) {
  if (items.length && !run.isPending.value) run.mutate({ items, action })
}
const assignToMe = (items: ApiException[]) =>
  me.value && act(items, { action: 'assign', assignee_id: me.value })
const resolve = (items: ApiException[]) => act(items.filter(canClose), { action: 'resolve' })
const reopen = (i: ApiException) => act([i], { action: 'reopen' })

/** Reassign: the dialog picks who; one PATCH per item, as above. */
const assignFor = ref<ApiException[]>([])
const assignOpen = ref(false)
function openAssign(items: ApiException[]) {
  assignFor.value = items
  assignOpen.value = true
}
const assignCurrent = computed(() => {
  const ids = new Set(assignFor.value.map((i) => i.assignee_id ?? ''))
  return ids.size === 1 ? [...ids][0] || null : null
})
function onAssign(assigneeId: string | null) {
  const items = assignFor.value
  assignOpen.value = false
  act(items, assigneeId ? { action: 'assign', assignee_id: assigneeId } : { action: 'unassign' })
}

/** Dismiss asks first: the item leaves the queue until its amount changes. */
const dismissFor = ref<ApiException[]>([])
const dismissOpen = computed({
  get: () => dismissFor.value.length > 0,
  set: (value: boolean) => {
    if (!value) dismissFor.value = []
  },
})
function confirmDismiss() {
  const items = dismissFor.value.filter(canClose)
  dismissFor.value = []
  act(items, { action: 'dismiss' })
}

const noteFor = ref<ApiException | null>(null)
const noteOpen = ref(false)
function openNote(i: ApiException) {
  noteFor.value = i
  noteOpen.value = true
}
async function onNoted(cleared: boolean) {
  const item = noteFor.value
  await refresh()
  if (item)
    toast.success(
      t(cleared ? 'payouts.approvals.done.noteCleared' : 'payouts.approvals.done.note', {
        name: name(item),
      }),
      { testId: 'approvals-outcome' },
    )
}

const decision = ref<{ item: ApiException; decision: 'approve' | 'reject' } | null>(null)
const decisionOpen = ref(false)
function decide(item: ApiException, d: 'approve' | 'reject') {
  decision.value = { item, decision: d }
  decisionOpen.value = true
}
async function onDecided(d: 'approve' | 'reject') {
  const item = decision.value?.item
  // Approving pays the advance out: the owner's funds and Payables change too.
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: payoutKeys.all }),
    // Owner advances keeps its own list and totals.
    queryClient.invalidateQueries({ queryKey: ownerKeys.allAdvances() }),
  ])
  if (item)
    toast.success(t(`payouts.approvals.done.${d}`, { name: name(item) }), {
      testId: 'approvals-outcome',
    })
}

/* ---------------- recovery plans and statement lines ---------------- */

const planFor = ref<ApiException | null>(null)
const planOpen = ref(false)
function openPlan(i: ApiException) {
  planFor.value = i
  planOpen.value = true
}
async function onPlanDecided(action: 'approve' | 'reject') {
  const item = planFor.value
  await refresh()
  if (item)
    toast.success(t(`payouts.approvals.done.plan_${action}`, { name: name(item) }), {
      testId: 'approvals-outcome',
    })
}

/** "Set up a recovery plan" for an owner who owes the agency: the owner page's own form. */
const proposeFor = ref<ApiException | null>(null)
const proposeOpen = ref(false)
function openPropose(i: ApiException) {
  propose.reset()
  proposeFor.value = i
  proposeOpen.value = true
}
const propose = useMutation({
  mutationFn: (payload: CreateRecoveryPlanPayload) =>
    createRecoveryPlan(proposeFor.value!.payee_id, payload),
  onSuccess: async () => {
    const item = proposeFor.value
    proposeOpen.value = false
    if (item)
      await queryClient.invalidateQueries({ queryKey: ownerKeys.recoveryPlans(item.payee_id) })
    await refresh()
    if (item)
      toast.success(t('payouts.approvals.done.plan_proposed', { name: name(item) }), {
        testId: 'approvals-outcome',
      })
  },
})
const proposeError = computed(() =>
  propose.error.value ? ownerErrorKey(propose.error.value, 'plan') : null,
)

const sortOutFor = ref<ApiException | null>(null)
const sortOutOpen = ref(false)
function openSortOut(i: ApiException) {
  sortOutFor.value = i
  sortOutOpen.value = true
}
async function onSortedOut(outcome: string) {
  const item = sortOutFor.value
  // What it records changes the owner's funds too.
  await queryClient.invalidateQueries({ queryKey: payoutKeys.all })
  if (item)
    toast.success(
      t('payouts.approvals.done.sortOut', {
        outcome: t(`payouts.approvals.sortOut.outcome.${outcome}`),
      }),
      { testId: 'approvals-outcome' },
    )
}

const emptyText = computed(() => {
  if (narrowed.value) return t('payouts.approvals.empty.filtered')
  if (section.value === 'monitoring') return t('payouts.approvals.empty.monitoring')
  if (section.value === 'closed') return t('payouts.approvals.empty.closed')
  return t('payouts.approvals.empty.queue')
})
</script>

<template>
  <div class="grid gap-4" data-testid="approvals-panel">
    <Card class="gap-0 overflow-hidden py-0" data-testid="approvals-card">
      <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
        <ToggleGroup
          type="single"
          variant="outline"
          :model-value="section"
          :aria-label="t('payouts.approvals.sections.label')"
          data-testid="approvals-sections"
          @update:model-value="setSection"
        >
          <ToggleGroupItem
            v-for="s in EXCEPTION_SECTIONS"
            :key="s"
            :value="s"
            class="gap-1.5 px-3 first:rounded-l-lg! last:rounded-r-lg!"
            :data-testid="`approvals-section-${s}`"
          >
            {{ t(`payouts.approvals.sections.${s}`) }}
            <span class="text-muted-foreground tabular-nums">{{
              formatNumber(sectionCount(s), locale)
            }}</span>
          </ToggleGroupItem>
        </ToggleGroup>
        <div class="ml-auto flex flex-wrap items-center gap-2">
          <FilterPill
            v-model="kind"
            :label="t('payouts.approvals.filters.type')"
            :options="kindOptions"
            data-testid="approvals-kind-filter"
          />
          <FilterPill
            v-model="handler"
            :label="t('payouts.approvals.filters.handler')"
            :options="handlerOptions"
            data-testid="approvals-handler-filter"
          />
        </div>
      </div>

      <Alert
        v-if="section === 'monitoring'"
        class="m-3 w-auto border-violet/30 bg-violet/10 *:[svg]:text-violet"
        data-testid="approvals-monitoring-hint"
      >
        <Info />
        <AlertDescription class="text-foreground">
          {{ t('payouts.approvals.monitoringHint') }}
        </AlertDescription>
      </Alert>

      <Alert
        v-if="failed"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="approvals-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('payouts.approvals.loadFailed') }}
          <Button
            variant="outline"
            size="sm"
            data-testid="approvals-retry"
            @click="section === 'closed' ? closed.refetch() : emit('retry')"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <Empty v-else-if="!pending && rows.length === 0" class="py-14" data-testid="approvals-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <CircleCheck class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">{{ emptyText }}</EmptyTitle>
          <EmptyDescription v-if="narrowed">
            <Button
              variant="outline"
              shape="pill"
              class="mt-2"
              data-testid="approvals-clear-filters"
              @click="clearFilters"
            >
              {{ t('payouts.approvals.empty.clear') }}
            </Button>
          </EmptyDescription>
        </EmptyHeader>
      </Empty>

      <Table v-else :aria-label="t('payouts.approvals.label')" data-testid="approvals-table">
        <TableHeader class="bg-muted/50">
          <TableRow class="hover:bg-transparent">
            <TableHead v-if="canAct" class="w-10 pl-4">
              <Checkbox
                :model-value="allState"
                :disabled="rows.length === 0"
                :aria-label="t('payouts.approvals.table.selectAll')"
                data-testid="approvals-select-all"
                @update:model-value="toggleAll($event === true)"
              />
            </TableHead>
            <TableHead scope="col" class="text-muted-foreground" :class="!canAct && 'pl-4'">
              {{ t('payouts.approvals.table.item') }}
            </TableHead>
            <TableHead scope="col" class="text-right text-muted-foreground">
              {{ t('payouts.approvals.table.amount') }}
            </TableHead>
            <TableHead scope="col" class="hidden text-muted-foreground md:table-cell">
              {{ t('payouts.approvals.table.since') }}
            </TableHead>
            <TableHead scope="col" class="hidden text-muted-foreground lg:table-cell">
              {{ t('payouts.approvals.table.assignee') }}
            </TableHead>
            <TableHead scope="col" class="text-muted-foreground">
              {{ t('payouts.approvals.table.status') }}
            </TableHead>
            <TableHead scope="col" class="pr-4 text-right text-muted-foreground">
              <span class="sr-only">{{ t('payouts.approvals.table.actions') }}</span>
            </TableHead>
          </TableRow>
        </TableHeader>

        <TableBody v-if="pending">
          <TableRow v-for="n in 5" :key="n" data-testid="approvals-row-skeleton">
            <TableCell v-if="canAct" class="pl-4"><Skeleton class="size-4" /></TableCell>
            <TableCell :class="!canAct && 'pl-4'">
              <div class="grid gap-1.5">
                <Skeleton class="h-3 w-24" /><Skeleton class="h-4 w-40" />
                <Skeleton class="h-3 w-52" />
              </div>
            </TableCell>
            <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
            <TableCell class="hidden md:table-cell"><Skeleton class="h-4 w-20" /></TableCell>
            <TableCell class="hidden lg:table-cell"><Skeleton class="h-4 w-24" /></TableCell>
            <TableCell><Skeleton class="h-5 w-28" /></TableCell>
            <TableCell class="pr-4"><Skeleton class="ml-auto h-8 w-28" /></TableCell>
          </TableRow>
        </TableBody>

        <TableBody v-else>
          <TableRow
            v-for="i in rows"
            :key="i.key"
            :data-state="selected.has(i.key) ? 'selected' : undefined"
            :data-testid="`approvals-row-${i.key}`"
          >
            <TableCell v-if="canAct" class="w-10 pl-4 align-top">
              <Checkbox
                class="mt-0.5"
                :model-value="selected.has(i.key)"
                :aria-label="t('payouts.approvals.table.selectRow', { name: name(i) })"
                :data-testid="`approvals-select-${i.key}`"
                @update:model-value="toggle(i.key, $event === true)"
              />
            </TableCell>
            <TableCell class="align-top whitespace-normal" :class="!canAct && 'pl-4'">
              <div class="grid max-w-md min-w-56 gap-0.5">
                <span
                  class="text-xs font-medium"
                  :class="{
                    'text-warning': exceptionVariant(i.kind) === 'warning',
                    'text-violet': exceptionVariant(i.kind) === 'violet',
                    'text-info': exceptionVariant(i.kind) === 'info',
                    'text-destructive': exceptionVariant(i.kind) === 'destructive',
                    'text-muted-foreground': exceptionVariant(i.kind) === 'muted',
                  }"
                >
                  {{ t(`payouts.approvals.kind.${i.kind}`) }}
                </span>
                <span class="font-medium" :data-testid="`approvals-name-${i.key}`">{{
                  name(i)
                }}</span>
                <span class="text-xs text-muted-foreground">
                  {{ hint(i) }}
                  <template v-if="i.reference">
                    <template v-if="hint(i)"> · </template>
                    <Button
                      v-if="i.batch_id"
                      variant="link"
                      size="xs"
                      class="h-auto p-0 font-mono text-xs"
                      :data-testid="`approvals-batch-${i.key}`"
                      @click="emit('viewBatch', i.batch_id)"
                      >{{ i.reference }}</Button
                    >
                    <span v-else class="font-mono">{{ i.reference }}</span>
                  </template>
                </span>
                <span v-if="i.kind === 'statement_line'" class="text-xs text-warning">
                  {{ reason(i.detail) }}
                </span>
                <span
                  v-else-if="showDetail(i)"
                  class="text-xs text-destructive"
                  :data-testid="`approvals-detail-${i.key}`"
                  >{{ detailText(i) }}</span
                >
                <span
                  v-if="i.note"
                  class="mt-1 flex items-start gap-1 text-xs text-muted-foreground"
                  :data-testid="`approvals-note-${i.key}`"
                >
                  <MessageSquareText class="mt-px size-3.5 shrink-0" aria-hidden="true" />
                  <span>
                    {{ i.note }}<template v-if="i.note_by"> — {{ i.note_by }}</template>
                  </span>
                </span>
              </div>
            </TableCell>
            <TableCell
              class="text-right align-top font-medium whitespace-nowrap tabular-nums"
              :data-testid="`approvals-amount-${i.key}`"
            >
              {{ money(i) }}
            </TableCell>
            <TableCell class="hidden align-top text-muted-foreground md:table-cell">
              {{ i.since ? formatDate(i.since, locale) : '—' }}
            </TableCell>
            <TableCell
              class="hidden align-top lg:table-cell"
              :data-testid="`approvals-assignee-${i.key}`"
            >
              {{ assignee(i) }}
            </TableCell>
            <TableCell class="align-top">
              <Badge
                :variant="i.resolution ? 'muted' : exceptionVariant(i.kind)"
                :data-testid="`approvals-status-${i.key}`"
              >
                {{ status(i) }}
              </Badge>
            </TableCell>
            <TableCell class="pr-4 text-right align-top">
              <div class="flex items-center justify-end gap-1.5">
                <Button
                  v-if="hasPrimary(i)"
                  size="sm"
                  shape="pill"
                  :variant="i.group === 'monitoring' ? 'outline' : 'default'"
                  class="px-3"
                  :data-testid="`approvals-primary-${i.key}`"
                  @click="primary(i)"
                >
                  {{ primaryLabel(i) }}
                </Button>
                <DropdownMenu>
                  <DropdownMenuTrigger as-child>
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      :aria-label="t('payouts.approvals.menu.label', { name: name(i) })"
                      :data-testid="`approvals-menu-${i.key}`"
                    >
                      <Ellipsis />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end" class="min-w-52">
                    <DropdownMenuItem
                      v-if="viewTarget(i)"
                      :data-testid="`approvals-view-${i.key}`"
                      @select="go(viewTarget(i))"
                    >
                      <Eye />{{ t('payouts.approvals.menu.view') }}
                    </DropdownMenuItem>
                    <template v-if="section !== 'closed'">
                      <DropdownMenuItem
                        v-if="i.kind === 'owes_agency' && canProposePlan && i.payee_id"
                        :data-testid="`approvals-recovery-${i.key}`"
                        @select="openPropose(i)"
                      >
                        <CalendarClock />{{ t('payouts.approvals.menu.recoveryPlan') }}
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        v-if="i.kind === 'advance_approval' && canAct"
                        variant="destructive"
                        :data-testid="`approvals-reject-${i.key}`"
                        @select="decide(i, 'reject')"
                      >
                        <XCircle />{{ t('payouts.approvals.menu.reject') }}
                      </DropdownMenuItem>
                      <template v-if="canAct">
                        <DropdownMenuItem
                          v-if="me && i.assignee_id !== me"
                          :data-testid="`approvals-assign-me-${i.key}`"
                          @select="assignToMe([i])"
                        >
                          <UserRound />{{ t('payouts.approvals.menu.assignMe') }}
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          :data-testid="`approvals-reassign-${i.key}`"
                          @select="openAssign([i])"
                        >
                          <UsersRound />{{ t('payouts.approvals.menu.reassign') }}
                        </DropdownMenuItem>
                      </template>
                    </template>
                    <DropdownMenuItem
                      v-if="canAct"
                      :data-testid="`approvals-note-action-${i.key}`"
                      @select="openNote(i)"
                    >
                      <MessageSquareText />{{
                        i.note
                          ? t('payouts.approvals.menu.editNote')
                          : t('payouts.approvals.menu.addNote')
                      }}
                    </DropdownMenuItem>
                    <template v-if="canAct && section !== 'closed' && canClose(i)">
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        :data-testid="`approvals-resolve-${i.key}`"
                        @select="resolve([i])"
                      >
                        <Check />{{ t('payouts.approvals.menu.resolve') }}
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        variant="destructive"
                        :data-testid="`approvals-dismiss-${i.key}`"
                        @select="dismissFor = [i]"
                      >
                        <Trash2 />{{ t('payouts.approvals.menu.dismiss') }}
                      </DropdownMenuItem>
                    </template>
                    <DropdownMenuItem
                      v-if="canAct && section === 'closed'"
                      :data-testid="`approvals-reopen-${i.key}`"
                      @select="reopen(i)"
                    >
                      <RotateCcw />{{ t('payouts.approvals.menu.reopen') }}
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </Card>

    <!-- What to do with the ticked items. -->
    <div
      v-if="canAct && selectedItems.length > 0"
      class="sticky bottom-4 z-10 flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-background px-4 py-3 shadow-lg"
      data-testid="approvals-bulk"
    >
      <span class="text-sm font-medium">{{
        t('payouts.approvals.bulk.selected', { count: selectedItems.length }, selectedItems.length)
      }}</span>
      <div class="flex flex-wrap gap-2">
        <Button
          v-if="section !== 'closed' && me"
          variant="outline"
          shape="pill"
          :disabled="run.isPending.value"
          data-testid="approvals-bulk-assign-me"
          @click="assignToMe(selectedItems)"
        >
          {{ t('payouts.approvals.menu.assignMe') }}
        </Button>
        <Button
          v-if="section !== 'closed'"
          variant="outline"
          shape="pill"
          :disabled="run.isPending.value"
          data-testid="approvals-bulk-reassign"
          @click="openAssign(selectedItems)"
        >
          {{ t('payouts.approvals.menu.reassign') }}
        </Button>
        <Button
          v-if="section !== 'closed'"
          shape="pill"
          :disabled="run.isPending.value || !selectedItems.some(canClose)"
          data-testid="approvals-bulk-resolve"
          @click="resolve(selectedItems)"
        >
          {{ t('payouts.approvals.menu.resolve') }}
        </Button>
        <Button
          v-else
          shape="pill"
          :disabled="run.isPending.value"
          data-testid="approvals-bulk-reopen"
          @click="act(selectedItems, { action: 'reopen' })"
        >
          {{ t('payouts.approvals.menu.reopen') }}
        </Button>
      </div>
    </div>

    <ExceptionAssignDialog
      v-if="assignOpen"
      v-model:open="assignOpen"
      :count="assignFor.length"
      :current="assignCurrent"
      :members="members"
      :me="me"
      :pending="run.isPending.value"
      @submit="onAssign"
    />
    <ExceptionNoteDialog
      v-if="noteOpen && noteFor"
      v-model:open="noteOpen"
      :item="noteFor"
      :name="name(noteFor)"
      @done="onNoted"
    />
    <AdvanceDecisionDialog
      v-if="decisionOpen && decision"
      v-model:open="decisionOpen"
      :item="decision.item"
      :decision="decision.decision"
      :name="name(decision.item)"
      @done="onDecided"
    />

    <RecoveryPlanReviewDialog
      v-if="planOpen && planFor"
      v-model:open="planOpen"
      :item="planFor"
      :name="name(planFor)"
      :can-decide="canDecidePlan"
      @done="onPlanDecided"
    />
    <OwnerRecoveryPlanDialog
      v-if="proposeFor"
      v-model:open="proposeOpen"
      :pending="propose.isPending.value"
      :error-key="proposeError"
      :owed="proposeFor.amount"
      :currency="proposeFor.currency"
      @submit="propose.mutate($event)"
    />
    <SortOutSheet
      v-if="sortOutOpen && sortOutFor"
      v-model:open="sortOutOpen"
      :item="sortOutFor"
      :owner-name="titledName(t, sortOutFor.payee_name, sortOutFor.payee_salutation)"
      @done="onSortedOut"
    />

    <AlertDialog v-model:open="dismissOpen">
      <AlertDialogContent class="sm:max-w-md" data-testid="approvals-dismiss-dialog">
        <AlertDialogHeader>
          <AlertDialogTitle>{{ t('payouts.approvals.dismiss.title') }}</AlertDialogTitle>
          <AlertDialogDescription>
            {{
              t(
                'payouts.approvals.dismiss.description',
                { count: dismissFor.length },
                dismissFor.length,
              )
            }}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel class="rounded-full">{{ t('common.cancel') }}</AlertDialogCancel>
          <Button
            variant="destructive"
            class="rounded-full"
            data-testid="approvals-dismiss-confirm"
            @click="confirmDismiss"
          >
            {{ t('payouts.approvals.menu.dismiss') }}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>
