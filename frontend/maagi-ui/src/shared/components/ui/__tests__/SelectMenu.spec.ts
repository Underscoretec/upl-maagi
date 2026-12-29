import { describe, it, expect, afterEach } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import SelectMenu from '../SelectMenu.vue'

const options = [
  { value: '', label: 'Not specified' },
  { value: 'sarl', label: 'SARL', description: 'Société à responsabilité limitée' },
  { value: 'sci', label: 'SCI', description: 'Société civile immobilière', aliases: ['S.C.I'] },
  { value: 'gie', label: 'GIE', description: "Groupement d'intérêt économique", disabled: true },
  { value: 'other', label: 'Other' },
]

let wrapper: VueWrapper | undefined
afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
  document.body.innerHTML = ''
})

function mountMenu(props: Record<string, unknown> = {}, vp?: { top: number; bottom: number; innerHeight: number }) {
  if (vp) {
    Object.defineProperty(window, 'innerHeight', { value: vp.innerHeight, configurable: true })
  }
  wrapper = mount(SelectMenu, {
    props: { options, modelValue: '', placeholder: 'Choose', ...props },
    attrs: { 'data-testid': 'lf' },
    attachTo: document.body,
  })
  if (vp) {
    const trigger = wrapper.get('[data-testid="lf"]').element
    trigger.getBoundingClientRect = () =>
      ({ top: vp.top, bottom: vp.bottom, left: 10, right: 250, width: 240, height: vp.bottom - vp.top, x: 10, y: vp.top, toJSON: () => ({}) }) as DOMRect
  }
  return wrapper
}

const trigger = () => document.querySelector<HTMLElement>('[data-testid="lf"]')!
const menu = () => document.querySelector<HTMLElement>('[data-testid="lf-menu"]')
const key = async (el: Element, k: string) => {
  el.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }))
  await nextTick()
}

describe('SelectMenu', () => {
  it('shows the selected label and the ARIA listbox pattern', async () => {
    mountMenu({ modelValue: 'sci' })
    expect(trigger().textContent).toContain('SCI')
    expect(trigger().getAttribute('aria-haspopup')).toBe('listbox')
    expect(trigger().getAttribute('aria-expanded')).toBe('false')
    trigger().click()
    await nextTick()
    expect(trigger().getAttribute('aria-expanded')).toBe('true')
    const sel = document.querySelector('[data-testid="lf-option-sci"]')!
    expect(sel.getAttribute('role')).toBe('option')
    expect(sel.getAttribute('aria-selected')).toBe('true')
    expect(document.querySelector('[data-testid="lf-option-sarl"]')!.getAttribute('aria-selected')).toBe('false')
  })

  it('moves with the arrow keys, selects with Enter and skips disabled options', async () => {
    const w = mountMenu({ modelValue: 'sci' })
    trigger().click()
    await nextTick()
    await key(trigger(), 'ArrowDown') // gie is disabled -> other
    expect(trigger().getAttribute('aria-activedescendant')).toBe(document.querySelector('[data-testid="lf-option-other"]')!.id)
    await key(trigger(), 'Enter')
    expect(w.emitted('update:modelValue')).toEqual([['other']])
    expect(menu()).toBeNull()
  })

  it('opens with ArrowDown on the closed trigger and closes with Escape without selecting', async () => {
    const w = mountMenu()
    await key(trigger(), 'ArrowDown')
    expect(menu()).not.toBeNull()
    await key(trigger(), 'Escape')
    expect(menu()).toBeNull()
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  it('closes on Tab', async () => {
    mountMenu()
    trigger().click()
    await nextTick()
    await key(trigger(), 'Tab')
    expect(menu()).toBeNull()
  })

  it('jumps to an option by typing when there is no search', async () => {
    const w = mountMenu({ modelValue: '' })
    trigger().click()
    await nextTick()
    await key(trigger(), 's')
    await key(trigger(), 'c')
    await key(trigger(), 'Enter')
    expect(w.emitted('update:modelValue')).toEqual([['sci']])
  })

  it('does not select a disabled option by click', async () => {
    const w = mountMenu()
    trigger().click()
    await nextTick()
    ;(document.querySelector('[data-testid="lf-option-gie"]') as HTMLElement).click()
    expect(w.emitted('update:modelValue')).toBeUndefined()
    expect(menu()).not.toBeNull()
  })

  it('searches by label, description and alias, ignoring accents and case', async () => {
    mountMenu({ searchable: true })
    trigger().click()
    await nextTick()
    const input = document.querySelector<HTMLInputElement>('[data-testid="lf-search"]')!
    input.value = 'societe civile immobiliere'
    input.dispatchEvent(new Event('input'))
    await nextTick()
    expect([...document.querySelectorAll('[role="option"]')].map((o) => o.getAttribute('data-testid'))).toEqual(['lf-option-sci'])
    input.value = 's.c.i'
    input.dispatchEvent(new Event('input'))
    await nextTick()
    expect(document.querySelectorAll('[role="option"]').length).toBe(1)
    input.value = 'zzz'
    input.dispatchEvent(new Event('input'))
    await nextTick()
    expect(document.querySelectorAll('[role="option"]').length).toBe(0)
  })

  it('selects the first match with Enter from the search box', async () => {
    const w = mountMenu({ searchable: true })
    trigger().click()
    await nextTick()
    const input = document.querySelector<HTMLInputElement>('[data-testid="lf-search"]')!
    input.value = 'limitee'
    input.dispatchEvent(new Event('input'))
    await nextTick()
    await key(input, 'Enter')
    expect(w.emitted('update:modelValue')).toEqual([['sarl']])
  })

  it('shows a Not specified option as selected for an empty value', async () => {
    mountMenu({ modelValue: null })
    expect(trigger().textContent).toContain('Not specified')
  })

  it('opens below when there is room and flips above when not', async () => {
    mountMenu({}, { top: 100, bottom: 142, innerHeight: 900 })
    trigger().click()
    await nextTick()
    await nextTick()
    expect(menu()!.getAttribute('data-placement')).toBe('below')
    wrapper!.unmount()
    document.body.innerHTML = ''
    mountMenu({}, { top: 700, bottom: 742, innerHeight: 800 })
    trigger().click()
    await nextTick()
    await nextTick()
    expect(menu()!.getAttribute('data-placement')).toBe('above')
  })

  it('does not open when disabled', async () => {
    mountMenu({ disabled: true })
    trigger().click()
    await nextTick()
    expect(menu()).toBeNull()
  })
})
