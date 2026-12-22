<script setup lang="ts">
import { watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import type { BulkOwnerStatus } from '../api'

/**
 * "Activate / deactivate N owners?": one confirmation for the whole selection,
 * with an optional reason kept in the audit trail. While the request runs the
 * dialog cannot be closed or confirmed again. A failure stays in the dialog so
 * the user can try again or cancel.
 */
const props = defineProps<{
  open: boolean
  status: BulkOwnerStatus
  /** Owners that will change (those already in this status are left out). */
  count: number
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ confirm: [reason: string]; cancel: [] }>()

const { t } = useI18n()

const REASON_MAX = 200
const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(
    z.object({
      reason: z.string().trim().max(REASON_MAX, { error: 'owners.bulk.dialog.reasonTooLong' }),
    }),
  ),
  initialValues: { reason: '' },
})

// A fresh form each time it opens.
watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) resetForm({ values: { reason: '' } })
  },
)

const confirm = handleSubmit((values) => emit('confirm', values.reason))
</script>

<template>
  <ConfirmActionDialog
    :open="open"
    :title="t(`owners.bulk.dialog.${status}Title`, { n: count }, count)"
    :description="t(`owners.bulk.dialog.${status}Description`, { n: count }, count)"
    :confirm-label="t(`owners.bulk.dialog.${status}Confirm`)"
    :destructive="status === 'inactive'"
    :pending="pending"
    @confirm="confirm"
    @cancel="emit('cancel')"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-bulk-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>
    <form class="grid gap-2" novalidate @submit.prevent="confirm">
      <FormField v-slot="{ componentField }" name="reason">
        <FormItem>
          <FormLabel>{{ t('owners.bulk.dialog.reason') }}</FormLabel>
          <FormControl>
            <Textarea
              rows="3"
              :maxlength="REASON_MAX + 50"
              :disabled="pending"
              data-testid="owner-bulk-reason"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </form>
  </ConfirmActionDialog>
</template>
