<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { CircleAlert, Filter, HandCoins, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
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
import { useToast } from '@/composables/useToast'
import {
  ADVANCE_STATUSES,
  OwnerAdvanceDialog,
  useOwnerAccess,
  type AdvanceStatus,
} from '@/features/owners'
import AdvanceOwnerFilter from '../components/AdvanceOwnerFilter.vue'
import AdvanceSheet from '../components/AdvanceSheet.vue'
import AdvancesKpiStrip from '../components/AdvancesKpiStrip.vue'
import AdvancesTable from '../components/AdvancesTable.vue'
import NewAdvanceDialog from '../components/NewAdvanceDialog.vue'
import { PAGE_SIZES, useAgencyAdvances } from '../composables/useAgencyAdvances'

/**
 * Finance → Owner advances (old app: the same page): money the agency advanced
 * to owners and what is still to recover from their rent. New advance picks the
 * owner, then opens the same form as the owner's page.
 */
const { t } = useI18n()
const toast = useToast()
const access = useOwnerAccess()

const {
  status,
  ownerId,
  ownerName,
  search,
  page,
  pageSize,
  hasFilters,
  clearFilters,
  list,
  listErrorKey,
  aging,
  opened,
  openAdvance,
  closeAdvance,
} = useAgencyAdvances()

const rows = computed(() => list.data.value?.items ?? [])
const statusOptions = computed(() =>
  ADVANCE_STATUSES.map((value) => ({ value, label: t(`owners.advances.statuses.${value}`) })),
)

const picking = ref(false)
const recording = ref(false)
const chosen = ref<string | null>(null)
// The form opens once the owner step is gone and the focus is back on "New advance":
// opened at the same time, closing the form would leave the focus nowhere.
let formWaiting = false
function onChosen(ownerId: string) {
  chosen.value = ownerId
  formWaiting = true
  picking.value = false
}
async function onPickerClosed() {
  if (!formWaiting) return
  formWaiting = false
  await nextTick()
  recording.value = true
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="advances-view">
    <h1 class="sr-only">{{ t('advances.title') }}</h1>

    <AdvancesKpiStrip
      :aging="aging.data.value ?? null"
      :loading="aging.isPending.value"
      :failed="aging.isError.value"
      @retry="aging.refetch()"
    />

    <div class="flex flex-wrap items-center gap-2">
      <FilterPill
        :model-value="status"
        :label="t('advances.filters.status')"
        :placeholder="t('advances.filters.allStatuses')"
        :options="statusOptions"
        data-testid="advances-status-filter"
        @update:model-value="status = $event as AdvanceStatus | null"
      />
      <AdvanceOwnerFilter
        v-model="ownerId"
        v-model:search="search"
        :name="ownerName"
        class="w-full sm:w-80"
      />
      <ToolbarButton
        v-if="access.canRecordAdvance.value"
        variant="default"
        class="sm:ml-auto"
        data-testid="advances-new"
        @click="picking = true"
      >
        <Plus aria-hidden="true" />{{ t('advances.new') }}
      </ToolbarButton>
    </div>

    <Alert v-if="listErrorKey" variant="destructive" role="alert" data-testid="advances-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(listErrorKey) }}
        <Button variant="outline" size="sm" @click="list.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Card
      v-else
      class="gap-0 overflow-hidden py-0 transition-opacity"
      :class="list.isPlaceholderData.value && 'opacity-60'"
      :aria-busy="list.isPlaceholderData.value"
    >
      <Empty
        v-if="!list.isPending.value && rows.length === 0"
        class="py-14"
        data-testid="advances-empty"
      >
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <HandCoins class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ t(hasFilters ? 'advances.empty.filtered' : 'advances.empty.title') }}
          </EmptyTitle>
          <EmptyDescription>
            {{ t(hasFilters ? 'advances.empty.filteredHint' : 'advances.empty.hint') }}
          </EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="hasFilters">
          <Button variant="outline" shape="pill" data-testid="advances-clear" @click="clearFilters">
            <Filter />{{ t('common.filter.clearAll') }}
          </Button>
        </EmptyContent>
      </Empty>
      <template v-else>
        <AdvancesTable
          :rows="rows"
          :loading="list.isPending.value"
          :selected="opened?.id ?? null"
          @open="openAdvance"
        />
        <div v-if="list.data.value" class="border-t px-4 py-3">
          <ListPagination
            :page="Math.min(page, Math.max(1, list.data.value.totalPages))"
            :page-size="pageSize"
            :total="list.data.value.total"
            :total-pages="list.data.value.totalPages"
            :page-sizes="PAGE_SIZES"
            @update:page="page = $event"
            @update:page-size="pageSize = $event"
          />
        </div>
      </template>
    </Card>

    <AdvanceSheet
      v-if="opened"
      :key="opened.id"
      :owner-id="opened.ownerId"
      :advance-id="opened.id"
      @close="closeAdvance"
    />
    <NewAdvanceDialog v-model:open="picking" @chosen="onChosen" @closed="onPickerClosed" />
    <OwnerAdvanceDialog
      v-if="chosen"
      :key="chosen"
      v-model:open="recording"
      :owner-id="chosen"
      @recorded="toast.success(t('advances.done.recorded'))"
    />
  </div>
</template>
