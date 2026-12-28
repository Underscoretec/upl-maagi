<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowLeft, BookOpen, CircleAlert, Info } from '@lucide/vue'
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { titledName } from '@/features/payouts/display'
import { isApiError } from '@/lib/api/errors'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import {
  getAccount,
  ledgerErrorKey,
  ledgerKeys,
  listAccountEntries,
  settleRenterAccount,
} from '../api'
import AccountEntries from '../components/AccountEntries.vue'
import EntryFiltersBar, { type EntryFilterPatch } from '../components/EntryFiltersBar.vue'
import SettlementDialog from '../components/SettlementDialog.vue'
import TransactionLegsDialog from '../components/TransactionLegsDialog.vue'
import {
  balanceTone,
  ownerStatusVariant,
  renterStatusVariant,
  statusLabel,
  totalsByType,
} from '../display'
import type { AccountType, EntryFilters, OwnerAccount, RenterAccount } from '../types'

/**
 * One renter or owner account's ledger (old app: Account detail): who it is,
 * the balance now, and every entry with the balance after it, filtered as on
 * the agency tab (in the URL). A renter's settlement is started, completed or
 * sent to collections from here by a user with financial:update.
 */
const props = defineProps<{ type: string; id: string }>()

const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

const kind = computed<AccountType>(() => (props.type === 'owner' ? 'owner' : 'renter'))
const PAGE_SIZES = [10, 20, 50]
const single = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const text = (key: string) => String(single(route.query[key]) ?? '')
const isDay = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value)
const amountOf = (key: string) => {
  const raw = text(key)
  const value = Number(raw)
  return raw !== '' && Number.isFinite(value) && value >= 0 ? value : undefined
}
function setQuery(patch: Record<string, string | number | undefined>, keepPage = false) {
  const query = { ...route.query }
  for (const [key, value] of Object.entries(patch)) {
    if (value === undefined || value === '') delete query[key]
    else query[key] = String(value)
  }
  if (!keepPage) delete query.page
  void router.replace({ query })
}

/* ---------------- the account ---------------- */

const account = useQuery({
  queryKey: computed(() => ledgerKeys.account(kind.value, props.id)),
  queryFn: ({ signal }) => getAccount<RenterAccount | OwnerAccount>(kind.value, props.id, signal),
})
const renter = computed(() =>
  kind.value === 'renter' ? (account.data.value as RenterAccount | undefined) : undefined,
)
const owner = computed(() =>
  kind.value === 'owner' ? (account.data.value as OwnerAccount | undefined) : undefined,
)
const name = computed(() => {
  if (renter.value) return titledName(t, renter.value.renter_name, renter.value.renter_salutation)
  if (owner.value) return titledName(t, owner.value.owner_name, owner.value.owner_salutation)
  return ''
})
const email = computed(() => renter.value?.renter_email ?? owner.value?.owner_email ?? '')
const notFound = computed(() => {
  const error = account.error.value
  return isApiError(error) && (error.status === 404 || error.status === 400)
})

/* ---------------- the entries ---------------- */

const page = computed({
  get: () => Math.max(1, Number.parseInt(text('page'), 10) || 1),
  set: (value: number) => setQuery({ page: value > 1 ? value : undefined }, true),
})
const pageSize = ref(20)
watch(pageSize, () => setQuery({}))
const searchText = ref(text('q'))
const searchDebounced = refDebounced(searchText, 250)
watch(searchDebounced, (value) => {
  if (value.trim() !== text('q')) setQuery({ q: value.trim() || undefined })
})

const from = computed(() => (isDay(text('from')) ? text('from') : ''))
const to = computed(() => (isDay(text('to')) ? text('to') : ''))
const badRange = computed(() => !!from.value && !!to.value && from.value > to.value)
const filters = computed<EntryFilters>(() => ({
  from: from.value,
  to: to.value,
  category: text('cat'),
  entryType: text('type'),
  sourceType: kind.value === 'owner' ? text('src') : '',
  search: text('q'),
  propertyCode: text('pcode'),
  counterparty: text('cp'),
  amountMin: amountOf('min'),
  amountMax: amountOf('max'),
  page: page.value,
  pageSize: pageSize.value,
}))
function onFilters(patch: EntryFilterPatch) {
  const map: Record<string, string> = {
    from: 'from',
    to: 'to',
    category: 'cat',
    entryType: 'type',
    sourceType: 'src',
    search: 'q',
    propertyCode: 'pcode',
    counterparty: 'cp',
    amountMin: 'min',
    amountMax: 'max',
  }
  const query: Record<string, string | number | undefined> = {}
  for (const [key, value] of Object.entries(patch)) query[map[key]!] = value as string | number
  setQuery(query)
}
const narrowed = computed(() => {
  const f = filters.value
  return !!(
    f.from ||
    f.to ||
    f.category ||
    f.entryType ||
    f.sourceType ||
    f.search ||
    f.propertyCode ||
    f.counterparty ||
    f.amountMin !== undefined ||
    f.amountMax !== undefined
  )
})

