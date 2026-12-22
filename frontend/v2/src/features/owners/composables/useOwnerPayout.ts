import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'

import {
  createDisbursementPayment,
  getOwnerDisbursement,
  isOwnerId,
  listDisbursementPayments,
  ownerKeys,
  runDisbursementAction,
  runRecoveryPlanAction,
} from '../api'
import type {
  ApiDisbursementDetail,
  CreateDisbursementPaymentPayload,
  DisbursementAction,
  DisbursementActionInput,
  RecoveryPlanAction,
} from '../types'
import { ownerErrorKey } from './useOwnerDetails'

/**
 * Which transitions a payout allows from its status (draft → pending_signature
 * → deposited → confirmed; cancel before deposited, fail before confirmed).
 * The backend decides: this only keeps impossible buttons away.
 */
export function allowedPayoutActions(status: string): DisbursementAction[] {
  switch (status) {
    case 'draft':
      return ['request_signature', 'cancel', 'fail']
    case 'pending_signature':
      return ['mark_deposited', 'cancel', 'fail']
    case 'deposited':
      return ['confirm', 'fail']
    default:
      return []
  }
}

/** Partial payments exist once a payout is signed. */
export const hasPayments = (status: string) =>
  ['pending_signature', 'deposited', 'confirmed'].includes(status)

/**
 * One payout of the owner, opened from the Disbursements table: its detail,
 * its partial payments, the transitions and "Record a payment". Any change
 * refreshes the whole tab (figures, list, plans), as money moved.
 */
export function useOwnerPayout(
  ownerId: MaybeRefOrGetter<string>,
  disbursementId: MaybeRefOrGetter<string | null>,
) {
  const queryClient = useQueryClient()
  const id = () => toValue(disbursementId)
  const owner = () => toValue(ownerId)
  const open = computed(() => isOwnerId(owner()) && isOwnerId(id()))

  const detail = useQuery({
    queryKey: computed(() => ownerKeys.disbursement(owner(), id() ?? '')),
    queryFn: ({ signal }) => getOwnerDisbursement(owner(), id()!, signal),
    enabled: open,
    retry: false,
  })
  const payments = useQuery({
    queryKey: computed(() => ownerKeys.disbursementPayments(owner(), id() ?? '')),
    queryFn: ({ signal }) => listDisbursementPayments(id()!, signal),
    enabled: computed(
      () => open.value && !!detail.data.value && hasPayments(detail.data.value.status),
    ),
    retry: false,
  })

  const refresh = () =>
    queryClient.invalidateQueries({ queryKey: ownerKeys.disbursements(owner()) })

  const action = useMutation({
    mutationFn: (input: DisbursementActionInput) => runDisbursementAction(id()!, input),
    onSuccess: (updated: ApiDisbursementDetail) => {
      // Keep the open detail in step at once; the rest is read again.
      if (updated?.id === id()) {
        queryClient.setQueryData(ownerKeys.disbursement(owner(), updated.id), (old: unknown) =>
          old && typeof old === 'object' ? { ...old, ...updated } : old,
        )
      }
      return refresh()
    },
    // A refusal because the status moved on: show the current one.
    onError: refresh,
  })
  const pay = useMutation({
    mutationFn: (payload: CreateDisbursementPaymentPayload) =>
      createDisbursementPayment(id()!, payload),
    onSuccess: refresh,
  })

  return {
    detail,
    payout: computed(() => detail.data.value ?? null),
    payments,
    actions: computed(() =>
      detail.data.value ? allowedPayoutActions(detail.data.value.status) : [],
    ),
    action,
    pay,
    detailErrorKey: computed(() =>
      detail.isError.value ? ownerErrorKey(detail.error.value, 'payout') : null,
    ),
    paymentsErrorKey: computed(() =>
      payments.isError.value ? ownerErrorKey(payments.error.value, 'payout') : null,
    ),
    actionErrorKey: computed(() =>
      action.isError.value ? ownerErrorKey(action.error.value, 'payout') : null,
    ),
    payErrorKey: computed(() =>
      pay.isError.value ? ownerErrorKey(pay.error.value, 'payout') : null,
    ),
  }
}

/** Approve, reject or cancel the owner's recovery plan; then the tab is read again. */
export function useRecoveryPlanAction(ownerId: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: (vars: { planId: string; action: RecoveryPlanAction; reason?: string }) =>
      runRecoveryPlanAction(vars.planId, vars.action, vars.reason),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: ownerKeys.disbursements(toValue(ownerId)) }),
  })
  return {
    mutation,
    errorKey: computed(() =>
      mutation.isError.value ? ownerErrorKey(mutation.error.value, 'plan') : null,
    ),
  }
}
