import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import {
  authResponse,
  fail,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
  type ApiCall,
} from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const BRAND = {
  company_name: 'KCRA Homes',
  company_email: 'hello@kcra.ci',
  primary_color: '#1a73e8',
  secondary_color: '#f5f5f5',
  accent_color: '#ff6b35',
  logo_url: 'https://files.example/logo?signature=abc',
}

function admin(handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse()),
    'GET /settings/brand': ok(BRAND),
    'PUT /settings/brand': ok(null),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']

async function open(path = '/en/agency/settings?tab=brand') {
  const { wrapper } = await mountAt(path)
  await vi.waitFor(() => wrapper.get('[data-testid="brand-form"]'))
  return wrapper
}

const field = (wrapper: Wrapper, name: string) =>
  wrapper.get<HTMLInputElement>(`[data-testid="brand-${name}"]`)
const saveButton = (wrapper: Wrapper) =>
  wrapper.get<HTMLButtonElement>('[data-testid="brand-save"]')
const puts = (calls: ApiCall[]) => calls.filter((c) => c.route === 'PUT /settings/brand')

async function type(wrapper: Wrapper, name: string, value: string) {
  await field(wrapper, name).setValue(value)
  await flushPromises()
}

async function submit(wrapper: Wrapper) {
  await wrapper.get('[data-testid="brand-form"]').trigger('submit')
  await flushPromises()
}

describe('brand: loading', () => {
  it('fills the form with what the server has and nothing to save', async () => {
    admin()
    const wrapper = await open()
    expect(field(wrapper, 'company_name').element.value).toBe('KCRA Homes')
    expect(field(wrapper, 'primary_color').element.value).toBe('#1a73e8')
    expect(saveButton(wrapper).element.disabled).toBe(true)
  })

  it('shows an error with a retry, and no form that could overwrite real data', async () => {
    let up = false
    admin({ 'GET /settings/brand': () => (up ? ok(BRAND) : fail(500, 'internal')) })
    const { wrapper } = await mountAt('/en/agency/settings?tab=brand')
    await vi.waitFor(() => wrapper.get('[data-testid="brand-load-error"]'))
    expect(wrapper.find('[data-testid="brand-form"]').exists()).toBe(false)

    up = true
    await wrapper.get('[data-testid="brand-load-error"] button').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="brand-form"]'))
  })

  it('copes with an agency that has nothing saved', async () => {
    admin({ 'GET /settings/brand': ok(null) })
    const wrapper = await open()
    // The name comes from the agency profile, as a suggestion.
    await vi.waitFor(() => expect(field(wrapper, 'company_name').element.value).toBe('KCRA Homes'))
  })
})

