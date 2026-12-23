<script setup lang="ts">
import { shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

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
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { leaseKeys } from '../api'

/** Rejecting an amendment or a transfer, or ending auto-renewal, needs a reason. Mounted only while open. */
const props = defineProps<{
  title: string
  description: string
  success: string
  reject: (reason: string) => Promise<unknown>
  errorKeyOf: (error: unknown) => string
  /** The confirm button's text, when it is not "Reject". */
  submitLabel?: string
}>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const E = 'leases.detail.amendments.errors'
const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    z.object({
      reason: z
        .string()
        .trim()
        .min(1, { error: `${E}.required` })
        .max(500, { error: `${E}.tooLong` }),
    }),
  ),
  initialValues: { reason: '' },
})
const errorKey = shallowRef<string | null>(null)

const submit = handleSubmit(async ({ reason }) => {
  errorKey.value = null
  try {
    await props.reject(reason)
    toast.success(props.success)
    emit('close')
  } catch (error) {
    errorKey.value = props.errorKeyOf(error)
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
})

function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form id="reject-reason-form" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>
              {{ t('leases.detail.amendments.reject.reason')
              }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea rows="3" aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.detail.amendments.reject.cancel') }}
        </Button>
        <Button
          type="submit"
          form="reject-reason-form"
          variant="destructive"
          :disabled="isSubmitting"
        >
          <Spinner v-if="isSubmitting" />
          {{ submitLabel ?? t('leases.detail.amendments.reject.button') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
