<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown } from '@lucide/vue'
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
      <Button
        v-bind="$attrs"
        variant="outline"
        size="lg"
        class="rounded-full px-3"
        :class="selected && 'border-primary text-foreground ring-1 ring-primary'"
        :aria-label="
          t('common.filter.summary', {
            label,
            value: soon ? t('common.comingSoon') : (selected?.label ?? t('common.filter.all')),
          })
        "
      >
        <span class="font-light">{{ selected?.label ?? label }}</span>
        <ChevronDown class="text-muted-foreground" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="start" class="min-w-44">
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
