import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

import ExpenseCategoryPicker from '../ExpenseCategoryPicker.vue'

describe('ExpenseCategoryPicker', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders a select element', () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    expect(wrapper.find('select').exists()).toBe(true)
  })

  it('renders all 3 optgroups', () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    const groups = wrapper.findAll('optgroup')
    expect(groups).toHaveLength(3)
  })

  it('emits update:modelValue when a category is selected', async () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    const select = wrapper.find('select')
    await select.setValue('maintenance')
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toBe('maintenance')
  })

  it('emits update:defaultBearer for maintenance category', async () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    const select = wrapper.find('select')
    await select.setValue('maintenance')
    const emitted = wrapper.emitted('update:defaultBearer')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toBe('owner')
  })

  it('emits agency as defaultBearer for marketing category', async () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    const select = wrapper.find('select')
    await select.setValue('marketing')
    const emitted = wrapper.emitted('update:defaultBearer')
    expect(emitted![0][0]).toBe('agency')
  })

  it('emits renter as defaultBearer for renter_damage category', async () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    const select = wrapper.find('select')
    await select.setValue('renter_damage')
    const emitted = wrapper.emitted('update:defaultBearer')
    expect(emitted![0][0]).toBe('renter')
  })

  it('has an associated label', () => {
    const wrapper = mount(ExpenseCategoryPicker, {
      props: { modelValue: null },
    })
    const label = wrapper.find('label')
    const select = wrapper.find('select')
    expect(label.attributes('for')).toBe(select.attributes('id'))
  })
})
