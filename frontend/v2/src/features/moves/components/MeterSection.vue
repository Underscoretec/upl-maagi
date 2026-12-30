<script setup lang="ts">
import { computed, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle, Plus } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { formatDate } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { useRecord } from '../composables/useRecord'
import { conditionErrorKey, conditionKeys, getInspectionTemplate } from '../condition'
import { addMeterReading, meterSchema, UNIT_MAX, type MeterValues } from '../records'
import type { MoveDetail } from '../types'

/** The handover's meter readings, and a form to add one of the checklist's meters. */
const props = defineProps<{ move: MoveDetail }>()
const emit = defineEmits<{ dirty: [value: boolean] }>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()

// The same query as the condition report's: asked for once.
const template = useQuery({
  queryKey: conditionKeys.template(),
  queryFn: ({ signal }) => getInspectionTemplate(signal),
})
const meters = computed(() => template.data.value?.meters ?? [])
const meter = (code: string) => meters.value.find((entry) => entry.key === code)

/** Our words, else the agency's, else the code. */
const name = (code: string) =>
  te(`moves.records.utilities.${code}`)
    ? t(`moves.records.utilities.${code}`)
    : meter(code)?.label || code
const reading = (value: number | null) =>
  value === null
    ? '—'
    : new Intl.NumberFormat(locale.value, { maximumFractionDigits: 6 }).format(value)

const form = useForm<MeterValues>({
  initialValues: { utility: '', value: '', unit: '' },
  validationSchema: toTypedSchema(meterSchema(() => locale.value)),
})
watch(
  () => form.meta.value.dirty,
  (value) => emit('dirty', value),
)
// The meter's own unit is filled in, unless another one was typed.
watch(
  () => form.values.utility,
  (code, before) => {
    if (!code) return
    const unit = form.values.unit
    if (!unit || unit === meter(before ?? '')?.unit) {
      form.setFieldValue('unit', meter(code)?.unit ?? '')
    }
  },
)

const { add, busy, error } = useRecord<MeterValues>({
  moveId: () => props.move.id,
  send: (values) => addMeterReading(props.move.id, values, locale.value),
  added: () => form.resetForm(),
  message: () => t('moves.records.meterAdded'),
})
const submit = form.handleSubmit(add)
</script>

<template>
  <section class="grid gap-3" aria-labelledby="move-meters-title" data-testid="meter-section">
    <h3 id="move-meters-title" class="text-sm font-semibold">{{ t('moves.records.meters') }}</h3>

    <ul v-if="move.meters.length" class="divide-y rounded-xl border text-sm">
      <li
        v-for="entry in move.meters"
        :key="entry.id"
        class="flex flex-wrap items-baseline justify-between gap-x-3 px-3 py-2"
        data-testid="meter-row"
      >
        <span class="min-w-0 wrap-anywhere">
          {{ name(entry.utility) || '—' }}
          <span v-if="entry.readAt" class="ml-1 text-xs text-muted-foreground">
            {{ formatDate(entry.readAt, locale) }}
          </span>
        </span>
        <span class="ml-auto font-medium wrap-anywhere tabular-nums">
          {{ reading(entry.value) }} {{ entry.unit }}
        </span>
      </li>
    </ul>
    <p v-else class="text-sm text-muted-foreground">{{ t('moves.records.noMeters') }}</p>

    <template v-if="auth.can('move:manage')">
      <form
        v-if="meters.length"
        class="grid grid-cols-[minmax(0,1fr)_6rem] items-start gap-3 rounded-xl border p-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6rem]"
        novalidate
        data-testid="meter-form"
        @submit="submit"
      >
        <FormField v-slot="{ value, handleChange }" name="utility">
          <FormItem class="col-span-2 sm:col-span-1">
            <FormLabel>{{ t('moves.records.utility') }}</FormLabel>
            <FormControl>
              <NativeSelect
                class="w-full"
                :model-value="value"
                data-testid="meter-utility"
                @update:model-value="handleChange"
              >
                <NativeSelectOption value="">—</NativeSelectOption>
                <NativeSelectOption v-for="entry in meters" :key="entry.key" :value="entry.key">
                  {{ name(entry.key) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="value">
          <FormItem>
            <FormLabel>{{ t('moves.records.value') }}</FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                inputmode="decimal"
                autocomplete="off"
                data-testid="meter-value"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="unit">
          <FormItem>
            <FormLabel>{{ t('moves.records.unit') }}</FormLabel>
            <FormControl>
              <Input
                v-bind="componentField"
                autocomplete="off"
                :maxlength="UNIT_MAX"
                data-testid="meter-unit"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <Alert v-if="error" variant="destructive" role="alert" class="col-span-full">
          <CircleAlert />
          <AlertDescription data-testid="meter-error">
            {{ t(conditionErrorKey(error)) }}
          </AlertDescription>
        </Alert>
        <div class="flex flex-wrap items-center gap-3 col-span-full">
          <Button type="submit" shape="pill" size="sm" :disabled="busy" data-testid="meter-add">
            <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
            <Plus v-else aria-hidden="true" />{{ t('moves.records.addMeter') }}
          </Button>
          <p class="text-xs text-muted-foreground">{{ t('moves.records.permanent') }}</p>
        </div>
      </form>
      <p v-else-if="template.isSuccess.value" class="text-xs text-muted-foreground">
        {{ t('moves.records.noneConfigured') }}
      </p>
      <!-- The condition report above says why, with the retry both share. -->
      <p v-else-if="template.isError.value" class="text-xs text-muted-foreground">
        {{ t('moves.records.needsChecklist') }}
      </p>
      <Skeleton v-else class="h-32" />
    </template>
  </section>
</template>
