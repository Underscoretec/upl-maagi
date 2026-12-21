import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'

interface FilterCriteria {
  search: string
  status: string[]
  plan: string[]
  healthScore: {
    min: number
    max: number
  }
  dateRange: {
    field: 'createdAt' | 'lastActive'
    start: string | null
    end: string | null
  }
  userCount: {
    min: number
    max: number
  }
  tags: string[]
  sortBy: string
  sortOrder: 'asc' | 'desc'
}

interface Tenant {
  id: string
  name: string
  domain: string
  status: 'active' | 'inactive' | 'suspended' | 'onboarding' | 'trial'
  adminEmail?: string
  healthScore: number
  activeUsers: number
  maxUsers: number
  plan: string
  createdAt: string
  lastActive: string
  tags?: string[]
}

export function useAdvancedTenantFiltering() {
  const { t } = useI18n()

  // Default filter criteria
  const defaultFilters: FilterCriteria = {
    search: '',
    status: [],
    plan: [],
    healthScore: { min: 0, max: 100 },
    dateRange: { field: 'createdAt', start: null, end: null },
    userCount: { min: 0, max: 1000 },
    tags: [],
    sortBy: 'name',
    sortOrder: 'asc'
  }

  // Reactive filter state
  const filters = ref<FilterCriteria>({ ...defaultFilters })
  const savedFilters = ref<{ name: string; filters: FilterCriteria }[]>([])

  // Quick filter presets
  const quickFilters = computed(() => [
    {
      id: 'active-tenants',
      name: t('tenant.filters.presets.activeTenants'),
      description: t('tenant.filters.presets.activeTenantsDesc'),
      icon: 'CheckCircleIcon',
      filters: { ...defaultFilters, status: ['active'] }
    },
    {
      id: 'trial-tenants',
      name: t('tenant.filters.presets.trialTenants'),
      description: t('tenant.filters.presets.trialTenantsDesc'),
      icon: 'ClockIcon',
      filters: { ...defaultFilters, status: ['trial'] }
    },
    {
      id: 'high-risk',
      name: t('tenant.filters.presets.highRisk'),
      description: t('tenant.filters.presets.highRiskDesc'),
      icon: 'ExclamationTriangleIcon',
      filters: { ...defaultFilters, healthScore: { min: 0, max: 50 }, status: ['active'] }
    },
    {
      id: 'large-tenants',
      name: t('tenant.filters.presets.largeTenants'),
      description: t('tenant.filters.presets.largeTenantsDesc'),
      icon: 'BuildingOffice2Icon',
      filters: { ...defaultFilters, userCount: { min: 50, max: 1000 } }
    },
    {
      id: 'recently-created',
      name: t('tenant.filters.presets.recentlyCreated'),
      description: t('tenant.filters.presets.recentlyCreatedDesc'),
      icon: 'SparklesIcon',
      filters: {
        ...defaultFilters,
        dateRange: {
          field: 'createdAt',
          start: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
          end: new Date().toISOString().split('T')[0]
        }
      }
    },
    {
      id: 'inactive-tenants',
      name: t('tenant.filters.presets.inactiveTenants'),
      description: t('tenant.filters.presets.inactiveTenantsDesc'),
      icon: 'PauseIcon',
      filters: { ...defaultFilters, status: ['inactive', 'suspended'] }
    }
  ])

  // Available filter options
  const filterOptions = computed(() => ({
    status: [
      { value: 'active', label: t('tenant.status.active'), color: 'green' },
      { value: 'inactive', label: t('tenant.status.inactive'), color: 'gray' },
      { value: 'suspended', label: t('tenant.status.suspended'), color: 'red' },
      { value: 'onboarding', label: t('tenant.status.onboarding'), color: 'blue' },
      { value: 'trial', label: t('tenant.status.trial'), color: 'yellow' }
    ],
    plan: [
      { value: 'starter', label: t('tenant.plans.starter') },
      { value: 'professional', label: t('tenant.plans.professional') },
      { value: 'enterprise', label: t('tenant.plans.enterprise') },
      { value: 'trial', label: t('tenant.plans.trial') }
    ],
    sortBy: [
      { value: 'name', label: t('tenant.list.columns.organization') },
      { value: 'status', label: t('tenant.list.columns.status') },
      { value: 'healthScore', label: t('tenant.list.columns.healthScore') },
      { value: 'activeUsers', label: t('tenant.list.columns.users') },
      { value: 'plan', label: t('tenant.list.columns.plan') },
      { value: 'createdAt', label: t('tenant.list.columns.created') },
      { value: 'lastActive', label: t('tenant.list.columns.lastActive') }
    ],
    dateFields: [
      { value: 'createdAt', label: t('tenant.filters.dateFields.createdAt') },
      { value: 'lastActive', label: t('tenant.filters.dateFields.lastActive') }
    ]
  }))

  // Filter tenants based on criteria
  const filterTenants = (tenants: Tenant[]): Tenant[] => {
    let filtered = [...tenants]

    // Text search
    if (filters.value.search.trim()) {
      const searchTerm = filters.value.search.toLowerCase()
      filtered = filtered.filter(tenant =>
        matchesSearch(tenant.name, searchTerm) ||
        matchesSearch(tenant.domain, searchTerm) ||
        matchesSearch(tenant.adminEmail, searchTerm) ||
        matchesSearch(tenant.plan, searchTerm)
      )
    }

    // Status filter
    if (filters.value.status.length > 0) {
      filtered = filtered.filter(tenant =>
        filters.value.status.includes(tenant.status)
      )
    }

    // Plan filter
    if (filters.value.plan.length > 0) {
      filtered = filtered.filter(tenant =>
        filters.value.plan.includes(tenant.plan.toLowerCase())
      )
    }

    // Health score range
    filtered = filtered.filter(tenant =>
      tenant.healthScore >= filters.value.healthScore.min &&
      tenant.healthScore <= filters.value.healthScore.max
    )

    // User count range
    filtered = filtered.filter(tenant =>
      tenant.activeUsers >= filters.value.userCount.min &&
      tenant.activeUsers <= filters.value.userCount.max
    )

    // Date range filter
    if (filters.value.dateRange.start || filters.value.dateRange.end) {
      filtered = filtered.filter(tenant => {
        const dateField = filters.value.dateRange.field
        const tenantDate = new Date(tenant[dateField])

        if (filters.value.dateRange.start && filters.value.dateRange.end) {
          const startDate = new Date(filters.value.dateRange.start)
          const endDate = new Date(filters.value.dateRange.end)
          return tenantDate >= startDate && tenantDate <= endDate
        } else if (filters.value.dateRange.start) {
          const startDate = new Date(filters.value.dateRange.start)
          return tenantDate >= startDate
        } else if (filters.value.dateRange.end) {
          const endDate = new Date(filters.value.dateRange.end)
          return tenantDate <= endDate
        }

        return true
      })
    }

    // Tags filter
    if (filters.value.tags.length > 0) {
      filtered = filtered.filter(tenant =>
        tenant.tags && filters.value.tags.some(tag => tenant.tags!.includes(tag))
      )
    }

    // Sort results
    filtered.sort((a, b) => {
      const field = filters.value.sortBy as keyof Tenant
      let aValue = a[field]
      let bValue = b[field]

      // Handle different data types
      if (typeof aValue === 'string') {
        aValue = aValue.toLowerCase()
        bValue = (bValue as string).toLowerCase()
      }

      if (typeof aValue === 'number') {
        return filters.value.sortOrder === 'asc'
          ? (aValue as number) - (bValue as number)
          : (bValue as number) - (aValue as number)
      }

      // String comparison
      if (aValue < bValue) return filters.value.sortOrder === 'asc' ? -1 : 1
      if (aValue > bValue) return filters.value.sortOrder === 'asc' ? 1 : -1
      return 0
    })

    return filtered
  }

  // Statistics about filtered results
  const getFilterStats = (originalTenants: Tenant[], filteredTenants: Tenant[]) => {
    return {
      total: originalTenants.length,
      filtered: filteredTenants.length,
      hidden: originalTenants.length - filteredTenants.length,
      percentage: originalTenants.length > 0
        ? Math.round((filteredTenants.length / originalTenants.length) * 100)
        : 0,
      statusBreakdown: filteredTenants.reduce((acc, tenant) => {
        acc[tenant.status] = (acc[tenant.status] || 0) + 1
        return acc
      }, {} as Record<string, number>),
      planBreakdown: filteredTenants.reduce((acc, tenant) => {
        acc[tenant.plan] = (acc[tenant.plan] || 0) + 1
        return acc
      }, {} as Record<string, number>)
    }
  }

  // Methods
  const applyQuickFilter = (quickFilterId: string) => {
    const preset = quickFilters.value.find(f => f.id === quickFilterId)
    if (preset) {
      filters.value = { ...preset.filters }
    }
  }

  const resetFilters = () => {
    filters.value = { ...defaultFilters }
  }

  const saveCurrentFilters = (name: string) => {
    const existingIndex = savedFilters.value.findIndex(f => f.name === name)
    const filterSet = { name, filters: { ...filters.value } }

    if (existingIndex >= 0) {
      savedFilters.value[existingIndex] = filterSet
    } else {
      savedFilters.value.push(filterSet)
    }

    // Persist to localStorage
    localStorage.setItem('maagi-tenant-filters', JSON.stringify(savedFilters.value))
  }

  const loadSavedFilters = (name: string) => {
    const saved = savedFilters.value.find(f => f.name === name)
    if (saved) {
      filters.value = { ...saved.filters }
    }
  }

  const deleteSavedFilters = (name: string) => {
    const index = savedFilters.value.findIndex(f => f.name === name)
    if (index >= 0) {
      savedFilters.value.splice(index, 1)
      localStorage.setItem('maagi-tenant-filters', JSON.stringify(savedFilters.value))
    }
  }

  const hasActiveFilters = computed(() => {
    return filters.value.search.trim() !== '' ||
           filters.value.status.length > 0 ||
           filters.value.plan.length > 0 ||
           filters.value.healthScore.min !== defaultFilters.healthScore.min ||
           filters.value.healthScore.max !== defaultFilters.healthScore.max ||
           filters.value.userCount.min !== defaultFilters.userCount.min ||
           filters.value.userCount.max !== defaultFilters.userCount.max ||
           filters.value.dateRange.start !== null ||
           filters.value.dateRange.end !== null ||
           filters.value.tags.length > 0
  })

  const activeFilterCount = computed(() => {
    let count = 0
    if (filters.value.search.trim()) count++
    if (filters.value.status.length > 0) count++
    if (filters.value.plan.length > 0) count++
    if (filters.value.healthScore.min !== defaultFilters.healthScore.min ||
        filters.value.healthScore.max !== defaultFilters.healthScore.max) count++
    if (filters.value.userCount.min !== defaultFilters.userCount.min ||
        filters.value.userCount.max !== defaultFilters.userCount.max) count++
    if (filters.value.dateRange.start || filters.value.dateRange.end) count++
    if (filters.value.tags.length > 0) count++
    return count
  })

  // Load saved filters from localStorage on initialization
  const loadStoredFilters = () => {
    try {
      const stored = localStorage.getItem('maagi-tenant-filters')
      if (stored) {
        savedFilters.value = JSON.parse(stored)
      }
    } catch (error) {
      console.warn('Failed to load saved filters:', error)
    }
  }

  // Initialize
  loadStoredFilters()

  return {
    // State
    filters,
    savedFilters,

    // Computed
    quickFilters,
    filterOptions,
    hasActiveFilters,
    activeFilterCount,

    // Methods
    filterTenants,
    getFilterStats,
    applyQuickFilter,
    resetFilters,
    saveCurrentFilters,
    loadSavedFilters,
    deleteSavedFilters
  }
}