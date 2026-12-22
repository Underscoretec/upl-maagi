<script setup lang="ts">
import ToolbarButton from '@/components/ToolbarButton.vue'
import { computed } from 'vue'
import {
  Banknote,
  CircleCheck,
  ClipboardList,
  DoorOpen,
  KeyRound,
  Percent,
  Plus,
  Tag,
  Wallet,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'

import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import PropertyCard from '@/features/properties/components/PropertyCard.vue'
import { FILTER_STATUSES, PROPERTY_TYPES, type ApiProperty } from '@/features/properties/types'
import type { Paginated } from '@/lib/api'
import { formatMoney, formatNumber } from '@/lib/format'
import { OWNER_LISTING_TYPES, type OwnerPropertyFilters, type OwnerPropertyStats } from '../types'

/**
 * The "Properties" tab: figures on top, the filters (status, type, listing
 * type) and "Add property", then the owner's properties as the same cards the
 * properties list uses. The filters are sent to the server: nothing here
 * filters a page in the browser.
 */
const props = defineProps<{
  stats: OwnerPropertyStats | undefined
  statsErrorKey: string | null
  page: Paginated<ApiProperty> | undefined
  loading: boolean
  errorKey: string | null
  filters: OwnerPropertyFilters
  hasFilters: boolean
  /** Shown on every card as the owner. */
  ownerName: string
  canCreate: boolean
}>()
const emit = defineEmits<{
  'update:page': [page: number]
  'update:filter': [name: 'status' | 'type' | 'listing', value: string | null]
  retry: []
}>()

const { t, locale } = useI18n()
const { currency: agencyCurrency } = useAgencyCurrency()

const num = (value: number | undefined) =>
  value === undefined ? '—' : formatNumber(value, locale.value)
const money = (amount: number | undefined) =>
  props.stats && amount !== undefined
    ? formatMoney(
        { amount: Math.round(amount), currency: props.stats.currency || agencyCurrency.value },
        locale.value,
      )
    : '—'

/**
 * The eight figures of the design (GET /owners/{id}/properties/stats). The
 * stats API keeps no history, so no "vs last month" change is shown.
 */
const kpis = computed(() => {
  const s = props.stats
  return [
    { id: 'total', icon: ClipboardList, value: num(s?.total_properties) },
    { id: 'active', icon: CircleCheck, value: num(s?.active_properties) },
    { id: 'occupied', icon: DoorOpen, value: num(s?.occupied_properties) },
    { id: 'totalValue', icon: Banknote, value: money(s?.total_value) },
    { id: 'revenue', icon: Wallet, value: money(s?.monthly_revenue) },
    {
      id: 'occupancy',
      icon: Percent,
      value: s ? `${formatNumber(Math.round(s.occupancy_rate), locale.value)} %` : '—',
    },
    { id: 'forSale', icon: Tag, value: num(s?.for_sale_count) },
    { id: 'forRent', icon: KeyRound, value: num(s?.for_rent_count) },
  ] as const
})

const statusOptions = computed(() =>
  FILTER_STATUSES.map((value) => ({ value, label: t(`properties.statuses.${value}`) })),
)
const typeOptions = computed(() =>
  PROPERTY_TYPES.filter((value) => value !== 'unknown').map((value) => ({
    value,
    label: t(`properties.types.${value}`),
  })),
)
const listingOptions = computed(() =>
  OWNER_LISTING_TYPES.map((value) => ({
    value,
    label: t(`owners.detail.properties.listing.${value}`),
  })),
)
</script>

<template>
  <div class="grid gap-4" data-testid="owner-properties">
    <section
      class="grid grid-cols-2 gap-3 lg:grid-cols-4"
      :aria-label="t('owners.detail.properties.figures')"
      data-testid="owner-property-kpis"
    >
      <StatCard
        v-for="kpi in kpis"
        :key="kpi.id"
        :label="t(`owners.detail.properties.${kpi.id}`)"
        :value="kpi.value"
        :icon="kpi.icon"
        :data-testid="`owner-property-kpi-${kpi.id}`"
      />
    </section>
    <p v-if="statsErrorKey" class="text-xs text-destructive" role="alert">{{ t(statsErrorKey) }}</p>

    <div class="flex flex-wrap items-center gap-2">
      <FilterPill
        :model-value="filters.status ?? null"
        :label="t('properties.filters.status')"
        :options="statusOptions"
        data-testid="owner-filter-status"
        @update:model-value="emit('update:filter', 'status', $event)"
      />
      <FilterPill
        :model-value="filters.propertyType ?? null"
        :label="t('properties.filters.type')"
        :options="typeOptions"
        data-testid="owner-filter-type"
        @update:model-value="emit('update:filter', 'type', $event)"
      />
      <FilterPill
        :model-value="filters.listingType ?? null"
        :label="t('owners.detail.properties.listing.label')"
        :options="listingOptions"
        data-testid="owner-filter-listing"
        @update:model-value="emit('update:filter', 'listing', $event)"
      />
      <ToolbarButton
        v-if="canCreate"
        variant="default"
        class="sm:ml-auto"
        as-child
        data-testid="owner-property-add"
      >
        <RouterLink :to="{ name: 'agency.properties.new' }">
          <Plus aria-hidden="true" />{{ t('properties.actions.add') }}
        </RouterLink>
      </ToolbarButton>
    </div>

    <div v-if="loading && !page" class="grid gap-2" data-testid="owner-properties-loading">
      <Skeleton v-for="n in 4" :key="n" class="h-24 rounded-lg" />
    </div>

    <Alert
      v-else-if="errorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-properties-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <p
      v-else-if="!page || page.items.length === 0"
      class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
      data-testid="owner-properties-empty"
    >
      {{
        hasFilters
          ? t('owners.detail.properties.emptyFiltered')
          : t('owners.detail.properties.empty')
      }}
    </p>

    <template v-else>
      <div class="divide-y border-y" data-testid="owner-properties-list">
        <PropertyCard
          v-for="property in page.items"
          :key="property.id"
          :property="property"
          :owner-name="ownerName"
        />
      </div>
      <ListPagination
        :page="page.page"
        :page-size="page.pageSize"
        :total="page.total"
        :total-pages="page.totalPages"
        @update:page="emit('update:page', $event)"
      />
    </template>
  </div>
</template>
