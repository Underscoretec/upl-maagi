import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { expensesApiClient } from '../services/expenseApi'
import type {
  Expense,
  ExpenseFilter,
  ExpenseStatisticsResponse,
  CreateExpenseRequest,
  UpdateExpenseRequest,
  ExpenseStatus,
  MarkExpensePaidRequest,
} from '../types/expense'

export const useExpensesStore = defineStore('expenses', () => {
  // ---------------------------------------------------------------------------
  // State
  // ---------------------------------------------------------------------------
  const expenses = ref<Expense[]>([])
  const currentExpense = ref<Expense | null>(null)
  const statistics = ref<ExpenseStatisticsResponse | null>(null)

  const activeFilter = ref<ExpenseFilter>({})
  const currentPage = ref(1)
  const pageSize = ref(20)
  const totalExpenses = ref(0)
  const hasMore = ref(false)

  const isLoading = ref(false)
  const isSaving = ref(false)
  const error = ref<string | null>(null)
  // errorCode stores the backend-provided machine-readable code (e.g.
  // "insufficient_permissions", "expense_not_found") so the view layer can
  // translate it via i18n. `error` remains the raw human-readable fallback.
  const errorCode = ref<string | null>(null)

  /** Extract error code + message from an axios error or plain Error. */
  function captureError(err: unknown, fallbackMsg: string) {
    // Axios error shape: err.response.data = { error: <code>, message: <text> }
    const anyErr = err as { response?: { data?: { error?: string; message?: string } }; message?: string } | undefined
    const backendCode = anyErr?.response?.data?.error
    const backendMsg = anyErr?.response?.data?.message
    errorCode.value = backendCode ?? null
    error.value = backendMsg ?? (err instanceof Error ? err.message : fallbackMsg)
  }

  function clearError() {
    error.value = null
    errorCode.value = null
  }

  // ---------------------------------------------------------------------------
  // Getters
  // ---------------------------------------------------------------------------

  const filteredExpenses = computed(() => expenses.value)

  const totalByStatus = computed((): Record<ExpenseStatus, number> => {
    const counts: Record<string, number> = {}
    for (const exp of expenses.value) {
      counts[exp.status] = (counts[exp.status] ?? 0) + 1
    }
    return counts as Record<ExpenseStatus, number>
  })

  const totalPages = computed(() =>
    Math.ceil(totalExpenses.value / pageSize.value)
  )

  // ---------------------------------------------------------------------------
  // Actions
  // ---------------------------------------------------------------------------

  async function fetchList(filter?: ExpenseFilter, page?: number) {
    isLoading.value = true
    clearError()
    try {
      if (filter !== undefined) activeFilter.value = filter
      if (page !== undefined) currentPage.value = page

      const result = await expensesApiClient.listExpenses(
        activeFilter.value,
        currentPage.value,
        pageSize.value
      )
      expenses.value = result.expenses
      totalExpenses.value = result.total
      hasMore.value = result.has_more
    } catch (err: unknown) {
      captureError(err, 'Failed to load expenses')
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function fetchOne(id: string) {
    isLoading.value = true
    clearError()
    try {
      currentExpense.value = await expensesApiClient.getExpense(id)
    } catch (err: unknown) {
      captureError(err, 'Failed to load expense')
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function create(payload: CreateExpenseRequest): Promise<Expense> {
    isSaving.value = true
    clearError()
    try {
      const expense = await expensesApiClient.createExpense(payload)
      expenses.value.unshift(expense)
      totalExpenses.value += 1
      return expense
    } catch (err: unknown) {
      captureError(err, 'Failed to create expense')
      throw err
    } finally {
      isSaving.value = false
    }
  }

  async function update(id: string, payload: UpdateExpenseRequest): Promise<Expense> {
    isSaving.value = true
    clearError()
    try {
      const updated = await expensesApiClient.updateExpense(id, payload)
      replaceInList(updated)
      if (currentExpense.value?.id === id) currentExpense.value = updated
      return updated
    } catch (err: unknown) {
      captureError(err, 'Failed to update expense')
      throw err
    } finally {
      isSaving.value = false
    }
  }

  async function remove(id: string) {
    isSaving.value = true
    clearError()
    try {
      await expensesApiClient.deleteExpense(id)
      expenses.value = expenses.value.filter((e) => e.id !== id)
      totalExpenses.value = Math.max(0, totalExpenses.value - 1)
      if (currentExpense.value?.id === id) currentExpense.value = null
    } catch (err: unknown) {
      captureError(err, 'Failed to delete expense')
      throw err
    } finally {
      isSaving.value = false
    }
  }

  async function submit(id: string): Promise<Expense> {
    return performAction(id, () => expensesApiClient.submitExpense(id))
  }

  async function approve(id: string): Promise<Expense> {
    return performAction(id, () => expensesApiClient.approveExpense(id))
  }

  async function reject(id: string, reason: string): Promise<Expense> {
    return performAction(id, () => expensesApiClient.rejectExpense(id, reason))
  }

  async function markPaid(
    id: string,
    paidAt: string,
    details: Omit<MarkExpensePaidRequest, 'paid_at'> = {}
  ): Promise<Expense> {
    return performAction(id, () => expensesApiClient.markExpensePaid(id, paidAt, details))
  }

  async function voidExpense(id: string, reason: string): Promise<Expense> {
    return performAction(id, () => expensesApiClient.voidExpense(id, reason))
  }

  async function attachReceipt(id: string, fileId: string): Promise<Expense> {
    return performAction(id, () => expensesApiClient.attachReceipt(id, fileId))
  }

  async function removeReceipt(id: string, fileId: string): Promise<Expense> {
    return performAction(id, () => expensesApiClient.removeReceipt(id, fileId))
  }

  async function fetchStatistics() {
    try {
      statistics.value = await expensesApiClient.getStatistics()
    } catch (err: unknown) {
      console.error('Failed to fetch expense statistics:', err)
    }
  }

  // ---------------------------------------------------------------------------
  // Helpers
  // ---------------------------------------------------------------------------

  async function performAction(id: string, action: () => Promise<Expense>): Promise<Expense> {
    isSaving.value = true
    clearError()
    try {
      const updated = await action()
      replaceInList(updated)
      if (currentExpense.value?.id === id) currentExpense.value = updated
      return updated
    } catch (err: unknown) {
      captureError(err, 'Action failed')
      throw err
    } finally {
      isSaving.value = false
    }
  }

  function replaceInList(updated: Expense) {
    const idx = expenses.value.findIndex((e) => e.id === updated.id)
    if (idx !== -1) {
      expenses.value[idx] = updated
    }
  }

  // clearError is defined at the top of the store alongside captureError.

  function setPage(page: number) {
    currentPage.value = page
  }

  return {
    // State
    expenses,
    currentExpense,
    statistics,
    activeFilter,
    currentPage,
    pageSize,
    totalExpenses,
    hasMore,
    isLoading,
    isSaving,
    error,
    errorCode,
    // Getters
    filteredExpenses,
    totalByStatus,
    totalPages,
    // Actions
    fetchList,
    fetchOne,
    create,
    update,
    remove,
    submit,
    approve,
    reject,
    markPaid,
    voidExpense,
    attachReceipt,
    removeReceipt,
    fetchStatistics,
    clearError,
    setPage,
  }
})
