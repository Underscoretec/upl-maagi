/**
 * Aggregation helpers for expense dashboard widgets.
 * Reads `amount_major` from MoneyResponseDTO — safe for XOF (exponent 0).
 */
import { computed, type Ref } from 'vue'
import type { Expense, ExpenseBearerType, ExpenseStatus } from '@/types/expense'

export function useExpenseTotals(expenses: Ref<Expense[]>) {
  /** Sum of amount_major across all expenses in the list. */
  const grandTotal = computed(() =>
    expenses.value.reduce((acc, e) => acc + (e.amount?.amount_major ?? 0), 0),
  )

  /** Totals keyed by bearer_type. */
  const totalByBearer = computed(() => {
    const map: Partial<Record<ExpenseBearerType, number>> = {}
    for (const exp of expenses.value) {
      map[exp.bearer_type] = (map[exp.bearer_type] ?? 0) + (exp.amount?.amount_major ?? 0)
    }
    return map
  })

  /** Totals keyed by status. */
  const totalByStatus = computed(() => {
    const map: Partial<Record<ExpenseStatus, number>> = {}
    for (const exp of expenses.value) {
      map[exp.status] = (map[exp.status] ?? 0) + (exp.amount?.amount_major ?? 0)
    }
    return map
  })

  /** Pending-approval total (used in dashboard badge). */
  const pendingTotal = computed(() => totalByStatus.value['pending_approval'] ?? 0)

  /** Count of expenses by status. */
  const countByStatus = computed(() => {
    const map: Partial<Record<ExpenseStatus, number>> = {}
    for (const exp of expenses.value) {
      map[exp.status] = (map[exp.status] ?? 0) + 1
    }
    return map
  })

  return {
    grandTotal,
    totalByBearer,
    totalByStatus,
    pendingTotal,
    countByStatus,
  }
}
