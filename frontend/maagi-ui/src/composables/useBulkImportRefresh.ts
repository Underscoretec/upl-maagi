import { ref } from 'vue'

// Global reactive state for bulk import completion
// This is a simple pub-sub pattern that doesn't rely on window events
const refreshTrigger = ref(0)
const refreshCallbacks = new Set<() => void>()

export function useBulkImportRefresh() {
  // Trigger a refresh for all listeners
  const triggerRefresh = () => {
    console.log('[BulkImportRefresh] Triggering refresh for all listeners')
    refreshTrigger.value++
    refreshCallbacks.forEach(callback => {
      try {
        callback()
      } catch (error) {
        console.error('[BulkImportRefresh] Error in refresh callback:', error)
      }
    })
  }

  // Register a callback to be called when refresh is triggered
  const onRefresh = (callback: () => void) => {
    console.log('[BulkImportRefresh] Registering refresh callback')
    refreshCallbacks.add(callback)

    // Return unsubscribe function
    return () => {
      console.log('[BulkImportRefresh] Unregistering refresh callback')
      refreshCallbacks.delete(callback)
    }
  }

  return {
    refreshTrigger,
    triggerRefresh,
    onRefresh
  }
}