describe('brand: saving', () => {
  it('sends only what changed, never the signed image link', async () => {
    const calls = admin()
    const wrapper = await open()
    await type(wrapper, 'company_tagline', '  Homes for everyone  ')
    await submit(wrapper)

    await vi.waitFor(() => expect(puts(calls)).toHaveLength(1))
    expect(puts(calls)[0]!.body).toEqual({ company_tagline: 'Homes for everyone' })
    await vi.waitFor(() => expect(saveButton(wrapper).element.disabled).toBe(true))
  })

  it('tidies a colour code and repaints the workspace', async () => {
    let brand = { ...BRAND }
    const calls = admin({
      'GET /settings/brand': () => ok(brand),
      'PUT /settings/brand': (body) => {
        brand = { ...brand, ...(body as object) }
        return ok(null)
      },
    })
    const wrapper = await open()
    await type(wrapper, 'primary_color', '7C3AED')
    await submit(wrapper)

    await vi.waitFor(() => expect(puts(calls)[0]?.body).toEqual({ primary_color: '#7c3aed' }))
    await vi.waitFor(() =>
      expect(document.getElementById('maagi-brand')?.textContent).toContain('#7c3aed'),
    )
  })

  it('clears a text field with an empty value', async () => {
    const calls = admin()
    const wrapper = await open()
    await type(wrapper, 'company_email', '')
    await submit(wrapper)
    await vi.waitFor(() => expect(puts(calls)[0]?.body).toEqual({ company_email: '' }))
  })

  it.each([
    ['company_email', 'not-an-email'],
    ['company_website', 'www.kcra.ci'],
    ['company_website', 'javascript:alert(1)'],
    ['primary_color', ''],
    ['accent_color', 'red'],
  ])('refuses %s = "%s" and puts the cursor there', async (name, value) => {
    const calls = admin()
    const wrapper = await open()
    await type(wrapper, name, value)
    await submit(wrapper)

    await vi.waitFor(() => expect(field(wrapper, name).attributes('aria-invalid')).toBe('true'))
    expect(document.activeElement).toBe(field(wrapper, name).element)
    expect(puts(calls)).toHaveLength(0)
  })

  it('does not let an old badly formed value block another change', async () => {
    const calls = admin({
      'GET /settings/brand': ok({
        ...BRAND,
        company_website: 'www.kcra.ci',
        company_phone: '07 12',
        accent_color: 'orange',
      }),
    })
    const wrapper = await open()
    await type(wrapper, 'company_name', 'KCRA')
    await submit(wrapper)
    await vi.waitFor(() => expect(puts(calls)[0]?.body).toEqual({ company_name: 'KCRA' }))
  })

  it('sends one request however often Save is pressed', async () => {
    const calls = admin()
    const wrapper = await open()
    await type(wrapper, 'company_name', 'KCRA')
    void wrapper.get('[data-testid="brand-form"]').trigger('submit')
    void wrapper.get('[data-testid="brand-form"]').trigger('submit')
    await flushPromises()
    await vi.waitFor(() => expect(saveButton(wrapper).element.disabled).toBe(true))
    expect(puts(calls)).toHaveLength(1)
  })

  it.each([
    [500, 'Not saved. Check your entries'],
    [403, 'You no longer have access'],
    [429, 'Wait a moment'],
  ])('keeps what was typed when the save fails with %i', async (status, message) => {
    admin({ 'PUT /settings/brand': fail(status, 'secret backend text') })
    const wrapper = await open()
    await type(wrapper, 'company_name', 'KCRA')
    await submit(wrapper)

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="brand-save-error"]').text()).toContain(message),
    )
    expect(wrapper.text()).not.toContain('secret backend text')
    expect(field(wrapper, 'company_name').element.value).toBe('KCRA')
    expect(saveButton(wrapper).element.disabled).toBe(status === 403)
  })
})

describe('brand: colour picker', () => {
  const inPanel = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)

  async function openPicker(wrapper: Wrapper) {
    await wrapper.get('[data-testid="brand-primary_color-picker"]').trigger('click')
    await flushPromises()
    await vi.waitFor(() => expect(inPanel('brand-editor')).not.toBeNull())
  }

  it('sets a ready-made colour, marks it, and saves it', async () => {
    const calls = admin()
    const wrapper = await open()
    await openPicker(wrapper)

    inPanel('brand-preset-7c3aed')!.click()
    await flushPromises()
    expect(field(wrapper, 'primary_color').element.value).toBe('#7c3aed')
    expect(inPanel('brand-preset-7c3aed')!.getAttribute('aria-pressed')).toBe('true')

    await submit(wrapper)
    await vi.waitFor(() => expect(puts(calls)[0]?.body).toEqual({ primary_color: '#7c3aed' }))
  })

  it('changes the shade from the keyboard', async () => {
    admin()
    const wrapper = await open()
    await openPicker(wrapper)

    const shade = document.querySelector<HTMLElement>(
      '[aria-label="Shade: saturation and brightness"]',
    )!
    shade.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    await flushPromises()
    expect(field(wrapper, 'primary_color').element.value).toMatch(/^#[0-9a-f]{6}$/)
    expect(field(wrapper, 'primary_color').element.value).not.toBe('#1a73e8')
  })

  it('edits the colour of the selected card', async () => {
    admin()
    const wrapper = await open()
    await wrapper.get('[data-testid="brand-accent_color-picker"]').trigger('click')
    expect(inPanel('brand-editor')!.textContent).toContain('Editing: Accent colour')

    inPanel('brand-preset-15803d')!.click()
    await flushPromises()
    expect(field(wrapper, 'accent_color').element.value).toBe('#15803d')
    expect(field(wrapper, 'primary_color').element.value).toBe('#1a73e8')
  })

  it('applies a theme to all three colours and saves them', async () => {
    const calls = admin()
    const wrapper = await open()
    await wrapper.get('[data-testid="brand-theme-plum"]').trigger('click')
    await flushPromises()
    expect(field(wrapper, 'secondary_color').element.value).toBe('#312e81')
    expect(wrapper.get('[data-testid="brand-theme-plum"]').attributes('aria-pressed')).toBe('true')

    await submit(wrapper)
    await vi.waitFor(() =>
      expect(puts(calls)[0]?.body).toEqual({
        primary_color: '#7c3aed',
        secondary_color: '#312e81',
        accent_color: '#be185d',
      }),
    )
  })

  it('offers no screen picker where the browser has none', async () => {
    admin()
    const wrapper = await open()
    await openPicker(wrapper)
    expect(inPanel('brand-eyedropper')).toBeNull()
  })
})

