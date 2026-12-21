/**
 * Enhanced i18n Setup with Auto-Loading
 *
 * Uses Vite's import.meta.glob to automatically discover and load ALL translation modules.
 * Merges base translations with enhanced role-specific translations.
 *
 * Benefits:
 * - Zero manual imports required
 * - Automatically picks up new modules
 * - Maintains modular file structure
 * - Type-safe with eager loading
 * - Integrates with useRoleAwareI18n composable
 */

import { createI18n } from 'vue-i18n'

// Base translations (existing)
import enBase from '@/locales/en.json'
import frBase from '@/locales/fr.json'

// Use Vite's glob import to load ALL enhanced translation files
// https://vitejs.dev/guide/features.html#glob-import
const enEnhancedModules = import.meta.glob<Record<string, any>>(
  '@/locales/enhanced/en/*.json',
  { eager: true, import: 'default' }
)

const frEnhancedModules = import.meta.glob<Record<string, any>>(
  '@/locales/enhanced/fr/*.json',
  { eager: true, import: 'default' }
)

/**
 * Deep merge utility for combining nested translation objects
 * Enhanced modules take precedence over base translations
 */
function deepMerge<T extends Record<string, any>>(target: T, ...sources: Partial<T>[]): T {
  if (!sources.length) return target

  const source = sources.shift()
  if (!source) return target

  for (const key in source) {
    const sourceValue = source[key]
    const targetValue = target[key]

    // If source is an object and needs to be merged
    if (sourceValue && typeof sourceValue === 'object' && !Array.isArray(sourceValue)) {
      // If target exists and is also an object, merge recursively
      if (targetValue && typeof targetValue === 'object' && !Array.isArray(targetValue)) {
        target[key] = deepMerge({ ...targetValue }, sourceValue)
      } else {
        // Target is primitive or doesn't exist - replace with source object
        target[key] = { ...sourceValue } as any
      }
    } else {
      // Source is primitive - just assign it
      target[key] = sourceValue as any
    }
  }

  return deepMerge(target, ...sources)
}

/**
 * Process glob imports into a structured translation object
 * Converts: { '@/locales/enhanced/en/admin.json': {...} }
 * Into: { admin: {...} }
 */
function processEnhancedModules(
  globModules: Record<string, Record<string, any>>
): Record<string, any> {
  const processed: Record<string, any> = {}

  for (const [path, content] of Object.entries(globModules)) {
    // Extract module name from path: '@/locales/enhanced/en/admin.json' -> 'admin'
    const match = path.match(/\/enhanced\/[^/]+\/([^/]+)\.json$/)
    if (match) {
      const moduleName = match[1]
      processed[moduleName] = content
    }
  }

  return processed
}

/**
 * Load and merge all locale messages
 */
function loadLocaleMessages() {
  // Process glob imports
  const enEnhanced = processEnhancedModules(enEnhancedModules)
  const frEnhanced = processEnhancedModules(frEnhancedModules)

  // Deep merge main messages with enhanced modules
  const messages = {
    en: deepMerge({ ...enBase }, enEnhanced),
    fr: deepMerge({ ...frBase }, frEnhanced)
  }

  // Debug logging in development
  if (import.meta.env.DEV) {
    console.group('[i18n] Translation Modules Loaded')
    console.log('📦 Enhanced EN modules:', Object.keys(enEnhanced).sort())
    console.log('📦 Enhanced FR modules:', Object.keys(frEnhanced).sort())
    console.log('✅ Total EN keys:', Object.keys(messages.en).length)
    console.log('✅ Total FR keys:', Object.keys(messages.fr).length)

    // Validate critical paths
    const checks = {
      'admin.navigation': !!messages.en.admin?.navigation,
      'admin.operationsCenter': !!messages.en.admin?.operationsCenter,
      'common.thisMonth': !!messages.en.common?.thisMonth,
      'common.lastUpdated': !!messages.en.common?.lastUpdated,
      'properties.title (EN)': !!messages.en.properties?.title,
      'properties.title (FR)': !!messages.fr.properties?.title,
      'sales.title (EN)': !!messages.en.sales?.title,
      'sales.title (FR)': !!messages.fr.sales?.title,
      'operations.title (EN)': !!messages.en.operations?.title,
      'operations.title (FR)': !!messages.fr.operations?.title
    }
    console.log('🔍 Key validation:', checks)

    // Verify enhanced files are being used (not main files)
    const sourceCheck = {
      'admin.operationsCenter from enhanced': messages.en.admin?.operationsCenter?.subtitle?.includes('Command center'),
      'properties from enhanced': typeof messages.en.properties?.title === 'object'
    }
    console.log('✅ Enhanced files loaded:', sourceCheck)
    console.groupEnd()
  }

  return messages
}

/**
 * Safely get locale from localStorage
 */
function getInitialLocale(): string {
  if (typeof window !== 'undefined') {
    // URL query param takes priority (e.g. ?locale=fr)
    const urlParams = new URLSearchParams(window.location.search)
    const urlLocale = urlParams.get('locale')
    if (urlLocale === 'en' || urlLocale === 'fr') {
      localStorage.setItem('locale', urlLocale)
      return urlLocale
    }

    const stored = localStorage.getItem('locale')
    if (stored === 'en' || stored === 'fr') {
      return stored
    }
  }
  return 'en'
}

// Singleton reference so non-component code (stores, services) can drive locale changes
let _i18nInstance: ReturnType<typeof createI18n> | null = null

/**
 * Create enhanced i18n instance (synchronous version)
 */
export function createEnhancedI18n() {
  const initial = getInitialLocale()
  const i18n = createI18n({
    legacy: false, // Use Composition API mode
    locale: initial,
    fallbackLocale: 'en',
    messages: loadLocaleMessages(),
    datetimeFormats: {},
    numberFormats: {},
    globalInjection: true,
    warnHtmlMessage: false,
    warnHtmlInMessage: 'off',
    missingWarn: import.meta.env.DEV,
    fallbackWarn: import.meta.env.DEV
  })

  _i18nInstance = i18n

  // Publish initial locale on window + <html lang> so non-Vue modules
  // (apiClient interceptor) read the right value before any login event.
  if (typeof window !== 'undefined') {
    (window as any).__MAAGI_LOCALE__ = initial
    document.documentElement.lang = initial
  }

  return i18n
}

/**
 * Translate outside a component (services that notify the user later, after
 * the screen that started them is gone). Returns the key when i18n isn't set up.
 */
export function translate(key: string, params?: Record<string, unknown>): string {
  if (!_i18nInstance) return key
  return (_i18nInstance.global as any).t(key, params ?? {}) as string
}

export function setLocale(locale: 'en' | 'fr') {
  if (typeof window !== 'undefined') {
    localStorage.setItem('locale', locale)
    document.documentElement.lang = locale
    // Publish on window so non-Vue modules (axios interceptor in apiClient,
    // etc.) can read the current locale synchronously without importing the
    // i18n instance. Apps that set the locale from the auth store/login flow
    // rely on this to make Accept-Language propagate to backend requests.
    ;(window as any).__MAAGI_LOCALE__ = locale
  }
  // Also update the live i18n instance if it has been created
  if (_i18nInstance) {
    (_i18nInstance.global.locale as any).value = locale
  }
}

export function getLocale() {
  return getInitialLocale()
}

export function getAvailableLocales() {
  return [
    { code: 'en', name: 'English', flag: '🇺🇸' },
    { code: 'fr', name: 'Français', flag: '🇫🇷' }
  ]
}