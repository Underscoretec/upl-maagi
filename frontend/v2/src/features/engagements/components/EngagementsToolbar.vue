<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Hourglass, Plus, Search } from '@lucide/vue'
import { watchDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Toggle } from '@/components/ui/toggle'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import {
  ENGAGEMENT_STATUSES,
  ENGAGEMENT_TYPES,
  type EngagementStatus,
  type EngagementType,
} from '../types'

/** Search and filters on the left, "New engagement" on the right. */
const props = defineProps<{
  type: EngagementType | null
  status: EngagementStatus | null
  expiring: boolean
  search: string
  /** A filter or search applies: "Clear filters" shows. */
  hasFilters?: boolean
}>()
const emit = defineEmits<{
  'update:type': [EngagementType | null]
  'update:status': [EngagementStatus | null]
  'update:expiring': [boolean]
  'update:search': [string]
  clear: []
}>()

const { t } = useI18n()

const typeOptions = computed(() =>
  ENGAGEMENT_TYPES.map((value) => ({ value, label: t(`engagements.types.${value}`) })),
)
const statusOptions = computed(() =>
  ENGAGEMENT_STATUSES.map((value) => ({ value, label: t(`engagements.statuses.${value}`) })),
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
    <InputGroup class="h-8 w-full rounded-full sm:w-72">
      <InputGroupAddon>
        <Search aria-hidden="true" />
      </InputGroupAddon>
      <InputGroupInput
        v-model="text"
        type="search"
        :aria-label="t('engagements.filters.search')"
        :placeholder="t('engagements.filters.searchPlaceholder')"
        data-testid="engagement-search"
      />
    </InputGroup>
    <FilterPill
      :model-value="type"
      :label="t('engagements.filters.type')"
      :options="typeOptions"
      data-testid="type-filter"
      @update:model-value="emit('update:type', $event as EngagementType | null)"
    />
    <FilterPill
      :model-value="status"
      :label="t('engagements.filters.status')"
      :options="statusOptions"
      data-testid="status-filter"
      @update:model-value="emit('update:status', $event as EngagementStatus | null)"
    />
    <!-- An on/off filter: the shadcn Toggle, styled like the filter pills. -->
    <Toggle
      variant="outline"
      class="h-8 rounded-full bg-background px-3 text-[0.8125rem] font-normal [&_svg:not([class*=size-])]:size-3.5 dark:bg-input/30 data-[state=on]:border-primary data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:ring-1 data-[state=on]:ring-primary dark:data-[state=on]:bg-input/30"
      :model-value="expiring"
      data-testid="expiring-filter"
      @update:model-value="emit('update:expiring', $event)"
    >
      <Hourglass />
      {{ t('engagements.filters.expiring') }}
    </Toggle>
    <ClearFiltersButton v-if="hasFilters" data-testid="clear-filters" @click="emit('clear')" />

    <ToolbarButton variant="default" class="ml-auto" as-child>
      <RouterLink :to="{ name: 'agency.engagements.new' }" data-testid="new-engagement">
        <Plus />
        {{ t('engagements.actions.new') }}
      </RouterLink>
    </ToolbarButton>
  </div>
</template>
