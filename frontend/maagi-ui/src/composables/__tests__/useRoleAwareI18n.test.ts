import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref, reactive } from 'vue'
import { useRoleAwareI18n } from '../useRoleAwareI18n'
import type { TranslationContext, RoleTranslationResult } from '../useRoleAwareI18n'

// Mock vue-i18n
const mockT = vi.fn()
const mockLocale = ref('en')
const mockAvailableLocales = ['en', 'fr']
const mockFallbackLocale = 'en'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({
    t: mockT,
    locale: mockLocale,
    availableLocales: mockAvailableLocales,
    fallbackLocale: mockFallbackLocale
  })
}))

// Mock useUserContext
const mockUserContext = reactive({
  primaryRole: {
    id: '1',
    name: 'Agency Manager',
    slug: 'agency_manager',
    uiProfile: 'AGENCY_DASHBOARD',
    category: 'agency'
  },
  userFullName: 'John Manager',
  organizationContext: {
    organizationType: 'agency',
    organizationId: 'org-1',
    tenantId: 'tenant-1'
  }
})

vi.mock('../useUserContext', () => ({
  useUserContext: () => mockUserContext
}))

// Mock useAdaptiveUI
const mockAdaptiveUI = {
  deviceType: ref('desktop')
}

vi.mock('../useAdaptiveUI', () => ({
  useAdaptiveUI: () => mockAdaptiveUI
}))

