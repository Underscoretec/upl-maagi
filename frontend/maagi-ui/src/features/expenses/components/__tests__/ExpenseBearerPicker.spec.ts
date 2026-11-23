import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

import ExpenseBearerPicker from '../ExpenseBearerPicker.vue'
import type { ExpenseBearerType } from '../../types/expense'

describe('ExpenseBearerPicker', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders four bearer buttons', () => {
    const wrapper = mount(ExpenseBearerPicker, {
      props: { modelValue: null },
    })
    const buttons = wrapper.findAll('button[type="button"]')
    expect(buttons).toHaveLength(4)
  })

  it('emits update:modelValue when a bearer is selected', async () => {
    const wrapper = mount(ExpenseBearerPicker, {
      props: { modelValue: null },
    })
    const buttons = wrapper.findAll('button[type="button"]')
    await buttons[0].trigger('click')
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toBe('owner')
  })

  it('marks the active bearer with aria-pressed="true"', () => {
    const wrapper = mount(ExpenseBearerPicker, {
      props: { modelValue: 'agency' as ExpenseBearerType },
    })
    const pressedButtons = wrapper
      .findAll('button')
      .filter((b) => b.attributes('aria-pressed') === 'true')
    expect(pressedButtons).toHaveLength(1)
  })

  it('shows the slot when a bearer is selected', () => {
    const wrapper = mount(ExpenseBearerPicker, {
      props: { modelValue: 'owner' as ExpenseBearerType },
      slots: {
        default: '<span data-testid="slot-content">slot</span>',
      },
    })
    expect(wrapper.find('[data-testid="slot-content"]').exists()).toBe(true)
  })
})
