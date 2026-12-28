<script setup lang="ts">
import { computed } from 'vue'
import { Search, X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import FilterPill from '@/components/FilterPill.vue'
import RangeFilterPill from '@/components/RangeFilterPill.vue'
import TextFilterPill from '@/components/TextFilterPill.vue'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { categoryLabel, entryTypeLabel, presetRange } from '../display'
import { CATEGORIES, ENTRY_TYPES, SOURCE_TYPES, type EntryFilters } from '../types'

export type EntryFilterPatch = Partial<Omit<EntryFilters, 'page' | 'pageSize'>>

/**
 * The entries' filters (old app: the filter bar): a quick period or two days,
 * the category, the type, the source, a property code, words in the
 * description or notes, and an amount range. Each change is sent up; the page
 * keeps them in the URL.
 */
const props = defineProps<{
  filters: EntryFilters
  /** The source filter (not on a renter's account, as in the old app). */
  showSource?: boolean
  search: string
}>()
const emit = defineEmits<{ change: [patch: EntryFilterPatch]; 'update:search': [value: string] }>()

const { t, te } = useI18n()
const today = new Date().toISOString().slice(0, 10)
const PRESETS = ['month', 'lastMonth', 'year'] as const

const presetOptions = computed(() =>
  [...PRESETS, 'all' as const].map((value) => ({
    value,
    label: t(`ledger.filters.presets.${value}`),
  })),
)
/** The quick period the days match, if any. */
const preset = computed<string | null>({
  get: () => {
    const { from, to } = props.filters
    if (!from && !to) return null
    return (
      PRESETS.find((p) => {
        const range = presetRange(p)
        return range.from === from && range.to === to
      }) ?? null
    )
  },
  set: (value) => {
    if (!value) return emit('change', { from: '', to: '' })
    emit('change', presetRange(value as (typeof PRESETS)[number]))
  },
})
const categoryOptions = computed(() =>
  CATEGORIES.map((value) => ({ value, label: categoryLabel(t, te, value) })),
)
const typeOptions = computed(() =>
  ENTRY_TYPES.map((value) => ({ value, label: entryTypeLabel(t, te, value) })),
)
const sourceOptions = computed(() =>
  SOURCE_TYPES.map((value) => ({ value, label: t(`ledger.filters.sources.${value}`) })),
)
const pill = (value: string) => value || null

const narrowed = computed(() => {
  const f = props.filters
  return !!(
    f.from ||
    f.to ||
    f.category ||
    f.entryType ||
    f.sourceType ||
    f.propertyCode ||
    f.counterparty ||
    props.search ||
    f.amountMin !== undefined ||
    f.amountMax !== undefined
  )
})
function clearAll() {
  emit('update:search', '')
  emit('change', {
    from: '',
    to: '',
    category: '',
    entryType: '',
    sourceType: '',
    propertyCode: '',
    counterparty: '',
    search: '',
    amountMin: undefined,
    amountMax: undefined,
  })
}
</script>

<template>
  <div class="flex flex-wrap items-center gap-2" data-testid="ledger-entry-filters">
    <InputGroup class="h-9 w-full rounded-full sm:w-60">
      <InputGroupAddon>
        <Search aria-hidden="true" />
      </InputGroupAddon>
      <InputGroupInput
        :model-value="search"
        type="search"
        maxlength="200"
        :aria-label="t('ledger.filters.search')"
        :placeholder="t('ledger.filters.searchPlaceholder')"
        data-testid="ledger-entries-search"
        @update:model-value="emit('update:search', String($event ?? ''))"
      />
    </InputGroup>
    <FilterPill
      v-model="preset"
      :label="t('ledger.filters.period')"
      :options="presetOptions"
      data-testid="ledger-preset"
    />
    <div
      class="flex items-center gap-1.5 text-sm text-muted-foreground"
      role="group"
      :aria-label="t('ledger.filters.days')"
    >
      <DatePicker
        :model-value="filters.from"
        :max="filters.to || today"
        :placeholder="t('ledger.filters.from')"
        class="h-9 w-36"
        data-testid="ledger-from"
        @update:model-value="emit('change', { from: $event ?? '' })"
      />
      <span aria-hidden="true">–</span>
      <DatePicker
        :model-value="filters.to"
        :min="filters.from || undefined"
        :placeholder="t('ledger.filters.to')"
        class="h-9 w-36"
        data-testid="ledger-to"
        @update:model-value="emit('change', { to: $event ?? '' })"
      />
    </div>
    <FilterPill
      :model-value="pill(filters.category)"
      :label="t('ledger.filters.category')"
      :options="categoryOptions"
      data-testid="ledger-category"
      @update:model-value="emit('change', { category: $event ?? '' })"
    />
    <FilterPill
      :model-value="pill(filters.entryType)"
      :label="t('ledger.filters.entryType')"
      :options="typeOptions"
      data-testid="ledger-entry-type"
      @update:model-value="emit('change', { entryType: $event ?? '' })"
    />
    <FilterPill
      v-if="showSource"
      :model-value="pill(filters.sourceType)"
      :label="t('ledger.filters.source')"
      :options="sourceOptions"
      data-testid="ledger-source"
      @update:model-value="emit('change', { sourceType: $event ?? '' })"
    />
    <TextFilterPill
      :model-value="pill(filters.propertyCode)"
      :label="t('ledger.filters.propertyCode')"
      data-testid="ledger-property-code"
      @update:model-value="emit('change', { propertyCode: ($event ?? '').slice(0, 32) })"
    />
    <RangeFilterPill
      :model-value="{ min: filters.amountMin, max: filters.amountMax }"
      :label="t('ledger.filters.amount')"
      data-testid="ledger-amount"
      @update:model-value="emit('change', { amountMin: $event.min, amountMax: $event.max })"
    />
    <Button
      v-if="filters.counterparty"
      variant="outline"
      size="sm"
      shape="pill"
      data-testid="ledger-counterparty"
      @click="emit('change', { counterparty: '' })"
    >
      {{ t('ledger.filters.counterparty') }}
      <X />
    </Button>
    <Button
      v-if="narrowed"
      variant="ghost"
      size="sm"
      data-testid="ledger-filters-clear"
      @click="clearAll"
    >
      {{ t('ledger.filters.clear') }}
    </Button>
  </div>
</template>
