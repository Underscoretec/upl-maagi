<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, Filter, Search, ShieldCheck } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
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
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import MonthPicker from '@/features/statements/components/MonthPicker.vue'
import { currentMonth, isPickableMonth } from '@/features/statements/display'
import { formatMonth } from '@/lib/format'
import { arrearsErrorKey, arrearsKeys, listArrears } from '../api'
import ArrearsAgingCard from '../components/ArrearsAgingCard.vue'
import ArrearsCaseSheet from '../components/ArrearsCaseSheet.vue'
import ArrearsKpiStrip from '../components/ArrearsKpiStrip.vue'
import ArrearsTable from '../components/ArrearsTable.vue'
import type { ArrearsCase } from '../types'

/**
 * Arrears (old app: Finance → Arrears): the renters whose rent due in a month
 * is still unpaid, with the month's figures, how late they are, and a case
 * per renter with the payment promises taken from them (GET /arrears and
 * /arrears/promises, collections:view; promises are written with
 * collections:manage). The month, the search, the page and the open case are
 * kept in the URL (?month=, ?q=, ?page=, ?renter=).
 */
const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { currency: agencyCurrency } = useAgencyCurrency()

const single = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const text = (key: string) => String(single(route.query[key]) ?? '')
function setQuery(patch: Record<string, string | undefined>) {
  const query = { ...route.query }
  for (const [key, value] of Object.entries(patch)) {
    if (value) query[key] = value
    else delete query[key]
  }
  void router.replace({ query })
}

const latest = currentMonth()
const month = computed<string>({
  get: () => (isPickableMonth(text('month'), latest) ? text('month') : latest),
  set: (value) =>
    setQuery({ month: value === latest ? undefined : value, page: undefined, renter: undefined }),
})
const searchText = computed({
  get: () => text('q'),
  set: (value: string) => setQuery({ q: value.trim() ? value : undefined, page: undefined }),
})
const search = refDebounced(searchText, 250)
const page = computed<number>({
  get: () => Math.max(1, Number(single(route.query.page)) || 1),
  set: (value) => setQuery({ page: value > 1 ? String(value) : undefined }),
})
const PAGE_SIZES = [20, 50, 100] as const
const pageSize = ref<number>(PAGE_SIZES[0])
watch(pageSize, () => (page.value = 1))

const filters = computed(() => ({
  month: month.value,
  search: search.value.trim(),
  page: page.value,
  pageSize: pageSize.value,
}))
const list = useQuery({
  queryKey: computed(() => arrearsKeys.list(filters.value)),
  queryFn: ({ signal }) => listArrears(filters.value, signal),
  placeholderData: keepPreviousData,
})
const rows = computed(() => list.data.value?.cases ?? [])
const total = computed(() => list.data.value?.total ?? 0)
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))
/** A page past the end (an old link, or renters who paid since) goes to the last page with rows. */
watch(
  () => list.data.value,
  (data) => {
    if (!data || list.isPlaceholderData.value || data.total === 0) return
    if (page.value > totalPages.value) page.value = totalPages.value
  },
)
const monthLabel = computed(() => formatMonth(month.value, locale.value))

/**
 * The open case. The row is kept when a refresh drops it (the renter paid, or
 * a search hides them), so the drawer does not empty under the user.
 */
const caseRow = ref<ArrearsCase | null>(null)
const caseId = computed(() => text('renter') || null)
watch(
  [caseId, rows],
  ([id, list]) => {
    if (!id) return
    const row = list.find((r) => r.renter_id === id)
    if (row) caseRow.value = row
  },
  { immediate: true },
)
const caseOpen = computed({
  get: () => !!caseId.value && !!caseRow.value,
  set: (value) => {
    if (!value) setQuery({ renter: undefined })
  },
})
function openCase(row: ArrearsCase) {
  caseRow.value = row
  setQuery({ renter: row.renter_id })
}

const canManage = computed(() => auth.can('collections:manage'))
const canViewStatement = computed(() => auth.can('agency_financials:view'))
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="arrears-view">
    <h1 class="sr-only">{{ t('agency.nav.pages.arrears') }}</h1>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <MonthPicker v-model="month" />
      <InputGroup class="h-9 w-full rounded-full sm:w-64">
        <InputGroupAddon>
          <Search aria-hidden="true" />
        </InputGroupAddon>
        <InputGroupInput
          v-model="searchText"
          type="search"
          :aria-label="t('arrears.search')"
          :placeholder="t('arrears.searchPlaceholder')"
          data-testid="arrears-search"
        />
      </InputGroup>
    </div>

    <Alert v-if="list.isError.value" variant="destructive" role="alert" data-testid="arrears-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(arrearsErrorKey(list.error.value, te)) }}
        <Button variant="outline" size="sm" @click="list.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <ArrearsKpiStrip
      :summary="list.data.value?.summary"
      :currency="agencyCurrency"
      :loading="list.isPending.value"
    />
    <ArrearsAgingCard :summary="list.data.value?.summary" :loading="list.isPending.value" />

    <Card class="gap-0 overflow-hidden py-0" data-testid="arrears-panel">
      <Empty
        v-if="!list.isPending.value && !list.isError.value && rows.length === 0"
        class="py-14"
        data-testid="arrears-empty"
      >
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-success">
            <ShieldCheck class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ searchText.trim() ? t('arrears.empty.filtered') : t('arrears.empty.title') }}
          </EmptyTitle>
          <EmptyDescription v-if="!searchText.trim()">
            {{ t('arrears.empty.hint', { month: monthLabel }) }}
          </EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="searchText.trim()">
          <Button
            variant="outline"
            shape="pill"
            data-testid="arrears-clear"
            @click="searchText = ''"
          >
            <Filter />
            {{ t('arrears.empty.clear') }}
          </Button>
        </EmptyContent>
      </Empty>
      <template v-else-if="!list.isError.value">
        <ArrearsTable
          :rows="rows"
          :loading="list.isPending.value"
          :selected="caseOpen ? caseId : null"
          @open="openCase"
        />
        <div v-if="!list.isPending.value" class="border-t px-4 py-3">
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

    <ArrearsCaseSheet
      v-model:open="caseOpen"
      :row="caseRow"
      :can-manage="canManage"
      :can-view-statement="canViewStatement"
    />
  </div>
</template>
