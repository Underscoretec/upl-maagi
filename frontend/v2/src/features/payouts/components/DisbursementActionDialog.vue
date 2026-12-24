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
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { runDisbursementAction } from '@/features/owners/api'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { payoutErrorKey } from '../api'
import { payeeLabel } from '../display'
import {
  disbursementActionSchema,
  needsReference,
  type DisbursementActionValues,
  type DisbursementPromptAction,
} from '../schemas'
import type { ApiDisbursementRow } from '../types'

/**
 * Record as sent / paid (with the bank's reference), cancel or fail (with a
 * reason): PATCH /disbursements/{id}. Mounted only while open, so each
 * opening starts empty.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  row: ApiDisbursementRow
  action: DisbursementPromptAction
  /** Some of it is already paid: sending pays the rest. */
  hasPayments?: boolean
}>()
const emit = defineEmits<{ done: [row: ApiDisbursementRow, action: DisbursementPromptAction] }>()

const { t, te, locale } = useI18n()

const withReference = computed(() => needsReference(props.action))
const destructive = computed(() => props.action === 'cancel' || props.action === 'fail')
const name = computed(() => payeeLabel(t, props.row) || t('payouts.payeeTypes.other'))
const amount = computed(() => formatMoney(props.row.amount, locale.value))

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(disbursementActionSchema(props.action)),
  initialValues: { text: '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: ({ text }: DisbursementActionValues) =>
    props.action === 'mark_deposited' || props.action === 'confirm'
      ? runDisbursementAction(props.row.id, { action: props.action, reference: text })
      : runDisbursementAction(props.row.id, { action: props.action, reason: text }),
  onSuccess: () => {
    emit('done', props.row, props.action)
    open.value = false
  },
  onError: (e) => {
    error.value = payoutErrorKey(e, te)
  },
})

const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const onSubmit = handleSubmit((v) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(v)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="disbursement-action-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`payouts.payables.actionDialog.title.${action}`) }}</DialogTitle>
        <DialogDescription>{{
          t('payouts.payables.actionDialog.description', { name, amount })
        }}</DialogDescription>
      </DialogHeader>

      <form
        id="disbursement-action-form"
        class="grid gap-4"
        novalidate
        data-testid="disbursement-action-form"
        @submit="onSubmit"
      >
        <Alert
          v-if="error"
          variant="destructive"
          role="alert"
          data-testid="disbursement-action-error"
        >
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>
        <Alert
          v-if="action === 'mark_deposited' && (hasPayments || row.method === 'mobile_money')"
          class="border-info/30 bg-info/10 *:[svg]:text-info"
        >
          <Info />
          <AlertDescription class="text-foreground">
            <p v-if="hasPayments">{{ t('payouts.payables.actionDialog.remainingHint') }}</p>
            <p v-if="row.method === 'mobile_money'">
              {{ t('payouts.payables.actionDialog.mobileMoneyHint') }}
            </p>
          </AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="text" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel>
              {{
                withReference
                  ? t(`payouts.payables.actionDialog.reference.${action}`)
                  : t('payouts.payables.actionDialog.reason')
              }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                v-if="withReference"
                maxlength="120"
                autocomplete="off"
                aria-required="true"
                :placeholder="t('payouts.payables.actionDialog.referencePlaceholder')"
                data-testid="disbursement-action-text"
                v-bind="componentField"
              />
              <Textarea
                v-else
                rows="3"
                maxlength="500"
                aria-required="true"
                :placeholder="t(`payouts.payables.actionDialog.reasonPlaceholder.${action}`)"
                data-testid="disbursement-action-text"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription v-if="withReference">
              {{ t('payouts.payables.actionDialog.referenceHint') }}
            </FormDescription>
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
          data-testid="disbursement-action-cancel"
          @click="open = false"
        >
          {{
            destructive
              ? t('payouts.payables.actionDialog.keep')
              : t('payouts.payables.actionDialog.back')
          }}
        </Button>
        <Button
          type="submit"
          form="disbursement-action-form"
          shape="pill"
          class="px-5"
          :variant="destructive ? 'destructive' : 'default'"
          :disabled="mutation.isPending.value"
          data-testid="disbursement-action-submit"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t(`payouts.payables.actionDialog.submit.${action}`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
