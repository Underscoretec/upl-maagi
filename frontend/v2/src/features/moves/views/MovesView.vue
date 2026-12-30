<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeftRight, CircleAlert, CircleDollarSign, Plus, Settings } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import ComingSoonButton from '@/components/ComingSoonButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import { MOVES_PAGE_SIZES } from '../api'
import MoveCards from '../components/MoveCards.vue'
import MoveTable from '../components/MoveTable.vue'
import ScheduleMoveDialog from '../components/ScheduleMoveDialog.vue'
import { useMoveList } from '../composables/useMoveList'
import { moveErrorKey } from '../errors'
import { MOVE_DIRECTIONS, MOVE_STATUSES } from '../types'

/**
 * Operations → Move-ins / Move-outs (GET /move-events). The layout of the
 * maintenance requests list. Opening a handover and the two settings are later
 * phases, shown as coming soon.
 */
const { t } = useI18n()
const auth = useAuthStore()
const { filters, narrowed, list, summary, show, setPage, setPageSize, clearFilters } = useMoveList()

const scheduling = ref(false)
/** The new handover is on the first page. */
function scheduled() {
  scheduling.value = false
  setPage(1)
}

const rows = computed(() => list.data.value?.rows ?? [])
const forbidden = computed(() => isApiError(list.error.value) && list.error.value.status === 403)
const figures = computed(() => (summary.isError.value ? undefined : summary.data.value))

const statuses = computed(() =>
  MOVE_STATUSES.map((value) => ({ value, label: t(`moves.statuses.${value}`) })),
)
const directions = computed(() => [
  { value: undefined, label: t('moves.directions.all') },
  ...MOVE_DIRECTIONS.map((value) => ({ value, label: t(`moves.directions.${value}`) })),
])
</script>

<template>
  <div class="@container grid grid-cols-1 gap-5 py-2" data-testid="moves-view">
    <h1 class="sr-only">{{ t('moves.title') }}</h1>

    <div class="flex flex-wrap items-center gap-2">
      <FilterPill
        :model-value="filters.status ?? null"
        :label="t('moves.columns.status')"
        :placeholder="t('moves.allStatuses')"
        :options="statuses"
        data-testid="moves-filter-status"
        @update:model-value="show({ status: $event })"
      />
      <ClearFiltersButton v-if="narrowed" data-testid="moves-clear" @click="clearFilters" />
      <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
        <template v-if="auth.can('move:configure')">
          <ComingSoonButton>
            <Settings aria-hidden="true" />{{ t('moves.configureChecklist') }}
          </ComingSoonButton>
          <ComingSoonButton>
            <CircleDollarSign aria-hidden="true" />{{ t('moves.configureCharges') }}
          </ComingSoonButton>
        </template>
        <Button
          v-if="auth.can('move:manage')"
          shape="pill"
          size="sm"
          data-testid="moves-schedule"
          @click="scheduling = true"
        >
          <Plus aria-hidden="true" />{{ t('moves.schedule.title') }}
        </Button>
      </div>
    </div>

    <div class="grid gap-2">
      <MoveCards
        :summary="figures"
        :loading="summary.isPending.value"
        :direction="filters.direction"
        :status="filters.status"
        @show="show"
      />
      <p
        v-if="summary.isError.value"
        role="status"
        class="flex flex-wrap items-center gap-2 text-sm text-destructive"
        data-testid="moves-summary-error"
      >
        {{ t('moves.errors.summary') }}
        <Button
          variant="outline"
          size="sm"
          :disabled="summary.isFetching.value"
          data-testid="moves-summary-retry"
          @click="summary.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </p>
    </div>

    <div class="flex flex-wrap gap-2" role="group" :aria-label="t('moves.columns.direction')">
      <ToolbarButton
        v-for="item in directions"
        :key="item.label"
        :variant="filters.direction === item.value ? 'default' : 'outline'"
        :aria-pressed="filters.direction === item.value"
        :data-testid="`moves-direction-${item.value ?? 'all'}`"
        @click="show({ direction: item.value ?? null })"
      >
        {{ item.label }}
      </ToolbarButton>
    </div>

    <div class="overflow-hidden rounded-xl border bg-card">
      <Alert
        v-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="moves-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(moveErrorKey(list.error.value)) }}
          <Button
            v-if="!forbidden"
            variant="outline"
            size="sm"
            :disabled="list.isFetching.value"
            data-testid="moves-retry"
            @click="list.refetch()"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-else-if="list.isPending.value"
        class="grid gap-2 p-3"
        role="status"
        :aria-label="t('moves.loading')"
      >
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>
      <Empty v-else-if="rows.length === 0" class="py-14" data-testid="moves-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <ArrowLeftRight class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ t(`moves.empty.${narrowed ? 'filtered' : 'title'}`) }}
          </EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{ t('moves.empty.hint') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
      <div
        v-else
        :class="list.isPlaceholderData.value && 'opacity-60'"
        :aria-busy="list.isPlaceholderData.value"
      >
        <MoveTable :rows="rows" />
        <div class="border-t px-4 py-3">
          <ListPagination
            :page="Math.min(filters.page, list.data.value?.totalPages ?? 1)"
            :page-size="list.data.value?.pageSize ?? filters.pageSize"
            :page-sizes="MOVES_PAGE_SIZES"
            :total="list.data.value?.total ?? 0"
            :total-pages="list.data.value?.totalPages ?? 1"
            @update:page="setPage"
            @update:page-size="setPageSize"
          />
        </div>
      </div>
    </div>

    <ScheduleMoveDialog v-if="scheduling" @close="scheduling = false" @scheduled="scheduled" />
  </div>
</template>
