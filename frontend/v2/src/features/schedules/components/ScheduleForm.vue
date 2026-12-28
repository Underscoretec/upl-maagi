<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, useTemplateRef, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, Info, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
import ProgressSteps from '@/components/ProgressSteps.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { DialogFooter } from '@/components/ui/dialog'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { createSchedule, scheduleErrorKey, scheduleKeys, updateSchedule } from '../api'
import { canCreate, configInputs } from '../config'
import { CRON_PRESETS, CUSTOM_PRESET } from '../cron'
import { formatLocalDateTime, joinMoment, timeZones } from '../dates'
import { typeLabel } from '../display'
import {
  definitionDefaults,
  emptyScheduleForm,
  scheduleSchema,
  scheduleToForm,
  toCreatePayload,
  toUpdatePayload,
  type ScheduleFormValues,
} from '../schemas'
import type { ApiSchedule, ApiScheduleDefinition } from '../types'
import ChoiceCards from './ChoiceCards.vue'
import ScheduleConfigFields from './ScheduleConfigFields.vue'

/**
 * Create a schedule in three steps, or edit `schedule` on one page. The type and
 * occurrence are fixed once created.
 */
const props = defineProps<{ definitions: ApiScheduleDefinition[]; schedule?: ApiSchedule }>()
const emit = defineEmits<{ saved: []; cancel: []; dirty: [value: boolean] }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const definitionOf = (id: string) => props.definitions.find((d) => d.id === id)
const creatable = computed(() => props.definitions.filter(canCreate))

const saved = props.schedule
  ? scheduleToForm(
      props.schedule,
      configInputs(definitionOf(props.schedule.schedule_definition_id)),
    )
  : undefined

// The chosen type decides the settings and their rules. Held outside the form:
// useForm reads the rules while it is being created.
const typeId = ref(props.schedule?.schedule_definition_id ?? '')
const definition = computed(() => definitionOf(typeId.value))
const inputs = computed(() => configInputs(definition.value))

// Values stay when their field is hidden (one-time, preset): the rules still read them.
const form = useForm<ScheduleFormValues>({
  keepValuesOnUnmount: true,
  initialValues: saved ? structuredClone(saved) : emptyScheduleForm(),
  validationSchema: computed(() => toTypedSchema(scheduleSchema(inputs.value, saved))),
})
const { values, meta, setFieldValue } = form

const descriptions = computed(() =>
  Object.fromEntries(
    inputs.value.map((i) => {
      const key = `schedules.configHelp.${i.name}`
      return [
        i.name,
        te(key) ? t(key) : (definition.value?.config_schema?.[i.name]?.description ?? ''),
      ]
    }),
  ),
)

const oneTime = computed(() => values.occurrence === 'one_time')
/** A saved one-time schedule keeps its moment. */
const fixedMoment = computed(() => saved?.occurrence === 'one_time')
const zones = timeZones(saved?.timezone)

function chooseType(id: string) {
  typeId.value = id
  setFieldValue('definition_id', id)
  const chosen = definitionOf(id)
  const defaults = definitionDefaults(chosen, configInputs(chosen))
  setFieldValue('cron', defaults.cron)
  setFieldValue('preset', defaults.preset)
  setFieldValue('config', defaults.config)
}

function choosePreset(id: string) {
  setFieldValue('preset', id)
  const preset = CRON_PRESETS.find((p) => p.id === id)
  if (preset) setFieldValue('cron', preset.value)
}

watch(
  () => meta.value.dirty,
  (value) => emit('dirty', value),
)

const mutation = useMutation({
  mutationFn: (v: ScheduleFormValues) => {
    if (!props.schedule || !saved) return createSchedule(toCreatePayload(v, inputs.value))
    const payload = toUpdatePayload(v, saved, inputs.value, props.schedule.config ?? {})
    if (!Object.keys(payload).length) return Promise.resolve(props.schedule)
    return updateSchedule(props.schedule.id, payload)
  },
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: scheduleKeys.all })
    toast.success(t(props.schedule ? 'schedules.form.updated' : 'schedules.form.created'))
    emit('saved')
  },
})