const entries = useQuery({
  queryKey: computed(() => ledgerKeys.entries(kind.value, props.id, filters.value)),
  queryFn: ({ signal }) => listAccountEntries(kind.value, props.id, filters.value, signal),
  enabled: computed(() => !badRange.value && !notFound.value),
  placeholderData: keepPreviousData,
})
const rows = computed(() => entries.data.value?.entries ?? [])
const total = computed(() => entries.data.value?.total_count ?? 0)
const totalPages = computed(() => Math.max(1, entries.data.value?.total_pages ?? 0))
watch(
  () => [entries.data.value, entries.isPlaceholderData.value] as const,
  ([data, placeholder]) => {
    if (!data || placeholder) return
    if (total.value > 0 && page.value > totalPages.value) page.value = totalPages.value
  },
)
/** Totals by type of the entries on this page (old app: the strip). */
const totals = computed(() => {
  const by = totalsByType(rows.value)
  const currency = rows.value[0]?.amount.currency ?? account.data.value?.currency ?? 'XOF'
  return (['charge', 'payment', 'credit', 'debit', 'refund'] as const)
    .filter((type) => (by[type] ?? 0) > 0)
    .map((type) => ({ type, money: { amount: by[type] ?? 0, currency } }))
})
const credit = computed(() => entries.data.value?.credit_balance)
const creditEntries = computed(() => entries.data.value?.credit_entries ?? [])
const legsOf = ref('')

/* ---------------- settlement ---------------- */

const canSettle = computed(() => auth.can('financial:update'))
const status = computed(() => renter.value?.status ?? '')
const offers = computed(() => ({
  initiate: ['current', 'in_arrears'].includes(status.value),
  complete: status.value === 'settling',
  escalate: status.value === 'awaiting_payment',
}))
const showSettlement = computed(
  () => !!renter.value && canSettle.value && Object.values(offers.value).some(Boolean),
)
const dialog = ref<'' | 'initiate' | 'escalate'>('')
const dialogOpen = computed({
  get: () => dialog.value !== '',
  set: (value) => {
    if (!value) dialog.value = ''
  },
})
const lastMode = ref<'initiate' | 'escalate'>('initiate')
watch(dialog, (value) => {
  if (value) lastMode.value = value
})
const confirmComplete = ref(false)
const complete = useMutation({
  mutationFn: () => settleRenterAccount(props.id, { action: 'complete-settlement' }),
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: ledgerKeys.all })
    toast.success(t('ledger.settlement.completeDone', { name: name.value }), {
      testId: 'ledger-outcome',
    })
    confirmComplete.value = false
  },
  onError: (error) =>
    toast.error(t(ledgerErrorKey(error, te, 'ledger.settlement.completeFailed')), {
      testId: 'ledger-outcome',
    }),
})

