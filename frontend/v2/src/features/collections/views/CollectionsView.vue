<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Banknote, CircleAlert, Clock, Filter, Search, X } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import DatePicker from '@/components/DatePicker.vue'
import FilterPill from '@/components/FilterPill.vue'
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
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { formatDate } from '@/lib/format'
import { collectionErrorKey, collectionKeys, listCollections } from '../api'
import CollectionsKpiStrip from '../components/CollectionsKpiStrip.vue'
import CollectionsTable from '../components/CollectionsTable.vue'
import CollectionsWorkflowCard from '../components/CollectionsWorkflowCard.vue'
import { channelLabel } from '../display'
import { COLLECTION_CHANNELS, COLLECTION_TABS, type CollectionTab } from '../types'

/**
 * Collections (old app: Finance → Collections): the incoming payments, from
 * receipt to reconciliation, read only. The figures, a tab, a channel, the
 * days received and a search (renter or reference) all come from one call
 * (GET /collections, collections:view) and are kept in the URL (?tab=,
 * ?channel=, ?from=, ?to=, ?q=, ?page=), so the Control center can link to a
 * tab as in the old app.
 */
const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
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

const isDay = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value)
const today = new Date().toISOString().slice(0, 10)

const tab = computed<CollectionTab>({
  get: () => {
    const raw = text('tab')
    return (COLLECTION_TABS as readonly string[]).includes(raw) ? (raw as CollectionTab) : 'all'
  },
  set: (value) => setQuery({ tab: value === 'all' ? undefined : value, page: undefined }),
})
const channel = computed<string | null>({
  get: () => {
    const raw = text('channel')
    return (COLLECTION_CHANNELS as readonly string[]).includes(raw) ? raw : null
  },
  set: (value) => setQuery({ channel: value ?? undefined, page: undefined }),
})
const dateFrom = computed<string>({
  get: () => (isDay(text('from')) ? text('from') : ''),
  set: (value) => setQuery({ from: value || undefined, page: undefined }),
})
const dateTo = computed<string>({
  get: () => (isDay(text('to')) ? text('to') : ''),
  set: (value) => setQuery({ to: value || undefined, page: undefined }),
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

/** A start after the end is refused by the backend: it is not sent, and the page says why. */
const badRange = computed(() => !!dateFrom.value && !!dateTo.value && dateFrom.value > dateTo.value)

const filters = computed(() => ({
  tab: tab.value,
  search: search.value.trim(),
  channel: channel.value ?? '',
  dateFrom: dateFrom.value,
  dateTo: dateTo.value,
  page: page.value,
  pageSize: pageSize.value,
}))
const list = useQuery({
  queryKey: computed(() => collectionKeys.list(filters.value)),
  queryFn: ({ signal }) => listCollections(filters.value, signal),
  placeholderData: keepPreviousData,
  enabled: computed(() => !badRange.value),
})
const rows = computed(() => list.data.value?.items ?? [])
const total = computed(() => list.data.value?.total ?? 0)
const totalPages = computed(() => Math.max(1, list.data.value?.total_pages ?? 1))
/** A page past the end (an old link, or rows gone since) goes to the last page with rows. */
watch(
  () => list.data.value,
  (data) => {
    if (!data || list.isPlaceholderData.value || data.total === 0) return
    if (page.value > totalPages.value) page.value = totalPages.value
  },
)

const channelOptions = computed(() =>
  COLLECTION_CHANNELS.map((value) => ({ value, label: channelLabel(t, te, value) })),
)
const narrowed = computed(
  () =>
    tab.value !== 'all' ||
    !!channel.value ||
    !!dateFrom.value ||
    !!dateTo.value ||
    !!searchText.value.trim(),
)
function clearPeriod() {
  setQuery({ from: undefined, to: undefined, page: undefined })
}
function clearFilters() {
  setQuery({
    tab: undefined,
    channel: undefined,
    from: undefined,
    to: undefined,
    q: undefined,
    page: undefined,
  })
}
/** The picker's name says which end it is and the day picked. */
function dayLabel(field: 'from' | 'to', day: string) {
  return t('collections.filters.dayLabel', {
    field: t(`collections.filters.${field}`),
    date: day ? formatDate(day, locale.value) : t('collections.filters.noDay'),
  })
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="collections-view">
    <h1 class="sr-only">{{ t('agency.nav.pages.collections') }}</h1>

    <CollectionsKpiStrip
      :kpis="list.data.value?.kpis"
      :currency="agencyCurrency"
      :loading="list.isPending.value && !badRange"
      :period="!!(dateFrom || dateTo)"
    />

    <div class="flex flex-wrap items-center justify-between gap-3">
      <Tabs v-model="tab">
        <TabsList
          variant="pill"
          class="h-auto! flex-wrap"
          :aria-label="t('collections.tabs.label')"
        >
          <TabsTrigger
            v-for="id in COLLECTION_TABS"
            :key="id"
            :value="id"
            class="flex-none rounded-full px-4 py-1.5 text-[0.8125rem] data-active:bg-background"
            :data-testid="`collections-tab-${id}`"
          >
            {{ t(`collections.tabs.${id}`) }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <InputGroup class="h-9 w-full rounded-full sm:w-64">
        <InputGroupAddon>
          <Search aria-hidden="true" />
        </InputGroupAddon>
        <InputGroupInput
          v-model="searchText"
          type="search"
          :aria-label="t('collections.search')"
          :placeholder="t('collections.searchPlaceholder')"
          data-testid="collections-search"
        />
      </InputGroup>
    </div>

    <div class="grid grid-cols-1 gap-5 lg:grid-cols-4">
      <Card class="gap-0 overflow-hidden py-0 lg:col-span-3" data-testid="collections-panel">
        <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
          <FilterPill
            v-model="channel"
            :label="t('collections.filters.channel')"
            :options="channelOptions"
            data-testid="collections-channel-filter"
          />
          <div
            class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground"
            role="group"
            :aria-label="t('collections.filters.period')"
            data-testid="collections-period"
          >
            <span>{{ t('collections.filters.period') }}</span>
            <DatePicker
              v-model="dateFrom"
              :max="dateTo || today"
              :placeholder="t('collections.filters.from')"
              :aria-label="dayLabel('from', dateFrom)"
              class="h-9 w-40"
              data-testid="collections-from"
            />
            <span aria-hidden="true">–</span>
            <DatePicker
              v-model="dateTo"
              :min="dateFrom || undefined"
              :max="today"
              :placeholder="t('collections.filters.to')"
              :aria-label="dayLabel('to', dateTo)"
              class="h-9 w-40"
              data-testid="collections-to"
            />
            <Button
              v-if="dateFrom || dateTo"
              variant="ghost"
              size="icon-sm"
              :aria-label="t('collections.filters.clearPeriod')"
              data-testid="collections-period-clear"
              @click="clearPeriod"
            >
              <X />
            </Button>
          </div>
        </div>

        <Alert
          v-if="badRange"
          variant="destructive"
          role="alert"
          class="m-3 w-auto"
          data-testid="collections-bad-range"
        >
          <CircleAlert />
          <AlertDescription>{{
            t('collections.errors.codes.invalid_date_range')
          }}</AlertDescription>
        </Alert>
        <Alert
          v-else-if="list.isError.value"
          variant="destructive"
          role="alert"
          class="m-3 w-auto"
          data-testid="collections-error"
        >
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t(collectionErrorKey(list.error.value, te)) }}
            <Button variant="outline" size="sm" @click="list.refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>
        <Empty
          v-else-if="tab === 'import_history'"
          class="py-14"
          data-testid="collections-import-history"
        >
          <EmptyHeader>
            <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
              <Clock class="size-6" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">{{ t('collections.importHistory.title') }}</EmptyTitle>
            <EmptyDescription>{{ t('collections.importHistory.hint') }}</EmptyDescription>
          </EmptyHeader>
        </Empty>
        <Empty
          v-else-if="!list.isPending.value && rows.length === 0"
          class="py-14"
          data-testid="collections-empty"
        >
          <EmptyHeader>
            <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
              <Banknote class="size-6" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">
              {{ narrowed ? t('collections.empty.filtered') : t('collections.empty.title') }}
            </EmptyTitle>
            <EmptyDescription v-if="!narrowed">{{ t('collections.empty.hint') }}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent v-if="narrowed">
            <Button
              variant="outline"
              shape="pill"
              data-testid="collections-clear"
              @click="clearFilters"
            >
              <Filter />
              {{ t('collections.empty.clear') }}
            </Button>
          </EmptyContent>
        </Empty>
        <template v-else>
          <CollectionsTable :rows="rows" :loading="list.isPending.value" />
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

      <CollectionsWorkflowCard class="self-start" />
    </div>
  </div>
</template>
