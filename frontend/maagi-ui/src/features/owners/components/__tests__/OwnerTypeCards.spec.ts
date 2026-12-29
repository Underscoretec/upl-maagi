import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import OwnerTypeCards from '../create/OwnerTypeCards.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))

const options = [
  ['individual', 'Private individual'],
  ['individual_enterprise', 'Sole proprietorship'],
  ['company', 'Company'],
  ['nonprofit', 'Association / NGO'],
  ['public_body', 'Public institution'],
  ['succession', 'Succession / Estate'],
].map(([value, label]) => ({ value, label }))

const mountCards = (modelValue = 'individual', opts = options) =>
  mount(OwnerTypeCards, { props: { modelValue, options: opts }, attachTo: document.body })

describe('OwnerTypeCards', () => {
  it('shows the three platform cards and a More types card', () => {
    const w = mountCards()
    expect(w.find('[data-testid="owner-type-card-individual"]').exists()).toBe(true)
    expect(w.find('[data-testid="owner-type-card-company"]').exists()).toBe(true)
    expect(w.get('[data-testid="owner-type-more-label"]').text()).toBe('owner.create.wizard.type.moreTypes')
    w.unmount()
  })

  it('selects a card', async () => {
    const w = mountCards()
    await w.get('[data-testid="owner-type-card-company"]').trigger('click')
    expect(w.emitted('select')?.[0]).toEqual(['company'])
    w.unmount()
  })

  it('opens the menu with the other categories, and shows the choice on the fourth card', async () => {
    const w = mountCards()
    await w.get('[data-testid="owner-type-more"]').trigger('click')
    const items = w.findAll('[data-testid^="owner-type-menu-item-"]').map((i) => i.attributes('data-testid'))
    expect(items).toEqual([
      'owner-type-menu-item-nonprofit',
      'owner-type-menu-item-public_body',
      'owner-type-menu-item-succession',
    ])
    await w.get('[data-testid="owner-type-menu-item-succession"]').trigger('click')
    expect(w.emitted('select')?.[0]).toEqual(['succession'])
    expect(w.find('[data-testid="owner-type-menu"]').exists()).toBe(false)

    await w.setProps({ modelValue: 'succession' })
    expect(w.get('[data-testid="owner-type-more-label"]').text()).toBe('Succession / Estate')
    // The menu stays available to change the selection.
    await w.get('[data-testid="owner-type-more"]').trigger('click')
    expect(w.find('[data-testid="owner-type-menu"]').exists()).toBe(true)
    w.unmount()
  })

  it('closes the menu on Escape and on a click outside, without changing the selection', async () => {
    const w = mountCards()
    await w.get('[data-testid="owner-type-more"]').trigger('click')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await w.vm.$nextTick()
    expect(w.find('[data-testid="owner-type-menu"]').exists()).toBe(false)

    await w.get('[data-testid="owner-type-more"]').trigger('click')
    document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    await w.vm.$nextTick()
    expect(w.find('[data-testid="owner-type-menu"]').exists()).toBe(false)
    expect(w.emitted('select')).toBeUndefined()
    w.unmount()
  })

  it('hides the fourth card when the pack offers no other category', () => {
    const w = mountCards('individual', options.slice(0, 3))
    expect(w.find('[data-testid="owner-type-more"]').exists()).toBe(false)
    w.unmount()
  })
})
