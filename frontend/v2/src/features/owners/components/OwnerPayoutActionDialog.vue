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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { toTypedSchema } from '@/lib/zodSchema'
import { payoutActionSchema } from '../schemas'
import type { DisbursementAction, DisbursementActionInput } from '../types'

/**
 * Confirms one payout transition. A deposit or a confirmation asks for the
 * bank reference (the proof the backend requires), a cancel or a failure for
 * the reason; requesting the signature asks nothing more. Locked while sent.
 */
const props = defineProps<{
  /** The transition to confirm; null when closed. */
  action: DisbursementAction | null
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ submit: [input: DisbursementActionInput]; cancel: [] }>()

const { t } = useI18n()

const field = computed<'reference' | 'reason' | null>(() => {
  if (props.action === 'mark_deposited' || props.action === 'confirm') return 'reference'
  if (props.action === 'cancel' || props.action === 'fail') return 'reason'
  return null
})
const destructive = computed(() => props.action === 'cancel' || props.action === 'fail')

const { handleSubmit, resetForm, setFieldError } = useForm({
  validationSchema: toTypedSchema(payoutActionSchema),
  initialValues: { text: '' },
})
watch(
  () => props.action,
  (action) => {
    if (action) resetForm({ values: { text: '' } })
  },
)

const onSubmit = handleSubmit(({ text }) => {
  const action = props.action
  if (!action || props.pending) return
  if (field.value && !text) {
    setFieldError(
      'text',
      t(
        field.value === 'reference'
          ? 'owners.payout.validation.referenceRequired'
          : 'owners.payout.validation.reasonRequired',
      ),
    )
    return
  }
  if (action === 'request_signature') emit('submit', { action })
  else if (action === 'mark_deposited' || action === 'confirm')
    emit('submit', { action, reference: text })
  else emit('submit', { action, reason: text })
})

function onOpenChange(value: boolean) {
  if (!value && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog :open="action !== null" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="owner-payout-action-dialog">
      <DialogHeader>
        <DialogTitle>{{ action ? t(`owners.payout.confirm.${action}.title`) : '' }}</DialogTitle>
        <DialogDescription>{{
          action ? t(`owners.payout.confirm.${action}.description`) : ''
        }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form v-if="field" id="owner-payout-action-form" novalidate @submit="onSubmit">
        <FormField v-slot="{ componentField }" name="text">
          <FormItem>
            <FormLabel
              >{{ t(`owners.payout.fields.${field}`)
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <Input
                v-if="field === 'reference'"
                autocomplete="off"
                aria-required="true"
                data-testid="owner-payout-action-text"
                v-bind="componentField"
              />
              <Textarea
                v-else
                rows="3"
                aria-required="true"
                data-testid="owner-payout-action-text"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription v-if="field === 'reference'">{{
              t('owners.payout.fields.referenceHint')
            }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          :variant="destructive ? 'destructive' : 'default'"
          shape="pill"
          :disabled="pending"
          data-testid="owner-payout-action-submit"
          @click="onSubmit"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ action ? t(`owners.payout.actions.${action}`) : '' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
