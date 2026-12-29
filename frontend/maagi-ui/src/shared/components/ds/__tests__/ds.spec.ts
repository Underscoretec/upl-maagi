import { describe, it, expect, afterEach } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { h, nextTick, ref } from 'vue'
import {
  DsButton, DsIconButton, DsBadge, DsPill, DsCard, DsKpiTile, DsPageHeader, DsDrawer, DsDialog,
  DsField, DsInput, DsEmptyState, DsTabs, DsProgressBar, DsAlert, DS_CATEGORY_TONES,
} from '..'

let wrappers: VueWrapper[] = []
const track = <T extends VueWrapper>(w: T) => { wrappers.push(w); return w }
afterEach(() => { wrappers.forEach((w) => w.unmount()); wrappers = []; document.body.innerHTML = '' })

describe('DsButton', () => {
  it('renders variants and sizes', () => {
    const p = mount(DsButton, { slots: { default: 'Save' } })
    expect(p.classes()).toContain('bg-primary-600')
    expect(p.classes()).toContain('h-control')
    const g = mount(DsButton, { props: { variant: 'ghost', size: 'sm' } })
    expect(g.classes()).toContain('bg-transparent')
    expect(g.classes()).toContain('h-control-sm')
    expect(mount(DsButton, { props: { variant: 'danger' } }).classes()).toContain('bg-danger-600')
    expect(mount(DsButton, { props: { variant: 'secondary' } }).classes()).toContain('border-line')
  })
  it('defaults to type=button and emits click', async () => {
    const w = mount(DsButton)
    expect(w.attributes('type')).toBe('button')
    await w.trigger('click')
    expect(w.emitted('click')).toHaveLength(1)
  })
  it('loading disables, sets aria-busy and swallows clicks', async () => {
    const w = mount(DsButton, { props: { loading: true }, slots: { icon: () => h('i') } })
    expect(w.attributes('aria-busy')).toBe('true')
    expect(w.attributes('disabled')).toBeDefined()
    expect(w.find('[data-testid="ds-button-spinner"]').exists()).toBe(true)
    await w.trigger('click')
    expect(w.emitted('click')).toBeUndefined()
  })
})

describe('DsIconButton', () => {
  it('uses label as accessible name and emits click', async () => {
    const w = mount(DsIconButton, { props: { label: 'Edit' }, slots: { default: '<svg/>' } })
    expect(w.attributes('aria-label')).toBe('Edit')
    await w.trigger('click')
    expect(w.emitted('click')).toHaveLength(1)
  })
})

describe('DsBadge / DsPill', () => {
  it('maps every status tone and category tint', () => {
    for (const t of ['neutral', 'info', 'success', 'warning', 'danger', ...DS_CATEGORY_TONES] as const) {
      const w = mount(DsBadge, { props: { tone: t }, slots: { default: 'x' } })
      expect(w.attributes('data-tone')).toBe(t)
      expect(w.classes().some((c) => c.startsWith('bg-'))).toBe(true)
    }
    expect(mount(DsBadge, { props: { tone: 'success' } }).classes()).toContain('bg-success-50')
  })
  it('shows an aria-hidden dot and DsPill delegates', () => {
    const w = mount(DsPill, { props: { tone: 'danger', dot: true }, slots: { default: 'Overdue' } })
    expect(w.text()).toBe('Overdue')
    expect(w.find('[aria-hidden="true"]').exists()).toBe(true)
    expect(w.find('[data-tone="danger"]').exists()).toBe(true)
  })
})

describe('DsCard', () => {
  it('renders title, subtitle, actions and footer slots', () => {
    const w = mount(DsCard, { props: { title: 'Rent', subtitle: 'sub' }, slots: { actions: '<b>A</b>', default: 'body', footer: 'foot' } })
    expect(w.find('h2').text()).toBe('Rent')
    expect(w.text()).toContain('sub')
    expect(w.text()).toContain('A')
    expect(w.text()).toContain('body')
    expect(w.text()).toContain('foot')
  })
  it('omits the header with no title/actions and supports padding none', () => {
    const w = mount(DsCard, { props: { padding: 'none' }, slots: { default: 'x' } })
    expect(w.find('header').exists()).toBe(false)
    expect(w.html()).not.toContain('p-5')
  })
})

