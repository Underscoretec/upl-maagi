import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'

import DatePicker from '@/components/DatePicker.vue'
import { i18n } from '@/i18n'

async function openPicker(props: Record<string, unknown>) {
  const wrapper = mount(DatePicker, {
    props,
    global: { plugins: [i18n] },
    attachTo: document.body,
  })
  await wrapper.get('button').trigger('click')
  await flushPromises()
  const select = (label: string) =>
    document.querySelector<HTMLSelectElement>(`select[aria-label="${label}"]`)!
  return { wrapper, month: select('Month'), year: select('Year') }
}
const years = (select: HTMLSelectElement) => [...select.options].map((o) => Number(o.value))

afterEach(() => {
  document.body.innerHTML = ''
})

describe('date picker', () => {
  it('offers month and year lists that open on the chosen day', async () => {
    const { month, year } = await openPicker({ modelValue: '2026-12-25' })
    expect(month.value).toBe('12')
    expect(year.value).toBe('2026')
  })

  it('jumps to another year', async () => {
    const { year } = await openPicker({ modelValue: '2026-12-25' })
    year.value = '2031'
    year.dispatchEvent(new Event('change'))
    await flushPromises()
    expect(year.value).toBe('2031')
    expect(document.querySelector('[data-value="2031-12-25"]')).not.toBeNull()
  })

  it('lists every year the limits touch', async () => {
    const { year } = await openPicker({
      modelValue: '2026-12-29',
      min: '2026-12-28',
      max: '2027-01-31',
    })
    expect(years(year)).toEqual([2026, 2027])
  })
})
