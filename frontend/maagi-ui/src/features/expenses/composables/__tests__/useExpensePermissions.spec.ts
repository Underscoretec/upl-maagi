import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import type { Expense } from '../../types/expense'

// Build a minimal mock expense
function makeExpense(status: Expense['status']): Expense {
  return {
    id: 'exp-1',
    tenant_id: 'tenant-1',
    category: 'maintenance',
    subcategory: '',
    description: 'Test',
    reference: '',
    amount: { amount: 50000, amount_major: 500, currency: 'XOF' },
    total_amount: { amount: 50000, amount_major: 500, currency: 'XOF' },
    bearer_type: 'owner',
    source_type: 'manual',
    status,
    incurred_date: '2026-04-01',
    receipts: [],
    created_at: '2026-04-01T00:00:00Z',
    updated_at: '2026-04-01T00:00:00Z',
    created_by: 'user-1',
    version: 1,
  }
}

// --- Mock composables ---
const mockHasRole = vi.fn().mockReturnValue(false)
const mockHasAnyRole = vi.fn().mockReturnValue(false)
const mockHasPermission = vi.fn().mockReturnValue(false)

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasRole: mockHasRole,
    hasAnyRole: mockHasAnyRole,
    hasPermission: mockHasPermission,
  }),
}))

vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({ user: { id: 'user-1' } }),
}))

import { useExpensePermissions } from '../useExpensePermissions'

describe('useExpensePermissions', () => {
  beforeEach(() => {
    mockHasRole.mockReturnValue(false)
    mockHasAnyRole.mockReturnValue(false)
    mockHasPermission.mockReturnValue(false)
  })

  it('grants no permissions to a renter role on a draft', () => {
    const expense = ref<Expense | null>(makeExpense('draft'))
    const p = useExpensePermissions(expense)
    expect(p.canApprove.value).toBe(false)
    expect(p.canMarkPaid.value).toBe(false)
    expect(p.canVoid.value).toBe(false)
  })

  it('grants canCreate to agency_manager', () => {
    // hasAnyRole is variadic: hasAnyRole('agency_administrator', 'platform_administrator')
    mockHasAnyRole.mockImplementation((...roles: string[]) =>
      roles.includes('agency_administrator')
    )
    const p = useExpensePermissions()
    expect(p.canCreate.value).toBe(true)
  })

  it('allows approve when user is approver and status is pending_approval', () => {
    mockHasAnyRole.mockImplementation((...roles: string[]) =>
      roles.includes('agency_administrator')
    )
    const expense = ref<Expense | null>(makeExpense('pending_approval'))
    const p = useExpensePermissions(expense)
    expect(p.canApprove.value).toBe(true)
  })

  it('does NOT allow approve when status is draft', () => {
    mockHasAnyRole.mockImplementation((...roles: string[]) =>
      roles.includes('agency_administrator')
    )
    const expense = ref<Expense | null>(makeExpense('draft'))
    const p = useExpensePermissions(expense)
    expect(p.canApprove.value).toBe(false)
  })

  it('allows markPaid when status is approved and user is agency manager', () => {
    mockHasAnyRole.mockImplementation((...roles: string[]) =>
      roles.includes('agency_administrator')
    )
    const expense = ref<Expense | null>(makeExpense('approved'))
    const p = useExpensePermissions(expense)
    expect(p.canMarkPaid.value).toBe(true)
  })
})
