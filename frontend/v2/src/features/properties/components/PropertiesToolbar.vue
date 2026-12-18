<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Download, Plus, RefreshCw } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/features/auth/store'
import { FILTER_STATUSES, type FilterStatus } from '../types'

/** Filters on the left; refresh, export and "Add property" on the right. */
defineProps<{
  owners: readonly { value: string; label: string }[]
  /** A refetch is running: the refresh icon turns. */
  refreshing?: boolean
}>()
const status = defineModel<FilterStatus | null>('status', { default: null })
const owner = defineModel<string | null>('owner', { default: null })
const emit = defineEmits<{ refresh: [] }>()

const { t } = useI18n()
const auth = useAuthStore()

const statusOptions = computed(() =>
  FILTER_STATUSES.map((value) => ({ value, label: t(`properties.statuses.${value}`) })),
)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <!-- PLACEHOLDER (soon): GET /properties cannot filter by type, rent, bedrooms, city or
         area yet (type and city are documented but ignored by the handler). -->
    <FilterPill :label="t('properties.filters.type')" :options="[]" soon />
    <FilterPill
      :model-value="status"
      :label="t('properties.filters.status')"
      :options="statusOptions"
      data-testid="status-filter"
      @update:model-value="status = $event as FilterStatus | null"
    />
    <FilterPill :label="t('properties.filters.rent')" :options="[]" soon />
    <FilterPill :label="t('properties.filters.bedrooms')" :options="[]" soon />
    <FilterPill :label="t('properties.filters.city')" :options="[]" soon />
    <FilterPill
      v-model="owner"
      :label="t('properties.filters.owner')"
      :options="owners"
      data-testid="owner-filter"
    />
    <FilterPill :label="t('properties.filters.area')" :options="[]" soon />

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
