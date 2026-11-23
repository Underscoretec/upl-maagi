<template>
  <div v-if="metrics" class="space-y-4">
    <!-- Request Stats -->
    <div class="grid grid-cols-3 gap-4">
      <div>
        <p class="text-sm text-gray-500">Total Requests</p>
        <p class="text-2xl font-semibold text-gray-900">{{ metrics.totalRequests }}</p>
      </div>
      <div>
        <p class="text-sm text-gray-500">Pending</p>
        <p class="text-2xl font-semibold text-yellow-600">{{ metrics.pendingRequests }}</p>
      </div>
      <div>
        <p class="text-sm text-gray-500">Completed</p>
        <p class="text-2xl font-semibold text-green-600">{{ metrics.completedRequests }}</p>
      </div>
    </div>

    <!-- Cost and Time Stats -->
    <div class="border-t pt-4">
      <div class="grid grid-cols-2 gap-4">
        <div>
          <p class="text-sm text-gray-500">Avg Resolution Time</p>
          <p class="text-lg font-medium text-gray-900">{{ metrics.averageResolutionTime }} days</p>
        </div>
        <div>
          <p class="text-sm text-gray-500">Avg Cost per Request</p>
          <p class="text-lg font-medium text-gray-900">${{ metrics.averageCostPerRequest.toFixed(2) }}</p>
        </div>
      </div>
    </div>

    <!-- Top Issue Categories -->
    <div class="border-t pt-4">
      <h3 class="text-sm font-medium text-gray-900 mb-3">Top Issue Categories</h3>
      <div class="space-y-2">
        <div v-for="category in metrics.topIssueCategories" :key="category.category">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-600">{{ category.category }}</span>
            <span class="font-medium text-gray-900">{{ category.count }} ({{ category.percentage }}%)</span>
          </div>
          <div class="w-full bg-gray-200 rounded-full h-2">
            <div
              class="h-2 rounded-full bg-primary-600"
              :style="`width: ${category.percentage}%`"
            ></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Total Cost -->
    <div class="border-t pt-4">
      <div class="flex items-center justify-between">
        <p class="text-sm text-gray-500">Total Maintenance Cost</p>
        <p class="text-xl font-semibold text-gray-900">${{ metrics.totalCost.toLocaleString() }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { MaintenanceMetrics } from '@/services/analyticsService'

interface Props {
  metrics: MaintenanceMetrics | null
}

defineProps<Props>()
</script>