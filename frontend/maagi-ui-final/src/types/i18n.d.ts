import 'vue'
import type en from '../i18n/locales/en.json'

declare module 'vue' {
  interface ComponentCustomProperties {
    $t: (key: string, params?: Record<string, unknown>) => string
    $i18next: {
      language: string
    }
  }
}

// Define translation key types for type checking
export type TranslationKeys = DeepKeys<typeof en>

type DeepKeys<T> = T extends object
  ? {
      [K in keyof T]: K extends string
        ? T[K] extends object
          ? `${K}.${DeepKeys<T[K]>}`
          : K
        : never
    }[keyof T]
  : never