const errorKey = computed(() => {
  const error = mutation.error.value
  if (!error) return ''
  if (isApiError(error) && error.status === 409) return 'schedules.errors.duplicate'
  return scheduleErrorKey(error, 'schedules.errors.save')
})

/** Allowed, but worth saying: the moment chosen has already passed. */
const pastWarning = computed(() => {
  const passed = (day: string, time: string) => {
    const moment = joinMoment(day, time || (oneTime.value ? '' : '23:59'))
    return !!moment && Date.parse(moment) < Date.now()
  }
  if (fixedMoment.value) return ''
  if (oneTime.value && passed(values.start_day, values.start_time)) return 'pastOneTime'
  if (!oneTime.value && passed(values.end_day, values.end_time)) return 'pastEnd'
  return ''
})

/** Reports leave the agency by email, so new recipients are confirmed first. */
const confirmingRecipients = shallowRef<ScheduleFormValues | null>(null)
const recipientsOf = (v: ScheduleFormValues) => {
  const list = v.config.recipients
  return Array.isArray(list) ? list.join(', ') : ''
}
function send(v: ScheduleFormValues) {
  confirmingRecipients.value = null
  if (!mutation.isPending.value) mutation.mutate(v)
}
const submit = form.handleSubmit(
  (v) => {
    const recipients = recipientsOf(v)
    if (recipients && recipients !== (saved ? recipientsOf(saved) : '')) {
      confirmingRecipients.value = v
    } else send(v)
  },
  // Show the earliest step that has something to fix.
  ({ errors }) => {
    const steps = Object.keys(errors).map(stepOf)
    if (wizard && steps.length) void goTo(Math.min(...steps))
  },
)

/* Steps. Every field stays mounted, so going back keeps what was typed. */
const wizard = !props.schedule
const LAST = 2
const step = ref(0)
const panel = useTemplateRef<HTMLElement>('panel')
const on = (...which: number[]) => !wizard || which.includes(step.value)
const datesStep = computed(() => (oneTime.value ? 1 : 2))

const stepIds = computed(() => ['details', oneTime.value ? 'date' : 'frequency', 'settings'])
const steps = computed(() =>
  stepIds.value.map((id) => ({ id, label: t(`schedules.form.steps.${id}`) })),
)

function stepOf(path: string) {
  if (['definition_id', 'occurrence', 'name', 'description'].includes(path)) return 0
  if (path === 'preset' || path === 'cron') return 1
  return /^(start|end)_/.test(path) ? datesStep.value : LAST
}

async function goTo(target: number) {
  step.value = target
  mutation.reset()
  await nextTick()
  panel.value?.focus()
}

/** Moves on only when this step's own fields are fine. */
async function next() {
  const from = step.value
  const result = scheduleSchema(inputs.value).safeParse(values)
  const wrong = (result.error?.issues ?? [])
    .map((issue) => issue.path.join('.'))
    .filter((path) => stepOf(path) === from)
  if (!wrong.length) return goTo(from + 1)
  await Promise.all(wrong.map((path) => form.validateField(path as 'name')))
}

function onSubmit(event: Event) {
  event.preventDefault()
  if (wizard && step.value < LAST) void next()
  else void submit()
}

const frequencies = computed(() =>
  [...CRON_PRESETS.map((p) => p.id), CUSTOM_PRESET].map((id) => ({
    value: id,
    title: t(`schedules.frequency.${id}`),
    hint: t(`schedules.frequencyHint.${id}`),
    testid: `frequency-${id}`,
  })),
)
const occurrences = computed(() => [
  {
    value: 'recurring',
    title: t('schedules.form.recurring'),
    hint: t('schedules.form.recurringHint'),
  },
  {
    value: 'one_time',
    title: t('schedules.form.oneTime'),
    hint: t('schedules.form.oneTimeHint'),
    testid: 'schedule-one-time',
  },
])
</script>

