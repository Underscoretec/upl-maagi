<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { CircleAlert, FilePlus2, Filter, FileText, LoaderCircle, Search, Send } from '@lucide/vue'
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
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
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useToast } from '@/composables/useToast'
import { formatMonth } from '@/lib/format'
import {
  ESTIMATE_LIMIT,
  approveStatement,
  generateOwnerStatement,
  generateStatementMonth,
  getStatementEstimates,
  getStatementMonth,
  openStatementReview,
  sendReadyStatements,
  sendStatement,
  statementErrorKey,
  statementKeys,
} from '../api'
import MonthPicker from '../components/MonthPicker.vue'
import OwnerStatementsTable from '../components/OwnerStatementsTable.vue'
import RenterStatementsKpiStrip from '../components/RenterStatementsKpiStrip.vue'
import RenterStatementsTable from '../components/RenterStatementsTable.vue'
import StatementPdfDialog from '../components/StatementPdfDialog.vue'
import StatementPreviewSheet from '../components/StatementPreviewSheet.vue'
import StatementReasonDialog from '../components/StatementReasonDialog.vue'
import StatementsKpiStrip from '../components/StatementsKpiStrip.vue'
import { useRenterStatements } from '../composables/useRenterStatements'
import { bucketOf, currentMonth, isPickableMonth, monthRange, ownerName } from '../display'
import {
  RENTER_BUCKETS,
  STATEMENT_BUCKETS,
  STATEMENT_TABS,
  type OwnerMonthRow,
  type RenterBucket,
  type StatementAction,
  type StatementBucket,
  type StatementTab,
} from '../types'

/**
 * Finance › Statements, one tab per party (old app: Owners and Renters).
 * Owners: every active owner for a month with the state of their statement. Generate the month's statements
 * (all owners, or the ones ticked), approve those held for review, send the
 * ready ones by email, and correct a statement (back to review, or amend one
 * already sent). Renters: every active lease with what its renter owes today,
 * opening the renter's account statement. The tab, the month, the card filter
 * and the search are in the address.
 * Everything here needs agency_financials:view (the page's permission).
 */

const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const queryClient = useQueryClient()
const toast = useToast()

const single = (value: unknown) => (Array.isArray(value) ? value[0] : value)
function setQuery(patch: Record<string, string | undefined>) {
  const query = { ...route.query }
  for (const [key, value] of Object.entries(patch)) {
    if (value) query[key] = value
    else delete query[key]
  }
  void router.replace({ query })
}

/** ?tab=renter opens Renters; anything else Owners (as in the old app). */
const tab = computed<StatementTab>({
  get: () => {
    const raw = String(single(route.query.tab) ?? '')
    return (STATEMENT_TABS as readonly string[]).includes(raw) ? (raw as StatementTab) : 'owner'
  },
  // Each tab has its own filters: the card filter, search and page start again.
  set: (value) =>
    setQuery({
      tab: value === 'owner' ? undefined : value,
      status: undefined,
      q: undefined,
      page: undefined,
    }),
})

const latest = currentMonth()
const period = computed<string>({
  get: () => {
    const raw = single(route.query.month)
    return isPickableMonth(raw, latest) ? raw : latest
  },
  set: (value) => setQuery({ month: value === latest ? undefined : value, page: undefined }),
})
const bucket = computed<StatementBucket | null>({
  get: () => {
    if (tab.value !== 'owner') return null
    const raw = String(single(route.query.status) ?? '')
    return (STATEMENT_BUCKETS as readonly string[]).includes(raw) ? (raw as StatementBucket) : null
  },
  set: (value) => setQuery({ status: value ?? undefined, page: undefined }),
})
const searchText = computed({
  get: () => String(single(route.query.q) ?? ''),
  set: (value: string) => setQuery({ q: value.trim() ? value : undefined, page: undefined }),
})
const search = refDebounced(searchText, 200)
const renterBucket = computed<RenterBucket | null>({
  get: () => {
    if (tab.value !== 'renter') return null
    const raw = String(single(route.query.status) ?? '')
    return (RENTER_BUCKETS as readonly string[]).includes(raw) ? (raw as RenterBucket) : null
  },
  set: (value) => setQuery({ status: value ?? undefined, page: undefined }),
})

const PAGE_SIZES = [25, 50, 100] as const
const page = computed<number>({
  get: () => Math.max(1, Number(single(route.query.page)) || 1),
  set: (value) => setQuery({ page: value > 1 ? String(value) : undefined }),
})
const pageSize = ref<number>(PAGE_SIZES[0])

