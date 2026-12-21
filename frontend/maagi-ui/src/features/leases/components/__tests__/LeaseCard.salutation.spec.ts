import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import LeaseCard from '../LeaseCard.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  missingWarn: false,
  fallbackWarn: false,
  messages: { en: { salutation: { short: { mrs: 'Mrs', mr: 'Mr' } } } },
})

function mountCard(lease: Record<string, unknown>) {
  return mount(LeaseCard, {
    props: { lease: { id: 'l1', status: 'active', leaseNumber: 'L-1', ...lease } as never, showActions: false },
    global: { plugins: [i18n], stubs: { RouterLink: true, 'router-link': true } },
  })
}

describe('LeaseCard renter name', () => {
  it('shows a person with their title', () => {
    const w = mountCard({ renterName: 'Awa Diop', renterSalutation: 'mrs' })
    expect(w.text()).toContain('Awa Diop')
    expect(w.text()).toContain('Mrs Awa Diop')
  })

  it('shows a company by its name alone', () => {
    const w = mountCard({ renterName: 'Acme SA' })
    expect(w.text()).toContain('Acme SA')
    expect(w.text()).not.toMatch(/(Mr|Mrs|M\.|Mme)\s+Acme SA/)
  })
})
