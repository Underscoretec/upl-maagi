/**
 * Validates translation keys to ensure consistency
 * This script can be run during build to catch missing keys
 */

import enTranslations from './locales/en.json'
import frTranslations from './locales/fr.json'

type TranslationValue = string | TranslationData

interface TranslationData {
  [key: string]: TranslationValue
}

function flatten(obj: TranslationData, prefix = ''): string[] {
  const keys: string[] = []
  for (const key in obj) {
    if (Object.prototype.hasOwnProperty.call(obj, key)) {
      const fullKey = prefix ? `${prefix}.${key}` : key
      const value = obj[key]
      if (typeof value === 'object' && value !== null && typeof value === 'object') {
        keys.push(...flatten(value as TranslationData, fullKey))
      } else {
        keys.push(fullKey)
      }
    }
  }
  return keys
}

export function validateTranslations() {
  const enKeys = flatten(enTranslations)
  const frKeys = flatten(frTranslations)

  const enKeysSet = new Set(enKeys)
  const frKeysSet = new Set(frKeys)

  const missingInFrench = enKeys.filter((key) => !frKeysSet.has(key))
  const missingInEnglish = frKeys.filter((key) => !enKeysSet.has(key))

  const errors: string[] = []

  if (missingInFrench.length > 0) {
    errors.push(`Missing in French translations: ${missingInFrench.join(', ')}`)
  }

  if (missingInEnglish.length > 0) {
    errors.push(`Missing in English translations: ${missingInEnglish.join(', ')}`)
  }

  return {
    valid: errors.length === 0,
    errors,
    enKeys,
    frKeys,
  }
}

// Auto-validate on import (during development)
// Only run in browser context (not in Node script validation)
if (typeof window !== 'undefined' && import.meta.env?.DEV) {
  const result = validateTranslations()
  if (!result.valid) {
    console.warn('Translation validation warnings:')
    result.errors.forEach((error) => console.warn(error))
  }
}