const backTo = computed(() => ({
  name: 'agency.ledger',
  query: kind.value === 'owner' ? { tab: 'owner' } : {},
}))
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="ledger-account-view">
    <div>
      <Button as-child variant="ghost" size="sm" class="-ml-2">
        <RouterLink :to="backTo" data-testid="ledger-back">
          <ArrowLeft />
          {{ t('ledger.back') }}
        </RouterLink>
      </Button>
    </div>

    <Skeleton v-if="account.isPending.value" class="h-32 rounded-xl" />
    <Alert
      v-else-if="account.isError.value"
      variant="destructive"
      role="alert"
      data-testid="ledger-account-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{
          notFound
            ? t('ledger.notFound')
            : t(ledgerErrorKey(account.error.value, te, 'ledger.errors.load'))
        }}
        <Button v-if="!notFound" variant="outline" size="sm" @click="account.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="account.data.value">
      <Card class="gap-0 py-0" data-testid="ledger-account-header">
        <CardContent class="grid gap-5 p-5">
          <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div class="grid min-w-0 gap-1">
              <div class="flex flex-wrap items-center gap-2">
                <h1 class="truncate text-lg font-semibold" data-testid="ledger-account-name">
                  {{ name || t('ledger.unnamed') }}
                </h1>
                <Badge
                  :variant="
                    kind === 'owner'
                      ? ownerStatusVariant(status || owner?.status || '')
                      : renterStatusVariant(status)
                  "
                  data-testid="ledger-account-status"
                >
                  {{ statusLabel(t, te, kind, renter?.status ?? owner?.status ?? '') }}
                </Badge>
                <Badge variant="outline">{{ t(`ledger.accountType.${kind}`) }}</Badge>
              </div>
              <p v-if="email" class="text-sm text-muted-foreground">{{ email }}</p>
              <p class="text-xs text-muted-foreground">
                {{
                  t('ledger.openedOn', { date: formatDate(account.data.value.opened_at, locale) })
                }}
              </p>
            </div>
            <div class="text-left sm:text-right">
              <p class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                {{ t('ledger.currentBalance') }}
              </p>
              <p
                class="text-2xl tabular-nums"
                :class="balanceTone(kind, account.data.value.balance.amount)"
                data-testid="ledger-account-balance"
              >
                {{ formatMoney(account.data.value.balance, locale) }}
              </p>
              <p class="text-xs text-muted-foreground">
                {{ kind === 'renter' ? t('ledger.balanceRenter') : t('ledger.balanceOwner') }}
              </p>
            </div>
          </div>

          <dl class="grid grid-cols-1 gap-4 border-t pt-4 text-sm sm:grid-cols-3">
            <template v-if="renter">
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('ledger.facts.deposit') }}</dt>
                <dd class="tabular-nums" data-testid="ledger-fact-deposit">
                  {{ formatMoney(renter.security_deposit_held, locale) }}
                </dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('ledger.facts.lease') }}</dt>
                <dd>
                  <RouterLink
                    v-if="renter.lease_id"
                    :to="{ name: 'agency.leases.view', params: { id: renter.lease_id } }"
                    class="text-primary underline-offset-4 hover:underline"
                    data-testid="ledger-fact-lease"
                  >
                    {{ t('ledger.facts.openLease') }}
                  </RouterLink>
                  <span v-else>—</span>
                  <template v-if="renter.renter_id">
                    ·
                    <RouterLink
                      :to="{ name: 'agency.renters.detail', params: { id: renter.renter_id } }"
                      class="text-primary underline-offset-4 hover:underline"
                    >
                      {{ t('ledger.facts.openRenter') }}
                    </RouterLink>
                  </template>
                </dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">
                  {{
                    renter.settlement_due_date
                      ? t('ledger.facts.settlementDue')
                      : t('ledger.facts.currency')
                  }}
                </dt>
                <dd>
                  {{
                    renter.settlement_due_date
                      ? formatDate(renter.settlement_due_date, locale)
                      : renter.currency
                  }}
                </dd>
              </div>
            </template>
            <template v-else-if="owner">
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('ledger.facts.commission') }}</dt>
                <dd data-testid="ledger-fact-commission">
                  {{ formatNumber(owner.commission_rate, locale) }} % ·
                  {{
                    te(`ledger.commissionType.${owner.commission_type || 'percentage'}`)
                      ? t(`ledger.commissionType.${owner.commission_type || 'percentage'}`)
                      : owner.commission_type
                  }}
                </dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('ledger.facts.lastPayout') }}</dt>
                <dd>
                  {{ owner.last_payout_date ? formatDate(owner.last_payout_date, locale) : '—' }}
                </dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('ledger.facts.taxManagement') }}</dt>
                <dd>
                  {{
                    te(`ledger.taxManagement.${owner.tax_management || 'owner'}`)
                      ? t(`ledger.taxManagement.${owner.tax_management || 'owner'}`)
                      : owner.tax_management
                  }}
                  ·
                  <RouterLink
                    :to="{ name: 'agency.owners.detail', params: { id: owner.owner_id } }"
                    class="text-primary underline-offset-4 hover:underline"
                  >
                    {{ t('ledger.facts.openOwner') }}
                  </RouterLink>
                </dd>
              </div>
            </template>
          </dl>
          <p class="flex items-start gap-1.5 text-xs text-muted-foreground">
            <Info class="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
            {{ t('ledger.readOnly') }}
          </p>
        </CardContent>
      </Card>

      <Card v-if="showSettlement" class="gap-0 py-0" data-testid="ledger-settlement">
        <CardContent class="flex flex-col gap-3 p-5 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 class="text-sm font-semibold">{{ t('ledger.settlement.title') }}</h2>
            <p class="text-sm text-muted-foreground">
              {{ t(`ledger.settlement.hint.${status}`) }}
            </p>
          </div>
          <div class="flex flex-wrap gap-2">
            <Button
              v-if="offers.initiate"
              shape="pill"
              data-testid="ledger-initiate"
              @click="dialog = 'initiate'"
            >
              {{ t('ledger.settlement.initiate') }}
            </Button>
            <Button
              v-if="offers.complete"
              shape="pill"
              data-testid="ledger-complete"
              @click="confirmComplete = true"
            >
              {{ t('ledger.settlement.complete') }}
            </Button>
            <Button
              v-if="offers.escalate"
              variant="outline-destructive"
              shape="pill"
              data-testid="ledger-escalate"
              @click="dialog = 'escalate'"
            >
              {{ t('ledger.settlement.escalate') }}
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card class="gap-0 overflow-hidden py-0" data-testid="ledger-entries-panel">
        <div class="flex flex-wrap items-baseline justify-between gap-2 px-4 pt-4">
          <h2 class="text-sm font-semibold">{{ t('ledger.entries.title') }}</h2>
          <p class="text-xs text-muted-foreground" data-testid="ledger-entries-count">
            {{ t('ledger.entries.count', { count: formatNumber(total, locale) }, total) }}
          </p>
        </div>
        <div class="border-b px-3 py-3">
          <EntryFiltersBar
            v-model:search="searchText"
            :filters="filters"
            :show-source="kind === 'owner'"
            @change="onFilters"
          />
        </div>

        <div
          v-if="totals.length && !entries.isPending.value"
          class="flex flex-wrap gap-x-6 gap-y-2 border-b px-4 py-3 text-sm"
          data-testid="ledger-totals"
        >
          <span class="text-xs text-muted-foreground">{{ t('ledger.entries.onThisPage') }}</span>
          <span v-for="item in totals" :key="item.type" :data-testid="`ledger-total-${item.type}`">
            <span class="text-muted-foreground">{{ t(`ledger.entries.totals.${item.type}`) }}</span>
            <span class="ml-1.5 tabular-nums">{{ formatMoney(item.money, locale) }}</span>
          </span>
        </div>

        <div
          v-if="kind === 'renter' && ((credit && credit.amount !== 0) || creditEntries.length)"
          class="grid gap-2 border-b bg-info/5 px-4 py-3"
          data-testid="ledger-credit"
        >
          <div class="flex items-baseline justify-between gap-3">
            <p class="text-sm font-medium">{{ t('ledger.credit.title') }}</p>
            <p v-if="credit" class="tabular-nums">{{ formatMoney(credit, locale) }}</p>
          </div>
          <p class="text-xs text-muted-foreground">{{ t('ledger.credit.hint') }}</p>
          <ul v-if="creditEntries.length" class="grid gap-1 text-sm">
            <li v-for="item in creditEntries" :key="item.id" class="flex justify-between gap-3">
              <span class="text-muted-foreground">
                {{ item.reason || t('ledger.credit.overpayment') }} ·
                {{ formatDate(item.created_at, locale) }}
              </span>
              <span class="tabular-nums">{{ formatMoney(item.amount, locale) }}</span>
            </li>
          </ul>
        </div>

        <Alert
          v-if="badRange"
          variant="destructive"
          role="alert"
          class="m-3 w-auto"
          data-testid="ledger-bad-range"
        >
          <CircleAlert />
          <AlertDescription>{{ t('ledger.errors.codes.invalid_date_range') }}</AlertDescription>
        </Alert>
        <Alert
          v-else-if="entries.isError.value"
          variant="destructive"
          role="alert"
          class="m-3 w-auto"
          data-testid="ledger-entries-error"
        >
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t(ledgerErrorKey(entries.error.value, te, 'ledger.errors.load')) }}
            <Button variant="outline" size="sm" @click="entries.refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
        <Empty
          v-else-if="!entries.isPending.value && total === 0"
          class="py-12"
          data-testid="ledger-entries-empty"
        >
          <EmptyHeader>
            <EmptyMedia class="size-11 rounded-full bg-muted text-muted-foreground">
              <BookOpen class="size-5" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">
              {{ narrowed ? t('ledger.empty.filtered') : t('ledger.entries.empty') }}
            </EmptyTitle>
          </EmptyHeader>
        </Empty>
        <template v-else>
          <AccountEntries
            :type="kind"
            :account-id="id"
            :rows="rows"
            :loading="entries.isPending.value"
            @legs="legsOf = $event"
          />
          <div v-if="!entries.isPending.value" class="border-t px-4 py-3">
            <ListPagination
              :page="Math.min(page, totalPages)"
              :page-size="pageSize"
              :total="total"
              :total-pages="totalPages"
              :page-sizes="PAGE_SIZES"
              @update:page="page = $event"
              @update:page-size="pageSize = $event"
            />
          </div>
        </template>
      </Card>
    </template>

    <SettlementDialog
      v-if="renter"
      v-model:open="dialogOpen"
      :account-id="id"
      :name="name"
      :mode="lastMode"
    />
    <ConfirmActionDialog
      :open="confirmComplete"
      :title="t('ledger.settlement.complete')"
      :description="t('ledger.settlement.completeDescription', { name })"
      :confirm-label="t('ledger.settlement.completeConfirm')"
      :pending="complete.isPending.value"
      @cancel="confirmComplete = false"
      @confirm="complete.mutate()"
    />
    <TransactionLegsDialog v-model:transaction-id="legsOf" />
  </div>
</template>
