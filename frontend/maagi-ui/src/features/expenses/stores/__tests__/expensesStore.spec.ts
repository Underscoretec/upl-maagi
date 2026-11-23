import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import type { Expense } from '../../types/expense'

// Helper to build a minimal Expense
function makeExpense(id: string, status: Expense['status'] = 'draft'): Expense {
  return {
    id,
    tenant_id: 'tenant-1',
    category: 'maintenance',
    subcategory: '',
    description: 'Test expense',
    reference: '',
    amount: { amount: 50000, amount_major: 500, currency: 'XOF' },
    total_amount: { amount: 50000, amount_major: 500, currency: 'XOF' },
    bearer_type: 'agency',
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

// Mock the API client so no real HTTP calls happen
vi.mock('../../services/expenseApi', () => {
  const expenses: Expense[] = [makeExpense('exp-1', 'draft'), makeExpense('exp-2', 'approved')]
  return {
    expensesApiClient: {
      listExpenses: vi.fn().mockResolvedValue({
        expenses,
        total: expenses.length,
        page: 1,
        limit: 20,
        has_more: false,
      }),
      getExpense: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(expenses.find((e) => e.id === id) ?? expenses[0])
      ),
      createExpense: vi.fn().mockImplementation(() =>
        Promise.resolve(makeExpense('exp-new'))
      ),
      updateExpense: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id, 'approved'))
      ),
      deleteExpense: vi.fn().mockResolvedValue(undefined),
      submitExpense: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id, 'pending_approval'))
      ),
      approveExpense: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id, 'approved'))
      ),
      rejectExpense: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id, 'rejected'))
      ),
      markExpensePaid: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id, 'paid'))
      ),
      voidExpense: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id, 'voided'))
      ),
      attachReceipt: vi.fn().mockImplementation((id: string) =>
        Promise.resolve({ ...makeExpense(id), receipts: ['file-1'] })
      ),
      removeReceipt: vi.fn().mockImplementation((id: string) =>
        Promise.resolve(makeExpense(id))
      ),
      getStatistics: vi.fn().mockResolvedValue({ total_count: 2, count_by_status: { draft: 1, approved: 1 } }),
    },
  }
})

import { useExpensesStore } from '../expensesStore'

describe('useExpensesStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('fetchList populates expenses array', async () => {
    const store = useExpensesStore()
    await store.fetchList()
    expect(store.expenses).toHaveLength(2)
    expect(store.totalExpenses).toBe(2)
  })

  it('fetchOne sets currentExpense', async () => {
    const store = useExpensesStore()
    await store.fetchOne('exp-1')
    expect(store.currentExpense?.id).toBe('exp-1')
  })

  it('create prepends expense to list and increments total', async () => {
    const store = useExpensesStore()
    await store.fetchList()
    const before = store.expenses.length
    await store.create({
      category: 'maintenance',
      description: 'New',
      bearer_type: 'agency',
      amount: { amount: 100, currency: 'XOF' },
      incurred_date: '2026-04-10',
    })
    expect(store.expenses.length).toBe(before + 1)
    expect(store.expenses[0].id).toBe('exp-new')
  })

  it('remove deletes expense from list', async () => {
    const store = useExpensesStore()
    await store.fetchList()
    await store.remove('exp-1')
    expect(store.expenses.find((e) => e.id === 'exp-1')).toBeUndefined()
  })

  it('submit changes expense status to pending_approval', async () => {
    const store = useExpensesStore()
    await store.fetchList()
    const result = await store.submit('exp-1')
    expect(result.status).toBe('pending_approval')
  })

  it('approve changes expense status to approved', async () => {
    const store = useExpensesStore()
    await store.fetchList()
    const result = await store.approve('exp-1')
    expect(result.status).toBe('approved')
  })

  it('totalByStatus counts correctly after fetchList', async () => {
    const store = useExpensesStore()
    await store.fetchList()
    // Mock returns [draft, approved] — 1 draft + 1 approved
    const draftCount = store.expenses.filter((e) => e.status === 'draft').length
    const approvedCount = store.expenses.filter((e) => e.status === 'approved').length
    expect(store.totalByStatus['draft']).toBe(draftCount)
    expect(store.totalByStatus['approved']).toBe(approvedCount)
    expect(draftCount + approvedCount).toBe(store.expenses.length)
  })

  it('fetchStatistics populates statistics', async () => {
    const store = useExpensesStore()
    await store.fetchStatistics()
    expect(store.statistics?.total_count).toBe(2)
  })

  it('clearError resets the error field', async () => {
    const store = useExpensesStore()
    store.error = 'Something went wrong'
    store.clearError()
    expect(store.error).toBeNull()
  })
})
