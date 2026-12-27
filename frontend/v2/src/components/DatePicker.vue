<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { parseDate, type DateValue } from '@internationalized/date'
import { useI18n } from 'vue-i18n'

import { cn } from 'cn'
import { Button } from '@/components/ui/button'
import { Calendar } from '@/components/ui/calendar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

/**
 * A day, picked on the shadcn calendar: the field every form uses instead of
 * the browser's <input type="date"> (which looks and behaves differently in
 * each browser and ignores the app's language). The value is a plain day,
 * "YYYY-MM-DD", like the forms keep it; "" when none is chosen.
 *
 * Attributes (id, aria-*, data-testid from FormControl or the parent) go to
 * the button that opens the calendar, so labels and errors point at it.
 */
defineOptions({ inheritAttrs: false })

const model = defineModel<string>({ default: '' })
const props = defineProps<{
  /** Earliest day that can be picked, "YYYY-MM-DD". */
  min?: string
  /** Latest day that can be picked, "YYYY-MM-DD". */
  max?: string
  placeholder?: string
  disabled?: boolean
  class?: string
  /** Month and year dropdowns, for days far from today (a date of birth). */
  monthAndYear?: boolean
}>()

// Declared so a form's blur listener is not put on the button: opening the
// calendar moves the focus away, and the field would be checked (and show
// "required") while the day is still being picked. It is "blurred" once the
// calendar closes instead.
const emit = defineEmits<{ blur: [event: Event] }>()

const { t, locale } = useI18n()
const open = ref(false)
watch(open, (now, before) => {
  if (before && !now) emit('blur', new FocusEvent('blur'))
})

function toDay(value: string | undefined): DateValue | undefined {
  if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return undefined
  try {
    return parseDate(value)
  } catch {
    return undefined
  }
}

const day = computed(() => toDay(model.value))
/** Where the calendar opens: the chosen day, else the latest allowed day when that is before today. */
const opensAt = computed(() => {
  if (day.value) return day.value
  const latest = toDay(props.max)
  return latest && latest.toString() < new Date().toISOString().slice(0, 10) ? latest : undefined
})
// Written out, like shadcn's date picker: "December 21, 2026" / "21 décembre 2026".
const label = computed(() =>
  day.value
    ? new Intl.DateTimeFormat(locale.value, { dateStyle: 'long', timeZone: 'UTC' }).format(
        new Date(`${model.value}T00:00:00Z`),
      )
    : '',
)

function pick(value: DateValue | undefined) {
  if (!value) return
  model.value = value.toString()
  open.value = false
}
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        v-bind="$attrs"
        type="button"
        variant="outline"
        :disabled="disabled"
        :class="
          cn(
            // Looks like the other fields (Input, Select): same border, height and radius.
            'h-8 w-full justify-between rounded-sm border-input bg-transparent px-2.5 text-left font-normal hover:bg-transparent aria-expanded:bg-transparent dark:hover:bg-input/50 dark:aria-expanded:bg-input/50',
            !label && 'text-muted-foreground',
            props.class,
          )
        "
      >
        <span class="truncate">{{
          label || placeholder || t('common.datePicker.placeholder')
        }}</span>
        <ChevronDown class="text-muted-foreground" aria-hidden="true" />
      </Button>
    </PopoverTrigger>
    <PopoverContent class="w-auto overflow-hidden p-0" align="start" data-testid="date-picker">
      <Calendar
        :model-value="day"
        :default-placeholder="opensAt"
        :min-value="toDay(min)"
        :max-value="toDay(max)"
        :locale="locale"
        :layout="monthAndYear ? 'month-and-year' : undefined"
        :week-starts-on="locale === 'fr' ? 1 : 0"
        @update:model-value="pick"
      />
    </PopoverContent>
  </Popover>
</template>
