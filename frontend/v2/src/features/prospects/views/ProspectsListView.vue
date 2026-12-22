<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronLeft, ChevronRight, CircleAlert, Plus, UserSearch } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import ImportDialog from '@/features/imports/components/ImportDialog.vue'
import ProspectFormDialog from '../components/ProspectFormDialog.vue'
import ProspectKpiCards from '../components/ProspectKpiCards.vue'
import ProspectsTable from '../components/ProspectsTable.vue'
import ProspectsToolbar from '../components/ProspectsToolbar.vue'
import { PROSPECTS_PAGE_SIZE, prospectKeys } from '../api'
import { useProspectList } from '../composables/useProspectList'
import { prospectSavedNotice } from '../notice'
import type { ApiProspect } from '../types'

/**
 * Leasing → Prospects: how many there are at each stage, then the people
 * interested in renting, searched and filtered, newest first. New prospects
 * are added in a dialog, or imported from a CSV.
 */
const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const { currency: agencyCurrency, loaded: agencyLoaded } = useAgencyCurrency()
/** The agency's own currency, once loaded (never the fallback: amounts are saved in it). */
const currency = computed(() => (agencyLoaded.value ? agencyCurrency.value : null))
const { filters, query, setStatus, setSource, setSearch, setPage } = useProspectList()
const { data, isPending, isFetching, isError, refetch } = query

const creating = ref(false)
const importing = ref(false)

const hasFilters = computed(
  () => !!(filters.value.status || filters.value.source || filters.value.search),
)
/** Nothing on this page: none at all, or none matching (the total ignores filters, #29). */
const empty = computed(() => !!data.value && data.value.items.length === 0 && data.value.page === 1)

/**
 * GET /prospects counts every prospect whatever the filters (backend request
 * #29): with a filter on, the total is wrong, so the list pages by previous and
 * next only (another page may follow when this one is full) and shows no count.
 */
const hasNext = computed(() => (data.value?.items.length ?? 0) >= PROSPECTS_PAGE_SIZE)

function clearFilters() {
  void router.replace({ query: {} })
}

/** A new prospect: on to their page, which confirms it. */
function onCreated(prospect: ApiProspect) {
  void queryClient.invalidateQueries({ queryKey: prospectKeys.stats() })
  prospectSavedNotice.value = { id: prospect.id, action: 'created' }
  void router.push({ name: 'agency.prospects.view', params: { id: prospect.id } })
}

function onImported() {
  void queryClient.invalidateQueries({ queryKey: prospectKeys.all })
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.prospects') }}</h1>

    <ProspectKpiCards />

    <ProspectsToolbar
      :status="filters.status ?? null"
      :source="filters.source ?? null"
      :search="filters.search ?? ''"
      @update:status="setStatus"
      @update:source="setSource"
      @update:search="setSearch"
      @clear="clearFilters"
      @import="importing = true"
      @new="creating = true"
    />

    <Alert v-if="isError && !data" variant="destructive" role="alert" data-testid="prospects-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t('prospects.errors.load') }}
        <Button variant="outline" size="sm" data-testid="prospects-retry" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty v-else-if="empty" data-testid="prospects-empty" class="border py-14">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <UserSearch class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{
          t(hasFilters ? 'prospects.empty.filteredTitle' : 'prospects.empty.title')
        }}</EmptyTitle>
        <EmptyDescription>{{
          t(hasFilters ? 'prospects.empty.filteredDescription' : 'prospects.empty.description')
        }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button
          v-if="hasFilters"
          variant="outline"
          data-testid="prospects-clear-filters"
          @click="clearFilters"
        >
          {{ t('prospects.empty.clearFilters') }}
        </Button>
        <Button
          v-else
          class="rounded-full"
          data-testid="prospects-empty-new"
          @click="creating = true"
        >
          <Plus />
          {{ t('prospects.actions.new') }}
        </Button>
      </EmptyContent>
    </Empty>

    <template v-else>
      <div
        :aria-busy="isFetching"
        class="transition-opacity"
        :class="isFetching && !isPending && 'opacity-60'"
      >
        <ProspectsTable :prospects="data?.items ?? []" :loading="isPending" />
      </div>
      <nav
        v-if="data && hasFilters && (data.page > 1 || hasNext)"
        class="flex items-center justify-end gap-2 text-sm"
        :aria-label="t('common.pagination.label')"
        data-testid="prospects-pager"
      >
        <span class="mr-auto text-muted-foreground">{{
          t('prospects.pager.page', { n: data.page })
        }}</span>
        <Button
          variant="outline"
          size="sm"
          :disabled="data.page <= 1"
          data-testid="prospects-previous"
          @click="setPage(data.page - 1)"
        >
          <ChevronLeft />{{ t('common.pagination.previous') }}
        </Button>
        <Button
          variant="outline"
          size="sm"
          :disabled="!hasNext"
          data-testid="prospects-next"
          @click="setPage(data.page + 1)"
        >
          {{ t('common.pagination.next') }}<ChevronRight />
        </Button>
      </nav>
      <ListPagination
        v-else-if="data && !hasFilters && data.total > 0"
        :page="data.page"
        :page-size="data.pageSize"
        :total="data.total"
        :total-pages="data.totalPages"
        @update:page="setPage"
      />
    </template>

    <ProspectFormDialog v-model:open="creating" :currency="currency" @saved="onCreated" />
    <ImportDialog
      v-model:open="importing"
      type="prospects"
      columns-key="imports.columns.prospects"
      @done="onImported"
    />
  </div>
</template>
