import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CreateLeaseStepper, { type StepperStep } from '../CreateLeaseStepper.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { leases: { createForm: { stepsLabel: 'Progress' } } } },
})

const steps: StepperStep[] = [
  { key: 'a', label: 'Parties & Property', state: 'done' },
  { key: 'b', label: 'Lease Terms', state: 'active' },
  { key: 'c', label: 'Financials & Formalities', state: 'upcoming' },
]

describe('CreateLeaseStepper', () => {
  const w = mount(CreateLeaseStepper, { props: { steps }, global: { plugins: [i18n] } })
  const items = w.findAll('[data-testid="step"]')

  it('completed = solid blue circle with a check', () => {
    expect(items[0].find('span.rounded-full').classes()).toEqual(expect.arrayContaining(['bg-blue-600', 'text-white']))
    expect(items[0].find('svg').exists()).toBe(true)
  })

  it('current = light-blue pill with a blue numbered circle and blue text', () => {
    expect(items[1].classes()).toEqual(expect.arrayContaining(['bg-blue-50', 'text-blue-700']))
    expect(items[1].attributes('aria-current')).toBe('step')
    expect(items[1].find('span.rounded-full').text()).toBe('2')
    expect(items[1].find('span.rounded-full').classes()).toContain('bg-blue-600')
  })

  it('pending = white circle, grey border, grey number and text', () => {
    const circle = items[2].find('span.rounded-full')
    expect(circle.classes()).toEqual(expect.arrayContaining(['bg-white', 'border-slate-300', 'text-slate-600']))
    expect(circle.text()).toBe('3')
    expect(items[2].classes()).toContain('text-slate-600')
  })

  it('renders a single (active locale) label per step', () => {
    expect(items.map((i) => i.text().replace(/^\d\s*/, ''))).toEqual(steps.map((s) => s.label))
  })
})
