<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import DatePicker from '@/components/DatePicker.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { listDefinitions, scheduleKeys } from '@/features/schedules/api'
import { localDay } from '@/features/schedules/dates'
import { calendarErrorKey, calendarKeys, createCalendarEvent } from '../api'
import { emptyEventForm, eventSchema, toEventPayload, type EventFormValues } from '../schemas'
import { EVENT_TYPES } from '../types'

/** Mounted while open. `day` pre-fills the date of the clicked day. */
const props = defineProps<{ day?: string }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const definitions = useQuery({
  queryKey: scheduleKeys.definitions('calendar_event'),
  queryFn: ({ signal }) => listDefinitions(signal, 'calendar_event'),
})

// Values stay when their field is hidden (all day): the rules still read them.
const form = useForm<EventFormValues>({
  keepValuesOnUnmount: true,
  initialValues: emptyEventForm(props.day),
  validationSchema: toTypedSchema(eventSchema),
})
const { values, meta } = form

/** The type's definition; a type without one (delivery) uses the meeting's. */
const definition = computed(() => {
  const all = definitions.data.value ?? []
  return (
    all.find((d) => d.schedule_type === `calendar_${values.type}`) ??
    all.find((d) => d.schedule_type === 'calendar_meeting')
  )
})
const noType = computed(() => definitions.isSuccess.value && !definition.value)

const mutation = useMutation({
  mutationFn: (v: EventFormValues) => createCalendarEvent(toEventPayload(v, definition.value!.id)),
  onSuccess: async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: calendarKeys.all }),
      queryClient.invalidateQueries({ queryKey: scheduleKeys.all }),
    ])
    toast.success(t('calendar.form.created'))
    guard.release()
    emit('close')
  },
})

const errorKey = computed(() => {
  if (definitions.isError.value) return 'schedules.errors.definitions'
  if (noType.value) return 'calendar.errors.noType'
  const error = mutation.error.value
  return error ? calendarErrorKey(error, 'calendar.errors.create') : ''
})

/** Allowed, but worth saying. */
const past = computed(() => !!values.day && values.day < localDay(new Date()))

const submit = form.handleSubmit((v) => {
  if (definition.value && !mutation.isPending.value) mutation.mutate(v)
})

const dirty = ref(false)
watch(
  () => meta.value.dirty,
  (value) => {
    dirty.value = value
  },
)
const guard = useLeaveGuard(dirty)
const closing = ref(false)
function requestClose() {
  if (dirty.value) closing.value = true
  else emit('close')
}
function discard() {
  if (guard.open.value) guard.leave()
  else emit('close')
}
function stay() {
  closing.value = false
  guard.stay()
}
</script>

<template>
  <Dialog :open="true" @update:open="(open) => !open && requestClose()">
    <DialogContent class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="event-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('calendar.form.title') }}</DialogTitle>
        <DialogDescription>{{ t('calendar.form.subtitle') }}</DialogDescription>
      </DialogHeader>

      <form class="grid gap-4" novalidate data-testid="event-form" @submit="submit">
        <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="event-form-error">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField v-slot="{ value, handleChange }" name="type">
          <FormItem>
            <FormLabel>{{ t('calendar.form.type') }}</FormLabel>
            <FormControl>
              <NativeSelect class="w-full" :model-value="value" @update:model-value="handleChange">
                <NativeSelectOption v-for="type in EVENT_TYPES" :key="type" :value="type">
                  {{ t(`calendar.types.${type}`) }}
                </NativeSelectOption>
              </NativeSelect>
            </FormControl>
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="title">
          <FormItem>
            <FormLabel>{{ t('calendar.form.name') }}</FormLabel>
            <FormControl>
              <Input v-bind="componentField" data-testid="event-title" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ value, handleChange }" name="all_day">
          <FormItem class="flex items-center justify-between gap-3">
            <FormLabel>{{ t('calendar.form.allDay') }}</FormLabel>
            <FormControl>
              <Switch :model-value="value" @update:model-value="handleChange" />
            </FormControl>
          </FormItem>
        </FormField>

        <div :class="values.all_day && 'grid grid-cols-1 gap-3 sm:grid-cols-2'">
          <FormField v-slot="{ value, handleChange }" name="day">
            <FormItem>
              <FormLabel>{{ t('calendar.form.date') }}</FormLabel>
              <FormControl>
                <DatePicker :model-value="value" @update:model-value="handleChange" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-if="values.all_day" v-slot="{ value, handleChange }" name="end_day">
            <FormItem>
              <FormLabel>{{ t('calendar.form.endDate') }}</FormLabel>
              <FormControl>
                <DatePicker
                  :model-value="value"
                  :min="values.day"
                  @update:model-value="handleChange"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <p v-if="past" class="text-sm text-warning" role="status">
          {{ t('calendar.form.past') }}
        </p>

        <div v-if="!values.all_day" class="grid grid-cols-2 items-start gap-3">
          <FormField
            v-for="edge in ['start', 'end'] as const"
            :key="edge"
            v-slot="{ componentField }"
            :name="`${edge}_time`"
          >
            <FormItem>
              <FormLabel>{{ t(`calendar.form.${edge}`) }}</FormLabel>
              <FormControl>
                <Input type="time" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="location">
          <FormItem>
            <FormLabel>{{ t('calendar.form.location') }}</FormLabel>
            <FormControl>
              <Input v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="description">
          <FormItem>
            <FormLabel>{{ t('calendar.form.description') }}</FormLabel>
            <FormControl>
              <Textarea v-bind="componentField" rows="3" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <DialogFooter>
          <Button type="button" variant="outline" shape="pill" @click="requestClose">
            {{ t('common.cancel') }}
          </Button>
          <Button
            type="submit"
            shape="pill"
            :disabled="!definition || mutation.isPending.value"
            data-testid="event-save"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ t('calendar.form.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
  <ConfirmLeaveDialog :open="closing || guard.open.value" @stay="stay" @leave="discard" />
</template>
