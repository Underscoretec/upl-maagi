<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, CircleAlert, Plus, RefreshCw, Siren, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ListSearch from '@/components/ListSearch.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import ContractorCards from '../components/ContractorCards.vue'
import ContractorFormDialog from '../components/ContractorFormDialog.vue'
import ContractorPanel from '../components/ContractorPanel.vue'
import ContractorStatusDialog from '../components/ContractorStatusDialog.vue'
import ContractorTable from '../components/ContractorTable.vue'
import { CONTRACTOR_PAGE_SIZES, useContractorList } from '../composables/useContractorList'
import { categoryLabel } from '../display'
import {
  CONTRACTOR_STATUSES,
  contractorLoadErrorKey,
  SPECIALTIES,
  type ContractorAction,
} from '../requests/contractors'
import type { Contractor } from '../requests/types'

/** Maintenance dashboard → Contractor Management (GET /maintenance/contractors). */
const { t } = useI18n()
const {
  list,
  filters,
  narrowed,
  matches,
  rows,
  figures,
  page,
  pageSize,
  totalPages,
  openedId,
  opened,
  open,
  setFilter,
  setPage,
  setPageSize,
  clearFilters,
} = useContractorList()

const forbidden = computed(() => isApiError(list.error.value) && list.error.value.status === 403)
const statuses = computed(() =>
  CONTRACTOR_STATUSES.map((value) => ({
    value,
    label: t(`maintenance.contractors.statuses.${value}`),
  })),
)
const specialties = computed(() =>
  SPECIALTIES.map((value) => ({ value, label: categoryLabel(value, t) })),
)

/** The form: closed, empty, or filled with the contractor being changed. */
const form = ref<{ contractor?: Contractor } | null>(null)
const changing = ref<{ contractor: Contractor; action: ContractorAction } | null>(null)
</script>

<template>
  <div class="@container grid grid-cols-1 gap-5 py-2" data-testid="contractors-view">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div class="flex min-w-0 items-start gap-3">
        <Button variant="outline" size="icon-sm" as-child>
          <RouterLink
            :to="{ name: 'agency.maintenance' }"
            :aria-label="t('maintenance.contractors.back')"
          >
            <ArrowLeft aria-hidden="true" />
          </RouterLink>
        </Button>
        <div class="grid min-w-0 gap-1">
          <h1 class="text-xl font-semibold tracking-tight">
            {{ t('maintenance.contractors.title') }}
          </h1>
          <p class="text-table text-muted-foreground">
            {{ t('maintenance.contractors.subtitle') }}
          </p>
        </div>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button
          variant="outline"
          shape="pill"
          size="sm"
          :disabled="list.isFetching.value"
          data-testid="contractors-refresh"
          @click="list.refetch()"
        >
          <RefreshCw :class="list.isFetching.value && 'animate-spin'" aria-hidden="true" />
          {{ t('maintenance.refresh') }}
        </Button>
        <Button shape="pill" size="sm" data-testid="contractors-add" @click="form = {}">
          <Plus aria-hidden="true" />{{ t('maintenance.contractors.add') }}
        </Button>
      </div>
    </header>

    <ContractorCards :figures="figures" :loading="list.isPending.value" />

    <div class="flex flex-wrap items-center gap-2">
      <ListSearch
        :model-value="filters.search"
        :label="t('maintenance.contractors.search')"
        :placeholder="t('maintenance.contractors.search')"
        @update:model-value="setFilter('q', $event)"
      />
      <FilterPill
        :model-value="filters.status ?? null"
        :label="t('maintenance.contractors.columns.status')"
        :options="statuses"
        data-testid="contractors-filter-status"
        @update:model-value="setFilter('status', $event ?? null)"
      />
      <FilterPill
        :model-value="filters.specialty ?? null"
        :label="t('maintenance.contractors.columns.specialties')"
        :options="specialties"
        data-testid="contractors-filter-specialty"
        @update:model-value="setFilter('specialty', $event ?? null)"
      />
      <ToolbarButton
        :active="filters.emergency"
        :aria-pressed="filters.emergency"
        data-testid="contractors-filter-emergency"
        @click="setFilter('emergency', filters.emergency ? null : 'true')"
      >
        <Siren aria-hidden="true" />{{ t('maintenance.contractors.emergencyOnly') }}
      </ToolbarButton>
      <ClearFiltersButton v-if="narrowed" data-testid="contractors-clear" @click="clearFilters" />
    </div>

    <div class="overflow-hidden rounded-xl border bg-card">
      <Alert
        v-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="contractors-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(contractorLoadErrorKey(list.error.value)) }}
          <Button
            v-if="!forbidden"
            variant="outline"
            size="sm"
            :disabled="list.isFetching.value"
            data-testid="contractors-retry"
            @click="list.refetch()"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-if="list.isPending.value"
        class="grid gap-2 p-3"
        role="status"
        :aria-label="t('maintenance.contractors.loading')"
      >
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>
      <!-- A failed refresh keeps the rows already read under its message. -->
      <template v-else-if="list.data.value">
        <Empty v-if="!rows.length" class="py-14" data-testid="contractors-empty">
          <EmptyHeader>
            <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
              <Users class="size-6" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">{{
              t('maintenance.contractors.empty.title')
            }}</EmptyTitle>
            <EmptyDescription>
              {{ t(`maintenance.contractors.empty.${narrowed ? 'filtered' : 'hint'}`) }}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
        <template v-else>
          <ContractorTable
            :rows="rows"
            @open="open"
            @edit="form = { contractor: $event }"
            @change="(contractor, action) => (changing = { contractor, action })"
          />
          <div class="border-t px-4 py-3">
            <ListPagination
              :page="page"
              :page-size="pageSize"
              :page-sizes="CONTRACTOR_PAGE_SIZES"
              :total="matches.length"
              :total-pages="totalPages"
              @update:page="setPage"
              @update:page-size="setPageSize"
            />
          </div>
        </template>
      </template>
    </div>

    <ContractorPanel
      v-if="openedId && list.data.value"
      :contractor="opened"
      @close="open()"
      @edit="opened && (form = { contractor: opened })"
      @change="opened && (changing = { contractor: opened, action: $event })"
    />
    <ContractorFormDialog v-if="form" :contractor="form.contractor" @close="form = null" />
    <ContractorStatusDialog
      v-if="changing"
      :contractor="changing.contractor"
      :action="changing.action"
      @close="changing = null"
    />
  </div>
</template>
