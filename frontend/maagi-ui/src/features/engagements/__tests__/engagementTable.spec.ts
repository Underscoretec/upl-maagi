import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/engagements.json'
import EngagementTable from '../components/EngagementTable.vue'
import type { Engagement } from '@/types/engagement'

vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))
const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, messages: { en: { engagements: en, salutation: { short: { mrs: 'Mrs' } } } } })

const row = (o: Partial<Engagement>) =>
  ({ id: 'x', reference: 'ENG-1', property_id: 'p', owner_id: 'o', engagement_type: 'rental', status: 'active', property_title: 'A very long property name that must be cut', ...o }) as Engagement

async function openMenu(status: Engagement['status']) {
  const w = mount(EngagementTable, { props: { engagements: [row({ status })] }, global: { plugins: [createPinia(), i18n] }, attachTo: document.body })
  await w.get('[data-testid="row-actions"]').trigger('click')
  await flushPromises()
  const items = Array.from(document.body.querySelectorAll('[role="menuitem"]')).map(b => b.textContent?.trim())
  return { w, items }
}

describe('EngagementTable row menu', () => {
  it('has one kebab per row, named after the reference, with only the actions valid for the status', async () => {
    const draft = await openMenu('draft')
    expect(draft.w.get('[data-testid="row-actions"]').attributes('aria-label')).toBe('Actions for ENG-1')
    expect(draft.items).toEqual(['View Details', 'Edit', 'Activate / schedule', 'Close', 'View Property', 'View Owner'])
    draft.w.unmount()
    const scheduled = await openMenu('scheduled')
    expect(scheduled.items).toContain('Cancel schedule')
    expect(scheduled.items).not.toContain('Pause')
    scheduled.w.unmount()
    const closed = await openMenu('closed')
    expect(closed.items).toEqual(['View Details', 'View Property', 'View Owner'])
    closed.w.unmount()
  })

  it('shows the full property name as a tooltip on the truncated cell', () => {
    const w = mount(EngagementTable, { props: { engagements: [row({})] }, global: { plugins: [createPinia(), i18n] } })
    const cell = w.get('div.truncate')
    expect(cell.attributes('title')).toBe('A very long property name that must be cut')
  })

  it('names the owner with their title when a person, by name alone when a company', () => {
    const person = mount(EngagementTable, { props: { engagements: [row({ owner_name: 'Affoue Kouame', owner_salutation: 'mrs' })] }, global: { plugins: [createPinia(), i18n] } })
    expect(person.text()).toContain('Mrs Affoue Kouame')
    const company = mount(EngagementTable, { props: { engagements: [row({ owner_name: 'SCI Konan' })] }, global: { plugins: [createPinia(), i18n] } })
    expect(company.text()).toContain('SCI Konan')
    expect(company.text()).not.toContain('Mrs SCI Konan')
  })
})
