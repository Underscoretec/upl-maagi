import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import enOwnerDirectory from '@/locales/enhanced/en/ownerDirectory.json'

vi.mock('@/services/customizationsApi', () => ({ customizationsApi: { getUISchema: vi.fn(async () => ({ empty: true, fields: [] })) } }))

import OwnerColumnsDrawer from '../directory/OwnerColumnsDrawer.vue'
import OwnerRowMenu from '../directory/OwnerRowMenu.vue'
import OwnerBulkBar from '../directory/OwnerBulkBar.vue'
import OwnerProfilePills from '../directory/OwnerProfilePills.vue'
import { defaultColumnPrefs } from '../../utils/ownerDirectory'

const i18n = createI18n({
  legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false,
  messages: { en: { ownerDirectory: enOwnerDirectory, common: { close: 'Close' } } },
})
const plugins = [i18n]
const body = (id: string) => document.body.querySelector(`[data-testid="${id}"]`) as HTMLElement | null

beforeEach(() => {
  document.body.innerHTML = ''
})

describe('OwnerColumnsDrawer', () => {
  it('moves and toggles columns in a draft and saves them; Owner and Actions are fixed', async () => {
    const w = mount(OwnerColumnsDrawer, { props: { open: true, prefs: defaultColumnPrefs(), hiddenByWidth: [] }, global: { plugins }, attachTo: document.body })
    await flushPromises()
    expect(document.body.textContent).toContain('Fixed')
    body('column-toggle-email')!.click()
    body('column-up-email')!.click()
    await flushPromises()
    body('columns-save')!.click()
    await flushPromises()
    const saved = w.emitted('save')![0][0] as { order: string[]; visible: string[] }
    expect(saved.visible).toContain('email')
    expect(saved.order.indexOf('email')).toBe(3) // moved up one place from fifth
    expect(saved.order).not.toContain('owner')
    expect(saved.order).not.toContain('actions')
  })

  it('Restore defaults stages the original layout, and nothing is saved without Save', async () => {
    const prefs = { order: ['status', 'type', 'contact', 'properties', 'email', 'engagements', 'taxProfile', 'payoutStatus', 'created'] as never, visible: ['status', 'email'] as never }
    const w = mount(OwnerColumnsDrawer, { props: { open: true, prefs, hiddenByWidth: [] }, global: { plugins }, attachTo: document.body })
    await flushPromises()
    body('columns-restore')!.click()
    await flushPromises()
    expect(w.emitted('save')).toBeUndefined()
    body('columns-save')!.click()
    await flushPromises()
    expect(w.emitted('save')![0][0]).toEqual(defaultColumnPrefs())
  })

  it('says which columns are kept for wider screens', async () => {
    mount(OwnerColumnsDrawer, { props: { open: true, prefs: { ...defaultColumnPrefs(), visible: ['email'] }, hiddenByWidth: ['email'] }, global: { plugins }, attachTo: document.body })
    await flushPromises()
    expect(body('column-row-engagements')!.textContent).not.toContain('dash')
    expect(body('column-row-email')!.textContent).toContain('Kept for wider screens')
  })
})

describe('OwnerRowMenu', () => {
  const mountMenu = (can = { edit: true, addProperty: true, createEngagement: true }, active = true) =>
    mount(OwnerRowMenu, {
      props: { ownerId: 'o1', name: 'Serifou', reference: 'P-135', categoryLabel: 'Joint ownership', active, can },
      global: { plugins },
      attachTo: document.body,
    })

  it('has an accessible name with the owner and ID, shows both in the menu and lists every action', async () => {
    const w = mountMenu()
    const trigger = w.get('[data-testid="row-menu-o1"]')
    expect(trigger.attributes('aria-label')).toBe('Actions for Serifou (P-135)')
    await trigger.trigger('click')
    await flushPromises()
    const menu = body('owner-row-menu')!
    expect(menu.textContent).toContain('Serifou')
    expect(menu.textContent).toContain('Joint ownership / P-135')
    const actions = Array.from(menu.querySelectorAll('[role="menuitem"]')).map((e) => e.textContent!.trim())
    expect(actions).toEqual([
      'View owner details', 'Edit owner', 'Add property', 'Create engagement', 'View statements',
      'Manage payout accounts', 'Manage representatives', 'Deactivate owner',
    ])
  })

  it('omits what the user may not do and offers Activate for an inactive owner', async () => {
    const w = mountMenu({ edit: false, addProperty: false, createEngagement: false })
    await w.get('[data-testid="row-menu-o1"]').trigger('click')
    await flushPromises()
    const actions = Array.from(body('owner-row-menu')!.querySelectorAll('[role="menuitem"]')).map((e) => e.textContent!.trim())
    expect(actions).toEqual(['View owner details', 'View statements', 'Manage payout accounts', 'Manage representatives'])
    w.unmount()
    document.body.innerHTML = ''
    const inactive = mountMenu(undefined, false)
    await inactive.get('[data-testid="row-menu-o1"]').trigger('click')
    await flushPromises()
    expect(body('row-action-activate')).not.toBeNull()
    expect(body('row-action-deactivate')).toBeNull()
  })

  it('Escape closes and returns focus to the trigger; choosing emits the action', async () => {
    const w = mountMenu()
    const trigger = w.get('[data-testid="row-menu-o1"]')
    await trigger.trigger('click')
    await flushPromises()
    expect(document.activeElement).toBe(body('row-action-view'))
    body('owner-row-menu')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(body('owner-row-menu')).toBeNull()
    expect(document.activeElement).toBe(trigger.element)
    await trigger.trigger('click')
    await flushPromises()
    body('row-action-statements')!.click()
    expect(w.emitted('action')![0]).toEqual(['statements'])
  })
})

