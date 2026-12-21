<script setup lang="ts">
import { computed, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { toTypedSchema } from '@/lib/zodSchema'
import { engagementReference, toDay, todayUtc } from '../display'
import { closeEngagementSchema } from '../schema'
import type { ApiEngagement } from '../types'
import { Spinner } from '@/components/ui/spinner'

/**
 * "Close ENG-0012?": closing is final; the engagement ends on the day chosen
 * (today by default, never in the future nor before its start).
 */
const props = defineProps<{
  engagement: ApiEngagement | null
  busy?: boolean
  /** i18n key of the last failure; the dialog stays open to try again. */
  errorKey?: string | null
}>()
const emit = defineEmits<{ confirm: [endDate: string]; cancel: [] }>()

const { t } = useI18n()

const today = todayUtc()
const start = computed(() => toDay(props.engagement?.start_date))

const { handleSubmit, resetForm } = useForm({
  validationSchema: computed(() =>
    toTypedSchema(closeEngagementSchema(start.value || undefined, today)),
  ),
  initialValues: { end_date: today },
})

/** Each engagement starts afresh; an end date already past is kept, as the backend does. */
watch(
  () => props.engagement,
  (e) => {
    const end = toDay(e?.end_date)
    resetForm({ values: { end_date: end && end <= today ? end : today } })
  },
)

const confirm = handleSubmit((values) => emit('confirm', values.end_date))
</script>

<template>
  <Dialog :open="!!engagement" @update:open="(open) => !open && emit('cancel')">
    <DialogContent class="sm:max-w-md" data-testid="close-engagement-dialog">
      <DialogHeader>
        <DialogTitle>
          {{
            t('engagements.close.title', {
              reference: engagement ? engagementReference(engagement) : '',
            })
          }}
        </DialogTitle>
        <DialogDescription>{{ t('engagements.close.description') }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="close-engagement-form" class="grid gap-2" novalidate @submit="confirm">
        <FormField v-slot="{ componentField }" name="end_date">
          <FormItem>
            <FormLabel>{{ t('engagements.close.endDate') }}</FormLabel>
            <FormControl>
              <DatePicker
                :min="start || undefined"
                :max="today"
                data-testid="close-engagement-date"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('engagements.close.hint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" class="rounded-full" @click="emit('cancel')">
          {{ t('engagements.close.keep') }}
        </Button>
        <Button
          type="submit"
          form="close-engagement-form"
          variant="destructive"
          class="rounded-full"
          :disabled="busy"
          data-testid="close-engagement-confirm"
        >
          <Spinner v-if="busy" />
          {{ t('engagements.close.confirm') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