describe('DsKpiTile', () => {
  it('is static by default', () => {
    const w = mount(DsKpiTile, { props: { label: 'Owners', value: 12 } })
    expect(w.element.tagName).toBe('DIV')
    expect(w.text()).toContain('12')
  })
  it('interactive: button, aria-pressed, selected state, emits select', async () => {
    const w = mount(DsKpiTile, { props: { label: 'Owners', value: 12, interactive: true, selected: true } })
    expect(w.element.tagName).toBe('BUTTON')
    expect(w.attributes('aria-pressed')).toBe('true')
    expect(w.classes()).toContain('bg-surface-selected')
    await w.trigger('click')
    expect(w.emitted('select')).toHaveLength(1)
  })
})

describe('DsPageHeader / DsEmptyState', () => {
  it('renders h1, subtitle, actions', () => {
    const w = mount(DsPageHeader, { props: { title: 'Owners', subtitle: 'All' }, slots: { actions: '<button>New</button>' } })
    expect(w.find('h1').text()).toBe('Owners')
    expect(w.text()).toContain('All')
    expect(w.find('button').exists()).toBe(true)
  })
  it('empty state shows title, description, actions', () => {
    const w = mount(DsEmptyState, { props: { title: 'Nothing', description: 'Add one' }, slots: { actions: '<button>Go</button>' } })
    expect(w.find('h3').text()).toBe('Nothing')
    expect(w.text()).toContain('Add one')
    expect(w.find('button').text()).toBe('Go')
  })
})

describe('DsField + DsInput', () => {
  it('wires label, id, hint and error', async () => {
    const w = mount({
      components: { DsField, DsInput },
      props: ['error'],
      template: '<DsField label="Name" hint="Legal name" :error="error" required><DsInput v-model="v" /></DsField>',
      data: () => ({ v: '' }),
    }, { props: { error: '' } })
    const input = w.find('input')
    const label = w.find('label')
    expect(label.attributes('for')).toBe(input.attributes('id'))
    expect(input.attributes('aria-describedby')).toContain('-hint')
    expect(input.attributes('aria-invalid')).toBeUndefined()
    expect(input.classes()).toContain('h-control')
    await w.setProps({ error: 'Required' })
    expect(input.attributes('aria-invalid')).toBe('true')
    expect(input.attributes('aria-describedby')).toContain('-error')
    expect(w.find('[role="alert"]').text()).toBe('Required')
  })
  it('v-model emits update:modelValue', async () => {
    const w = mount(DsInput, { props: { modelValue: '' } })
    await w.setValue('abc')
    expect(w.emitted('update:modelValue')![0]).toEqual(['abc'])
  })
})

describe('DsTabs', () => {
  const tabs = [{ value: 'a', label: 'A', count: 3 }, { value: 'b', label: 'B' }, { value: 'c', label: 'C', disabled: true }]
  it('renders tablist semantics and roving tabindex', () => {
    const w = mount(DsTabs, { props: { modelValue: 'a', tabs } })
    expect(w.attributes('role')).toBe('tablist')
    const t = w.findAll('[role="tab"]')
    expect(t[0].attributes('aria-selected')).toBe('true')
    expect(t[0].attributes('tabindex')).toBe('0')
    expect(t[1].attributes('tabindex')).toBe('-1')
    expect(t[0].attributes('aria-controls')).toBe('ds-panel-a')
    expect(t[0].text()).toContain('3')
  })
  it('click and arrow keys change the value, skipping disabled tabs', async () => {
    const w = mount(DsTabs, { props: { modelValue: 'a', tabs }, attachTo: document.body })
    track(w)
    await w.findAll('[role="tab"]')[1].trigger('click')
    expect(w.emitted('update:modelValue')![0]).toEqual(['b'])
    await w.trigger('keydown', { key: 'ArrowRight' })
    expect(w.emitted('update:modelValue')![1]).toEqual(['b'])
    await w.trigger('keydown', { key: 'End' })
    expect(w.emitted('update:modelValue')![2]).toEqual(['b'])
  })
})