<template>
  <form
    :class="['flex flex-col gap-4', wizard && 'sm:min-h-112']"
    novalidate
    data-testid="schedule-form"
    @submit="onSubmit"
  >
    <ProgressSteps
      v-if="wizard"
      :label="t('schedules.form.progress')"
      :current="step"
      :steps="steps"
    />

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="schedule-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div
      ref="panel"
      class="grid content-start gap-4 outline-none"
      :tabindex="wizard ? -1 : undefined"
      :role="wizard ? 'group' : undefined"
      :aria-label="wizard ? steps[step]?.label : undefined"
    >
      <p v-if="wizard" class="text-muted-foreground">
        {{ t(`schedules.form.stepHelp.${stepIds[step]}`) }}
      </p>
      <Alert v-if="!schedule && !creatable.length" role="status" data-testid="no-types">
        <CircleAlert />
        <AlertDescription>{{ t('schedules.form.noTypes') }}</AlertDescription>
      </Alert>

      <FormField v-if="!schedule" v-slot="{ value }" name="definition_id">
        <FormItem v-show="on(0)">
          <FormLabel>
            {{ t('schedules.form.type') }}
            <span class="text-destructive" aria-hidden="true">*</span>
          </FormLabel>
          <Select :model-value="value" @update:model-value="chooseType(String($event))">
            <FormControl>
              <SelectTrigger class="w-full" data-testid="schedule-type">
                <SelectValue :placeholder="t('schedules.form.typePlaceholder')" />
              </SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="d in creatable" :key="d.id" :value="d.id">
                {{ typeLabel(t, te, d) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FormDescription v-if="definition?.description">
            {{ definition.description }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <p v-else class="text-muted-foreground">
        {{ t('schedules.form.type') }}:
        <span class="text-foreground">{{ typeLabel(t, te, definition) }}</span>
      </p>

      <FormField v-if="!schedule" v-slot="{ value, handleChange }" name="occurrence">
        <FormItem v-show="on(0)">
          <FormLabel>{{ t('schedules.form.occurrence') }}</FormLabel>
          <FormControl>
            <ChoiceCards
              :model-value="value"
              :label="t('schedules.form.occurrence')"
              :options="occurrences"
              @update:model-value="handleChange"
            />
          </FormControl>
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="name">
        <FormItem v-show="on(0)">
          <FormLabel>
            {{ t('schedules.form.name') }}
            <span class="text-destructive" aria-hidden="true">*</span>
          </FormLabel>
          <FormControl>
            <Input
              v-bind="componentField"
              :placeholder="t('schedules.form.namePlaceholder')"
              data-testid="schedule-name"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="description">
        <FormItem v-show="on(0)">
          <FormLabel>{{ t('schedules.form.description') }}</FormLabel>
          <FormControl>
            <Textarea v-bind="componentField" rows="3" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>

      <p v-if="fixedMoment" class="text-muted-foreground" data-testid="schedule-fixed-moment">
        {{
          t('schedules.form.fixedMoment', {
            date: formatLocalDateTime(schedule?.next_run_at, locale) || '—',
          })
        }}
      </p>

      <template v-else>
        <template v-if="!oneTime">
          <FormField v-slot="{ value }" name="preset">
            <FormItem v-show="on(1)">
              <FormLabel>{{ t('schedules.form.frequency') }}</FormLabel>
              <FormControl>
                <ChoiceCards
                  :model-value="value"
                  :label="t('schedules.form.frequency')"
                  :options="frequencies"
                  data-testid="schedule-preset"
                  @update:model-value="choosePreset"
                />
              </FormControl>
            </FormItem>
          </FormField>

          <FormField v-if="values.preset === CUSTOM_PRESET" v-slot="{ componentField }" name="cron">
            <FormItem v-show="on(1)">
              <FormLabel>{{ t('schedules.form.cron') }}</FormLabel>
              <FormControl>
                <Input v-bind="componentField" class="font-mono" spellcheck="false" />
              </FormControl>
              <FormDescription>{{ t('schedules.form.cronHelp') }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>

          <div
            v-show="on(1, 2)"
            class="flex gap-2 rounded-lg border bg-muted/40 p-3"
            data-testid="cron-summary"
          >
            <Info class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            <div class="grid min-w-0 gap-1">
              <p class="flex flex-wrap items-center gap-2 font-medium">
                {{ t('schedules.form.cron') }}
                <code class="rounded border bg-background px-1.5 text-xs font-normal break-all">
                  {{ values.cron || '—' }}
                </code>
              </p>
              <p class="text-xs text-muted-foreground">
                {{ t(`schedules.frequencyHint.${values.preset}`) }}
                {{ t('schedules.form.zoneHelp', { zone: values.timezone }) }}
              </p>
            </div>
          </div>
        </template>

        <FormField v-slot="{ value, handleChange }" name="timezone">
          <FormItem v-show="on(2)">
            <FormLabel>
              {{ t('schedules.form.timezone') }}
              <span class="text-destructive" aria-hidden="true">*</span>
            </FormLabel>
            <FormControl>
              <NativeSelect class="w-full" :model-value="value" @update:model-value="handleChange">
                <NativeSelectOption v-for="zone in zones" :key="zone" :value="zone">
                  {{ zone }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <div v-show="on(datesStep)" class="grid gap-4">
          <div
            v-for="edge in ['start', 'end'] as const"
            :key="edge"
            class="grid grid-cols-[minmax(0,1fr)_8rem] items-start gap-3"
          >
            <FormField v-slot="{ value, handleChange }" :name="`${edge}_day`">
              <FormItem>
                <FormLabel>
                  {{ t(`schedules.form.${oneTime && edge === 'start' ? 'when' : edge}`) }}
                </FormLabel>
                <FormControl>
                  <DatePicker
                    :model-value="value"
                    :data-testid="`schedule-${edge}-day`"
                    @update:model-value="handleChange"
                  />
                </FormControl>
                <!-- A saved date cannot be removed by the API; a newly picked one can. -->
                <Button
                  v-if="value && !saved?.[`${edge}_day`]"
                  type="button"
                  variant="link"
                  size="xs"
                  class="justify-self-start px-0"
                  @click="handleChange('')"
                >
                  {{ t('schedules.form.clearDate') }}
                </Button>
                <FormMessage />
              </FormItem>
            </FormField>
            <FormField v-slot="{ componentField }" :name="`${edge}_time`">
              <FormItem>
                <FormLabel>{{ t(`schedules.form.${edge}Time`) }}</FormLabel>
                <FormControl>
                  <Input type="time" v-bind="componentField" />
                </FormControl>
              </FormItem>
            </FormField>
          </div>
          <p class="text-xs text-muted-foreground">
            {{ t('schedules.form.localTimeHelp') }}
            <template v-if="saved?.start_day || saved?.end_day">
              {{ t('schedules.form.savedDateHelp') }}
            </template>
          </p>
          <p
            v-if="pastWarning"
            class="text-sm text-warning"
            role="status"
            data-testid="past-warning"
          >
            {{ t(`schedules.form.${pastWarning}`) }}
          </p>
        </div>
      </template>

      <div v-show="on(2)" class="grid gap-4">
        <ScheduleConfigFields :inputs="inputs" :descriptions="descriptions" />
      </div>
    </div>

    <DialogFooter class="mt-auto">
      <Button
        v-if="wizard && step > 0"
        type="button"
        variant="outline"
        shape="pill"
        class="sm:mr-auto"
        :disabled="mutation.isPending.value"
        data-testid="schedule-back"
        @click="goTo(step - 1)"
      >
        {{ t('schedules.form.back') }}
      </Button>
      <Button type="button" variant="outline" shape="pill" @click="emit('cancel')">
        {{ t('common.cancel') }}
      </Button>
      <!-- The second click of a double click must not land on the next step's button. -->
      <Button
        type="submit"
        shape="pill"
        :disabled="mutation.isPending.value || (!schedule && !creatable.length)"
        :data-testid="wizard && step < LAST ? 'schedule-next' : 'schedule-save'"
        @click="$event.detail > 1 && $event.preventDefault()"
      >
        <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
        {{
          t(
            schedule
              ? 'schedules.form.save'
              : step < LAST
                ? 'schedules.form.next'
                : 'schedules.form.create',
          )
        }}
      </Button>
    </DialogFooter>
  </form>
  <ConfirmActionDialog
    :open="!!confirmingRecipients"
    :title="t('schedules.confirm.recipients.title')"
    :description="
      t('schedules.confirm.recipients.description', {
        names: confirmingRecipients ? recipientsOf(confirmingRecipients) : '',
      })
    "
    :confirm-label="t('schedules.confirm.recipients.confirm')"
    @confirm="confirmingRecipients && send(confirmingRecipients)"
    @cancel="confirmingRecipients = null"
  />
</template>
