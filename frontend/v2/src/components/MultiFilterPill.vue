<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { formatNumber } from '@/lib/format'

/**
 * FilterPill for several choices at once: the menu stays open while they are
 * ticked, and "All" clears them. The button says the choice, or how many.
 * Attributes (class, data-testid…) go to the button.
 */
defineOptions({ inheritAttrs: false })

const props = defineProps<{
  /** What is filtered: "Status". */
  label: string
  options: readonly { value: string; label: string }[]
  /** A name for this very set of choices ("In review"), instead of how many. */
  summary?: string
}>()

/** Empty when nothing is filtered. */
const model = defineModel<string[]>({ default: () => [] })

const { t, locale } = useI18n()

const chosen = computed(() => props.options.filter((option) => model.value.includes(option.value)))
const words = computed(() => {
  if (chosen.value.length === 0) return props.label
  if (props.summary) return props.summary
  if (chosen.value.length === 1) return chosen.value[0]!.label
  return t('common.filter.summary', {
    label: props.label,
    value: formatNumber(chosen.value.length, locale.value),
  })
})
const spoken = computed(() =>
  t('common.filter.summary', {
    label: props.label,
    value: chosen.value.map((option) => option.label).join(', ') || t('common.filter.all'),
  }),
)

function toggle(value: string) {
  model.value = props.options
    .map((option) => option.value)
    .filter((item) => model.value.includes(item) !== (item === value))
}
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <ToolbarButton v-bind="$attrs" :active="chosen.length > 0" :aria-label="spoken">
        <span>{{ words }}</span>
        <ChevronDown class="text-muted-foreground" />
      </ToolbarButton>
    </DropdownMenuTrigger>
    <DropdownMenuContent
      align="start"
      :collision-padding="12"
      class="max-h-[min(20rem,var(--reka-dropdown-menu-content-available-height))] w-auto max-w-80 min-w-44"
    >
      <!-- preventDefault keeps the menu open for the next choice. -->
      <DropdownMenuCheckboxItem
        :model-value="chosen.length === 0"
        @select.prevent
        @update:model-value="model = []"
      >
        {{ t('common.filter.all') }}
      </DropdownMenuCheckboxItem>
      <DropdownMenuSeparator />
      <DropdownMenuCheckboxItem
        v-for="option in options"
        :key="option.value"
        :model-value="model.includes(option.value)"
        @select.prevent
        @update:model-value="toggle(option.value)"
      >
        {{ option.label }}
      </DropdownMenuCheckboxItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
