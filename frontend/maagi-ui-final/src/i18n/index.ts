import i18next from 'i18next'
import LanguageDetector from 'i18next-browser-languagedetector'
import I18NextVue from 'i18next-vue'
import enTranslations from './locales/en.json'
import frTranslations from './locales/fr.json'
import './validate'

// Import formatters for use in translations
export * from './formatters'

export const i18nInitialized = i18next.use(LanguageDetector).init({
  // Language resources
  resources: {
    en: {
      translation: enTranslations,
    },
    'en-US': {
      translation: enTranslations,
    },
    fr: {
      translation: frTranslations,
    },
    'fr-CI': {
      translation: frTranslations,
    },
  },

  // No fallback — show raw keys so untranslated text is obvious during dev
  // In production, fallback to English so users don't see raw keys
  fallbackLng: import.meta.env.PROD ? 'en' : false,

  // In dev, show warnings for missing keys in the console
  debug: import.meta.env.DEV,
  saveMissing: import.meta.env.DEV,
  missingKeyHandler: import.meta.env.DEV
    ? (_lngs: readonly string[], _ns: string, key: string) => {
        console.warn(`🔑 MISSING TRANSLATION: "${key}"`)
      }
    : undefined,

  // Prevent returning objects - always return strings
  returnObjects: false,
  returnEmptyString: false,
  returnNull: false,

  // Key separator for nested translations
  keySeparator: '.',
  nsSeparator: false,

  // Interpolation options
  interpolation: {
    escapeValue: false, // Vue already escape values
    formatSeparator: ',',
    format(value, format) {
      if (format === 'uppercase') return value.toUpperCase()
      if (format === 'lowercase') return value.toLowerCase()
      return value
    },
  },

  // Detection options
  detection: {
    // Order of detection methods
    order: ['localStorage', 'navigator', 'htmlTag'],

    // Cache user language
    caches: ['localStorage'],

    // Lookup localStorage for the language
    lookupLocalStorage: 'i18nextLng',

    // Convert detected language to our supported languages
    convertDetectedLanguage: (lng: string) => {
      // Map French variants to standard French locale
      if (lng.startsWith('fr')) {
        return 'fr' // Use standard French locale
      }
      // Map English variants to US locale
      if (lng.startsWith('en')) {
        return 'en-US'
      }
      // Default to English
      return 'en'
    },
  },
})

export { I18NextVue, i18next }
export { I18NextVue as default }

// Export translation type for type checking
export type TranslationKeys = keyof typeof enTranslations
