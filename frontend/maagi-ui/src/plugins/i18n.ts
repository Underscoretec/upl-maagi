import { createI18n } from 'vue-i18n'

/**
 * Enhanced i18n Configuration using Vite's import.meta.glob
 * Automatically discovers and loads ALL .json files from enhanced/ directories
 *
 * Benefits:
 * - Zero manual imports required
 * - Automatically picks up new modules
 * - Maintains modular file structure
 * - Type-safe with eager loading
 * - Integrates with useRoleAwareI18n composable
 */

// Import main locale files
import enMessages from '@/locales/en.json'
import frMessages from '@/locales/fr.json'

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
 */
function deepMerge<T extends Record<string, any>>(target: T, ...sources: Partial<T>[]): T {
  if (!sources.length) return target

  const source = sources.shift()
  if (!source) return target

  for (const key in source) {
    const sourceValue = source[key]
    const targetValue = target[key]

    if (sourceValue && typeof sourceValue === 'object' && !Array.isArray(sourceValue)) {
      if (!target[key] || typeof target[key] !== 'object') {
        target[key] = {} as any
      }
      target[key] = deepMerge(target[key] as any, sourceValue)
    } else {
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
    en: deepMerge({ ...enMessages }, enEnhanced),
    fr: deepMerge({ ...frMessages }, frEnhanced)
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
      'properties.title': !!messages.en.properties?.title,
      'sales.title': !!messages.en.sales?.title,
      'operations.title': !!messages.en.operations?.title
    }
    console.log('🔍 Key validation:', checks)
    console.groupEnd()
  }

  return messages
}

/**
 * Safely get locale from localStorage
 */
function getInitialLocale(): string {
  if (typeof window !== 'undefined') {
    const stored = localStorage.getItem('locale')
    if (stored === 'en' || stored === 'fr') {
      return stored
    }
  }
  return 'en'
}

// Create and export i18n instance
const _initialLocale = getInitialLocale()
export const i18n = createI18n({
  legacy: false,
  locale: _initialLocale,
  fallbackLocale: 'en',
  messages: loadLocaleMessages(),
  datetimeFormats: {},
  numberFormats: {},
  warnHtmlMessage: false,
  warnHtmlInMessage: 'off',
  missingWarn: import.meta.env.DEV,
  fallbackWarn: import.meta.env.DEV
})

// Publish the initial locale on the window + <html lang> so non-Vue modules
// (e.g. axios interceptor in apiClient) can read it synchronously without
// importing i18n. Kept in sync by setLocale below.
if (typeof window !== 'undefined') {
  (window as any).__MAAGI_LOCALE__ = _initialLocale
  document.documentElement.lang = _initialLocale
}

export function setLocale(locale: 'en' | 'fr') {
  i18n.global.locale.value = locale
  if (typeof window !== 'undefined') {
    localStorage.setItem('locale', locale)
    document.documentElement.lang = locale
    ;(window as any).__MAAGI_LOCALE__ = locale
  }
}

export function getLocale() {
  return i18n.global.locale.value
}

export function getAvailableLocales() {
  return [
    { code: 'en', name: 'English', flag: '🇺🇸' },
    { code: 'fr', name: 'Français', flag: '🇫🇷' }
  ]
}
