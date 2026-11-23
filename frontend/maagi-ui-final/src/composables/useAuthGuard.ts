import { ref, computed, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'

/**
 * Composable to ensure authentication is ready before making API calls
 * This prevents race conditions where components try to fetch data before auth completes
 */
export function useAuthGuard() {
  const authStore = useAuthStore()
  const router = useRouter()
  const isReady = ref(false)
  const error = ref<string | null>(null)

  // Wait for auth initialization
  const waitForAuth = async (): Promise<boolean> => {
    // If already initialized, check if authenticated
    if (authStore.isInitialized) {
      if (authStore.isAuthenticated) {
        isReady.value = true
        return true
      } else {
        // Not authenticated, redirect to login
        error.value = 'Not authenticated'
        router.push('/v2/login')
        return false
      }
    }

    // Wait for initialization (with timeout)
    const maxWait = 5000 // 5 seconds
    const startTime = Date.now()
    
    while (!authStore.isInitialized && (Date.now() - startTime) < maxWait) {
      await new Promise(resolve => setTimeout(resolve, 100))
    }

    if (!authStore.isInitialized) {
      error.value = 'Authentication initialization timeout'
      return false
    }

    if (authStore.isAuthenticated) {
      isReady.value = true
      return true
    } else {
      error.value = 'Not authenticated'
      router.push('/v2/login')
      return false
    }
  }

  // Computed to check if we can make API calls
  const canMakeRequests = computed(() => {
    return authStore.isInitialized && authStore.isAuthenticated
  })

  return {
    isReady,
    error,
    waitForAuth,
    canMakeRequests,
    isAuthenticated: computed(() => authStore.isAuthenticated),
    isInitialized: computed(() => authStore.isInitialized),
  }
}

