import { describe, it, expect } from 'vitest'
import { ref } from 'vue'
import { useExpenseTotals } from '../useExpenseTotals'
import type { Expense } from '../../types/expense'

function makeExpense(amount: number, status: Expense['status'], bearer: Expense['bearer_type'] = 'agency'): Expense {
  return {
    id: `exp-${Math.random()}`,
    tenant_id: 'tenant-1',
    category: 'maintenance',
    subcategory: '',
    description: 'Test',
    reference: '',
    amount: { amount: amount * 100, amount_major: amount, currency: 'XOF' },
    total_amount: { amount: amount * 100, amount_major: amount, currency: 'XOF' },
    bearer_type: bearer,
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

describe('useExpenseTotals', () => {
  it('computes grandTotal correctly', () => {
    const expenses = ref([
      makeExpense(100, 'draft'),
      makeExpense(250, 'approved'),
      makeExpense(50, 'paid'),
    ])
    const { grandTotal } = useExpenseTotals(expenses)
    expect(grandTotal.value).toBe(400)
  })

  it('computes totalByBearer correctly', () => {
    const expenses = ref([
      makeExpense(100, 'draft', 'owner'),
      makeExpense(200, 'approved', 'agency'),
      makeExpense(50, 'paid', 'owner'),
    ])
    const { totalByBearer } = useExpenseTotals(expenses)
    expect(totalByBearer.value['owner']).toBe(150)
    expect(totalByBearer.value['agency']).toBe(200)
  })

  it('computes pendingTotal for pending_approval expenses', () => {
    const expenses = ref([
      makeExpense(100, 'pending_approval'),
      makeExpense(200, 'approved'),
      makeExpense(75, 'pending_approval'),
    ])
    const { pendingTotal } = useExpenseTotals(expenses)
    expect(pendingTotal.value).toBe(175)
  })

  it('returns 0 grandTotal for empty list', () => {
    const expenses = ref<Expense[]>([])
    const { grandTotal } = useExpenseTotals(expenses)
    expect(grandTotal.value).toBe(0)
  })

  it('counts expenses by status', () => {
    const expenses = ref([
      makeExpense(100, 'draft'),
      makeExpense(100, 'draft'),
      makeExpense(100, 'approved'),
    ])
    const { countByStatus } = useExpenseTotals(expenses)
    expect(countByStatus.value['draft']).toBe(2)
    expect(countByStatus.value['approved']).toBe(1)
  })
})
