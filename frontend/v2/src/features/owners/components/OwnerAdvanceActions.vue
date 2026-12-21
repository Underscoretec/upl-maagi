<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { formatMoney } from '@/lib/format'
import type { AdvanceAction, AdvanceActionInput, ApiAdvance } from '../types'

/**
 * The decisions an advance's status allows (the backend's transition table):
 * a requested advance can be approved (which also pays it out, so it asks to
 * confirm first) or rejected; one that is paid out or partly recovered can be
 * written off. Reject and write off ask for a reason (5 to 500 characters).
 * The page sends the decision (its mutation drives the busy state and the
 * error); the backend still decides, including the approval limit.
 */
const props = defineProps<{
  advance: ApiAdvance
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ decide: [input: AdvanceActionInput] }>()

const { t, locale } = useI18n()

const asked = ref<AdvanceAction | null>(null)
const reason = ref('')

// A changed status starts clean.
watch(
  () => [props.advance.id, props.advance.status],
  () => {
    asked.value = null
    reason.value = ''
  },
)

const available = computed<AdvanceAction[]>(() => {
  switch (props.advance.status) {
    case 'requested':
      return ['approve', 'reject']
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
    (needsReason.value && reason.value.trim().length >= 5 && reason.value.trim().length <= 500),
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

function confirm() {
  if (props.pending || !asked.value || !canConfirm.value) return
  emit(
    'decide',
    asked.value === 'approve'
      ? { action: 'approve' }
      : { action: asked.value, reason: reason.value.trim() },
  )
}
</script>

<template>
  <div
    v-if="available.length > 0 || errorKey"
    class="grid gap-3"
    data-testid="owner-advance-actions"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-advance-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div v-if="asked" class="grid gap-2" data-testid="owner-advance-ask">
      <p v-if="asked === 'approve'" class="text-sm" data-testid="owner-advance-approve-warning">
        {{ t('owners.advances.actions.confirmApprove', { amount: principal }) }}
      </p>
      <template v-else>
        <label class="text-sm font-medium" for="owner-advance-reason">
          {{ t('owners.advances.actions.reason') }}<span class="text-destructive">*</span>
        </label>
        <Textarea
          id="owner-advance-reason"
          v-model="reason"
          rows="2"
          maxlength="500"
          aria-required="true"
          aria-describedby="owner-advance-reason-hint"
        />
        <p id="owner-advance-reason-hint" class="text-xs text-muted-foreground">
          {{ t('owners.advances.actions.reasonHint') }}
        </p>
      </template>
      <div class="flex flex-wrap gap-2">
        <Button
          shape="pill"
          :variant="asked === 'approve' ? 'solid-primary' : 'outline-destructive'"
          :disabled="pending || !canConfirm"
          data-testid="owner-advance-confirm"
          @click="confirm"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t(`owners.advances.actions.${asked}`) }}
        </Button>
        <Button variant="outline" shape="pill" :disabled="pending" @click="asked = null">
          {{ t('common.cancel') }}
        </Button>
      </div>
    </div>

    <div v-else class="flex flex-wrap gap-2">
      <Button
        v-if="has('approve')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="owner-advance-approve"
        @click="asked = 'approve'"
      >
        {{ t('owners.advances.actions.approve') }}
      </Button>
      <Button
        v-if="has('reject')"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="owner-advance-reject"
        @click="asked = 'reject'"
      >
        {{ t('owners.advances.actions.reject') }}
      </Button>
      <Button
        v-if="has('write-off')"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="owner-advance-writeoff"
        @click="asked = 'write-off'"
      >
        {{ t('owners.advances.actions.write-off') }}
      </Button>
    </div>
  </div>
</template>
