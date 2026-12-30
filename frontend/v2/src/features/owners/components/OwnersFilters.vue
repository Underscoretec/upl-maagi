<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import SortPill from '@/components/SortPill.vue'
import TextFilterPill from '@/components/TextFilterPill.vue'
import type { OwnerQueryFilter } from '../composables/useOwnerList'
import {
  DEFAULT_OWNER_SORT,
  OWNER_CONTACT_FILTERS,
  OWNER_DOCUMENTS_FILTERS,
  OWNER_ENGAGEMENT_FILTERS,
  OWNER_PAYOUT_FILTERS,
  OWNER_PROPERTIES_FILTERS,
  OWNER_SORTS,
  type OwnerListFilters,
} from '../types'

/** The owner directory's other filters (maagi-ui's filters drawer), as v2 filter pills, and the order. */
defineProps<{ filters: OwnerListFilters }>()
const emit = defineEmits<{ set: [key: OwnerQueryFilter, value: string | null] }>()
const { t } = useI18n()

const options = (group: string, values: readonly string[]) =>
  values.map((value) => ({ value, label: t(`owners.filters.options.${group}.${value}`) }))

const pills = computed(() => [
  { key: 'contact' as const, values: OWNER_CONTACT_FILTERS },
  { key: 'properties' as const, values: OWNER_PROPERTIES_FILTERS },
  { key: 'engagement' as const, values: OWNER_ENGAGEMENT_FILTERS },
  { key: 'payoutAccount' as const, values: OWNER_PAYOUT_FILTERS },
  { key: 'documents' as const, values: OWNER_DOCUMENTS_FILTERS },
])
const sortOptions = computed(() =>
  Object.keys(OWNER_SORTS).map((value) => ({ value, label: t(`owners.sort.${value}`) })),
)
</script>

<template>
  <FilterPill
    v-for="pill in pills"
    :key="pill.key"
    :model-value="filters[pill.key] ?? null"
    :label="t(`owners.filters.${pill.key}`)"
    :options="options(pill.key, pill.values)"
    :data-testid="`${pill.key}-filter`"
    @update:model-value="emit('set', pill.key, $event)"
  />
  <TextFilterPill
    :model-value="filters.contactName ?? null"
    :label="t('owners.filters.contactName')"
    data-testid="contact-name-filter"
    @update:model-value="emit('set', 'contactName', $event)"
  />
  <SortPill
    :model-value="filters.sort ?? null"
    :label="t('owners.filters.sort')"
    :options="sortOptions"
    :default-value="DEFAULT_OWNER_SORT"
    data-testid="sort-filter"
    @update:model-value="emit('set', 'sort', $event)"
  />
</template>
