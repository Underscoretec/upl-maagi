import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

export interface NavigationSection {
  id: string
  titleKey: string
  icon: string
  route?: RouteLocationRaw
  badgeType?: 'enhanced' | 'new' | 'urgent' | 'count' | 'status' | 'priority'
  priority: number
  requiresPermission?: string
  quickActions?: string[]
  subsections?: NavigationSubsection[]
  isExpanded?: boolean
  isActive?: boolean
  metadata?: Record<string, any>
}

export interface NavigationSubsection {
  id: string
  titleKey: string
  route: RouteLocationRaw
  badges?: string[]
  requiresPermission?: string
  isActive?: boolean
}

export interface NavigationPerformance {
  cacheHitRate: number
  averageLoadTime: number
  totalNavigations: number
  errorRate: number
  lastOptimization: Date
}

export const useNavigationStore = defineStore('navigation', () => {
  // State
  const sections = ref<NavigationSection[]>([])
  const activeSectionId = ref<string>('')
  const expandedSections = ref<Set<string>>(new Set())
  const cacheStrategy = ref<'aggressive' | 'moderate' | 'minimal'>('aggressive')
  const performanceMode = ref<'optimized' | 'standard' | 'debug'>('optimized')
  const isLoading = ref(false)
  const lastUpdated = ref<Date>(new Date())

  // Performance tracking
  const performance = ref<NavigationPerformance>({
    cacheHitRate: 0,
    averageLoadTime: 0,
    totalNavigations: 0,
    errorRate: 0,
    lastOptimization: new Date()
  })

  // Cache for computed values
  const navigationCache = ref<Map<string, any>>(new Map())

  // Getters
  const visibleSections = computed(() => {
    const cacheKey = 'visibleSections'
    if (cacheStrategy.value === 'aggressive' && navigationCache.value.has(cacheKey)) {
      performance.value.cacheHitRate += 1
      return navigationCache.value.get(cacheKey)
    }

    const result = sections.value
      .filter(section => !section.requiresPermission) // Will be enhanced with actual permission check
      .sort((a, b) => a.priority - b.priority)

    if (cacheStrategy.value === 'aggressive') {
      navigationCache.value.set(cacheKey, result)
    }

    return result
  })

  const activeSection = computed(() => {
    return sections.value.find(section => section.id === activeSectionId.value)
  })

  const navigationStats = computed(() => {
    try {
      return {
        totalSections: sections.value.length,
        visibleSections: visibleSections.value.length,
        expandedSections: expandedSections.value.size,
        hasActiveSection: !!activeSection.value,
        cacheSize: navigationCache.value.size,
        performanceScore: Math.round(
          (performance.value.cacheHitRate * 0.4) +
          ((1 - performance.value.errorRate) * 0.3) +
          (Math.max(0, 1 - performance.value.averageLoadTime / 1000) * 0.3)
        )
      }
    } catch (error) {
      console.warn('Navigation stats error:', error)
      return {
        totalSections: 0,
        visibleSections: 0,
        expandedSections: 0,
        hasActiveSection: false,
        cacheSize: 0,
        performanceScore: 0
      }
    }
  })

  const sectionsByCategory = computed(() => {
    try {
      const categories: Record<string, NavigationSection[]> = {}

      visibleSections.value.forEach(section => {
        const category = section.metadata?.category || 'default'
        if (!categories[category]) {
          categories[category] = []
        }
        categories[category].push(section)
      })

      return categories
    } catch (error) {
      console.warn('Sections by category error:', error)
      return {}
    }
  })

  // Actions
  const initializeNavigation = async (initialSections: NavigationSection[]) => {
    isLoading.value = true
    const startTime = typeof performance.value !== 'undefined' && performance.value.now ? (typeof performance.value !== 'undefined' && performance.value.now ? performance.value.now() : Date.now()) : Date.now()

    try {
      sections.value = initialSections.map(section => ({
        ...section,
        isExpanded: false,
        isActive: false
      }))

      // Set default active section
      if (sections.value.length > 0 && !activeSectionId.value) {
        activeSectionId.value = sections.value[0].id
        sections.value[0].isActive = true
      }

      lastUpdated.value = new Date()
    } catch (error) {
      console.error('Failed to initialize navigation:', error)
      performance.value.errorRate += 1
    } finally {
      const loadTime = (typeof performance.value !== 'undefined' && performance.value.now ? performance.value.now() : Date.now()) - startTime
      performance.value.averageLoadTime =
        (performance.value.averageLoadTime + loadTime) / 2
      performance.value.totalNavigations += 1
      isLoading.value = false
    }
  }

  const setActiveSection = (sectionId: string) => {
    const startTime = typeof performance.value !== 'undefined' && performance.value.now ? (typeof performance.value !== 'undefined' && performance.value.now ? performance.value.now() : Date.now()) : Date.now()

    // Clear previous active states
    sections.value.forEach(section => {
      section.isActive = section.id === sectionId
    })

    activeSectionId.value = sectionId

    // Track navigation performance
    const navigationTime = (typeof performance.value !== 'undefined' && performance.value.now ? performance.value.now() : Date.now()) - startTime
    performance.value.averageLoadTime =
      (performance.value.averageLoadTime + navigationTime) / 2
    performance.value.totalNavigations += 1

    // Clear cache when navigation changes
    if (cacheStrategy.value !== 'aggressive') {
      invalidateCache()
    }
  }

  const toggleSectionExpansion = (sectionId: string) => {
    const section = sections.value.find(s => s.id === sectionId)
    if (!section) return

    section.isExpanded = !section.isExpanded

    if (section.isExpanded) {
      expandedSections.value.add(sectionId)
    } else {
      expandedSections.value.delete(sectionId)
    }

    // Invalidate relevant cache entries
    navigationCache.value.delete(`section-${sectionId}`)
  }

  const updateSectionBadge = (sectionId: string, badgeType: NavigationSection['badgeType']) => {
    const section = sections.value.find(s => s.id === sectionId)
    if (section) {
      section.badgeType = badgeType
      invalidateCache(`section-${sectionId}`)
    }
  }

  const addQuickAction = (sectionId: string, actionId: string) => {
    const section = sections.value.find(s => s.id === sectionId)
    if (section) {
      section.quickActions = section.quickActions || []
      if (!section.quickActions.includes(actionId)) {
        section.quickActions.push(actionId)
      }
    }
  }

  const removeQuickAction = (sectionId: string, actionId: string) => {
    const section = sections.value.find(s => s.id === sectionId)
    if (section && section.quickActions) {
      section.quickActions = section.quickActions.filter(id => id !== actionId)
    }
  }

  const setCacheStrategy = (strategy: typeof cacheStrategy.value) => {
    cacheStrategy.value = strategy
    if (strategy === 'minimal') {
      invalidateCache()
    }
  }

  const setPerformanceMode = (mode: typeof performanceMode.value) => {
    performanceMode.value = mode
    if (mode === 'debug') {
      console.log('Navigation Performance Stats:', navigationStats.value)
      console.log('Navigation Cache:', navigationCache.value)
    }
  }

  const invalidateCache = (key?: string) => {
    if (key) {
      navigationCache.value.delete(key)
    } else {
      navigationCache.value.clear()
    }
  }

  const optimizePerformance = () => {
    const startTime = typeof performance.value !== 'undefined' && performance.value.now ? (typeof performance.value !== 'undefined' && performance.value.now ? performance.value.now() : Date.now()) : Date.now()

    // Clear old cache entries
    navigationCache.value.clear()

    // Reset performance counters
    performance.value.cacheHitRate = 0
    performance.value.errorRate = 0
    performance.value.lastOptimization = new Date()

    // Pre-compute frequently accessed values
    if (cacheStrategy.value === 'aggressive') {
      const _ = visibleSections.value // Trigger computation and caching
    }

    const optimizationTime = (typeof performance.value !== 'undefined' && performance.value.now ? performance.value.now() : Date.now()) - startTime
    console.log(`Navigation optimization completed in ${optimizationTime.toFixed(2)}ms`)
  }

  const getSectionById = (sectionId: string) => {
    const cacheKey = `section-${sectionId}`
    if (navigationCache.value.has(cacheKey)) {
      performance.value.cacheHitRate += 1
      return navigationCache.value.get(cacheKey)
    }

    const section = sections.value.find(s => s.id === sectionId)
    if (section && cacheStrategy.value !== 'minimal') {
      navigationCache.value.set(cacheKey, section)
    }

    return section
  }

  const isExpanded = (sectionId: string) => {
    return expandedSections.value.has(sectionId)
  }

  const getQuickActions = (sectionId: string) => {
    const section = getSectionById(sectionId)
    return section?.quickActions || []
  }

  const resetNavigation = () => {
    sections.value = []
    activeSectionId.value = ''
    expandedSections.value.clear()
    invalidateCache()
    performance.value = {
      cacheHitRate: 0,
      averageLoadTime: 0,
      totalNavigations: 0,
      errorRate: 0,
      lastOptimization: new Date()
    }
  }

  return {
    // State
    sections,
    activeSectionId,
    expandedSections,
    cacheStrategy,
    performanceMode,
    isLoading,
    lastUpdated,
    performance,

    // Getters
    visibleSections,
    activeSection,
    navigationStats,
    sectionsByCategory,

    // Actions
    initializeNavigation,
    setActiveSection,
    toggleSectionExpansion,
    updateSectionBadge,
    addQuickAction,
    removeQuickAction,
    setCacheStrategy,
    setPerformanceMode,
    invalidateCache,
    optimizePerformance,
    getSectionById,
    isExpanded,
    getQuickActions,
    resetNavigation
  }
})