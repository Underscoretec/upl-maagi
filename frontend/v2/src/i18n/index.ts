import { createI18n } from 'vue-i18n'

import en, { type MessageSchema } from '@/locales/en'
import fr from '@/locales/fr'
import { DEFAULT_LOCALE, saveLocale, type Locale } from './locales'

export * from './locales'

export const i18n = createI18n<[MessageSchema], Locale, false>({
  legacy: false,
  locale: DEFAULT_LOCALE,
  fallbackLocale: DEFAULT_LOCALE,
  messages: { en, fr },
})

/**
 * Apply a locale everywhere it shows: translations, <html lang>, and the saved
 * preference. The router calls this from the URL; do not call it to switch
 * language — change the route's :locale param instead (see LanguageSwitcher).
 */
export function applyLocale(locale: Locale): void {
  i18n.global.locale.value = locale
  document.documentElement.lang = locale
  saveLocale(locale)
}
