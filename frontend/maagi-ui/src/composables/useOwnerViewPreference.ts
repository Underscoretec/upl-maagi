/**
 * Owner View Preference Composable
 *
 * Manages the user's preferred view mode for the Owner Portal navigation:
 * - 'simple' (Alternative 2): Modern Self-Service Portal with flat navigation
 * - 'advanced' (Alternative 1): Dashboard-Centric with hierarchical navigation
 */

import { ref, computed } from 'vue'

export type OwnerViewMode = 'simple' | 'advanced'

const STORAGE_KEY = 'owner_portal_view_mode'

// Global state (singleton pattern)
const viewMode = ref<OwnerViewMode>('simple') // Default to Alternative 2

export const useOwnerViewPreference = () => {
  /**
   * Initialize view mode from localStorage
   */
  const initializeViewMode = () => {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (stored === 'simple' || stored === 'advanced') {
      viewMode.value = stored
    }
  }

  /**
   * Set the view mode
   */
  const setViewMode = (mode: OwnerViewMode) => {
    viewMode.value = mode
    localStorage.setItem(STORAGE_KEY, mode)
  }

  /**
   * Toggle between simple and advanced modes
   */
  const toggleViewMode = () => {
    const newMode: OwnerViewMode = viewMode.value === 'simple' ? 'advanced' : 'simple'
    setViewMode(newMode)
  }

  /**
   * Computed booleans for template convenience
   */
  const isSimpleMode = computed(() => viewMode.value === 'simple')
  const isAdvancedMode = computed(() => viewMode.value === 'advanced')

  /**
   * Get display label for current mode
   */
  const viewModeLabel = computed(() => {
    return viewMode.value === 'simple' ? 'Simple View' : 'Advanced View'
  })

  return {
    viewMode: computed(() => viewMode.value),
    isSimpleMode,
    isAdvancedMode,
    viewModeLabel,
    setViewMode,
    toggleViewMode,
    initializeViewMode
  }
}
