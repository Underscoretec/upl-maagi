<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Info, LoaderCircle } from '@lucide/vue'
import { useMutation } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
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
import { Textarea } from '@/components/ui/textarea'
import { runAdvanceAction } from '@/features/owners/api'
import { ownerErrorKey } from '@/features/owners/composables/useOwnerDetails'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { advanceRejectSchema, type AdvanceRejectValues } from '../schemas'
import type { ApiException } from '../types'

/**
 * Approve or reject an advance waiting in the queue: PATCH
 * /owners/{id}/advances/{advanceId} (financial:update; above the agency's
 * threshold approving also needs financial:advance_approve). Approving pays
 * it out, so it is confirmed first; rejecting needs a reason (5 to 500
 * characters), kept with the advance. Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  item: ApiException
  decision: 'approve' | 'reject'
  name: string
}>()
const emit = defineEmits<{ done: [decision: 'approve' | 'reject'] }>()

const { t, locale } = useI18n()

const amount = computed(() =>
  formatMoney({ amount: props.item.amount, currency: props.item.currency }, locale.value),
)

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(advanceRejectSchema),
  initialValues: { reason: '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: (reason: string | null) =>
    runAdvanceAction(
      props.item.payee_id,
      props.item.entity_id,
      reason === null ? { action: 'approve' } : { action: 'reject', reason },
    ),
  onSuccess: () => {
    emit('done', props.decision)
    open.value = false
  },
  onError: (e) => {
    error.value = ownerErrorKey(e, 'advance')
  },
})

const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const onReject = handleSubmit(({ reason }: AdvanceRejectValues) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(reason)
})
function onApprove() {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(null)
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="approvals-advance-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`payouts.approvals.advance.${decision}Title`) }}</DialogTitle>
        <DialogDescription>{{ name }} · {{ amount }}</DialogDescription>
      </DialogHeader>

      <Alert v-if="error" variant="destructive" role="alert" data-testid="approvals-advance-error">
        <CircleAlert />
        <AlertDescription>{{ t(error) }}</AlertDescription>
      </Alert>

      <Alert v-if="decision === 'approve'" class="border-info/30 bg-info/10 *:[svg]:text-info">
        <Info />
        <AlertDescription class="text-foreground">
          {{ t('payouts.approvals.advance.approveHint', { name, amount }) }}
        </AlertDescription>
      </Alert>

      <form
        v-else
        id="approvals-reject-form"
        class="grid gap-4"
        novalidate
        data-testid="approvals-reject-form"
        @submit="onReject"
      >
        <FormField
          v-slot="{ componentField }"
          name="reason"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel>
              {{ t('payouts.approvals.advance.reason') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                maxlength="500"
                aria-required="true"
                :placeholder="t('payouts.approvals.advance.reasonPlaceholder')"
                data-testid="approvals-reject-reason"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('payouts.approvals.advance.reasonHint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          @click="open = false"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          v-if="decision === 'approve'"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="approvals-advance-approve"
          @click="onApprove"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.approvals.advance.approveSubmit') }}
        </Button>
        <Button
          v-else
          type="submit"
          form="approvals-reject-form"
          variant="outline-primary"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="approvals-advance-reject"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.approvals.advance.rejectSubmit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
