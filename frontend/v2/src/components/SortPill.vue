<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDownUp } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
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
      <Button
        v-bind="$attrs"
        variant="outline"
        size="lg"
        class="rounded-full px-3"
        :class="model && 'border-primary text-foreground ring-1 ring-primary'"
        :aria-label="t('common.filter.summary', { label, value: currentLabel })"
      >
        <ArrowDownUp class="text-muted-foreground" />
        <span class="font-light">{{
          t('common.filter.summary', { label, value: currentLabel })
        }}</span>
      </Button>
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
