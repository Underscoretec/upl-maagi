<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Plus, Search, Upload } from '@lucide/vue'
import { watchDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import {
  PROSPECT_SOURCES,
  PROSPECT_STATUSES,
  type ProspectSource,
  type ProspectStatus,
} from '../types'

/**
 * Search (email or phone: GET /prospects can't search names yet, backend
 * request #16) and the stage and source filters on the left; "Import" and
 * "New prospect" on the right.
 */
const props = defineProps<{
  status: ProspectStatus | null
  source: ProspectSource | null
  search: string
}>()
const emit = defineEmits<{
  'update:status': [ProspectStatus | null]
  'update:source': [ProspectSource | null]
  'update:search': [string]
  clear: []
  import: []
  new: []
}>()

const { t } = useI18n()
const statusOptions = computed(() =>
  PROSPECT_STATUSES.map((value) => ({ value, label: t(`prospects.statuses.${value}`) })),
)
const sourceOptions = computed(() =>
  PROSPECT_SOURCES.map((value) => ({ value, label: t(`prospects.sources.${value}`) })),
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
    if (value.trim() !== props.search) emit('update:search', value.trim())
  },
  { debounce: 300 },
)
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <InputGroup class="h-9 w-full rounded-full sm:w-72">
      <InputGroupAddon>
        <Search aria-hidden="true" />
      </InputGroupAddon>
      <InputGroupInput
        v-model="text"
        type="search"
        :aria-label="t('prospects.filters.search')"
        :placeholder="t('prospects.filters.searchPlaceholder')"
        data-testid="prospect-search"
      />
    </InputGroup>
    <FilterPill
      :model-value="status"
      :label="t('prospects.filters.status')"
      :options="statusOptions"
      data-testid="prospect-status-filter"
      @update:model-value="emit('update:status', $event as ProspectStatus | null)"
    />
    <FilterPill
      :model-value="source"
      :label="t('prospects.filters.source')"
      :options="sourceOptions"
      data-testid="prospect-source-filter"
      @update:model-value="emit('update:source', $event as ProspectSource | null)"
    />
    <ClearFiltersButton
      v-if="status || source || search"
      data-testid="clear-filters"
      @click="emit('clear')"
    />
    <div class="ml-auto flex items-center gap-2">
      <Button
        variant="outline"
        size="lg"
        class="rounded-full px-3"
        data-testid="import-prospects"
        @click="emit('import')"
      >
        <Upload />
        {{ t('prospects.actions.import') }}
      </Button>
      <Button size="lg" class="rounded-full px-3" data-testid="new-prospect" @click="emit('new')">
        <Plus />
        {{ t('prospects.actions.new') }}
      </Button>
    </div>
  </div>
</template>
