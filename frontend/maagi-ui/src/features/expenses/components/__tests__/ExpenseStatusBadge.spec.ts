import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

// Stub i18n
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) => {
      if (params) return `${key}:${JSON.stringify(params)}`
      return key
    },
  }),
}))

import ExpenseStatusBadge from '../ExpenseStatusBadge.vue'
import type { ExpenseStatus } from '../../types/expense'

describe('ExpenseStatusBadge', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  const statuses: ExpenseStatus[] = [
    'draft', 'pending_approval', 'approved', 'rejected', 'paid', 'voided',
  ]

  it.each(statuses)('renders %s status without error', (status) => {
    const wrapper = mount(ExpenseStatusBadge, { props: { status } })
    expect(wrapper.find('span').exists()).toBe(true)
    expect(wrapper.find('span').attributes('role')).toBe('status')
  })

  it('has aria-label attribute', () => {
    const wrapper = mount(ExpenseStatusBadge, { props: { status: 'approved' } })
    expect(wrapper.find('span').attributes('aria-label')).toBeTruthy()
  })

  it('uses amber color class for pending_approval', () => {
    const wrapper = mount(ExpenseStatusBadge, { props: { status: 'pending_approval' } })
    expect(wrapper.find('span').classes().some(c => c.includes('amber'))).toBe(true)
  })

  it('uses green color class for approved', () => {
    const wrapper = mount(ExpenseStatusBadge, { props: { status: 'approved' } })
    expect(wrapper.find('span').classes().some(c => c.includes('green'))).toBe(true)
  })

  it('uses red color class for rejected', () => {
    const wrapper = mount(ExpenseStatusBadge, { props: { status: 'rejected' } })
    expect(wrapper.find('span').classes().some(c => c.includes('red'))).toBe(true)
  })

  it('uses blue color class for paid', () => {
    const wrapper = mount(ExpenseStatusBadge, { props: { status: 'paid' } })
    expect(wrapper.find('span').classes().some(c => c.includes('blue'))).toBe(true)
  })
})