describe('brand: unsaved changes', () => {
  it('discards them on request', async () => {
    admin()
    const wrapper = await open()
    await type(wrapper, 'company_name', 'KCRA')
    await wrapper.get('[data-testid="brand-discard"]').trigger('click')
    await flushPromises()
    expect(field(wrapper, 'company_name').element.value).toBe('KCRA Homes')
  })

  it('asks before another tab throws them away', async () => {
    admin()
    const wrapper = await open()
    await type(wrapper, 'company_name', 'KCRA')

    await router.push('/en/agency/settings?tab=workflows')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ tab: 'brand' })
    const inDialog = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)!
    inDialog('confirm-leave-stay').click()
    await flushPromises()
    expect(field(wrapper, 'company_name').element.value).toBe('KCRA')

    await router.push('/en/agency/settings?tab=workflows')
    await flushPromises()
    inDialog('confirm-leave-leave').click()
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ tab: 'workflows' })
  })
})

describe('brand: preview', () => {
  it('follows what is typed, as text only', async () => {
    admin()
    const wrapper = await open()
    await type(wrapper, 'company_name', '<img src=x onerror=alert(1)>')
    const preview = wrapper.get('[data-testid="brand-preview"]')
    expect(preview.text()).toContain('<img src=x onerror=alert(1)>')
    // Only the saved logo is an image: the typed markup did not become one.
    expect(preview.find('img[src="x"]').exists()).toBe(false)
  })

  it('shows the app in light and dark mode on its own tab', async () => {
    admin()
    const wrapper = await open()
    const preview = wrapper.get('[data-testid="brand-preview"]')
    expect(preview.text()).toContain('Rent receipt')

    await wrapper.get('[data-testid="brand-preview-app"]').trigger('mousedown', { button: 0 })
    await flushPromises()
    expect(preview.text()).toContain('Light mode')
    expect(preview.text()).toContain('Dark mode')
  })

  it('says when a colour is too light to be used as it is', async () => {
    admin()
    const wrapper = await open()
    await type(wrapper, 'primary_color', '#ffff99')
    expect(wrapper.find('[data-testid="brand-adjusted-light"]').exists()).toBe(true)
  })

  it('is in French on a French page', async () => {
    admin()
    const wrapper = await open('/fr/agency/settings?tab=brand')
    expect(wrapper.text()).toContain('Informations de l’entreprise')
  })
})

const PNG = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3, 4]
const png = (name = 'logo.png') => new File([new Uint8Array(PNG)], name, { type: 'image/png' })

async function choose(wrapper: Wrapper, name: 'logo' | 'stamp', file: File) {
  const input = wrapper.get(`[data-testid="brand-${name}-file"]`)
  Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
  await input.trigger('change')
  await flushPromises()
}

const imageError = (wrapper: Wrapper, name: string) =>
  wrapper.find(`[data-testid="brand-${name}-error"]`)