describe('OwnerBulkBar', () => {
  it('shows the count and the actions the selection allows', () => {
    const w = mount(OwnerBulkBar, { props: { count: 2, canEdit: true, canActivate: false, canDeactivate: true }, global: { plugins, stubs: { RouterLink: RouterLinkStub } } })
    expect(w.get('[data-testid="bulk-selected"]').text()).toBe('2 selected')
    expect(['export', 'assign-contact', 'add-to-group', 'deactivate', 'clear'].every((a) => w.find(`[data-testid="bulk-${a}"]`).exists())).toBe(true)
    expect(w.find('[data-testid="bulk-activate"]').exists()).toBe(false)
  })

  it('offers only Export and Clear without edit rights', () => {
    const w = mount(OwnerBulkBar, { props: { count: 1, canEdit: false, canActivate: true, canDeactivate: true }, global: { plugins } })
    expect(w.findAll('button').map((b) => b.attributes('data-testid'))).toEqual(['bulk-export', 'bulk-clear'])
  })
})

describe('DsDialog (owner dialogs)', () => {
  it('traps Tab inside the drawer, closes on Escape and hands focus back to the opener', async () => {
    const { defineComponent, ref: vref } = await import('vue')
    const OwnerDrawerShell = (await import('@/shared/components/ds/DsDialog.vue')).default
    const Host = defineComponent({
      components: { OwnerDrawerShell },
      setup() {
        const open = vref(false)
        return { open }
      },
      template: `<div><button data-testid="opener" @click="open = true">open</button>
        <OwnerDrawerShell :open="open" title="T" close-label="Close" @close="open = false"><input data-testid="first" /><input data-testid="last" /></OwnerDrawerShell></div>`,
    })
    const w = mount(Host, { global: { plugins }, attachTo: document.body })
    const opener = w.get('[data-testid="opener"]').element as HTMLElement
    opener.focus()
    await w.get('[data-testid="opener"]').trigger('click')
    await flushPromises()
    const dialog = document.body.querySelector('[role="dialog"]') as HTMLElement
    expect(dialog.getAttribute('aria-modal')).toBe('true')
    expect(document.activeElement).toBe(body('first')) // starts on the first control of the body
    ;(body('last') as HTMLElement).focus()
    dialog.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    expect(document.activeElement).toBe(body('ds-dialog-close')) // wraps from the last control to the first
    dialog.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(opener)
  })
})

describe('OwnerProfilePills', () => {
  const pills = (kind: 'engagements' | 'tax' | 'payout', owner: Record<string, unknown>) =>
    mount(OwnerProfilePills, { props: { kind, owner: { id: 'x', ...owner } as never }, global: { plugins } })

  it('shows one pill per engagement type, or a muted None', () => {
    expect(pills('engagements', { engagement_types: ['sales', 'rental'] }).findAll('[data-tone]').map((e) => e.text())).toEqual(['Rental', 'Sales'])
    expect(pills('engagements', {}).get('[data-testid="engagement-none"]').text()).toBe('None')
  })

  it('shows the tax profile and payout account states with their tones', () => {
    expect(pills('tax', { tax_profile_state: 'complete' }).get('[data-testid="tax-profile-pill"]').attributes('data-tone')).toBe('success')
    expect(pills('tax', { tax_profile_state: 'incomplete' }).get('[data-testid="tax-profile-pill"]').attributes('data-tone')).toBe('warning')
    expect(pills('tax', {}).get('[data-testid="tax-profile-pill"]').text()).toBe('Missing')
    expect(pills('payout', { has_payout_account: true }).get('[data-testid="payout-pill"]').text()).toBe('Configured')
    expect(pills('payout', { has_payout_account: false }).get('[data-testid="payout-pill"]').attributes('data-tone')).toBe('neutral')
  })
})
