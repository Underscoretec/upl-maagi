import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))
vi.mock('@/services/customizationsApi', () => ({
  customizationsApi: {
    getUISchema: vi.fn(async (name: string) => {
      if (name === 'party_name_prefixes') {
        return { empty: false, fields: [{ key: 'prefix', options: [{ value: 'succession', translations: { en: 'SUCCESSION' }, aliases: ['SUCCESSION'] }] }] }
      }
      return { empty: false, fields: [{ key: 'legal_form', options: [{ value: 'sarl', translations: { en: 'SARL', fr: 'SARL' } }] }] }
    }),
  },
}))

import OwnerIdentity from '../OwnerIdentity.vue'
import { resetOwnerIdentityPacksCache } from '@/composables/useOwnerIdentityPacks'

const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: { ownerDirectory: { row: { copied: 'Copied', copyReference: 'Copy reference {reference}', openQuickView: 'Open details of {name}' } }, common: { copiedToClipboard: 'Copied to clipboard' } } } })
const mountIt = async (owner: Record<string, unknown>, props: Record<string, unknown> = {}) => {
  const w = mount(OwnerIdentity, { props: { owner: owner as never, ...props }, global: { plugins: [i18n] } })
  await flushPromises()
  return w
}

beforeEach(() => resetOwnerIdentityPacksCache())

describe('OwnerIdentity', () => {
  it('shows the display name, initials and reference from the pack rules', async () => {
    const w = await mountIt({ id: 'x1', company_name: 'SUCCESSION Kouadio Jean', owner_code: 'P-0134' })
    expect(w.get('[data-testid="owner-name"]').text()).toBe('SUCCESSION Kouadio Jean')
    expect(w.get('[data-testid="owner-avatar"]').text()).toBe('KJ')
    expect(w.get('[data-testid="owner-reference"]').text()).toBe('P-0134')
  })

  it('skips legal forms for initials but keeps them in the name; uses the camelCase store shape too', async () => {
    const w = await mountIt({ id: 'x2', companyName: 'SARL Ivoire Immobilier', ownerCode: 'P-1' })
    expect(w.get('[data-testid="owner-name"]').text()).toBe('SARL Ivoire Immobilier')
    expect(w.get('[data-testid="owner-avatar"]').text()).toBe('II')
  })

  it('prefers the curated display name and shows a type icon when no letters remain', async () => {
    expect((await mountIt({ id: 'x3', company_name: 'Whatever', display_name: 'Famille Koné' })).get('[data-testid="owner-name"]').text()).toBe('Famille Koné')
    const w = await mountIt({ id: 'x4', company_name: 'SARL', owner_type: 'company' })
    expect(w.get('[data-testid="owner-avatar"]').text()).toBe('')
    expect(w.find('[data-testid="owner-avatar"] svg').exists()).toBe(true)
  })

  it('gives the same owner the same colour everywhere and can hide the reference or become a button', async () => {
    const a = await mountIt({ id: 'same', company_name: 'A B' })
    const b = await mountIt({ id: 'same', company_name: 'A B' }, { size: 'sm' })
    expect(a.get('[data-testid="owner-avatar"]').attributes('style')).toBe(b.get('[data-testid="owner-avatar"]').attributes('style'))
    const c = await mountIt({ id: 'y', company_name: 'Alpha', owner_code: 'P-9' }, { showReference: false, clickable: true })
    expect(c.find('[data-testid="owner-reference"]').exists()).toBe(false)
    await c.get('button[data-testid="owner-name"]').trigger('click')
    expect(c.emitted('select')).toHaveLength(1)
  })

  it('copies the reference without triggering the row, with a Copied tooltip', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    const parentClick = vi.fn()
    const w = mount({ components: { OwnerIdentity }, template: '<div @click="c"><OwnerIdentity :owner="o" /></div>', data: () => ({ o: { id: 'k', company_name: 'Alpha', owner_code: 'P-77' } }), methods: { c: parentClick } }, { global: { plugins: [i18n] } })
    await flushPromises()
    const btn = w.get('button[data-testid="owner-reference"]')
    expect(btn.attributes('aria-label')).toContain('P-77')
    await btn.trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenCalledWith('P-77')
    expect(parentClick).not.toHaveBeenCalled()
    expect(btn.attributes('title')).toBe('Copied')
  })
})
