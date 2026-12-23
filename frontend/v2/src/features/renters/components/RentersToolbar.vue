<script setup lang="ts">
import { computed } from 'vue'
import { Download, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListSearch from '@/components/ListSearch.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import { useRenterCategories } from '../composables/useCountryForms'
import { renterEnumLabel } from '../display'
import { RENTER_STATUSES, type RenterListFilters } from '../types'

const props = defineProps<{
  filters: RenterListFilters
  searching?: boolean
  exporting?: boolean
  /** The agency has renters to export. */
  canExport: boolean
}>()
const emit = defineEmits<{
  search: [value: string]
  status: [value: string | null]
  type: [value: string | null]
  clear: []
  import: []
  export: []
}>()

const { t, te } = useI18n()
const categories = useRenterCategories()
const auth = useAuthStore()

const statusOptions = computed(() =>
  RENTER_STATUSES.map((value) => ({ value, label: t(`renters.statuses.${value}`) })),
)
const typeOptions = computed(() =>
  categories.value.map((value) => ({ value, label: renterEnumLabel(t, te, 'types', value) })),
)
const hasFilters = computed(
  () => !!(props.filters.search || props.filters.status || props.filters.type),
)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <ListSearch
      :model-value="filters.search ?? ''"
      :label="t('renters.filters.search')"
      :placeholder="t('renters.filters.searchPlaceholder')"
      :busy="searching"
      data-testid="renters-search"
      @update:model-value="emit('search', $event)"
    />
    <FilterPill
      :model-value="filters.type ?? null"
      :label="t('renters.filters.type')"
      :options="typeOptions"
      data-testid="type-filter"
      @update:model-value="emit('type', $event ?? null)"
    />
    <FilterPill
      :model-value="filters.status ?? null"
      :label="t('renters.filters.status')"
      :options="statusOptions"
      data-testid="status-filter"
      @update:model-value="emit('status', $event ?? null)"
    />
    <ClearFiltersButton v-if="hasFilters" data-testid="clear-filters" @click="emit('clear')" />

    <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <ToolbarButton :disabled="exporting" data-testid="renters-more">
            <Download />
            {{ exporting ? t('renters.actions.exporting') : t('renters.actions.more') }}
          </ToolbarButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-auto min-w-56">
          <DropdownMenuItem
            v-if="auth.can('renters:create')"
            data-testid="renters-import"
            @select="emit('import')"
          >
            {{ t('renters.actions.import') }}
          </DropdownMenuItem>
          <DropdownMenuItem
            :disabled="exporting || !canExport"
            data-testid="renters-export"
            @select="emit('export')"
          >
            {{ t('renters.actions.export') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <ToolbarButton v-if="auth.can('leases:create')" variant="default" as-child>
        <RouterLink :to="{ name: 'agency.leases.new' }" data-testid="new-lease">
          <Plus />
          {{ t('renters.actions.newLease') }}
        </RouterLink>
      </ToolbarButton>
    </div>
  </div>
</template>
