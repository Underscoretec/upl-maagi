<script setup lang="ts">
import { computed, type Component } from 'vue'
import { ArrowDown, ArrowDownUp, ArrowUp } from '@lucide/vue'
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
 * A sort button: "Sort: Newest" opens a single-choice menu. Unlike FilterPill
 * there is no "All": one choice is always active, and `defaultValue` is the
 * one that applies when the list is not sorted by the user.
 */
defineOptions({ inheritAttrs: false })

const props = defineProps<{
  label: string
  options: readonly { value: string; label: string }[]
  defaultValue: string
  /** The arrows of sorting, unless the pill chooses something else ("Group by"). */
  icon?: Component
  /**
   * Names for ascending and descending. Given, the chosen row shows an arrow
   * instead of a tick, and choosing that row again turns it round.
   */
  directions?: { ascending: string; descending: string }
}>()

/** null when the default order applies. */
const model = defineModel<string | null>({ default: null })
/** Descending unless turned round. */
const ascending = defineModel<boolean>('ascending', { default: false })
function choose(event: Event, value: string) {
  if (!props.directions || value !== current.value) return
  // The menu stays open, so the arrow is seen turning.
  event.preventDefault()
  ascending.value = !ascending.value
}

const { t } = useI18n()

const current = computed(() => model.value ?? props.defaultValue)
const currentLabel = computed(
  () => props.options.find((option) => option.value === current.value)?.label ?? '',
)
const radioValue = computed({
  get: () => current.value,
  set: (value: string) => {
    model.value = value === props.defaultValue ? null : value
  },
})
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <ToolbarButton
        v-bind="$attrs"
        :active="!!model || ascending"
        :aria-label="t('common.filter.summary', { label, value: currentLabel })"
      >
        <component :is="icon ?? ArrowDownUp" class="text-muted-foreground" aria-hidden="true" />
        <span>{{ t('common.filter.summary', { label, value: currentLabel }) }}</span>
      </ToolbarButton>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="start" class="min-w-44">
      <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
        {{ label }}
      </DropdownMenuLabel>
      <DropdownMenuRadioGroup v-model="radioValue">
        <DropdownMenuRadioItem
          v-for="option in options"
          :key="option.value"
          :value="option.value"
          @select="choose($event, option.value)"
        >
          {{ option.label }}
          <template v-if="directions" #indicator-icon>
            <ArrowUp v-if="ascending" aria-hidden="true" />
            <ArrowDown v-else aria-hidden="true" />
          </template>
          <span v-if="directions && option.value === current" class="sr-only">
            , {{ ascending ? directions.ascending : directions.descending }}
          </span>
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
