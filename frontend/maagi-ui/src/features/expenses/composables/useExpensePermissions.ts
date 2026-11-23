/**
 * Derives action-level permission flags for an expense from the current user role.
 *
 * Role matrix (from proposal §9.5):
 *  agency_admin / agency_manager → canCreate, canApprove, canMarkPaid, canVoid, canDelete
 *  property_manager              → canCreate; canApprove own bearer=agency; canMarkPaid approved
 *  financial_manager             → canApprove, canMarkPaid, canVoid
 *  owner                         → read-only; canCreate bearer=owner expenses (owner portal)
 *  vendor / renter               → read-only on their own records
 */
import { computed, type Ref } from 'vue'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useUserContext } from '@/composables/useUserContext'
import type { Expense, ExpenseStatus } from '../types/expense'

export function useExpensePermissions(expense?: Ref<Expense | null>) {
  const { hasPermission, hasRole, hasAnyRole } = useRolePermissions()
  useUserContext() // loaded for side effects / future use

  const isAgencyAdmin = computed(() =>
    hasAnyRole('agency_administrator', 'platform_administrator', 'agency_admin')
  )
  const isAgencyOwner = computed(() =>
    hasRole('agency_owner') || isAgencyAdmin.value
  )
  const isAgencyManager = computed(() =>
    hasRole('agency_manager') || isAgencyAdmin.value || isAgencyOwner.value
  )
  const isFinancialManager = computed(() => hasRole('finance_manager'))
  const isPropertyManager = computed(() => hasRole('property_manager'))

  const isApprover = computed(
    () => isAgencyManager.value || isFinancialManager.value
  )

  const currentStatus = computed((): ExpenseStatus | null =>
    expense?.value?.status ?? null
  )

  /** Can the current user record a new expense? */
  const canCreate = computed(
    () =>
      isAgencyManager.value ||
      isPropertyManager.value ||
      isFinancialManager.value ||
      hasPermission('expenses', 'write')
  )

  /** Can the current user approve the given expense? */
  const canApprove = computed(() => {
    if (!isApprover.value) return false
    return currentStatus.value === 'pending_approval'
  })

  /** Can the current user mark the expense paid? */
  const canMarkPaid = computed(() => {
    if (!isApprover.value && !isAgencyManager.value) return false
    return currentStatus.value === 'approved'
  })

  /** Can the current user void the expense? */
  const canVoid = computed(() => {
    if (!isAgencyManager.value) return false
    const voidable: ExpenseStatus[] = ['draft', 'pending_approval', 'approved']
    return currentStatus.value !== null && voidable.includes(currentStatus.value)
  })

  /** Can the current user delete the expense (only drafts)? */
  const canDelete = computed(() => {
    if (!isAgencyManager.value) return false
    return currentStatus.value === 'draft'
  })

  /** Can the current user submit for approval? */
  const canSubmit = computed(() => {
    if (!canCreate.value) return false
    return currentStatus.value === 'draft'
  })

  /** Can the current user edit the expense? */
  const canEdit = computed(() => {
    if (!canCreate.value) return false
    return currentStatus.value === 'draft'
  })

  /** Can the current user reject the expense? */
  const canReject = computed(() => {
    if (!isApprover.value) return false
    return currentStatus.value === 'pending_approval'
  })

  return {
    canCreate,
    canApprove,
    canMarkPaid,
    canVoid,
    canDelete,
    canSubmit,
    canEdit,
    canReject,
    isApprover,
    isAgencyManager,
  }
}
