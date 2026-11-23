/**
 * Role-Aware i18n Composable
 * 
 * Enhanced internationalization system that provides contextual translations
 * based on user roles, UI profiles, and organizational context.
 */

import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useUserContext } from './useUserContext'
import { useAdaptiveUI } from './useAdaptiveUI'
import type { UIProfile, RoleCategory } from '@/types/roles'

/**
 * Translation context for role-aware resolution
 */
export interface TranslationContext {
  uiProfile?: UIProfile
  category?: RoleCategory
  organizationType?: 'agency' | 'individual_owner' | 'service_provider'
  deviceType?: 'mobile' | 'tablet' | 'desktop'
  userRole?: string
}

/**
 * Translation resolution options
 */
export interface TranslationOptions {
  context?: Partial<TranslationContext>
  fallbackToDefault?: boolean
  enableContextualFallback?: boolean
  logMissingKeys?: boolean
}

/**
 * Role-aware translation result
 */
export interface RoleTranslationResult {
  value: string
  resolvedKey: string
  context: TranslationContext
  fallbackUsed: boolean
}

/**
 * Main role-aware i18n composable
 */
export function useRoleAwareI18n(options: TranslationOptions = {}) {
  // Default options
  const {
    fallbackToDefault = true,
    enableContextualFallback = true,
    logMissingKeys = false
  } = options

  // Base i18n composable
  const { t: baseT, locale, availableLocales, fallbackLocale } = useI18n()
  
  // User context and adaptive UI
  const userContext = useUserContext()
  const adaptiveUI = useAdaptiveUI()

  // Cached translations for performance
  const translationCache = ref(new Map<string, RoleTranslationResult>())

  // Current translation context
  const currentContext = computed((): TranslationContext => ({
    uiProfile: userContext.primaryRole?.uiProfile,
    category: userContext.primaryRole?.category,
    organizationType: userContext.organizationContext.organizationType,
    deviceType: adaptiveUI.deviceType.value,
    userRole: userContext.primaryRole?.slug,
    ...options.context
  }))

  /**
   * Generate possible translation keys based on context
   */
  const generateTranslationKeys = (baseKey: string, context: TranslationContext): string[] => {
    const keys: string[] = []
    
    // Priority order for key resolution:
    // 1. UI Profile specific: dashboard.title.AGENCY_DASHBOARD
    // 2. Category specific: dashboard.title.agency
    // 3. Organization type: dashboard.title.agency_org
    // 4. Device specific: dashboard.title.mobile
    // 5. Role specific: dashboard.title.property_manager
    // 6. Base key: dashboard.title

    if (context.uiProfile) {
      keys.push(`${baseKey}.${context.uiProfile}`)
    }

    if (context.category) {
      keys.push(`${baseKey}.${context.category}`)
    }

    if (context.organizationType) {
      keys.push(`${baseKey}.${context.organizationType}`)
    }

    if (context.deviceType && context.deviceType !== 'desktop') {
      keys.push(`${baseKey}.${context.deviceType}`)
    }

    if (context.userRole) {
      keys.push(`${baseKey}.${context.userRole}`)
    }

    // Alternative patterns
    if (context.uiProfile) {
      // Pattern: uiProfiles.AGENCY_DASHBOARD.dashboard.title
      const uiProfileKey = baseKey.split('.').slice(1).join('.')
      keys.push(`uiProfiles.${context.uiProfile}.${uiProfileKey}`)
    }

    if (context.category) {
      // Pattern: categories.agency.dashboard.title
      const categoryKey = baseKey.split('.').slice(1).join('.')
      keys.push(`categories.${context.category}.${categoryKey}`)
    }

    // Base key (fallback)
    keys.push(baseKey)

    return keys
  }

  /**
   * Resolve translation with context awareness
   */
  const resolveTranslation = (
    baseKey: string, 
    values?: Record<string, any>,
    context?: TranslationContext
  ): RoleTranslationResult => {
    const effectiveContext = { ...currentContext.value, ...context }
    const cacheKey = `${baseKey}:${JSON.stringify(effectiveContext)}:${JSON.stringify(values)}`

    // Check cache first
    if (translationCache.value.has(cacheKey)) {
      const cached = translationCache.value.get(cacheKey)!
      return cached
    }

    const possibleKeys = generateTranslationKeys(baseKey, effectiveContext)
    let resolvedValue: string | null = null
    let resolvedKey = baseKey
    let fallbackUsed = false

    // Try each key in priority order
    for (const key of possibleKeys) {
      try {
        const translation = baseT(key, values || {})
        
        // Check if translation exists (not just the key returned)
        if (translation !== key) {
          resolvedValue = translation
          resolvedKey = key
          fallbackUsed = key !== baseKey
          break
        }
      } catch (error) {
        // Continue to next key
        continue
      }
    }

    // If no translation found and fallback enabled
    if (!resolvedValue && fallbackToDefault) {
      try {
        resolvedValue = baseT(baseKey, values || {})
        resolvedKey = baseKey
        fallbackUsed = false
      } catch (error) {
        resolvedValue = baseKey // Ultimate fallback
        fallbackUsed = true
      }
    }

    // Log missing keys if enabled
    if (logMissingKeys && (!resolvedValue || resolvedValue === baseKey)) {
      console.warn(`Missing translation for context:`, {
        baseKey,
        context: effectiveContext,
        attemptedKeys: possibleKeys
      })
    }

    const result: RoleTranslationResult = {
      value: resolvedValue || baseKey,
      resolvedKey,
      context: effectiveContext,
      fallbackUsed
    }

    // Cache the result
    translationCache.value.set(cacheKey, result)

    return result
  }

  /**
   * Enhanced translation function with role context
   */
  const tr = (
    key: string, 
    values?: Record<string, any>,
    context?: TranslationContext
  ): string => {
    return resolveTranslation(key, values, context).value
  }

  /**
   * Get detailed translation result with metadata
   */
  const trd = (
    key: string, 
    values?: Record<string, any>,
    context?: TranslationContext
  ): RoleTranslationResult => {
    return resolveTranslation(key, values, context)
  }

  /**
   * Check if a role-specific translation exists
   */
  const hasTranslation = (key: string, context?: TranslationContext): boolean => {
    const effectiveContext = { ...currentContext.value, ...context }
    const possibleKeys = generateTranslationKeys(key, effectiveContext)
    
    return possibleKeys.some(k => {
      try {
        const translation = baseT(k)
        return translation !== k
      } catch {
        return false
      }
    })
  }

  /**
   * Get all possible translation keys for debugging
   */
  const getTranslationKeys = (key: string, context?: TranslationContext): string[] => {
    const effectiveContext = { ...currentContext.value, ...context }
    return generateTranslationKeys(key, effectiveContext)
  }

  /**
   * Clear translation cache
   */
  const clearCache = (): void => {
    translationCache.value.clear()
  }

  /**
   * Pluralization with role context
   */
  const trp = (
    key: string,
    count: number,
    values?: Record<string, any>,
    context?: TranslationContext
  ): string => {
    const pluralKey = count === 1 ? `${key}.singular` : `${key}.plural`
    const finalValues = { ...values, count }
    return tr(pluralKey, finalValues, context)
  }

  // Clear cache when context changes significantly
  watch([() => userContext.primaryRole, () => locale.value], () => {
    clearCache()
  }, { deep: true })

  // Utility methods for common patterns
  const navigationLabel = (section: string): string => 
    tr(`navigation.${section}`)

  const dashboardTitle = (): string => 
    tr('dashboard.title')

  const dashboardSubtitle = (name?: string): string => 
    tr('dashboard.subtitle', { name: name || userContext.userFullName })

  const actionLabel = (action: string): string => 
    tr(`actions.${action}`)

  const errorMessage = (error: string): string => 
    tr(`errors.${error}`)

  const successMessage = (message: string): string => 
    tr(`success.${message}`)

  return {
    // Enhanced translation functions
    tr,
    trd,
    trp,
    
    // Utility functions
    hasTranslation,
    getTranslationKeys,
    clearCache,
    
    // Common patterns
    navigationLabel,
    dashboardTitle,
    dashboardSubtitle,
    actionLabel,
    errorMessage,
    successMessage,
    
    // Context and state
    currentContext,
    translationCache,
    
    // Base i18n properties
    locale,
    availableLocales,
    fallbackLocale,
    
    // Original function for compatibility
    t: baseT
  }
}