<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { formatNumber } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'

/**
 * A filter button for a range: "Area (m²)" opens two fields, from and to, and
 * Apply sends them. The value is `{ min?, max? }` in the unit the API takes;
 * `scale` is how many of those units make the one the user types (1 for m²,
 * 10^digits for money: the user types 1 500, the API takes 150000 in EUR).
 * Either end can be left empty. Nothing negative, and from ≤ to.
 */
defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    label: string
    /** API units per unit typed. */
    scale?: number
    /** Decimals the user may type (0 for m² and whole money, 2 for EUR). */
    decimals?: number
  }>(),
  { scale: 1, decimals: 0 },
)

interface Range {
  min?: number
  max?: number
}
const model = defineModel<Range>({ default: () => ({}) })

const { t, locale } = useI18n()
const open = ref(false)

const NUMBER = /^\d+(?:[.,]\d+)?$/
const parse = (value: string) => Number(value.trim().replace(',', '.'))

const schema = computed(() => {
  const end = z
    .string()
    .trim()
    .refine((v) => v === '' || NUMBER.test(v), { error: 'common.filter.range.invalid' })
    .refine(
      (v) => v === '' || !NUMBER.test(v) || (v.split(/[.,]/)[1]?.length ?? 0) <= props.decimals,
      { error: 'common.filter.range.decimals' },
    )
    .refine((v) => v === '' || !NUMBER.test(v) || Number.isSafeInteger(parse(v) * props.scale), {
      error: 'common.filter.range.invalid',
    })
  return toTypedSchema(
    z
      .object({ min: end, max: end })
      .refine((v) => !v.min || !v.max || !NUMBER.test(v.min + '') || parse(v.min) <= parse(v.max), {
        path: ['max'],
        error: 'common.filter.range.order',
      }),
  )
})

const typed = (value?: number) => (value === undefined ? '' : String(value / props.scale))

const { handleSubmit, resetForm } = useForm({
  validationSchema: schema,
  initialValues: { min: typed(model.value.min), max: typed(model.value.max) },
})

// Each time the menu opens it shows what is applied (a cleared filter shows empty fields).
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: { min: typed(model.value.min), max: typed(model.value.max) } })
})

const apply = handleSubmit((values) => {
  const toApi = (v: string) => (v.trim() ? Math.round(parse(v) * props.scale) : undefined)
  const min = toApi(values.min)
  const max = toApi(values.max)
  model.value = { ...(min !== undefined ? { min } : {}), ...(max !== undefined ? { max } : {}) }
  open.value = false
})

function clear() {
  model.value = {}
  open.value = false
}

const active = computed(() => model.value.min !== undefined || model.value.max !== undefined)
const shown = (value: number) => formatNumber(value / props.scale, locale.value)
/** "1 000 – 5 000", "≥ 1 000", "≤ 5 000". */
const summary = computed(() => {
  const { min, max } = model.value
  if (min !== undefined && max !== undefined) return `${shown(min)} – ${shown(max)}`
  if (min !== undefined) return `≥ ${shown(min)}`
  if (max !== undefined) return `≤ ${shown(max)}`
  return ''
})
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        v-bind="$attrs"
        variant="outline"
        size="lg"
        class="rounded-full px-3"
        :class="active && 'border-primary text-foreground ring-1 ring-primary'"
        :aria-label="
          t('common.filter.summary', { label, value: active ? summary : t('common.filter.all') })
        "
      >
        <span class="font-light">{{ active ? `${label}: ${summary}` : label }}</span>
        <ChevronDown class="text-muted-foreground" />
      </Button>
    </PopoverTrigger>
    <PopoverContent align="start" class="w-64">
      <form class="grid gap-3" novalidate @submit.prevent="apply">
        <p class="text-sm font-medium">{{ label }}</p>
        <div class="grid grid-cols-2 gap-2">
          <FormField v-slot="{ componentField }" name="min">
            <FormItem>
              <FormLabel>{{ t('common.filter.range.from') }}</FormLabel>
              <FormControl>
                <Input inputmode="decimal" autocomplete="off" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="max">
            <FormItem>
              <FormLabel>{{ t('common.filter.range.to') }}</FormLabel>
              <FormControl>
                <Input inputmode="decimal" autocomplete="off" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>
        <div class="flex justify-between gap-2">
          <Button type="button" variant="ghost" size="sm" :disabled="!active" @click="clear">
            {{ t('common.filter.clear') }}
          </Button>
          <Button type="submit" size="sm" class="rounded-full">
            {{ t('common.filter.apply') }}
          </Button>
        </div>
      </form>
    </PopoverContent>
  </Popover>
</template>
