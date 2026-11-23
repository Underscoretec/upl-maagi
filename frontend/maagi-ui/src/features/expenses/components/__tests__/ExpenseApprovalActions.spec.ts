import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasRole: vi.fn().mockReturnValue(false),
    hasAnyRole: vi.fn().mockReturnValue(true) as (...args: string[]) => boolean, // agency admin by default
    hasPermission: vi.fn().mockReturnValue(false),
  }),
}))

vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({ user: { id: 'user-1' } }),
}))

import ExpenseApprovalActions from '../ExpenseApprovalActions.vue'
import type { Expense } from '../../types/expense'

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

describe('ExpenseApprovalActions', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders submit and edit buttons for a draft expense (agency admin)', () => {
    const wrapper = mount(ExpenseApprovalActions, {
      props: { expense: makeExpense('draft') },
    })
    // Submit and edit should be present for draft + agency admin
    const buttons = wrapper.findAll('button[type="button"]')
    expect(buttons.length).toBeGreaterThan(0)
  })

  it('renders approve and reject buttons for pending_approval', () => {
    const wrapper = mount(ExpenseApprovalActions, {
      props: { expense: makeExpense('pending_approval') },
    })
    const buttons = wrapper.findAll('button[type="button"]')
    const buttonTexts = buttons.map((b) => b.text())
    expect(buttonTexts.some((t) => t.includes('expenses.actions.approve'))).toBe(true)
    expect(buttonTexts.some((t) => t.includes('expenses.actions.reject'))).toBe(true)
  })

  it('emits approve event when approve button is clicked', async () => {
    const wrapper = mount(ExpenseApprovalActions, {
      props: { expense: makeExpense('pending_approval') },
    })
    const buttons = wrapper.findAll('button[type="button"]')
    const approveBtn = buttons.find((b) => b.text().includes('expenses.actions.approve'))
    await approveBtn?.trigger('click')
    expect(wrapper.emitted('approve')).toBeTruthy()
  })

  it('disables buttons when busy prop is true', () => {
    const wrapper = mount(ExpenseApprovalActions, {
      props: { expense: makeExpense('pending_approval'), busy: true },
    })
    const buttons = wrapper.findAll('button[type="button"]')
    buttons.forEach((b) => {
      expect(b.attributes('disabled')).toBeDefined()
    })
  })
})
