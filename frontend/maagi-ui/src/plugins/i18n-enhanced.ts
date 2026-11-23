import { createI18n } from 'vue-i18n'

// Import main locale files
import enMessages from '@/locales/en.json'
import frMessages from '@/locales/fr.json'

/**
 * Enhanced i18n Configuration with Dynamic Module Loading
 * Automatically loads all enhanced translation modules from /locales/enhanced/
 */

// Define the enhanced modules we want to load dynamically
const ENHANCED_MODULES = [
  'admin',
  'common',
  'navigation',
  'renter',
  'owner',
  'vendor',
  'property',
  'properties',
  'tenant',
  'auth',
  'dashboard',
  'actions',
  'errors',
  'success',
  'user',
  'leases',
  'payments',
  'maintenance',
  'sales',
  'operations',
  'health',
  'signup',
  'scheduling',
  'staff',
  'disbursement',
  'paymentCenter',
  'leaseApprovals'
] as const

type EnhancedModule = typeof ENHANCED_MODULES[number]

/**
 * Deep merge utility that properly combines nested objects
 * Handles arrays, objects, and primitive values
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
      target[key] = deepMerge(targetValue || {}, sourceValue)
    } else {
      target[key] = sourceValue as any
    }
  }

  return deepMerge(target, ...sources)
}

/**
 * Load enhanced module translations for a specific locale
 */
async function loadEnhancedModules(locale: 'en' | 'fr') {
  const modules: Record<string, any> = {}

  for (const moduleName of ENHANCED_MODULES) {
    try {
      // Dynamic import of enhanced module
      const module = await import(`@/locales/enhanced/${locale}/${moduleName}.json`)
      modules[moduleName] = module.default || module
    } catch (error) {
      // Module doesn't exist, skip silently
      console.debug(`[i18n] Enhanced module not found: ${locale}/${moduleName}.json`)
    }
  }

  return modules
}

/**
 * Load all locale messages with enhanced modules
 */
async function loadLocaleMessages() {
  // Load enhanced modules for both locales
  const [enEnhanced, frEnhanced] = await Promise.all([
    loadEnhancedModules('en'),
    loadEnhancedModules('fr')
  ])

  // Deep merge main messages with enhanced modules
  const messages = {
    en: deepMerge({ ...enMessages }, enEnhanced),
    fr: deepMerge({ ...frMessages }, frEnhanced)
  }

  // Debug logging
  if (import.meta.env.DEV) {
    console.group('[i18n] Enhanced Modules Loaded')
    console.log('English modules:', Object.keys(enEnhanced))
    console.log('French modules:', Object.keys(frEnhanced))
    console.log('Sample - admin.navigation exists:', !!messages.en.admin?.navigation)
    console.log('Sample - common.thisMonth exists:', !!messages.en.common?.thisMonth)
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

// Create i18n instance synchronously with lazy loading
const messages = {
  en: enMessages,
  fr: frMessages
}

export const i18n = createI18n({
  legacy: false,
  locale: getInitialLocale(),
  fallbackLocale: 'en',
  messages,
  datetimeFormats: {},
  numberFormats: {},
  warnHtmlMessage: false,
  warnHtmlInMessage: 'off',
  missingWarn: import.meta.env.DEV,
  fallbackWarn: import.meta.env.DEV
})

// Load enhanced modules after initialization
loadLocaleMessages().then((enhancedMessages) => {
  i18n.global.setLocaleMessage('en', enhancedMessages.en)
  i18n.global.setLocaleMessage('fr', enhancedMessages.fr)
  console.log('[i18n] Enhanced translations loaded successfully')
})

export function setLocale(locale: 'en' | 'fr') {
  i18n.global.locale.value = locale
  if (typeof window !== 'undefined') {
    localStorage.setItem('locale', locale)
    document.documentElement.lang = locale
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