describe('DsDrawer', () => {
  function mountDrawer() {
    const open = ref(true)
    const opener = document.createElement('button')
    document.body.appendChild(opener)
    opener.focus()
    const w = track(mount({
      components: { DsDrawer },
      setup: () => ({ open }),
      template: '<DsDrawer v-model="open" title="Filters" close-label="Close panel"><input id="f1" /><template #footer><button id="ok">OK</button></template></DsDrawer>',
    }, { attachTo: document.body }))
    return { w, open, opener }
  }
  it('renders an accessible modal dialog with footer and moves focus in', async () => {
    mountDrawer()
    await nextTick(); await nextTick()
    const dlg = document.body.querySelector('[role="dialog"]')!
    expect(dlg.getAttribute('aria-modal')).toBe('true')
    expect(dlg.getAttribute('aria-label')).toBe('Filters')
    expect(dlg.querySelector('#ok')).not.toBeNull()
    expect(dlg.contains(document.activeElement)).toBe(true)
  })
  it('closes on Escape, scrim and close button; restores focus', async () => {
    const { open, opener } = mountDrawer()
    await nextTick(); await nextTick()
    document.body.querySelector('[role="dialog"]')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick()
    expect(open.value).toBe(false)
    await nextTick()
    expect(document.activeElement).toBe(opener)
    open.value = true; await nextTick()
    ;(document.body.querySelector('[data-testid="ds-drawer-scrim"]') as HTMLElement).click()
    expect(open.value).toBe(false)
    open.value = true; await nextTick()
    ;(document.body.querySelector('[aria-label="Close panel"]') as HTMLElement).click()
    expect(open.value).toBe(false)
  })
  it('traps Tab inside the panel', async () => {
    mountDrawer()
    await nextTick(); await nextTick()
    const last = document.body.querySelector('#ok') as HTMLElement
    last.focus()
    const ev = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    last.dispatchEvent(ev)
    expect(ev.defaultPrevented).toBe(true)
    expect((document.activeElement as HTMLElement).getAttribute('aria-label')).toBe('Close panel')
  })
})

describe('DsDrawer size, subtitle, testid', () => {
  it('maps sizes to widths and renders subtitle and testid on the panel', async () => {
    const open = ref(true)
    const size = ref<'sm' | 'md' | 'lg'>('sm')
    track(mount({
      components: { DsDrawer },
      setup: () => ({ open, size }),
      template: '<DsDrawer v-model="open" title="T" subtitle="Sub" :size="size" testid="drw">x</DsDrawer>',
    }, { attachTo: document.body }))
    await nextTick()
    const panel = document.body.querySelector('[data-testid="drw"]')!
    expect(panel.classList.contains('max-w-[400px]')).toBe(true)
    expect(panel.textContent).toContain('Sub')
    size.value = 'md'; await nextTick()
    expect(panel.classList.contains('max-w-[440px]')).toBe(true)
    size.value = 'lg'; await nextTick()
    expect(panel.classList.contains('max-w-[560px]')).toBe(true)
  })
})

describe('DsDialog', () => {
  function mountDialog() {
    const open = ref(true)
    const opener = document.createElement('button')
    document.body.appendChild(opener)
    opener.focus()
    track(mount({
      components: { DsDialog },
      setup: () => ({ open }),
      template: '<DsDialog v-model:open="open" title="Assign" subtitle="2 owners" size="lg" testid="dlg" close-label="Close dialog"><input id="f1" /><template #footer><button id="ok">OK</button></template></DsDialog>',
    }, { attachTo: document.body }))
    return { open, opener }
  }
  it('is a labelled modal dialog with subtitle, footer, testid and size', async () => {
    mountDialog()
    await nextTick(); await nextTick()
    const dlg = document.body.querySelector('[role="dialog"]') as HTMLElement
    expect(dlg.getAttribute('aria-modal')).toBe('true')
    expect(document.getElementById(dlg.getAttribute('aria-labelledby')!)!.textContent).toBe('Assign')
    expect(dlg.getAttribute('data-testid')).toBe('dlg')
    expect(dlg.textContent).toContain('2 owners')
    expect(dlg.querySelector('#ok')).not.toBeNull()
    expect(dlg.classList.contains('sm:max-w-2xl')).toBe(true)
    expect(dlg.querySelector('[aria-label="Close dialog"]')).not.toBeNull()
    expect(document.activeElement?.id).toBe('f1')
  })
  it('traps Tab, locks scroll, closes on Escape and returns focus', async () => {
    const { open, opener } = mountDialog()
    await nextTick(); await nextTick()
    expect(document.body.style.overflow).toBe('hidden')
    const dlg = document.body.querySelector('[role="dialog"]') as HTMLElement
    ;(dlg.querySelector('#ok') as HTMLElement).focus()
    dlg.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    expect(document.activeElement).toBe(dlg.querySelector('[data-testid="ds-dialog-close"]'))
    dlg.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick(); await nextTick(); await nextTick()
    expect(open.value).toBe(false)
    expect(document.body.style.overflow).toBe('')
    expect(document.activeElement).toBe(opener)
  })
  it('closes on the scrim', async () => {
    const { open } = mountDialog()
    await nextTick()
    ;(document.body.querySelector('[data-testid="ds-dialog-scrim"]') as HTMLElement).click()
    expect(open.value).toBe(false)
  })
})

