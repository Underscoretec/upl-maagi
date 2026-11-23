<!--
  Platform Analytics Dashboard Example

  Example demonstrating how to integrate and use the Platform Analytics Dashboard
  in an admin view. This component can be used in admin/system routes.
-->
<template>
  <div class="platform-analytics-example min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Page Container -->
    <div class="container mx-auto px-4 py-8 max-w-7xl">
      <!-- Role-based Access Guard -->
      <PermissionGuard requires-permission="reports:view">
        <template #default>
          <PlatformAnalyticsDashboard />
        </template>

        <template #fallback>
          <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-8 text-center">
            <Icon name="shield" size="lg" class="mx-auto text-gray-400 mb-4" />
            <h2 class="text-xl font-semibold text-gray-900 dark:text-white mb-2">
              Access Restricted
            </h2>
            <p class="text-gray-600 dark:text-gray-400">
              You do not have permission to view platform analytics.
            </p>
          </div>
        </template>
      </PermissionGuard>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PlatformAnalyticsDashboard } from '@/components/analytics'
import Icon from '@/components/BaseIcon.vue'

// Note: PermissionGuard component would need to be imported if available
// For this example, we're using a simplified version
// In a real implementation, you would use:
// import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'

// The PlatformAnalyticsDashboard component handles all state management,
// data fetching, and error handling internally. No additional setup needed!
</script>

<style scoped>
/* Optional: Add any page-specific styles here */
</style>
