<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Download, Hourglass, Plus, Search } from '@lucide/vue'
import { watchDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Toggle } from '@/components/ui/toggle'
import { EXPIRING_WITHIN_DAYS } from '../api'
import { FILTERABLE_LEASE_STATUSES, type FilterableLeaseStatus } from '../types'

/** Search and filters on the left, "New lease" on the right (for those who may create one). */
const props = defineProps<{
  status: FilterableLeaseStatus | null
  expiring: boolean
  search: string
  canCreate: boolean
  /** A filter or the search is on: offer to clear them. */
  hasFilters: boolean
}>()
const emit = defineEmits<{
  'update:status': [FilterableLeaseStatus | null]
  'update:expiring': [boolean]
  'update:search': [string]
  clear: []
  export: []
}>()

const { t } = useI18n()

const statusOptions = computed(() =>
  FILTERABLE_LEASE_STATUSES.map((value) => ({ value, label: t(`leases.statuses.${value}`) })),
)

// Typed text goes to the URL after a pause; a URL change (e.g. "Clear filters") comes back.
const text = ref(props.search)
watch(
  () => props.search,
  (value) => {
    if (value !== text.value.trim()) text.value = value
  },
)
watchDebounced(
  text,
  (value) => {
    if (value.trim() !== props.search) emit('update:search', value)
  },
  { debounce: 300 },
)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <InputGroup class="h-9 w-full rounded-full sm:w-80">
      <InputGroupAddon>
        <Search aria-hidden="true" />
      </InputGroupAddon>
      <InputGroupInput
        v-model="text"
        type="search"
        :aria-label="t('leases.filters.search')"
        :placeholder="t('leases.filters.searchPlaceholder')"
        data-testid="lease-search"
      />
    </InputGroup>
    <FilterPill
      :model-value="status"
      :label="t('leases.filters.status')"
      :options="statusOptions"
      data-testid="lease-status-filter"
      @update:model-value="emit('update:status', $event as FilterableLeaseStatus | null)"
    />
    <!-- An on/off filter: the shadcn Toggle, styled like the filter pills. -->
    <Toggle
      variant="outline"
      size="lg"
      class="rounded-full bg-background px-3 font-light dark:bg-input/30 data-[state=on]:border-primary data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:ring-1 data-[state=on]:ring-primary dark:data-[state=on]:bg-input/30"
      :model-value="expiring"
      data-testid="lease-expiring-filter"
      @update:model-value="emit('update:expiring', $event)"
    >
      <Hourglass />
      {{ t('leases.filters.expiring', { days: EXPIRING_WITHIN_DAYS }) }}
    </Toggle>
    <ClearFiltersButton v-if="hasFilters" data-testid="clear-filters" @click="emit('clear')" />

    <div class="ml-auto flex items-center gap-2">
      <Button
        variant="outline"
        size="lg"
        class="rounded-full px-3"
        data-testid="export-leases"
        @click="emit('export')"
      >
        <Download />
        {{ t('leases.export.open') }}
      </Button>
      <Button v-if="canCreate" size="lg" class="rounded-full px-3" as-child>
        <RouterLink :to="{ name: 'agency.leases.new' }" data-testid="new-lease">
          <Plus />
          {{ t('leases.actions.new') }}
        </RouterLink>
      </Button>
    </div>
  </div>
</template>
