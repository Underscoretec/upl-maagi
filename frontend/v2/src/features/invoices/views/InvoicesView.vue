<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, FileText, Filter, Search, X } from '@lucide/vue'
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
import { formatDate } from '@/lib/format'
import { getDocumentCulture, invoiceErrorKey, invoiceKeys, listInvoices } from '../api'
import InvoicesTable from '../components/InvoicesTable.vue'
import { invoiceStatusLabel } from '../display'
import { INVOICE_STATUSES } from '../types'

/**
 * Invoices (old app: Finance → Invoices, InvoiceListView): the agency's
 * invoices, read only, by status, the days issued and a search on the renter
 * or the number (GET /invoices, financial:read). The filters and the page are
 * kept in the URL (?status=, ?from=, ?to=, ?q=, ?page=), so Back from an
 * invoice returns to the same list. An agency that issues rent notices sees
 * the page under that name, as before.
 */
const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const culture = useQuery({
  queryKey: invoiceKeys.culture,
  queryFn: ({ signal }) => getDocumentCulture(signal),
  staleTime: Infinity,
})
const invoiceFirst = computed(() => culture.data.value === 'invoice_first')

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

const status = computed<string | null>({
  get: () => {
    const raw = text('status')
    return (INVOICE_STATUSES as readonly string[]).includes(raw) ? raw : null
  },
  set: (value) => setQuery({ status: value ?? undefined, page: undefined }),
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
/** As the old list: 10, 20 or 50 a page, 20 to start. */
const PAGE_SIZES = [10, 20, 50] as const
const pageSize = ref<number>(20)
watch(pageSize, () => (page.value = 1))

/** A start after the end finds nothing: it is not sent, and the page says why. */
const badRange = computed(() => !!dateFrom.value && !!dateTo.value && dateFrom.value > dateTo.value)

const filters = computed(() => ({
  status: status.value ?? '',
  from: dateFrom.value,
  to: dateTo.value,
  search: search.value.trim(),
  page: page.value,
  pageSize: pageSize.value,
}))
const list = useQuery({
  queryKey: computed(() => invoiceKeys.list(filters.value)),
  queryFn: ({ signal }) => listInvoices(filters.value, signal),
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

const statusOptions = computed(() =>
  INVOICE_STATUSES.map((value) => ({ value, label: invoiceStatusLabel(t, te, value) })),
)
const narrowed = computed(
  () => !!status.value || !!dateFrom.value || !!dateTo.value || !!searchText.value.trim(),
)
function clearPeriod() {
  setQuery({ from: undefined, to: undefined, page: undefined })
}
function clearFilters() {
  setQuery({ status: undefined, from: undefined, to: undefined, q: undefined, page: undefined })
}

/** The picker's name says which end it is and the day picked. */
function dayLabel(field: 'from' | 'to', day: string) {
  return t('invoices.filters.dayLabel', {
    field: t(`invoices.filters.${field}`),
    date: day ? formatDate(day, locale.value) : t('invoices.filters.noDay'),
  })
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="invoices-view">
    <h1 class="sr-only" data-testid="invoices-title">
      {{ invoiceFirst ? t('invoices.title') : t('invoices.titleNotices') }}
    </h1>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-muted-foreground" data-testid="invoices-subtitle">
        {{ invoiceFirst ? t('invoices.subtitle') : t('invoices.subtitleNotices') }}
      </p>
      <InputGroup class="h-9 w-full rounded-full sm:w-72">
        <InputGroupAddon>
          <Search aria-hidden="true" />
        </InputGroupAddon>
        <InputGroupInput
          v-model="searchText"
          type="search"
          :aria-label="t('invoices.search')"
          :placeholder="t('invoices.searchPlaceholder')"
          data-testid="invoices-search"
        />
      </InputGroup>
    </div>

    <Card class="gap-0 overflow-hidden py-0" data-testid="invoices-panel">
      <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
        <FilterPill
          v-model="status"
          :label="t('invoices.filters.status')"
          :options="statusOptions"
          data-testid="invoices-status-filter"
        />
        <div
          class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground"
          role="group"
          :aria-label="t('invoices.filters.period')"
          data-testid="invoices-period"
        >
          <span>{{ t('invoices.filters.period') }}</span>
          <DatePicker
            v-model="dateFrom"
            :max="dateTo || undefined"
            :placeholder="t('invoices.filters.from')"
            :aria-label="dayLabel('from', dateFrom)"
            class="h-9 w-40"
            data-testid="invoices-from"
          />
          <span aria-hidden="true">–</span>
          <DatePicker
            v-model="dateTo"
            :min="dateFrom || undefined"
            :placeholder="t('invoices.filters.to')"
            :aria-label="dayLabel('to', dateTo)"
            class="h-9 w-40"
            data-testid="invoices-to"
          />
          <Button
            v-if="dateFrom || dateTo"
            variant="ghost"
            size="icon-sm"
            :aria-label="t('invoices.filters.clearPeriod')"
            data-testid="invoices-period-clear"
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
        data-testid="invoices-bad-range"
      >
        <CircleAlert />
        <AlertDescription>{{ t('invoices.filters.badRange') }}</AlertDescription>
      </Alert>
      <Alert
        v-else-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="invoices-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(invoiceErrorKey(list.error.value, te)) }}
          <Button variant="outline" size="sm" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Empty
        v-else-if="!list.isPending.value && rows.length === 0"
        class="py-14"
        data-testid="invoices-empty"
      >
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <FileText class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ narrowed ? t('invoices.empty.filtered') : t('invoices.empty.title') }}
          </EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{ t('invoices.empty.hint') }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="narrowed">
          <Button variant="outline" shape="pill" data-testid="invoices-clear" @click="clearFilters">
            <Filter />
            {{ t('invoices.empty.clear') }}
          </Button>
        </EmptyContent>
      </Empty>
      <template v-else>
        <InvoicesTable :rows="rows" :loading="list.isPending.value" />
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
  </div>
</template>
