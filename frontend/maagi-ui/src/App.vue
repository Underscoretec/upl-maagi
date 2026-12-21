<script setup lang="ts">
import { RouterView } from 'vue-router'
import { useRoute } from 'vue-router'
import { computed, watchEffect, onMounted } from 'vue'
import MainLayout from '@/layouts/MainLayout.vue'
import { useAuthStore } from '@/stores/auth'
import ToastContainer from '@/components/ToastContainer.vue'
import ConfirmDialogHost from '@/components/common/ConfirmDialogHost.vue'
import ChangeReasonDialog from '@/components/common/ChangeReasonDialog.vue'
import { useBulkImportRealtime } from '@/composables/useBulkImportRealtime'
import { useToast } from '@/composables/useToast'
import { useBulkImportRefresh } from '@/composables/useBulkImportRefresh'
import type { BulkImportStatusUpdate } from '@/composables/useBulkImportRealtime'

const route = useRoute()
const authStore = useAuthStore()
const toast = useToast()

// Initialize global WebSocket connection for real-time updates
const { connect, subscribe, subscribeToTopic, isConnected } = useBulkImportRealtime()
const { triggerRefresh } = useBulkImportRefresh()

// Initialize auth state
watchEffect(async () => {
  if (!authStore.isInitialized) {
    try {
      await authStore.initialize()
    } catch (error) {
      console.warn('Auth initialization failed:', error)
    }
  }
})

// Track jobs that have already shown toasts to prevent duplicates
const completedJobs = new Set<string>()

// Global handler for bulk import notifications
const handleGlobalImportUpdate = (update: BulkImportStatusUpdate) => {
  console.log('[App] Global import status update:', update)

  switch (update.new_status) {
    case 'processing':
      console.log(`⚙️  Processing import job ${update.job_id}: ${update.message || ''}`)
      break

    case 'completed':
      // ✅ Prevent duplicate toasts for the same job
      if (completedJobs.has(update.job_id)) {
        console.log(`[App] Already shown toast for job ${update.job_id}, skipping duplicate`)
        return
      }
      completedJobs.add(update.job_id)

      // Show success toast with stats
      const entityType = update.type || 'records'
      const successMsg = update.success_count !== undefined && update.failed_count !== undefined
        ? `Successfully imported ${update.success_count} ${entityType}${update.failed_count > 0 ? `. ${update.failed_count} failed.` : '.'}`
        : 'Import completed successfully!'

      toast.success(successMsg, 'Import Complete')

      // Trigger refresh using reactive composable
      console.log('[App] Triggering bulk import refresh:', update)
      triggerRefresh()

      // Clean up old job IDs after 5 minutes to prevent memory leak
      setTimeout(() => completedJobs.delete(update.job_id), 5 * 60 * 1000)
      break

    case 'failed':
      // ✅ Prevent duplicate toasts for the same job
      if (completedJobs.has(update.job_id)) {
        console.log(`[App] Already shown toast for job ${update.job_id}, skipping duplicate`)
        return
      }
      completedJobs.add(update.job_id)

      // Show error toast
      toast.error(
        update.message || 'Unknown error occurred during import. Please try again.',
        'Import Failed'
      )

      // Clean up old job IDs after 5 minutes to prevent memory leak
      setTimeout(() => completedJobs.delete(update.job_id), 5 * 60 * 1000)
      break

    default:
      console.log(`[App] Import job ${update.job_id} status: ${update.new_status}`)
  }
}

// Global handler for renter invitation real-time events
// Only show toasts for events the current user did NOT initiate (e.g., renter accepted).
// Send/cancel/resend toasts are shown directly by the component that triggered them.
const handleRentalInvitationEvent = (topic: string, data: any) => {
  console.log('[App] Rental invitation event:', topic, data)

  switch (topic) {
    case 'rental.invitation.accepted': {
      const name = data.full_name || data.email || 'A renter'
      toast.success(`${name} accepted their portal invitation`, 'Renter Invitation Accepted')
      break
    }
    // sent/cancelled toasts are handled by the originating component
  }
}

// Bulk import WebSocket is only relevant for agency/admin/property profiles — not renters, owners, or vendors
const shouldConnectBulkImportWs = () => {
  const profile = authStore.user?.ui_profile || authStore.user?.uiProfile || ''
  const agencyProfiles = ['ADMIN_DASHBOARD', 'AGENCY_DASHBOARD', 'PROPERTY_DASHBOARD', 'FINANCIAL_DASHBOARD']
  return agencyProfiles.includes(profile)
}

// Initialize WebSocket connection and global notification handler after auth is ready
onMounted(() => {
  const initializeWebSocket = () => {
    if (!authStore.token) return
    if (!shouldConnectBulkImportWs()) return

    connect()

    // Subscribe to ALL bulk import events globally (using '*' wildcard)
    subscribe('*', handleGlobalImportUpdate)

    // Subscribe to renter invitation lifecycle events
    subscribeToTopic('rental.invitation', handleRentalInvitationEvent)
  }

  // Try to initialize immediately
  initializeWebSocket()

  // Also watch for auth changes and initialize when token becomes available
  const stopWatch = watchEffect(() => {
    if (authStore.isAuthenticated && authStore.token && !isConnected.value && shouldConnectBulkImportWs()) {
      initializeWebSocket()
      stopWatch()
    }
  })
})

// Determine if we should use a layout
const useLayout = computed(() => {
  // Ensure we have a valid route
  if (!route || !route.meta) return false

  // Auth pages, guest pages, and 404 use their own layouts (no sidebar/header)
  const isAuthPage = route.meta.layout === 'auth'
  const isGuestPage = route.meta.layout === 'guest'
  const isNotFound = route.name === 'not-found'
  const isLoginPage = route.name === 'login'

  return !isAuthPage && !isGuestPage && !isNotFound && !isLoginPage
})
</script>

<template>
  <div id="app">
    <!-- Loading state during auth initialization -->
    <div v-if="!authStore.isInitialized" class="min-h-screen flex items-center justify-center bg-gray-50">
      <div class="text-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
        <p class="mt-4 text-gray-600">Loading...</p>
      </div>
    </div>

    <!-- Main application -->
    <template v-else>
      <!-- Use MainLayout for protected routes -->
      <MainLayout v-if="useLayout">
        <RouterView />
      </MainLayout>

      <!-- Direct render for auth pages and 404 -->
      <RouterView v-else />
    </template>

    <!-- Global Toast Notifications -->
    <ToastContainer />
    <ChangeReasonDialog />
    <ConfirmDialogHost />
  </div>
</template>

<style>
#app {
  min-height: 100vh;
}
</style>
