<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Download, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListSearch from '@/components/ListSearch.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import type { BulkOwnerStatus } from '../api'
import { useOwnerCategories } from '../composables/useOwnerCategories'
import { OWNER_STATUSES, type OwnerStatus, type OwnerType } from '../types'

/** Filters on the left; bulk options and "Add owner" on the right. */
defineProps<{
  /** Owners ticked in the table. */
  selectedCount: number
  /** An export is under way. */
  exporting?: boolean
  /** There are owners to export (the filtered list is not empty). */
  canExport: boolean
  /** The user may change statuses (owners:approve). */
  canChangeStatus: boolean
  /** The user may import owners from a file (tenant:bulk_import). */
  canImport: boolean
  /** The search the list applies (from the URL). */
  search: string
  /** The list is loading. */
  searching?: boolean
  /** A filter or search applies: "Clear filters" shows. */
  hasFilters?: boolean
}>()
const emit = defineEmits<{
  export: []
  bulkStatus: [status: BulkOwnerStatus]
  import: []
  'update:search': [search: string]
  clear: []
}>()
const status = defineModel<OwnerStatus | null>('status', { default: null })
const ownerType = defineModel<OwnerType | null>('ownerType', { default: null })

const { t } = useI18n()
const auth = useAuthStore()

const statusOptions = computed(() =>
  OWNER_STATUSES.map((value) => ({ value, label: t(`owners.statuses.${value}`) })),
)

// The country's categories, plus the type filtered on (a link may name one it no longer offers).
const categories = useOwnerCategories(() => ownerType.value ?? undefined)
const typeOptions = computed(() =>
  categories.value.map((value) => ({ value, label: t(`owners.types.${value}`) })),
)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <ListSearch
      :model-value="search"
      :label="t('owners.filters.search')"
      :placeholder="t('owners.filters.searchPlaceholder')"
      :busy="searching"
      data-testid="owners-search"
      @update:model-value="emit('update:search', $event)"
    />
    <FilterPill
      :model-value="status"
      :label="t('owners.filters.status')"
      :options="statusOptions"
      data-testid="status-filter"
      @update:model-value="status = $event as OwnerStatus | null"
    />
    <FilterPill
      :model-value="ownerType"
      :label="t('owners.filters.type')"
      :options="typeOptions"
      data-testid="type-filter"
      @update:model-value="ownerType = $event as OwnerType | null"
    />
    <ClearFiltersButton v-if="hasFilters" data-testid="clear-filters" @click="emit('clear')" />

    <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <ToolbarButton :disabled="exporting" data-testid="bulk-options">
            <Download />
            {{ t('owners.actions.bulk') }}
          </ToolbarButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="min-w-56">
          <DropdownMenuItem
            :disabled="exporting || !canExport"
            data-testid="owners-export"
            @select="emit('export')"
          >
            {{ exporting ? t('owners.bulk.exporting') : t('owners.actions.export') }}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuLabel class="pb-0 text-sm font-medium" data-testid="owners-bulk-heading">
            {{ t('owners.actions.changeStatus') }}
          </DropdownMenuLabel>
          <DropdownMenuLabel
            class="pt-0.5 text-xs font-normal text-muted-foreground"
            data-testid="owners-bulk-hint"
          >
            {{
              selectedCount > 0
                ? t('owners.bulk.selected', { n: selectedCount }, selectedCount)
                : t('owners.bulk.selectHint')
            }}
          </DropdownMenuLabel>
          <DropdownMenuItem
            :disabled="!canChangeStatus || selectedCount === 0"
            data-testid="owners-bulk-activate"
            @select="emit('bulkStatus', 'active')"
          >
            {{ t('owners.bulk.activate') }}
          </DropdownMenuItem>
          <DropdownMenuItem
            :disabled="!canChangeStatus || selectedCount === 0"
            data-testid="owners-bulk-deactivate"
            @select="emit('bulkStatus', 'inactive')"
          >
            {{ t('owners.bulk.deactivate') }}
          </DropdownMenuItem>
          <DropdownMenuLabel
            v-if="!canChangeStatus"
            class="text-xs font-normal text-muted-foreground"
            data-testid="owners-bulk-nopermission"
          >
            {{ t('owners.bulk.noPermission') }}
          </DropdownMenuLabel>
        </DropdownMenuContent>
      </DropdownMenu>

      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <ToolbarButton variant="default" data-testid="add-owner">
            <Plus />
            {{ t('owners.actions.add') }}
            <ChevronDown />
          </ToolbarButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-auto min-w-56">
          <DropdownMenuItem v-if="auth.can('owners:create')" as-child>
            <RouterLink :to="{ name: 'agency.owners.new' }" data-testid="new-owner">
              {{ t('owners.actions.addOne') }}
            </RouterLink>
          </DropdownMenuItem>
          <DropdownMenuItem
            :disabled="!canImport"
            class="justify-between gap-4 whitespace-nowrap"
            data-testid="owners-import"
            @select="emit('import')"
          >
            {{ t('owners.actions.import') }}
            <span v-if="!canImport" class="text-xs text-muted-foreground">
              {{ t('owners.import.noPermission') }}
            </span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </div>
</template>
