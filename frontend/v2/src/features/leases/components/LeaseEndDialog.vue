<script setup lang="ts">
import { shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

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
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { todayUtc } from '@/features/engagements/display'
import { propertyKeys } from '@/features/properties/api'
import { isApiError } from '@/lib/api'
import { formatDate } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { endLease, leaseKeys } from '../api'
import { toTimestamp } from '../create/schema'
import type { ApiLease } from '../types'

/** Ends a lease: cancels one that has not started, terminates a running one. */
const props = defineProps<{ lease: ApiLease }>()
const emit = defineEmits<{ close: [] }>()

const { t, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const E = 'leases.detail.end'
const terminating = props.lease.status === 'active'
const mode = terminating ? 'terminate' : 'cancel'
const notice = props.lease.lease_terms?.termination_notice_days ?? 0
const DAY = 86_400_000
const today = todayUtc()
/** Not today: the server refuses a moment already past. */
const earliest = new Date(Date.parse(today) + Math.max(notice, 1) * DAY).toISOString().slice(0, 10)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    z.object({
      reason: z
        .string()
        .trim()
        .min(1, { error: `${E}.reasonRequired` })
        .max(500, { error: 'leases.form.validation.tooLong' }),
      date: terminating
        ? z.string().refine((v) => v >= earliest, { error: `${E}.dateTooEarly` })
        : z.string(),
    }),
  ),
  initialValues: { reason: '', date: terminating ? earliest : '' },
})

const errorKey = shallowRef<string | null>(null)
const submit = handleSubmit(async ({ reason, date }) => {
  errorKey.value = null
  try {
    await endLease(
      props.lease.id,
      terminating
        ? {
            action: 'terminate',
            reason: reason.trim(),
            termination_date: toTimestamp(date),
            notice_days: Math.round((Date.parse(date) - Date.parse(today)) / DAY),
          }
        : { action: 'cancel', reason: reason.trim() },
    )
  } catch (error) {
    const status = isApiError(error) ? error.status : 0
    errorKey.value = `${E}.errors.${status === 403 ? 'forbidden' : status ? 'refused' : 'generic'}`
    return
  }
  toast.success(t(`${E}.${mode}.done`), { testId: 'lease-ended' })
  emit('close')
  // The unit is free again: properties and renters show it.
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
    queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
    queryClient.invalidateQueries({ queryKey: ['renters'] }),
  ])
})

/** Not while saving: the result would go unseen. */
function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md" data-testid="lease-end-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`${E}.${mode}.title`, { number: lease.lease_number }) }}</DialogTitle>
        <DialogDescription>{{ t(`${E}.${mode}.description`) }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="lease-end-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-if="terminating" v-slot="{ componentField }" name="date">
          <FormItem>
            <FormLabel>{{ t(`${E}.date`) }}<span class="text-destructive">*</span></FormLabel>
            <FormControl><DatePicker :min="earliest" v-bind="componentField" /></FormControl>
            <FormDescription>
              {{
                notice
                  ? t(`${E}.noticeHint`, { n: notice, date: formatDate(earliest, locale) })
                  : t(`${E}.dateHint`)
              }}
            </FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>{{ t(`${E}.reason`) }}<span class="text-destructive">*</span></FormLabel>
            <FormControl>
              <Textarea rows="3" data-testid="lease-end-reason" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t(`${E}.keep`) }}
        </Button>
        <Button type="submit" form="lease-end-form" variant="destructive" :disabled="isSubmitting">
          <Spinner v-if="isSubmitting" />
          {{ t(`${E}.${mode}.confirm`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