/** The month inside a sentence: "décembre 2026" stays lower-case in French. */
const monthLabel = computed(() => formatMonth(period.value, locale.value))

/* ---------------- the month ---------------- */

const month = useQuery({
  queryKey: computed(() => statementKeys.month(period.value)),
  queryFn: ({ signal }) => getStatementMonth(period.value, signal),
  placeholderData: keepPreviousData,
  enabled: computed(() => tab.value === 'owner'),
})
const rows = computed(() => month.data.value?.owners ?? [])

/**
 * ?owner=<id>, from the Payment center's History: once the month is read, the
 * owner's code (or name) goes in the search, so the list shows that owner and
 * the search can be cleared as usual. An owner not on the month's list (not
 * active) is said in a toast.
 */
watch(
  [() => single(route.query.owner), () => month.data.value?.period],
  ([owner, readFor]) => {
    if (typeof owner !== 'string' || !owner || tab.value !== 'owner') return
    if (readFor !== period.value) return
    const row = rows.value.find((r) => r.owner_id === owner)
    const q = row ? row.owner_code || row.owner_name?.trim() : ''
    setQuery({ owner: undefined, q: q || searchText.value || undefined, page: undefined })
    if (!row)
      toast.warning(t('statements.ownerNotListed', { month: monthLabel.value }), {
        testId: 'statements-outcome',
      })
  },
  { immediate: true },
)
/** The previous month's rows stay on screen while the new month loads. */
const stale = computed(() => !!month.data.value && month.data.value.period !== period.value)

const counts = computed(() => {
  const out: Record<StatementBucket, number> = { none: 0, review: 0, ready: 0, sent: 0 }
  if (!stale.value) for (const row of rows.value) out[bucketOf(row)]++
  return out
})

const normalize = (value: string) =>
  value
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
const visible = computed(() => {
  const q = normalize(search.value.trim())
  return rows.value.filter((row) => {
    if (bucket.value && bucketOf(row) !== bucket.value) return false
    if (!q) return true
    return [row.owner_name, row.owner_code, row.statement?.statement_number ?? ''].some((v) =>
      normalize(v ?? '').includes(q),
    )
  })
})
/* ---------------- renters ---------------- */

const renters = useRenterStatements({
  enabled: computed(() => tab.value === 'renter'),
  search,
  bucket: renterBucket,
})

const shownCount = computed(() =>
  tab.value === 'renter' ? renters.visible.value.length : visible.value.length,
)
const totalPages = computed(() => Math.max(1, Math.ceil(shownCount.value / pageSize.value)))
function pageOf<T>(list: T[]): T[] {
  const current = Math.min(page.value, totalPages.value)
  return list.slice((current - 1) * pageSize.value, current * pageSize.value)
}
const pageRows = computed(() => pageOf(visible.value))
const renterPageRows = computed(() => pageOf(renters.visible.value))
watch(pageSize, () => (page.value = 1))

/* ---------------- figures for owners without a statement ---------------- */

const estimateIds = computed(() =>
  stale.value
    ? []
    : pageRows.value
        .filter((r) => !r.statement)
        .map((r) => r.owner_id)
        .slice(0, ESTIMATE_LIMIT),
)
const estimates = useQuery({
  queryKey: computed(() => statementKeys.estimates(period.value, estimateIds.value)),
  queryFn: ({ signal }) => getStatementEstimates(period.value, estimateIds.value, signal),
  enabled: computed(() => estimateIds.value.length > 0),
  // Figures stay "—" when they cannot be computed; the preview still shows them.
  retry: false,
})

/* ---------------- selection ---------------- */

const selected = shallowRef<ReadonlySet<string>>(new Set())
watch(period, () => (selected.value = new Set()))
function toggle(ownerId: string, on: boolean) {
  const next = new Set(selected.value)
  if (on) next.add(ownerId)
  else next.delete(ownerId)
  selected.value = next
}
function toggleAll(on: boolean) {
  const next = new Set(selected.value)
  for (const row of pageRows.value) {
    if (row.statement) continue
    if (on) next.add(row.owner_id)
    else next.delete(row.owner_id)
  }
  selected.value = next
}
/** Owners ticked that still have no statement. */
const ticked = computed(() =>
  rows.value.filter((r) => !r.statement && selected.value.has(r.owner_id)).map((r) => r.owner_id),
)

/* ---------------- actions ---------------- */

const refresh = () => queryClient.invalidateQueries({ queryKey: statementKeys.all })
const fail = (error: unknown) =>
  toast.error(t(statementErrorKey(error, te)), { testId: 'statements-outcome' })

