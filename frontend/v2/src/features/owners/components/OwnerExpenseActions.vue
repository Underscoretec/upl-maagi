<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { ApiExpense, ExpenseActionInput } from '../types'

/**
 * The state changes the expense's status allows (draft: submit; pending:
 * approve or reject; approved: mark paid or void; paid: void). Reject and void
 * ask for a reason (5 to 500 characters), mark paid for the date. The page
 * sends the change (so its mutation drives the busy buttons and the error)
 * and passes the updated expense back. The backend still decides.
 */
const props = defineProps<{
  expense: ApiExpense
  pending: boolean
  errorKey: string | null
}>()
const emit = defineEmits<{ change: [input: ExpenseActionInput] }>()

const { t } = useI18n()

type AskedAction = 'reject' | 'void' | 'mark-paid'
const asked = ref<AskedAction | null>(null)
const reason = ref('')
const today = () => new Date().toISOString().slice(0, 10)
const paidOn = ref(today())

// A changed status starts clean.
watch(
  () => [props.expense.id, props.expense.status],
  () => {
    asked.value = null
    reason.value = ''
    paidOn.value = today()
  },
)

/** Which actions each status allows (the backend's transition table). */
const available = computed<ExpenseActionInput['action'][]>(() => {
  switch (props.expense.status) {
    case 'draft':
      return ['submit']
    case 'pending_approval':
      return ['approve', 'reject']
    case 'approved':
      return ['mark-paid', 'void']
    case 'paid':
      return ['void']
    default:
      return []
  }
})
const has = (action: ExpenseActionInput['action']) => available.value.includes(action)

const needsReason = computed(() => asked.value === 'reject' || asked.value === 'void')
const canConfirm = computed(() =>
  needsReason.value ? reason.value.trim().length >= 5 : /^\d{4}-\d{2}-\d{2}$/.test(paidOn.value),
)

function run(action: 'submit' | 'approve') {
  if (!props.pending) emit('change', { action })
}
function confirm() {
  if (props.pending || !asked.value || !canConfirm.value) return
  if (asked.value === 'mark-paid') {
    // Noon, local time: the chosen day stays the same day in every time zone.
    emit('change', {
      action: 'mark-paid',
      paidAt: new Date(`${paidOn.value}T12:00:00`).toISOString(),
    })
  } else {
    emit('change', { action: asked.value, reason: reason.value.trim() })
  }
}
</script>

<template>
  <div
    v-if="available.length > 0 || errorKey"
    class="grid gap-3"
    data-testid="owner-expense-actions"
  >
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-expense-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div v-if="asked" class="grid gap-2" data-testid="owner-expense-ask">
      <template v-if="needsReason">
        <label class="text-sm font-medium" for="owner-expense-reason">
          {{ t('owners.expenses.actions.reason') }}<span class="text-destructive">*</span>
        </label>
        <Textarea
          id="owner-expense-reason"
          v-model="reason"
          rows="2"
          maxlength="500"
          aria-required="true"
          aria-describedby="owner-expense-reason-hint"
        />
        <p id="owner-expense-reason-hint" class="text-xs text-muted-foreground">
          {{ t('owners.expenses.actions.reasonHint') }}
        </p>
      </template>
      <template v-else>
        <label class="text-sm font-medium" for="owner-expense-paid-on">
          {{ t('owners.expenses.actions.paidOn') }}
        </label>
        <Input id="owner-expense-paid-on" v-model="paidOn" type="date" class="max-w-48" />
      </template>
      <div class="flex flex-wrap gap-2">
        <Button
          shape="pill"
          :variant="needsReason ? 'outline-destructive' : 'solid-primary'"
          :disabled="pending || !canConfirm"
          data-testid="owner-expense-confirm"
          @click="confirm"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t(`owners.expenses.actions.${asked}`) }}
        </Button>
        <Button variant="outline" shape="pill" :disabled="pending" @click="asked = null">
          {{ t('common.cancel') }}
        </Button>
      </div>
    </div>

    <div v-else class="flex flex-wrap gap-2">
      <Button
        v-if="has('submit')"
        shape="pill"
        :disabled="pending"
        data-testid="owner-expense-submit-action"
        @click="run('submit')"
      >
        <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
        {{ t('owners.expenses.actions.submit') }}
      </Button>
      <Button
        v-if="has('approve')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="owner-expense-approve"
        @click="run('approve')"
      >
        <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
        {{ t('owners.expenses.actions.approve') }}
      </Button>
      <Button
        v-if="has('reject')"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="owner-expense-reject"
        @click="asked = 'reject'"
      >
        {{ t('owners.expenses.actions.reject') }}
      </Button>
      <Button
        v-if="has('mark-paid')"
        variant="solid-primary"
        shape="pill"
        :disabled="pending"
        data-testid="owner-expense-markpaid"
        @click="asked = 'mark-paid'"
      >
        {{ t('owners.expenses.actions.mark-paid') }}
      </Button>
      <Button
        v-if="has('void')"
        variant="outline-destructive"
        shape="pill"
        :disabled="pending"
        data-testid="owner-expense-void"
        @click="asked = 'void'"
      >
        {{ t('owners.expenses.actions.void') }}
      </Button>
    </div>
  </div>
</template>
