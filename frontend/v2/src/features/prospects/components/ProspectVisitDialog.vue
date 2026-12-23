<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { todayUtc } from '@/features/engagements/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { prospectErrorKey, prospectKeys, scheduleVisit } from '../api'
import { prospectName } from '../display'
import { VISIT_EVENT_TYPES, visitSchema } from '../schema'
import type { ApiProspect } from '../types'
import ProspectVisitPropertiesField from './ProspectVisitPropertiesField.vue'

/**
 * "Schedule a visit", the old app's two steps in one dialog: which properties
 * (up to three), then the calendar event (title, type, day, all day or from–to,
 * where, description), prefilled from the first property and the prospect.
 * The event goes in the agency calendar and the prospect moves to "visiting".
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ prospect: ApiProspect }>()
const emit = defineEmits<{ done: [prospect: ApiProspect] }>()

const { t, te } = useI18n()
const queryClient = useQueryClient()
const name = computed(() => prospectName(t, te, props.prospect, true))
const today = todayUtc()
const engagementType = computed(() => {
  const type = props.prospect.engagement_type
  return type === 'sales' || type === 'tax' ? type : 'rental'
})

/** The first chosen property's name, as the properties field knows it. */
const firstTitle = ref('')
/** The event's suggested title and place for that property. */
function suggested(property: string) {
  return {
    title: property
      ? t('prospects.visit.eventTitle', { property, name: name.value })
      : t('prospects.visit.eventTitleNoProperty', { name: name.value }),
    location: property,
  }
}

const initial = () => {
  return {
    property_ids: (props.prospect.interested_properties ?? []).slice(0, 3),
    ...suggested(firstTitle.value),
    event_type: 'viewing' as const,
    date: today,
    all_day: false,
    start: '09:00',
    end: '10:00',
    description: t('prospects.visit.eventDescription', { name: name.value }),
  }
}
const { handleSubmit, resetForm, isSubmitting, values, setFieldValue } = useForm({
  validationSchema: toTypedSchema(visitSchema(today)),
  initialValues: initial(),
  keepValuesOnUnmount: true,
})
const errorKey = ref<string | null>(null)
/** The title and place last suggested: replaced while the user has not changed them. */
let lastSuggested = suggested(firstTitle.value)
/** Steps already done by an earlier try (see scheduleVisit). */
let done = new Set<'properties' | 'event'>()

watch(open, (isOpen) => {
  if (!isOpen) return
  errorKey.value = null
  done = new Set()
  resetForm({ values: initial() })
  lastSuggested = suggested(firstTitle.value)
})

// Follow the properties with the suggested title and place, unless the user changed them.
watch(
  firstTitle,
  (property) => {
    const next = suggested(property)
    if (!values.title || values.title === lastSuggested.title) setFieldValue('title', next.title)
    if (!values.location || values.location === lastSuggested.location)
      setFieldValue('location', next.location)
    lastSuggested = next
  },
  { immediate: true },
)

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    const updated = await scheduleVisit(
      props.prospect,
      {
        propertyIds: v.property_ids,
        title: v.title,
        eventType: v.event_type,
        date: v.date,
        allDay: v.all_day,
        start: v.start,
        end: v.end,
        location: v.location,
        description: v.description,
      },
      done,
    )
    void queryClient.invalidateQueries({ queryKey: prospectKeys.detail(props.prospect.id) })
    open.value = false
    emit('done', updated)
  } catch (error) {
    errorKey.value = done.has('event')
      ? 'prospects.errors.visitStageFailed'
      : prospectErrorKey(error)
  }
})

function onOpenChange(value: boolean) {
  if (!value && isSubmitting.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-xl"
      data-testid="prospect-visit-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('prospects.visit.title', { name }) }}</DialogTitle>
        <DialogDescription>{{ t('prospects.visit.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="prospect-visit-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="prospect-visit-form" class="grid gap-4" novalidate @submit="submit">
        <ProspectVisitPropertiesField
          v-model:first-title="firstTitle"
          :engagement-type="engagementType"
        />

        <div class="grid items-start gap-3 sm:grid-cols-[minmax(0,1fr)_12rem]">
          <FormField v-slot="{ componentField }" name="title">
            <FormItem>
              <FormLabel>
                {{ t('prospects.visit.eventTitleLabel') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <Input autocomplete="off" data-testid="visit-title" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="event_type">
            <FormItem>
              <FormLabel>{{ t('prospects.visit.eventType') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="visit-type"
                    ><SelectValue
                  /></SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="type in VISIT_EVENT_TYPES" :key="type" :value="type">
                    {{ t(`prospects.visit.types.${type}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
        </div>

        <div class="grid items-start gap-3 sm:grid-cols-[minmax(0,1fr)_auto]">
          <FormField v-slot="{ componentField }" name="date">
            <FormItem>
              <FormLabel>
                {{ t('prospects.visit.date') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <DatePicker :min="today" data-testid="visit-date" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ value, handleChange }" type="checkbox" name="all_day">
            <FormItem class="flex h-full flex-row items-center gap-2 sm:pt-6">
              <FormControl>
                <Checkbox
                  id="visit-all-day"
                  :model-value="value"
                  data-testid="visit-all-day"
                  @update:model-value="handleChange"
                />
              </FormControl>
              <Label for="visit-all-day" class="font-normal">{{
                t('prospects.visit.allDay')
              }}</Label>
            </FormItem>
          </FormField>
        </div>

        <div v-if="!values.all_day" class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="start">
            <FormItem>
              <FormLabel>{{ t('prospects.visit.start') }}</FormLabel>
              <FormControl>
                <Input type="time" step="900" data-testid="visit-start" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="end">
            <FormItem>
              <FormLabel>{{ t('prospects.visit.end') }}</FormLabel>
              <FormControl>
                <Input type="time" step="900" data-testid="visit-end" v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="location">
          <FormItem>
            <FormLabel>{{ t('prospects.visit.location') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('prospects.visit.locationPlaceholder')"
                data-testid="visit-location"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="description">
          <FormItem>
            <FormLabel>{{ t('prospects.visit.eventDescriptionLabel') }}</FormLabel>
            <FormControl>
              <Textarea rows="2" data-testid="visit-description" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          class="rounded-full"
          :disabled="isSubmitting"
          @click="onOpenChange(false)"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="prospect-visit-form"
          class="rounded-full"
          :disabled="isSubmitting"
          data-testid="prospect-visit-confirm"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('prospects.actions.schedule_visit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
