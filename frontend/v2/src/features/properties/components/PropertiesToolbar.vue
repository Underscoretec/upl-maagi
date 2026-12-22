<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Download, Plus, RefreshCw } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import RangeFilterPill from '@/components/RangeFilterPill.vue'
import SortPill from '@/components/SortPill.vue'
import TextFilterPill from '@/components/TextFilterPill.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { currencyDigits } from '../create/units'
import {
  DEFAULT_PROPERTY_SORT,
  FILTER_STATUSES,
  PROPERTY_SORTS,
  PROPERTY_TYPES,
  type FilterStatus,
  type PropertyListFilters,
  type PropertySort,
  type PropertyType,
} from '../types'

/** Filters on the left; refresh, export and "Add property" on the right. */
defineProps<{
  owners: readonly { value: string; label: string }[]
  /** The filters applied (from the URL). */
  filters: PropertyListFilters
  /** A refetch is running: the refresh icon turns. */
  refreshing?: boolean
}>()
const status = defineModel<FilterStatus | null>('status', { default: null })
const owner = defineModel<string | null>('owner', { default: null })
const emit = defineEmits<{
  refresh: []
  'update:type': [type: PropertyType | null]
  'update:valueRange': [range: { min?: number; max?: number }]
  'update:bedrooms': [bedrooms: number | null]
  'update:areaRange': [range: { min?: number; max?: number }]
  'update:city': [city: string | null]
  'update:sort': [sort: PropertySort | null]
}>()

const { t } = useI18n()
const auth = useAuthStore()

const statusOptions = computed(() =>
  FILTER_STATUSES.map((value) => ({ value, label: t(`properties.statuses.${value}`) })),
)
const typeOptions = computed(() =>
  PROPERTY_TYPES.map((value) => ({ value, label: t(`properties.types.${value}`) })),
)
/** "At least": 1+ to 5+ bedrooms. */
const bedroomOptions = [1, 2, 3, 4, 5].map((n) => ({
  value: String(n),
  label: t('properties.filters.bedroomsAtLeast', { n }),
}))
const sortOptions = computed(() =>
  (Object.keys(PROPERTY_SORTS) as PropertySort[]).map((value) => ({
    value,
    label: t(`properties.sort.${value}`),
  })),
)

// The value is in the agency's currency, in minor units (XOF has none, EUR has two).
const { currency } = useAgencyCurrency()
const digits = computed(() => currencyDigits(currency.value))
const valueScale = computed(() => 10 ** digits.value)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <FilterPill
      :model-value="filters.type ?? null"
      :label="t('properties.filters.type')"
      :options="typeOptions"
      data-testid="type-filter"
      @update:model-value="emit('update:type', $event as PropertyType | null)"
    />
    <FilterPill
      :model-value="status"
      :label="t('properties.filters.status')"
      :options="statusOptions"
      data-testid="status-filter"
      @update:model-value="status = $event as FilterStatus | null"
    />
    <RangeFilterPill
      :model-value="{ min: filters.minValue, max: filters.maxValue }"
      :label="t('properties.filters.value')"
      :scale="valueScale"
      :decimals="digits"
      data-testid="value-filter"
      @update:model-value="emit('update:valueRange', $event)"
    />
    <FilterPill
      :model-value="filters.minBedrooms ? String(filters.minBedrooms) : null"
      :label="t('properties.filters.bedrooms')"
      :options="bedroomOptions"
      data-testid="bedrooms-filter"
      @update:model-value="emit('update:bedrooms', $event ? Number($event) : null)"
    />
    <TextFilterPill
      :model-value="filters.city ?? null"
      :label="t('properties.filters.city')"
      data-testid="city-filter"
      @update:model-value="emit('update:city', $event)"
    />
    <FilterPill
      v-model="owner"
      :label="t('properties.filters.owner')"
      :options="owners"
      data-testid="owner-filter"
    />
    <RangeFilterPill
      :model-value="{ min: filters.minArea, max: filters.maxArea }"
      :label="t('properties.filters.area')"
      data-testid="area-filter"
      @update:model-value="emit('update:areaRange', $event)"
    />
    <SortPill
      :model-value="filters.sort ?? null"
      :label="t('properties.filters.sort')"
      :options="sortOptions"
      :default-value="DEFAULT_PROPERTY_SORT"
      data-testid="sort-filter"
      @update:model-value="emit('update:sort', $event as PropertySort | null)"
    />

    <div class="flex flex-wrap items-center gap-2 lg:ml-auto">
      <Button
        variant="outline"
        size="lg"
        class="rounded-full px-3 font-light"
        :disabled="refreshing"
        data-testid="properties-refresh"
        @click="emit('refresh')"
      >
        <RefreshCw :class="refreshing && 'animate-spin motion-reduce:animate-none'" />
        {{ t('properties.actions.refresh') }}
      </Button>

      <!-- PLACEHOLDER: export (GET /properties/export) and importing are not built yet. -->
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="outline" size="lg" class="rounded-full px-3 font-light">
            <Download />
            {{ t('properties.actions.export') }}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="min-w-48">
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
            {{ t('common.comingSoon') }}
          </DropdownMenuLabel>
          <DropdownMenuItem disabled>{{ t('properties.actions.exportCsv') }}</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button size="lg" class="rounded-full px-3" data-testid="add-property">
            <Plus />
            {{ t('properties.actions.add') }}
            <ChevronDown />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-auto min-w-56">
          <DropdownMenuItem v-if="auth.can('properties:create')" as-child>
            <RouterLink :to="{ name: 'agency.properties.new' }" data-testid="new-property">
              {{ t('properties.actions.addOne') }}
            </RouterLink>
          </DropdownMenuItem>
          <DropdownMenuItem disabled class="justify-between gap-4 whitespace-nowrap">
            {{ t('properties.actions.import') }}
            <span class="text-xs text-muted-foreground">{{ t('common.comingSoon') }}</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </div>
</template>