const generateAll = useMutation({
  mutationFn: () => generateStatementMonth(period.value, ticked.value),
  onSuccess: (run) => {
    selected.value = new Set()
    const message = t(
      'statements.done.generated',
      { count: run.generated, ready: run.ready_to_send, review: run.needs_review },
      run.generated,
    )
    const notes = [
      run.skipped ? t('statements.done.skipped', { count: run.skipped }, run.skipped) : '',
      run.failed ? t('statements.done.generateFailed', { count: run.failed }, run.failed) : '',
    ].filter(Boolean)
    const show = run.failed ? toast.warning : toast.success
    show(message, {
      testId: 'statements-outcome',
      ...(notes.length ? { description: notes.join('\n') } : {}),
    })
  },
  onError: fail,
  onSettled: refresh,
})

const sendConfirm = ref<{ row: OwnerMonthRow } | 'all' | null>(null)
const readyCount = computed(() => counts.value.ready)
const sendAll = useMutation({
  mutationFn: () => sendReadyStatements(period.value),
  onSuccess: (run) => {
    const notes = [
      run.no_email ? t('statements.done.noEmail', { count: run.no_email }, run.no_email) : '',
      run.failed ? t('statements.done.sendFailed', { count: run.failed }, run.failed) : '',
    ].filter(Boolean)
    const show = run.failed || run.no_email ? toast.warning : toast.success
    show(t('statements.done.sent', { count: run.sent }, run.sent), {
      testId: 'statements-outcome',
      ...(notes.length ? { description: notes.join('\n') } : {}),
    })
  },
  onError: fail,
  onSettled: refresh,
})

type RowAction = 'generate' | 'openReview' | 'approve' | 'send'
const rowAction = useMutation({
  mutationFn: ({ action, row }: { action: RowAction; row: OwnerMonthRow }) => {
    const id = row.statement?.id ?? ''
    switch (action) {
      case 'generate':
        return generateOwnerStatement(row.owner_id, monthRange(period.value))
      case 'openReview':
        return openStatementReview(row.owner_id, id)
      case 'approve':
        return approveStatement(row.owner_id, id)
      case 'send':
        return sendStatement(row.owner_id, id)
    }
  },
  onSuccess: (_data, { action, row }) => {
    if (action === 'generate') preview.value = null
    toast.success(t(`statements.done.${action}`, { name: ownerName(t, row) }), {
      testId: 'statements-outcome',
    })
  },
  onError: fail,
  onSettled: refresh,
})
const busy = computed(
  () => generateAll.isPending.value || sendAll.isPending.value || rowAction.isPending.value,
)

/* ---------------- windows ---------------- */

const preview = ref<OwnerMonthRow | null>(null)
const pdf = ref<OwnerMonthRow | null>(null)
const reason = ref<{ row: OwnerMonthRow; mode: 'backToReview' | 'amend' } | null>(null)

function onAction(action: StatementAction, row: OwnerMonthRow) {
  if (busy.value && action !== 'pdf' && action !== 'preview' && action !== 'review') return
  switch (action) {
    case 'preview':
      preview.value = row
      return
    case 'pdf':
      pdf.value = row
      return
    case 'review':
      if (row.statement)
        void router.push({
          name: 'agency.statements.review',
          params: { ownerId: row.owner_id, statementId: row.statement.id },
        })
      return
    case 'backToReview':
    case 'amend':
      reason.value = { row, mode: action }
      return
    case 'send':
      sendConfirm.value = { row }
      return
    default:
      rowAction.mutate({ action, row })
  }
}
function confirmSend() {
  const target = sendConfirm.value
  sendConfirm.value = null
  if (target === 'all') sendAll.mutate()
  else if (target) rowAction.mutate({ action: 'send', row: target.row })
}
function onReasonDone() {
  const target = reason.value
  if (target) {
    toast.success(t(`statements.${target.mode}.done`, { name: ownerName(t, target.row) }), {
      testId: 'statements-outcome',
    })
  }
  void refresh()
}

