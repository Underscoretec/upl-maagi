import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { detectLocale } from '../i18n/locales'
import { chooseLanguage, mountAt, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('detectLocale', () => {
  it('prefers the saved choice', () => {
    localStorage.setItem('maagi.locale', 'fr')
    expect(detectLocale()).toBe('fr')
  })

  it('falls back to the browser language, ignoring the region', () => {
    setBrowserLanguages(['de-DE', 'fr-CA'])
    expect(detectLocale()).toBe('fr')
  })

  it('defaults to English', () => {
    setBrowserLanguages(['de-DE'])
    expect(detectLocale()).toBe('en')
  })
})

describe('locale routes', () => {
  it('renders French at /fr and sets <html lang>', async () => {
    const { wrapper } = await mountAt('/fr')
    expect(wrapper.text()).toContain('Bienvenue sur MAAGI')
    expect(document.documentElement.lang).toBe('fr')
  })

  it('redirects / to the detected locale', async () => {
    setBrowserLanguages(['fr-FR'])
    await mountAt('/')
    expect(router.currentRoute.value.fullPath).toBe('/fr')
  })

  it('adds the locale to a path that has none', async () => {
    await mountAt('/properties?page=2')
    expect(router.currentRoute.value.fullPath).toBe('/en/properties?page=2')
    expect(router.currentRoute.value.name).toBe('not-found')
  })

  it('shows the 404 page in the URL locale', async () => {
    const { wrapper } = await mountAt('/fr/nope')
    expect(wrapper.text()).toContain('Page introuvable')
  })

  it('switches language by swapping only the locale segment', async () => {
    const { wrapper } = await mountAt('/en?tab=overview')
    const trigger = wrapper.get('[data-testid="language-switcher"]')
    expect(trigger.attributes('aria-label')).toBe('Language: English')

    const french = await chooseLanguage(wrapper, 'fr')
    expect(french.textContent?.trim()).toBe('Français')

    expect(router.currentRoute.value.fullPath).toBe('/fr?tab=overview')
    expect(wrapper.text()).toContain('Bienvenue sur MAAGI')
    expect(localStorage.getItem('maagi.locale')).toBe('fr')
  })

  it('translates the page title', async () => {
    await mountAt('/fr/login')
    expect(document.title).toBe('Connexion · MAAGI')
  })
})

describe('navbar', () => {
  it('is shown on public pages, with locale-aware links', async () => {
    const { wrapper } = await mountAt('/fr')
    const nav = wrapper.get('nav[aria-label="Navigation principale"]')
    expect(nav.get('a').attributes('href')).toBe('/fr')
    expect(wrapper.get('header a[href="/fr/login"]').text()).toBe('Se connecter')
  })

  it('is not shown in the auth group', async () => {
    const { wrapper } = await mountAt('/en/login')
    expect(wrapper.find('nav[aria-label="Main navigation"]').exists()).toBe(false)
  })
})
