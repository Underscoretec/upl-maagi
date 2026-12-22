<script setup lang="ts">
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'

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
import { planActionSchema } from '../schemas'
import type { RecoveryPlanAction } from '../types'

/**
 * Approve, reject or cancel the owner's recovery plan. Reject and cancel take
 * an optional reason (kept with the plan). Cancelling a running plan makes the
 * whole debt due at once: the description says so. Locked while sent.
 */
const props = defineProps<{
  action: RecoveryPlanAction | null
  /** The plan is running (approved): cancelling it makes the whole debt due. */
  running: boolean
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ submit: [reason: string]; cancel: [] }>()

const { t } = useI18n()
const withReason = computed(() => props.action === 'reject' || props.action === 'cancel')

const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(planActionSchema),
  initialValues: { reason: '' },
})
watch(
  () => props.action,
  (action) => {
    if (action) resetForm({ values: { reason: '' } })
  },
)
const onSubmit = handleSubmit(({ reason }) => {
  if (!props.pending) emit('submit', reason)
})
const description = computed(() => {
  if (!props.action) return ''
  if (props.action === 'cancel' && props.running) {
    return t('owners.disbursements.plan.confirm.cancelRunning')
  }
  return t(`owners.disbursements.plan.confirm.${props.action}`)
})
function onOpenChange(value: boolean) {
  if (!value && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog :open="action !== null" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="owner-plan-action-dialog">
      <DialogHeader>
        <DialogTitle>{{
          action ? t(`owners.disbursements.plan.confirm.${action}Title`) : ''
        }}</DialogTitle>
        <DialogDescription>{{ description }}</DialogDescription>
      </DialogHeader>
      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>
      <form v-if="withReason" id="owner-plan-action-form" novalidate @submit="onSubmit">
        <FormField v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>{{ t('owners.disbursements.plan.confirm.reason') }}</FormLabel>
            <FormControl>
              <Textarea rows="3" data-testid="owner-plan-action-reason" v-bind="componentField" />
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
          :variant="action === 'approve' ? 'default' : 'destructive'"
          shape="pill"
          :disabled="pending"
          data-testid="owner-plan-action-submit"
          @click="onSubmit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ action ? t(`owners.disbursements.plan.actions.${action}`) : '' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
