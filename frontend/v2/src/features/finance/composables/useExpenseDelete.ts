import { computed, shallowRef } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { deleteExpense, ownerKeys } from '@/features/owners/api'
import type { ApiExpense } from '@/features/owners/types'
import { propertyDetailKeys } from '@/features/properties/detail/api'
import { financeKeys } from '../api'
import { expenseDeleteErrorKey, isExpenseGone } from '../errors'

/**
 * Delete drafts (DELETE /expenses/{id}, financial:delete) after a confirmation.
 * The API has no bulk delete, so they go one at a time; those that fail stay in
 * the dialog, with why, to be retried or left. Whatever happens, every screen
 * that lists them asks again, so a row that changed meanwhile shows its state.
 */
export function useExpenseDelete(options: { onAllDeleted?: () => void } = {}) {
  const { t } = useI18n()
  const toast = useToast()
  const queryClient = useQueryClient()
  /** The drafts being asked about; empty when the dialog is closed. */
  const targets = shallowRef<ApiExpense[]>([])

  const mutation = useMutation({
    mutationFn: async (expenses: ApiExpense[]) => {
      const failed: ApiExpense[] = []
      let reason: unknown
      for (const expense of expenses) {
        try {
          await deleteExpense(expense.id)
        } catch (error) {
          if (isExpenseGone(error)) continue
          failed.push(expense)
          reason = error
        }
      }
      return { done: expenses.length - failed.length, failed, reason }
    },
    onSuccess: ({ done, failed }) => {
      targets.value = failed
      if (done > 0) toast.success(t('finance.list.delete.done', done))
      if (failed.length === 0) options.onAllDeleted?.()
    },
    onSettled: (_data, _error, expenses) => {
      const keys = new Map<string, readonly unknown[]>([['finance', financeKeys.all]])
      for (const { bearer_type, bearer_id, property_id } of expenses) {
        if (bearer_type === 'owner' && bearer_id) {
          keys.set(`owner:${bearer_id}`, ownerKeys.expenses(bearer_id))
        }
        if (property_id) {
          keys.set(`property:${property_id}`, propertyDetailKeys.expenses(property_id))
        }
      }
      for (const queryKey of keys.values()) void queryClient.invalidateQueries({ queryKey })
    },
  })

  function ask(expenses: ApiExpense[]) {
    mutation.reset()
    targets.value = expenses
  }
  function cancel() {
    targets.value = []
  }
  function confirm() {
    if (targets.value.length > 0 && !mutation.isPending.value) mutation.mutate(targets.value)
  }

  return {
    targets,
    ask,
    cancel,
    confirm,
    pending: computed(() => mutation.isPending.value),
    errorKey: computed(() =>
      mutation.data.value?.failed.length ? expenseDeleteErrorKey(mutation.data.value.reason) : null,
    ),
    failedCount: computed(() => mutation.data.value?.failed.length ?? 0),
  }
}