describe('brand: logo and stamp', () => {
  it('uploads a new image as base64 on save, and only then', async () => {
    const calls = admin()
    const wrapper = await open()
    await choose(wrapper, 'stamp', png())
    await vi.waitFor(() => wrapper.get('[data-testid="brand-stamp-undo"]'))
    expect(puts(calls)).toHaveLength(0)
    expect(wrapper.find('[data-testid="brand-preview-stamp"]').exists()).toBe(true)

    await submit(wrapper)
    await vi.waitFor(() =>
      expect(puts(calls)[0]?.body).toEqual({
        stamp_base64: btoa(String.fromCharCode(...PNG)),
      }),
    )
    await vi.waitFor(() => expect(saveButton(wrapper).element.disabled).toBe(true))
    expect(wrapper.find('[data-testid="brand-stamp-remove"]').exists()).toBe(true)
  })

  it.each([
    ['an SVG named .png', new File(['<svg onload="x()"/>'], 'a.png', { type: 'image/png' })],
    ['a GIF', new File(['GIF89a......'], 'a.gif', { type: 'image/gif' })],
    ['an empty file', new File([], 'a.png', { type: 'image/png' })],
    ['more than 2 MB', new File([new Uint8Array(PNG), new Uint8Array(2 * 1024 * 1024)], 'a.png')],
  ])('refuses %s before any upload', async (_, file) => {
    admin()
    const wrapper = await open()
    await choose(wrapper, 'logo', file)
    await vi.waitFor(() => expect(imageError(wrapper, 'logo').exists()).toBe(true))
    expect(saveButton(wrapper).element.disabled).toBe(true)
  })

  it('removes with an empty link, and can be undone first', async () => {
    const calls = admin()
    const wrapper = await open()
    await wrapper.get('[data-testid="brand-logo-remove"]').trigger('click')
    await wrapper.get('[data-testid="brand-logo-undo"]').trigger('click')
    await flushPromises()
    expect(saveButton(wrapper).element.disabled).toBe(true)

    await wrapper.get('[data-testid="brand-logo-remove"]').trigger('click')
    await flushPromises()
    await submit(wrapper)
    await vi.waitFor(() => expect(puts(calls)[0]?.body).toEqual({ logo_url: '' }))
  })

  it('asks for a new link once when the saved one has expired', async () => {
    const calls = admin()
    const wrapper = await open()
    const gets = () => calls.filter((c) => c.route === 'GET /settings/brand').length
    const before = gets()
    const image = () => wrapper.find('[data-testid="brand-logo-drop"] img')
    await image().trigger('error')
    await flushPromises()
    await vi.waitFor(() => expect(gets()).toBe(before + 1))
    if (image().exists()) await image().trigger('error')
    await flushPromises()
    expect(gets()).toBe(before + 1)
  })
})

describe('brand: reset', () => {
  const inDialog = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
  const resets = (calls: ApiCall[]) => calls.filter((c) => c.route === 'POST /settings/brand/reset')

  async function ask(wrapper: Wrapper) {
    await wrapper.get('[data-testid="brand-reset"]').trigger('click')
    await vi.waitFor(() => expect(inDialog('confirm-action')).not.toBeNull())
  }

  it('sits on the tab row, and leaves with the Brand tab', async () => {
    admin()
    const wrapper = await open()
    const onTabRow = () =>
      wrapper.find('[role="tablist"] + div [data-testid="brand-reset"]').exists()
    expect(onTabRow()).toBe(true)

    await wrapper.get('[data-testid="settings-tab-workflows"]').trigger('mousedown', { button: 0 })
    await flushPromises()
    await vi.waitFor(() => expect(wrapper.find('[data-testid="brand-reset"]').exists()).toBe(false))
  })

  it('does nothing until confirmed', async () => {
    const calls = admin()
    const wrapper = await open()
    await ask(wrapper)
    inDialog('confirm-action-cancel')!.click()
    await flushPromises()
    expect(resets(calls)).toHaveLength(0)
  })

  it('resets once, then fills the form from the server again', async () => {
    let reset = false
    const calls = admin({
      'GET /settings/brand': () => ok(reset ? { primary_color: '#1a73e8' } : BRAND),
      'POST /settings/brand/reset': () => {
        reset = true
        return ok(null)
      },
    })
    const wrapper = await open()
    await type(wrapper, 'tax_id', 'typed but not saved')
    await ask(wrapper)
    inDialog('confirm-action-confirm')!.click()
    inDialog('confirm-action-confirm')!.click()
    await flushPromises()
    await vi.waitFor(() => expect(field(wrapper, 'company_email').element.value).toBe(''))
    expect(field(wrapper, 'tax_id').element.value).toBe('')
    expect(resets(calls)).toHaveLength(1)
  })

  it('keeps the dialog and the form when the reset fails', async () => {
    admin({ 'POST /settings/brand/reset': fail(500, 'internal') })
    const wrapper = await open()
    await ask(wrapper)
    inDialog('confirm-action-confirm')!.click()
    await flushPromises()
    await vi.waitFor(() => expect(inDialog('brand-reset-error')).not.toBeNull())
    expect(field(wrapper, 'company_name').element.value).toBe('KCRA Homes')
  })
})

