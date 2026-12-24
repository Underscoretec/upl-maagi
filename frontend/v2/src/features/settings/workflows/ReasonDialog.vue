<script setup lang="ts">
import { watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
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
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'

/** Why the settings change: the API requires it and keeps it in the history. */
const props = defineProps<{
  open: boolean
  title: string
  description: string
  confirmLabel: string
  pending?: boolean
  error?: string
}>()
const emit = defineEmits<{ confirm: [reason: string]; cancel: [] }>()

const { t } = useI18n()

const schema = z.object({
  reason: z
    .string()
    .trim()
    .min(1, 'settings.workflows.reason.required')
    .max(500, 'settings.workflows.reason.tooLong')
    .default(''),
})
const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(schema),
  initialValues: { reason: '' },
})
// A fresh question each time.
watch(
  () => props.open,
  (open) => open && resetForm({ values: { reason: '' } }),
)

const submit = handleSubmit((values) => {
  if (!props.pending) emit('confirm', values.reason!.trim())
})
</script>

<template>
  <Dialog :open="open" @update:open="!$event && !pending && emit('cancel')">
    <DialogContent class="sm:max-w-md" data-testid="reason-dialog">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>
      <Alert v-if="error" variant="destructive" role="alert" data-testid="reason-error">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ t(error) }}</AlertDescription>
      </Alert>
      <form id="reason-form" novalidate data-testid="reason-form" @submit="submit">
        <FormField v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>{{ t('settings.workflows.reason.label') }}</FormLabel>
            <FormControl>
              <Textarea
                v-bind="componentField"
                maxlength="500"
                rows="3"
                :disabled="pending"
                :placeholder="t('settings.workflows.reason.placeholder')"
                data-testid="reason-input"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>
      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="reason-form"
          shape="pill"
          :disabled="pending"
          data-testid="reason-confirm"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ confirmLabel }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
