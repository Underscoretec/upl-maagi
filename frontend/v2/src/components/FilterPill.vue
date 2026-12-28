<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ToolbarButton from '@/components/ToolbarButton.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

/**
 * A rounded filter button that opens a single-choice menu: "Status" (read
 * out as "Status: All"), or the chosen value, outlined in the primary colour
 * while a filter applies.
 * Attributes (class, data-testid…) go to the button: the menu renders no element of its own.
 * `soon` shows the filter the design asks for with "Coming soon" in place of choices.
 */
defineOptions({ inheritAttrs: false })

const props = defineProps<{
  /** What is filtered: "Status". */
  label: string
  options: readonly { value: string; label: string }[]
  /** The button's words while nothing is chosen ("All statuses"); the label otherwise. */
  placeholder?: string
  /** Not available yet (no API): the menu says so instead of offering choices. */
  soon?: boolean
}>()

/** null when nothing is filtered. */
const model = defineModel<string | null>({ default: null })

const { t } = useI18n()

const ALL = '__all__'
const selected = computed(() => props.options.find((option) => option.value === model.value))
const radioValue = computed({
  get: () => model.value ?? ALL,
  set: (value: string) => {
    model.value = value === ALL ? null : value
  },
})
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <ToolbarButton
        v-bind="$attrs"
        :active="!!selected"
        :aria-label="
          t('common.filter.summary', {
            label,
            value: soon ? t('common.comingSoon') : (selected?.label ?? t('common.filter.all')),
          })
        "
      >
        <span>{{ selected?.label ?? placeholder ?? label }}</span>
        <ChevronDown class="text-muted-foreground" />
      </ToolbarButton>
    </DropdownMenuTrigger>
    <!-- As wide as its longest option; a long list scrolls inside, clear of the window edge. -->
    <DropdownMenuContent
      align="start"
      :collision-padding="12"
      class="max-h-[min(20rem,var(--reka-dropdown-menu-content-available-height))] w-auto max-w-80 min-w-44"
    >
      <DropdownMenuLabel v-if="soon" class="text-xs font-normal text-muted-foreground">
        {{ t('common.comingSoon') }}
      </DropdownMenuLabel>
      <DropdownMenuRadioGroup v-else v-model="radioValue">
        <DropdownMenuRadioItem :value="ALL">{{ t('common.filter.all') }}</DropdownMenuRadioItem>
        <DropdownMenuRadioItem v-for="option in options" :key="option.value" :value="option.value">
          {{ option.label }}
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