describe('brand: suggestions from the agency profile', () => {
  const profile = ok({
    id: 'a1',
    name: 'KCRA Agency',
    company_info: {
      email: 'agency@kcra.ci',
      phone: '+2250707080021',
      website: 'kcra.ci',
      tax_id: 'CI-42',
      address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
    },
  })
  const offered = () =>
    admin({ 'GET /tenants/current': profile, 'GET /settings/brand': ok({ tax_id: 'KEPT' }) })
  const notice = (wrapper: Wrapper) => wrapper.find('[data-testid="brand-suggestions"]')

  it('fills only the empty fields, without saving anything', async () => {
    const calls = offered()
    const wrapper = await open()
    await vi.waitFor(() => expect(notice(wrapper).exists()).toBe(true))
    expect(field(wrapper, 'company_name').element.value).toBe('KCRA Agency')
    expect(field(wrapper, 'company_website').element.value).toBe('https://kcra.ci')
    expect(field(wrapper, 'tax_id').element.value).toBe('KEPT')
    expect(puts(calls)).toHaveLength(0)
    // Nothing was typed, so there is nothing to discard or to warn about.
    expect(wrapper.find('[data-testid="brand-discard"]').exists()).toBe(false)

    await submit(wrapper)
    await vi.waitFor(() =>
      expect(puts(calls)[0]?.body).toEqual({
        company_name: 'KCRA Agency',
        company_email: 'agency@kcra.ci',
        company_phone: '+2250707080021',
        company_website: 'https://kcra.ci',
        company_address: 'Rue des Jardins, Abidjan, CI',
      }),
    )
    await vi.waitFor(() => expect(notice(wrapper).exists()).toBe(false))
  })

  it('can be removed, keeping what was edited', async () => {
    offered()
    const wrapper = await open()
    await vi.waitFor(() => expect(notice(wrapper).exists()).toBe(true))
    await type(wrapper, 'company_name', 'My own name')
    await wrapper.get('[data-testid="brand-suggestions-remove"]').trigger('click')
    await flushPromises()
    expect(field(wrapper, 'company_name').element.value).toBe('My own name')
    expect(field(wrapper, 'company_email').element.value).toBe('')
    expect(notice(wrapper).exists()).toBe(false)
  })

  it('offers nothing the form would refuse, and works without a profile', async () => {
    admin({
      'GET /tenants/current': ok({ id: 'a1', name: '', company_info: { email: 'broken' } }),
      'GET /settings/brand': ok({}),
    })
    const wrapper = await open()
    expect(field(wrapper, 'company_email').element.value).toBe('')
    expect(notice(wrapper).exists()).toBe(false)
  })
})

describe('brand: logo in the sidebar', () => {
  const logo = (wrapper: Wrapper) => wrapper.find('[data-testid="agency-logo"]')
  const initial = (wrapper: Wrapper) => wrapper.find('[data-testid="agency-initial"]')
  const letter = (wrapper: Wrapper) =>
    wrapper.get('[data-testid="agency-name"]').text().charAt(0).toUpperCase()

  it('shows the saved logo, and the letter again when the image cannot load', async () => {
    const calls = admin()
    const wrapper = await open()
    await vi.waitFor(() => expect(logo(wrapper).attributes('src')).toBe(BRAND.logo_url))

    const gets = () => calls.filter((c) => c.route === 'GET /settings/brand').length
    const before = gets()
    await logo(wrapper).trigger('error')
    await flushPromises()
    await vi.waitFor(() => expect(gets()).toBe(before + 1))
    expect(initial(wrapper).text()).toBe(letter(wrapper))
  })

  it('shows the letter when there is no logo', async () => {
    admin({ 'GET /settings/brand': ok({}) })
    const wrapper = await open()
    expect(logo(wrapper).exists()).toBe(false)
    expect(initial(wrapper).text()).toBe(letter(wrapper))
  })
})
