<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useForm } from 'vee-validate'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Textarea } from '@/components/ui/textarea'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { advanceReasonSchema } from '../schemas'
import type { AdvanceAction, AdvanceActionInput, ApiAdvance } from '../types'

/**
 * The decisions an advance's status allows (the backend's transition table):
 * a requested advance can be approved (which also pays it out, so it asks to
 * confirm first) or rejected; one that is paid out or partly recovered can be
 * written off. Reject and write off ask for a reason (5 to 500 characters).
 * The page sends the decision (its mutation drives the busy state and the
 * error); the backend still decides. Approving needs its own permission (the
 * agency owner), and for a tax payment's advance it only sets the funds aside.
 */
const props = defineProps<{
  advance: ApiAdvance
  pending: boolean
  errorKey: string | null
  canApprove: boolean
}>()
const emit = defineEmits<{ decide: [input: AdvanceActionInput] }>()

const { t, locale } = useI18n()

const asked = ref<AdvanceAction | null>(null)
const { handleSubmit, resetForm, values } = useForm({
  validationSchema: toTypedSchema(advanceReasonSchema),
  initialValues: { reason: '' },
})

function ask(action: AdvanceAction | null) {
  asked.value = action
  resetForm({ values: { reason: '' } })
}

/**
 * The buttons just used are replaced: move the focus on, or the keyboard loses
 * its place. To the reason, or to the question itself, never to the button that pays.
 */
const root = useTemplateRef<HTMLElement>('root')
async function askAndFocus(action: AdvanceAction | null) {
  ask(action)
  await nextTick()
  const target = action ? 'textarea, [data-ask]' : 'button'
  root.value?.querySelector<HTMLElement>(target)?.focus()
}

// A changed status starts clean.
watch(
  () => [props.advance.id, props.advance.status],
  () => ask(null),
)

const available = computed<AdvanceAction[]>(() => {
  switch (props.advance.status) {
    case 'requested':
      return props.canApprove ? ['approve', 'reject'] : ['reject']
    case 'disbursed':
    case 'partially_recouped':
      return ['write-off']
    default:
      return []
  }
})
const has = (action: AdvanceAction) => available.value.includes(action)

const needsReason = computed(() => asked.value === 'reject' || asked.value === 'write-off')
const canConfirm = computed(
  () =>
    asked.value === 'approve' ||
    (needsReason.value && advanceReasonSchema.safeParse(values).success),
)
const principal = computed(() =>
  formatMoney(
    {
      amount: props.advance.principal_amount.amount,
      currency: props.advance.principal_amount.currency,
    },
    locale.value,
  ),
)

const sendReason = handleSubmit(({ reason }) => {
  if (asked.value === 'reject' || asked.value === 'write-off') {
    emit('decide', { action: asked.value, reason })
  }
})
function confirm() {
  if (props.pending || !canConfirm.value) return
  if (asked.value === 'approve') emit('decide', { action: 'approve' })
  else void sendReason()
}
</script>

<template>
  <div
    v-if="available.length > 0 || errorKey"
    ref="root"
    class="grid gap-3"
    data-testid="owner-advance-actions"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-advance-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div v-if="asked" class="grid gap-2" data-testid="owner-advance-ask">
      <p
        v-if="asked === 'approve'"
        class="text-sm outline-none"
        tabindex="-1"
        data-ask
        data-testid="owner-advance-approve-warning"
      >
        {{
          t(
            advance.source === 'tax_payment'
              ? 'owners.advances.actions.confirmApproveTax'
              : 'owners.advances.actions.confirmApprove',
            { amount: principal },
          )
        }}
      </p>
      <FormField v-else v-slot="{ componentField }" name="reason">
        <FormItem>
          <FormLabel
            >{{
              t(
                asked === 'reject'
                  ? 'owners.advances.actions.rejectReason'
                  : 'owners.advances.actions.writeOffReason',
              )
            }}<span class="text-destructive">*</span></FormLabel
          >
          <FormControl>
            <Textarea
              rows="3"
              maxlength="500"
              aria-required="true"
              data-testid="owner-advance-reason"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>
            <template v-if="asked === 'write-off'"
              >{{ t('owners.advances.actions.writeOffHint') }}
            </template>
            {{ t('owners.advances.actions.reasonHint') }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <div class="flex flex-wrap justify-end gap-2">
        <Button variant="outline" shape="pill" :disabled="pending" @click="askAndFocus(null)">
          {{ t('common.cancel') }}
        </Button>
        <Button
          shape="pill"
          :variant="asked === 'approve' ? 'solid-primary' : 'outline-primary'"
          :disabled="pending || !canConfirm"
          data-testid="owner-advance-confirm"
          @click="confirm"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t(`owners.advances.actions.${asked}`) }}
        </Button>
      </div>
    </div>

    <div v-else class="flex flex-wrap justify-end gap-2">
      <Button
        v-if="has('reject')"
        variant="outline-primary"
        shape="pill"
        :disabled="pending"
        data-testid="owner-advance-reject"
        @click="askAndFocus('reject')"
      >
        {{ t('owners.advances.actions.reject') }}
      </Button>
      <Button
        v-if="has('approve')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="owner-advance-approve"
        @click="askAndFocus('approve')"
      >
        {{ t('owners.advances.actions.approve') }}
      </Button>
      <Button
        v-if="has('write-off')"
        variant="outline-primary"
        shape="pill"
        :disabled="pending"
        data-testid="owner-advance-writeoff"
        @click="askAndFocus('write-off')"
      >
        {{ t('owners.advances.actions.write-off') }}
      </Button>
    </div>
  </div>
</template>