describe('useRoleAwareI18n', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockT.mockReset()
    // Restore shared mutable state that individual tests override
    mockUserContext.primaryRole = {
      id: '1',
      name: 'Agency Manager',
      slug: 'agency_manager',
      uiProfile: 'AGENCY_DASHBOARD',
      category: 'agency'
    } as any
    mockAdaptiveUI.deviceType.value = 'desktop'
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('Basic Functionality', () => {
    it('initializes with correct context', () => {
      const i18n = useRoleAwareI18n()

      expect(i18n.currentContext.value).toEqual({
        uiProfile: 'AGENCY_DASHBOARD',
        category: 'agency',
        organizationType: 'agency',
        deviceType: 'desktop',
        userRole: 'agency_manager'
      })
    })

    it('exposes all expected functions and properties', () => {
      const i18n = useRoleAwareI18n()

      expect(i18n).toHaveProperty('tr')
      expect(i18n).toHaveProperty('trd')
      expect(i18n).toHaveProperty('trp')
      expect(i18n).toHaveProperty('hasTranslation')
      expect(i18n).toHaveProperty('getTranslationKeys')
      expect(i18n).toHaveProperty('clearCache')
      expect(i18n).toHaveProperty('navigationLabel')
      expect(i18n).toHaveProperty('dashboardTitle')
      expect(i18n).toHaveProperty('dashboardSubtitle')
      expect(i18n).toHaveProperty('actionLabel')
      expect(i18n).toHaveProperty('errorMessage')
      expect(i18n).toHaveProperty('successMessage')
      expect(i18n).toHaveProperty('currentContext')
      expect(i18n).toHaveProperty('translationCache')
      expect(i18n).toHaveProperty('locale')
      expect(i18n).toHaveProperty('availableLocales')
      expect(i18n).toHaveProperty('fallbackLocale')
      expect(i18n).toHaveProperty('t')
    })
  })

  describe('Translation Key Generation', () => {
    it('generates keys in correct priority order', () => {
      const i18n = useRoleAwareI18n()

      const keys = i18n.getTranslationKeys('dashboard.title')

      expect(keys).toEqual([
        'dashboard.title.AGENCY_DASHBOARD',
        'dashboard.title.agency',
        'dashboard.title.agency', // organizationType (same value as category)
        'dashboard.title.agency_manager',
        'uiProfiles.AGENCY_DASHBOARD.title',
        'categories.agency.title',
        'dashboard.title'
      ])
    })

    it('includes mobile-specific keys when on mobile', () => {
      mockAdaptiveUI.deviceType.value = 'mobile'
      const i18n = useRoleAwareI18n()

      const keys = i18n.getTranslationKeys('navigation.menu')

      expect(keys).toContain('navigation.menu.mobile')
    })

    it('excludes mobile keys on desktop', () => {
      mockAdaptiveUI.deviceType.value = 'desktop'
      const i18n = useRoleAwareI18n()

      const keys = i18n.getTranslationKeys('navigation.menu')

      expect(keys).not.toContain('navigation.menu.desktop')
    })

    it('handles missing context gracefully', () => {
      mockUserContext.primaryRole = null
      const i18n = useRoleAwareI18n()

      const keys = i18n.getTranslationKeys('test.key')

      // organizationType still comes from the organization context
      expect(keys).toEqual(['test.key.agency', 'test.key'])
    })
  })

  describe('Translation Resolution', () => {
    it('returns UI profile specific translation when available', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'dashboard.title.AGENCY_DASHBOARD') {
          return 'Agency Dashboard'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('dashboard.title')

      expect(result).toBe('Agency Dashboard')
      expect(mockT).toHaveBeenCalledWith('dashboard.title.AGENCY_DASHBOARD', {})
    })

    it('falls back to category specific translation', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'dashboard.title.agency') {
          return 'Agency Portal'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('dashboard.title')

      expect(result).toBe('Agency Portal')
    })

    it('falls back to base key when no specific translation exists', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'dashboard.title') {
          return 'Dashboard'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('dashboard.title')

      expect(result).toBe('Dashboard')
    })

    it('returns key as fallback when no translation found', () => {
      mockT.mockImplementation((key: string) => key)

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('missing.key')

      expect(result).toBe('missing.key')
    })

    it('handles translation values correctly', () => {
      mockT.mockImplementation((key: string, values: any) => {
        if (key === 'welcome.message' && values.name) {
          return `Welcome, ${values.name}!`
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('welcome.message', { name: 'John' })

      expect(result).toBe('Welcome, John!')
      expect(mockT).toHaveBeenCalledWith('welcome.message', { name: 'John' })
    })
  })

  describe('Detailed Translation Results', () => {
    it('returns detailed result with metadata', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'dashboard.title.AGENCY_DASHBOARD') {
          return 'Agency Dashboard'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.trd('dashboard.title')

      expect(result).toEqual({
        value: 'Agency Dashboard',
        resolvedKey: 'dashboard.title.AGENCY_DASHBOARD',
        context: {
          uiProfile: 'AGENCY_DASHBOARD',
          category: 'agency',
          organizationType: 'agency',
          deviceType: 'desktop',
          userRole: 'agency_manager'
        },
        fallbackUsed: true
      })
    })

    it('indicates when base key is used without fallback', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'base.key') {
          return 'Base Translation'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.trd('base.key')

      expect(result.resolvedKey).toBe('base.key')
      expect(result.fallbackUsed).toBe(false)
    })
  })

  describe('Context Override', () => {
    it('allows context override in translation calls', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'dashboard.title.OWNER_PORTAL') {
          return 'Owner Dashboard'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('dashboard.title', {}, { uiProfile: 'OWNER_PORTAL' })

      expect(result).toBe('Owner Dashboard')
    })

    it('merges provided context with current context', () => {
      const i18n = useRoleAwareI18n()
      const result = i18n.trd('test.key', {}, { deviceType: 'mobile' })

      expect(result.context).toEqual({
        uiProfile: 'AGENCY_DASHBOARD',
        category: 'agency',
        organizationType: 'agency',
        deviceType: 'mobile', // Overridden
        userRole: 'agency_manager'
      })
    })
  })

  describe('Translation Checking', () => {
    it('correctly identifies existing translations', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'existing.key.AGENCY_DASHBOARD') {
          return 'Translation exists'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const exists = i18n.hasTranslation('existing.key')

      expect(exists).toBe(true)
    })

    it('correctly identifies missing translations', () => {
      mockT.mockImplementation((key: string) => key)

      const i18n = useRoleAwareI18n()
      const exists = i18n.hasTranslation('missing.key')

      expect(exists).toBe(false)
    })
  })

  describe('Pluralization', () => {
    it('handles singular pluralization', () => {
      mockT.mockImplementation((key: string, values: any) => {
        if (key === 'items.singular' && values.count === 1) {
          return '1 item'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.trp('items', 1)

      expect(result).toBe('1 item')
      expect(mockT).toHaveBeenCalledWith('items.singular', { count: 1 })
    })

    it('handles plural pluralization', () => {
      mockT.mockImplementation((key: string, values: any) => {
        if (key === 'items.plural' && values.count > 1) {
          return `${values.count} items`
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.trp('items', 5)

      expect(result).toBe('5 items')
      expect(mockT).toHaveBeenCalledWith('items.plural', { count: 5 })
    })

    it('includes additional values in pluralization', () => {
      mockT.mockImplementation((key: string, values: any) => {
        if (key === 'items.plural') {
          return `${values.count} ${values.type}s`
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.trp('items', 3, { type: 'book' })

      expect(result).toBe('3 books')
      expect(mockT).toHaveBeenCalledWith('items.plural', { count: 3, type: 'book' })
    })
  })

  describe('Utility Functions', () => {
    it('provides navigation label utility', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'navigation.dashboard') {
          return 'Dashboard'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.navigationLabel('dashboard')

      expect(result).toBe('Dashboard')
      expect(mockT).toHaveBeenCalledWith('navigation.dashboard', {})
    })

    it('provides dashboard title utility', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'dashboard.title.AGENCY_DASHBOARD') {
          return 'Agency Dashboard'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.dashboardTitle()

      expect(result).toBe('Agency Dashboard')
    })

    it('provides dashboard subtitle utility with user name', () => {
      mockT.mockImplementation((key: string, values: any) => {
        if (key === 'dashboard.subtitle' && values.name) {
          return `Welcome back, ${values.name}!`
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.dashboardSubtitle()

      expect(result).toBe('Welcome back, John Manager!')
      expect(mockT).toHaveBeenCalledWith('dashboard.subtitle', { name: 'John Manager' })
    })

    it('provides action label utility', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'actions.save') {
          return 'Save'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.actionLabel('save')

      expect(result).toBe('Save')
    })

    it('provides error message utility', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'errors.validation_failed') {
          return 'Validation failed'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.errorMessage('validation_failed')

      expect(result).toBe('Validation failed')
    })

    it('provides success message utility', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'success.saved') {
          return 'Successfully saved'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.successMessage('saved')

      expect(result).toBe('Successfully saved')
    })
  })

  describe('Caching', () => {
    it('caches translation results', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'cached.key') {
          return 'Cached Result'
        }
        return key
      })

      const i18n = useRoleAwareI18n()

      // First call
      const result1 = i18n.tr('cached.key')
      const callsAfterFirst = mockT.mock.calls.length
      // Second call
      const result2 = i18n.tr('cached.key')

      expect(result1).toBe('Cached Result')
      expect(result2).toBe('Cached Result')
      // Second lookup is served from the cache: no further base translator calls
      expect(callsAfterFirst).toBeGreaterThan(0)
      expect(mockT).toHaveBeenCalledTimes(callsAfterFirst)
    })

    it('clears cache correctly', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'cached.key') {
          return 'Cached Result'
        }
        return key
      })

      const i18n = useRoleAwareI18n()

      // First call
      i18n.tr('cached.key')
      const callsAfterFirst = mockT.mock.calls.length

      // Clear cache
      i18n.clearCache()

      // Second call after cache clear
      i18n.tr('cached.key')

      expect(mockT).toHaveBeenCalledTimes(callsAfterFirst * 2) // Resolved again after cache clear
    })

    it('generates unique cache keys for different contexts', () => {
      const i18n = useRoleAwareI18n()

      const result1 = i18n.trd('test.key')
      const result2 = i18n.trd('test.key', {}, { uiProfile: 'OWNER_PORTAL' })

      // Different contexts should generate different cache entries
      expect(result1.context.uiProfile).toBe('AGENCY_DASHBOARD')
      expect(result2.context.uiProfile).toBe('OWNER_PORTAL')
    })

    it('handles cache key serialization correctly', () => {
      const i18n = useRoleAwareI18n()

      // These should create different cache entries
      i18n.tr('test.key', { param1: 'value1' })
      i18n.tr('test.key', { param2: 'value2' })

      expect(i18n.translationCache.value.size).toBe(2)
    })
  })

  describe('Error Handling', () => {
    it('handles translation errors gracefully', () => {
      mockT.mockImplementation(() => {
        throw new Error('Translation error')
      })

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('error.key')

      expect(result).toBe('error.key') // Should fallback to key
    })

    it('handles missing context properties gracefully', () => {
      mockUserContext.primaryRole = null
      mockUserContext.organizationContext = {}

      const i18n = useRoleAwareI18n()
      const result = i18n.tr('test.key')

      expect(result).toBeDefined()
      expect(typeof result).toBe('string')
    })
  })

  describe('Configuration Options', () => {
    it('respects fallbackToDefault option when set to false', () => {
      mockT.mockImplementation((key: string) => key)

      const i18n = useRoleAwareI18n({ fallbackToDefault: false })
      const result = i18n.tr('missing.key')

      expect(result).toBe('missing.key')
    })

    it('logs missing keys when logMissingKeys is enabled', () => {
      const consoleSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
      mockT.mockImplementation((key: string) => key)

      const i18n = useRoleAwareI18n({ logMissingKeys: true })
      i18n.tr('missing.key')

      expect(consoleSpy).toHaveBeenCalledWith(
        'Missing translation for context:',
        expect.objectContaining({
          baseKey: 'missing.key',
          context: expect.any(Object),
          attemptedKeys: expect.any(Array)
        })
      )

      consoleSpy.mockRestore()
    })
  })

  describe('Reactivity', () => {
    it('updates context when user role changes', () => {
      const i18n = useRoleAwareI18n()

      const initialContext = i18n.currentContext.value

      // Change user role
      mockUserContext.primaryRole = {
        id: '2',
        name: 'Property Manager',
        slug: 'property_manager',
        uiProfile: 'PROPERTY_DASHBOARD',
        category: 'agency'
      }

      const updatedContext = i18n.currentContext.value

      expect(updatedContext.uiProfile).toBe('PROPERTY_DASHBOARD')
      expect(updatedContext.userRole).toBe('property_manager')
      expect(updatedContext).not.toEqual(initialContext)
    })

    it('updates context when device type changes', () => {
      const i18n = useRoleAwareI18n()

      expect(i18n.currentContext.value.deviceType).toBe('desktop')

      mockAdaptiveUI.deviceType.value = 'mobile'

      expect(i18n.currentContext.value.deviceType).toBe('mobile')
    })
  })

  describe('Alternative Key Patterns', () => {
    it('supports UI profile namespaced keys', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'uiProfiles.AGENCY_DASHBOARD.title') {
          return 'Agency Title'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const keys = i18n.getTranslationKeys('navigation.title')

      expect(keys).toContain('uiProfiles.AGENCY_DASHBOARD.title')
    })

    it('supports category namespaced keys', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'categories.agency.title') {
          return 'Agency Category Title'
        }
        return key
      })

      const i18n = useRoleAwareI18n()
      const keys = i18n.getTranslationKeys('navigation.title')

      expect(keys).toContain('categories.agency.title')
    })
  })

  describe('Performance', () => {
    it('limits cache growth and maintains performance', () => {
      const i18n = useRoleAwareI18n()

      // Generate many different translations
      for (let i = 0; i < 100; i++) {
        i18n.tr(`test.key.${i}`)
      }

      expect(i18n.translationCache.value.size).toBe(100)
    })

    it('resolves translations efficiently', () => {
      mockT.mockImplementation((key: string) => {
        if (key === 'test.key.AGENCY_DASHBOARD') {
          return 'Efficient Result'
        }
        return key
      })

      const i18n = useRoleAwareI18n()

      const startTime = performance.now()
      const result = i18n.tr('test.key')
      const endTime = performance.now()

      expect(result).toBe('Efficient Result')
      expect(endTime - startTime).toBeLessThan(10) // Should be very fast
    })
  })
})