<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { CircleAlert, LoaderCircle, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { formatMoney } from '@/lib/format'
import type { ExpenseChange, ExpenseDetail } from '../types'
import ExpensePaidDialog from './ExpensePaidDialog.vue'
import ExpenseReasonDialog from './ExpenseReasonDialog.vue'

/**
 * What the expense's status allows: draft → submit (or delete), pending →
 * approve or reject, approved → mark paid or void, paid → void. A bill a
 * vendor payment is paying is left to that payment. The backend still decides.
 */
const props = defineProps<{
  expense: ExpenseDetail
  /** financial:update */
  canUpdate: boolean
  /** financial:delete */
  canDelete: boolean
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ change: [change: ExpenseChange]; delete: []; reset: [] }>()

const { t, locale } = useI18n()

type Asked = 'reject' | 'void' | 'mark-paid'
const asked = shallowRef<Asked | null>(null)

const paying = computed(() => !!props.expense.payment_in_progress)
const available = computed<ExpenseChange['action'][]>(() => {
  if (!props.canUpdate) return []
  const byStatus: Record<string, ExpenseChange['action'][]> = {
    draft: ['submit'],
    pending_approval: ['approve', 'reject'],
    approved: ['mark-paid', 'void'],
    paid: ['void'],
  }
  const actions = byStatus[props.expense.status] ?? []
  return paying.value ? actions.filter((a) => a !== 'mark-paid' && a !== 'void') : actions
})
const has = (action: ExpenseChange['action']) => available.value.includes(action)
const deletable = computed(() => props.canDelete && props.expense.status === 'draft')

// A status that moved on (by us or someone else) closes what was being asked.
watch(
  () => [props.expense.id, props.expense.status, paying.value],
  () => (asked.value = null),
)

function ask(action: Asked) {
  emit('reset')
  asked.value = action
}
function cancel() {
  asked.value = null
  emit('reset')
}
</script>

<template>
  <div class="grid gap-3 empty:hidden" data-testid="expense-actions">
    <Alert v-if="paying" role="status" data-testid="expense-payment-in-progress">
      <CircleAlert />
      <AlertDescription>{{ t('finance.detail.paymentInProgress') }}</AlertDescription>
    </Alert>
    <!-- While a dialog is open it shows the error itself. -->
    <Alert
      v-if="errorKey && !asked"
      variant="destructive"
      role="alert"
      data-testid="expense-action-error"
    >
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <!-- Stacked, the main action first (it is last in this list). -->
    <div v-if="available.length > 0 || deletable" class="flex flex-col-reverse gap-2">
      <Button
        v-if="deletable"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="expense-action-delete"
        @click="emit('delete')"
      >
        <Trash2 />{{ t('finance.detail.action.delete') }}
      </Button>
      <Button
        v-if="has('reject')"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="expense-action-reject"
        @click="ask('reject')"
      >
        {{ t('finance.detail.action.reject') }}
      </Button>
      <Button
        v-if="has('void')"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="expense-action-void"
        @click="ask('void')"
      >
        {{ t('finance.detail.action.void') }}
      </Button>
      <Button
        v-if="has('submit')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="expense-action-submit"
        @click="emit('change', { action: 'submit' })"
      >
        <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
        {{ t('finance.detail.action.submit') }}
      </Button>
      <Button
        v-if="has('approve')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="expense-action-approve"
        @click="emit('change', { action: 'approve' })"
      >
        <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
        {{ t('finance.detail.action.approve') }}
      </Button>
      <Button
        v-if="has('mark-paid')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="expense-action-markpaid"
        @click="ask('mark-paid')"
      >
        {{ t('finance.detail.action.markPaid') }}
      </Button>
    </div>

    <ExpenseReasonDialog
      v-if="asked === 'reject' || asked === 'void'"
      :key="asked"
      :action="asked"
      :name="expense.description"
      :pending="pending"
      :error-key="errorKey"
      @submit="emit('change', { action: asked, reason: $event })"
      @cancel="cancel"
    />
    <ExpensePaidDialog
      v-if="asked === 'mark-paid'"
      :amount="formatMoney(expense.total_amount, locale)"
      :pending="pending"
      :error-key="errorKey"
      @submit="emit('change', $event)"
      @cancel="cancel"
    />
  </div>
</template>
