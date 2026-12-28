<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { formatMonth } from '@/lib/format'
import { currentMonth, recentMonths, shiftMonth } from '../display'

/**
 * A month (YYYY-MM), up to this month: the previous and next month a click
 * away, or any of the last two years from the list.
 */
const month = defineModel<string>({ required: true })
/** Prefix of the controls' test ids, for a page that is not Statements. */
const props = withDefaults(defineProps<{ testid?: string }>(), { testid: 'statements-month' })

const { t, locale } = useI18n()

const latest = currentMonth()
const months = computed(() => {
  const list = recentMonths(latest)
  // A month further back (from the address) stays choosable.
  return list.includes(month.value) ? list : [...list, month.value]
})
const label = (value: string) => {
  const text = formatMonth(value, locale.value)
  return text.charAt(0).toLocaleUpperCase(locale.value) + text.slice(1)
}
</script>

<template>
  <div class="flex items-center gap-1" role="group" :aria-label="t('statements.month.label')">
    <Button
      variant="ghost"
      size="icon-sm"
      :aria-label="t('statements.month.previous')"
      :data-testid="`${props.testid}-previous`"
      @click="month = shiftMonth(month, -1)"
    >
      <ChevronLeft />
    </Button>
    <Select v-model="month">
      <SelectTrigger
        class="h-9 w-44 rounded-full"
        :aria-label="t('statements.month.label')"
        :data-testid="props.testid"
      >
        <SelectValue>{{ label(month) }}</SelectValue>
      </SelectTrigger>
      <SelectContent>
        <SelectItem v-for="value in months" :key="value" :value="value">
          {{ label(value) }}
        </SelectItem>
      </SelectContent>
    </Select>
    <Button
      variant="ghost"
      size="icon-sm"
      :disabled="month >= latest"
      :aria-label="t('statements.month.next')"
      :data-testid="`${props.testid}-next`"
      @click="month = shiftMonth(month, 1)"
    >
      <ChevronRight />
    </Button>
  </div>
</template>
