/**
 * Pinia store for the Expense module.
 *
 * Wraps `expenseApi` with reactive state, pagination, and optimistic updates.
 * Uses maagi-ui-final's auth store (`useAuthStore().safeCan`) for permission gates.
 */

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import i18next from 'i18next'
import { expenseApi } from '@/services/expenseApi'
import { friendlyApiError } from '@/utils/apiErrors'
import type {
  Expense,
  ExpenseFilter,
  ExpenseStatisticsResponse,
  CreateExpenseRequest,
  UpdateExpenseRequest,
  ExpenseStatus,
} from '@/types/expense'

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
  /**
   * The raw error object from the last failed API call. We keep it around so
   * views can re-translate it at render time via `friendlyApiError` — this
   * means the error banner stays in sync when the user switches language
   * after an error has already been captured.
   */
  const rawError = ref<unknown>(null)
  /**
   * Machine-readable backend error code (e.g. "insufficient_permissions",
   * "expense_not_found") for i18n translation in the view layer.
   */
  const errorCode = ref<string | null>(null)
  /**
   * Reactive marker bumped whenever the i18next language changes. The
   * computed `error` reads this so the banner re-translates when the user
   * flips locale after an error has already been captured.
   */
  const langVersion = ref(0)
  i18next.on('languageChanged', () => {
    langVersion.value++
  })
  /**
   * Translated error message. Derived from `rawError` + the active i18next
   * language, so it stays in sync when the locale changes.
   */
  const error = computed<string | null>(() => {
    void langVersion.value
    return rawError.value ? friendlyApiError(rawError.value) : null
  })

  function captureError(err: unknown, _fallbackMsg?: string) {
    const anyErr = err as {
      response?: { data?: { error?: string; code?: string; message?: string } }
      message?: string
    } | undefined
    const backendCode =
      anyErr?.response?.data?.code ?? anyErr?.response?.data?.error
    errorCode.value = backendCode ?? null
    rawError.value = err
  }

  function clearError() {
    rawError.value = null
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

  const totalPages = computed(() => Math.ceil(totalExpenses.value / pageSize.value))

  // ---------------------------------------------------------------------------
  // Actions
  // ---------------------------------------------------------------------------

  async function fetchList(filter?: ExpenseFilter, page?: number) {
    isLoading.value = true
    clearError()
    try {
      if (filter !== undefined) activeFilter.value = filter
      if (page !== undefined) currentPage.value = page

      const result = await expenseApi.listExpenses(
        activeFilter.value,
        currentPage.value,
        pageSize.value,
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
      currentExpense.value = await expenseApi.getExpense(id)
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
      const expense = await expenseApi.createExpense(payload)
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
      const updated = await expenseApi.updateExpense(id, payload)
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
      await expenseApi.deleteExpense(id)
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
    return performAction(id, () => expenseApi.submitExpense(id))
  }

  async function approve(id: string): Promise<Expense> {
    return performAction(id, () => expenseApi.approveExpense(id))
  }

  async function reject(id: string, reason: string): Promise<Expense> {
    return performAction(id, () => expenseApi.rejectExpense(id, reason))
  }

  async function markPaid(id: string, paidAt: string): Promise<Expense> {
    return performAction(id, () => expenseApi.markExpensePaid(id, paidAt))
  }

  async function voidExpense(id: string, reason: string): Promise<Expense> {
    return performAction(id, () => expenseApi.voidExpense(id, reason))
  }

  async function attachReceipt(id: string, fileId: string): Promise<Expense> {
    return performAction(id, () => expenseApi.attachReceipt(id, fileId))
  }

  async function removeReceipt(id: string, fileId: string): Promise<Expense> {
    return performAction(id, () => expenseApi.removeReceipt(id, fileId))
  }

  async function fetchStatistics() {
    try {
      statistics.value = await expenseApi.getStatistics()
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
