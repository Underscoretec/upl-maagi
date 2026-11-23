/**
 * Action-level flags for an expense.
 *
 * IMPORTANT: We intentionally DO NOT gate on permission slugs (`financial:*`,
 * `financial:create`, etc). Those slugs proved unreliable for the expense module
 * on the backend — the UI was hiding buttons the backend would actually have
 * allowed. The backend stays the authority via its middleware; any 403 is
 * surfaced through `apiClient` → `record403Permission` → toast/redirect.
 *
 * What we DO still gate on:
 *   - Expense lifecycle status (can't approve a draft, can't void a paid expense,
 *     etc.) because that's workflow correctness, not authorization.
 *
 * Role-based helpers below are retained only where they're used for *status-flow*
 * checks that the backend itself already enforces — never for visibility gates.
 */
import { computed, type Ref } from 'vue'
import type { Expense, ExpenseStatus } from '@/types/expense'

export function useExpensePermissions(expense?: Ref<Expense | null>) {
  const currentStatus = computed((): ExpenseStatus | null => expense?.value?.status ?? null)

  // All "can start this action" flags default to true. Backend enforces.
  const canCreate = computed(() => true)

  // Status-gated flags. Backend still does the real authz check.
  const canApprove = computed(() => currentStatus.value === 'pending_approval')
  const canReject = computed(() => currentStatus.value === 'pending_approval')
  const canMarkPaid = computed(() => currentStatus.value === 'approved')
  // Void is a reversal — backend only permits it from `approved` or `paid`
  // (see validExpenseTransitions in internal/modules/financial/domain/expense_status.go).
  // Draft and pending_approval expenses aren't in the ledger yet, so there's
  // nothing to reverse — those should be deleted or rejected instead.
  const canVoid = computed(() => {
    const voidable: ExpenseStatus[] = ['approved', 'paid']
    return currentStatus.value !== null && voidable.includes(currentStatus.value)
  })
  const canDelete = computed(() => currentStatus.value === 'draft')
  const canSubmit = computed(() => currentStatus.value === 'draft')
  const canEdit = computed(() => currentStatus.value === 'draft')

  // Retained for compat with callers that used these to show approval UI;
  // backend does the real authz — we just don't hide the button.
  const isApprover = computed(() => true)
  const isAgencyManager = computed(() => true)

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