describe('DsTabs icon', () => {
  it('renders an aria-hidden icon and a count', () => {
    const Icon = { render: () => h('svg', { 'data-testid': 'tab-icon' }) }
    const w = mount(DsTabs, { props: { modelValue: 'a', tabs: [{ value: 'a', label: 'A', icon: Icon, count: 3 }, { value: 'b', label: 'B' }] } })
    expect(w.findAll('[data-testid="tab-icon"]')).toHaveLength(1)
    expect(w.findAll('[role="tab"]')[0].text()).toBe('A 3')
  })
})

describe('DsKpiTile action and compact', () => {
  it('action renders a button with label and chevron, no value, and emits select', async () => {
    const w = mount(DsKpiTile, { props: { label: 'Owner breakdown', shortLabel: 'Breakdown', action: true, selected: true }, slots: { icon: () => h('i') } })
    expect(w.element.tagName).toBe('BUTTON')
    expect(w.attributes('aria-pressed')).toBeUndefined()
    expect(w.text()).toContain('Owner breakdown')
    expect(w.find('svg').classes()).toContain('rotate-90')
    expect(w.find('.tabular-nums').exists()).toBe(false)
    await w.trigger('click')
    expect(w.emitted('select')).toHaveLength(1)
  })
  it('compact variants add tight classes', () => {
    expect(mount(DsKpiTile, { props: { label: 'A', value: 1, compact: true } }).classes()).toContain('flex-none')
    expect(mount(DsKpiTile, { props: { label: 'A', value: 1, compact: 'mobile' } }).classes()).toContain('max-sm:flex-none')
  })
})

describe('DsCard ref', () => {
  it('exposes its root element', () => {
    const w = mount(DsCard, { props: { title: 'T' } })
    expect((w.vm as unknown as { el: HTMLElement }).el).toBe(w.element)
  })
})

describe('DsProgressBar', () => {
  it('sizes segments as shares of the total and skips empty ones', () => {
    const w = mount(DsProgressBar, {
      props: { label: '4 of 7', total: 8, segments: [{ value: 4, tone: 'success', label: 'A' }, { value: 0, tone: 'warning', label: 'B' }, { value: 2, tone: 'danger', label: 'C' }] },
    })
    expect(w.attributes('role')).toBe('img')
    expect(w.attributes('aria-label')).toBe('4 of 7')
    const spans = w.findAll('span')
    expect(spans).toHaveLength(2)
    expect(spans[0].attributes('style')).toContain('width: 50%')
    expect(spans[1].classes()).toContain('bg-danger-500')
  })
})

describe('DsAlert', () => {
  it('shows the title, the description and the action', () => {
    const w = mount(DsAlert, { props: { title: 'Missing files', tone: 'danger' }, slots: { default: 'Two properties', actions: '<button>Review</button>' } })
    expect(w.text()).toContain('Missing files')
    expect(w.text()).toContain('Two properties')
    expect(w.find('button').text()).toBe('Review')
    expect(w.classes()).toContain('bg-danger-50')
  })
})