const narrowed = computed(() => !!(bucket.value || renterBucket.value || search.value.trim()))
function clearFilters() {
  setQuery({ status: undefined, q: undefined, page: undefined })
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="statements-view">
    <h1 class="sr-only">{{ t('agency.nav.pages.statements') }}</h1>

    <StatementsKpiStrip
      v-if="tab === 'owner'"
      :counts="counts"
      :loading="month.isPending.value || stale"
      :active="bucket"
      @toggle="bucket = bucket === $event ? null : $event"
    />
    <RenterStatementsKpiStrip
      v-else
      :counts="renters.counts.value"
      :owed="renters.owed.value"
      :loading="renters.query.isPending.value"
      :active="renterBucket"
      @toggle="renterBucket = renterBucket === $event ? null : $event"
    />

    <Tabs v-model="tab" class="gap-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <TabsList variant="pill" class="h-auto!" :aria-label="t('statements.tabs.label')">
            <TabsTrigger
              v-for="id in STATEMENT_TABS"
              :key="id"
              :value="id"
              class="flex-none rounded-full px-4 py-1.5 text-[0.8125rem] data-active:bg-background"
              :data-testid="`statements-tab-${id}`"
            >
              {{ t(`statements.tabs.${id}`) }}
            </TabsTrigger>
          </TabsList>
          <MonthPicker v-if="tab === 'owner'" v-model="period" />
          <InputGroup class="h-9 w-full rounded-full sm:w-64">
            <InputGroupAddon>
              <Search aria-hidden="true" />
            </InputGroupAddon>
            <InputGroupInput
              v-model="searchText"
              type="search"
              :aria-label="
                tab === 'owner' ? t('statements.search') : t('statements.renters.search')
              "
              :placeholder="
                tab === 'owner'
                  ? t('statements.searchPlaceholder')
                  : t('statements.renters.searchPlaceholder')
              "
              data-testid="statements-search"
            />
          </InputGroup>
        </div>
        <div v-if="tab === 'owner'" class="flex flex-wrap items-center gap-2">
          <Button
            variant="outline-primary"
            shape="pill"
            size="lg"
            class="px-3"
            :disabled="busy || stale || counts.none === 0"
            data-testid="statements-generate"
            @click="generateAll.mutate()"
          >
            <LoaderCircle
              v-if="generateAll.isPending.value"
              class="animate-spin"
              aria-hidden="true"
            />
            <FilePlus2 v-else />
            {{
              ticked.length
                ? t('statements.generateSelected', { count: ticked.length }, ticked.length)
                : t('statements.generateAll')
            }}
          </Button>
          <Button
            shape="pill"
            size="lg"
            class="px-3"
            :disabled="busy || stale || readyCount === 0"
            data-testid="statements-send-ready"
            @click="sendConfirm = 'all'"
          >
            <LoaderCircle v-if="sendAll.isPending.value" class="animate-spin" aria-hidden="true" />
            <Send v-else />
            {{ t('statements.sendReady', { count: readyCount }, readyCount) }}
          </Button>
        </div>
      </div>

      <TabsContent value="owner">
        <Card class="gap-0 overflow-hidden py-0" data-testid="statements-panel">
          <div
            class="border-b px-4 py-2.5 text-xs text-muted-foreground"
            data-testid="statements-hint"
          >
            {{ t('statements.hint', { month: monthLabel }) }}
          </div>

          <Alert
            v-if="month.isError.value"
            variant="destructive"
            role="alert"
            class="m-3 w-auto"
            data-testid="statements-error"
          >
            <CircleAlert />
            <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
              {{ t(statementErrorKey(month.error.value, te)) }}
              <Button
                variant="outline"
                size="sm"
                data-testid="statements-retry"
                @click="month.refetch()"
              >
                {{ t('common.retry') }}
              </Button>
            </AlertDescription>
          </Alert>
          <Empty
            v-else-if="!month.isPending.value && !stale && visible.length === 0"
            class="py-14"
            data-testid="statements-empty"
          >
            <EmptyHeader>
              <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
                <FileText class="size-6" aria-hidden="true" />
              </EmptyMedia>
              <EmptyTitle class="text-base">
                {{ narrowed ? t('statements.empty.filtered') : t('statements.empty.title') }}
              </EmptyTitle>
              <EmptyDescription v-if="!narrowed">{{ t('statements.empty.hint') }}</EmptyDescription>
            </EmptyHeader>
            <EmptyContent v-if="narrowed">
              <Button
                variant="outline"
                shape="pill"
                data-testid="statements-clear-filters"
                @click="clearFilters"
              >
                <Filter />
                {{ t('statements.empty.clear') }}
              </Button>
            </EmptyContent>
          </Empty>
          <template v-else>
            <OwnerStatementsTable
              :rows="pageRows"
              :estimates="estimates.data.value ?? {}"
              :selected="selected"
              :loading="month.isPending.value || stale"
              :busy="busy"
              @toggle="toggle"
              @toggle-all="toggleAll"
              @action="onAction"
            />
            <div v-if="!month.isPending.value && !stale" class="border-t px-4 py-3">
              <ListPagination
                :page="Math.min(page, totalPages)"
                :page-size="pageSize"
                :total="visible.length"
                :total-pages="totalPages"
                :page-sizes="PAGE_SIZES"
                @update:page="page = $event"
                @update:page-size="pageSize = $event"
              />
            </div>
          </template>
        </Card>
      </TabsContent>

      <TabsContent value="renter">
        <Card class="gap-0 overflow-hidden py-0" data-testid="renter-statements-panel">
          <div class="border-b px-4 py-2.5 text-xs text-muted-foreground">
            {{ t('statements.renters.hint') }}
          </div>
          <Alert
            v-if="renters.query.isError.value"
            variant="destructive"
            role="alert"
            class="m-3 w-auto"
            data-testid="renter-statements-error"
          >
            <CircleAlert />
            <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
              {{ t(statementErrorKey(renters.query.error.value, te)) }}
              <Button variant="outline" size="sm" @click="renters.query.refetch()">
                {{ t('common.retry') }}
              </Button>
            </AlertDescription>
          </Alert>
          <Empty
            v-else-if="!renters.query.isPending.value && renters.visible.value.length === 0"
            class="py-14"
            data-testid="renter-statements-empty"
          >
            <EmptyHeader>
              <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
                <FileText class="size-6" aria-hidden="true" />
              </EmptyMedia>
              <EmptyTitle class="text-base">
                {{ narrowed ? t('statements.empty.filtered') : t('statements.renters.empty') }}
              </EmptyTitle>
            </EmptyHeader>
            <EmptyContent v-if="narrowed">
              <Button variant="outline" shape="pill" @click="clearFilters">
                <Filter />
                {{ t('statements.empty.clear') }}
              </Button>
            </EmptyContent>
          </Empty>
          <template v-else>
            <RenterStatementsTable
              :rows="renterPageRows"
              :loading="renters.query.isPending.value"
            />
            <div v-if="!renters.query.isPending.value" class="border-t px-4 py-3">
              <ListPagination
                :page="Math.min(page, totalPages)"
                :page-size="pageSize"
                :total="renters.visible.value.length"
                :total-pages="totalPages"
                :page-sizes="PAGE_SIZES"
                @update:page="page = $event"
                @update:page-size="pageSize = $event"
              />
            </div>
          </template>
        </Card>
      </TabsContent>
    </Tabs>

    <StatementPreviewSheet
      v-if="preview"
      :open="!!preview"
      :owner-id="preview.owner_id"
      :name="ownerName(t, preview)"
      :period="period"
      :generating="rowAction.isPending.value"
      @update:open="!$event && (preview = null)"
      @generate="preview && onAction('generate', preview)"
    />
    <StatementPdfDialog
      v-if="pdf?.statement"
      :open="!!pdf"
      :owner-id="pdf.owner_id"
      :statement="pdf.statement"
      :name="ownerName(t, pdf)"
      @update:open="!$event && (pdf = null)"
    />
    <StatementReasonDialog
      v-if="reason?.row.statement"
      :open="!!reason"
      :mode="reason.mode"
      :owner-id="reason.row.owner_id"
      :statement="reason.row.statement"
      :name="ownerName(t, reason.row)"
      @update:open="!$event && (reason = null)"
      @done="onReasonDone"
    />

    <AlertDialog :open="!!sendConfirm" @update:open="!$event && (sendConfirm = null)">
      <AlertDialogContent class="sm:max-w-md" data-testid="statements-send-dialog">
        <AlertDialogHeader>
          <AlertDialogTitle>
            {{
              sendConfirm === 'all'
                ? t('statements.sendConfirm.allTitle', { count: readyCount }, readyCount)
                : t('statements.sendConfirm.oneTitle')
            }}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {{
              sendConfirm === 'all'
                ? t('statements.sendConfirm.allDescription', { month: monthLabel })
                : sendConfirm
                  ? t('statements.sendConfirm.oneDescription', {
                      name: ownerName(t, sendConfirm.row),
                      number: sendConfirm.row.statement?.statement_number ?? '',
                    })
                  : ''
            }}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel class="rounded-full">{{ t('common.cancel') }}</AlertDialogCancel>
          <Button class="rounded-full" data-testid="statements-send-confirm" @click="confirmSend">
            <Send />
            {{ t('statements.sendConfirm.confirm') }}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>
