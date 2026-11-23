/**
 * Schedule Store - Pinia Store for Schedule Management
 * Manages state for both schedule definitions and tenant schedules
 */

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type {
  ScheduleDefinition,
  TenantSchedule,
  ScheduleExecution,
  CreateScheduleRequest,
  UpdateScheduleRequest,
  ScheduleListFilter,
  ExecutionHistoryFilter,
  ExecutionStatistics,
  UpcomingSchedule,
  TestNotificationRequest,
  TestNotificationResponse,
  ScheduleStatus,
  ScheduleCategory,
  ExecutionStatus,
} from '@/types/scheduling/schedule.types'
import { scheduleDefinitionService, tenantScheduleService } from '@/services/scheduling'

export const useScheduleStore = defineStore('schedule', () => {
  // ============================================================================
  // State - Schedule Definitions (Global Templates)
  // ============================================================================

  const definitions = ref<ScheduleDefinition[]>([])
  const currentDefinition = ref<ScheduleDefinition | null>(null)
  const isLoadingDefinitions = ref(false)

  // ============================================================================
  // State - Tenant Schedules (Schedule Instances)
  // ============================================================================

  const schedules = ref<TenantSchedule[]>([])
  const currentSchedule = ref<TenantSchedule | null>(null)
  const isLoadingSchedules = ref(false)
  const isCreating = ref(false)
  const isUpdating = ref(false)
  const isDeleting = ref(false)
  const isTesting = ref(false)

  // Pagination state
  const totalSchedules = ref(0)
  const currentPage = ref(1)
  const pageSize = ref(20)

  // Filter state
  const filters = ref<ScheduleListFilter>({})

  // ============================================================================
  // State - Execution History & Statistics
  // ============================================================================

  const executions = ref<ScheduleExecution[]>([])
  const currentExecution = ref<ScheduleExecution | null>(null)
  const isLoadingExecutions = ref(false)
  const totalExecutions = ref(0)
  const executionStatistics = ref<ExecutionStatistics | null>(null)

  // ============================================================================
  // State - Upcoming Schedules
  // ============================================================================

  const upcomingSchedules = ref<UpcomingSchedule[]>([])
  const isLoadingUpcoming = ref(false)

  // ============================================================================
  // State - Bulk Selection
  // ============================================================================

  const selectedSchedules = ref<Set<string>>(new Set())

  // ============================================================================
  // State - Error Handling
  // ============================================================================

  const error = ref<string | null>(null)
  const testResults = ref<TestNotificationResponse | null>(null)

  // ============================================================================
  // Getters - Schedule Definitions
  // ============================================================================

  const hasDefinitions = computed(() => definitions.value.length > 0)

  const activeDefinitions = computed(() =>
    definitions.value.filter(d => d.is_active)
  )

  const definitionsByCategory = computed(() => {
    const grouped: Record<ScheduleCategory, ScheduleDefinition[]> = {
      notification: [],
      financial: [],
      reporting: [],
    }
    definitions.value.forEach(def => {
      if (grouped[def.category]) {
        grouped[def.category].push(def)
      }
    })
    return grouped
  })

  // ============================================================================
  // Getters - Tenant Schedules
  // ============================================================================

  const hasSchedules = computed(() => schedules.value.length > 0)
  const totalPages = computed(() => Math.ceil(totalSchedules.value / pageSize.value))
  const isFirstPage = computed(() => currentPage.value === 1)
  const isLastPage = computed(() => currentPage.value >= totalPages.value)

  const activeSchedules = computed(() =>
    schedules.value.filter(s => s.status === 'active')
  )

  const pausedSchedules = computed(() =>
    schedules.value.filter(s => s.status === 'paused')
  )

  const failedSchedules = computed(() =>
    schedules.value.filter(s => s.consecutive_failures > 0)
  )

  const schedulesByStatus = computed(() => {
    const grouped: Record<ScheduleStatus, TenantSchedule[]> = {
      active: [],
      paused: [],
      completed: [],
      cancelled: [],
    }
    schedules.value.forEach(schedule => {
      if (grouped[schedule.status]) {
        grouped[schedule.status].push(schedule)
      }
    })
    return grouped
  })

  const schedulesByType = computed(() => {
    const grouped: Record<string, TenantSchedule[]> = {}
    schedules.value.forEach(schedule => {
      const type = schedule.schedule_type || 'unknown'
      if (!grouped[type]) {
        grouped[type] = []
      }
      grouped[type].push(schedule)
    })
    return grouped
  })

  // ============================================================================
  // Getters - Execution Statistics
  // ============================================================================

  const overallSuccessRate = computed(() => {
    if (schedules.value.length === 0) return 0
    const totalRate = schedules.value.reduce((sum, s) => sum + s.success_rate, 0)
    return totalRate / schedules.value.length
  })

  const totalExecutionCount = computed(() => {
    return schedules.value.reduce((sum, s) => sum + s.total_executions, 0)
  })

  // ============================================================================
  // Actions - Schedule Definitions
  // ============================================================================

  /**
   * Fetch all schedule definitions (global templates)
   */
  async function fetchDefinitions(category?: ScheduleCategory, activeOnly: boolean = true) {
    isLoadingDefinitions.value = true
    error.value = null

    try {
      const response = await scheduleDefinitionService.listDefinitions(category, activeOnly)
      definitions.value = response.definitions
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch schedule definitions'
      definitions.value = []
    } finally {
      isLoadingDefinitions.value = false
    }
  }

  /**
   * Fetch a specific schedule definition by type
   */
  async function fetchDefinition(scheduleType: string) {
    isLoadingDefinitions.value = true
    error.value = null

    try {
      const definition = await scheduleDefinitionService.getDefinition(scheduleType)
      currentDefinition.value = definition
      return definition
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch schedule definition'
      currentDefinition.value = null
      throw err
    } finally {
      isLoadingDefinitions.value = false
    }
  }

  // ============================================================================
  // Actions - Tenant Schedules (CRUD)
  // ============================================================================

  /**
   * Fetch all schedules for the current tenant
   */
  async function fetchSchedules(newFilters?: Partial<ScheduleListFilter>) {
    isLoadingSchedules.value = true
    error.value = null

    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const queryFilters = {
        ...filters.value,
        offset: (currentPage.value - 1) * pageSize.value,
        limit: pageSize.value,
      }

      const response = await tenantScheduleService.listSchedules(queryFilters)
      schedules.value = response.schedules
      totalSchedules.value = response.total
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch schedules'
      schedules.value = []
    } finally {
      isLoadingSchedules.value = false
    }
  }

  /**
   * Fetch a specific schedule by ID
   */
  async function fetchSchedule(id: string) {
    isLoadingSchedules.value = true
    error.value = null

    try {
      const schedule = await tenantScheduleService.getSchedule(id)
      currentSchedule.value = schedule
      return schedule
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch schedule'
      currentSchedule.value = null
      throw err
    } finally {
      isLoadingSchedules.value = false
    }
  }

  /**
   * Create a new schedule
   */
  async function createSchedule(request: CreateScheduleRequest) {
    isCreating.value = true
    error.value = null

    try {
      const newSchedule = await tenantScheduleService.createSchedule(request)

      // Add to local state
      schedules.value.unshift(newSchedule)
      totalSchedules.value += 1

      return newSchedule
    } catch (err: any) {
      error.value = err.message || 'Failed to create schedule'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  /**
   * Update an existing schedule
   */
  async function updateSchedule(id: string, request: UpdateScheduleRequest) {
    isUpdating.value = true
    error.value = null

    try {
      const updatedSchedule = await tenantScheduleService.updateSchedule(id, request)

      // Update in local state
      const index = schedules.value.findIndex(s => s.id === id)
      if (index !== -1) {
        schedules.value[index] = updatedSchedule
      }

      // Update current schedule if it's the same one
      if (currentSchedule.value?.id === id) {
        currentSchedule.value = updatedSchedule
      }

      return updatedSchedule
    } catch (err: any) {
      error.value = err.message || 'Failed to update schedule'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  /**
   * Delete a schedule
   */
  async function deleteSchedule(id: string) {
    isDeleting.value = true
    error.value = null

    try {
      await tenantScheduleService.deleteSchedule(id)

      // Remove from local state
      schedules.value = schedules.value.filter(s => s.id !== id)
      totalSchedules.value -= 1

      // Clear current schedule if it's the deleted one
      if (currentSchedule.value?.id === id) {
        currentSchedule.value = null
      }

      // Remove from selection
      selectedSchedules.value.delete(id)
    } catch (err: any) {
      error.value = err.message || 'Failed to delete schedule'
      throw err
    } finally {
      isDeleting.value = false
    }
  }

  // ============================================================================
  // Actions - Schedule Operations (Pause/Resume/Test)
  // ============================================================================

  /**
   * Pause a schedule
   */
  async function pauseSchedule(id: string) {
    error.value = null

    try {
      const result = await tenantScheduleService.pauseSchedule(id)

      // Update local state
      const schedule = schedules.value.find(s => s.id === id)
      if (schedule && result.schedule) {
        Object.assign(schedule, result.schedule)
      }

      if (currentSchedule.value?.id === id && result.schedule) {
        currentSchedule.value = result.schedule
      }

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to pause schedule'
      throw err
    }
  }

  /**
   * Resume a paused schedule
   */
  async function resumeSchedule(id: string) {
    error.value = null

    try {
      const result = await tenantScheduleService.resumeSchedule(id)

      // Update local state
      const schedule = schedules.value.find(s => s.id === id)
      if (schedule && result.schedule) {
        Object.assign(schedule, result.schedule)
      }

      if (currentSchedule.value?.id === id && result.schedule) {
        currentSchedule.value = result.schedule
      }

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to resume schedule'
      throw err
    }
  }

  /**
   * Test a schedule's notification configuration
   */
  async function testNotification(id: string, request: TestNotificationRequest) {
    isTesting.value = true
    error.value = null

    try {
      const result = await tenantScheduleService.testNotification(id, request)
      testResults.value = result
      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to test notification'
      throw err
    } finally {
      isTesting.value = false
    }
  }

  /**
   * Manually trigger a schedule execution
   */
  async function triggerSchedule(id: string) {
    error.value = null

    try {
      const result = await tenantScheduleService.triggerSchedule(id)

      // Update local state with new execution count
      const schedule = schedules.value.find(s => s.id === id)
      if (schedule && result.schedule) {
        Object.assign(schedule, result.schedule)
      }

      if (currentSchedule.value?.id === id && result.schedule) {
        currentSchedule.value = result.schedule
      }

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to trigger schedule'
      throw err
    }
  }

  // ============================================================================
  // Actions - Execution History & Statistics
  // ============================================================================

  /**
   * Fetch execution history for a schedule
   */
  async function fetchExecutionHistory(id: string, filter?: ExecutionHistoryFilter) {
    isLoadingExecutions.value = true
    error.value = null

    try {
      const response = await tenantScheduleService.getExecutionHistory(id, filter)
      executions.value = response.executions
      totalExecutions.value = response.total
      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch execution history'
      executions.value = []
      throw err
    } finally {
      isLoadingExecutions.value = false
    }
  }

  /**
   * Fetch execution statistics for a schedule
   */
  async function fetchExecutionStatistics(id: string) {
    error.value = null

    try {
      const stats = await tenantScheduleService.getExecutionStatistics(id)
      executionStatistics.value = stats
      return stats
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch execution statistics'
      throw err
    }
  }

  // ============================================================================
  // Actions - Upcoming Schedules
  // ============================================================================

  /**
   * Fetch upcoming schedule executions
   */
  async function fetchUpcomingSchedules(hours: number = 24) {
    isLoadingUpcoming.value = true
    error.value = null

    try {
      const response = await tenantScheduleService.getUpcomingSchedules(hours)
      upcomingSchedules.value = response.schedules
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch upcoming schedules'
      upcomingSchedules.value = []
    } finally {
      isLoadingUpcoming.value = false
    }
  }

  // ============================================================================
  // Actions - Bulk Operations
  // ============================================================================

  /**
   * Bulk pause selected schedules
   */
  async function bulkPauseSchedules(scheduleIds: string[]) {
    error.value = null

    try {
      const result = await tenantScheduleService.bulkPauseSchedules(scheduleIds)

      // Refresh schedules after bulk operation
      await fetchSchedules()

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to bulk pause schedules'
      throw err
    }
  }

  /**
   * Bulk resume selected schedules
   */
  async function bulkResumeSchedules(scheduleIds: string[]) {
    error.value = null

    try {
      const result = await tenantScheduleService.bulkResumeSchedules(scheduleIds)

      // Refresh schedules after bulk operation
      await fetchSchedules()

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to bulk resume schedules'
      throw err
    }
  }

  /**
   * Bulk delete selected schedules
   */
  async function bulkDeleteSchedules(scheduleIds: string[]) {
    error.value = null

    try {
      const result = await tenantScheduleService.bulkDeleteSchedules(scheduleIds)

      // Remove from local state
      schedules.value = schedules.value.filter(s => !scheduleIds.includes(s.id))
      totalSchedules.value -= result.success

      // Clear selection
      scheduleIds.forEach(id => selectedSchedules.value.delete(id))

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to bulk delete schedules'
      throw err
    }
  }

  // ============================================================================
  // Actions - Bulk Selection Management
  // ============================================================================

  function toggleSelection(scheduleId: string) {
    if (selectedSchedules.value.has(scheduleId)) {
      selectedSchedules.value.delete(scheduleId)
    } else {
      selectedSchedules.value.add(scheduleId)
    }
  }

  function selectAll() {
    schedules.value.forEach(schedule => {
      selectedSchedules.value.add(schedule.id)
    })
  }

  function deselectAll() {
    selectedSchedules.value.clear()
  }

  function isSelected(scheduleId: string): boolean {
    return selectedSchedules.value.has(scheduleId)
  }

  // ============================================================================
  // Actions - Pagination
  // ============================================================================

  async function nextPage() {
    if (!isLastPage.value) {
      currentPage.value += 1
      await fetchSchedules()
    }
  }

  async function previousPage() {
    if (!isFirstPage.value) {
      currentPage.value -= 1
      await fetchSchedules()
    }
  }

  async function goToPage(page: number) {
    if (page >= 1 && page <= totalPages.value) {
      currentPage.value = page
      await fetchSchedules()
    }
  }

  function setPageSize(size: number) {
    pageSize.value = size
    currentPage.value = 1
  }

  // ============================================================================
  // Actions - Filter Management
  // ============================================================================

  async function applyFilters(newFilters: Partial<ScheduleListFilter>) {
    filters.value = { ...filters.value, ...newFilters }
    currentPage.value = 1 // Reset to first page when filters change
    await fetchSchedules()
  }

  function clearFilters() {
    filters.value = {}
    currentPage.value = 1
  }

  // ============================================================================
  // Actions - State Reset
  // ============================================================================

  function resetState() {
    schedules.value = []
    currentSchedule.value = null
    definitions.value = []
    currentDefinition.value = null
    executions.value = []
    currentExecution.value = null
    upcomingSchedules.value = []
    executionStatistics.value = null
    selectedSchedules.value.clear()
    error.value = null
    testResults.value = null
    currentPage.value = 1
    filters.value = {}
  }

  // ============================================================================
  // Return Store API
  // ============================================================================

  return {
    // State - Definitions
    definitions,
    currentDefinition,
    isLoadingDefinitions,

    // State - Schedules
    schedules,
    currentSchedule,
    isLoadingSchedules,
    isCreating,
    isUpdating,
    isDeleting,
    isTesting,
    totalSchedules,
    currentPage,
    pageSize,
    filters,

    // State - Executions
    executions,
    currentExecution,
    isLoadingExecutions,
    totalExecutions,
    executionStatistics,

    // State - Upcoming
    upcomingSchedules,
    isLoadingUpcoming,

    // State - Selection
    selectedSchedules,

    // State - Error & Results
    error,
    testResults,

    // Getters - Definitions
    hasDefinitions,
    activeDefinitions,
    definitionsByCategory,

    // Getters - Schedules
    hasSchedules,
    totalPages,
    isFirstPage,
    isLastPage,
    activeSchedules,
    pausedSchedules,
    failedSchedules,
    schedulesByStatus,
    schedulesByType,

    // Getters - Statistics
    overallSuccessRate,
    totalExecutionCount,

    // Actions - Definitions
    fetchDefinitions,
    fetchDefinition,

    // Actions - Schedules CRUD
    fetchSchedules,
    fetchSchedule,
    createSchedule,
    updateSchedule,
    deleteSchedule,

    // Actions - Operations
    pauseSchedule,
    resumeSchedule,
    triggerSchedule,
    testNotification,

    // Actions - Executions
    fetchExecutionHistory,
    fetchExecutionStatistics,

    // Actions - Upcoming
    fetchUpcomingSchedules,

    // Actions - Bulk Operations
    bulkPauseSchedules,
    bulkResumeSchedules,
    bulkDeleteSchedules,

    // Actions - Selection
    toggleSelection,
    selectAll,
    deselectAll,
    isSelected,

    // Actions - Pagination
    nextPage,
    previousPage,
    goToPage,
    setPageSize,

    // Actions - Filters
    applyFilters,
    clearFilters,

    // Actions - Reset
    resetState,
  }
})
