/**
 * Schedules Composable
 * Provides reactive state management for schedule operations
 * Works with the schedule store for centralized state management
 */

import { ref, computed } from 'vue'
import { useScheduleStore } from '@/stores/scheduling'
import type {
  CreateScheduleRequest,
  UpdateScheduleRequest,
  TestNotificationRequest,
  ScheduleCategory,
  ScheduleStatus,
  ScheduleListFilter,
} from '@/types/scheduling/schedule.types'

export const useSchedules = () => {
  const scheduleStore = useScheduleStore()

  // Local state for UI-specific concerns
  const showCreateDialog = ref(false)
  const showEditDialog = ref(false)
  const showTestDialog = ref(false)
  const showDeleteConfirm = ref(false)
  const selectedScheduleId = ref<string | null>(null)

  // Success/error messages
  const successMessage = ref<string | null>(null)
  const errorMessage = ref<string | null>(null)

  // ============================================================================
  // Computed Properties (from Store)
  // ============================================================================

  const schedules = computed(() => scheduleStore.schedules)
  const currentSchedule = computed(() => scheduleStore.currentSchedule)
  const isLoading = computed(() => scheduleStore.isLoadingSchedules)
  const isCreating = computed(() => scheduleStore.isCreating)
  const isUpdating = computed(() => scheduleStore.isUpdating)
  const isDeleting = computed(() => scheduleStore.isDeleting)
  const isTesting = computed(() => scheduleStore.isTesting)
  const error = computed(() => scheduleStore.error)

  // Pagination
  const totalSchedules = computed(() => scheduleStore.totalSchedules)
  const currentPage = computed(() => scheduleStore.currentPage)
  const totalPages = computed(() => scheduleStore.totalPages)

  // Filtered schedules
  const activeSchedules = computed(() => scheduleStore.activeSchedules)
  const pausedSchedules = computed(() => scheduleStore.pausedSchedules)
  const failedSchedules = computed(() => scheduleStore.failedSchedules)

  // Statistics
  const overallSuccessRate = computed(() => scheduleStore.overallSuccessRate)

  // ============================================================================
  // Actions - Schedule Management
  // ============================================================================

  /**
   * Load schedules with optional filters
   */
  const loadSchedules = async (filters?: Partial<ScheduleListFilter>) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      await scheduleStore.fetchSchedules(filters)
    } catch (err: any) {
      errorMessage.value = err.message || 'Failed to load schedules'
      throw err
    }
  }

  /**
   * Load a specific schedule by ID
   */
  const loadSchedule = async (id: string) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      await scheduleStore.fetchSchedule(id)
    } catch (err: any) {
      errorMessage.value = err.message || 'Failed to load schedule'
      throw err
    }
  }

  /**
   * Create a new schedule
   */
  const createSchedule = async (request: CreateScheduleRequest) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const newSchedule = await scheduleStore.createSchedule(request)
      successMessage.value = `Schedule "${newSchedule.name}" created successfully`
      showCreateDialog.value = false
      return newSchedule
    } catch (err: any) {
      errorMessage.value = err.message || 'Failed to create schedule'
      throw err
    }
  }

  /**
   * Update an existing schedule
   */
  const updateSchedule = async (id: string, request: UpdateScheduleRequest) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const updatedSchedule = await scheduleStore.updateSchedule(id, request)
      successMessage.value = `Schedule "${updatedSchedule.name}" updated successfully`
      showEditDialog.value = false
      return updatedSchedule
    } catch (err: any) {
      errorMessage.value = err.message || 'Failed to update schedule'
      throw err
    }
  }

  /**
   * Delete a schedule
   */
  const deleteSchedule = async (id: string) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      await scheduleStore.deleteSchedule(id)
      successMessage.value = 'Schedule deleted successfully'
      showDeleteConfirm.value = false
      selectedScheduleId.value = null
    } catch (err: any) {
      errorMessage.value = err.message || 'Failed to delete schedule'
      throw err
    }
  }

  /**
   * Pause a schedule
   */
  const pauseSchedule = async (id: string) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const result = await scheduleStore.pauseSchedule(id)
      // Clear any previous error messages and show success
      errorMessage.value = null
      successMessage.value = result.message || 'Schedule paused successfully'
      return result
    } catch (err: any) {
      // Clear any previous success messages and show error
      successMessage.value = null
      errorMessage.value = err.message || 'Failed to pause schedule'
      throw err
    }
  }

  /**
   * Resume a paused schedule
   */
  const resumeSchedule = async (id: string) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const result = await scheduleStore.resumeSchedule(id)
      // Clear any previous error messages and show success
      errorMessage.value = null
      successMessage.value = result.message || 'Schedule resumed successfully'
      return result
    } catch (err: any) {
      // Clear any previous success messages and show error
      successMessage.value = null
      errorMessage.value = err.message || 'Failed to resume schedule'
      throw err
    }
  }

  /**
   * Test a schedule's notification configuration
   */
  const testNotification = async (id: string, request: TestNotificationRequest) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const result = await scheduleStore.testNotification(id, request)
      successMessage.value = `Test notification sent to ${result.sent_to.length} recipient(s)`
      showTestDialog.value = false
      return result
    } catch (err: any) {
      errorMessage.value = err.message || 'Failed to send test notification'
      throw err
    }
  }

  // ============================================================================
  // Actions - Bulk Operations
  // ============================================================================

  /**
   * Pause multiple schedules
   */
  const bulkPause = async (scheduleIds: string[]) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const result = await scheduleStore.bulkPauseSchedules(scheduleIds)

      // Only show success message if at least one succeeded
      if (result.success > 0) {
        successMessage.value = `Paused ${result.success} schedule(s)`
      }

      // Only show error message if at least one failed
      if (result.failed > 0) {
        errorMessage.value = `Failed to pause ${result.failed} schedule(s)`
      }

      return result
    } catch (err: any) {
      successMessage.value = null
      errorMessage.value = err.message || 'Failed to pause schedules'
      throw err
    }
  }

  /**
   * Resume multiple schedules
   */
  const bulkResume = async (scheduleIds: string[]) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const result = await scheduleStore.bulkResumeSchedules(scheduleIds)

      // Only show success message if at least one succeeded
      if (result.success > 0) {
        successMessage.value = `Resumed ${result.success} schedule(s)`
      }

      // Only show error message if at least one failed
      if (result.failed > 0) {
        errorMessage.value = `Failed to resume ${result.failed} schedule(s)`
      }

      return result
    } catch (err: any) {
      successMessage.value = null
      errorMessage.value = err.message || 'Failed to resume schedules'
      throw err
    }
  }

  /**
   * Delete multiple schedules
   */
  const bulkDelete = async (scheduleIds: string[]) => {
    errorMessage.value = null
    successMessage.value = null

    try {
      const result = await scheduleStore.bulkDeleteSchedules(scheduleIds)

      // Only show success message if at least one succeeded
      if (result.success > 0) {
        successMessage.value = `Deleted ${result.success} schedule(s)`
      }

      // Only show error message if at least one failed
      if (result.failed > 0) {
        errorMessage.value = `Failed to delete ${result.failed} schedule(s)`
      }

      return result
    } catch (err: any) {
      successMessage.value = null
      errorMessage.value = err.message || 'Failed to delete schedules'
      throw err
    }
  }

  // ============================================================================
  // Actions - Filters & Pagination
  // ============================================================================

  /**
   * Filter schedules by status
   */
  const filterByStatus = async (status: ScheduleStatus) => {
    await scheduleStore.applyFilters({ status })
  }

  /**
   * Filter schedules by type
   */
  const filterByType = async (scheduleType: string) => {
    await scheduleStore.applyFilters({ schedule_type: scheduleType })
  }

  /**
   * Clear all filters
   */
  const clearFilters = async () => {
    scheduleStore.clearFilters()
    await loadSchedules()
  }

  /**
   * Go to next page
   */
  const nextPage = async () => {
    await scheduleStore.nextPage()
  }

  /**
   * Go to previous page
   */
  const previousPage = async () => {
    await scheduleStore.previousPage()
  }

  /**
   * Go to specific page
   */
  const goToPage = async (page: number) => {
    await scheduleStore.goToPage(page)
  }

  // ============================================================================
  // Actions - Dialog Management
  // ============================================================================

  /**
   * Open create schedule dialog
   */
  const openCreateDialog = () => {
    showCreateDialog.value = true
    errorMessage.value = null
    successMessage.value = null
  }

  /**
   * Open edit schedule dialog
   */
  const openEditDialog = (scheduleId: string) => {
    selectedScheduleId.value = scheduleId
    showEditDialog.value = true
    errorMessage.value = null
    successMessage.value = null
  }

  /**
   * Open test notification dialog
   */
  const openTestDialog = (scheduleId: string) => {
    selectedScheduleId.value = scheduleId
    showTestDialog.value = true
    errorMessage.value = null
    successMessage.value = null
  }

  /**
   * Open delete confirmation dialog
   */
  const openDeleteConfirm = (scheduleId: string) => {
    selectedScheduleId.value = scheduleId
    showDeleteConfirm.value = true
    errorMessage.value = null
    successMessage.value = null
  }

  /**
   * Close all dialogs
   */
  const closeDialogs = () => {
    showCreateDialog.value = false
    showEditDialog.value = false
    showTestDialog.value = false
    showDeleteConfirm.value = false
    selectedScheduleId.value = null
    errorMessage.value = null
    successMessage.value = null
  }

  // ============================================================================
  // Utility Functions
  // ============================================================================

  /**
   * Get schedule by ID from current list
   */
  const getScheduleById = (id: string) => {
    return schedules.value.find(s => s.id === id)
  }

  /**
   * Check if a schedule has failures
   */
  const hasFailures = (scheduleId: string) => {
    const schedule = getScheduleById(scheduleId)
    return schedule ? schedule.consecutive_failures > 0 : false
  }

  /**
   * Get schedule health status
   */
  const getHealthStatus = (scheduleId: string): 'healthy' | 'warning' | 'critical' => {
    const schedule = getScheduleById(scheduleId)
    if (!schedule) return 'healthy'

    if (schedule.consecutive_failures >= 3) return 'critical'
    if (schedule.consecutive_failures > 0 || schedule.success_rate < 0.8) return 'warning'
    return 'healthy'
  }

  /**
   * Clear success/error messages
   */
  const clearMessages = () => {
    errorMessage.value = null
    successMessage.value = null
  }

  // ============================================================================
  // Return Composable API
  // ============================================================================

  return {
    // Computed state
    schedules,
    currentSchedule,
    isLoading,
    isCreating,
    isUpdating,
    isDeleting,
    isTesting,
    error,
    totalSchedules,
    currentPage,
    totalPages,
    activeSchedules,
    pausedSchedules,
    failedSchedules,
    overallSuccessRate,

    // Dialog state
    showCreateDialog,
    showEditDialog,
    showTestDialog,
    showDeleteConfirm,
    selectedScheduleId,

    // Messages
    successMessage,
    errorMessage,

    // Actions - CRUD
    loadSchedules,
    loadSchedule,
    createSchedule,
    updateSchedule,
    deleteSchedule,
    pauseSchedule,
    resumeSchedule,
    testNotification,

    // Actions - Bulk
    bulkPause,
    bulkResume,
    bulkDelete,

    // Actions - Filters & Pagination
    filterByStatus,
    filterByType,
    clearFilters,
    nextPage,
    previousPage,
    goToPage,

    // Actions - Dialog management
    openCreateDialog,
    openEditDialog,
    openTestDialog,
    openDeleteConfirm,
    closeDialogs,

    // Utility functions
    getScheduleById,
    hasFailures,
    getHealthStatus,
    clearMessages,
  }
}
