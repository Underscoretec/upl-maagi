<script setup lang="ts">
import { computed, type Component } from 'vue'
import { ArrowDownUp } from '@lucide/vue'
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
}>()

/** null when the default order applies. */
const model = defineModel<string | null>({ default: null })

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
        :active="!!model"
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
        <DropdownMenuRadioItem v-for="option in options" :key="option.value" :value="option.value">
          {{ option.label }}
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
